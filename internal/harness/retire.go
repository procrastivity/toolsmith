package harness

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/procrastivity/toolsmith/internal/manifest"
)

// RemoveRetired removes from dir, an exclusive tree, each file that the stamp
// lists and files does not contain, when its content still matches the stamp
// (C4.6). Without it, an upgrade that drops a generated file would leave a
// stale tree modified. It leaves everything else: an edited retired file, a
// file that the stamp does not list, and a tree with no usable stamp.
//
// Call it after the new files are written and before the new stamp is.
func RemoveRetired(dir string, files map[string][]byte) error {
	stamp, ok, err := manifest.ReadStamp(dir)
	if errors.Is(err, manifest.ErrStampUnparseable) {
		return nil
	}
	if err != nil {
		return err
	}
	if !ok || stamp.SchemaVersion != manifest.SchemaVersion {
		return nil
	}
	for p, sum := range stamp.Files {
		// The stamp is a file on disk: it gives no authority outside dir.
		if _, generated := files[p]; generated || !memberPath(p) || p == manifest.StampFileName {
			continue
		}
		if err := removeRetired(dir, p, sum); err != nil {
			return fmt.Errorf("harness: removing the retired file %q: %w", filepath.Join(dir, filepath.FromSlash(p)), err)
		}
	}
	return nil
}

func removeRetired(dir, p, sum string) error {
	parts := strings.Split(p, "/")
	parent := dir
	for _, part := range parts[:len(parts)-1] {
		parent = filepath.Join(parent, part)
		info, err := os.Lstat(parent)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return nil // a link can lead out of dir
		}
	}
	full := filepath.Join(dir, filepath.FromSlash(p))
	info, err := os.Stat(full)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return nil
	}
	data, err := os.ReadFile(full)
	if err != nil {
		return err
	}
	if manifest.Checksum(data) != sum {
		return nil
	}
	if err := os.Remove(full); err != nil {
		return err
	}
	// Drop the folders that this leaves empty. Remove refuses any other.
	for ; parent != dir; parent = filepath.Dir(parent) {
		if entries, err := os.ReadDir(parent); err != nil || len(entries) > 0 {
			return err
		}
		if err := os.Remove(parent); err != nil {
			return err
		}
	}
	return nil
}
