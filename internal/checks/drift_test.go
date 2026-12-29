package checks

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/spf13/cobra"

	"github.com/procrastivity/toolsmith/internal/buildinfo"
	"github.com/procrastivity/toolsmith/internal/harness"
	"github.com/procrastivity/toolsmith/internal/harness/claudecode"
	"github.com/procrastivity/toolsmith/internal/manifest"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestHarnessTargets_Drift(t *testing.T) {
	const (
		forced  = "toolsmith install claude-code --force "
		destroy = forced + "(this destroys the edits)"
		unowned = forced + "(this overwrites files that toolsmith did not write)"
		stamp   = forced + "(this replaces the stamp and writes the files again, so any edits in them are lost)"
	)
	for _, tc := range []struct {
		name   string
		damage func(t *testing.T, dir string)
		notes  []string // each after the target folder
		kept   []string // the leftovers that the fix names, likewise
		fix    string   // the command of the fix
	}{
		{
			name:   "edited",
			damage: func(t *testing.T, dir string) { write(t, filepath.Join(dir, "SKILL.md"), "x\n") },
			notes:  []string{"/SKILL.md was edited"},
			fix:    destroy,
		},
		{
			name: "deleted",
			damage: func(t *testing.T, dir string) {
				if err := os.Remove(filepath.Join(dir, "SKILL.md")); err != nil {
					t.Fatal(err)
				}
			},
			notes: []string{"/SKILL.md was deleted"},
			fix:   destroy,
		},
		{
			name:   "stray file",
			damage: func(t *testing.T, dir string) { write(t, filepath.Join(dir, "a", "notes.txt"), "x\n") },
			notes:  []string{"/a was added; --force does not remove it"},
			kept:   []string{"/a"},
			fix:    destroy,
		},
		{
			name: "folder in place of a file",
			damage: func(t *testing.T, dir string) {
				if err := os.Remove(filepath.Join(dir, "SKILL.md")); err != nil {
					t.Fatal(err)
				}
				write(t, filepath.Join(dir, "SKILL.md", "x"), "x\n")
			},
			notes: []string{"/SKILL.md is a folder; --force does not remove it"},
			kept:  []string{"/SKILL.md"},
			fix:   destroy,
		},
		{
			name: "unowned folder",
			damage: func(t *testing.T, dir string) {
				if err := os.Remove(filepath.Join(dir, ".toolsmith-manifest-stamp.json")); err != nil {
					t.Fatal(err)
				}
				write(t, filepath.Join(dir, "foreign.txt"), "x\n")
			},
			notes: []string{"/.claude-plugin/plugin.json was not written by toolsmith", "/SKILL.md was not written by toolsmith", "/foreign.txt was not written by toolsmith; --force does not remove it"},
			kept:  []string{"/foreign.txt"},
			fix:   unowned,
		},
		{
			name: "unowned generated file only",
			damage: func(t *testing.T, dir string) {
				if err := os.Remove(filepath.Join(dir, ".toolsmith-manifest-stamp.json")); err != nil {
					t.Fatal(err)
				}
			},
			notes: []string{"/.claude-plugin/plugin.json was not written by toolsmith", "/SKILL.md was not written by toolsmith"},
			fix:   unowned,
		},
		{
			name: "plain file",
			damage: func(t *testing.T, dir string) {
				if err := os.RemoveAll(dir); err != nil {
					t.Fatal(err)
				}
				write(t, dir, "x\n")
			},
			notes: []string{" is not a folder; --force does not remove it"},
			kept:  []string{""},
			fix:   unowned,
		},
		{
			name:   "incompatible",
			damage: func(t *testing.T, dir string) { write(t, filepath.Join(dir, ".toolsmith-manifest-stamp.json"), "x") },
			notes:  []string{" has a stamp that toolsmith cannot use"},
			fix:    stamp,
		},
		{
			name: "incompatible with a stray file",
			damage: func(t *testing.T, dir string) {
				write(t, filepath.Join(dir, ".toolsmith-manifest-stamp.json"), "x")
				write(t, filepath.Join(dir, "notes.txt"), "x\n")
			},
			notes: []string{" has a stamp that toolsmith cannot use", "/notes.txt is not a file of this toolsmith version; --force does not remove it"},
			kept:  []string{"/notes.txt"},
			fix:   stamp,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, build := newFixture(t)
			dir := installClean(t, root, build)
			tc.damage(t, dir)

			findings, _, err := HarnessTargets(root, build)
			if err != nil {
				t.Fatalf("HarnessTargets: %v", err)
			}
			if len(findings) != 1 {
				t.Fatalf("findings = %+v, want one", findings)
			}
			f := findings[0]
			var want []string
			for _, n := range tc.notes {
				want = append(want, dir+n)
			}
			if !slices.Equal(f.Notes, want) {
				t.Errorf("notes = %q, want %q", f.Notes, want)
			}
			fix := tc.fix
			if len(tc.kept) > 0 {
				fix = "first remove by hand:\n"
				for _, k := range tc.kept {
					fix += "  " + dir + k + "\n"
				}
				fix += "then run:\n" + tc.fix
			}
			if f.Fix != fix {
				t.Errorf("fix = %q, want %q", f.Fix, fix)
			}
			if f.Harness != claudecode.Name || len(f.Paths) != len(tc.notes) {
				t.Errorf("finding = %+v, want harness and %d paths", f, len(tc.notes))
			}

			// The fix must repair the whole target when followed (C4.7).
			for _, k := range tc.kept {
				if err := os.RemoveAll(dir + k); err != nil {
					t.Fatal(err)
				}
			}
			installClean(t, root, build)
			findings, targets, err := HarnessTargets(root, build)
			if err != nil {
				t.Fatal(err)
			}
			if got := findTarget(t, targets, claudecode.Name).State; got != harness.Current || len(findings) != 0 {
				t.Errorf("after the fix: state = %q, findings = %+v, want current and none", got, findings)
			}
		})
	}
}

// stampExtra makes p look like a file that an earlier release generated: it is
// on disk and in the stamp, and this binary does not generate it.
func stampExtra(t *testing.T, dir, p, content string) {
	t.Helper()
	write(t, filepath.Join(dir, filepath.FromSlash(p)), content)
	stamp, ok, err := manifest.ReadStamp(dir)
	if err != nil || !ok {
		t.Fatalf("ReadStamp: ok=%v err=%v", ok, err)
	}
	stamp.Files[p] = manifest.Checksum([]byte(content))
	if err := manifest.WriteStamp(dir, stamp); err != nil {
		t.Fatal(err)
	}
}

// A plain install repairs a stale tree with a retired file, and an edited
// retired file is a leftover that the fix names.
func TestHarnessTargets_RetiredFile(t *testing.T) {
	state := func(t *testing.T, root *cobra.Command, build buildinfo.Info) (harness.State, []Finding) {
		t.Helper()
		findings, targets, err := HarnessTargets(root, build)
		if err != nil {
			t.Fatal(err)
		}
		return findTarget(t, targets, claudecode.Name).State, findings
	}

	t.Run("unedited", func(t *testing.T) {
		root, build := newFixture(t)
		dir := installClean(t, root, build)
		stampExtra(t, dir, "old/a.md", "a\n")
		s, findings := state(t, root, build)
		if s != harness.Stale || len(findings) != 1 || findings[0].Fix != "toolsmith install claude-code" {
			t.Fatalf("state = %q, findings = %+v, want stale with the plain install", s, findings)
		}
		if want := []string{filepath.Join(dir, "old", "a.md")}; !slices.Equal(findings[0].Paths, want) {
			t.Errorf("paths = %q, want %q", findings[0].Paths, want)
		}
		installClean(t, root, build)
		if s, findings := state(t, root, build); s != harness.Current || len(findings) != 0 {
			t.Errorf("after install: state = %q, findings = %+v, want current", s, findings)
		}
		if _, err := os.Stat(filepath.Join(dir, "old")); !os.IsNotExist(err) {
			t.Errorf("the empty folder is still there: %v", err)
		}
	})

	t.Run("edited", func(t *testing.T) {
		root, build := newFixture(t)
		dir := installClean(t, root, build)
		stampExtra(t, dir, "old/a.md", "a\n")
		stampExtra(t, dir, "old/b.md", "b\n")
		edited := filepath.Join(dir, "old", "a.md")
		write(t, edited, "mine\n")
		s, findings := state(t, root, build)
		fix := findings[len(findings)-1].Fix
		want := "first remove by hand:\n  " + edited + "\nthen run:\ntoolsmith install claude-code --force (this destroys the edits)"
		if s != harness.Modified || fix != want {
			t.Fatalf("state = %q, fix = %q, want modified and %q", s, fix, want)
		}
		// install alone keeps the edit.
		installClean(t, root, build)
		if b, err := os.ReadFile(edited); err != nil || string(b) != "mine\n" {
			t.Errorf("the edited file: %q, %v, want it kept", b, err)
		}
		if err := os.Remove(edited); err != nil {
			t.Fatal(err)
		}
		installClean(t, root, build)
		if err := os.Remove(filepath.Join(dir, "old")); err != nil && !os.IsNotExist(err) {
			t.Errorf("the unedited retired file is still there: %v", err)
		}
		if s, _ := state(t, root, build); s != harness.Current {
			t.Errorf("after the fix: state = %q, want current", s)
		}
	})
}

// The new fields are optional, and the old ones keep their names.
func TestFinding_JSON(t *testing.T) {
	b, err := json.Marshal(Finding{Code: "c", Message: "m", Notes: []string{"n"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := string(b); got != `{"code":"c","message":"m"}` {
		t.Errorf("JSON = %s", got)
	}
}
