package new_test

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

type ownershipApp struct {
	name, binary, dir string
}

func buildOwnershipApp(t *testing.T, name string, faults bool) ownershipApp {
	t.Helper()
	parent := t.TempDir()
	dir := filepath.Join(parent, name)
	_, stderr, exit := runBin(t, parent, hermeticEnv(t, nil), "new", name, "--dir", dir, "--module", "example.com/"+name, "--no-git")
	if exit != 0 {
		t.Fatalf("generate %s: %d %s", name, exit, stderr)
	}
	fixture, err := os.ReadFile(filepath.Join(repoRootDir(), "internal/verbs/new/testdata/ownership/target.go.txt"))
	if err != nil {
		t.Fatal(err)
	}
	writeFixtureFile(t, filepath.Join(dir, "internal/harness/registry/fixture.go"), []byte(strings.ReplaceAll(string(fixture), "APP", name)))
	if faults {
		fixture, err = os.ReadFile(filepath.Join(repoRootDir(), "internal/verbs/new/testdata/ownership/fault.go.txt"))
		if err != nil {
			t.Fatal(err)
		}
		writeFixtureFile(t, filepath.Join(dir, "internal/harness/fixture.go"), fixture)
		p := filepath.Join(dir, "internal/harness/operation.go")
		source, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		text := string(source)
		for _, hook := range []struct{ old, name string }{
			{"\tif err := t.execute(op); err != nil {", "pending"},
			{"\treturn syncDir(t.Dir)\n", "cleanup"},
			{"\t\t} else if err := removeFile(p); err != nil {", "write"},
			{"\t}\n\t// Verify the full boundary", "member"},
			{"\t\tfor _, c := range t.Components {\n\t\t\tif c.Kind == Tree {", "receipt-remove"},
			{"\t} else {\n\t\tif err := removeFile(filepath.Join(t.Dir, manifest.StampFileName));", "receipt-write"},
		} {
			if strings.Count(text, hook.old) != 1 {
				t.Fatalf("instrumentation boundary %q not unique", hook.name)
			}
			// write is inside the successful write branch, member after each
			// full member loop is instrumented separately below.
			insertion := "\tif err := fixtureBoundary(\"" + hook.name + "\"); err != nil { return err }\n"
			if hook.name == "pending" || hook.name == "cleanup" {
				insertion = strings.Replace(insertion, "return err", "return incomplete(p, err)", 1)
			}
			if hook.name == "member" {
				continue
			}
			text = strings.Replace(text, hook.old, insertion+hook.old, 1)
		}
		// Inject after each member, including retirement/removal, rather than
		// only after the complete loop. Nothing changes in production sources.
		text = strings.Replace(text, "\t}\n\t// Verify the full boundary", "\t\tif err := fixtureBoundary(\"member\"); err != nil { return err }\n\t}\n\t// Verify the full boundary", 1)
		writeFixtureFile(t, p, []byte(text))
	}
	binary := filepath.Join(parent, name+"-bin")
	cmd := exec.Command("go", "build", "-ldflags", "-X main.version=fixture-v1", "-o", binary, "./cmd/"+name)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build fixture: %v\n%s", err, out)
	}
	return ownershipApp{name, binary, dir}
}

func ownershipEnv(t *testing.T, root string, extra map[string]string) []string {
	t.Helper()
	values := map[string]string{"HOME": filepath.Join(root, "home"), "XDG_CONFIG_HOME": filepath.Join(root, "config"), "XDG_DATA_HOME": filepath.Join(root, "data"), "XDG_STATE_HOME": filepath.Join(root, "state"), "CONTENT": "v1", "MEMBERSHIP": "", "BAD_PLAN": "", "SHARED_ROOT": "", "FAIL_AT": "", "FAIL_NUMBER": "", "CRASH": "", "BLOCK_AT": "", "BLOCK_MARKER": "", "ADDED": ""}
	for k, v := range extra {
		values[k] = v
	}
	return hermeticEnv(t, values)
}

func (a ownershipApp) run(t *testing.T, root string, extra map[string]string, args ...string) generatedResult {
	t.Helper()
	return runGenerated(t, a.binary, a.dir, ownershipEnv(t, root, extra), append(args, "--json")...)
}

func expectOwnership(t *testing.T, result generatedResult, exit int, contains string) {
	t.Helper()
	if result.exitCode != exit || !strings.Contains(result.stdout+result.stderr, contains) {
		t.Fatalf("want exit=%d containing %q, got exit=%d stdout=%s stderr=%s", exit, contains, result.exitCode, result.stdout, result.stderr)
	}
}

func readOwnership(t *testing.T, p string) []byte {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func fragment(root, name string) string {
	return filepath.Join(root, "config/loader/config.d", name+".yaml")
}

func receipt(root, name string) string {
	return filepath.Join(root, "state", name, "install/shared", "."+name+"-manifest-stamp.json")
}

func assertOwnershipState(t *testing.T, a ownershipApp, root string, extra map[string]string, state string) generatedResult {
	t.Helper()
	r := a.run(t, root, extra, "doctor")
	exit := 0
	if state == "incompatible" {
		exit = 1
	}
	expectOwnership(t, r, exit, `"state":"`+state+`"`)
	var report struct {
		Targets []struct {
			State      string
			Components []struct{ ID, State string }
		}
	}
	if err := json.Unmarshal([]byte(r.stdout), &report); err != nil {
		t.Fatal(err)
	}
	// Plan N has two components; the ADDED control compiles plan N+1 with four.
	components := 2
	if extra["ADDED"] != "" {
		components = 4
	}
	if len(report.Targets) != 1 || report.Targets[0].State != state || state != "incompatible" && len(report.Targets[0].Components) != components {
		t.Fatalf("wrong component report: %s", r.stdout)
	}
	return r
}

func TestGeneratedSharedOwnership(t *testing.T) {
	a := buildOwnershipApp(t, "ownera", false)
	b := buildOwnershipApp(t, "ownerb", false)
	root := t.TempDir()
	neighbor := fragment(root, "unrelated")
	writeFixtureFile(t, neighbor, []byte("unrelated bytes"))
	if err := os.Symlink("/nonexistent-neighbor", filepath.Join(filepath.Dir(neighbor), "ignored-link")); err != nil {
		t.Fatal(err)
	}
	assertOwnershipState(t, a, root, nil, "missing")
	expectOwnership(t, a.run(t, root, nil, "install", "shared"), 0, "installed")
	expectOwnership(t, b.run(t, root, nil, "install"), 0, "installed") // bare registry dispatch
	beforeB := readOwnership(t, fragment(root, b.name))
	for _, p := range []string{fragment(root, a.name), receipt(root, a.name), filepath.Join(root, "data", a.name, "skill/nested/skill.txt")} {
		info, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		old := readOwnership(t, p)
		expectOwnership(t, a.run(t, root, nil, "install", "shared"), 0, "current")
		// Attribution is deliberately not a freshness test.
		if p == receipt(root, a.name) {
			var doc map[string]any
			if err := json.Unmarshal(old, &doc); err != nil {
				t.Fatal(err)
			}
			doc["toolVersion"] = "different-version"
			changed, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			writeFixtureFile(t, p, changed)
			old = changed
			info, err = os.Stat(p)
			if err != nil {
				t.Fatal(err)
			}
		}
		expectOwnership(t, a.run(t, root, nil, "install", "shared", "--force"), 0, "current")
		now, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if !info.ModTime().Equal(now.ModTime()) || !bytes.Equal(old, readOwnership(t, p)) {
			t.Fatalf("current install rewrote %s", p)
		}
	}
	// A genuinely different executable version with identical rendered output
	// must also keep every receipt byte and timestamp unchanged.
	newBinary := filepath.Join(filepath.Dir(a.binary), "version-two")
	build := exec.Command("go", "build", "-ldflags", "-X main.version=fixture-v2", "-o", newBinary, "./cmd/"+a.name)
	build.Dir = a.dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("version-only build: %v %s", err, out)
	}
	oldReceipt := readOwnership(t, receipt(root, a.name))
	info, err := os.Stat(receipt(root, a.name))
	if err != nil {
		t.Fatal(err)
	}
	a2 := a
	a2.binary = newBinary
	expectOwnership(t, a2.run(t, root, nil, "version"), 0, "fixture-v2")
	expectOwnership(t, a2.run(t, root, nil, "install", "shared"), 0, "current")
	now, err := os.Stat(receipt(root, a.name))
	if err != nil {
		t.Fatal(err)
	}
	if !info.ModTime().Equal(now.ModTime()) || !bytes.Equal(oldReceipt, readOwnership(t, receipt(root, a.name))) {
		t.Fatal("version-only executable rewrote receipt")
	}
	writeFixtureFile(t, neighbor, []byte("neighbor independently edited"))
	writeFixtureFile(t, fragment(root, b.name), []byte("B independently edited"))
	assertOwnershipState(t, a, root, nil, "current")
	if err := os.Remove(fragment(root, b.name)); err != nil {
		t.Fatal(err)
	}
	assertOwnershipState(t, a, root, nil, "current")
	writeFixtureFile(t, fragment(root, b.name), beforeB)
	upgrade := map[string]string{"CONTENT": "v2"}
	assertOwnershipState(t, a, root, upgrade, "stale")
	expectOwnership(t, a.run(t, root, upgrade, "install", "shared"), 0, "installed")
	if got := string(readOwnership(t, fragment(root, a.name))); got != "ownera fragment v2" {
		t.Fatal(got)
	}
	writeFixtureFile(t, fragment(root, a.name), []byte("edited"))
	assertOwnershipState(t, a, root, upgrade, "modified")
	expectOwnership(t, a.run(t, root, upgrade, "install", "shared"), 3, "disk versus receipt")
	expectOwnership(t, a.run(t, root, nil, "uninstall", "shared"), 3, "uninstall has no --force")
	expectOwnership(t, a.run(t, root, upgrade, "install", "shared", "--force"), 0, "installed")
	if err := os.Remove(fragment(root, a.name)); err != nil {
		t.Fatal(err)
	}
	assertOwnershipState(t, a, root, upgrade, "modified")
	expectOwnership(t, a.run(t, root, nil, "uninstall", "shared"), 3, "removed")
	expectOwnership(t, a.run(t, root, upgrade, "install", "shared", "--force"), 0, "installed")
	// Two independent faults must survive summary precedence.
	add := map[string]string{"CONTENT": "v3", "MEMBERSHIP": "add"}
	writeFixtureFile(t, filepath.Join(root, "config/loader/config.d/ownera-extra.yaml"), []byte("foreign extra"))
	writeFixtureFile(t, filepath.Join(root, "data/ownera/skill/nested/skill.txt"), []byte("skill edit"))
	r := assertOwnershipState(t, a, root, add, "unowned_conflict")
	for _, want := range []string{"ownera-extra.yaml", "skill.txt", "desired versus receipt", "disk versus receipt", `"state":"modified"`} {
		if !strings.Contains(r.stdout, want) {
			t.Fatalf("missing %s: %s", want, r.stdout)
		}
	}
	expectOwnership(t, a.run(t, root, add, "install", "shared"), 3, "refusal.unowned-harness-target")
	expectOwnership(t, a.run(t, root, add, "install", "shared", "--force"), 0, "installed")
	assertOwnershipState(t, b, root, nil, "current")
	expectOwnership(t, a.run(t, root, nil, "uninstall", "shared"), 0, "shared")
	if _, err := os.Stat(filepath.Dir(neighbor)); err != nil {
		t.Fatal("shared root removed", err)
	}
	if !bytes.Equal(beforeB, readOwnership(t, fragment(root, b.name))) || string(readOwnership(t, neighbor)) != "neighbor independently edited" {
		t.Fatal("neighbor changed")
	}
	if _, err := os.Stat(receipt(root, a.name)); !os.IsNotExist(err) {
		t.Fatal("receipt remains", err)
	}
	expectOwnership(t, b.run(t, root, nil, "uninstall", "shared"), 0, "shared")
	// Even identical desired bytes are foreign without a receipt.
	writeFixtureFile(t, fragment(root, a.name), []byte("ownera fragment v1"))
	assertOwnershipState(t, a, root, nil, "unowned_conflict")
	expectOwnership(t, a.run(t, root, nil, "install", "shared"), 3, "--force")
	expectOwnership(t, a.run(t, root, nil, "install", "shared", "--force"), 0, "installed")
}

func TestGeneratedOwnershipBoundaries(t *testing.T) {
	a := buildOwnershipApp(t, "scopeapp", false)
	for _, bad := range []string{"traversal", "absolute", "output", "overlap", "member-overlap", "duplicate"} {
		t.Run(bad, func(t *testing.T) {
			root := t.TempDir()
			expectOwnership(t, a.run(t, root, map[string]string{"BAD_PLAN": bad}, "install", "shared", "--force"), 3, "refusal.path-scope-conflict")
			if _, err := os.Stat(fragment(root, a.name)); !os.IsNotExist(err) {
				t.Fatal("invalid plan mutated output", err)
			}
		})
	}
	for _, location := range []string{"destination", "ancestor", "receipt"} {
		t.Run("symlink-"+location, func(t *testing.T) {
			root := t.TempDir()
			outside := filepath.Join(t.TempDir(), "outside")
			writeFixtureFile(t, outside, []byte("external"))
			p := fragment(root, a.name)
			if location == "ancestor" {
				p = filepath.Dir(p)
				outside = filepath.Dir(outside)
			}
			if location == "receipt" {
				p = receipt(root, a.name)
			}
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(outside, p); err != nil {
				t.Fatal(err)
			}
			expectOwnership(t, a.run(t, root, nil, "install", "shared", "--force"), 3, "path-scope-conflict")
		})
	}
	t.Run("all-path-conflicts-and-drift", func(t *testing.T) {
		root := t.TempDir()
		expectOwnership(t, a.run(t, root, nil, "install", "shared"), 0, "installed")
		if err := os.Remove(fragment(root, a.name)); err != nil {
			t.Fatal(err)
		}
		outside := filepath.Join(t.TempDir(), "external")
		writeFixtureFile(t, outside, []byte("external sentinel"))
		if err := os.Symlink(outside, fragment(root, a.name)); err != nil {
			t.Fatal(err)
		}
		extra := filepath.Join(root, "config/loader/config.d/scopeapp-extra.yaml")
		if err := os.Symlink(outside, extra); err != nil {
			t.Fatal(err)
		}
		writeFixtureFile(t, filepath.Join(root, "data/scopeapp/skill/nested/skill.txt"), []byte("edited skill"))
		r := a.run(t, root, map[string]string{"MEMBERSHIP": "add"}, "doctor")
		expectOwnership(t, r, 1, "refusal.path-scope-conflict")
		if strings.Count(r.stdout, `"code":"refusal.path-scope-conflict"`) != 2 || !strings.Contains(r.stdout, "skill.txt") {
			t.Fatal("doctor hid a fault", r.stdout)
		}
		expectOwnership(t, a.run(t, root, nil, "uninstall", "shared"), 3, "path-scope-conflict")
		if string(readOwnership(t, outside)) != "external sentinel" {
			t.Fatal("symlink target changed")
		}
	})
	root := t.TempDir()
	expectOwnership(t, a.run(t, root, nil, "install", "shared"), 0, "installed")
	old := readOwnership(t, receipt(root, a.name))
	for _, corrupt := range []string{"malformed", "owner", "format", "root", "scope", "kind"} {
		t.Run("receipt-"+corrupt, func(t *testing.T) {
			var doc map[string]any
			if err := json.Unmarshal(old, &doc); err != nil {
				t.Fatal(err)
			}
			component := doc["components"].([]any)[0].(map[string]any)
			switch corrupt {
			case "owner":
				doc["tool"] = "someone-else"
			case "format":
				doc["format"] = 999
			case "root":
				component["root"] = filepath.Join(root, "different")
			case "scope":
				component["files"].(map[string]any)["neighbor.yaml"] = strings.Repeat("a", 64)
			case "kind":
				component["kind"] = "tree"
			}
			data, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			if corrupt == "malformed" {
				data = []byte("{")
			}
			writeFixtureFile(t, receipt(root, a.name), data)
			assertOwnershipState(t, a, root, nil, "incompatible")
			expectOwnership(t, a.run(t, root, nil, "install", "shared", "--force"), 3, "reconcile")
			expectOwnership(t, a.run(t, root, nil, "uninstall", "shared"), 3, "incompatible")
			if got := string(readOwnership(t, fragment(root, a.name))); got != "scopeapp fragment v1" {
				t.Fatal("bad receipt mutated output", got)
			}
		})
	}
	writeFixtureFile(t, receipt(root, a.name), old)
	newRoot := map[string]string{"SHARED_ROOT": filepath.Join(root, "elsewhere")}
	assertOwnershipState(t, a, root, newRoot, "incompatible")
	expectOwnership(t, a.run(t, root, newRoot, "install", "shared", "--force"), 3, "binding")
	t.Run("state-fallback", func(t *testing.T) {
		root := t.TempDir()
		extra := map[string]string{"XDG_STATE_HOME": ""}
		expectOwnership(t, a.run(t, root, extra, "install", "shared"), 0, "installed")
		p := filepath.Join(root, "home/.local/state", a.name, "install/shared", "."+a.name+"-manifest-stamp.json")
		info, err := os.Stat(p)
		if err != nil || info.Mode().Perm() != 0o600 {
			t.Fatalf("private fallback receipt: %v %v", info, err)
		}
		assertOwnershipState(t, a, root, extra, "current")
		expectOwnership(t, a.run(t, root, extra, "uninstall", "shared"), 0, "shared")
	})
}

// The fix that doctor gives for a component target must repair it when
// followed (C4.7), in --json and in the text.
func TestGeneratedOwnershipDoctorFix(t *testing.T) {
	a := buildOwnershipApp(t, "fixapp", false)
	for _, tc := range []struct {
		state  string
		env    map[string]string
		damage func(t *testing.T, root string)
		note   string
	}{
		{state: "stale", env: map[string]string{"CONTENT": "v2"}, damage: func(*testing.T, string) {}},
		{state: "modified", damage: func(t *testing.T, root string) {
			writeFixtureFile(t, fragment(root, a.name), []byte("edited"))
			writeFixtureFile(t, filepath.Join(root, "data", a.name, "skill/added.txt"), []byte("added"))
		}, note: "skill/added.txt (added)"},
		{state: "unowned_conflict", damage: func(t *testing.T, root string) {
			if err := os.Remove(receipt(root, a.name)); err != nil {
				t.Fatal(err)
			}
		}, note: a.name + ".yaml (added)"},
	} {
		t.Run(tc.state, func(t *testing.T) {
			root := t.TempDir()
			expectOwnership(t, a.run(t, root, nil, "install", "shared"), 0, "installed")
			tc.damage(t, root)
			r := assertOwnershipState(t, a, root, tc.env, tc.state)
			var report struct {
				Findings []struct{ Code, Harness, Component, Fix string }
			}
			if err := json.Unmarshal([]byte(r.stdout), &report); err != nil {
				t.Fatal(err)
			}
			if len(report.Findings) == 0 {
				t.Fatal("no findings", r.stdout)
			}
			fix := report.Findings[0].Fix
			for _, f := range report.Findings {
				if f.Harness != "shared" || f.Component == "" || f.Fix != fix {
					t.Errorf("finding %+v, want harness shared, a component and the fix %q", f, fix)
				}
			}
			text := runGenerated(t, a.binary, a.dir, ownershipEnv(t, root, tc.env), "doctor")
			for _, want := range []string{"fix: " + fix, tc.note, "1 warning, nothing blocks " + a.name} {
				if !strings.Contains(text.stdout, want) {
					t.Errorf("text lacks %q:\n%s", want, text.stdout)
				}
			}
			command, _, _ := strings.Cut(fix, " (")
			args := strings.Fields(command)
			if len(args) < 2 || args[0] != a.name {
				t.Fatalf("fix = %q, want a command of %s", fix, a.name)
			}
			expectOwnership(t, a.run(t, root, tc.env, args[1:]...), 0, "installed")
			assertOwnershipState(t, a, root, tc.env, "current")
		})
	}
}

func TestGeneratedOwnershipRetirement(t *testing.T) {
	a := buildOwnershipApp(t, "renameapp", false)
	for _, force := range []bool{false, true} {
		t.Run(map[bool]string{false: "verified", true: "edited-force"}[force], func(t *testing.T) {
			root := t.TempDir()
			expectOwnership(t, a.run(t, root, nil, "install", "shared"), 0, "installed")
			if force {
				writeFixtureFile(t, fragment(root, a.name), []byte("edited old name"))
			}
			rename := map[string]string{"MEMBERSHIP": "rename"}
			args := []string{"install", "shared"}
			if force {
				expectOwnership(t, a.run(t, root, rename, args...), 3, "modified")
				if _, err := os.Stat(filepath.Join(root, "config/loader/config.d/renameapp-next.yaml")); !os.IsNotExist(err) {
					t.Fatal("refusal wrote new name")
				}
				args = append(args, "--force")
			}
			expectOwnership(t, a.run(t, root, rename, args...), 0, "installed")
			if _, err := os.Stat(fragment(root, a.name)); !os.IsNotExist(err) {
				t.Fatal("retired name remains", err)
			}
			if got := string(readOwnership(t, filepath.Join(root, "config/loader/config.d/renameapp-next.yaml"))); got != "renamed renameapp" {
				t.Fatal(got)
			}
			// Uninstall uses the receipt, not this binary's default output name.
			expectOwnership(t, a.run(t, root, nil, "uninstall", "shared"), 0, "shared")
		})
	}
	t.Run("empty-component", func(t *testing.T) {
		root := t.TempDir()
		expectOwnership(t, a.run(t, root, nil, "install", "shared"), 0, "installed")
		retire := map[string]string{"MEMBERSHIP": "retire"}
		expectOwnership(t, a.run(t, root, retire, "install", "shared"), 0, "installed")
		assertOwnershipState(t, a, root, retire, "current")
		if _, err := os.Stat(fragment(root, a.name)); !os.IsNotExist(err) {
			t.Fatal("empty component retained its old member", err)
		}
		expectOwnership(t, a.run(t, root, nil, "uninstall", "shared"), 0, "shared")
	})
}

func TestGeneratedOwnershipRecovery(t *testing.T) {
	a := buildOwnershipApp(t, "recoverapp", true)
	for _, boundary := range []string{"pending", "write", "member", "receipt-write", "cleanup"} {
		for _, crash := range []string{"", "1"} {
			t.Run("first-install/"+boundary+"/crash="+crash, func(t *testing.T) {
				root := t.TempDir()
				r := a.run(t, root, map[string]string{"FAIL_AT": boundary, "CRASH": crash}, "install", "shared")
				if crash == "1" {
					expectOwnership(t, r, 99, "")
				} else {
					expectOwnership(t, r, 3, "incomplete")
				}
				if boundary != "cleanup" {
					expectOwnership(t, a.run(t, root, nil, "doctor"), 1, "refusal.incomplete-operation")
					expectOwnership(t, a.run(t, root, nil, "install", "shared", "--force"), 3, "incomplete")
				}
				expectOwnership(t, a.run(t, root, nil, "install", "shared", "--recover"), 0, "")
				assertOwnershipState(t, a, root, nil, "current")
				if got := string(readOwnership(t, fragment(root, a.name))); got != "recoverapp fragment v1" {
					t.Fatal(got)
				}
			})
		}
	}
	for _, boundary := range []string{"pending", "member", "receipt-remove", "cleanup"} {
		t.Run("uninstall/"+boundary, func(t *testing.T) {
			root := t.TempDir()
			expectOwnership(t, a.run(t, root, nil, "install", "shared"), 0, "installed")
			expectOwnership(t, a.run(t, root, map[string]string{"FAIL_AT": boundary}, "uninstall", "shared"), 3, "incomplete")
			if boundary == "cleanup" {
				expectOwnership(t, a.run(t, root, nil, "uninstall", "shared", "--recover"), 1, "not-found.harness-not-installed")
			} else {
				expectOwnership(t, a.run(t, root, nil, "uninstall", "shared", "--recover"), 0, "")
			}
			assertOwnershipState(t, a, root, nil, "missing")
		})
	}
	// Fail after each durable boundary of an actual mixed upgrade: first
	// shared-file write, private-tree write, retirement, receipt and cleanup.
	for n := 1; n <= 8; n++ {
		for _, crash := range []string{"", "1"} {
			t.Run("rename-boundary-"+strconv.Itoa(n)+"/crash="+crash, func(t *testing.T) {
				root := t.TempDir()
				expectOwnership(t, a.run(t, root, nil, "install", "shared"), 0, "installed")
				settings := map[string]string{"MEMBERSHIP": "rename", "CONTENT": "v2", "FAIL_NUMBER": strconv.Itoa(n), "CRASH": crash}
				r := a.run(t, root, settings, "install", "shared")
				if crash == "1" {
					expectOwnership(t, r, 99, "")
				} else {
					expectOwnership(t, r, 3, "incomplete")
				}
				if n < 8 {
					expectOwnership(t, a.run(t, root, nil, "uninstall", "shared", "--recover"), 3, "pending install")
				}
				expectOwnership(t, a.run(t, root, map[string]string{"MEMBERSHIP": "rename", "CONTENT": "v2"}, "install", "shared", "--recover"), 0, "")
				assertOwnershipState(t, a, root, map[string]string{"MEMBERSHIP": "rename", "CONTENT": "v2"}, "current")
				if _, err := os.Stat(fragment(root, a.name)); !os.IsNotExist(err) {
					t.Fatal("retired member survived recovery", err)
				}
				if got := string(readOwnership(t, filepath.Join(root, "data/recoverapp/skill/nested/skill.txt"))); got != "recoverapp skill v2" {
					t.Fatal(got)
				}
			})
		}
	}
	// T45: an upgrade that adds components writes their destinations before the
	// receipt names them. Recovery must trust the pending record, not read the
	// half-written destinations as content that contradicts the old receipt.
	// Boundaries: pending, two new members (write and member each), receipt, cleanup.
	added := map[string]string{"ADDED": "1"}
	for n := 1; n <= 7; n++ {
		for _, crash := range []string{"", "1"} {
			t.Run("added-boundary-"+strconv.Itoa(n)+"/crash="+crash, func(t *testing.T) {
				root := t.TempDir()
				expectOwnership(t, a.run(t, root, nil, "install", "shared"), 0, "installed")
				r := a.run(t, root, map[string]string{"ADDED": "1", "FAIL_NUMBER": strconv.Itoa(n), "CRASH": crash}, "install", "shared")
				if crash == "1" {
					expectOwnership(t, r, 99, "")
				} else {
					expectOwnership(t, r, 3, "incomplete")
				}
				if n < 7 { // The cleanup boundary comes after the pending record is gone.
					expectOwnership(t, a.run(t, root, added, "doctor"), 1, "refusal.incomplete-operation")
					expectOwnership(t, a.run(t, root, added, "install", "shared"), 3, "incomplete")
				}
				expectOwnership(t, a.run(t, root, added, "install", "shared", "--recover"), 0, "")
				assertOwnershipState(t, a, root, added, "current")
				if got := string(readOwnership(t, filepath.Join(root, "data/recoverapp/addon/addon.txt"))); got != "recoverapp addon v1" {
					t.Fatal(got)
				}
			})
		}
	}
	root := t.TempDir()
	expectOwnership(t, a.run(t, root, map[string]string{"FAIL_AT": "write"}, "install", "shared"), 3, "incomplete")
	expectOwnership(t, a.run(t, root, map[string]string{"CONTENT": "different"}, "install", "shared", "--recover"), 3, "pending output differs")
	writeFixtureFile(t, fragment(root, a.name), []byte("intervening human edit"))
	expectOwnership(t, a.run(t, root, nil, "install", "shared", "--recover", "--force"), 3, "neither recorded")
	if got := string(readOwnership(t, fragment(root, a.name))); got != "intervening human edit" {
		t.Fatal(got)
	}
	// Completed receipt + pending cleanup is recovery, not an install rewrite.
	root = t.TempDir()
	expectOwnership(t, a.run(t, root, map[string]string{"FAIL_AT": "receipt-write"}, "install", "shared"), 3, "incomplete")
	before := readOwnership(t, receipt(root, a.name))
	info, err := os.Stat(receipt(root, a.name))
	if err != nil {
		t.Fatal(err)
	}
	expectOwnership(t, a.run(t, root, nil, "install", "shared", "--recover"), 0, "installed")
	after, err := os.Stat(receipt(root, a.name))
	if err != nil {
		t.Fatal(err)
	}
	if !info.ModTime().Equal(after.ModTime()) || !bytes.Equal(before, readOwnership(t, receipt(root, a.name))) {
		t.Fatal("post-commit recovery rewrote receipt")
	}
	t.Run("forged-pending-scope", func(t *testing.T) {
		root := t.TempDir()
		neighbor := fragment(root, "neighbor")
		writeFixtureFile(t, neighbor, []byte("neighbor sentinel"))
		expectOwnership(t, a.run(t, root, map[string]string{"FAIL_AT": "pending"}, "install", "shared"), 3, "incomplete")
		p := filepath.Join(filepath.Dir(receipt(root, a.name)), "pending.json")
		var doc map[string]any
		if err := json.Unmarshal(readOwnership(t, p), &doc); err != nil {
			t.Fatal(err)
		}
		doc["members"].([]any)[0].(map[string]any)["path"] = "neighbor.yaml"
		data, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		writeFixtureFile(t, p, data)
		expectOwnership(t, a.run(t, root, nil, "install", "shared", "--recover", "--force"), 3, "invalid or duplicate pending member")
		if string(readOwnership(t, neighbor)) != "neighbor sentinel" {
			t.Fatal("pending evidence expanded ownership")
		}
	})
}

func TestGeneratedOwnershipRecoveryRequiresPending(t *testing.T) {
	a := buildOwnershipApp(t, "nopending", false)
	for _, force := range []bool{false, true} {
		for _, state := range []string{"missing", "stale", "installed"} {
			t.Run(state+"/force="+strconv.FormatBool(force), func(t *testing.T) {
				root := t.TempDir()
				extra := map[string]string{}
				args := []string{"install", "shared", "--recover"}
				var before, stamp []byte
				var info os.FileInfo
				if state != "missing" {
					expectOwnership(t, a.run(t, root, nil, "install", "shared"), 0, "installed")
					before = readOwnership(t, fragment(root, a.name))
					stamp = readOwnership(t, receipt(root, a.name))
					var err error
					info, err = os.Stat(receipt(root, a.name))
					if err != nil {
						t.Fatal(err)
					}
				}
				if state == "stale" {
					extra["CONTENT"] = "v2"
				}
				if force {
					args = append(args, "--force")
				}
				if state == "installed" {
					// An already-current install is a harmless no-write control.
					expectOwnership(t, a.run(t, root, nil, args...), 0, "current")
					args = []string{"uninstall", "shared", "--recover"} // uninstall has no force
				}
				expectOwnership(t, a.run(t, root, extra, args...), 3, "refusal.no-pending-operation")
				if state == "missing" {
					for _, p := range []string{fragment(root, a.name), receipt(root, a.name), filepath.Join(root, "data/nopending/skill/nested/skill.txt")} {
						if _, err := os.Stat(p); !os.IsNotExist(err) {
							t.Fatalf("recovery without pending created %s: %v", p, err)
						}
					}
				} else {
					now, err := os.Stat(receipt(root, a.name))
					if err != nil {
						t.Fatal(err)
					}
					if !bytes.Equal(before, readOwnership(t, fragment(root, a.name))) || !bytes.Equal(stamp, readOwnership(t, receipt(root, a.name))) || !info.ModTime().Equal(now.ModTime()) {
						t.Fatal("recovery without pending changed healthy content or receipt")
					}
					if got := string(readOwnership(t, filepath.Join(root, "data/nopending/skill/nested/skill.txt"))); got != "nopending skill v1" {
						t.Fatal(got)
					}
				}
				if _, err := os.Stat(filepath.Join(filepath.Dir(receipt(root, a.name)), "pending.json")); !os.IsNotExist(err) {
					t.Fatal("recovery without pending created an operation", err)
				}
			})
		}
	}
}

func TestGeneratedOwnershipPartialReceipt(t *testing.T) {
	a := buildOwnershipApp(t, "partial", false)
	for _, corrupt := range []string{"root", "scope", "kind", "missing", "duplicate", "unknown", "malformed", "typed", "owner", "format"} {
		t.Run(corrupt, func(t *testing.T) {
			root := t.TempDir()
			expectOwnership(t, a.run(t, root, nil, "install", "shared"), 0, "installed")
			p := filepath.Join(root, "data/partial/skill/nested/skill.txt")
			writeFixtureFile(t, p, []byte("independent tree edit"))
			var doc map[string]any
			if err := json.Unmarshal(readOwnership(t, receipt(root, a.name)), &doc); err != nil {
				t.Fatal(err)
			}
			components := doc["components"].([]any)
			fragment := components[0].(map[string]any)
			switch corrupt {
			case "root":
				fragment["root"] = filepath.Join(root, "unvalidated-root")
			case "scope":
				fragment["files"].(map[string]any)["../unvalidated-path"] = strings.Repeat("a", 64)
			case "kind":
				fragment["kind"] = "tree"
			case "missing":
				doc["components"] = components[1:]
			case "duplicate":
				doc["components"] = append(components, fragment)
			case "unknown":
				fragment["id"] = "unknown"
			case "typed":
				fragment["files"] = 42
			case "owner":
				doc["tool"] = "other-tool"
			case "format":
				doc["format"] = 999
			}
			data, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			if corrupt == "malformed" {
				data = []byte("{")
			}
			writeFixtureFile(t, receipt(root, a.name), data)
			r := assertOwnershipState(t, a, root, nil, "incompatible")
			var report struct {
				Targets []struct {
					Components []struct{ ID, Root, State string }
				}
			}
			if err := json.Unmarshal([]byte(r.stdout), &report); err != nil {
				t.Fatal(err)
			}
			if len(report.Targets[0].Components) != 2 {
				t.Fatal("incompatible receipt hid component uncertainty", r.stdout)
			}
			states := map[string]string{}
			for _, c := range report.Targets[0].Components {
				states[c.ID] = c.State
				if strings.Contains(c.Root, "unvalidated") {
					t.Fatal("doctor used an unvalidated root", r.stdout)
				}
			}
			if states["fragment"] != "incompatible" {
				t.Fatal("invalid component lacks incompatible state", r.stdout)
			}
			// T45: a missing component whose destination exists and a duplicate
			// component are different evidence failures, named differently.
			switch corrupt {
			case "missing":
				if !strings.Contains(r.stdout, "receipt lacks component with content at its destinations: fragment") || strings.Contains(r.stdout, "duplicate") {
					t.Fatal("missing-but-present component lacks its own finding", r.stdout)
				}
			case "duplicate":
				if !strings.Contains(r.stdout, "duplicate receipt component: fragment") || strings.Contains(r.stdout, "receipt lacks component") {
					t.Fatal("duplicate component lacks its own finding", r.stdout)
				}
			}
			switch corrupt {
			case "malformed", "typed", "owner", "format":
				if states["skill"] != "incompatible" || !strings.Contains(r.stdout, "comparison unavailable") {
					t.Fatal("globally unusable receipt hid component uncertainty", r.stdout)
				}
			default:
				if states["skill"] != "modified" || !strings.Contains(r.stdout, "disk versus receipt: changed "+p) {
					t.Fatal("invalid fragment hid independently valid tree drift", r.stdout)
				}
			}
			expectOwnership(t, a.run(t, root, nil, "install", "shared", "--force"), 3, "reconcile")
			expectOwnership(t, a.run(t, root, nil, "uninstall", "shared"), 3, "incompatible")
			if string(readOwnership(t, p)) != "independent tree edit" || !bytes.Equal(data, readOwnership(t, receipt(root, a.name))) {
				t.Fatal("invalid receipt authorized mutation")
			}
		})
	}
}

func TestGeneratedOwnershipConcurrency(t *testing.T) {
	a := buildOwnershipApp(t, "locka", true)
	b := buildOwnershipApp(t, "lockb", false)
	root := t.TempDir()
	marker := filepath.Join(root, "locked")
	cmd := exec.Command(a.binary, "install", "shared", "--json")
	cmd.Dir = a.dir
	cmd.Env = ownershipEnv(t, root, map[string]string{"BLOCK_AT": "pending", "BLOCK_MARKER": marker})
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := os.Stat(marker); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("lock marker timed out")
		}
		time.Sleep(5 * time.Millisecond)
	}
	expectOwnership(t, a.run(t, root, nil, "install", "shared"), 3, "target-busy")
	expectOwnership(t, a.run(t, root, nil, "uninstall", "shared"), 3, "target-busy")
	expectOwnership(t, b.run(t, root, nil, "install", "shared"), 0, "installed")
	// An arbitrary writer is not locked out, but its change must not be
	// overwritten or certified by the waiting installation.
	writeFixtureFile(t, fragment(root, a.name), []byte("external concurrent edit"))
	writeFixtureFile(t, marker+".release", []byte("release"))
	if err := cmd.Wait(); err == nil || !strings.Contains(output.String(), "changed before mutation") {
		t.Fatalf("held process accepted external edit: %v %s", err, output.String())
	}
	if got := string(readOwnership(t, fragment(root, a.name))); got != "external concurrent edit" {
		t.Fatal(got)
	}
	expectOwnership(t, a.run(t, root, nil, "install", "shared", "--recover", "--force"), 3, "neither recorded")
	if err := os.Remove(fragment(root, a.name)); err != nil {
		t.Fatal(err)
	}
	expectOwnership(t, a.run(t, root, nil, "install", "shared", "--recover"), 0, "installed")
	assertOwnershipState(t, a, root, nil, "current")
	assertOwnershipState(t, b, root, nil, "current")
}

func componentStates(t *testing.T, r generatedResult) map[string]string {
	t.Helper()
	var report struct {
		Targets []struct {
			Components []struct{ ID, State string }
		}
	}
	if err := json.Unmarshal([]byte(r.stdout), &report); err != nil || len(report.Targets) != 1 {
		t.Fatal("unreadable doctor report", err, r.stdout)
	}
	states := map[string]string{}
	for _, c := range report.Targets[0].Components {
		states[c.ID] = c.State
	}
	return states
}

// TestGeneratedOwnershipAddedComponent proves T45: a release that adds a tree
// and a file-set component upgrades a receipt that predates them with a plain
// install, while content already at a new component's destinations keeps the
// receipt incompatible, as T40 has it.
func TestGeneratedOwnershipAddedComponent(t *testing.T) {
	a := buildOwnershipApp(t, "addapp", false)
	added := map[string]string{"ADDED": "1"}
	addonTree := func(root string) string { return filepath.Join(root, "data/addapp/addon") }
	addonFile := func(root, name string) string { return filepath.Join(root, "config/loader/config.d", name) }
	newMembers := func(root string) []string {
		return []string{filepath.Join(addonTree(root), "addon.txt"), addonFile(root, "addapp-addon.yaml")}
	}
	upgrade := func(t *testing.T, root string) {
		t.Helper()
		expectOwnership(t, a.run(t, root, added, "install", "shared"), 0, "installed")
		if got := string(readOwnership(t, filepath.Join(addonTree(root), "addon.txt"))); got != "addapp addon v1" {
			t.Fatal(got)
		}
		if got := string(readOwnership(t, addonFile(root, "addapp-addon.yaml"))); got != "addapp addon fragment v1" {
			t.Fatal(got)
		}
		var doc struct {
			Components []struct{ ID string }
		}
		if err := json.Unmarshal(readOwnership(t, receipt(root, a.name)), &doc); err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, c := range doc.Components {
			ids = append(ids, c.ID)
		}
		if strings.Join(ids, ",") != "fragment,skill,addon,addon-fragment" {
			t.Fatal("receipt did not record the added components:", ids)
		}
		assertOwnershipState(t, a, root, added, "current")
	}

	t.Run("upgrade", func(t *testing.T) {
		root := t.TempDir()
		expectOwnership(t, a.run(t, root, nil, "install", "shared"), 0, "installed")
		r := assertOwnershipState(t, a, root, added, "stale")
		want := map[string]string{"fragment": "current", "skill": "current", "addon": "missing", "addon-fragment": "missing"}
		if got := componentStates(t, r); !maps.Equal(got, want) {
			t.Fatalf("component states: got %v want %v\n%s", got, want, r.stdout)
		}
		for _, p := range newMembers(root) {
			if !strings.Contains(r.stdout, "desired versus receipt: added "+p) {
				t.Fatal("doctor did not name the added member", p, r.stdout)
			}
		}
		upgrade(t, root)
		expectOwnership(t, a.run(t, root, added, "uninstall", "shared"), 0, "shared")
		for _, p := range newMembers(root) {
			if _, err := os.Stat(p); !os.IsNotExist(err) {
				t.Fatal("uninstall left an added member", p, err)
			}
		}
	})

	t.Run("empty-tree-root", func(t *testing.T) {
		root := t.TempDir()
		expectOwnership(t, a.run(t, root, nil, "install", "shared"), 0, "installed")
		if err := os.MkdirAll(addonTree(root), 0o755); err != nil {
			t.Fatal(err)
		}
		assertOwnershipState(t, a, root, added, "stale")
		upgrade(t, root)
	})

	for _, present := range []struct {
		name, id string
		path     func(root string) string
	}{
		{"tree", "addon", func(root string) string { return filepath.Join(addonTree(root), "hand-made.txt") }},
		{"files-desired", "addon-fragment", func(root string) string { return addonFile(root, "addapp-addon.yaml") }},
		{"files-historical", "addon-fragment", func(root string) string { return addonFile(root, "addapp-addon-old.yaml") }},
	} {
		t.Run("present-"+present.name, func(t *testing.T) {
			root := t.TempDir()
			expectOwnership(t, a.run(t, root, nil, "install", "shared"), 0, "installed")
			p := present.path(root)
			writeFixtureFile(t, p, []byte("hand-made"))
			before := readOwnership(t, receipt(root, a.name))
			r := assertOwnershipState(t, a, root, added, "incompatible")
			states := componentStates(t, r)
			if states[present.id] != "incompatible" || states["fragment"] != "current" || states["skill"] != "current" {
				t.Fatal("present destination did not isolate the missing component", r.stdout)
			}
			if !strings.Contains(r.stdout, "receipt lacks component with content at its destinations: "+present.id) || strings.Contains(r.stdout, "duplicate") {
				t.Fatal("present destination lacks its own finding", r.stdout)
			}
			expectOwnership(t, a.run(t, root, added, "install", "shared"), 3, "reconcile")
			expectOwnership(t, a.run(t, root, added, "install", "shared", "--force"), 3, "reconcile")
			if string(readOwnership(t, p)) != "hand-made" || !bytes.Equal(before, readOwnership(t, receipt(root, a.name))) {
				t.Fatal("invalid receipt authorized mutation")
			}
			for _, m := range newMembers(root) {
				if m == p {
					continue
				}
				if _, err := os.Stat(m); !os.IsNotExist(err) {
					t.Fatal("refused install wrote an added member", m, err)
				}
			}
			// The binary that wrote the receipt still sees its own install as current.
			assertOwnershipState(t, a, root, nil, "current")
		})
	}
}
