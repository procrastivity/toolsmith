package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// contrib/release's tag arithmetic, run against a real git repository with a
// local bare repository for origin (no network). The gate tools are fakes
// that succeed, make is real and runs a three-target Makefile, and
// promote-stable is a stub that records its arguments, so a case shows only
// which tag the script computed and where it pushed it. Needs bash, git and
// make on PATH. The nix build never runs this test (flake.nix builds only
// subPackages, so the checkPhase skips scripts/).

type releaseRepo struct {
	t      *testing.T
	env    []string
	work   string
	origin string
	log    string // promote-stable's recorded arguments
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
	}
	r.env = append(gitTestEnv(root), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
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
