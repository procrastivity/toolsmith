package checks

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/procrastivity/toolsmith/internal/harness"
	"github.com/procrastivity/toolsmith/internal/manifest"
)

// treeFix is what repairs the tree target of harnessName in state s, or ""
// when there is nothing to repair. It names the leftovers of d, so that it
// needs no other text.
func treeFix(harnessName string, s harness.State, d drift) string {
	install := "toolsmith install " + harnessName
	var loses string
	switch s {
	case harness.Stale:
		return install
	case harness.Modified:
		loses = "destroys the edits"
	case harness.UnownedConflict:
		loses = "overwrites files that toolsmith did not write"
	case harness.Incompatible:
		// Without a usable stamp, no one can know whether a file was edited.
		loses = "replaces the stamp and writes the files again, so any edits in them are lost"
	default:
		return ""
	}
	fix := install + " --force (this " + loses + ")"
	if len(d.leftovers) == 0 {
		return fix
	}
	list := func(items []string) string { return "\n  " + strings.Join(items, "\n  ") + "\n" }
	remove := "remove by hand:" + list(d.leftovers) + "then run:\n" + fix
	if len(d.locked) == 0 {
		return "first " + remove
	}
	return "first run chmod -R u+rwx on each of these locked folders:" + list(d.locked) + "then " + remove
}

// keptByForce ends the note of a leftover: `install --force` writes the
// generated files and deletes nothing.
const keptByForce = "; --force does not remove it"

const (
	cannotBeRead = "cannot be read"
	notRegular   = "is not a regular file"
)

// drift is what a modified, unowned or incompatible tree target holds.
type drift struct {
	// paths are the files and folders that the finding is about.
	paths []string
	// notes name each of those, with the reason.
	notes []string
	// leftovers are what install --force cannot repair, so a person must
	// remove them first.
	leftovers []string
	// locked are the folders that the person cannot open, each of them a
	// leftover or inside one.
	locked []string
}

// entry is what is wrong with one path in a target folder.
type entry struct {
	reason   string
	leftover bool
}

func (d *drift) add(path string, e entry) {
	if e.leftover {
		item := path
		// A person who removes "link/" removes what is in the target.
		if info, err := os.Lstat(path); err == nil && info.Mode()&fs.ModeSymlink != 0 {
			e.reason = "is a link; remove only the link"
			item += " (a link: remove only the link)"
		}
		e.reason += keptByForce
		d.leftovers = append(d.leftovers, item)
	}
	if !slices.Contains(d.paths, path) {
		d.paths = append(d.paths, path)
	}
	d.notes = append(d.notes, path+" "+e.reason)
}

// describeDrift names what is wrong in dir, a tree target in state s. files
// is what the current binary generates for it.
//
// A leftover is something that install --force leaves in the way: a file or
// folder that the binary does not generate and that install does not retire
// (harness.RemoveRetired), a folder where it generates a
// file, something that cannot be read, or a target path that is not a folder.
func describeDrift(dir string, s harness.State, files map[string][]byte) (drift, error) {
	var d drift
	info, err := os.Stat(dir)
	if err != nil {
		return d, fmt.Errorf("checks: reading %q: %w", dir, err)
	}
	if !info.IsDir() {
		d.add(dir, entry{"is not a folder", true})
		return d, nil
	}
	if s == harness.Incompatible {
		d.add(dir, entry{"has a stamp that toolsmith cannot use", false})
	}

	// entries and the maps below are keyed by path relative to dir.
	entries := map[string]entry{}
	var folders []string // generated paths that are folders
	for p := range files {
		if info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(p))); err == nil && info.IsDir() {
			folders = append(folders, p)
			entries[p] = entry{"is a folder", true}
		}
	}

	actual, special, locked, err := readTree(dir, folders)
	if err != nil {
		return d, err
	}
	for p, sum := range actual {
		if sum == "" {
			reason := cannotBeRead
			if slices.Contains(special, p) {
				reason = notRegular
			}
			entries[p] = entry{reason, true}
		}
	}

	// reasons gives each file of a modified folder that no longer matches the
	// stamp.
	reasons := map[string]string{}
	stamped := map[string]string{}
	if s == harness.Modified {
		stamp, _, err := manifest.ReadStamp(dir)
		if err != nil {
			return d, err
		}
		stamped = stamp.Files
		for _, c := range manifest.Drift(actual, stamp) {
			switch c.Reason {
			case "added":
				reasons[c.Path] = "was added"
			case "removed":
				reasons[c.Path] = "was deleted"
			default:
				reasons[c.Path] = "was edited"
			}
		}
	}

	names := slices.Collect(maps.Keys(actual))
	names = slices.AppendSeq(names, maps.Keys(reasons))
	for _, p := range names {
		// A folder that must go takes its files with it.
		if _, done := entries[p]; done || slices.ContainsFunc(folders, func(f string) bool { return strings.HasPrefix(p, f+"/") }) {
			continue
		}
		_, onDisk := actual[p]
		_, generated := files[p]
		reason := reasons[p]
		if s == harness.UnownedConflict {
			reason = "was not written by toolsmith"
		}
		switch {
		case onDisk && !generated:
			// install removes a retired file that still matches the stamp.
			if reason == "" && s == harness.Modified {
				continue
			}
			if reason == "" {
				reason = "is not a file of this toolsmith version"
			}
			entries[p] = entry{reason, true}
		case reason != "":
			entries[p] = entry{reason, false}
		}
	}

	// A subfolder with nothing that toolsmith generates or stamped is one
	// leftover.
	owned := slices.AppendSeq(slices.Collect(maps.Keys(files)), maps.Keys(stamped))
	for _, p := range slices.Collect(maps.Keys(entries)) {
		top := foreignFolder(p, owned)
		if top == "" || !entries[p].leftover {
			continue
		}
		delete(entries, p)
		reason := "is not a folder of this toolsmith version"
		switch s {
		case harness.Modified:
			reason = "was added"
		case harness.UnownedConflict:
			reason = "was not written by toolsmith"
		}
		entries[top] = entry{reason, true}
	}

	// The target folder itself cannot be read, for example as a link to a
	// folder. Then nothing under it may be named: a person who removes such a
	// path removes it from the target of the link.
	if root, ok := entries["."]; ok {
		entries = map[string]entry{".": root}
	}

	for _, p := range slices.Sorted(maps.Keys(entries)) {
		d.add(filepath.Join(dir, filepath.FromSlash(p)), entries[p])
	}
	for _, p := range locked {
		d.locked = append(d.locked, filepath.Join(dir, filepath.FromSlash(p)))
	}
	return d, nil
}

// foreignFolder is the highest folder above p, inside the target folder, that
// holds no path of owned. It is "" when there is none.
func foreignFolder(p string, owned []string) string {
	parts := strings.Split(p, "/")
	for i := 1; i < len(parts); i++ {
		folder := strings.Join(parts[:i], "/")
		if !slices.ContainsFunc(owned, func(f string) bool { return strings.HasPrefix(f, folder+"/") }) {
			return folder
		}
	}
	return ""
}

// readTree is manifest.ChecksumTree for a tree that can hold things that
// cannot be read, as an incompatible one can: Status reads no file of it.
// Each such path gets the sum "", and the walk goes on. It does not look into
// skip.
//
// It opens only a regular file, or a link to one: to open a pipe can block for
// ever. special are the pipes, sockets and devices, and locked the folders
// that it may not open.
func readTree(dir string, skip []string) (sums map[string]string, special, locked []string, err error) {
	sums = map[string]string{}
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, walkErr error) error {
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		isDir := d != nil && d.IsDir()
		if slices.Contains(skip, rel) {
			if isDir {
				return fs.SkipDir
			}
			return nil
		}
		var data []byte
		if walkErr == nil {
			if isDir || rel == manifest.StampFileName {
				return nil
			}
			mode := d.Type()
			if mode&fs.ModeSymlink != 0 {
				var info fs.FileInfo
				if info, walkErr = os.Stat(path); walkErr == nil && !info.Mode().IsRegular() {
					sums[rel] = ""
					return nil
				}
			} else if !mode.IsRegular() {
				sums[rel] = ""
				special = append(special, rel)
				return nil
			}
			if walkErr == nil {
				data, walkErr = os.ReadFile(path)
			}
		}
		if walkErr != nil {
			var pathErr *fs.PathError
			if !errors.As(walkErr, &pathErr) {
				return walkErr
			}
			sums[rel] = ""
			if isDir {
				if errors.Is(walkErr, fs.ErrPermission) {
					locked = append(locked, rel)
				}
				return fs.SkipDir
			}
			return nil
		}
		sums[rel] = manifest.Checksum(data)
		return nil
	})
	if err != nil {
		return nil, nil, nil, fmt.Errorf("checks: reading the tree %q: %w", dir, err)
	}
	return sums, special, locked, nil
}
