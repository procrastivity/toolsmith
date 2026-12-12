package cli_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestSkeletonShippedBytes(t *testing.T) {
	const name = "_skeleton/go.mod.tmpl"
	root := t.TempDir()
	for _, dir := range []string{"toolsmith", ".toolsmith/assets"} {
		file := filepath.Join(root, dir, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("override"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	env := []string{"XDG_CONFIG_HOME=" + root}
	r := run(t, env, "manifest", "--json")
	var m struct {
		Assets []struct{ Path, SHA256 string }
	}
	if err := json.Unmarshal([]byte(r.stdout), &m); err != nil {
		t.Fatal(err)
	}
	for _, a := range m.Assets {
		if a.Path != name {
			continue
		}
		r = run(t, env, "skeleton", name, "--project-root", root)
		if r.exitCode != 0 || r.stderr != "" || fmt.Sprintf("%x", sha256.Sum256([]byte(r.stdout))) != a.SHA256 {
			t.Fatalf("skeleton %s: want manifest bytes, got %+v", name, r)
		}
		return
	}
	t.Fatalf("manifest missing %s", name)
}

func TestSkeletonExactPath(t *testing.T) {
	for _, name := range []string{"_skeleton/internal", "_skeleton/missing", "_skeleton/../agent-guidance.md", "_skeleton//Makefile", "playbook/intake.md", "Makefile"} {
		r := run(t, nil, "skeleton", name, "--json")
		if r.exitCode != 1 || r.stdout != "" || parseErrorEnvelope(t, r.stderr).Error.Code != "not-found.skeleton" {
			t.Errorf("skeleton %q: %+v", name, r)
		}
	}
}
