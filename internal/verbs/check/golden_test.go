// Package check_test's golden suite pins `toolsmith check`'s stdout and
// stderr (port spec §5.1) across a frozen corpus of real repos and a set
// of generated probes, one per condition the corpus alone does not reach
// (port spec §10). It also pins the clean-run stderr rule: no stderr
// except the multiple-cmd/-entries note (§10). A fake `go` on PATH
// answers every case's manifest request, so the CGO_ENABLED override
// (port spec §6) is checked without a real toolchain or any buildable Go
// source.
//
// The corpus is frozen: testdata/corpus/ and testdata/golden/check/ hold
// fixed inputs and expected outputs, captured as described in
// evidence/2026-09-10-parity-goldens.md. Regenerate this package's and
// internal/verbs/new's goldens together:
//
//	go test ./internal/verbs/check ./internal/verbs/new -count=1 -update
//
// `-update` is a flag this package's own TestMain defines; the unscoped
// `go test ./... -update` fails in every other package, which does not
// define it. A diff `-update` produces is a behavior change in the port,
// not routine maintenance, and must be reviewed as one.
package check_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	// The go test cache can't see into TestMain's own `go build` of the
	// toolsmith binary, so a change to a verb or to the embedded skeleton
	// would otherwise leave a stale binary uncaught. Blank-importing both
	// makes the cache key depend on them. internal/cli because
	// skeleton-smoke below drives `toolsmith new`, which internal/cli
	// wires onto the root command; assets because that `new` invocation's
	// output is the embedded skeleton.
	_ "github.com/procrastivity/toolsmith/assets"
	_ "github.com/procrastivity/toolsmith/internal/cli"
	"github.com/procrastivity/toolsmith/internal/verbs/check"
)

var updateGolden = flag.Bool("update", false, "write testdata/golden/check/*.stdout|stderr from the current run instead of comparing to it")

var (
	binPath   string
	fakeGoDir string
)

func TestMain(m *testing.M) {
	if _, err := exec.LookPath("git"); err != nil {
		fmt.Fprintln(os.Stderr, "golden: git not found on PATH:", err)
		os.Exit(1)
	}

	tmp, err := os.MkdirTemp("", "toolsmith-check-golden")
	if err != nil {
		fmt.Fprintln(os.Stderr, "golden:", err)
		os.Exit(1)
	}

	binPath = filepath.Join(tmp, "bin", "toolsmith")
	build := exec.Command("go", "build", "-o", binPath, "./cmd/toolsmith")
	build.Dir = repoRootDir()
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "golden: building toolsmith: %v\n%s", err, out)
		_ = os.RemoveAll(tmp)
		os.Exit(1)
	}

	fakeGoDir = filepath.Join(tmp, "fakebin")
	if err := os.MkdirAll(fakeGoDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "golden:", err)
		os.Exit(1)
	}
	// The fake `go` every case's manifest-verb step is pointed at
	// (port spec §6). It logs its own invocation — proving the audit's
	// own CGO_ENABLED=0 override, not the test env's — and answers with
	// a canned document rather than compiling anything, so the suite
	// needs no buildable Go source in any corpus repo or probe.
	const fakeGoScript = "#!/bin/sh\n" +
		"printf '%s CGO_ENABLED=%s\\n' \"$*\" \"${CGO_ENABLED:-unset}\" >>\"$FAKE_GO_LOG\"\n" +
		"[ -n \"${FAKE_GO_STDOUT:-}\" ] || exit 99\n" +
		"cat \"$FAKE_GO_STDOUT\"\n" +
		"exit \"${FAKE_GO_EXIT:-0}\"\n"
	if err := os.WriteFile(filepath.Join(fakeGoDir, "go"), []byte(fakeGoScript), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "golden:", err)
		os.Exit(1)
	}

	code := m.Run()
	_ = os.RemoveAll(tmp)
	os.Exit(code)
}

// repoRootDir resolves the toolsmith repo root from this file's own path
// (internal/verbs/check/golden_test.go, three levels below the root),
// the same precedent as drift/drift_test.go's repoRoot.
func repoRootDir() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		panic("golden: runtime.Caller could not resolve this file's own path")
	}
	return filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(file))))
}

// hermeticEnv builds the subprocess environment every golden-case
// subprocess in this package uses: the process environment with every seam
// variable stripped, then rebuilt so PATH finds the fake `go` first, git
// never reads this host's config or climbs out of the temp tree, and git
// identity is fixed rather than inherited.
func hermeticEnv(t *testing.T, overrides map[string]string) []string {
	t.Helper()
	var out []string
	for _, e := range os.Environ() {
		key, _, _ := strings.Cut(e, "=")
		switch {
		case strings.HasPrefix(key, "GIT_"),
			strings.HasPrefix(key, "TOOLSMITH_"),
			strings.HasPrefix(key, "FAKE_GO_"),
			key == "XDG_CONFIG_HOME",
			key == "CGO_ENABLED",
			key == "LC_ALL",
			key == "PATH":
			continue
		}
		out = append(out, e)
	}
	base := map[string]string{
		"PATH":                    fakeGoDir + string(os.PathListSeparator) + os.Getenv("PATH"),
		"XDG_CONFIG_HOME":         t.TempDir(),
		"LC_ALL":                  "C",
		"CGO_ENABLED":             "1", // deliberately ambient-wrong; audit.go must override it to 0 itself.
		"GIT_CONFIG_GLOBAL":       os.DevNull,
		"GIT_CONFIG_NOSYSTEM":     "1",
		"GIT_AUTHOR_NAME":         "golden",
		"GIT_AUTHOR_EMAIL":        "golden@example.invalid",
		"GIT_COMMITTER_NAME":      "golden",
		"GIT_COMMITTER_EMAIL":     "golden@example.invalid",
		"GIT_CEILING_DIRECTORIES": os.TempDir(),
		// This package's cases never commit, so the git-maintenance race
		// internal/verbs/new's hermeticEnv guards against has not shown
		// up here. Carried for consistency, and against a future case
		// that does commit. See evidence/2026-09-10-parity-goldens.md
		// §10.
		"GIT_CONFIG_COUNT":   "5",
		"GIT_CONFIG_KEY_0":   "core.fsmonitor",
		"GIT_CONFIG_VALUE_0": "false",
		"GIT_CONFIG_KEY_1":   "core.untrackedCache",
		"GIT_CONFIG_VALUE_1": "false",
		"GIT_CONFIG_KEY_2":   "maintenance.auto",
		"GIT_CONFIG_VALUE_2": "false",
		"GIT_CONFIG_KEY_3":   "gc.auto",
		"GIT_CONFIG_VALUE_3": "0",
		"GIT_CONFIG_KEY_4":   "gc.autoDetach",
		"GIT_CONFIG_VALUE_4": "false",
	}
	for k, v := range overrides {
		base[k] = v
	}
	for k, v := range base {
		out = append(out, k+"="+v)
	}
	return out
}

// runBin runs the built toolsmith binary with dir as its working
// directory and env as its full environment.
func runBin(t *testing.T, dir string, env []string, args ...string) (stdout, stderr string, exitCode int) {
	t.Helper()
	cmd := exec.Command(binPath, args...)
	cmd.Dir = dir
	cmd.Env = env
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	err := cmd.Run()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else {
			t.Fatalf("running %s %v: %v", binPath, args, err)
		}
	}
	return out.String(), errBuf.String(), exitCode
}

// blob is stdout with the exit code appended as its own trailing line, so
// one comparison covers either mismatch.
func blob(stdout string, exit int) string {
	return stdout + fmt.Sprintf("exit=%d\n", exit)
}

// normalizeRepo replaces every occurrence of dir (and, if it differs, its
// symlink-resolved form — t.TempDir() on some platforms returns a
// symlinked path) with the literal token $REPO, so a golden file survives
// being captured on a different host or in a different temp root.
func normalizeRepo(t *testing.T, s, dir string) string {
	t.Helper()
	out := strings.ReplaceAll(s, dir, "$REPO")
	if resolved, err := filepath.EvalSymlinks(dir); err == nil && resolved != dir {
		out = strings.ReplaceAll(out, resolved, "$REPO")
	}
	return out
}

func goldenPath(t *testing.T, rel string) string {
	t.Helper()
	return filepath.Join(repoRootDir(), "internal", "verbs", "check", "testdata", "golden", rel)
}

// goldenCompare compares got against testdata/golden/<rel>, or writes it
// there under -update.
func goldenCompare(t *testing.T, rel, got string) {
	t.Helper()
	path := goldenPath(t, rel)
	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading golden %s: %v", path, err)
	}
	if string(want) != got {
		t.Errorf("%s mismatch:\n--- want (golden) ---\n%s\n--- got ---\n%s", rel, want, got)
	}
}

// copyFixture materializes a corpus/probe fixture tree at dst, restoring
// any path segment stored as "dot-X" back to ".X" — the storage trick
// that keeps a checked-in ".envrc" or ".github/" out of this repo's own
// hooks. This repo's own .pre-commit-config.yaml selects shellcheck's
// target files by `types: [shell]`, and a bare .envrc counts as shell; the
// pinned wip fixture's own .envrc carries no shellcheck directive and
// would fail that hook if committed as itself.
func copyFixture(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		destRel := restoreDots(rel)
		destPath := filepath.Join(dst, destRel)
		if d.IsDir() {
			return os.MkdirAll(destPath, 0o755)
		}
		if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(destPath, data, 0o644)
	})
	if err != nil {
		t.Fatalf("copying fixture %s -> %s: %v", src, dst, err)
	}
}

func restoreDots(rel string) string {
	parts := strings.Split(rel, "/")
	for i, p := range parts {
		if strings.HasPrefix(p, "dot-") {
			parts[i] = "." + strings.TrimPrefix(p, "dot-")
		}
	}
	return strings.Join(parts, "/")
}

func readCorpusFile(t *testing.T, name, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repoRootDir(), "internal", "verbs", "check", "testdata", "corpus", name, rel))
	if err != nil {
		t.Fatalf("reading corpus fixture %s/%s: %v", name, rel, err)
	}
	return string(data)
}

// checkCase is one parity case: a repo fixture, the tool name Audit
// should discover in it (empty if none — the manifest-verb subprocess
// must never run), and the canned manifest response the fake `go`
// answers with when it does.
type checkCase struct {
	name           string
	setup          func(t *testing.T, dir string)
	targetRel      string // "" means dir itself is the audited repo
	tool           string
	manifestStdout string
	manifestExit   int
	invariant      func(t *testing.T, stdout string)
}

// checkCases is the case table: the four pinned corpus repos, one live
// instantiation, and a generated probe for each port spec condition the
// corpus repos never reach on their own. Adding a probe without a case
// here is a gap this suite cannot see — TestGoldenCheckStaleFiles only
// catches the opposite drift.
func checkCases(t *testing.T) []checkCase {
	t.Helper()
	var cases []checkCase

	for _, name := range []string{"wip", "duo", "ste9", "toolsmith", "gitlab"} {
		exitStr := strings.TrimSpace(readCorpusFile(t, name, "manifest.exit"))
		exit, err := strconv.Atoi(exitStr)
		if err != nil {
			t.Fatalf("corpus %s manifest.exit = %q: %v", name, exitStr, err)
		}
		cases = append(cases, checkCase{
			name: "corpus-" + name,
			setup: func(t *testing.T, dir string) {
				copyFixture(t, filepath.Join(repoRootDir(), "internal", "verbs", "check", "testdata", "corpus", name, "repo"), dir)
			},
			tool:           name,
			manifestStdout: readCorpusFile(t, name, "manifest.stdout"),
			manifestExit:   exit,
		})
	}

	cases = append(cases, checkCase{
		name: "skeleton-smoke",
		setup: func(t *testing.T, dir string) {
			env := hermeticEnv(t, nil)
			stdout, stderr, exit := runBin(t, dir, env, "new", "smoke", "--dir", "smoke", "--no-git")
			if exit != 0 {
				t.Fatalf("instantiating skeleton-smoke: exit=%d stdout=%q stderr=%q", exit, stdout, stderr)
			}
		},
		targetRel:      "smoke",
		tool:           "smoke",
		manifestStdout: manifestJSONLiteral,
		manifestExit:   0,
	})

	cases = append(cases, checkCase{
		name:  "probe-c62-no-cliff",
		setup: generateC62NoCliffProbe,
		invariant: func(t *testing.T, stdout string) {
			t.Helper()
			if strings.Contains(stdout, "C6.3:") {
				t.Errorf("port spec §9.6 (step-18): a Makefile-only repo's cliff.toml condition was reported under C6.3, not C6.2:\n%s", stdout)
			}
		},
	})
	cases = append(cases, checkCase{
		name:  "probe-c62-no-makefile",
		setup: generateC62NoMakefileProbe,
		invariant: func(t *testing.T, stdout string) {
			t.Helper()
			if !strings.Contains(stdout, `cliff.toml tag_pattern is neither "v[0-9]*" nor the anchored ^v[0-9]+\.[0-9]+\.[0-9]+$`) {
				t.Errorf("port spec §9.6 (step-18): a cliff.toml-only repo did not audit the C6.2 tag_pattern condition:\n%s", stdout)
			}
		},
	})
	cases = append(cases, checkCase{
		name:  "probe-changelog-tracked",
		setup: generateChangelogTrackedProbe,
	})
	cases = append(cases, checkCase{
		name:           "probe-multicmd",
		setup:          generateMulticmdProbe,
		tool:           "aaa",
		manifestStdout: manifestJSONLiteral,
		manifestExit:   0,
	})
	cases = append(cases, checkCase{
		name:  "probe-crlf",
		setup: generateCRLFProbe,
		invariant: func(t *testing.T, stdout string) {
			t.Helper()
			if strings.Contains(stdout, "action not SHA-pinned") {
				t.Errorf("port spec §9.7: a correctly SHA-pinned CRLF action was reported as unpinned:\n%s", stdout)
			}
			if strings.Contains(stdout, "C1.1: ci.yml") {
				t.Errorf("step-37: a CRLF-terminated YAML env CGO_ENABLED=0 line was reported as missing:\n%s", stdout)
			}
		},
	})
	cases = append(cases, checkCase{
		name:  "probe-c11-ci",
		setup: generateC11CIProbe,
		invariant: func(t *testing.T, stdout string) {
			t.Helper()
			if !strings.Contains(stdout, "C1.1: ci.yml does not set CGO_ENABLED=0") {
				t.Errorf("step-37: a ci.yml that never sets CGO_ENABLED=0 was not reported under C1.1:\n%s", stdout)
			}
		},
	})
	cases = append(cases, checkCase{
		name:           "probe-prettyjson",
		setup:          generatePrettyjsonProbe,
		tool:           "prettytool",
		manifestStdout: prettyManifestJSON,
		manifestExit:   0,
		invariant: func(t *testing.T, stdout string) {
			t.Helper()
			for _, clause := range []string{"C3.1:", "C3.4:", "C3.6:"} {
				if strings.Contains(stdout, clause) {
					t.Errorf("port spec §9.1: a pretty-printed manifest tripped a false %s finding:\n%s", clause, stdout)
				}
			}
		},
	})

	// Stage 5 of gitlab-forge (T42, parity divergence D10 and D9 as
	// amended): the GitLab audits, forge detection, and the legacy
	// tag_pattern audit. Each probe starts from the conformant corpus
	// fixture and breaks one thing.
	gitlabProbe := func(name string, setup func(t *testing.T, dir string), invariant func(t *testing.T, stdout string)) {
		cases = append(cases, checkCase{
			name:           name,
			setup:          func(t *testing.T, dir string) { copyGitlabFixture(t, dir); setup(t, dir) },
			tool:           "gitlab",
			manifestStdout: manifestJSONLiteral,
			manifestExit:   0,
			invariant:      invariant,
		})
	}
	wantLines := func(want ...string) func(t *testing.T, stdout string) {
		return func(t *testing.T, stdout string) {
			t.Helper()
			var got []string
			for _, l := range strings.Split(stdout, "\n") {
				if findingLine.MatchString(l) {
					got = append(got, l)
				}
			}
			if !slices.Equal(got, want) {
				t.Errorf("findings = %q, want %q", got, want)
			}
		}
	}
	gitlabProbe("probe-gitlab-cgo", func(t *testing.T, dir string) {
		replaceInFile(t, dir, ".gitlab-ci.yml", "  CGO_ENABLED: \"0\"\n", "")
	}, wantLines("C1.1: .gitlab-ci.yml does not set CGO_ENABLED=0"))
	gitlabProbe("probe-gitlab-framing", func(t *testing.T, dir string) {
		replaceInFile(t, dir, ".gitlab-ci.yml",
			`    - nix develop --profile "$CI_PROJECT_DIR/.nix-profile" --command make test`, "    - make test")
	}, wantLines("C6.5: .gitlab-ci.yml: make not run through 'nix develop … --command': make test"))
	gitlabProbe("probe-gitlab-image", func(t *testing.T, dir string) {
		replaceInFile(t, dir, ".gitlab-ci.yml", "image: golang:1.23@sha256:60deed95d3888cc5e4d9ff8a10c54e5edc008c6ae3fba6187be6fb592e19e8c0",
			"image: golang:1.23")
		replaceInFile(t, dir, ".gitlab-ci.yml", "image: registry.gitlab.com/gitlab-org/release-cli:latest@sha256:3f52d526f48e8d10625c722fa6d6423ee82aadeae1b1aa91f07b62551d96dacf",
			"image:\n    name: registry.gitlab.com/gitlab-org/release-cli:latest\n    entrypoint: [\"\"]")
	}, wantLines(
		"C6.5: .gitlab-ci.yml: image not pinned by @sha256: digest: golang:1.23",
		"C6.5: .gitlab-ci.yml: image not pinned by @sha256: digest: registry.gitlab.com/gitlab-org/release-cli:latest"))
	gitlabProbe("probe-gitlab-legacy-bin-tags", func(t *testing.T, dir string) {
		legacyCliff(t, dir)
		gitTags(t, dir, "v0.1.0", "bin-v0.1.0")
	}, wantLines(`C6.2: cliff.toml tag_pattern "v[0-9]*" also matches this repo's bin-v tags, so release notes span every earlier release; use the anchored ^v[0-9]+\.[0-9]+\.[0-9]+$`))
	gitlabProbe("probe-gitlab-legacy-no-bin-tags", func(t *testing.T, dir string) {
		legacyCliff(t, dir)
		gitTags(t, dir, "v0.1.0")
	}, wantLines())
	gitlabProbe("probe-gitlab-legacy-not-git", legacyCliff, wantLines())
	// D11: the strict describe pair is accepted beside the legacy match.
	// The gitlab fixture's Makefile carries the legacy match, so each probe
	// rewrites its describe line.
	describeLine := func(t *testing.T, dir, repl string) {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, "Makefile"))
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(string(data), "\n")
		for i, l := range lines {
			if strings.HasPrefix(l, "VERSION :=") {
				lines[i] = repl
				mustWriteFile(t, dir, "Makefile", strings.Join(lines, "\n"))
				return
			}
		}
		t.Fatal("fixture Makefile has no VERSION line")
	}
	const describeWant = "C6.2: Makefile git describe lacks --match 'v[0-9]*' (or the pair --match 'v[0-9]*.[0-9]*.[0-9]*' --exclude 'v*[!0-9.]*')"
	gitlabProbe("probe-c62-pair-accepted", func(t *testing.T, dir string) {
		describeLine(t, dir, "VERSION := $(shell git describe --tags --match 'v[0-9]*.[0-9]*.[0-9]*' --exclude 'v*[!0-9.]*' --dirty 2>/dev/null || echo dev)")
	}, wantLines())
	gitlabProbe("probe-c62-pair-always-accepted", func(t *testing.T, dir string) {
		describeLine(t, dir, "VERSION := $(shell git describe --tags --match 'v[0-9]*.[0-9]*.[0-9]*' --exclude 'v*[!0-9.]*' --always --dirty)")
	}, wantLines())
	gitlabProbe("probe-c62-legacy-match-accepted", func(t *testing.T, dir string) {
		describeLine(t, dir, "VERSION := $(shell git describe --tags --match 'v[0-9]*' --always --dirty)")
	}, wantLines())
	gitlabProbe("probe-c62-pair-malformed", func(t *testing.T, dir string) {
		describeLine(t, dir, "VERSION := $(shell git describe --tags --match 'v[0-9]*.[0-9]*.[0-9]*' --exclude 'v*[!0-9]*' --dirty)")
	}, wantLines(describeWant))
	gitlabProbe("probe-c62-pair-match-only", func(t *testing.T, dir string) {
		describeLine(t, dir, "VERSION := $(shell git describe --tags --match 'v[0-9]*.[0-9]*.[0-9]*' --dirty)")
	}, wantLines(describeWant))
	gitlabProbe("probe-both-forges", func(t *testing.T, dir string) {
		// A GitHub ci.yml that is wrong in its own way, beside the
		// conformant .gitlab-ci.yml: D4 audits each forge whose files
		// exist, so the GitHub findings appear and the GitLab file adds none.
		mustWriteFile(t, dir, ".github/workflows/ci.yml", "name: ci\njobs:\n  build:\n    steps:\n      - uses: actions/checkout@v4\n")
	}, wantLines(
		"C1.1: ci.yml does not set CGO_ENABLED=0",
		"C6.5: ci.yml does not run through 'nix develop --command'",
		"C6.5: ci.yml: action not SHA-pinned: - uses: actions/checkout@v4",
		"C6.5: no .github/workflows/release.yml"))
	gitlabProbe("probe-both-forges-gitlab-wrong", func(t *testing.T, dir string) {
		// The mirror image: both forges present, GitHub clean, GitLab
		// broken. The GitLab findings come after the GitHub ones.
		mustWriteFile(t, dir, ".github/workflows/ci.yml", "name: ci\njobs:\n  build:\n    steps:\n      - run: CGO_ENABLED=0 nix develop --command true\n      - uses: actions/checkout@"+probeSHA+"\n")
		mustWriteFile(t, dir, ".github/workflows/release.yml", "name: release\njobs:\n  build:\n    steps:\n      - run: nix develop --command true\n")
		replaceInFile(t, dir, ".gitlab-ci.yml", "  CGO_ENABLED: \"0\"\n", "")
	}, wantLines("C1.1: .gitlab-ci.yml does not set CGO_ENABLED=0"))

	// Review fixes: the script is read from the YAML, not from raw lines.
	testJob := "  script:\n" + `    - nix develop --profile "$CI_PROJECT_DIR/.nix-profile" --command make test`
	framedPrefix := `nix develop --profile "$CI_PROJECT_DIR/.nix-profile" --command `
	unframedTest := func(name, script string, want ...string) {
		gitlabProbe(name, func(t *testing.T, dir string) {
			replaceInFile(t, dir, ".gitlab-ci.yml", testJob, script)
		}, wantLines(want...))
	}
	const makeTestFinding = "C6.5: .gitlab-ci.yml: make not run through 'nix develop … --command': make test"
	unframedTest("probe-gitlab-script-scalar", "  script: make test", makeTestFinding)
	unframedTest("probe-gitlab-script-quoted", "  script:\n    - \"make test\"", makeTestFinding)
	unframedTest("probe-gitlab-script-flow", `  script: ["make lint", "make test"]`,
		"C6.5: .gitlab-ci.yml: make not run through 'nix develop … --command': make lint", makeTestFinding)
	unframedTest("probe-gitlab-script-if-then", "  script:\n    - |\n      if true; then make test; fi",
		"C6.5: .gitlab-ci.yml: make not run through 'nix develop … --command': if true; then make test; fi")
	unframedTest("probe-gitlab-script-continuation", "  script:\n    - |\n      "+framedPrefix+"\\\n        make test")
	unframedTest("probe-gitlab-script-bash-c", "  script:\n    - "+`nix develop --command bash -c 'cd . && make test'`)
	unframedTest("probe-gitlab-script-unframed-after-framed", "  script:\n    - make test && "+framedPrefix+"true",
		"C6.5: .gitlab-ci.yml: make not run through 'nix develop … --command': make test && "+framedPrefix+"true")
	gitlabProbe("probe-gitlab-needs-make", func(t *testing.T, dir string) {
		appendToFile(t, dir, ".gitlab-ci.yml", "\nextra:\n  stage: release\n  needs: [make]\n  script:\n    - "+framedPrefix+"true\n")
	}, wantLines())
	gitlabProbe("probe-gitlab-image-alias", func(t *testing.T, dir string) {
		replaceInFile(t, dir, ".gitlab-ci.yml", "image: nixos/nix", "image: &nixpin nixos/nix")
		replaceInFile(t, dir, ".gitlab-ci.yml", "image: golang:1.23@sha256:60deed95d3888cc5e4d9ff8a10c54e5edc008c6ae3fba6187be6fb592e19e8c0", "image: *nixpin")
	}, wantLines())
	gitlabProbe("probe-gitlab-cgo-expanded", func(t *testing.T, dir string) {
		replaceInFile(t, dir, ".gitlab-ci.yml", "  CGO_ENABLED: \"0\"\n", "  CGO_ENABLED:\n    value: \"0\"\n    description: static builds\n")
	}, wantLines())
	gitlabProbe("probe-gitlab-no-framing", func(t *testing.T, dir string) {
		data, err := os.ReadFile(filepath.Join(dir, ".gitlab-ci.yml"))
		if err != nil {
			t.Fatal(err)
		}
		mustWriteFile(t, dir, ".gitlab-ci.yml", strings.ReplaceAll(string(data), framedPrefix, ""))
	}, wantLines(
		"C6.5: .gitlab-ci.yml: make not run through 'nix develop … --command': make lint",
		"C6.5: .gitlab-ci.yml: make not run through 'nix develop … --command': make test",
		"C6.5: .gitlab-ci.yml: make not run through 'nix develop … --command': make cross-compile",
		"C6.5: .gitlab-ci.yml does not run through 'nix develop … --command'"))
	gitlabProbe("probe-gitlab-invalid-yaml", func(t *testing.T, dir string) {
		appendToFile(t, dir, ".gitlab-ci.yml", "x: [\n")
	}, wantLines("C6.5: .gitlab-ci.yml is not valid YAML; framing and image pins not checked"))
	gitlabProbe("probe-gitlab-dot-github-no-workflows", func(t *testing.T, dir string) {
		mustWriteFile(t, dir, ".github/dependabot.yml", "version: 2\n")
	}, wantLines())
	gitlabProbe("probe-gitlab-legacy-comment", func(t *testing.T, dir string) {
		data, err := os.ReadFile(filepath.Join(dir, "cliff.toml"))
		if err != nil {
			t.Fatal(err)
		}
		mustWriteFile(t, dir, "cliff.toml", "# was: tag_pattern = \"v[0-9]*\"\n"+string(data))
		gitTags(t, dir, "v0.1.0", "bin-v0.1.0")
	}, wantLines())

	// Aliases that cycle or fan out must neither crash nor hang.
	gitlabProbe("probe-gitlab-alias-cycle-script", func(t *testing.T, dir string) {
		appendToFile(t, dir, ".gitlab-ci.yml", "\nj12:\n  script: &s\n    - echo hi\n    - *s\n")
	}, wantLines())
	gitlabProbe("probe-gitlab-alias-cycle-variables", func(t *testing.T, dir string) {
		replaceInFile(t, dir, ".gitlab-ci.yml", "  CGO_ENABLED: \"0\"\n", "")
		appendToFile(t, dir, ".gitlab-ci.yml", "\nj13: &m\n  variables:\n    x: *m\n")
	}, wantLines("C1.1: .gitlab-ci.yml does not set CGO_ENABLED=0"))
	gitlabProbe("probe-gitlab-alias-fanout", func(t *testing.T, dir string) {
		var b strings.Builder
		b.WriteString("\nl0: &l0 [echo hi]\n")
		for i := 1; i < 30; i++ {
			fmt.Fprintf(&b, "l%d: &l%d [*l%d, *l%d]\n", i, i, i-1, i-1)
		}
		b.WriteString("fan:\n  script: *l29\n")
		appendToFile(t, dir, ".gitlab-ci.yml", b.String())
	}, wantLines())
	gitlabProbe("probe-gitlab-image-empty", func(t *testing.T, dir string) {
		appendToFile(t, dir, ".gitlab-ci.yml", "\nnoimage:\n  image:\n  script:\n    - "+framedPrefix+"true\n")
	}, wantLines("C6.5: .gitlab-ci.yml: image not pinned by @sha256: digest: (empty)"))

	// T43: service and container images.
	gitlabProbe("probe-gitlab-services", func(t *testing.T, dir string) {
		appendToFile(t, dir, ".gitlab-ci.yml", "\nsvc:\n  script:\n    - "+framedPrefix+"true\n  services:\n    - postgres:16\n    - name: redis:7\n      alias: cache\n    - name: pinned:1"+probeDigest+"\n")
	}, wantLines(
		"C6.5: .gitlab-ci.yml: service image not pinned by @sha256: digest: postgres:16",
		"C6.5: .gitlab-ci.yml: service image not pinned by @sha256: digest: redis:7"))
	gitlabProbe("probe-gitlab-services-alias", func(t *testing.T, dir string) {
		appendToFile(t, dir, ".gitlab-ci.yml", "\nsvc:\n  script:\n    - "+framedPrefix+"true\n  services: &svc\n    - postgres:16\nsvc2:\n  script:\n    - "+framedPrefix+"true\n  services: *svc\n")
	}, wantLines("C6.5: .gitlab-ci.yml: service image not pinned by @sha256: digest: postgres:16"))
	gitlabProbe("probe-gitlab-services-pinned", func(t *testing.T, dir string) {
		appendToFile(t, dir, ".gitlab-ci.yml", "\nsvc:\n  script:\n    - "+framedPrefix+"true\n  services:\n    - postgres:16"+probeDigest+"\n    - name: redis:7"+probeDigest+"\n")
	}, wantLines())
	githubImageProbe := func(name, extra string, want ...string) {
		gitlabProbe(name, func(t *testing.T, dir string) {
			mustWriteFile(t, dir, ".github/workflows/ci.yml", "name: ci\njobs:\n  build:\n    steps:\n      - run: CGO_ENABLED=0 nix develop --command true\n      - uses: actions/checkout@"+probeSHA+"\n"+extra)
			mustWriteFile(t, dir, ".github/workflows/release.yml", "name: release\njobs:\n  build:\n    steps:\n      - run: nix develop --command true\n")
		}, wantLines(want...))
	}
	githubImageProbe("probe-github-images-unpinned", "      - uses: docker://alpine:3\n  other:\n    container: alpine:3\n    services:\n      db:\n        image: postgres:16\n",
		"C6.5: ci.yml: docker:// reference not pinned by @sha256: digest: docker://alpine:3",
		"C6.5: ci.yml: container image not pinned by @sha256: digest: alpine:3",
		"C6.5: ci.yml: service image not pinned by @sha256: digest: postgres:16")
	githubImageProbe("probe-github-images-pinned", "      - uses: docker://alpine:3"+probeDigest+"\n  other:\n    container:\n      image: alpine:3"+probeDigest+"\n    services:\n      db:\n        image: postgres:16"+probeDigest+"\n")

	return cases
}

// probeDigest pins an image reference in the T43 probes.
const probeDigest = "@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

// copyGitlabFixture materializes the conformant GitLab corpus tree.
func copyGitlabFixture(t *testing.T, dir string) {
	t.Helper()
	copyFixture(t, filepath.Join(repoRootDir(), "internal", "verbs", "check", "testdata", "corpus", "gitlab", "repo"), dir)
}

func appendToFile(t *testing.T, dir, rel, extra string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, rel))
	if err != nil {
		t.Fatal(err)
	}
	mustWriteFile(t, dir, rel, string(data)+extra)
}

func replaceInFile(t *testing.T, dir, rel, old, repl string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, rel))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), old) {
		t.Fatalf("%s does not contain %q", rel, old)
	}
	mustWriteFile(t, dir, rel, strings.Replace(string(data), old, repl, 1))
}

// legacyCliff swaps the fixture's anchored tag_pattern for the legacy
// unanchored one (D9).
func legacyCliff(t *testing.T, dir string) {
	t.Helper()
	replaceInFile(t, dir, "cliff.toml", `tag_pattern = "^v[0-9]+\\.[0-9]+\\.[0-9]+$"`, `tag_pattern = "v[0-9]*"`)
}

// gitTags makes dir a git repo with one commit and the given lightweight
// tags, so the C6.2 audit has a clone's tags to read. Tags are created at
// test time: a fixture cannot carry .git.
func gitTags(t *testing.T, dir string, tags ...string) {
	t.Helper()
	env := hermeticEnv(t, nil)
	runGit(t, dir, env, "init", "-q")
	runGit(t, dir, env, "add", "-A")
	runGit(t, dir, env, "commit", "-q", "-m", "fixture", "--no-gpg-sign")
	for _, tag := range tags {
		runGit(t, dir, env, "tag", tag)
	}
}

// manifestJSONLiteral is a compact, contract-conformant manifest document:
// schemaVersion, contract, and manifest_digest all present with the exact
// prefixes the field checks require (port spec §9.1).
const manifestJSONLiteral = `{"schemaVersion":1,"contract":"toolsmith/v1","contractReconciledMinor":10,"manifest_digest":"sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcd"}`

// prettyManifestJSON carries the same fields as manifestJSONLiteral,
// MarshalIndent-spaced — port spec §9.1's condition, a pretty-printed
// manifest whose fields a grep-based check would miss.
const prettyManifestJSON = `{
  "schemaVersion": 1,
  "contract": "toolsmith/v1",
  "contractReconciledMinor": 10,
  "manifest_digest": "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcd"
}`

const probeSHA = "0123456789abcdef0123456789abcdef01234567"

// cleanRunStderr is port spec §10's clean-run rule: no stderr, except the
// §9.4 multiple-cmd/ note.
var cleanRunStderr = regexp.MustCompile(`\A(note: multiple cmd/ entries \([^)]*\); auditing as "[^"]*"\n)?\z`)

// findingsSummaryLine is the rendered check.findings-present verdict
// (C2.5, T26): the optional §9.4 note, then exactly one Render line.
// Anchored, so a careless -update cannot bless an extra or unrendered line.
var findingsSummaryLine = regexp.MustCompile(`\A(note: multiple cmd/ entries \([^)]*\); auditing as "[^"]*"\n)?toolsmith: check: ([0-9]+) finding\(s\) for [^\n]+\n\z`)

// findingLine matches one flat "<clause>: <message>" finding line
// (Audit's own emission format); every clause ID Audit uses is
// "C<digits>.<digits>".
var findingLine = regexp.MustCompile(`(?m)^C[0-9]+\.[0-9]+: `)

// generateC62NoCliffProbe exercises tagNamespace's no-cliff.toml branch
// (port spec §9.6, corrected at step-18): Makefile present, no
// cliff.toml.
func generateC62NoCliffProbe(t *testing.T, dir string) {
	t.Helper()
	mustWriteFile(t, dir, "Makefile", "")
}

// generateC62NoMakefileProbe exercises tagNamespace's cliff.toml-only
// branch (port spec §9.6, corrected at step-18): cliff.toml present, no
// Makefile.
func generateC62NoMakefileProbe(t *testing.T, dir string) {
	t.Helper()
	mustWriteFile(t, dir, "cliff.toml", "")
}

func generateChangelogTrackedProbe(t *testing.T, dir string) {
	t.Helper()
	mustWriteFile(t, dir, "CHANGELOG.md", "# Changelog\n")
	env := hermeticEnv(t, nil)
	runGit(t, dir, env, "init", "-q")
	runGit(t, dir, env, "add", "CHANGELOG.md")
}

func generateMulticmdProbe(t *testing.T, dir string) {
	t.Helper()
	mustMkdirAll(t, filepath.Join(dir, "cmd", "aaa"))
	mustMkdirAll(t, filepath.Join(dir, "cmd", "bbb"))
	mustMkdirAll(t, filepath.Join(dir, ".github", "workflows"))
	mustMkdirAll(t, filepath.Join(dir, "contrib"))

	mustWriteFile(t, dir, "cmd/aaa/PLACEHOLDER", "")
	mustWriteFile(t, dir, "cmd/bbb/PLACEHOLDER", "")

	mustWriteFile(t, dir, "go.mod", "module parity-probe-multicmd\n\ngo 1.23\n")
	mustWriteFile(t, dir, "Makefile", "# probe fixture -- not a real Makefile, only grepped by contrib/check-contract\n"+
		"CGO_ENABLED=0\n"+
		"VERSION := $(shell git describe --tags --match 'v[0-9]*' --always --dirty)\n"+
		"\n"+
		"hooks:\n"+
		"\tpre-commit install --hook-type pre-commit --hook-type commit-msg\n")
	mustWriteFile(t, dir, "flake.nix", "{ CGO_ENABLED = 0; }\n")
	mustWriteFile(t, dir, ".envrc", "use flake\n")
	mustWriteFile(t, dir, ".golangci.yml", "version: \"2\"\n"+
		"linters:\n"+
		"  default: none\n"+
		"  enable:\n"+
		"    - forbidigo\n"+
		"linters-settings:\n"+
		"  forbidigo:\n"+
		"    forbid:\n"+
		"      - 'fmt\\.Print('\n")
	mustWriteFile(t, dir, "cliff.toml", "tag_pattern = \"v[0-9]*\"\n")
	for _, wf := range []string{"ci", "release"} {
		steps := "      - run: nix develop --command true\n      - uses: actions/checkout@" + probeSHA + "\n"
		if wf == "ci" {
			// step-37: ci.yml is now read for C1.1's CGO_ENABLED=0 too;
			// this probe's Makefile and flake.nix are already
			// conformant, so ci.yml needs it as well to keep this case
			// otherwise-clean (the exit-0-with-stderr-note carve-out it
			// pins).
			steps += "      - run: CGO_ENABLED=0 go build ./...\n"
		}
		mustWriteFile(t, dir, ".github/workflows/"+wf+".yml",
			fmt.Sprintf("name: %s\njobs:\n  build:\n    steps:\n%s", wf, steps))
	}
	mustWriteFile(t, dir, "contrib/check-commit-msg", "")
	mustWriteFile(t, dir, ".pre-commit-config.yaml", "repos:\n  - hooks:\n      - id: commit-msg\n")
	mustWriteFile(t, dir, "README.md", "probe fixture\n")
}

func generateCRLFProbe(t *testing.T, dir string) {
	t.Helper()
	mustMkdirAll(t, filepath.Join(dir, ".github", "workflows"))
	// job-level env: block, CRLF throughout (port spec §9.7's concern,
	// checked the other direction from shaPinFindings: a CRLF line must
	// still match ciCGOPattern's trailing \b).
	content := "name: ci\r\njobs:\r\n  build:\r\n    env:\r\n      CGO_ENABLED: \"0\"\r\n    steps:\r\n      - run: nix develop --command true\r\n      - uses: actions/checkout@" + probeSHA + "\r\n"
	mustWriteFile(t, dir, ".github/workflows/ci.yml", content)
}

// generateC11CIProbe is step-37's new probe: a repo whose Makefile and
// flake.nix both correctly set CGO_ENABLED, but whose ci.yml does not —
// isolating the new C1.1 CI sub-check's finding (and pinning where it
// sits in the output) from every other condition. The ci.yml itself runs
// through 'nix develop --command' and SHA-pins its one action, so it
// trips no C6.5 finding of its own; only "no release.yml" fires under
// C6.5.
func generateC11CIProbe(t *testing.T, dir string) {
	t.Helper()
	mustMkdirAll(t, filepath.Join(dir, ".github", "workflows"))
	mustWriteFile(t, dir, "Makefile", "CGO_ENABLED=0\n")
	mustWriteFile(t, dir, "flake.nix", "{ CGO_ENABLED = 0; }\n")
	mustWriteFile(t, dir, ".github/workflows/ci.yml",
		"name: ci\njobs:\n  build:\n    steps:\n      - run: nix develop --command true\n      - uses: actions/checkout@"+probeSHA+"\n")
}

func generatePrettyjsonProbe(t *testing.T, dir string) {
	t.Helper()
	mustMkdirAll(t, filepath.Join(dir, "cmd", "prettytool"))
	mustWriteFile(t, dir, "cmd/prettytool/PLACEHOLDER", "")
	mustWriteFile(t, dir, "go.mod", "module parity-probe-prettyjson\n\ngo 1.23\n")
}

func mustMkdirAll(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
}

func mustWriteFile(t *testing.T, dir, rel, content string) {
	t.Helper()
	full := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func runGit(t *testing.T, dir string, env []string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
}

// envForCase builds the case's full subprocess environment, including the
// fake-go response wiring when the case names a tool, and returns the
// fresh log path the fake go writes its own invocation line to.
func envForCase(t *testing.T, tc checkCase) (env []string, logPath string) {
	t.Helper()
	logPath = filepath.Join(t.TempDir(), "fakego.log")
	if err := os.WriteFile(logPath, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	overrides := map[string]string{"FAKE_GO_LOG": logPath}
	if tc.tool != "" {
		stdoutPath := filepath.Join(t.TempDir(), "manifest.stdout")
		if err := os.WriteFile(stdoutPath, []byte(tc.manifestStdout), 0o644); err != nil {
			t.Fatal(err)
		}
		overrides["FAKE_GO_STDOUT"] = stdoutPath
		overrides["FAKE_GO_EXIT"] = strconv.Itoa(tc.manifestExit)
	}
	return hermeticEnv(t, overrides), logPath
}

func wantFakeGoLog(tc checkCase) string {
	if tc.tool == "" {
		return ""
	}
	return fmt.Sprintf("run ./cmd/%s manifest --json CGO_ENABLED=0\n", tc.tool)
}

// TestGoldenCheck is the parity suite proper: every case in checkCases,
// run three times through the built binary for determinism, its blob and
// stderr compared to (or, under -update, written to) testdata/golden.
func TestGoldenCheck(t *testing.T) {
	for _, tc := range checkCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			tc.setup(t, dir)
			target := dir
			if tc.targetRel != "" {
				target = filepath.Join(dir, tc.targetRel)
			}

			var blobs, stderrs []string
			for i := range 3 {
				env, logPath := envForCase(t, tc)
				stdout, stderr, exit := runBin(t, target, env, "check", target)
				blobs = append(blobs, blob(normalizeRepo(t, stdout, target), exit))
				stderrs = append(stderrs, normalizeRepo(t, stderr, target))

				gotLog, err := os.ReadFile(logPath)
				if err != nil {
					t.Fatalf("reading fake-go log: %v", err)
				}
				if want := wantFakeGoLog(tc); string(gotLog) != want {
					t.Errorf("run %d: fake-go log = %q, want %q", i, gotLog, want)
				}
			}
			for i := 1; i < 3; i++ {
				if blobs[i] != blobs[0] {
					t.Errorf("determinism: run %d's stdout+exit differs from run 0\nrun 0: %q\nrun %d: %q", i, blobs[0], i, blobs[i])
				}
				if stderrs[i] != stderrs[0] {
					t.Errorf("determinism: run %d's stderr differs from run 0\nrun 0: %q\nrun %d: %q", i, stderrs[0], i, stderrs[i])
				}
			}
			if strings.HasSuffix(blobs[0], "exit=0\n") && !cleanRunStderr.MatchString(stderrs[0]) {
				t.Errorf("port spec §10: a clean run wrote stderr other than the §9.4 note:\n%s", stderrs[0])
			}
			if strings.HasSuffix(blobs[0], "exit=1\n") {
				// The verdict's N must equal stdout's own finding lines.
				stdoutOnly := strings.TrimSuffix(blobs[0], "exit=1\n")
				wantN := len(findingLine.FindAllString(stdoutOnly, -1))
				m := findingsSummaryLine.FindStringSubmatch(stderrs[0])
				if m == nil {
					t.Errorf("findings-present stderr is not exactly one %q-shaped line:\n%s", findingsSummaryLine.String(), stderrs[0])
				} else if gotN, err := strconv.Atoi(m[2]); err != nil || gotN != wantN {
					t.Errorf("stderr summary count = %s, want %d (stdout's own finding-line count):\nstdout:\n%s\nstderr:\n%s", m[2], wantN, stdoutOnly, stderrs[0])
				}
			}

			goldenCompare(t, filepath.Join("check", tc.name+".stdout"), blobs[0])
			goldenCompare(t, filepath.Join("check", tc.name+".stderr"), stderrs[0])

			if tc.invariant != nil {
				tc.invariant(t, blobs[0])
			}
		})
	}
}

// TestGoldenCheckCLI covers the usage-contract paths TestGoldenCheck's
// fixture-driven cases never reach: a non-directory argument, too many
// positional arguments, and the zero-argument default, which audits the
// current directory rather than requiring an explicit path (port spec §1
// judgment call 2).
func TestGoldenCheckCLI(t *testing.T) {
	t.Run("file argument", func(t *testing.T) {
		dir := t.TempDir()
		f := filepath.Join(dir, "not-a-dir")
		if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		env := hermeticEnv(t, nil)
		stdout, _, exit := runBin(t, dir, env, "check", f)
		if exit != 2 {
			t.Errorf("exit = %d, want 2", exit)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
	})

	t.Run("two positional arguments", func(t *testing.T) {
		dir := t.TempDir()
		env := hermeticEnv(t, nil)
		stdout, _, exit := runBin(t, dir, env, "check", "a", "b")
		if exit != 2 {
			t.Errorf("exit = %d, want 2", exit)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
	})

	t.Run("zero arguments defaults to cwd", func(t *testing.T) {
		dir := t.TempDir()
		copyFixture(t, filepath.Join(repoRootDir(), "internal", "verbs", "check", "testdata", "corpus", "toolsmith", "repo"), dir)

		stdoutPath := filepath.Join(t.TempDir(), "manifest.stdout")
		if err := os.WriteFile(stdoutPath, []byte(manifestJSONLiteral), 0o644); err != nil {
			t.Fatal(err)
		}
		logPath := filepath.Join(t.TempDir(), "fakego.log")
		if err := os.WriteFile(logPath, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		exitStr := strings.TrimSpace(readCorpusFile(t, "toolsmith", "manifest.exit"))
		env := hermeticEnv(t, map[string]string{
			"FAKE_GO_LOG":    logPath,
			"FAKE_GO_STDOUT": stdoutPath,
			"FAKE_GO_EXIT":   exitStr,
		})

		stdout, stderr, exit := runBin(t, dir, env, "check")
		wantRepo := dir
		if resolved, err := filepath.EvalSymlinks(dir); err == nil {
			wantRepo = resolved
		}
		want := fmt.Sprintf("no findings — mechanical clauses hold for %s\n", wantRepo)
		if stdout != want {
			t.Errorf("stdout = %q, want %q", stdout, want)
		}
		if exit != 0 {
			t.Errorf("exit = %d, want 0", exit)
		}
		if stderr != "" {
			t.Errorf("stderr = %q, want empty", stderr)
		}
	})
}

// TestGoldenCheckStaleFiles requires every golden file under
// testdata/golden/check/ to name a live case — the direction
// TestGoldenCheck itself cannot check, since a stale golden simply never
// gets read.
func TestGoldenCheckStaleFiles(t *testing.T) {
	names := map[string]bool{}
	for _, tc := range checkCases(t) {
		names[tc.name] = true
	}
	dir := goldenPath(t, "check")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading %s: %v", dir, err)
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		base := strings.TrimSuffix(strings.TrimSuffix(e.Name(), ".stdout"), ".stderr")
		if !names[base] {
			t.Errorf("stale golden file %s: no case named %q in checkCases", e.Name(), base)
		}
	}
	var sorted []string
	for n := range names {
		sorted = append(sorted, n)
	}
	sort.Strings(sorted)
	for _, n := range sorted {
		if _, err := os.Stat(filepath.Join(dir, n+".stdout")); err != nil {
			t.Errorf("case %q has no golden %s.stdout", n, n)
		}
		if _, err := os.Stat(filepath.Join(dir, n+".stderr")); err != nil {
			t.Errorf("case %q has no golden %s.stderr", n, n)
		}
	}
}

// checkJSONOutput mirrors check --json's stdout shape without depending on
// the check package's own (unexported) json struct tags.
type checkJSONOutput struct {
	Findings []struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"findings"`
	Audited []string `json:"audited"`
}

// decodeOneJSONValue requires stdout to be exactly one JSON value plus the
// trailing newline check.go itself writes — never two values, and never
// trailing garbage a looser Unmarshal would silently ignore.
func decodeOneJSONValue(t *testing.T, stdout string) checkJSONOutput {
	t.Helper()
	if !strings.HasSuffix(stdout, "\n") {
		t.Fatalf("stdout does not end with a newline: %q", stdout)
	}
	dec := json.NewDecoder(strings.NewReader(stdout))
	var out checkJSONOutput
	if err := dec.Decode(&out); err != nil {
		t.Fatalf("decoding stdout as JSON: %v\nstdout: %q", err, stdout)
	}
	if dec.More() {
		t.Fatalf("stdout carries more than one JSON value: %q", stdout)
	}
	return out
}

func findCheckCase(t *testing.T, name string) checkCase {
	t.Helper()
	for _, c := range checkCases(t) {
		if c.name == name {
			return c
		}
	}
	t.Fatalf("checkCases: no case named %q", name)
	return checkCase{}
}

// TestCheckJSON is an e2e check (not a byte-for-byte golden, since JSON
// key order is not itself part of the contract) that check --json emits
// doctor's payload shape plus `audited` (CONTRACT.md C2.3, T21, T24), and
// that the findings-present verdict still renders as the {"error":...}
// envelope on stderr with the same exit code as the text path.
func TestCheckJSON(t *testing.T) {
	wantAudited := append([]string(nil), check.AuditedClauses()...)
	sort.Strings(wantAudited)

	t.Run("clean", func(t *testing.T) {
		tc := findCheckCase(t, "probe-multicmd")
		dir := t.TempDir()
		tc.setup(t, dir)

		env, _ := envForCase(t, tc)
		stdout, stderr, exit := runBin(t, dir, env, "check", "--json", dir)
		if exit != 0 {
			t.Fatalf("exit = %d, want 0; stdout=%q stderr=%q", exit, stdout, stderr)
		}

		out := decodeOneJSONValue(t, stdout)
		if len(out.Findings) != 0 {
			t.Errorf("findings = %v, want none", out.Findings)
		}
		if !strings.Contains(stdout, `"findings":[]`) {
			t.Errorf("stdout = %q, want a literal [] for findings, never null", stdout)
		}
		if !slices.Equal(out.Audited, wantAudited) {
			t.Errorf("audited = %v, want %v", out.Audited, wantAudited)
		}
		if !cleanRunStderr.MatchString(normalizeRepo(t, stderr, dir)) {
			t.Errorf("clean --json run wrote stderr other than the §9.4 note: %q", stderr)
		}
	})

	// probe-multicmd is clean (exit 0) but fires the §9.4 note, so this
	// covers the note surviving unchanged under --json too.
	t.Run("clean with note", func(t *testing.T) {
		tc := findCheckCase(t, "probe-multicmd")
		dir := t.TempDir()
		tc.setup(t, dir)

		env, _ := envForCase(t, tc)
		stdout, stderr, exit := runBin(t, dir, env, "check", "--json", dir)
		if exit != 0 {
			t.Fatalf("exit = %d, want 0; stdout=%q stderr=%q", exit, stdout, stderr)
		}
		out := decodeOneJSONValue(t, stdout)
		if len(out.Findings) != 0 {
			t.Errorf("findings = %v, want none", out.Findings)
		}
		wantStderr := "note: multiple cmd/ entries (aaa bbb); auditing as \"aaa\"\n"
		if stderr != wantStderr {
			t.Errorf("stderr = %q, want %q", stderr, wantStderr)
		}
	})

	t.Run("findings", func(t *testing.T) {
		tc := findCheckCase(t, "corpus-duo")
		dir := t.TempDir()
		tc.setup(t, dir)

		textEnv, _ := envForCase(t, tc)
		textStdout, _, textExit := runBin(t, dir, textEnv, "check", dir)
		if textExit != 1 {
			t.Fatalf("text run: exit = %d, want 1; stdout=%q", textExit, textStdout)
		}
		var wantFindings []struct{ Code, Message string }
		for _, line := range strings.Split(strings.TrimRight(textStdout, "\n"), "\n") {
			clause, msg, ok := strings.Cut(line, ": ")
			if !ok {
				t.Fatalf("text finding line has no clause prefix: %q", line)
			}
			wantFindings = append(wantFindings, struct{ Code, Message string }{clause, msg})
		}

		jsonEnv, _ := envForCase(t, tc)
		jsonStdout, jsonStderr, jsonExit := runBin(t, dir, jsonEnv, "check", "--json", dir)
		if jsonExit != 1 {
			t.Fatalf("--json run: exit = %d, want 1; stdout=%q", jsonExit, jsonStdout)
		}

		out := decodeOneJSONValue(t, jsonStdout)
		if len(out.Findings) != len(wantFindings) {
			t.Fatalf("--json findings count = %d, want %d (the text run's line count)", len(out.Findings), len(wantFindings))
		}
		for i, f := range out.Findings {
			if f.Code != wantFindings[i].Code || f.Message != wantFindings[i].Message {
				t.Errorf("finding %d = %+v, want %+v", i, f, wantFindings[i])
			}
		}
		if !slices.Equal(out.Audited, wantAudited) {
			t.Errorf("audited = %v, want %v", out.Audited, wantAudited)
		}

		wantStderr := fmt.Sprintf(`{"error":{"code":"check.findings-present","message":"%d finding(s) for $REPO"}}`+"\n", len(wantFindings))
		if got := normalizeRepo(t, jsonStderr, dir); got != wantStderr {
			t.Errorf("stderr = %q, want %q", got, wantStderr)
		}
	})
}
