package scripts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

// contrib/fleet-audit against synthetic repositories: made-up tools (alpha,
// beta, ...) with local bare repositories for origin, under a temp HOME. The
// script runs from a temp copy of a fake toolsmith checkout, so its sibling
// scan sees only the synthetic siblings, and HOME and XDG_CONFIG_HOME point
// at temp directories, so it reads neither the real ~/Code nor the real
// config. `toolsmith check` is a PATH shim that prints the canned findings in
// each repo's .fake-check file (and exits 1 when there are any); git is a
// PATH shim that logs its arguments and runs the real git. Needs bash, git
// and jq on PATH.

type fleet struct {
	t     *testing.T
	root  string
	home  string
	xdg   string
	code  string // $HOME/Code, the parent of the fake checkout and the siblings
	ts    string // the fake toolsmith checkout
	env   []string
	gitlg string
}

func newFleet(t *testing.T) *fleet {
	t.Helper()
	for _, tool := range []string{"bash", "git", "jq"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not on PATH", tool)
		}
	}
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	f := &fleet{t: t, root: root, home: filepath.Join(root, "home"), xdg: filepath.Join(root, "xdg"), gitlg: filepath.Join(root, "git.log")}
	f.code = filepath.Join(f.home, "Code")
	f.ts = filepath.Join(f.code, "toolsmith")
	bin := filepath.Join(root, "bin")
	for _, d := range []string{f.code, f.xdg, bin} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeExecutable(t, filepath.Join(bin, "git"), "#!/bin/sh\necho \"$*\" >> \"$FLEET_GIT_LOG\"\nexec \""+realGit+"\" \"$@\"\n")
	writeExecutable(t, filepath.Join(bin, "toolsmith"),
		"#!/bin/sh\nif [ -e .fake-fail ]; then exit 1; fi\nif [ -s .fake-check ]; then cat .fake-check; exit 1; fi\nexit 0\n")
	var base []string
	for _, kv := range gitTestEnv(root) {
		// FLEET_AUDIT_*: a developer's override must not steer the cases.
		if !strings.HasPrefix(kv, "FLEET_AUDIT_") {
			base = append(base, kv)
		}
	}
	f.env = append(base, "HOME="+f.home, "XDG_CONFIG_HOME="+f.xdg,
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"), "FLEET_GIT_LOG="+f.gitlg)

	script, err := os.ReadFile(filepath.Join("..", "contrib", "fleet-audit"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(f.ts, "contrib"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeExecutable(t, filepath.Join(f.ts, "contrib", "fleet-audit"), string(script))
	git(t, f.env, f.ts, "init", "-q", "-b", "main")
	return f
}

const registerHeader = "| Tool | Repo | Forge | Language | Contract | Reconciled minor | Release | Status |\n|---|---|---|---|---|---|---|---|\n"

func registerRow(tool string) string {
	return fmt.Sprintf("| %s | `~/Code/%s` (branch `main`) | GitHub [o/%s](https://github.com/o/%s) | Go | toolsmith/v1 | 2 | v1.0.0 (2026-01-01) | A | \n", tool, tool, tool, tool)
}

// register writes TOOLS.md in the fake checkout with a row for each tool.
func (f *fleet) register(tools ...string) {
	f.t.Helper()
	var b strings.Builder
	b.WriteString("# Fleet register\n\nIntro text.\n\n" + registerHeader)
	for _, tool := range tools {
		b.WriteString(strings.TrimRight(registerRow(tool), " \n") + "\n")
	}
	b.WriteString("\nAfter the table.\n")
	f.write(filepath.Join(f.ts, "TOOLS.md"), b.String())
}

func (f *fleet) write(path, body string) {
	f.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fleet) config(body string) {
	f.t.Helper()
	f.write(filepath.Join(f.xdg, "toolsmith", "config.yaml"), body)
}

// tool makes ~/Code/<name>: a clone of a bare origin with the files pushed
// to main, origin/HEAD set, and v-tags given as tags.
func (f *fleet) tool(name string, files map[string]string, tags ...string) string {
	f.t.Helper()
	origin := filepath.Join(f.root, "origins", name+".git")
	work := filepath.Join(f.code, name)
	initBareOrigin(f.t, f.env, f.root, "main", origin)
	git(f.t, f.env, f.root, "init", "-q", "-b", "main", work)
	git(f.t, f.env, work, "remote", "add", "origin", origin)
	for p, body := range files {
		f.write(filepath.Join(work, p), body)
	}
	if len(files) == 0 {
		f.write(filepath.Join(work, "README.md"), "x\n")
	}
	git(f.t, f.env, work, "add", "-A")
	git(f.t, f.env, work, "commit", "-q", "-m", "chore: start")
	for _, tag := range tags {
		git(f.t, f.env, work, "tag", tag)
	}
	git(f.t, f.env, work, "push", "-q", "origin", "main")
	git(f.t, f.env, work, "fetch", "-q", "origin")
	git(f.t, f.env, work, "remote", "set-head", "origin", "main")
	return work
}

func (f *fleet) run(args ...string) (string, string, int) {
	f.t.Helper()
	cmd := exec.Command("bash", append([]string{filepath.Join(f.ts, "contrib", "fleet-audit")}, args...)...)
	cmd.Dir = f.root
	cmd.Env = f.env
	var so, se bytes.Buffer
	cmd.Stdout, cmd.Stderr = &so, &se
	err := cmd.Run()
	if ee, ok := err.(*exec.ExitError); ok {
		return so.String(), se.String(), ee.ExitCode()
	} else if err != nil {
		f.t.Fatal(err)
	}
	return so.String(), se.String(), 0
}

type checkoutCounts struct {
	Ahead  int `json:"ahead"`
	Behind int `json:"behind"`
}

type auditRow struct {
	Tool    string   `json:"tool"`
	Path    string   `json:"path"`
	Sources []string `json:"sources"`
	Error   *string  `json:"error"`
	Release *string  `json:"release"`
	// Checkout is nil in an error row.
	Checkout *struct {
		Value        string          `json:"value"`
		Detail       string          `json:"detail"`
		Branch       *string         `json:"branch"`
		Ahead        *int            `json:"ahead"`
		Behind       *int            `json:"behind"`
		LocalDefault *checkoutCounts `json:"localDefault"`
		Changed      *int            `json:"changed"`
		Untracked    *int            `json:"untracked"`
	} `json:"checkout"`
	Checks map[string]struct {
		Value  string `json:"value"`
		Detail string `json:"detail"`
	} `json:"checks"`
	C310 struct {
		Value string `json:"value"`
	} `json:"C3.10"`
	Other *int `json:"otherFindings"`
	Notes struct {
		Backport *map[string]int `json:"backport"`
		Feedback *map[string]int `json:"feedback"`
	} `json:"notes"`
}

// audit runs --json and returns the rows by tool name.
func (f *fleet) audit(args ...string) map[string]auditRow {
	f.t.Helper()
	out, errOut, code := f.run(append([]string{"--json"}, args...)...)
	if code != 0 {
		f.t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
	var rows []auditRow
	if err := json.Unmarshal([]byte(out), &rows); err != nil {
		f.t.Fatalf("--json is not valid JSON: %v\n%s", err, out)
	}
	m := map[string]auditRow{}
	for _, r := range rows {
		if _, dup := m[r.Tool]; dup {
			f.t.Errorf("tool %s appears twice", r.Tool)
		}
		m[r.Tool] = r
	}
	return m
}

func names(m map[string]auditRow) string {
	var n []string
	for k := range m {
		n = append(n, k)
	}
	sort.Strings(n)
	return strings.Join(n, ",")
}

func TestFleetAuditRegisterParsing(t *testing.T) {
	f := newFleet(t)
	f.tool("alpha", nil)
	f.tool("beta", nil)
	f.register("alpha", "beta")
	rows := f.audit()
	if got := names(rows); got != "alpha,beta" {
		t.Fatalf("tools = %s, want alpha,beta", got)
	}
	a := rows["alpha"]
	if a.Path != filepath.Join(f.code, "alpha") || strings.Join(a.Sources, "+") != "register" || a.Error != nil {
		t.Errorf("alpha row = %+v", a)
	}
}

func TestFleetAuditRefusesWrongRegisterHeader(t *testing.T) {
	f := newFleet(t)
	f.write(filepath.Join(f.ts, "TOOLS.md"),
		"| Tool | Repo | Forge | Language | Contract | Release | Status |\n|---|---|---|---|---|---|---|\n| a | `~/Code/a` | x | Go | x | x | x |\n")
	out, errOut, code := f.run()
	if code != 2 || !strings.Contains(errOut, "header") || out != "" {
		t.Fatalf("exit %d, want 2 naming the header:\nstdout: %s\nstderr: %s", code, out, errOut)
	}
}

func TestFleetAuditRefusesRepoCellWithoutPath(t *testing.T) {
	f := newFleet(t)
	f.write(filepath.Join(f.ts, "TOOLS.md"), registerHeader+"| a | somewhere | x | Go | x | x | x | x |\n")
	_, errOut, code := f.run()
	if code != 2 || !strings.Contains(errOut, "Repo cell") {
		t.Fatalf("exit %d, stderr: %s", code, errOut)
	}
}

func TestFleetAuditSiblingScan(t *testing.T) {
	f := newFleet(t)
	f.register()
	f.tool("withbackport", map[string]string{".toolsmith/backport.md": "# b\n"})
	f.tool("withfeedback", map[string]string{".toolsmith/feedback.md": "# f\n"})
	f.tool("withevidence", map[string]string{".toolsmith/evidence/run.md": "# e\n"})
	f.tool("assetsonly", map[string]string{".toolsmith/assets/playbook/x.md": "# a\n"})
	f.tool("nonotes", nil)
	// notes in a directory that is not a git repo do not count.
	f.write(filepath.Join(f.code, "notgit", ".toolsmith", "backport.md"), "# b\n")
	// the register is empty, so only the scan finds anything.
	rows := f.audit()
	if got := names(rows); got != "withbackport,withevidence,withfeedback" {
		t.Fatalf("tools = %s", got)
	}
	for n, r := range rows {
		if strings.Join(r.Sources, "+") != "scan" {
			t.Errorf("%s sources = %v, want scan", n, r.Sources)
		}
	}
}

func TestFleetAuditConfigKey(t *testing.T) {
	f := newFleet(t)
	f.register()
	f.tool("gamma", nil)
	elsewhere := filepath.Join(f.root, "elsewhere")
	if err := os.MkdirAll(elsewhere, 0o755); err != nil {
		t.Fatal(err)
	}
	abs := filepath.Join(elsewhere, "delta")
	git(t, f.env, f.root, "init", "-q", "-b", "main", abs)
	f.config("# my config\nother:\n  x: 1\nfleet:\n  tools:\n    # the tools\n    - ~/Code/gamma\n    - \"" + abs + "\"  # abs\n  note: kept\n")
	rows := f.audit()
	if got := names(rows); got != "delta,gamma" {
		t.Fatalf("tools = %s", got)
	}
	if p := rows["gamma"].Path; p != filepath.Join(f.code, "gamma") {
		t.Errorf("gamma path = %s, ~ was not expanded", p)
	}
	if s := strings.Join(rows["gamma"].Sources, "+"); s != "config" {
		t.Errorf("gamma sources = %s", s)
	}
}

func TestFleetAuditConfigRefusesUnreadableForms(t *testing.T) {
	for name, body := range map[string]string{
		"flow list":     "fleet:\n  tools: [~/Code/a, ~/Code/b]\n",
		"inline map":    "fleet: {tools: [~/Code/a]}\n",
		"relative":      "fleet:\n  tools:\n    - code/a\n",
		"anchor":        "fleet:\n  tools:\n    - &x ~/Code/a\n",
		"stray in list": "fleet:\n  tools:\n    - ~/Code/a\n    key: value\n",

		"ignore flow list":     "fleet:\n  ignore: [~/Code/a]\n",
		"ignore scalar":        "fleet:\n  ignore: ~/Code/a\n",
		"ignore relative":      "fleet:\n  ignore:\n    - code/a\n",
		"ignore anchor":        "fleet:\n  ignore:\n    - &x ~/Code/a\n",
		"ignore mapping item":  "fleet:\n  ignore:\n    - /abs/a: x\n",
		"ignore stray in list": "fleet:\n  tools:\n    - ~/Code/a\n  ignore:\n    - ~/Code/b\n    key: value\n",
	} {
		t.Run(name, func(t *testing.T) {
			f := newFleet(t)
			f.register()
			f.config(body)
			out, errOut, code := f.run()
			if code != 2 || !strings.Contains(errOut, "config.yaml") || out != "" {
				t.Fatalf("exit %d, want a refusal naming the file:\nstdout: %s\nstderr: %s", code, out, errOut)
			}
		})
	}
}

func TestFleetAuditConfigAcceptsShippedDefault(t *testing.T) {
	f := newFleet(t)
	f.tool("alpha", nil)
	f.register("alpha")
	body, err := os.ReadFile(filepath.Join("..", "assets", "config.default.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	f.config(string(body))
	if got := names(f.audit()); got != "alpha" {
		t.Fatalf("tools = %s", got)
	}
}

func TestFleetAuditDedupesBySourceAndRealPath(t *testing.T) {
	f := newFleet(t)
	f.tool("alpha", map[string]string{".toolsmith/backport.md": "# b\n"})
	f.register("alpha")
	// the config names the same repo through a symlink.
	link := filepath.Join(f.root, "link-to-alpha")
	if err := os.Symlink(filepath.Join(f.code, "alpha"), link); err != nil {
		t.Fatal(err)
	}
	f.config("fleet:\n  tools:\n    - " + link + "\n")
	rows := f.audit()
	if len(rows) != 1 {
		t.Fatalf("tools = %s, want one", names(rows))
	}
	if s := strings.Join(rows["alpha"].Sources, "+"); s != "register+scan+config" {
		t.Errorf("sources = %s, want register+scan+config", s)
	}
}

func TestFleetAuditMissingAndNonGitReposAreErrorRows(t *testing.T) {
	f := newFleet(t)
	f.tool("alpha", nil)
	f.write(filepath.Join(f.code, "plain", "x"), "x")
	f.register("alpha", "gone", "plain")
	rows := f.audit()
	if rows["gone"].Error == nil || !strings.Contains(*rows["gone"].Error, "not found") {
		t.Errorf("gone = %+v", rows["gone"])
	}
	if rows["plain"].Error == nil || !strings.Contains(*rows["plain"].Error, "not a git repo") {
		t.Errorf("plain = %+v", rows["plain"])
	}
	if rows["alpha"].Error != nil {
		t.Errorf("alpha has an error: %v", *rows["alpha"].Error)
	}
	out, _, code := f.run()
	if code != 0 || !strings.Contains(out, "error: not found") {
		t.Errorf("table: exit %d\n%s", code, out)
	}
}

const (
	// A real-looking pinned hash and the skeleton's placeholder (43 A's).
	pinnedHash    = "sha256-0123456789abcdefghijklmnopqrstuvwxyzABCDEFG="
	placeholder   = "sha256-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	cliffAnchored = `tag_pattern = "^v[0-9]+\\.[0-9]+\\.[0-9]+$"` + "\n"
	cliffLegacy   = "tag_pattern = \"v[0-9]*\"\n"
)

// goFlake is a flake that builds a Go package; vendorHash lines are separate.
const goFlake = "{\n  pkg = buildGoModule { };\n}\n"

var fullKit = map[string]string{
	"go.mod":                         "module x\n",
	"scripts/install.sh":             "#!/bin/sh\n",
	".github/workflows/release.yml":  "run: cp x dist/x-install.sh\n",
	"flake.nix":                      "{\n  vendorHash = \"" + pinnedHash + "\";\n}\n",
	"contrib/update-vendor-hash":     "#!/bin/sh\n",
	".pre-commit-config.yaml":        "repos:\n  - hooks:\n      - id: vendor-hash\n",
	"contrib/promote-stable":         "#!/bin/sh\n",
	"contrib/lib/binary-flake.sh":    "#!/bin/sh\n",
	"contrib/binary-flake.nix.in":    "x\n",
	"contrib/publish-unstable":       "#!/bin/sh\n",
	".github/workflows/unstable.yml": "name: Unstable\n",
	"cliff.toml":                     "[git]\n" + cliffAnchored,
}

func TestFleetAuditFeatureColumns(t *testing.T) {
	f := newFleet(t)
	f.tool("full", fullKit, "v0.1.0", "v1.2.3", "v1.10.0", "v1.2.3-rc1", "bin-v9.0.0")
	f.tool("bare", map[string]string{"go.mod": "module y\n", "flake.nix": goFlake})
	f.tool("devshell", map[string]string{"go.mod": "module d\n", "flake.nix": "{\n  devShell = mkShell { };\n}\n"})
	f.tool("commented", map[string]string{
		"go.mod": "module e\n", "flake.nix": "{\n  vendorHash = \"" + pinnedHash + "\";\n}\n",
		"contrib/update-vendor-hash": "#!/bin/sh\n", ".pre-commit-config.yaml": "repos:\n  # - id: vendor-hash\n",
	})
	f.tool("literallegacy", map[string]string{"cliff.toml": "tag_pattern = 'v[0-9]*'\n"})
	f.tool("badbackslash", map[string]string{"cliff.toml": "tag_pattern = \"^v[0-9]+\\.[0-9]+\\.[0-9]+$\"\n"})
	gl := map[string]string{
		"go.mod":                      "module z\n",
		"flake.nix":                   goFlake,
		"scripts/install.sh":          "#!/bin/sh\n",
		".gitlab-ci.yml":              "release:\n  script: [upload x-install.sh]\nunstable:\n  script: [true]\n",
		"contrib/publish-unstable":    "#!/bin/sh\n",
		"contrib/stable-flake.nix.in": "old\n",
		"contrib/promote-stable":      "#!/bin/sh\n",
	}
	f.tool("lab", gl)
	f.tool("nongo", map[string]string{"README.md": "x\n"})
	// T36 forms are not T44: committed vendor/, or vendorHash = null.
	f.tool("t36a", map[string]string{
		"go.mod": "module a\n", "vendor/modules.txt": "# x\n", "flake.nix": "{\n  vendorHash = \"" + pinnedHash + "\";\n}\n",
		"contrib/update-vendor-hash": "#!/bin/sh\n", ".pre-commit-config.yaml": "- id: vendor-hash\n",
	})
	f.tool("t36b", map[string]string{
		"go.mod": "module b\n", "flake.nix": "{\n  vendorHash = null;\n}\n",
		"contrib/update-vendor-hash": "#!/bin/sh\n", ".pre-commit-config.yaml": "- id: vendor-hash\n",
	})
	f.tool("placeholder", map[string]string{
		"go.mod": "module c\n", "flake.nix": "{\n  vendorHash = \"" + placeholder + "\";\n}\n",
		"contrib/update-vendor-hash": "#!/bin/sh\n", ".pre-commit-config.yaml": "- id: vendor-hash\n",
	})
	// C6.2: legacy with bin-v tags fails, legacy without them is accepted.
	f.tool("legacybin", map[string]string{"cliff.toml": cliffLegacy}, "bin-v1.0.0")
	f.tool("legacynobin", map[string]string{"cliff.toml": cliffLegacy}, "v1.0.0")
	f.tool("otherbin", map[string]string{"cliff.toml": "tag_pattern = \"^v.*$\"\n"}, "bin-v1.0.0")
	f.tool("othernobin", map[string]string{"cliff.toml": "tag_pattern = \"^v.*$\"\n"})
	f.tool("literal", map[string]string{"cliff.toml": "tag_pattern = '^v[0-9]+\\.[0-9]+\\.[0-9]+$' # c\n"}, "bin-v1.0.0")
	f.register("full", "bare", "lab", "nongo", "t36a", "t36b", "placeholder", "legacybin", "legacynobin", "otherbin", "othernobin", "literal", "devshell", "commented", "literallegacy", "badbackslash")
	rows := f.audit()

	want := map[string]map[string]string{
		"full":          {"T37/T42": "yes", "T44": "yes", "T39": "yes", "T41": "yes", "C6.2": "yes"},
		"bare":          {"T37/T42": "no", "T44": "no", "T39": "no", "T41": "no", "C6.2": "no"},
		"lab":           {"T37/T42": "yes", "T44": "no", "T39": "partial", "T41": "yes", "C6.2": "no"},
		"nongo":         {"T44": "n/a"},
		"t36a":          {"T44": "no"},
		"t36b":          {"T44": "no"},
		"placeholder":   {"T44": "partial"},
		"legacybin":     {"C6.2": "no"},
		"legacynobin":   {"C6.2": "yes"},
		"otherbin":      {"C6.2": "no"},
		"othernobin":    {"C6.2": "no"},
		"devshell":      {"T44": "n/a"},
		"commented":     {"T44": "partial"},
		"literallegacy": {"C6.2": "no"},
		"badbackslash":  {"C6.2": "no"},
		"literal":       {"C6.2": "yes"},
	}
	for tool, cols := range want {
		for col, v := range cols {
			if got := rows[tool].Checks[col].Value; got != v {
				t.Errorf("%s %s = %q, want %q (%s)", tool, col, got, v, rows[tool].Checks[col].Detail)
			}
		}
	}
	if r := rows["full"].Release; r == nil || *r != "v1.10.0" {
		t.Errorf("full release = %v, want v1.10.0 (sorted by version, rc and bin- tags ignored)", r)
	}
	if rows["bare"].Release != nil {
		t.Errorf("bare release = %v, want null", *rows["bare"].Release)
	}
	if d := rows["t36a"].Checks["T44"].Detail; !strings.Contains(d, "T36") || !strings.Contains(d, "vendor/ is committed") {
		t.Errorf("t36a T44 detail does not name the T36 form: %s", d)
	}
	if d := rows["t36b"].Checks["T44"].Detail; !strings.Contains(d, "vendorHash = null") {
		t.Errorf("t36b T44 detail: %s", d)
	}
	if d := rows["legacybin"].Checks["C6.2"].Detail; !strings.Contains(d, "legacy") || !strings.Contains(d, "anchored") {
		t.Errorf("legacybin C6.2 detail: %s", d)
	}
	if d := rows["devshell"].Checks["T44"].Detail; !strings.Contains(d, "builds no Go package") {
		t.Errorf("devshell T44 detail: %s", d)
	}
	if d := rows["commented"].Checks["T44"].Detail; !strings.Contains(d, "lack: vendor-hash-hook") {
		t.Errorf("a commented-out hook counted: %s", d)
	}
	if d := rows["bare"].Checks["C6.2"].Detail; d != "no cliff.toml" {
		t.Errorf("bare C6.2 detail = %q, want no cliff.toml", d)
	}
	if d := rows["lab"].Checks["T39"].Detail; !strings.Contains(d, "stable-flake.nix.in") {
		t.Errorf("lab T39 detail does not flag the old kit: %s", d)
	}
}

func TestFleetAuditPartialInstaller(t *testing.T) {
	f := newFleet(t)
	f.tool("half", map[string]string{"scripts/install.sh": "#!/bin/sh\n", ".github/workflows/release.yml": "run: true\n"})
	f.register("half")
	if got := f.audit()["half"].Checks["T37/T42"].Value; got != "partial" {
		t.Errorf("T37/T42 = %q, want partial", got)
	}
}

// The check reads the default branch, not the working tree.
func TestFleetAuditReadsDefaultBranchNotWorkingTree(t *testing.T) {
	f := newFleet(t)
	work := f.tool("alpha", map[string]string{"cliff.toml": cliffLegacy}, "bin-v1.0.0")
	// The working tree and an unpushed local commit both look compliant; the
	// default branch (origin/main) does not.
	f.write(filepath.Join(work, "cliff.toml"), cliffAnchored)
	git(t, f.env, work, "add", "cliff.toml")
	f.write(filepath.Join(work, "contrib", "publish-unstable"), "#!/bin/sh\n")
	git(t, f.env, work, "add", "contrib/publish-unstable")
	git(t, f.env, work, "commit", "-q", "-m", "feat: local only")
	f.write(filepath.Join(work, "cliff.toml"), cliffAnchored+"# edited\n")
	f.register("alpha")
	snap := func() string {
		fi, err := os.Stat(filepath.Join(work, ".git", "index"))
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join([]string{
			git(t, f.env, work, "--no-optional-locks", "status", "--porcelain"), git(t, f.env, work, "rev-parse", "HEAD"),
			git(t, f.env, work, "for-each-ref"), fi.ModTime().String(), fmt.Sprint(fi.Size()),
		}, "\n--\n")
	}
	before := snap()
	row := f.audit()["alpha"]
	if got := row.Checks["C6.2"].Value; got != "no" {
		t.Errorf("C6.2 = %q, want no: the column followed the working tree or a local commit", got)
	}
	if got := row.Checks["T41"].Value; got != "no" {
		t.Errorf("T41 = %q, want no: an unpushed local commit counted", got)
	}
	if after := snap(); after != before {
		t.Errorf("the repo changed:\n%s\n=== after ===\n%s", before, after)
	}
}

func TestFleetAuditReconciledMinor(t *testing.T) {
	f := newFleet(t)
	f.tool("cur", nil)
	f.tool("old", map[string]string{".fake-check": "C3.10: manifest --json reconciliation is stale at v1.3; current minor is v1.10; later additions: x\nC6.2: other thing\n"})
	f.tool("miss", map[string]string{".fake-check": "C3.10: manifest --json carries no contractReconciledMinor\n"})
	f.tool("nomf", map[string]string{".fake-check": "C3.1: `nomf manifest --json` failed or is not implemented\nC1.1: x\n"})
	f.register("cur", "old", "miss", "nomf")
	rows := f.audit()
	for tool, want := range map[string]string{"cur": "current", "old": "stale v3", "miss": "missing", "nomf": "n/a"} {
		if got := rows[tool].C310.Value; got != want {
			t.Errorf("%s C3.10 = %q, want %q", tool, got, want)
		}
	}
	if o := rows["old"].Other; o == nil || *o != 1 {
		t.Errorf("old other findings = %v, want 1", o)
	}
	if o := rows["cur"].Other; o == nil || *o != 0 {
		t.Errorf("cur other findings = %v, want 0", o)
	}
}

const notesFixture = `# Notes

**1. First (C1.1).**
Status: open

Body of one.

**2. Second (C2.1).**

Status: landed abc1234; backlog 01ABC

**3. Third (C3.1).**
Status: declined — not worth it

**4. Fourth (C4.1).**
Body only, no status line.

**5. Fifth (C5.1).**
Status: open; backlog 01DEF

**6. Sixth (C6.1).**

**7. A heading that wraps
onto a second line (C7.1).**

Status: landed beef123

` + "```" + `
**8. An example inside a fence.**
Status: open
` + "```" + `

` + "````" + `
` + "```" + `
**9. Still inside the long fence.**
Status: open
` + "````" + `

**10. A heading that never closes
Status: open

**11. Eleventh (C11.1).**
Status: declined — no
`

func TestFleetAuditCountsItemStatus(t *testing.T) {
	f := newFleet(t)
	f.tool("alpha", map[string]string{
		".toolsmith/backport.md": notesFixture,
		".toolsmith/feedback.md": "**1. Only (C1.1).**\nStatus: landed deadbee\n",
	})
	f.tool("beta", nil)
	f.register("alpha", "beta")
	rows := f.audit()
	bp := rows["alpha"].Notes.Backport
	if bp == nil || (*bp)["open"] != 2 || (*bp)["landed"] != 2 || (*bp)["declined"] != 2 || (*bp)["unmarked"] != 3 {
		t.Errorf("alpha backport = %v, want open 2 landed 2 declined 2 unmarked 3", bp)
	}
	fb := rows["alpha"].Notes.Feedback
	if fb == nil || (*fb)["landed"] != 1 || (*fb)["open"] != 0 || (*fb)["unmarked"] != 0 {
		t.Errorf("alpha feedback = %v", fb)
	}
	if rows["beta"].Notes.Backport != nil || rows["beta"].Notes.Feedback != nil {
		t.Errorf("beta has no notes files, want null counts")
	}
	out, _, _ := f.run()
	if !strings.Contains(out, "o2 l2 d2 u3") {
		t.Errorf("the table lacks the compact counts o2 l2 d2 u3:\n%s", out)
	}
}

func TestFleetAuditJSONOneObjectPerTool(t *testing.T) {
	f := newFleet(t)
	f.tool("alpha", nil)
	f.tool("beta", map[string]string{".toolsmith/backport.md": "# b\n"})
	f.register("alpha", "beta", "missing")
	out, _, code := f.run("--json")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	var rows []map[string]any
	if err := json.Unmarshal([]byte(out), &rows); err != nil {
		t.Fatalf("not valid JSON: %v\n%s", err, out)
	}
	if len(rows) != 3 {
		t.Fatalf("%d objects, want 3 (alpha, beta, missing)", len(rows))
	}
}

func TestFleetAuditVerboseShowsEvidence(t *testing.T) {
	f := newFleet(t)
	f.tool("alpha", map[string]string{"go.mod": "module a\n", "flake.nix": goFlake})
	f.register("alpha")
	for _, flag := range []string{"--verbose", "--details"} {
		out, _, code := f.run(flag)
		if code != 0 || !strings.Contains(out, "== alpha (register)") || !strings.Contains(out, "lack: pinned-vendorHash") {
			t.Errorf("%s: exit %d\n%s", flag, code, out)
		}
	}
}

func TestFleetAuditFetchOnlyWithFlag(t *testing.T) {
	f := newFleet(t)
	f.tool("alpha", nil)
	f.register("alpha")
	f.audit()
	f.audit("--verbose")
	logged, _ := os.ReadFile(f.gitlg)
	if len(logged) == 0 {
		t.Fatal("the git shim logged nothing, so the test proves nothing")
	}
	for _, line := range strings.Split(string(logged), "\n") {
		if strings.Contains(line, "fetch") {
			t.Errorf("git fetch ran without --fetch: %s", line)
		}
	}
	f.audit("--fetch")
	logged, _ = os.ReadFile(f.gitlg)
	if !strings.Contains(string(logged), "fetch -q --tags origin") {
		t.Errorf("--fetch did not run git fetch -q --tags origin:\n%s", logged)
	}
}

func TestFleetAuditUsageErrors(t *testing.T) {
	f := newFleet(t)
	f.register()
	if _, errOut, code := f.run("--bogus"); code != 2 || !strings.Contains(errOut, "unknown argument") {
		t.Errorf("--bogus: exit %d, stderr %s", code, errOut)
	}
	if out, _, code := f.run("--help"); code != 0 || !strings.Contains(out, "Usage: contrib/fleet-audit") {
		t.Errorf("--help: exit %d", code)
	}
}

func TestFleetAuditFutureReconciledMinor(t *testing.T) {
	f := newFleet(t)
	f.tool("fut", map[string]string{".fake-check": "C3.10: manifest --json records future contractReconciledMinor 99; current minor is 10\n"})
	f.register("fut")
	if got := f.audit()["fut"].C310.Value; got != "future" {
		t.Errorf("C3.10 = %q, want future", got)
	}
}

func TestFleetAuditDanglingOriginHeadFallsBack(t *testing.T) {
	f := newFleet(t)
	work := f.tool("alpha", map[string]string{"contrib/publish-unstable": "#!/bin/sh\n"})
	git(t, f.env, work, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/gone")
	f.register("alpha")
	row := f.audit()["alpha"]
	if row.Error != nil || row.Checks["T41"].Value != "partial" {
		t.Errorf("alpha = %+v, want the origin/main fallback", row)
	}
}

func TestFleetAuditSkipsLinkedWorktrees(t *testing.T) {
	f := newFleet(t)
	work := f.tool("alpha", map[string]string{".toolsmith/backport.md": "# b\n"})
	git(t, f.env, work, "worktree", "add", "-q", "-b", "topic", filepath.Join(f.code, "alpha-topic"))
	f.register()
	rows := f.audit()
	if got := names(rows); got != "alpha" {
		t.Fatalf("tools = %s, want alpha only (the linked worktree is the same repo)", got)
	}
}

func TestFleetAuditConfigRefusesMoreWrongForms(t *testing.T) {
	for name, body := range map[string]string{
		"nested tools":  "fleet:\n  sub:\n    tools:\n      - ~/Code/a\n",
		"mapping item":  "fleet:\n  tools:\n    - /abs/a: x\n",
		"top flow map":  "{fleet: {tools: [~/Code/a]}}\n",
		"top flow list": "[a, b]\n",
	} {
		t.Run(name, func(t *testing.T) {
			f := newFleet(t)
			f.register()
			f.config(body)
			out, errOut, code := f.run()
			if name == "nested tools" {
				// not read as fleet.tools: accepted but contributes nothing, and the
				// empty register leaves no tools, which is a discovery error.
				if code != 2 || !strings.Contains(errOut, "no tools") {
					t.Fatalf("exit %d, stderr: %s", code, errOut)
				}
				return
			}
			if code != 2 || !strings.Contains(errOut, "config.yaml") || out != "" {
				t.Fatalf("exit %d, want a refusal naming the file:\nstdout: %s\nstderr: %s", code, out, errOut)
			}
		})
	}
}

func TestFleetAuditRegisterTolerance(t *testing.T) {
	f := newFleet(t)
	f.tool("alpha", nil)
	other := "| Name | Note |\n|---|---|\n| x | y |\n\n"
	table := strings.ReplaceAll(registerHeader, "\n", " \r\n") + strings.TrimRight(registerRow("alpha"), " \n") + "  \r\n"
	f.write(filepath.Join(f.ts, "TOOLS.md"), "# Register\n\n"+other+table)
	if got := names(f.audit()); got != "alpha" {
		t.Errorf("tools = %s, want alpha (another table first, CR and trailing blanks)", got)
	}
}

func TestFleetAuditRegisterRepoPathMustBeAbsoluteOrHome(t *testing.T) {
	f := newFleet(t)
	f.write(filepath.Join(f.ts, "TOOLS.md"), registerHeader+"| a | `Code/a` (branch `main`) | x | Go | x | x | x | x |\n")
	if _, errOut, code := f.run(); code != 2 || !strings.Contains(errOut, "does not start with") {
		t.Errorf("exit %d, stderr: %s", code, errOut)
	}
}

// C3.10 picks FLEET_AUDIT_TOOLSMITH, then a build of this checkout, then PATH.
func TestFleetAuditToolsmithSelection(t *testing.T) {
	stub := func(path, line string) {
		writeExecutable(t, path, "#!/bin/sh\necho '"+line+"'\nexit 1\n")
	}
	t.Run("built from the checkout beats PATH", func(t *testing.T) {
		f := newFleet(t)
		f.tool("alpha", nil)
		f.register("alpha")
		if err := os.MkdirAll(filepath.Join(f.ts, "cmd", "toolsmith"), 0o755); err != nil {
			t.Fatal(err)
		}
		built := "#!/bin/sh\necho \"C3.10: manifest --json reconciliation is stale at v1.4; current minor is v1.10\"\nexit 1\n"
		bin := filepath.Join(f.root, "bin")
		// the go shim writes the binary named by -o
		writeExecutable(t, filepath.Join(bin, "go"), "#!/bin/sh\nwhile [ $# -gt 0 ]; do [ \"$1\" = -o ] && out=$2; shift; done\nprintf '%s' '"+built+"' > \"$out\"\nchmod +x \"$out\"\n")
		if got := f.audit()["alpha"].C310.Value; got != "stale v4" {
			t.Errorf("C3.10 = %q, want the checkout build (stale v4), not the PATH stub", got)
		}
	})
	t.Run("override beats the build", func(t *testing.T) {
		f := newFleet(t)
		f.tool("alpha", nil)
		f.register("alpha")
		if err := os.MkdirAll(filepath.Join(f.ts, "cmd", "toolsmith"), 0o755); err != nil {
			t.Fatal(err)
		}
		ov := filepath.Join(f.root, "override")
		stub(ov, "C3.10: manifest --json carries no contractReconciledMinor")
		f.env = append(f.env, "FLEET_AUDIT_TOOLSMITH="+ov)
		if got := f.audit()["alpha"].C310.Value; got != "missing" {
			t.Errorf("C3.10 = %q, want missing from the override", got)
		}
	})
	t.Run("falls back to PATH", func(t *testing.T) {
		f := newFleet(t)
		f.tool("alpha", nil)
		f.register("alpha")
		if got := f.audit()["alpha"].C310.Value; got != "current" {
			t.Errorf("C3.10 = %q, want current from the PATH stub", got)
		}
	})
}

func TestFleetAuditCheckExitOneWithoutOutputIsError(t *testing.T) {
	f := newFleet(t)
	f.tool("silent", map[string]string{".fake-fail": "x\n"})
	f.tool("fine", nil)
	f.register("silent", "fine")
	rows := f.audit()
	if got := rows["silent"].C310.Value; got != "error" {
		t.Errorf("silent C3.10 = %q, want error", got)
	}
	if got := rows["fine"].C310.Value; got != "current" {
		t.Errorf("fine C3.10 = %q, want current", got)
	}
}

func TestFleetAuditJSONNamesTheToolsmithBinary(t *testing.T) {
	f := newFleet(t)
	f.tool("alpha", nil)
	f.register("alpha")
	out, _, _ := f.run("--json")
	var rows []map[string]any
	if err := json.Unmarshal([]byte(out), &rows); err != nil {
		t.Fatal(err)
	}
	got, _ := rows[0]["toolsmith"].(string)
	if !strings.HasSuffix(got, "/bin/toolsmith") {
		t.Errorf("toolsmith = %q, want the PATH stub", got)
	}
}

// An exported override in the developer's shell must not reach the cases.
func TestFleetAuditTestEnvDropsFleetAuditVariables(t *testing.T) {
	t.Setenv("FLEET_AUDIT_TOOLSMITH", "/bin/true")
	t.Setenv("FLEET_AUDIT_CHECK_TIMEOUT", "1")
	f := newFleet(t)
	for _, kv := range f.env {
		if strings.HasPrefix(kv, "FLEET_AUDIT_") {
			t.Errorf("the test env carries %s", kv)
		}
	}
}

const declaresContract = "package manifest\n\nconst Contract = \"toolsmith/v1\"\n"

// A tool with no notes and no register row is found by the contract string
// that its default branch declares.
func TestFleetAuditScanFindsTheContractString(t *testing.T) {
	f := newFleet(t)
	f.register()
	f.tool("declares", map[string]string{"internal/manifest/manifest.go": declaresContract})
	f.tool("latermajor", map[string]string{"internal/manifest/contract.go": "const c = \"toolsmith/v12\"\n"})
	f.tool("elsewhere", map[string]string{"internal/other/manifest.go": declaresContract})
	f.tool("nested", map[string]string{
		"internal/manifest/sub/manifest.go":              declaresContract,
		"assets/_skeleton/internal/manifest/manifest.go": declaresContract,
	})
	f.tool("notgo", map[string]string{"internal/manifest/README.md": declaresContract})
	f.tool("otherstring", map[string]string{"internal/manifest/manifest.go": "const c = \"toolsmith/vNext\"\n"})

	// Only the default branch counts, in both directions.
	local := f.tool("localonly", nil)
	f.write(filepath.Join(local, "internal", "manifest", "manifest.go"), declaresContract)
	git(t, f.env, local, "add", "-A")
	git(t, f.env, local, "commit", "-q", "-m", "feat: local only")
	stale := f.tool("stale", nil)
	f.write(filepath.Join(stale, "internal", "manifest", "manifest.go"), declaresContract)
	git(t, f.env, stale, "add", "-A")
	git(t, f.env, stale, "commit", "-q", "-m", "feat: adopt")
	git(t, f.env, stale, "push", "-q", "origin", "main")
	git(t, f.env, stale, "reset", "-q", "--hard", "HEAD~1")

	// The default-branch fallback applies to the scan too.
	dangling := f.tool("dangling", map[string]string{"internal/manifest/manifest.go": declaresContract})
	git(t, f.env, dangling, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/gone")

	// A linked worktree of a declaring tool is still not a second tool.
	git(t, f.env, filepath.Join(f.code, "declares"), "worktree", "add", "-q", "-b", "topic", filepath.Join(f.code, "declares-topic"))

	rows := f.audit()
	if got := names(rows); got != "dangling,declares,latermajor,stale" {
		t.Fatalf("tools = %s, want dangling,declares,latermajor,stale", got)
	}
	if s := strings.Join(rows["declares"].Sources, "+"); s != "scan" {
		t.Errorf("sources = %s, want scan", s)
	}
}

func TestFleetAuditIgnoreFiltersTheScanOnly(t *testing.T) {
	f := newFleet(t)
	notes := map[string]string{".toolsmith/backport.md": "# b\n"}
	for _, n := range []string{"kept", "abandoned", "registered", "configured"} {
		f.tool(n, notes)
	}
	f.tool("oldcontract", map[string]string{"internal/manifest/manifest.go": declaresContract})
	f.register("registered")
	// one path goes through a symlink: ignore matches by real path.
	link := filepath.Join(f.root, "link")
	if err := os.Symlink(filepath.Join(f.code, "abandoned"), link); err != nil {
		t.Fatal(err)
	}
	f.config("fleet:\n  ignore:\n    - " + link + "\n    - \"~/Code/oldcontract\"  # done\n    - ~/Code/registered\n    - ~/Code/configured\n    - ~/Code/gone\n" +
		"  tools:\n    - ~/Code/configured\n")
	rows := f.audit()
	if got := names(rows); got != "configured,kept,registered" {
		t.Fatalf("tools = %s, want configured,kept,registered", got)
	}
	for tool, want := range map[string]string{"registered": "register", "configured": "config", "kept": "scan"} {
		if got := strings.Join(rows[tool].Sources, "+"); got != want {
			t.Errorf("%s sources = %s, want %s", tool, got, want)
		}
	}
}

func TestFleetAuditIgnoreAcceptsAnEmptyList(t *testing.T) {
	f := newFleet(t)
	f.tool("alpha", nil)
	f.register("alpha")
	f.config("fleet:\n  tools: []\n  ignore: []\n")
	if got := names(f.audit()); got != "alpha" {
		t.Fatalf("tools = %s", got)
	}
}

// pushThenRewind gives origin/main n commits that local main lacks.
func (f *fleet) pushThenRewind(work string, n int) {
	f.t.Helper()
	for i := range n {
		git(f.t, f.env, work, "commit", "-q", "--allow-empty", "-m", fmt.Sprintf("chore: %d", i))
	}
	git(f.t, f.env, work, "push", "-q", "origin", "main")
	git(f.t, f.env, work, "reset", "-q", "--hard", fmt.Sprintf("HEAD~%d", n))
}

func TestFleetAuditCheckoutColumn(t *testing.T) {
	str := func(s string) *string { return &s }
	cases := []struct {
		name               string
		setup              func(f *fleet, work string)
		cell               string
		branch             *string
		ahead, behind      int
		localDefault       *checkoutCounts
		changed, untracked int
	}{
		{name: "clean", setup: func(*fleet, string) {}, cell: "main", branch: str("main")},
		{name: "stale", setup: func(f *fleet, w string) { f.pushThenRewind(w, 3) }, cell: "main -3", branch: str("main"), behind: 3},
		{name: "diverged", setup: func(f *fleet, w string) {
			f.pushThenRewind(w, 1)
			git(f.t, f.env, w, "commit", "-q", "--allow-empty", "-m", "feat: a")
			git(f.t, f.env, w, "commit", "-q", "--allow-empty", "-m", "feat: b")
		}, cell: "main +2 -1", branch: str("main"), ahead: 2, behind: 1},
		{name: "dirty", setup: func(f *fleet, w string) {
			// a user setting that hides untracked files must not hide them here.
			git(f.t, f.env, w, "config", "status.showUntrackedFiles", "no")
			f.write(filepath.Join(w, "README.md"), "edited\n")
			f.write(filepath.Join(w, "staged"), "x\n")
			git(f.t, f.env, w, "add", "staged")
			f.write(filepath.Join(w, "new file"), "x\n")
		}, cell: "main m2 ?1", branch: str("main"), changed: 2, untracked: 1},
		{name: "other branch, stale default", setup: func(f *fleet, w string) {
			f.pushThenRewind(w, 2)
			git(f.t, f.env, w, "switch", "-q", "-c", "feat/topic", "origin/main")
			git(f.t, f.env, w, "commit", "-q", "--allow-empty", "-m", "feat: t")
		}, cell: "feat/topic +1 (main -2)", branch: str("feat/topic"), ahead: 1, localDefault: &checkoutCounts{Behind: 2}},
		{name: "other branch, current default", setup: func(f *fleet, w string) {
			git(f.t, f.env, w, "switch", "-q", "-c", "topic")
		}, cell: "topic", branch: str("topic"), localDefault: &checkoutCounts{}},
		{name: "other branch, no local default", setup: func(f *fleet, w string) {
			git(f.t, f.env, w, "branch", "-q", "-m", "main", "topic")
		}, cell: "topic", branch: str("topic")},
		{name: "detached", setup: func(f *fleet, w string) {
			f.pushThenRewind(w, 1)
			git(f.t, f.env, w, "switch", "-q", "--detach")
		}, cell: "detached -1 (main -1)", behind: 1, localDefault: &checkoutCounts{Behind: 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFleet(t)
			tc.setup(f, f.tool("alpha", nil))
			f.register("alpha")
			co := f.audit()["alpha"].Checkout
			if co == nil || co.Ahead == nil || co.Behind == nil || co.Changed == nil || co.Untracked == nil {
				t.Fatalf("checkout = %+v, want every count", co)
			}
			if co.Value != tc.cell {
				t.Errorf("cell = %q, want %q (%s)", co.Value, tc.cell, co.Detail)
			}
			if got := [4]int{*co.Ahead, *co.Behind, *co.Changed, *co.Untracked}; got != [4]int{tc.ahead, tc.behind, tc.changed, tc.untracked} {
				t.Errorf("ahead, behind, changed, untracked = %v", got)
			}
			if (co.Branch == nil) != (tc.branch == nil) || (co.Branch != nil && *co.Branch != *tc.branch) {
				t.Errorf("branch = %v, want %v", co.Branch, tc.branch)
			}
			if (co.LocalDefault == nil) != (tc.localDefault == nil) || (co.LocalDefault != nil && *co.LocalDefault != *tc.localDefault) {
				t.Errorf("localDefault = %+v, want %+v", co.LocalDefault, tc.localDefault)
			}
			out, _, code := f.run("--verbose")
			if code != 0 || !strings.Contains(out, "main@") || !strings.Contains(out, "checkout "+tc.cell+" (") || !strings.Contains(out, co.Detail) {
				t.Errorf("--verbose lacks the evidence %q: exit %d\n%s", co.Detail, code, out)
			}
		})
	}
}

func TestFleetAuditCheckoutWithoutCommits(t *testing.T) {
	f := newFleet(t)
	work := f.tool("alpha", nil)
	git(t, f.env, work, "switch", "-q", "--orphan", "fresh")
	f.register("alpha")
	co := f.audit()["alpha"].Checkout
	if co == nil || co.Value != "fresh (no commits)" || co.Ahead != nil || co.Behind != nil {
		t.Errorf("checkout = %+v, want no ahead/behind counts", co)
	}
}

// The column is only as fresh as the last fetch, and says which it was.
func TestFleetAuditCheckoutFollowsFetch(t *testing.T) {
	f := newFleet(t)
	work := f.tool("alpha", nil)
	other := filepath.Join(f.root, "other")
	git(t, f.env, f.root, "clone", "-q", filepath.Join(f.root, "origins", "alpha.git"), other)
	git(t, f.env, other, "commit", "-q", "--allow-empty", "-m", "feat: elsewhere")
	git(t, f.env, other, "push", "-q", "origin", "main")
	f.register("alpha")
	if co := f.audit()["alpha"].Checkout; co.Value != "main" || !strings.Contains(co.Detail, "last fetch") {
		t.Errorf("without --fetch: %+v", co)
	}
	if co := f.audit("--fetch")["alpha"].Checkout; co.Value != "main -1" || !strings.Contains(co.Detail, "fetched in this run") {
		t.Errorf("with --fetch: %+v", co)
	}
	git(t, f.env, work, "remote", "set-url", "origin", filepath.Join(f.root, "gone.git"))
	if co := f.audit("--fetch")["alpha"].Checkout; co.Value != "main -1" || !strings.Contains(co.Detail, "fetch failed") {
		t.Errorf("with a failed fetch: %+v", co)
	}
}

// `git status` refreshes the index when a file's stat data changed; the audit
// must not.
func TestFleetAuditCheckoutDoesNotRefreshTheIndex(t *testing.T) {
	f := newFleet(t)
	work := f.tool("alpha", nil)
	f.register("alpha")
	readme, index := filepath.Join(work, "README.md"), filepath.Join(work, ".git", "index")
	past := time.Now().Add(-time.Hour)
	if err := os.Chtimes(readme, past, past); err != nil {
		t.Fatal(err)
	}
	read := func() []byte {
		b, err := os.ReadFile(index)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	before := read()
	f.audit()
	if !bytes.Equal(before, read()) {
		t.Error("the audit rewrote the index")
	}
	git(t, f.env, work, "status", "--porcelain")
	if bytes.Equal(before, read()) {
		t.Error("a plain git status left the index alone, so this test proves nothing")
	}
}

// Every table row, error rows included, has one cell per header column.
func TestFleetAuditErrorRowsKeepTheCellCount(t *testing.T) {
	f := newFleet(t)
	f.tool("alpha", nil)
	bare := filepath.Join(f.code, "noorigin")
	git(t, f.env, f.root, "init", "-q", "-b", "main", bare)
	f.register("alpha", "gone", "noorigin")
	out, _, code := f.run()
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 4 {
		t.Fatalf("%d lines, want a header and 3 rows:\n%s", len(lines), out)
	}
	header := strings.Fields(lines[0])
	if strings.Join(header[:5], " ") != "tool source branch@tip checkout release" {
		t.Errorf("header = %v", header)
	}
	for _, line := range lines[2:] {
		// tool, source and the error text, then a dash for each other column
		got, want := 0, len(header)-3
		for _, field := range strings.Fields(line) {
			if field == "-" {
				got++
			}
		}
		if got != want {
			t.Errorf("%d dash cells, want %d: %s", got, want, line)
		}
	}
	if co := f.audit()["gone"].Checkout; co != nil {
		t.Errorf("gone has a checkout: %+v", co)
	}
}

// Without go every tool gets a C3.1 finding; the audit names the real cause.
func TestFleetAuditSaysOnceThatGoIsMissing(t *testing.T) {
	f := newFleet(t)
	fake := map[string]string{".fake-check": "C3.1: `x manifest --json` failed or is not implemented\n"}
	f.tool("alpha", fake)
	f.tool("beta", fake)
	f.register("alpha", "beta")
	if _, errOut, _ := f.run(); strings.Contains(errOut, "go is not on PATH") {
		t.Fatalf("the note shows with go on PATH: %s", errOut)
	}
	// a PATH with the shims and the tools the script needs, but no go
	tools := filepath.Join(f.root, "tools")
	if err := os.MkdirAll(tools, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"awk", "basename", "bash", "cat", "dirname", "grep", "jq", "mktemp", "realpath", "rm", "sed", "tar", "timeout", "wc"} {
		p, err := exec.LookPath(name)
		if err != nil {
			t.Skipf("%s not on PATH", name)
		}
		if err := os.Symlink(p, filepath.Join(tools, name)); err != nil {
			t.Fatal(err)
		}
	}
	f.env = append(f.env, "PATH="+filepath.Join(f.root, "bin")+string(os.PathListSeparator)+tools)
	out, errOut, code := f.run("--verbose")
	if code != 0 || strings.Count(errOut, "go is not on PATH") != 1 || !strings.Contains(errOut, "nix develop") {
		t.Errorf("exit %d, want one note on stderr:\n%s", code, errOut)
	}
	if got := strings.Count(out, "go is not on PATH"); got != 2 {
		t.Errorf("%d C3.10 details name the cause, want 2:\n%s", got, out)
	}
}
