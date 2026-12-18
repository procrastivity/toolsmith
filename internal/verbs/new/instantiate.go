package new

import (
	"bytes"
	"errors"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/procrastivity/toolsmith/internal/asset"
	"github.com/procrastivity/toolsmith/internal/toolsmitherr"
)

// skeletonPrefix names the shipped skeleton subtree inside the asset tree.
// The leading underscore is not decoration: a directory containing a file
// named exactly go.mod cannot be embedded ("cannot embed directory X: in
// different module" — assets/assets.go's "all:" prefix does not help).
// Renaming go.mod away is not sufficient by itself either: once it's gone,
// the tree's .go files become ordinary packages of *this* module, and
// `go build ./...`, `go vet ./...`, and `go test ./...` break on 23
// unresolved imports the skeleton was never meant to resolve here. The "_"
// prefix is what fixes that half — the go tool skips underscore-prefixed
// directories when expanding "./..." — and go.mod.tmpl / go.sum.tmpl
// (renamed back to go.mod / go.sum by destPath below) is what fixes the
// embed half. Do not "fix" either one by reverting the name or the suffix;
// a future reader who does will reintroduce both failures. assets.go's
// "all:" prefix is also what makes the skeleton's dotfiles (.envrc,
// .github/, .gitignore, …) embed at all — a bare pattern silently omits
// them — and TestInstantiatedTree guards that they survive instantiation.
const skeletonPrefix = "_skeleton"

// forgePrefix names the subtree holding one directory per forge. Each holds
// the whole files whose content differs by forge (CI, release driver,
// installer, and the tests that pin their URL shapes). A file there
// replaces, or adds to, the file at the same path in the shared skeleton:
// whole-file overlays, never line patches (D2 in
// engineering/implementation/gitlab-forge-decisions.md). The leading underscore keeps the Go tool out of the
// overlay's .go files, for the reason skeletonPrefix gives.
const forgePrefix = "_forge"

// defaultForge is the forge `new` renders when the caller names none. Its
// files are the ones the skeleton carried before the overlay split, so the
// default output has not changed by a byte.
const defaultForge = "github"

// knownForges lists the forges that have an overlay under forgePrefix.
var knownForges = []string{"github", "gitlab"}

// Placeholder spellings the skeleton uses (port spec §4.2 step 6).
// Longer spellings must precede their substrings in substitute's replacer.
const (
	modulePlaceholder = "github.com/procrastivity/toolname"
	// repoPathPlaceholder is the owner/repo spelling in prose, such as the
	// installer's header comment. It must follow modulePlaceholder in
	// substitute's replacer: the module spelling contains it.
	repoPathPlaceholder = "procrastivity/toolname"
	namePlaceholder     = "toolname"
	envPlaceholder      = "TOOLNAME"
)

// Hyphens separate public-name segments; derived Go identifiers omit them,
// while environment prefixes replace them with underscores.
var namePattern = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

// params is the validated parameter set, built once before any filesystem
// mutation begins — the oracle validates everything (port spec §4.2
// steps 2-3) before its first mkdir (§4.2 step 4), and port spec §3.2
// keeps that order.
type params struct {
	name string
	// targetDir is kept exactly as the caller wrote it, never absolutized.
	// The oracle prints this value back in the checklist's first line
	// (port spec §5.2), so `--dir tmp/smoke` must report `tmp/smoke`, not
	// its absolute form.
	targetDir string
	module    string
	goName    string
	upperName string
	doGit     bool
	inPlace   bool
	// forge is the validated --forge value ("" in tests that build params
	// by hand, which means the default).
	forge string
}

// validateInPlace uses the explicit name or derives it from the directory. A
// directory with a Go module is already a tool, not a mostly-bare project.
// No git commands run in this mode: existing history and staged work belong
// to the caller, and initialising a new repo would commit their planning files.
func validateInPlace(name, module string) (params, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return params{}, internalErr("finding current directory: %v", err)
	}
	if name == "" {
		name = filepath.Base(cwd)
	}
	if err := validateName(name); err != nil {
		return params{}, err
	}
	if _, err := os.Lstat("go.mod"); err == nil {
		return params{}, toolsmitherr.New("refusal.target-exists", "go.mod already exists; this is not a bare project")
	} else if !os.IsNotExist(err) {
		return params{}, internalErr("checking go.mod: %v", err)
	}
	if module == "" {
		module = "github.com/procrastivity/" + name
	}
	return params{name: name, targetDir: ".", module: module, goName: strings.ReplaceAll(name, "-", ""), upperName: strings.ToUpper(strings.ReplaceAll(name, "-", "_")), inPlace: true}, nil
}

// Only these non-code files are safe to retain instead of the skeleton's
// versions. All other collisions fail before any file is written.
func preserveInPlace(rel string) bool {
	switch rel {
	case "README.md", ".gitignore", "LICENSE":
		return true
	}
	return false
}

func preflightInPlace(p params, skel *skeleton) error {
	for _, e := range skel.entries {
		rel := e.rel
		dest := filepath.Join(p.targetDir, filepath.FromSlash(destPath(rel, p.name, p.goName)))
		info, err := os.Lstat(dest)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return internalErr("checking %q: %v", dest, err)
		}
		if e.isDir && info.IsDir() {
			continue
		}
		if !e.isDir && preserveInPlace(rel) && info.Mode().IsRegular() {
			continue
		}
		return toolsmitherr.New("refusal.target-exists", fmt.Sprintf("%s already exists; refusing to overwrite a skeleton path", dest))
	}
	return nil
}

// validate reproduces contrib/new-tool.sh's validation order exactly (port
// spec §4.2 step 2): name non-empty, name shape, the placeholder name,
// then — after both defaults are resolved — the existing-target refusal.
// Resolving the defaults before the existence check is what makes a caller
// who relies on the default --dir get the same refusal as one who passed
// it explicitly.
func validate(name, targetDir, module string, noGit bool) (params, error) {
	if err := validateName(name); err != nil {
		return params{}, err
	}

	if targetDir == "" {
		// The oracle defaults to `<toolsmith-repo>/../<name>`, a sibling
		// of the repository the script lives in. A binary has no
		// repository to be a sibling of, so the port defaults to
		// `<name>` under the current directory instead. Recorded as D5
		// in engineering/implementation/binary-parity-divergences.md.
		targetDir = name
	}
	if module == "" {
		module = "github.com/procrastivity/" + name
	}

	if _, err := os.Lstat(targetDir); err == nil {
		// Lstat, not Stat: the oracle's guard is `[[ ! -e "$target_dir" ]]`,
		// which is true for a dangling symlink too, and refusing to write
		// through one is the same answer.
		return params{}, toolsmitherr.New("refusal.target-exists",
			fmt.Sprintf("%s already exists; refusing to write into it", targetDir))
	}

	return params{
		name:      name,
		targetDir: targetDir,
		module:    module,
		goName:    strings.ReplaceAll(name, "-", ""),
		upperName: strings.ToUpper(strings.ReplaceAll(name, "-", "_")),
		doGit:     !noGit,
	}, nil
}

// validateForge applies D1 (engineering/implementation/gitlab-forge-decisions.md): the forge is
// named, never detected from the module host. GitLab has no default module,
// because the repository web URL is https://<module> and a made-up host
// would ship a wrong installer URL; so --module is required and must be a
// project path (<host>/<namespace>/<project>, the namespace being one or
// more groups). A github.com module with --forge gitlab is almost surely a
// slip, and the GitLab overlay would point at a host with no GitLab.
var (
	hostPattern = regexp.MustCompile(`^[a-z0-9.-]+$`)
	segPattern  = regexp.MustCompile(`^[A-Za-z0-9._~-]+$`)
)

func validateForge(forge, module string) error {
	if !slices.Contains(knownForges, forge) {
		return toolsmitherr.New("validation.unknown-forge",
			fmt.Sprintf("unknown forge %q; known forges: %s", forge, strings.Join(knownForges, ", ")))
	}
	if forge != "gitlab" {
		return nil
	}
	if module == "" {
		return toolsmitherr.New("validation.forge-module-required",
			"--forge gitlab requires --module <host>/<group>[/<subgroup>]/<project>; the repository web URL is https://<module>")
	}
	host, rest, _ := strings.Cut(module, "/")
	// www.github.com and other subdomains are still GitHub.
	if h := strings.ToLower(host); h == "github.com" || strings.HasSuffix(h, ".github.com") {
		return toolsmitherr.New("validation.forge-module-host",
			fmt.Sprintf("--forge gitlab cannot use a github.com module (%q); pass the GitLab host and project path", module))
	}
	// Go rejects any module path outside these shapes, and the generated
	// tool would then fail `go build`, so refuse here. The host must be
	// lowercase (go.mod would otherwise differ from the web URL's host) and
	// have a dot. A port is not a valid module-path character.
	if strings.Contains(host, ":") {
		return toolsmitherr.New("validation.forge-module-path",
			fmt.Sprintf("--module %q has a port; a Go module path cannot carry a port. Use the port-less host as the module and edit the installer base URL", module))
	}
	segs := strings.Split(rest, "/")
	ok := hostPattern.MatchString(host) && strings.Contains(host, ".") && len(segs) >= 2
	for _, seg := range segs {
		ok = ok && segPattern.MatchString(seg)
	}
	// A .git suffix would put ".git" in the web URL; a /vN major suffix is
	// not detected here (decisions.md Stage 4 lists it as unsupported).
	if !ok || strings.HasSuffix(segs[len(segs)-1], ".git") {
		return toolsmitherr.New("validation.forge-module-path",
			fmt.Sprintf("--module %q cannot form a GitLab project URL; want <host>/<group>[/<subgroup>]/<project> with a lowercase dotted host, path segments of letters, digits and . _ ~ -, no scheme, and no .git suffix", module))
	}
	return nil
}

func validateName(name string) error {
	if name == "" {
		return toolsmitherr.New("validation.missing-name", "a tool name is required")
	}
	if !namePattern.MatchString(name) {
		return toolsmitherr.New("validation.invalid-name",
			fmt.Sprintf("name must be lowercase ASCII letters and digits in hyphen-separated segments, starting with a letter: got %q", name))
	}
	if name == namePlaceholder {
		return toolsmitherr.New("validation.placeholder-name",
			fmt.Sprintf("%q is the placeholder itself; pick a real name", namePlaceholder))
	}
	return nil
}

// renderedFile is one skeleton file with its final destination, mode, and
// contents.
type renderedFile struct {
	rel  string
	dest string
	mode os.FileMode
	data []byte
}

// renderTree substitutes and formats every skeleton file in memory, before
// anything is written or `git init` runs, so a file that fails to render
// leaves nothing behind. The skeleton is small; holding it is cheap.
func renderTree(p params, skel *skeleton) ([]renderedFile, error) {
	var files []renderedFile
	for _, e := range skel.entries {
		if e.isDir {
			continue
		}
		rel := e.rel
		data, err := fs.ReadFile(e.src, rel)
		if err != nil {
			return nil, internalErr("reading skeleton file %q: %v", rel, err)
		}
		mode, err := destMode(e.src, rel, data, e.embedded)
		if err != nil {
			return nil, err
		}
		out, err := render(rel, data, p)
		if err != nil {
			return nil, err
		}
		files = append(files, renderedFile{
			rel:  rel,
			dest: filepath.Join(p.targetDir, filepath.FromSlash(destPath(rel, p.name, p.goName))),
			mode: mode,
			data: out,
		})
	}
	return files, nil
}

// instantiate writes the rendered skeleton out as p.name. It follows the
// oracle's operation order (port spec §4.2) with one structural difference:
// the oracle copies the tree and then renames paths and rewrites contents in
// place, while this writes each file once, straight to its final path with
// its final contents. The result is the same tree; there is no intermediate
// state on disk for a reader to see, and no second pass over files that
// were just written.
func instantiate(p params, files []renderedFile) error {
	for _, f := range files {
		rel, dest, mode, out := f.rel, f.dest, f.mode, f.data
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return internalErr("creating %q: %v", filepath.Dir(dest), err)
		}
		if p.inPlace {
			if preserveInPlace(rel) {
				if info, err := os.Lstat(dest); err == nil {
					if info.Mode().IsRegular() {
						continue
					}
					return toolsmitherr.New("refusal.target-exists", fmt.Sprintf("%s already exists; refusing to overwrite a skeleton path", dest))
				} else if !os.IsNotExist(err) {
					return internalErr("checking %q: %v", dest, err)
				}
			}
			file, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
			if err != nil {
				return internalErr("creating %q: %v", dest, err)
			}
			if _, err := file.Write(out); err != nil {
				_ = file.Close()
				return internalErr("writing %q: %v", dest, err)
			}
			if err := file.Close(); err != nil {
				return internalErr("closing %q: %v", dest, err)
			}
		} else if err := os.WriteFile(dest, out, mode); err != nil {
			return internalErr("writing %q: %v", dest, err)
		}
	}
	return nil
}

// render substitutes the placeholders and, for compiled Go source, formats
// the result. The skeleton's import blocks are sorted for the placeholder
// identifier toolnameerr; a real name (demoapperr) can sort elsewhere, so
// the substituted file would be out of order and fail gofumpt. format.Source
// sorts import specs within each block. Only files ending in .go are
// formatted: templates such as go.mod.tmpl are not Go source. A formatting
// error fails the verb instead of writing a broken file.
func render(rel string, data []byte, p params) ([]byte, error) {
	out := substitute(data, p)
	if !strings.HasSuffix(rel, ".go") {
		return out, nil
	}
	formatted, err := format.Source(out)
	if err != nil {
		return nil, internalErr("formatting generated %q: %v", rel, err)
	}
	return formatted, nil
}

// destPath maps a skeleton-relative path to its path in the instantiated
// tree. It encodes exactly the five renames the oracle performs (port
// spec §4.2 steps 5 and 7), and nothing more.
//
// A general "replace toolname anywhere in the path" rule would produce the
// same answer for today's skeleton, because those are the only paths that
// carry the placeholder. It is not the same rule, though: a skeleton that
// later shipped, say, assets/templates/toolname.md would be renamed by the
// general rule and left alone by the oracle. The explicit table is what the
// oracle does, so the explicit table is what this is.
func destPath(rel, name, goName string) string {
	switch rel {
	case "go.mod.tmpl":
		return "go.mod"
	case "go.sum.tmpl":
		return "go.sum"
	case "internal/toolnameerr/toolnameerr.go":
		return path.Join("internal", goName+"err", goName+"err.go")
	}
	if rest, ok := strings.CutPrefix(rel, "cmd/toolname/"); ok {
		return path.Join("cmd", name, rest)
	}
	if rest, ok := strings.CutPrefix(rel, "internal/toolnameerr/"); ok {
		return path.Join("internal", goName+"err", rest)
	}
	return rel
}

// substitute replaces the longest placeholders first, in one pass. A name
// such as toolname-err may itself contain a placeholder spelling; a series
// of ReplaceAll calls would corrupt the newly inserted identifier. Likewise
// a custom module path must not be rewritten after insertion.
func substitute(data []byte, p params) []byte {
	return []byte(strings.NewReplacer(
		modulePlaceholder, p.module,
		repoPathPlaceholder, repoPath(p.module),
		"toolnameerr", p.goName+"err",
		"toolpkg", p.goName,
		namePlaceholder, p.name,
		envPlaceholder, p.upperName,
	).Replace(string(data)))
}

// repoPath is the owner/repo form of a module path: everything after the
// host. A module with no slash has no host to drop and is returned whole.
// For the default module it gives back "procrastivity/<name>", so the
// default output keeps the spelling it always had.
func repoPath(module string) string {
	if _, rest, ok := strings.Cut(module, "/"); ok {
		return rest
	}
	return module
}

// destMode decides the written file's permissions.
//
// The oracle uses `cp -R`, which copies the source mode verbatim — so its
// output carries whatever bits the skeleton's working copy happens to have,
// group-write included, which is a fact about the developer's umask rather
// than about the tool. What actually matters to an instantiated tree is the
// executable bit: contrib/check-commit-msg and contrib/check-gofumpt are
// hooks, and a tree that ships them non-executable is broken.
//
// Two disk links of the asset chain carry real modes and are trusted
// directly. The embedded link cannot: embed.FS reports every file as 0444,
// so the bit has to be reconstituted, and a shebang is the signal the
// skeleton's own executables carry. TestSkeletonHooksAreExecutable pins
// that this stays true of the shipped skeleton.
func destMode(skeleton fs.FS, rel string, data []byte, embedded bool) (os.FileMode, error) {
	if !embedded {
		info, err := fs.Stat(skeleton, rel)
		if err != nil {
			return 0, internalErr("stat-ing skeleton file %q: %v", rel, err)
		}
		return info.Mode().Perm(), nil
	}
	if bytes.HasPrefix(data, []byte("#!")) {
		return 0o755, nil
	}
	return 0o644, nil
}

// lookPath is a test seam over exec.LookPath (C2.6).
var lookPath = exec.LookPath

// initGitRepo creates the target, runs `git init` in it, and checks that
// git can resolve both an author and a committer identity there, before
// any skeleton file is written. It exists so that a missing identity fails
// up front, not at the commit after the whole tree is on disk
// (evidence/2026-09-11-toolsmith-conformance.md §7).
//
// The identity check runs inside the new repository (`git -C`). Rejected:
// checking from the process's working directory before `git init`. That
// directory's local config can supply an identity the new repository will
// not see (a false pass), and an `includeIf "gitdir:..."` identity matches
// only inside the new repository (a false refusal). Also rejected: checking
// GIT_COMMITTER_IDENT alone, which passes when only the committer is set
// while `git commit` fails on the author.
//
// On a failure, initGitRepo removes the target. That is safe because
// validate refused an existing target, so this call created it.
func initGitRepo(p params, errOut *bytes.Buffer) error {
	if _, err := lookPath("git"); err != nil {
		return toolsmitherr.New("not-found.git",
			"git is not on PATH; install it, or pass --no-git")
	}

	if err := os.MkdirAll(p.targetDir, 0o755); err != nil {
		return internalErr("creating %q: %v", p.targetDir, err)
	}

	initCmd := exec.Command("git", "-C", p.targetDir, "init", "-q", "-b", "main")
	initCmd.Stdout = errOut
	initCmd.Stderr = errOut
	if err := initCmd.Run(); err != nil {
		_ = os.RemoveAll(p.targetDir)
		return toolsmitherr.New("internal.git-failed",
			fmt.Sprintf("git init failed in %s: %v", p.targetDir, err))
	}

	for _, v := range []string{"GIT_AUTHOR_IDENT", "GIT_COMMITTER_IDENT"} {
		var stderr bytes.Buffer
		cmd := exec.Command("git", "-C", p.targetDir, "var", v)
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			_ = os.RemoveAll(p.targetDir)
			return toolsmitherr.New("not-found.git-identity",
				fmt.Sprintf("git has no commit identity for %s (%s); set user.name and user.email, or pass --no-git",
					p.targetDir, lastLine(stderr.String())))
		}
	}
	return nil
}

// lastLine returns the last non-blank line of git's stderr. git explains an
// identity failure over several lines and ends with the specific cause, and
// the error message must stay one line (C2.5's human line).
func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

// commitGit makes the first commit in the repository initGitRepo created.
// Both of git's streams go to stderr, never to the verb's stdout: the
// oracle (port spec §4.2 step 8) lets git inherit the script's stdout, but
// C2.1 makes stdout the verb's own, and -q means a successful run writes
// nothing to either stream anyway. Port spec §5.2 already records that
// git's silence is not hermetically guaranteed.
//
// A failure here is internal.git-failed (exit 4): initGitRepo already
// proved that git runs and has an identity in this repository, so the
// failure is unexpected (C2.5).
func commitGit(p params, errOut *bytes.Buffer) error {
	steps := [][]string{
		{"add", "-A"},
		{"commit", "-q", "-m", "chore: instantiate " + p.name + " from the toolsmith skeleton"},
	}
	for _, args := range steps {
		cmd := exec.Command("git", append([]string{"-C", p.targetDir}, args...)...)
		cmd.Stdout = errOut
		cmd.Stderr = errOut
		if err := cmd.Run(); err != nil {
			return toolsmitherr.New("internal.git-failed",
				fmt.Sprintf("git %s failed in %s: %v", strings.Join(args, " "), p.targetDir, err))
		}
	}
	return nil
}

func internalErr(format string, args ...any) error {
	return toolsmitherr.New("internal.instantiate", fmt.Sprintf(format, args...))
}

// skeleton is the merged file set `new` renders: the shared tree with one
// forge's overlay laid on top. It is a list, not an fs.FS, because the two
// layers resolve through the asset chain separately (an override of
// _skeleton does not shadow _forge/<forge>), so a file's bytes and its mode
// have to be read from the layer that owns it.
type skeleton struct {
	entries []skeletonEntry
	// overrideShadowsForge is true when _skeleton came from a user override
	// and the forge overlay did not: the override may carry copies of files
	// that moved into the overlay, which the shipped overlay now wins over.
	overrideShadowsForge bool
}

// skeletonEntry is one path of the merged tree and the layer that owns it.
type skeletonEntry struct {
	rel   string
	isDir bool
	src   fs.FS
	// embedded is per layer, not per tree: only a layer read from embed.FS
	// has lost its modes, and destMode must trust the disk modes of the
	// other (an override of one layer beside an embedded other).
	embedded bool
}

// skeletonTree resolves the shared skeleton and the overlay for forge
// through the asset chain and merges them. The oracle's equivalent
// is a single `[[ -d "$repo/assets/_skeleton" ]]` against the repository it
// lives in (port spec §2.2); a binary has no repository, so the chain is
// what stands in for it (C5.1, D6 in engineering/implementation/binary-parity-divergences.md).
//
// An unknown forge is a validation error and is checked first, so it cannot
// read as a missing asset. A file in the overlay replaces the shared file at
// the same path; a directory in either layer is one directory in the result.
// A path that is a file in one layer and a directory in the other is a build
// defect and fails loudly rather than picking one.
//
// The missing-asset errors are internal.*, not not-found.* (C2.5).
// asset.Tree returns an override or shipped-default directory whenever one
// exists and falls through when it does not, so no user action reaches
// them: they fire only when the embedded fallback lacks the tree, which a
// correct build cannot produce.
func skeletonTree(forge string) (*skeleton, error) {
	if !slices.Contains(knownForges, forge) {
		return nil, toolsmitherr.New("validation.unknown-forge",
			fmt.Sprintf("unknown forge %q; known forges: %s", forge, strings.Join(knownForges, ", ")))
	}
	base, baseSource, err := asset.Tree(skeletonPrefix)
	if err != nil {
		return nil, toolsmitherr.New("internal.skeleton-missing", "skeleton not found: "+err.Error())
	}
	over, overSource, err := asset.Tree(path.Join(forgePrefix, forge))
	if err != nil {
		return nil, toolsmitherr.New("internal.skeleton-missing", "forge overlay not found: "+err.Error())
	}

	byPath := map[string]skeletonEntry{}
	for _, l := range []struct {
		fs       fs.FS
		embedded bool
	}{{base, baseSource == asset.SourceEmbedded}, {over, overSource == asset.SourceEmbedded}} {
		layer := l.fs
		err := fs.WalkDir(layer, ".", func(rel string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if rel == "." {
				return nil
			}
			if prev, ok := byPath[rel]; ok && prev.isDir != d.IsDir() {
				return internalErr("skeleton path %q is a file in one layer and a directory in the other", rel)
			}
			byPath[rel] = skeletonEntry{rel: rel, isDir: d.IsDir(), src: layer, embedded: l.embedded}
			return nil
		})
		if err != nil {
			var te *toolsmitherr.Error
			if errors.As(err, &te) {
				return nil, err
			}
			return nil, internalErr("walking skeleton: %v", err)
		}
	}
	entries := make([]skeletonEntry, 0, len(byPath))
	for _, e := range byPath {
		entries = append(entries, e)
	}
	slices.SortFunc(entries, func(a, b skeletonEntry) int { return strings.Compare(a.rel, b.rel) })
	return &skeleton{
		entries:              entries,
		overrideShadowsForge: baseSource == asset.SourceOverride && overSource != asset.SourceOverride,
	}, nil
}
