package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// contrib/release's tag arithmetic, run against a real git repository with a
// local bare repository for origin (no network). The gate tools are fakes
// that succeed, make is real and runs a three-target Makefile, and
// promote-stable is a stub that records its arguments, so a case shows only
// which tag the script computed and where it pushed it. Needs bash, git and
// make on PATH. The nix build never runs this test (flake.nix builds only
// subPackages, so the checkPhase skips scripts/).
//
// gh and glab are PATH shims too (see writeCLIShim), so no case reaches a
// real forge: by default they fail like a CLI that is not logged in.

type releaseRepo struct {
	t      *testing.T
	env    []string
	work   string
	origin string
	log    string // promote-stable's recorded arguments
	bin    string // the PATH shims
	state  string // the gh and glab shims' answers and call log
}

func newReleaseRepo(t *testing.T) *releaseRepo {
	t.Helper()
	for _, tool := range []string{"bash", "git", "make"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not on PATH", tool)
		}
	}
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	// Every precondition tool the script checks for, except git and make.
	for _, tool := range []string{"git-cliff", "go", "golangci-lint", "shellcheck", "pre-commit", "curl", "nix"} {
		writeExecutable(t, filepath.Join(bin, tool), "#!/bin/sh\nexit 0\n")
	}
	r := &releaseRepo{
		t:      t,
		work:   filepath.Join(root, "work"),
		origin: filepath.Join(root, "origin.git"),
		log:    filepath.Join(root, "promote.log"),
		bin:    bin,
		state:  filepath.Join(root, "shim"),
	}
	if err := os.MkdirAll(r.state, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, cli := range []string{"gh", "glab"} {
		writeExecutable(t, filepath.Join(bin, cli), cliShim)
	}
	r.env = append(gitTestEnv(root), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"SHIM_STATE="+r.state, "RELEASE_LOOKUP_TRIES=3", "RELEASE_LOOKUP_DELAY=0", "RELEASE_WATCH_INTERVAL=0")
	git(t, r.env, root, "init", "-q", "--bare", "-b", "main", r.origin)
	git(t, r.env, root, "init", "-q", "-b", "main", r.work)
	git(t, r.env, r.work, "remote", "add", "origin", r.origin)

	script, err := os.ReadFile(filepath.Join("..", "contrib", "release"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(r.work, "contrib"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeExecutable(t, filepath.Join(r.work, "contrib", "release"), string(script))
	writeExecutable(t, filepath.Join(r.work, "contrib", "promote-stable"),
		"#!/bin/sh\necho \"$*\" >> '"+r.log+"'\n")
	// release-notes must write $(DIST)/RELEASE_NOTES.md for the tag message.
	makefile := "DIST ?= dist\n.PHONY: check race release-notes\ncheck race:\n\t@true\n" +
		"release-notes:\n\t@mkdir -p $(DIST) && echo '## [$(TAG)] notes' > $(DIST)/RELEASE_NOTES.md\n"
	if err := os.WriteFile(filepath.Join(r.work, "Makefile"), []byte(makefile), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(r.work, ".gitignore"), []byte("dist/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, r.env, r.work, "add", "-A")
	r.commit("chore: start")
	git(t, r.env, r.work, "push", "-q", "origin", "main")
	return r
}

func (r *releaseRepo) commit(msg string) {
	r.t.Helper()
	git(r.t, r.env, r.work, "commit", "-q", "--allow-empty", "-m", msg)
}

func (r *releaseRepo) release(args ...string) (string, int) {
	r.t.Helper()
	cmd := exec.Command("bash", append([]string{filepath.Join("contrib", "release")}, args...)...)
	cmd.Dir = r.work
	cmd.Env = r.env
	out, err := cmd.CombinedOutput()
	if ee, ok := err.(*exec.ExitError); ok {
		return string(out), ee.ExitCode()
	} else if err != nil {
		r.t.Fatal(err)
	}
	return string(out), 0
}

func (r *releaseRepo) localTags() []string {
	return strings.Fields(git(r.t, r.env, r.work, "tag", "--list"))
}

func (r *releaseRepo) originTags() []string {
	return strings.Fields(git(r.t, r.env, r.work, "--git-dir", r.origin, "tag", "--list"))
}

// The first release is explicit: a bump with no release tag refuses, and
// names the explicit form. Tags outside the release namespace (a milestone,
// an rc, the stable branch's bin- tag) are not release tags.
func TestReleaseBumpRefusesWithoutReleaseTag(t *testing.T) {
	for _, flag := range []string{"--major", "--minor", "--patch"} {
		t.Run(flag, func(t *testing.T) {
			r := newReleaseRepo(t)
			for _, tag := range []string{"phase-1", "v1.0.0-rc1", "bin-v1.0.0"} {
				git(t, r.env, r.work, "tag", tag)
			}
			r.commit("feat: more")
			before := r.localTags()
			out, code := r.release(flag)
			if code != 1 {
				t.Fatalf("exit %d, want 1:\n%s", code, out)
			}
			if !strings.Contains(out, "no release tag exists yet") || !strings.Contains(out, "contrib/release v0.0.0") {
				t.Errorf("refusal does not name the explicit first release:\n%s", out)
			}
			if got := r.localTags(); strings.Join(got, " ") != strings.Join(before, " ") {
				t.Errorf("tags changed: %v -> %v", before, got)
			}
			if got := r.originTags(); len(got) != 0 {
				t.Errorf("origin got tags: %v", got)
			}
		})
	}
}

func TestReleaseUsageNamesExplicitFirstRelease(t *testing.T) {
	r := newReleaseRepo(t)
	out, code := r.release("--help")
	if code != 0 {
		t.Fatalf("exit %d, want 0:\n%s", code, out)
	}
	if !strings.Contains(out, "contrib/release v0.0.0") {
		t.Errorf("usage does not name the explicit first release:\n%s", out)
	}
}

// The explicit form cuts the first release.
func TestReleaseExplicitFirstRelease(t *testing.T) {
	r := newReleaseRepo(t)
	out, code := r.release("v0.0.0")
	if code != 0 {
		t.Fatalf("exit %d, want 0:\n%s", code, out)
	}
	if got := r.originTags(); strings.Join(got, " ") != "v0.0.0" {
		t.Errorf("origin tags = %v, want [v0.0.0]", got)
	}
}

// T33's flow: a baseline v0.0.0 that exists only locally counts as the
// latest release, so --patch cuts v0.0.1; only the new tag is pushed.
func TestReleaseBumpFromLocalBaseline(t *testing.T) {
	r := newReleaseRepo(t)
	git(t, r.env, r.work, "tag", "v0.0.0")
	r.commit("feat: first change")
	out, code := r.release("--patch")
	if code != 0 {
		t.Fatalf("exit %d, want 0:\n%s", code, out)
	}
	if !strings.Contains(out, "Releasing v0.0.0 -> v0.0.1") {
		t.Errorf("did not bump from the baseline:\n%s", out)
	}
	if got := r.originTags(); strings.Join(got, " ") != "v0.0.1" {
		t.Errorf("origin tags = %v, want only [v0.0.1] (the baseline stays local)", got)
	}
	if logged, _ := os.ReadFile(r.log); !strings.Contains(string(logged), "v0.0.1") {
		t.Errorf("promote-stable was not run for v0.0.1: %q", logged)
	}
}

// rc and bin- tags are not release tags, so a bump counts from the newest
// plain vX.Y.Z even when an rc tag is newer.
func TestReleaseBumpIgnoresRcAndBinTags(t *testing.T) {
	r := newReleaseRepo(t)
	git(t, r.env, r.work, "tag", "v0.1.0")
	r.commit("feat: next")
	git(t, r.env, r.work, "tag", "v0.2.0-rc1")
	git(t, r.env, r.work, "tag", "bin-v0.3.0")
	out, code := r.release("--minor")
	if code != 0 {
		t.Fatalf("exit %d, want 0:\n%s", code, out)
	}
	if !strings.Contains(out, "Releasing v0.1.0 -> v0.2.0") {
		t.Errorf("rc or bin- tag was taken for the latest release:\n%s", out)
	}
}

// Release tags that exist but are out of reach must not read as "no release
// yet": cutting v0.0.0 then would put a release below the existing ones.
func TestReleaseBumpWithUnreachableTags(t *testing.T) {
	wantReachable := func(t *testing.T, out string, code int) {
		t.Helper()
		if code != 1 {
			t.Fatalf("exit %d, want 1:\n%s", code, out)
		}
		if !strings.Contains(out, "no release tag is reachable from HEAD") {
			t.Errorf("refusal does not say the tags are unreachable:\n%s", out)
		}
		if strings.Contains(out, "cut the first one explicitly") {
			t.Errorf("refusal tells the user to cut v0.0.0:\n%s", out)
		}
	}
	t.Run("shallow clone", func(t *testing.T) {
		r := newReleaseRepo(t)
		git(t, r.env, r.work, "tag", "v0.1.0")
		r.commit("feat: next")
		git(t, r.env, r.work, "push", "-q", "origin", "main", "v0.1.0")
		clone := filepath.Join(filepath.Dir(r.work), "shallow")
		git(t, r.env, filepath.Dir(r.work), "clone", "-q", "--depth", "1", "file://"+r.origin, clone)
		r.work = clone
		out, code := r.release("--patch")
		wantReachable(t, out, code)
	})
	t.Run("tag on a side branch", func(t *testing.T) {
		r := newReleaseRepo(t)
		git(t, r.env, r.work, "checkout", "-q", "-b", "side")
		r.commit("feat: side")
		git(t, r.env, r.work, "tag", "v0.1.0")
		git(t, r.env, r.work, "checkout", "-q", "main")
		out, code := r.release("--patch")
		wantReachable(t, out, code)
	})
}

// The glob lets extra dot segments through, which a bump cannot increment.
func TestReleaseBumpRefusesMalformedLatestTag(t *testing.T) {
	r := newReleaseRepo(t)
	git(t, r.env, r.work, "tag", "v1.2.3.4")
	r.commit("feat: next")
	out, code := r.release("--patch")
	if code != 1 {
		t.Fatalf("exit %d, want 1:\n%s", code, out)
	}
	if !strings.Contains(out, "v1.2.3.4 is not vX.Y.Z") {
		t.Errorf("refusal does not name the tag:\n%s", out)
	}
	if strings.Contains(out, "syntax error") || strings.Contains(out, "value too great") {
		t.Errorf("arithmetic error leaked:\n%s", out)
	}
}

// An explicit tag must be plain vX.Y.Z (cliff's tag_pattern and the stamp
// agree on that namespace).
func TestReleaseExplicitTagMustBePlain(t *testing.T) {
	for _, tag := range []string{"v1.2.3-rc1", "v1.2"} {
		t.Run(tag, func(t *testing.T) {
			r := newReleaseRepo(t)
			out, code := r.release(tag)
			if code != 1 {
				t.Fatalf("exit %d, want 1:\n%s", code, out)
			}
			if !strings.Contains(out, "Usage: contrib/release") {
				t.Errorf("no usage text:\n%s", out)
			}
			if got := r.localTags(); len(got) != 0 {
				t.Errorf("tags created: %v", got)
			}
		})
	}
}

// --- Watching the CI run ---

// cliShim stands in for gh and glab. A call is keyed by its first two
// arguments (run-list, ci-get, ...) and appended to $SHIM_STATE/calls. The
// key's answers are the files $SHIM_STATE/KEY.1, KEY.2, ...: call N prints
// file N (the last file repeats), then exits with KEY.rc (default 0). A key
// with no files and no .rc exits 1, like a CLI that is not logged in.
// KEY.sleep makes the call wait first, so a test can interrupt it.
const cliShim = `#!/bin/sh
d="$SHIM_STATE"
key="$1-$2"
echo "$(basename "$0") $*" >> "$d/calls"
n=$(cat "$d/$key.count" 2>/dev/null || echo 0)
n=$((n + 1))
echo "$n" > "$d/$key.count"
m=$(ls "$d" | grep -c "^$key\\.[0-9][0-9]*$")
if [ "$m" -eq 0 ] && [ ! -f "$d/$key.rc" ]; then exit 1; fi
[ "$n" -le "$m" ] || n=$m
[ ! -f "$d/$key.sleep" ] || sleep "$(cat "$d/$key.sleep")"
[ ! -f "$d/$key.$n" ] || cat "$d/$key.$n"
if [ -f "$d/$key.rc" ]; then exit "$(cat "$d/$key.rc")"; fi
exit 0
`

// shim sets the answers of one shim call key (see cliShim).
func (r *releaseRepo) shim(key string, answers ...string) {
	r.t.Helper()
	for i, a := range answers {
		name := filepath.Join(r.state, key+"."+string(rune('1'+i)))
		if err := os.WriteFile(name, []byte(a), 0o644); err != nil {
			r.t.Fatal(err)
		}
	}
}

func (r *releaseRepo) shimRC(key, rc string) {
	r.t.Helper()
	if err := os.WriteFile(filepath.Join(r.state, key+".rc"), []byte(rc), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func (r *releaseRepo) shimSleep(key, seconds string) {
	r.t.Helper()
	if err := os.WriteFile(filepath.Join(r.state, key+".sleep"), []byte(seconds), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func (r *releaseRepo) calls() string {
	b, _ := os.ReadFile(filepath.Join(r.state, "calls"))
	return string(b)
}

func (r *releaseRepo) promoteLog() string {
	b, _ := os.ReadFile(r.log)
	return strings.TrimSpace(string(b))
}

// forgeCase holds what differs between the two overlays: the CLI, the
// answers its shim gives, and the words the script prints.
type forgeCase struct {
	cli         string
	dispatchKey string // the shim key of the start of the unstable run
	listKey     string
	watchKey    string
	runLine     string // what the run lookup prints: "ID URL"
	dispatchOut string // what starting the unstable run prints
	watchPass   func(r *releaseRepo)
	watchFail   func(r *releaseRepo)
	watchLost   func(r *releaseRepo)
	watchHang   func(r *releaseRepo)
	blockTitle  string // the release run block's heading, up to the tag
	failedWords string // the start of the error line for a failed release run
	unstFailed  string // the error line for a failed unstable run
	published   string // a line the unstable success prints
}

func currentForge(t *testing.T) forgeCase {
	t.Helper()
	script, err := os.ReadFile(filepath.Join("..", "contrib", "release"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(script), "CLI=glab\n") {
		return forgeCase{
			cli:         "glab",
			dispatchKey: "ci-run",
			listKey:     "ci-list",
			watchKey:    "ci-get",
			runLine:     "4242 https://gitlab.example.com/grp/tool/-/pipelines/4242",
			dispatchOut: "Created pipeline (id: 777), status: created, ref: main, weburl: https://gitlab.example.com/grp/tool/-/pipelines/777\n",
			watchPass:   func(r *releaseRepo) { r.shim("ci-get", "running\n", "\"success\"\n") },
			watchFail:   func(r *releaseRepo) { r.shim("ci-get", "running\n", "failed\n") },
			watchLost:   func(r *releaseRepo) { r.shimRC("ci-get", "1") },
			watchHang: func(r *releaseRepo) {
				r.shim("ci-get", "running\n")
				r.shimSleep("ci-get", "30")
			},
			blockTitle:  "Release pipeline (tag pipeline on ",
			failedWords: "error: the release-tag pipeline failed for ",
			unstFailed:  "error: the unstable pipeline failed for origin/main",
			published:   "newest unstable-",
		}
	}
	return forgeCase{
		cli:         "gh",
		dispatchKey: "workflow-run",
		listKey:     "run-list",
		watchKey:    "run-watch",
		runLine:     "4242 https://github.com/own/tool/actions/runs/4242",
		dispatchOut: "https://github.com/own/tool/actions/runs/777\n",
		watchPass:   func(r *releaseRepo) { r.shimRC("run-watch", "0") },
		watchFail: func(r *releaseRepo) {
			r.shimRC("run-watch", "1")
			r.shim("run-view", "completed failure\n")
		},
		watchLost: func(r *releaseRepo) {
			r.shimRC("run-watch", "1")
			r.shimRC("run-view", "1")
		},
		watchHang: func(r *releaseRepo) {
			r.shimRC("run-watch", "0")
			r.shimSleep("run-watch", "30")
		},
		blockTitle:  "Release run (release.yml on ",
		failedWords: "error: release.yml failed for ",
		unstFailed:  "error: unstable.yml failed for origin/main",
		published:   "newest unstable-",
	}
}

// stableRepo is a repository one commit past a pushed v0.0.0, ready for
// --patch (which cuts v0.0.1), with the shim finding the release run.
func stableRepo(t *testing.T, f forgeCase) *releaseRepo {
	t.Helper()
	r := newReleaseRepo(t)
	git(t, r.env, r.work, "tag", "v0.0.0")
	r.commit("feat: first change")
	r.shim(f.listKey, f.runLine+"\n")
	return r
}

func wantContains(t *testing.T, out string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(out, w) {
			t.Errorf("output lacks %q:\n%s", w, out)
		}
	}
}

func wantAbsent(t *testing.T, out string, nots ...string) {
	t.Helper()
	for _, n := range nots {
		if strings.Contains(out, n) {
			t.Errorf("output has %q:\n%s", n, out)
		}
	}
}

// A release whose run passes prints the run block, watches, and then asks
// promote-stable for a short wait: only CDN lag is left.
func TestReleaseWatchSuccess(t *testing.T) {
	f := currentForge(t)
	r := stableRepo(t, f)
	f.watchPass(r)
	out, code := r.release("--patch")
	if code != 0 {
		t.Fatalf("exit %d, want 0:\n%s", code, out)
	}
	wantContains(t, out, f.blockTitle+"v0.0.1)", "4242", "https://", "Watching the release run. Ctrl-C stops the watch, not the run.")
	if f.cli == "glab" {
		wantContains(t, out, "running -> success (", "glab ci status --live -b v0.0.1")
	} else {
		wantContains(t, out, "gh run watch 4242")
	}
	if got := r.promoteLog(); got != "--wait 120 v0.0.1" {
		t.Errorf("promote-stable ran as %q, want %q", got, "--wait 120 v0.0.1")
	}
	if !strings.Contains(r.calls(), f.listKey[:strings.Index(f.listKey, "-")]) {
		t.Errorf("the CLI was never asked for the run:\n%s", r.calls())
	}
}

// A failed run stops the script at once: no promote-stable, an error with
// the run, the log command and the resume command; the tag stays pushed.
func TestReleaseWatchFailure(t *testing.T) {
	f := currentForge(t)
	r := stableRepo(t, f)
	f.watchFail(r)
	out, code := r.release("--patch")
	if code != 1 {
		t.Fatalf("exit %d, want 1:\n%s", code, out)
	}
	wantContains(t, out, f.failedWords+"v0.0.1; stable was not moved.", "web: https://", "log: "+f.cli+" ", "4242",
		"The tag v0.0.1 is pushed.", "contrib/promote-stable --wait 1800 v0.0.1")
	if got := r.promoteLog(); got != "" {
		t.Errorf("promote-stable ran after a failed run: %q", got)
	}
	if got := r.originTags(); strings.Join(got, " ") != "v0.0.1" {
		t.Errorf("origin tags = %v, want [v0.0.1]", got)
	}
}

// The run lookup retries while the answer is empty, then finds the run.
func TestReleaseWatchLookupRetries(t *testing.T) {
	f := currentForge(t)
	r := stableRepo(t, f)
	r.shim(f.listKey, "", f.runLine+"\n")
	f.watchPass(r)
	out, code := r.release("--patch")
	if code != 0 {
		t.Fatalf("exit %d, want 0:\n%s", code, out)
	}
	wantContains(t, out, f.blockTitle+"v0.0.1)")
	if got := r.promoteLog(); got != "--wait 120 v0.0.1" {
		t.Errorf("promote-stable ran as %q", got)
	}
}

// When the CLI cannot give the run, the asset poll decides alone, as before
// the script watched: the long wait, a note, and no watch.
func TestReleaseWatchFallsBackToAssetPoll(t *testing.T) {
	f := currentForge(t)
	cases := []struct {
		name  string
		setup func(r *releaseRepo)
		note  string
	}{
		{"lookup miss", func(r *releaseRepo) { r.shim(f.listKey, "") }, "could not find the release run"},
		{"lookup error (not logged in)", func(r *releaseRepo) { r.shimRC(f.listKey, "1") }, "could not find the release run"},
		{"CLI missing", func(r *releaseRepo) {
			// PATH with the real tools but neither gh nor glab.
			dir := t.TempDir()
			for _, tool := range []string{"bash", "sh", "git", "make", "sed", "grep", "date", "sleep", "cat", "dirname", "basename", "mkdir", "rm", "mktemp", "tr", "ls", "env", "uname", "true", "false"} {
				if p, err := exec.LookPath(tool); err == nil {
					_ = os.Symlink(p, filepath.Join(dir, tool))
				}
			}
			for _, tool := range []string{"git-cliff", "go", "golangci-lint", "shellcheck", "pre-commit", "curl", "nix"} {
				_ = os.Symlink(filepath.Join(r.bin, tool), filepath.Join(dir, tool))
			}
			r.env = append(r.env, "PATH="+dir)
		}, "'" + f.cli + "' not found on PATH"},
		{"watch cannot tell", func(r *releaseRepo) { f.watchLost(r) }, "could not tell how the run ended"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := stableRepo(t, f)
			c.setup(r)
			out, code := r.release("--patch")
			if code != 0 {
				t.Fatalf("exit %d, want 0:\n%s", code, out)
			}
			wantContains(t, out, c.note, "Once released:")
			if got := r.promoteLog(); got != "--wait 1800 v0.0.1" {
				t.Errorf("promote-stable ran as %q, want the long wait", got)
			}
		})
	}
}

// --no-watch never calls the CLI and keeps the long asset poll.
func TestReleaseNoWatch(t *testing.T) {
	f := currentForge(t)
	r := stableRepo(t, f)
	f.watchFail(r)
	out, code := r.release("--no-watch", "--patch")
	if code != 0 {
		t.Fatalf("exit %d, want 0:\n%s", code, out)
	}
	wantContains(t, out, "Watch the run:")
	wantAbsent(t, out, "Watching the release run")
	if c := r.calls(); c != "" {
		t.Errorf("--no-watch called the CLI:\n%s", c)
	}
	if got := r.promoteLog(); got != "--wait 1800 v0.0.1" {
		t.Errorf("promote-stable ran as %q, want the long wait", got)
	}
}

// Ctrl-C during the watch stops the script, says the run keeps going, and
// prints the resume command. SIGINT goes to the whole process group, as a
// terminal sends it.
func TestReleaseWatchInterrupt(t *testing.T) {
	f := currentForge(t)
	r := stableRepo(t, f)
	f.watchHang(r)
	outFile := filepath.Join(t.TempDir(), "out")
	of, err := os.Create(outFile)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = of.Close() }()
	cmd := exec.Command("bash", filepath.Join("contrib", "release"), "--patch")
	cmd.Dir = r.work
	cmd.Env = r.env
	cmd.Stdout, cmd.Stderr = of, of
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	deadline := time.Now().Add(30 * time.Second)
	for {
		b, _ := os.ReadFile(outFile)
		if strings.Contains(string(b), "Watching the release run") && strings.Contains(r.calls(), f.watchKey[strings.Index(f.watchKey, "-")+1:]) {
			break
		}
		if time.Now().After(deadline) {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
			t.Fatalf("the script never reached the watch:\n%s", b)
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		ee, ok := err.(*exec.ExitError)
		if !ok || ee.ExitCode() != 130 {
			t.Errorf("exit = %v, want 130", err)
		}
	case <-time.After(30 * time.Second):
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		t.Fatal("the script ignored SIGINT")
	}
	b, _ := os.ReadFile(outFile)
	wantContains(t, string(b), "Stopped watching. The run keeps going.", "contrib/promote-stable --wait 1800 v0.0.1")
	if got := r.promoteLog(); got != "" {
		t.Errorf("promote-stable ran after Ctrl-C: %q", got)
	}
}

// The unstable track: start the run, find it, watch it.
func TestReleaseUnstableWatch(t *testing.T) {
	f := currentForge(t)
	cases := []struct {
		name  string
		setup func(r *releaseRepo)
		args  []string
		code  int
		want  []string
		not   []string
		watch bool
	}{
		{
			"success", func(r *releaseRepo) { r.shim(f.dispatchKey, f.dispatchOut); f.watchPass(r) }, nil, 0,
			[]string{"Unstable ", "777", "Published:", f.published},
			nil, true,
		},
		{
			"failure", func(r *releaseRepo) { r.shim(f.dispatchKey, f.dispatchOut); f.watchFail(r) }, nil, 1,
			[]string{f.unstFailed, "nothing was published", "web: https://", "log: " + f.cli},
			[]string{"Published:"},
			true,
		},
		{"run found by lookup", func(r *releaseRepo) {
			r.shim(f.dispatchKey, "")
			r.shim(f.listKey, f.runLine+"\n")
			f.watchPass(r)
		}, []string{"--force-unstable", "--keep", "3"}, 0, []string{"Unstable ", "4242", "Published:"}, nil, true},
		{
			"lookup miss starts and exits", func(r *releaseRepo) { r.shim(f.dispatchKey, ""); r.shim(f.listKey, "") }, nil, 0,
			[]string{"could not find the", "Started the unstable ", "Watch it:"},
			[]string{"Published:"},
			false,
		},
		{
			"--no-watch starts and exits", func(r *releaseRepo) { r.shim(f.dispatchKey, f.dispatchOut); f.watchFail(r) },
			[]string{"--no-watch"},
			0,
			[]string{"Started the unstable ", "Watch it:"},
			[]string{"Published:", "Watching"},
			false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newReleaseRepo(t)
			c.setup(r)
			args := c.args
			if len(args) == 0 || args[0] == "--no-watch" {
				args = append(append([]string{}, args...), "--unstable")
			}
			out, code := r.release(args...)
			if code != c.code {
				t.Fatalf("exit %d, want %d:\n%s", code, c.code, out)
			}
			wantContains(t, out, c.want...)
			wantAbsent(t, out, c.not...)
			watched := strings.Contains(r.calls(), " "+f.watchKey[strings.Index(f.watchKey, "-")+1:]+" ")
			if watched != c.watch {
				t.Errorf("watched = %v, want %v:\n%s", watched, c.watch, r.calls())
			}
			if got := r.originTags(); len(got) != 0 {
				t.Errorf("--unstable pushed tags: %v", got)
			}
		})
	}
}
