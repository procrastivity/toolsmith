package harness

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/procrastivity/toolsmith/internal/manifest"
)

func TestRemoveRetired(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "tree")
	outside := filepath.Join(base, "outside")
	put := func(p, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sum := manifest.Checksum([]byte("x"))
	stamp := manifest.Stamp{SchemaVersion: manifest.SchemaVersion, Files: map[string]string{}}
	for _, p := range []string{"kept.md", "gone/deep/retired.md", "shared/retired.md", "edited.md", "absent.md", "../outside/victim.md", "link/victim.md"} {
		stamp.Files[p] = sum
	}
	for _, p := range []string{"kept.md", "gone/deep/retired.md", "shared/retired.md"} {
		put(filepath.Join(dir, p), "x")
	}
	put(filepath.Join(dir, "edited.md"), "mine")
	put(filepath.Join(dir, "shared", "added.md"), "x")
	put(filepath.Join(outside, "victim.md"), "x")
	if err := os.Symlink(outside, filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{"kept.md": []byte("new")}

	// No stamp, a stamp that does not parse, and one from another schema all
	// give no authority to remove anything.
	check := func(when string, want map[string]bool) {
		t.Helper()
		if err := RemoveRetired(dir, files); err != nil {
			t.Fatalf("%s: %v", when, err)
		}
		for p, exists := range want {
			if _, err := os.Lstat(filepath.Join(dir, p)); (err == nil) != exists {
				t.Errorf("%s: %s exists = %v, want %v", when, p, err == nil, exists)
			}
		}
	}
	all := map[string]bool{"kept.md": true, "gone/deep/retired.md": true, "shared/retired.md": true, "edited.md": true}
	check("no stamp", all)
	put(filepath.Join(dir, manifest.StampFileName), "{")
	check("unparseable stamp", all)
	other := stamp
	other.SchemaVersion++
	if err := manifest.WriteStamp(dir, other); err != nil {
		t.Fatal(err)
	}
	check("other schema", all)

	if err := manifest.WriteStamp(dir, stamp); err != nil {
		t.Fatal(err)
	}
	check("valid stamp", map[string]bool{
		"kept.md": true, "gone": false, "shared/retired.md": false, "shared/added.md": true,
		"edited.md": true, "link/victim.md": true, "../outside/victim.md": true,
	})
}
