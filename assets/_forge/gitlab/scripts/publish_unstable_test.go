package scripts

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Exercise the ordinary job's shell command without contacting GitLab.
// A same-project trigger:project bridge passes lint but fails at runtime.
func TestUnstablePipelineAfterRelease(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", ".gitlab-ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.SplitN(string(body), "\nunstable-after-release:\n", 2)
	if len(parts) != 2 {
		t.Fatal("no unstable-after-release job")
	}
	job := strings.SplitN(parts[1], "\n# --- unstable", 2)[0]
	for _, want := range []string{
		"  stage: release\n", "  needs: [release]\n", "  allow_failure: true\n",
		"  rules:\n    - if: '$CI_COMMIT_TAG =~ /^v\\d+\\.\\d+\\.\\d+$/'\n",
	} {
		if !strings.Contains(job, want) {
			t.Errorf("release handoff lacks %q", want)
		}
	}
	if strings.Contains(job, "  trigger:") {
		t.Fatal("same-project bridge triggers fail with invalid_bridge_trigger")
	}
	wantRule := `$TOOLNAME_UNSTABLE == "1" && $CI_COMMIT_BRANCH == $CI_DEFAULT_BRANCH && ($CI_PIPELINE_SOURCE == "schedule" || $CI_PIPELINE_SOURCE == "web" || $CI_PIPELINE_SOURCE == "api" || $CI_PIPELINE_SOURCE == "pipeline")`
	if !strings.Contains(string(body), "    - if: '"+wantRule+"'") {
		t.Error("unstable must accept pipeline source only with the unstable flag and default-branch guard")
	}
	command := strings.SplitN(job, "  script:\n    - |\n", 2)
	if len(command) != 2 {
		t.Fatal("handoff is not an ordinary script job")
	}
	root := t.TempDir()
	writeExecutable(t, filepath.Join(root, "curl"), "#!/bin/sh\nprintf '%s\\n' \"$@\"\nexit \"$CURL_EXIT\"\n")
	for _, exit := range []string{"0", "22"} {
		cmd := exec.Command("sh", "-ec", command[1])
		cmd.Env = append(gitTestEnv(root), "PATH="+root+string(os.PathListSeparator)+os.Getenv("PATH"),
			"CI_JOB_TOKEN=job-token", "CI_DEFAULT_BRANCH=trunk", "CI_PROJECT_ID=42",
			"CI_API_V4_URL=https://gitlab.example.com/api/v4", "CURL_EXIT="+exit)
		out, err := cmd.CombinedOutput()
		want := strings.Join([]string{
			"--fail-with-body", "--silent", "--show-error", "--request", "POST",
			"--form-string", "token=job-token", "--form-string", "ref=trunk",
			"--form-string", "variables[TOOLNAME_UNSTABLE]=1",
			"https://gitlab.example.com/api/v4/projects/42/trigger/pipeline", "",
		}, "\n")
		if string(out) != want {
			t.Errorf("trigger arguments = %q, want %q", out, want)
		}
		if exit == "0" && err != nil {
			t.Fatal(err)
		}
		if exit == "22" && (err == nil || cmd.ProcessState.ExitCode() != 22) {
			t.Errorf("trigger API failure must remain visible as a job warning: %v", err)
		}
	}
}

// The change gate of contrib/publish-unstable, run against a local bare
// repository for origin, so no network and no listening socket is used. A
// fake make stops the script at its first step after the gate (make check)
// and prints gatePassed, so each case shows only whether the gate let the
// build start. Needs bash and git on PATH. The nix build never runs this test: flake.nix
// builds only subPackages = cmd/toolname, so the checkPhase skips scripts/.
const gatePassed = "GATE-PASSED"

func TestPublishUnstableGate(t *testing.T) {
	tests := []struct {
		name     string
		unstable string // "", "same", "moved", "bad-source", "no-source"
		force    bool
		wantExit int
		want     []string
		notWant  []string
	}{
		{name: "no branch builds", unstable: "", wantExit: 3, want: []string{"No unstable branch yet", gatePassed}},
		{name: "unchanged stops", unstable: "same", wantExit: 0, want: []string{"Unchanged since unstable-202601010000-abcdef0"}, notWant: []string{gatePassed}},
		{name: "unchanged with force builds", unstable: "same", force: true, wantExit: 3, want: []string{"building anyway", gatePassed}},
		{name: "head moved builds", unstable: "moved", wantExit: 3, want: []string{"Changed since", gatePassed}},
		{name: "malformed SOURCE refused", unstable: "bad-source", wantExit: 1, want: []string{"no toolname <sha> line"}, notWant: []string{gatePassed, "Changed since"}},
		{name: "foreign branch refused", unstable: "no-source", wantExit: 1, want: []string{"has no SOURCE file"}, notWant: []string{gatePassed}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			env := gitTestEnv(root)

			origin := filepath.Join(root, "origin.git")
			work := filepath.Join(root, "toolname")
			initBareOrigin(t, env, root, "main", origin)
			git(t, env, root, "init", "-q", "-b", "main", work)
			git(t, env, work, "remote", "add", "origin", origin)
			git(t, env, work, "commit", "-q", "--allow-empty", "-m", "one")
			oldRev := git(t, env, work, "rev-parse", "HEAD")
			copyPublishUnstable(t, work)
			// The script reads the nixpkgs pin before it builds anything.
			if err := os.WriteFile(filepath.Join(work, "flake.lock"), []byte("{}\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			git(t, env, work, "add", "-A")
			git(t, env, work, "commit", "-q", "-m", "two")
			rev := git(t, env, work, "rev-parse", "HEAD")
			git(t, env, work, "push", "-q", "origin", "HEAD:refs/heads/main")

			const release = "unstable-202601010000-abcdef0"
			switch tt.unstable {
			case "same":
				pushUnstableFile(t, env, work, origin, "SOURCE", "toolname "+rev+"\nversion v0.0.0\nrelease "+release+"\n")
			case "moved":
				pushUnstableFile(t, env, work, origin, "SOURCE", "toolname "+oldRev+"\nversion v0.0.0\nrelease "+release+"\n")
			case "bad-source":
				pushUnstableFile(t, env, work, origin, "SOURCE", "version v0.0.0\nrelease "+release+"\n")
			case "no-source":
				pushUnstableFile(t, env, work, origin, "README.md", "not ours\n")
			}

			fakeBin := filepath.Join(root, "fakebin")
			if err := os.Mkdir(fakeBin, 0o755); err != nil {
				t.Fatal(err)
			}
			writeExecutable(t, filepath.Join(fakeBin, "make"), "#!/bin/sh\necho "+gatePassed+"\nexit 3\n")
			writeExecutable(t, filepath.Join(fakeBin, "nix"), `#!/bin/sh
case "$*" in
*fromJSON*) echo aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa ;;
*) echo "unexpected nix" >&2; exit 9 ;;
esac
`)
			for _, tool := range []string{"curl", "glab"} {
				writeExecutable(t, filepath.Join(fakeBin, tool), "#!/bin/sh\necho unexpected "+tool+" >&2\nexit 9\n")
			}

			args := []string{filepath.Join(work, "contrib", "publish-unstable"), "--dry-run"}
			if tt.force {
				args = append(args, "--force")
			}
			cmd := exec.Command("bash", args...)
			cmd.Dir = work
			cmd.Env = append(env, "PATH="+fakeBin+string(os.PathListSeparator)+os.Getenv("PATH"))
			out, err := cmd.CombinedOutput()
			exit := 0
			if ee, ok := err.(*exec.ExitError); ok {
				exit = ee.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}
			if exit != tt.wantExit {
				t.Fatalf("exit %d, want %d:\n%s", exit, tt.wantExit, out)
			}
			for _, w := range tt.want {
				if !strings.Contains(string(out), w) {
					t.Errorf("output lacks %q:\n%s", w, out)
				}
			}
			for _, w := range tt.notWant {
				if strings.Contains(string(out), w) {
					t.Errorf("output has %q:\n%s", w, out)
				}
			}
		})
	}
}

func TestFixtureMakeIgnoresInheritedVersion(t *testing.T) {
	t.Setenv("MAKEFLAGS", "VERSION=x")
	t.Setenv("MFLAGS", "-s")
	t.Setenv("MAKELEVEL", "7")
	t.Setenv("MAKEOVERRIDES", "VERSION=x")
	root := t.TempDir()
	makefile := "VERSION := fixture-version\nall:\n\t@printf '%s\\n' '$(VERSION)' '$(MAKELEVEL)'\n"
	if err := os.WriteFile(filepath.Join(root, "Makefile"), []byte(makefile), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("make", "--no-print-directory")
	cmd.Dir = root
	cmd.Env = gitTestEnv(root)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("fixture make: %v\n%s", err, out)
	}
	if got, want := string(out), "fixture-version\n0\n"; got != want {
		t.Fatalf("fixture make output %q, want %q", got, want)
	}
}

func gitTestEnv(root string) []string {
	// Inherit nothing that steers git or the scripts: a developer's
	// GIT_CONFIG_GLOBAL (tag.gpgSign, say) or exported DIST would change what
	// the cases see.
	var base []string
	for _, kv := range os.Environ() {
		// CI_ and GITLAB_CI: a GitLab job exports the real CI_SERVER_FQDN, which
		// the script prefers over the fixture's CI_SERVER_HOST.
		if strings.HasPrefix(kv, "GIT_") || strings.HasPrefix(kv, "XDG_CONFIG_HOME=") ||
			strings.HasPrefix(kv, "CI_") || strings.HasPrefix(kv, "GITLAB_CI=") {
			continue
		}
		// Parent make's flags and overrides must not steer fixture makes.
		if strings.HasPrefix(kv, "MAKEFLAGS=") || strings.HasPrefix(kv, "MFLAGS=") ||
			strings.HasPrefix(kv, "MAKELEVEL=") || strings.HasPrefix(kv, "MAKEOVERRIDES=") {
			continue
		}
		base = append(base, kv)
	}
	return append(base,
		"HOME="+root,
		"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "DIST=",
		// git commit, fetch and push may start detached auto maintenance or gc
		// that keeps writing into the fixture's .git after the test returns,
		// which fails t.TempDir cleanup with "directory not empty". Turn it off.
		"GIT_CONFIG_COUNT=3",
		"GIT_CONFIG_KEY_0=maintenance.auto", "GIT_CONFIG_VALUE_0=false",
		"GIT_CONFIG_KEY_1=gc.auto", "GIT_CONFIG_VALUE_1=0",
		"GIT_CONFIG_KEY_2=gc.autoDetach", "GIT_CONFIG_VALUE_2=false",
		// A forced CI run exports these; the gate cases must not inherit them.
		"TOOLNAME_UNSTABLE_FORCE=", "TOOLNAME_UNSTABLE_KEEP=",
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com",
	)
}

func git(t *testing.T, env []string, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// initBareOrigin makes a bare repository that a test pushes to. For a push to
// a local repository, git removes GIT_CONFIG_COUNT from the environment of
// git-receive-pack, so gitTestEnv cannot turn off the detached auto maintenance
// that receive-pack starts there. The repository's own config can.
func initBareOrigin(t *testing.T, env []string, dir, branch, path string) {
	t.Helper()
	git(t, env, dir, "init", "-q", "--bare", "-b", branch, path)
	git(t, env, path, "config", "receive.autogc", "false")
}

// copyPublishUnstable puts the script, its library and the flake template into the clone.
func copyPublishUnstable(t *testing.T, work string) {
	t.Helper()
	for _, rel := range []string{"publish-unstable", "lib/binary-flake.sh", "binary-flake.nix.in"} {
		body, err := os.ReadFile(filepath.Join("..", "contrib", rel))
		if err != nil {
			t.Fatal(err)
		}
		dst := filepath.Join(work, "contrib", rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		writeExecutable(t, dst, string(body))
	}
}

// pushUnstableFile pushes a one-file root commit as origin's unstable branch.
func pushUnstableFile(t *testing.T, env []string, work, origin, name, body string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "blob")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	blob := git(t, env, work, "hash-object", "-w", path)
	mk := exec.Command("git", "mktree")
	mk.Dir = work
	mk.Env = env
	mk.Stdin = strings.NewReader("100644 blob " + blob + "\t" + name + "\n")
	tree, err := mk.Output()
	if err != nil {
		t.Fatal(err)
	}
	commit := git(t, env, work, "commit-tree", strings.TrimSpace(string(tree)), "-m", "chore(unstable): test")
	git(t, env, work, "push", "-q", origin, commit+":refs/heads/unstable")
}

// The registry and API calls of a GitLab CI run, with every tool faked (make,
// nix, curl, date) and a local bare repository for origin: no network and no
// listening socket. The fake curl is the GitLab Generic Package Registry and
// packages API in one: it logs every call, records an upload as a package
// version (id 9000), answers a package list from $REG/packages.json (plus the
// versions uploaded so far) filtered by package_version, and records the id
// of each DELETE. The prune selection is the script's own jq filter, so the
// tests need jq on PATH.
const (
	fakeAPI      = "https://gitlab.example.com/api/v4/projects/42"
	fakePackage  = "toolname-unstable"
	fakeVersion  = "unstable-202601011200-" // plus the first seven characters of HEAD
	uploadedByUs = "9000"
)

// publishFixture is a clone with a bare origin, the faked tools, and the
// environment of a GitLab CI job on main.
type publishFixture struct {
	root, origin, work, reg, fakeBin string
	env                              []string
	rev                              string
}

func newPublishFixture(t *testing.T, packages string) *publishFixture {
	t.Helper()
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("jq not on PATH; the script and the fake curl use it")
	}
	root := t.TempDir()
	f := &publishFixture{
		root:    root,
		origin:  filepath.Join(root, "origin.git"),
		work:    filepath.Join(root, "toolname"),
		reg:     filepath.Join(root, "registry"),
		fakeBin: filepath.Join(root, "fakebin"),
		env:     gitTestEnv(root),
	}
	initBareOrigin(t, f.env, root, "main", f.origin)
	git(t, f.env, root, "init", "-q", "-b", "main", f.work)
	git(t, f.env, f.work, "remote", "add", "origin", f.origin)
	copyPublishUnstable(t, f.work)
	if err := os.WriteFile(filepath.Join(f.work, "flake.lock"), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, f.env, f.work, "add", "-A")
	git(t, f.env, f.work, "commit", "-q", "-m", "one")
	f.rev = git(t, f.env, f.work, "rev-parse", "HEAD")
	git(t, f.env, f.work, "push", "-q", "origin", "HEAD:refs/heads/main")

	for _, d := range []string{f.fakeBin, f.reg} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(f.reg, "packages.json"), []byte(packages+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeExecutable(t, filepath.Join(f.fakeBin, "make"), `#!/bin/sh
case "$1" in
cross-compile)
	mkdir -p dist
	for a in toolname-linux-amd64 toolname-darwin-arm64; do echo "binary $a" > "dist/$a"; done
	;;
esac
`)
	writeExecutable(t, filepath.Join(f.fakeBin, "nix"), `#!/bin/sh
case "$*" in
*fromJSON*) echo aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa ;;
*currentSystem*) echo riscv64-linux ;;
"hash convert"*) echo "sha256-fake" ;;
esac
`)
	writeExecutable(t, filepath.Join(f.fakeBin, "nix-store"), "#!/bin/sh\nexit 0\n")
	// A fixed clock, so the package version is known to the test.
	writeExecutable(t, filepath.Join(f.fakeBin, "date"), "#!/bin/sh\necho 202601011200\n")
	writeExecutable(t, filepath.Join(f.fakeBin, "curl"), `#!/bin/sh
echo "$*" >> "$REG/curl.log"
url=""; out=""; method=GET; upload=""
while [ $# -gt 0 ]; do
	case "$1" in
	-o) out=$2; shift ;;
	-X) method=$2; shift ;;
	--upload-file) upload=$2; shift ;;
	--header | --connect-timeout | --max-time) shift ;;
	-*) ;;
	*) url=$1 ;;
	esac
	shift
done
if [ -n "$upload" ]; then
	[ "${url##*/}" != "${FAKE_FAIL_UPLOAD:-}" ] || exit 22
	rest=${url#*/packages/generic/}
	name=${rest%%/*}
	rest=${rest#*/}
	echo "$name ${rest%%/*} ${url##*/}" >> "$REG/uploaded.log"
	exit 0
fi
if [ "$method" = DELETE ]; then
	echo "${url##*/}" >> "$REG/deleted.log"
	exit 0
fi
case "$url" in
*/packages\?*)
	ver=$(printf '%s' "$url" | sed -n 's/.*package_version=\([^&]*\).*/\1/p')
	pp=$(printf '%s' "$url" | sed -n 's/.*per_page=\([0-9]*\).*/\1/p')
	page=$(printf '%s' "$url" | sed -n 's/.*[?&]page=\([0-9]*\).*/\1/p')
	up=$(cat "$REG/uploaded.log" 2>/dev/null || true)
	jq -c --arg up "$up" --arg ver "$ver" --argjson pp "${pp:-100}" --argjson page "${page:-1}" '
		([$up | split("\n")[] | select(length > 0) | split(" ") |
			{id: 9000, name: .[0], version: .[1], created_at: "2099-01-01T00:00:00Z"}] | unique) + .
		| [.[] | select($ver == "" or .version == $ver)]
		| .[($page - 1) * $pp : $page * $pp]' "$REG/packages.json"
	;;
*) cp "dist/${url##*/}" "$out" ;;
esac
`)
	return f
}

// ciEnv is the environment of a GitLab CI job on the default branch, with the
// push redirected to the local origin: the script pushes to an https URL built
// from CI_SERVER_HOST and CI_PROJECT_PATH, and url.insteadOf maps exactly that
// URL, token included, to the bare repository.
func (f *publishFixture) ciEnv(extra ...string) []string {
	env := append(f.env,
		"PATH="+f.fakeBin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"REG="+f.reg,
		"GITLAB_CI=true", "CI_DEFAULT_BRANCH=main", "CI_COMMIT_BRANCH=main",
		"CI_API_V4_URL=https://gitlab.example.com/api/v4", "CI_PROJECT_ID=42",
		"CI_SERVER_HOST=gitlab.example.com", "CI_PROJECT_PATH=grp/sub/toolname",
		"CI_JOB_TOKEN=job-secret", "TOOLNAME_UNSTABLE_TOKEN=tok-secret",
		// Entries 0-2 come from gitTestEnv (auto maintenance off); append, never replace.
		"GIT_CONFIG_COUNT=4",
		"GIT_CONFIG_KEY_3=url."+f.origin+".insteadOf",
		"GIT_CONFIG_VALUE_3=https://unstable:tok-secret@gitlab.example.com/grp/sub/toolname.git",
		// Empty means the default of 10, not an error.
		"TOOLNAME_UNSTABLE_KEEP=")
	return append(env, extra...)
}

func (f *publishFixture) run(t *testing.T, env []string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("bash", append([]string{filepath.Join(f.work, "contrib", "publish-unstable")}, args...)...)
	cmd.Dir = f.work
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// lines reads a registry log: empty when the file was never written.
func (f *publishFixture) lines(t *testing.T, name string) []string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(f.reg, name))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(body)), "\n")
}

// unstableBranch reports whether origin has an unstable branch.
func (f *publishFixture) unstableBranch(t *testing.T) bool {
	t.Helper()
	cmd := exec.Command("git", "--git-dir", f.origin, "rev-parse", "-q", "--verify", "refs/heads/unstable")
	cmd.Env = f.env
	return cmd.Run() == nil
}

// A published build in a registry that already holds old builds. The newest
// 10 stay (the new one and nine old ones); the two oldest go. The decoys must
// never be selected: another package whose name merely contains ours, and a
// version of ours that this script did not name.
func TestPublishUnstablePublishesAndPrunes(t *testing.T) {
	var pkgs []string
	// Newest first, as the API answers order_by=created_at&sort=desc.
	for i := 11; i >= 1; i-- {
		pkgs = append(pkgs, fmt.Sprintf(`{"id":%d,"name":"%s","version":"unstable-202601%02d0000-aaaaaaa","created_at":"2026-01-%02dT00:00:00Z"}`, i, fakePackage, i, i))
	}
	pkgs = append(pkgs,
		`{"id":50,"name":"`+fakePackage+`","version":"manual-test","created_at":"2025-01-01T00:00:00Z"}`,
		`{"id":51,"name":"`+fakePackage+`-extra","version":"unstable-202501010000-aaaaaaa","created_at":"2025-01-01T00:00:00Z"}`,
		`{"id":52,"name":"toolname","version":"v1.0.0","created_at":"2025-01-01T00:00:00Z"}`)
	f := newPublishFixture(t, "["+strings.Join(pkgs, ",")+"]")

	out, err := f.run(t, f.ciEnv())
	if err != nil {
		t.Fatalf("publish-unstable: %v\n%s", err, out)
	}

	version := fakeVersion + f.rev[:7]
	wantUploads := []string{
		fakePackage + " " + version + " toolname-darwin-arm64",
		fakePackage + " " + version + " toolname-linux-amd64",
		fakePackage + " " + version + " SHA256SUMS",
	}
	got := f.lines(t, "uploaded.log")
	slices.Sort(got)
	slices.Sort(wantUploads)
	if strings.Join(got, "\n") != strings.Join(wantUploads, "\n") {
		t.Errorf("uploads = %q, want %q", got, wantUploads)
	}

	// Uploads use the job token, and only uploads do: deleting and listing
	// packages is the project access token's work.
	curlLog := strings.Join(f.lines(t, "curl.log"), "\n")
	base := fakeAPI + "/packages/generic/" + fakePackage + "/" + version
	for _, w := range []string{
		"--header JOB-TOKEN: job-secret --upload-file dist/toolname-linux-amd64 " + base + "/toolname-linux-amd64",
		"--header JOB-TOKEN: job-secret --upload-file dist/SHA256SUMS " + base + "/SHA256SUMS",
	} {
		if !strings.Contains(curlLog, w) {
			t.Errorf("curl log lacks %q:\n%s", w, curlLog)
		}
	}
	for _, l := range f.lines(t, "curl.log") {
		isUpload := strings.Contains(l, "--upload-file")
		if isUpload && strings.Contains(l, "tok-secret") {
			t.Errorf("an upload used the project token: %s", l)
		}
		if !isUpload && strings.Contains(l, "job-secret") {
			t.Errorf("a non-upload call used the job token: %s", l)
		}
		if strings.Contains(l, "/packages?") && !strings.Contains(l, "PRIVATE-TOKEN: tok-secret") {
			t.Errorf("a package query lacks the project token: %s", l)
		}
	}
	if !strings.Contains(curlLog, "order_by=created_at&sort=desc&per_page=100") {
		t.Errorf("the prune query does not ask for newest first, 100 per page:\n%s", curlLog)
	}

	if deleted := f.lines(t, "deleted.log"); strings.Join(deleted, ",") != "2,1" {
		t.Errorf("deleted package ids = %v, want [2 1] (the two oldest unstable- versions)", deleted)
	}

	// The branch is a fast-forward of nothing: a root commit whose SOURCE
	// records the built commit (so the next run's gate stops) and whose flake
	// and README point at this build in this project.
	show := func(file string) string {
		return git(t, f.env, f.work, "--git-dir", f.origin, "show", "unstable:"+file)
	}
	if source := show("SOURCE"); !strings.HasPrefix(source, "toolname "+f.rev+"\n") || !strings.Contains(source, "release "+version) {
		t.Errorf("unstable SOURCE = %q, want it to record %s and %s", source, f.rev, version)
	}
	if flake := show("flake.nix"); !strings.Contains(flake, base) {
		t.Errorf("unstable flake.nix does not fetch from %s:\n%s", base, flake)
	}
	if readme := show("README.md"); !strings.Contains(readme, "nix profile add 'git+https://gitlab.example.com/grp/sub/toolname?ref=unstable'") {
		t.Errorf("unstable README lacks the git+https install ref:\n%s", readme)
	}
}

// When the push fails, no branch names the uploaded version, so the script
// deletes it again, with the project token and only that version, and prunes
// nothing.
func TestPublishUnstablePushFailureDeletesTheUpload(t *testing.T) {
	f := newPublishFixture(t, `[{"id":1,"name":"`+fakePackage+`","version":"unstable-202601010000-aaaaaaa","created_at":"2026-01-01T00:00:00Z"}]`)
	hook := filepath.Join(f.origin, "hooks", "pre-receive")
	writeExecutable(t, hook, "#!/bin/sh\necho rejected by test >&2\nexit 1\n")

	out, err := f.run(t, f.ciEnv())
	if err == nil {
		t.Fatalf("publish-unstable succeeded though the push was rejected:\n%s", out)
	}
	if !strings.Contains(out, "deleting the unpublished package version "+fakeVersion+f.rev[:7]) {
		t.Errorf("output lacks the rollback notice:\n%s", out)
	}
	if deleted := f.lines(t, "deleted.log"); strings.Join(deleted, ",") != uploadedByUs {
		t.Errorf("deleted package ids = %v, want only the uploaded version [%s]", deleted, uploadedByUs)
	}
	if strings.Contains(strings.Join(f.lines(t, "curl.log"), "\n"), "order_by=created_at") {
		t.Errorf("the prune ran after a failed push")
	}
	for _, l := range f.lines(t, "curl.log") {
		if strings.Contains(l, "-X DELETE") && !strings.Contains(l, "PRIVATE-TOKEN: tok-secret") {
			t.Errorf("the rollback delete lacks the project token: %s", l)
		}
	}
	if f.unstableBranch(t) {
		t.Errorf("origin has an unstable branch after a rejected push")
	}
}

// A failure partway through the uploads leaves a version with some files;
// that is ours too, and goes.
func TestPublishUnstablePartialUploadDeletesTheUpload(t *testing.T) {
	f := newPublishFixture(t, `[]`)
	out, err := f.run(t, f.ciEnv("FAKE_FAIL_UPLOAD=SHA256SUMS"))
	if err == nil {
		t.Fatalf("publish-unstable succeeded though an upload failed:\n%s", out)
	}
	if got := f.lines(t, "uploaded.log"); len(got) != 2 {
		t.Errorf("uploads before the failure = %v, want the two binaries", got)
	}
	if deleted := f.lines(t, "deleted.log"); strings.Join(deleted, ",") != uploadedByUs {
		t.Errorf("deleted package ids = %v, want [%s]", deleted, uploadedByUs)
	}
	if f.unstableBranch(t) {
		t.Errorf("origin has an unstable branch after a failed upload")
	}
}

// A version this run did not create is never adopted, so never deleted.
func TestPublishUnstableExistingVersionIsRefused(t *testing.T) {
	f := newPublishFixture(t, "")
	version := fakeVersion + func() string { return git(t, f.env, f.work, "rev-parse", "--short=7", "HEAD") }()
	if err := os.WriteFile(filepath.Join(f.reg, "packages.json"),
		[]byte(`[{"id":77,"name":"`+fakePackage+`","version":"`+version+`","created_at":"2026-01-01T00:00:00Z"}]`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := f.run(t, f.ciEnv())
	if err == nil {
		t.Fatalf("publish-unstable adopted an existing version:\n%s", out)
	}
	if !strings.Contains(out, "already exists; rerun in a minute") {
		t.Errorf("output lacks the refusal:\n%s", out)
	}
	if up := f.lines(t, "uploaded.log"); len(up) != 0 {
		t.Errorf("uploaded after the refusal: %v", up)
	}
	if deleted := f.lines(t, "deleted.log"); len(deleted) != 0 {
		t.Errorf("deleted after the refusal: %v", deleted)
	}
}

// Publishing refuses to run anywhere but a GitLab CI job on the default
// branch with its variables and the project token, and refuses before it
// builds or calls the registry.
func TestPublishUnstableRefusesOutsideItsJob(t *testing.T) {
	tests := []struct {
		name string
		env  []string
		want string
	}{
		{"not in GitLab CI", []string{"GITLAB_CI="}, "publishing runs only in GitLab CI"},
		{"other branch", []string{"CI_COMMIT_BRANCH=feature"}, "unstable builds only from main"},
		{"no default branch", []string{"CI_DEFAULT_BRANCH=", "CI_COMMIT_BRANCH="}, "unstable builds only from the default branch"},
		{"no token", []string{"TOOLNAME_UNSTABLE_TOKEN="}, "TOOLNAME_UNSTABLE_TOKEN is not set"},
		{"no job token", []string{"CI_JOB_TOKEN="}, "CI_JOB_TOKEN is not set"},
		{"no project id", []string{"CI_PROJECT_ID="}, "CI_PROJECT_ID is not set"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newPublishFixture(t, `[]`)
			out, err := f.run(t, f.ciEnv(tt.env...))
			if err == nil {
				t.Fatalf("publish-unstable ran:\n%s", out)
			}
			if !strings.Contains(out, tt.want) {
				t.Errorf("output lacks %q:\n%s", tt.want, out)
			}
			if _, err := os.Stat(filepath.Join(f.reg, "curl.log")); err == nil {
				t.Errorf("curl was called before the guard")
			}
			if _, err := os.Stat(filepath.Join(f.work, "dist")); err == nil {
				t.Errorf("the build started before the guard")
			}
		})
	}
}

// A dry run needs no CI and no token, uploads and pushes nothing, and takes
// the project's host and path for the README from the override variables (an
// ssh host alias, say) when origin cannot tell.
func TestPublishUnstableDryRun(t *testing.T) {
	f := newPublishFixture(t, `[]`)
	out, err := f.run(t, append(f.env,
		"PATH="+f.fakeBin+string(os.PathListSeparator)+os.Getenv("PATH"), "REG="+f.reg,
		"TOOLNAME_FORGE_HOST=gitlab.example.com", "TOOLNAME_REPO_PATH=grp/sub/toolname"), "--dry-run")
	if err != nil {
		t.Fatalf("publish-unstable --dry-run: %v\n%s", err, out)
	}
	for _, l := range f.lines(t, "curl.log") {
		if strings.Contains(l, "--upload-file") || strings.Contains(l, "DELETE") || strings.Contains(l, "/packages") {
			t.Errorf("a dry run called the registry: %s", l)
		}
	}
	if f.unstableBranch(t) {
		t.Errorf("a dry run pushed the unstable branch")
	}
	readme, err := os.ReadFile(filepath.Join(f.work, "dist", "unstable-flake", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(readme), "nix profile add 'git+https://gitlab.example.com/grp/sub/toolname?ref=unstable'") {
		t.Errorf("dry-run README lacks the install ref:\n%s", readme)
	}
}

// A tree without a committed flake.lock must fail before the build and before
// anything is uploaded, so a first run leaves nothing to clean up.
func TestPublishUnstableMissingLockUploadsNothing(t *testing.T) {
	f := newPublishFixture(t, `[]`)
	git(t, f.env, f.work, "rm", "-q", "flake.lock")
	git(t, f.env, f.work, "commit", "-q", "-m", "drop the lock")
	git(t, f.env, f.work, "push", "-q", "origin", "HEAD:refs/heads/main")
	writeExecutable(t, filepath.Join(f.fakeBin, "make"), "#!/bin/sh\necho "+gatePassed+"\nexit 3\n")
	writeExecutable(t, filepath.Join(f.fakeBin, "nix"), "#!/bin/sh\nexit 0\n")

	out, err := f.run(t, f.ciEnv())
	if err == nil {
		t.Fatalf("publish-unstable succeeded without a flake.lock:\n%s", out)
	}
	if !strings.Contains(out, "could not read a nixpkgs rev from HEAD's flake.lock") {
		t.Errorf("output lacks the flake.lock error:\n%s", out)
	}
	if strings.Contains(out, gatePassed) {
		t.Errorf("the build started before the flake.lock check:\n%s", out)
	}
	if up := f.lines(t, "uploaded.log"); len(up) != 0 {
		t.Errorf("a version was uploaded: %v", up)
	}
}

// A bad keep count must fail before make runs and before any registry call, so
// it can never publish, and an empty one must not be mistaken for a bad one.
func TestPublishUnstableRejectsBadKeep(t *testing.T) {
	for _, keep := range []string{"0", "-1", "abc", "1.5", "10x"} {
		t.Run(keep, func(t *testing.T) {
			f := newPublishFixture(t, `[]`)
			writeExecutable(t, filepath.Join(f.fakeBin, "make"), "#!/bin/sh\necho "+gatePassed+"\nexit 3\n")
			out, err := f.run(t, f.ciEnv("TOOLNAME_UNSTABLE_KEEP="+keep))
			if err == nil {
				t.Fatalf("publish-unstable accepted TOOLNAME_UNSTABLE_KEEP=%s:\n%s", keep, out)
			}
			if !strings.Contains(out, "TOOLNAME_UNSTABLE_KEEP must be a positive number") {
				t.Errorf("output lacks the keep error:\n%s", out)
			}
			if strings.Contains(out, gatePassed) {
				t.Errorf("make ran before the keep check:\n%s", out)
			}
			if _, err := os.Stat(filepath.Join(f.reg, "curl.log")); err == nil {
				t.Errorf("the registry was called before the keep check")
			}
		})
	}
}

// The prune reads every page of the package list, so a registry with more
// than one page of builds still ends at KEEP versions, and KEEP may be larger
// than a page.
func TestPublishUnstablePrunesAcrossPages(t *testing.T) {
	var pkgs []string
	// 105 old builds, newest first: ids 105..1.
	for i := 105; i >= 1; i-- {
		pkgs = append(pkgs, fmt.Sprintf(`{"id":%d,"name":"%s","version":"unstable-2026%04d0000-aaaaaaa","created_at":"2026-01-01T00:%02d:%02dZ"}`, i, fakePackage, i, i/60, i%60))
	}
	for _, tt := range []struct {
		keep        string
		wantDeleted int
		wantOldest  string
	}{
		{"", 96, "1"},   // 106 versions with the new one, newest 10 stay
		{"101", 5, "1"}, // KEEP beyond one page of 100
		{"200", 0, ""},  // nothing to prune
	} {
		t.Run("keep="+tt.keep, func(t *testing.T) {
			f := newPublishFixture(t, "["+strings.Join(pkgs, ",")+"]")
			out, err := f.run(t, f.ciEnv("TOOLNAME_UNSTABLE_KEEP="+tt.keep))
			if err != nil {
				t.Fatalf("publish-unstable: %v\n%s", err, out)
			}
			deleted := f.lines(t, "deleted.log")
			if len(deleted) != tt.wantDeleted {
				t.Fatalf("deleted %d versions, want %d:\n%s", len(deleted), tt.wantDeleted, strings.Join(deleted, " "))
			}
			if tt.wantDeleted > 0 && deleted[len(deleted)-1] != tt.wantOldest {
				t.Errorf("last deleted = %s, want the oldest, %s", deleted[len(deleted)-1], tt.wantOldest)
			}
			if !strings.Contains(strings.Join(f.lines(t, "curl.log"), "\n"), "&page=2") {
				t.Errorf("the prune never asked for page 2")
			}
		})
	}
}

// A server that keeps its port (CI_SERVER_FQDN is host:port) must keep it in
// the push URL, the README's install ref and the project path.
func TestPublishUnstableKeepsTheServerPort(t *testing.T) {
	f := newPublishFixture(t, `[]`)
	out, err := f.run(t, f.ciEnv("CI_SERVER_FQDN=gitlab.example.com:8443",
		"GIT_CONFIG_VALUE_3=https://unstable:tok-secret@gitlab.example.com:8443/grp/sub/toolname.git"))
	if err != nil {
		t.Fatalf("publish-unstable: %v\n%s", err, out)
	}
	readme := git(t, f.env, f.work, "--git-dir", f.origin, "show", "unstable:README.md")
	if !strings.Contains(readme, "'git+https://gitlab.example.com:8443/grp/sub/toolname?ref=unstable'") {
		t.Errorf("unstable README lacks the ref with the port:\n%s", readme)
	}
}

// A dry run reads an https origin's port, which is the web port, and drops an
// ssh origin's, which is not.
func TestPublishUnstableDryRunOriginPort(t *testing.T) {
	for _, tt := range []struct{ origin, want string }{
		{"https://deploy@gitlab.example.com:8443/grp/sub/toolname.git", "gitlab.example.com:8443/grp/sub/toolname"},
		{"ssh://git@gitlab.example.com:2222/grp/sub/toolname.git", "gitlab.example.com/grp/sub/toolname"},
		{"git@gitlab.example.com:grp/sub/toolname.git", "gitlab.example.com/grp/sub/toolname"},
	} {
		t.Run(tt.origin, func(t *testing.T) {
			f := newPublishFixture(t, `[]`)
			git(t, f.env, f.work, "remote", "set-url", "--push", "origin", tt.origin)
			out, err := f.run(t, append(f.env,
				"PATH="+f.fakeBin+string(os.PathListSeparator)+os.Getenv("PATH"), "REG="+f.reg), "--dry-run")
			if err != nil {
				t.Fatalf("publish-unstable --dry-run: %v\n%s", err, out)
			}
			readme, err := os.ReadFile(filepath.Join(f.work, "dist", "unstable-flake", "README.md"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(readme), "'git+https://"+tt.want+"?ref=unstable'") {
				t.Errorf("README lacks the ref for %s:\n%s", tt.want, readme)
			}
		})
	}
}

// The README names the branch the build came from: the default branch GitLab
// CI names, never a fixed main.
func TestPublishUnstableReadmeNamesTheDefaultBranch(t *testing.T) {
	f := newPublishFixture(t, `[]`)
	out, err := f.run(t, f.ciEnv("CI_DEFAULT_BRANCH=trunk", "CI_COMMIT_BRANCH=trunk"))
	if err != nil {
		t.Fatalf("publish-unstable: %v\n%s", err, out)
	}
	readme := git(t, f.env, f.work, "--git-dir", f.origin, "show", "unstable:README.md")
	assertReadmeBranch(t, readme, "trunk")
}

// A dry run outside CI reads the default branch for the README from origin's
// HEAD, says main when origin's HEAD names no branch, and takes
// CI_DEFAULT_BRANCH over origin when it is set.
func TestPublishUnstableDryRunReadmeBranch(t *testing.T) {
	for _, tt := range []struct {
		name, originHead, want string
		env                    []string
	}{
		{"origin HEAD", "refs/heads/trunk", "trunk", nil},
		{"origin HEAD unborn", "refs/heads/nothing", "main", nil},
		{"CI_DEFAULT_BRANCH wins", "refs/heads/trunk", "release", []string{"CI_DEFAULT_BRANCH=release"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newPublishFixture(t, `[]`)
			git(t, f.env, f.work, "push", "-q", "origin", "HEAD:refs/heads/trunk")
			git(t, f.env, f.root, "--git-dir", f.origin, "symbolic-ref", "HEAD", tt.originHead)
			out, err := f.run(t, append(append(f.env,
				"PATH="+f.fakeBin+string(os.PathListSeparator)+os.Getenv("PATH"), "REG="+f.reg), tt.env...), "--dry-run")
			if err != nil {
				t.Fatalf("publish-unstable --dry-run: %v\n%s", err, out)
			}
			readme, err := os.ReadFile(filepath.Join(f.work, "dist", "unstable-flake", "README.md"))
			if err != nil {
				t.Fatal(err)
			}
			assertReadmeBranch(t, string(readme), tt.want)
		})
	}
}

// assertReadmeBranch checks that every branch the README names is want.
func assertReadmeBranch(t *testing.T, readme, want string) {
	t.Helper()
	for _, w := range []string{
		"Generated by `contrib/publish-unstable` on `" + want + "`.",
		"built from\n`" + want + "` at ",
		"builds from source are on\n`" + want + "`.",
	} {
		if !strings.Contains(readme, w) {
			t.Errorf("README lacks %q:\n%s", w, readme)
		}
	}
	if want != "main" && strings.Contains(readme, "`main`") {
		t.Errorf("README still names main:\n%s", readme)
	}
}

// The push can land and its reply be lost. The branch then names the new
// build, so the upload must stay: deleting it would break what `unstable`
// installs. The fake git does the real push, then reports failure.
func TestPublishUnstableLostReplyKeepsTheUpload(t *testing.T) {
	f := newPublishFixture(t, `[]`)
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	writeExecutable(t, filepath.Join(f.fakeBin, "git"), `#!/bin/sh
if [ "$1" = push ]; then
	`+realGit+` "$@" || exit $?
	echo "fatal: the remote end hung up unexpectedly" >&2
	exit 128
fi
exec `+realGit+` "$@"
`)
	out, err := f.run(t, f.ciEnv())
	if err == nil {
		t.Fatalf("publish-unstable succeeded though its push reported failure:\n%s", out)
	}
	if !f.unstableBranch(t) {
		t.Errorf("the push did not land")
	}
	if !strings.Contains(out, "keeping the package version "+fakeVersion+f.rev[:7]) {
		t.Errorf("output lacks the keep notice:\n%s", out)
	}
	if deleted := f.lines(t, "deleted.log"); len(deleted) != 0 {
		t.Errorf("deleted %v though the branch names the build", deleted)
	}
}
