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
		"#!/bin/sh\nif [ -s .fake-check ]; then cat .fake-check; exit 1; fi\nexit 0\n")
	f.env = append(gitTestEnv(root), "HOME="+f.home, "XDG_CONFIG_HOME="+f.xdg,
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
	git(f.t, f.env, f.root, "init", "-q", "--bare", "-b", "main", origin)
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

type auditRow struct {
	Tool    string   `json:"tool"`
	Path    string   `json:"path"`
	Sources []string `json:"sources"`
	Error   *string  `json:"error"`
	Release *string  `json:"release"`
	Checks  map[string]struct {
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

var fullKit = map[string]string{
	"go.mod":                         "module x\n",
	"scripts/install.sh":             "#!/bin/sh\n",
	".github/workflows/release.yml":  "run: cp x dist/x-install.sh\n",
	"vendor/modules.txt":             "# x\n",
	"flake.nix":                      "{ vendorHash = \"sha256-x\"; }\n",
	"contrib/update-vendor-hash":     "#!/bin/sh\n",
	".pre-commit-config.yaml":        "repos:\n  - hooks:\n      - id: vendor-hash\n",
	"contrib/promote-stable":         "#!/bin/sh\n",
	"contrib/lib/binary-flake.sh":    "#!/bin/sh\n",
	"contrib/binary-flake.nix.in":    "x\n",
	"contrib/publish-unstable":       "#!/bin/sh\n",
	".github/workflows/unstable.yml": "name: Unstable\n",
	"cliff.toml":                     "[git]\ntag_pattern = \"^v[0-9]+$\"\n",
}

func TestFleetAuditFeatureColumns(t *testing.T) {
	f := newFleet(t)
	f.tool("full", fullKit, "v0.1.0", "v1.2.3", "v1.10.0", "v1.2.3-rc1", "bin-v9.0.0")
	f.tool("bare", map[string]string{"go.mod": "module y\n"})
	gl := map[string]string{
		"go.mod":                      "module z\n",
		"scripts/install.sh":          "#!/bin/sh\n",
		".gitlab-ci.yml":              "release:\n  script: [upload x-install.sh]\nunstable:\n  script: [true]\n",
		"contrib/publish-unstable":    "#!/bin/sh\n",
		"contrib/stable-flake.nix.in": "old\n",
		"contrib/promote-stable":      "#!/bin/sh\n",
	}
	f.tool("lab", gl)
	f.tool("nongo", map[string]string{"README.md": "x\n"})
	f.register("full", "bare", "lab", "nongo")
	rows := f.audit()

	want := map[string]map[string]string{
		"full":  {"T37/T42": "yes", "T44": "yes", "T39": "yes", "T41": "yes", "C6.2": "yes"},
		"bare":  {"T37/T42": "no", "T44": "no", "T39": "no", "T41": "no", "C6.2": "no"},
		"lab":   {"T37/T42": "yes", "T44": "no", "T39": "partial", "T41": "yes", "C6.2": "no"},
		"nongo": {"T44": "n/a"},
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
	work := f.tool("alpha", nil)
	f.write(filepath.Join(work, "contrib", "publish-unstable"), "#!/bin/sh\n")
	f.write(filepath.Join(work, "cliff.toml"), "tag_pattern = \"x\"\n")
	f.register("alpha")
	if got := f.audit()["alpha"].Checks["T41"].Value; got != "no" {
		t.Errorf("T41 = %q, want no: an untracked working-tree file counted", got)
	}
	if _, err := os.Stat(filepath.Join(work, "README.md")); err != nil {
		t.Errorf("the working tree changed: %v", err)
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
	if bp == nil || (*bp)["open"] != 2 || (*bp)["landed"] != 1 || (*bp)["declined"] != 1 || (*bp)["unmarked"] != 2 {
		t.Errorf("alpha backport = %v, want open 2 landed 1 declined 1 unmarked 2", bp)
	}
	fb := rows["alpha"].Notes.Feedback
	if fb == nil || (*fb)["landed"] != 1 || (*fb)["open"] != 0 || (*fb)["unmarked"] != 0 {
		t.Errorf("alpha feedback = %v", fb)
	}
	if rows["beta"].Notes.Backport != nil || rows["beta"].Notes.Feedback != nil {
		t.Errorf("beta has no notes files, want null counts")
	}
	out, _, _ := f.run()
	if !strings.Contains(out, "o2 l1 d1 u2") {
		t.Errorf("the table lacks the compact counts o2 l1 d1 u2:\n%s", out)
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
	f.tool("alpha", map[string]string{"go.mod": "module a\n"})
	f.register("alpha")
	for _, flag := range []string{"--verbose", "--details"} {
		out, _, code := f.run(flag)
		if code != 0 || !strings.Contains(out, "== alpha (register)") || !strings.Contains(out, "lack: vendor/modules.txt") {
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
