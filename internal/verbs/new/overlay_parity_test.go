package new

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// The two forge overlays hold whole-file copies (D2 in
// engineering/implementation/gitlab-forge-decisions.md), so nothing but these tests keeps the copies from drifting
// apart where they should not. They pin what the forges share, what the
// layer contract asks of every overlay, and where the GitLab copies may
// differ. They read the overlay files straight off disk.

func assetPath(parts ...string) string {
	return filepath.Join(append([]string{"..", "..", "..", "assets"}, parts...)...)
}

func readAsset(t *testing.T, parts ...string) string {
	t.Helper()
	body, err := os.ReadFile(assetPath(parts...))
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func forgeAsset(t *testing.T, forge, rel string) string {
	t.Helper()
	return readAsset(t, forgePrefix, forge, filepath.FromSlash(rel))
}

// codeLines drops blank and comment-only lines, so a region compares on what
// it does, not on comment wording that names the forge.
func codeLines(lines []string) []string {
	var out []string
	for _, l := range lines {
		trimmed := strings.TrimSpace(l)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		out = append(out, l)
	}
	return out
}

// region returns the lines from the first line that starts with start to the
// next line that starts with end: that line excluded, or included when
// inclusive. It fails the test when an anchor is missing, so a renamed anchor
// cannot make a region silently empty.
func region(t *testing.T, name string, lines []string, start, end string, inclusive bool) []string {
	t.Helper()
	from := -1
	for i, l := range lines {
		if strings.HasPrefix(l, start) {
			from = i
			break
		}
	}
	if from < 0 {
		t.Fatalf("%s: no line starts with %q", name, start)
	}
	for i := from + 1; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], end) {
			if inclusive {
				i++
			}
			return lines[from:i]
		}
	}
	t.Fatalf("%s: no line after %q starts with %q", name, start, end)
	return nil
}

// TestPublishUnstableSharedRegions pins the parts of contrib/publish-unstable
// that do not depend on the forge: the argument parsing, the change gate, the
// build and its checks, the flake render, and the commit. A fix made in one
// copy must be made in the other, and this test fails until it is. The
// forge-specific parts (the guards, the repository path, the upload or
// release creation, the rollback, the push and the prune) differ by design.
// Regions are compared as code: comments may name the forge.
func TestPublishUnstableSharedRegions(t *testing.T) {
	gh := strings.Split(forgeAsset(t, "github", "contrib/publish-unstable"), "\n")
	gl := strings.Split(forgeAsset(t, "gitlab", "contrib/publish-unstable"), "\n")

	// The one line of the render region that names the forge's install ref:
	// the path form on GitHub, the query form on GitLab.
	normalizeRef := strings.NewReplacer("'github:${REPO_PATH}/${BRANCH}'", "'<REF>'", "'git+https://${REPO_PATH}?ref=${BRANCH}'", "'<REF>'")

	regions := []struct {
		name       string
		start, end string
		inclusive  bool
		normalize  func(string) string
		minLines   int
	}{
		{"preamble and project names", "set -Eeuo pipefail", "DESCRIBE_ARGS=", true, nil, 8},
		{"arguments and tool check", "FORCE=0", "((DRY_RUN)) || command -v", false, nil, 25},
		{"source and change gate", "# --- 1. Source ---", "WORK=$(mktemp -d)", false, nil, 30},
		{"nixpkgs pin, build and sums", "NIXPKGS_REV=$(bf_nixpkgs_rev", "# --- 4.", false, nil, 15},
		{"render, flake check, dry run", "# --- 5. Render, check, build ---", "# --- 6.", false, normalizeRef.Replace, 25},
		{"cleanup trap and work dirs", "trap cleanup EXIT", `mkdir "$WORK/flake"`, true, nil, 2},
		{"commit", "COMMIT=$(bf_commit_tree", `	"Installs `, true, nil, 3},
	}
	// The clean-tree guard is forge-neutral and lives in each copy's own
	// "where this runs" block, so it is pinned by presence.
	for forge, lines := range map[string][]string{"github": gh, "gitlab": gl} {
		if !strings.Contains(strings.Join(lines, "\n"), "git status --porcelain --untracked-files=no") {
			t.Errorf("the %s publish-unstable lost its clean-tree guard (git status --porcelain --untracked-files=no)", forge)
		}
	}

	for _, r := range regions {
		t.Run(r.name, func(t *testing.T) {
			norm := func(s string) string {
				if r.normalize != nil {
					return r.normalize(s)
				}
				return s
			}
			var got [2][]string
			for i, lines := range [][]string{gh, gl} {
				for _, l := range codeLines(region(t, r.name, lines, r.start, r.end, r.inclusive)) {
					got[i] = append(got[i], norm(l))
				}
			}
			if len(got[0]) < r.minLines {
				t.Fatalf("the GitHub copy's region has %d code lines, want at least %d: an anchor moved", len(got[0]), r.minLines)
			}
			if a, b := strings.Join(got[0], "\n"), strings.Join(got[1], "\n"); a != b {
				t.Errorf("the shared region %q differs between the GitHub and GitLab publish-unstable copies:\n--- github\n%s\n--- gitlab\n%s", r.name, a, b)
			}
		})
	}
}

// TestReleaseSharedRegions pins the parts of contrib/release that do not
// depend on the forge: the --no-watch argument scan, the run lookup and its
// retry, the Ctrl-C handling, and the watch of the release run followed by
// promote-stable. The forge-specific parts (the CLI calls, the run block, the
// unstable start, the push summary) differ by design. A fix made in one copy
// must be made in the other, and this test fails until it is. Regions are
// compared as code: comments may name the forge.
func TestReleaseSharedRegions(t *testing.T) {
	gh := strings.Split(forgeAsset(t, "github", "contrib/release"), "\n")
	gl := strings.Split(forgeAsset(t, "gitlab", "contrib/release"), "\n")
	for _, lines := range []*[]string{&gh, &gl} {
		*lines = append(*lines, "# EOF")
	}
	regions := []struct {
		name       string
		start, end string
		minLines   int
	}{
		{"upstream and default-branch helpers", "# upstream_remote —", "# --- Watching the CI run (shared", 15},
		{"branch guard, tag computation and up-to-date check", "# The upstream and the default branch.", `echo "Releasing`, 60},
		{"watch helpers", "# --- Watching the CI run (shared", "# --- Watching the CI run (this forge)", 30},
		{"argument scan", "ARGS=()", `case "${1:-}" in`, 8},
		{"watch the release run, then promote", "# --- Watch the release run, then promote", "# EOF", 30},
	}
	for _, r := range regions {
		t.Run(r.name, func(t *testing.T) {
			var got [2]string
			for i, lines := range [][]string{gh, gl} {
				got[i] = strings.Join(codeLines(region(t, r.name, lines, r.start, r.end, false)), "\n")
			}
			if n := strings.Count(got[0], "\n") + 1; n < r.minLines {
				t.Fatalf("the GitHub copy's region has %d code lines, want at least %d: an anchor moved", n, r.minLines)
			}
			if got[0] != got[1] {
				t.Errorf("the shared region %q differs between the GitHub and GitLab release copies:\n--- github\n%s\n--- gitlab\n%s", r.name, got[0], got[1])
			}
			for _, forge := range []string{"gh ", "glab", "release.yml", "unstable.yml"} {
				if strings.Contains(got[0], forge) {
					t.Errorf("the shared region %q names the forge (%q); move that to the forge-specific part", r.name, forge)
				}
			}
		})
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// copyTree copies the files under src into dst, keeping each file's mode.
func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, body, info.Mode().Perm())
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestGitLabOverlayScriptsRun runs the GitLab overlay's scripts tests (the
// release driver, the installer, publish-unstable) against the GitLab overlay's
// scripts. toolsmith's own scripts/ is the GitHub overlay's copy, so
// `make check` runs those directly; nothing else would run these. The overlay
// is laid out as a tool would have it (skeleton contrib/ and scripts/, with
// the overlay's files on top, and the skeleton's flake.nix, which the
// home-module test reads) in a temporary module, and tested with go test.
func TestGitLabOverlayScriptsRun(t *testing.T) {
	if testing.Short() {
		t.Skip("runs go test on a temporary module")
	}
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go not on PATH")
	}
	root := t.TempDir()
	copyTree(t, assetPath(skeletonPrefix, "contrib"), filepath.Join(root, "contrib"))
	copyTree(t, assetPath(skeletonPrefix, "scripts"), filepath.Join(root, "scripts"))
	copyTree(t, assetPath(forgePrefix, "gitlab", "contrib"), filepath.Join(root, "contrib"))
	copyTree(t, assetPath(forgePrefix, "gitlab", "scripts"), filepath.Join(root, "scripts"))
	if err := os.WriteFile(filepath.Join(root, ".gitlab-ci.yml"), []byte(forgeAsset(t, "gitlab", ".gitlab-ci.yml")), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "flake.nix"), []byte(readAsset(t, skeletonPrefix, "flake.nix")), 0o644); err != nil {
		t.Fatal(err)
	}
	goMod := regexp.MustCompile(`(?m)^go [0-9.]+$`).FindString(readFile(t, filepath.Join("..", "..", "..", "go.mod")))
	if goMod == "" {
		t.Fatal("the repo's go.mod has no go directive")
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module gitlaboverlay\n\n"+goMod+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(goBin, "test", "-count=1", "./scripts/")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off", "GO111MODULE=on")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the GitLab overlay's scripts tests failed: %v\n%s", err, out)
	}
}

// TestInstallerDiffersOnlyInURLs pins that the two installers are one script:
// they differ in comments and in the two download_url assignments, nothing
// else. Their behavior (checksums, platform check, staging, cleanup) is what
// the shared tests of both overlays prove, and it must not fork.
func TestInstallerDiffersOnlyInURLs(t *testing.T) {
	strip := func(forge string) (rest, urls []string) {
		lines := strings.Split(forgeAsset(t, forge, "scripts/install.sh"), "\n")
		i := -1
		for n, l := range lines {
			if strings.Contains(l, "download_url=$TOOLNAME_BASE_URL") {
				i = n
				break
			}
		}
		if i < 1 || i+3 >= len(lines) ||
			strings.TrimSpace(lines[i-1]) != `if [ -n "$TOOLNAME_VERSION" ]; then` ||
			strings.TrimSpace(lines[i+1]) != "else" || strings.TrimSpace(lines[i+3]) != "fi" {
			t.Fatalf("%s installer: the download_url if/else block moved", forge)
		}
		urls = []string{lines[i], lines[i+2]}
		return codeLines(append(append([]string{}, lines[:i-1]...), lines[i+4:]...)), urls
	}
	ghRest, ghURLs := strip("github")
	glRest, glURLs := strip("gitlab")
	if a, b := strings.Join(ghRest, "\n"), strings.Join(glRest, "\n"); a != b {
		t.Errorf("the installers differ outside the URL block:\n--- github\n%s\n--- gitlab\n%s", a, b)
	}
	for forge, want := range map[string][2]string{
		"github": {"/releases/download/$TOOLNAME_VERSION", "/releases/latest/download"},
		"gitlab": {"/-/releases/$TOOLNAME_VERSION/downloads", "/-/releases/permalink/latest/downloads"},
	} {
		urls := ghURLs
		if forge == "gitlab" {
			urls = glURLs
		}
		for i, w := range want {
			if !strings.HasSuffix(strings.TrimSpace(urls[i]), "$TOOLNAME_BASE_URL"+w) {
				t.Errorf("%s installer: url line %d = %q, want it to end with %q", forge, i, urls[i], "$TOOLNAME_BASE_URL"+w)
			}
		}
	}
	// The default base URL is the module placeholder in both: `new` turns it
	// into https://<module>, so the GitLab one is the project's web URL.
	for _, forge := range []string{"github", "gitlab"} {
		if !strings.Contains(forgeAsset(t, forge, "scripts/install.sh"), "${TOOLNAME_BASE_URL:-https://"+modulePlaceholder+"}") {
			t.Errorf("%s installer: the default base URL is not https://%s", forge, modulePlaceholder)
		}
	}
	if strings.Contains(strings.ToLower(forgeAsset(t, "gitlab", "scripts/install.sh")), "github release") {
		t.Error("the GitLab installer still says GitHub release")
	}
}

// TestDocsDifferOnlyInInstallLines pins that the GitLab README.md and
// docs/install.md are the shared files with the installer URLs, the Nix refs
// and the Home Manager flake input replaced, line for line: a prose fix made in one copy must be made in the
// other, and this test fails until it is.
// githubQueryRef matches a GitHub flake ref in the query form.
var githubQueryRef = regexp.MustCompile(`github:[^'\s]*\?ref=`)

func TestDocsDifferOnlyInInstallLines(t *testing.T) {
	installer := modulePlaceholder + "/-/releases/permalink/latest/downloads/toolname-install.sh"
	for _, c := range []struct {
		rel  string
		want []string
	}{
		{"README.md", []string{installer, "'git+https://" + modulePlaceholder + "?ref=stable'"}},
		{"docs/install.md", []string{
			installer,
			"'git+https://" + modulePlaceholder + "?ref=stable'",
			"'git+https://" + modulePlaceholder + "?ref=refs/tags/bin-v1.2.3'",
			"'git+https://" + modulePlaceholder + "?ref=unstable'",
			"'git+https://" + modulePlaceholder + "?ref=refs/tags/v1.2.3'",
			`inputs.toolname.url = "git+https://` + modulePlaceholder + `?ref=stable";`,
		}},
	} {
		shared := strings.Split(readAsset(t, skeletonPrefix, c.rel), "\n")
		gitlab := strings.Split(forgeAsset(t, "gitlab", c.rel), "\n")
		if len(shared) != len(gitlab) {
			t.Errorf("%s has %d lines in the shared copy and %d in the GitLab one", c.rel, len(shared), len(gitlab))
			continue
		}
		for i := range shared {
			if shared[i] == gitlab[i] {
				continue
			}
			if !strings.HasPrefix(gitlab[i], "curl -fsSL https://") && !strings.HasPrefix(gitlab[i], "nix profile add ") &&
				!strings.HasPrefix(gitlab[i], "inputs.toolname.url = ") {
				t.Errorf("%s line %d differs outside an install command:\n  shared: %s\n  GitLab: %s", c.rel, i+1, shared[i], gitlab[i])
			}
		}
		// The GitHub refs take one form on every track, the path form
		// github:<owner>/<tool>/<ref> (release-and-hygiene.md, "Unstable
		// track").
		if m := githubQueryRef.FindString(strings.Join(shared, "\n")); m != "" {
			t.Errorf("the shared %s has the query form %q; use github:<owner>/<tool>/<ref>", c.rel, m)
		}
		body := strings.Join(gitlab, "\n")
		// A ref with .git names the profile entry after the whole URL, so
		// nix profile upgrade <tool> matches nothing (release-and-hygiene.md,
		// "Nix install refs").
		for _, bad := range []string{"OWNER", "github:", "/releases/latest/download", ".git?", ".git'"} {
			if strings.Contains(body, bad) {
				t.Errorf("the GitLab %s still has %q", c.rel, bad)
			}
		}
		for _, want := range c.want {
			if !strings.Contains(body, want) {
				t.Errorf("the GitLab %s lacks %q", c.rel, want)
			}
		}
	}
}

// TestForgeOverlaysSupplyTheLayerContract pins what the shared skeleton
// expects of every overlay: the paths its Makefile's SHELLCHECK_FILES names,
// and the writeExecutable helper that the shared binary_flake_test.go calls
// from the overlay's release_install_test.go.
func TestForgeOverlaysSupplyTheLayerContract(t *testing.T) {
	makefile := readAsset(t, skeletonPrefix, "Makefile")
	m := regexp.MustCompile(`(?m)^SHELLCHECK_FILES := (.*)$`).FindStringSubmatch(makefile)
	if m == nil {
		t.Fatal("the shared Makefile has no SHELLCHECK_FILES")
	}
	shared := func(rel string) bool {
		_, err := os.Stat(assetPath(skeletonPrefix, filepath.FromSlash(rel)))
		return err == nil
	}
	for _, forge := range knownForges {
		t.Run(forge, func(t *testing.T) {
			overlay := func(rel string) bool {
				_, err := os.Stat(assetPath(forgePrefix, forge, filepath.FromSlash(rel)))
				return err == nil
			}
			for _, rel := range strings.Fields(m[1]) {
				if !shared(rel) && !overlay(rel) {
					t.Errorf("SHELLCHECK_FILES names %s, which neither the shared skeleton nor the %s overlay has", rel, forge)
				}
			}
			for _, rel := range []string{"contrib/publish-unstable", "contrib/release", "scripts/install.sh", "scripts/release_install_test.go", "scripts/publish_unstable_test.go"} {
				if !overlay(rel) {
					t.Errorf("the %s overlay lacks %s", forge, rel)
				}
			}
			if !strings.Contains(forgeAsset(t, forge, "scripts/release_install_test.go"), "\nfunc writeExecutable(t *testing.T,") {
				t.Errorf("the %s overlay's scripts/release_install_test.go does not define writeExecutable, which the shared binary_flake_test.go calls", forge)
			}
		})
	}
}

// renderForge renders forge's tree for a module on a self-hosted host, with a
// hyphenated name and a subgroup, the shapes the placeholders have to survive.
func renderForge(t *testing.T, forge string) map[string]string {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	skel, err := skeletonTree(forge)
	if err != nil {
		t.Fatal(err)
	}
	files, err := renderTree(params{name: "acme-tool", module: "gitlab.example.com/grp/sub/acme-tool", goName: "acmetool", upperName: "ACME_TOOL"}, skel)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, f := range files {
		out[f.rel] = string(f.data)
	}
	return out
}

// TestGitLabOverlayRendersForSelfHostedModule pins that every placeholder in
// the GitLab overlay is replaced for a GitLab module with a subgroup, and
// that the installer, README and install guide point at that module's web
// URL.
func TestGitLabOverlayRendersForSelfHostedModule(t *testing.T) {
	files := renderForge(t, "gitlab")
	for rel, body := range files {
		for _, left := range []string{"toolname", "TOOLNAME", "procrastivity/acme"} {
			// README's link to the toolsmith repo itself is not a placeholder.
			if strings.Contains(strings.ReplaceAll(body, "github.com/procrastivity/toolsmith", ""), left) {
				t.Errorf("%s still has %q after rendering", rel, left)
			}
		}
	}
	for _, rel := range []string{".gitlab-ci.yml", "contrib/release", "contrib/publish-unstable", "scripts/install.sh"} {
		if _, ok := files[rel]; !ok {
			t.Errorf("the GitLab tree lacks %s", rel)
		}
	}
	for rel := range files {
		if strings.HasPrefix(rel, ".github/") {
			t.Errorf("the GitLab tree has %s", rel)
		}
	}
	install := files["scripts/install.sh"]
	for _, want := range []string{
		"${ACME_TOOL_BASE_URL:-https://gitlab.example.com/grp/sub/acme-tool}",
		"latest GitLab release of grp/sub/acme-tool",
		"$ACME_TOOL_BASE_URL/-/releases/permalink/latest/downloads",
	} {
		if !strings.Contains(install, want) {
			t.Errorf("rendered installer lacks %q", want)
		}
	}
	curl := "curl -fsSL https://gitlab.example.com/grp/sub/acme-tool/-/releases/permalink/latest/downloads/acme-tool-install.sh | sh"
	for _, want := range []string{curl, "nix profile add 'git+https://gitlab.example.com/grp/sub/acme-tool?ref=stable'"} {
		if !strings.Contains(files["README.md"], want) {
			t.Errorf("rendered README lacks %q", want)
		}
	}
	guide := files["docs/install.md"]
	for _, want := range []string{
		curl,
		"nix profile add 'git+https://gitlab.example.com/grp/sub/acme-tool?ref=stable'",
		"'git+https://gitlab.example.com/grp/sub/acme-tool?ref=unstable'",
		"ACME_TOOL_VERSION=v1.2.3",
	} {
		if !strings.Contains(guide, want) {
			t.Errorf("rendered docs/install.md lacks %q", want)
		}
	}
}

// TestGitLabPipelineMeetsTheV18Audits checks the rendered .gitlab-ci.yml
// against what the v1.8 contract asks of it (C1.1, C6.4, C6.5) in the same
// terms the Stage 5 `check` audits use: CGO_ENABLED=0 is set, every make is
// framed by `nix develop … --command`, every image is digest-pinned, the
// publish jobs run only in a release-tag pipeline (the unstable job is the
// exception), and the assets are named, not globbed.
func TestGitLabPipelineMeetsTheV18Audits(t *testing.T) {
	ci := renderForge(t, "gitlab")[".gitlab-ci.yml"]

	if !regexp.MustCompile(`(?m)^\s+CGO_ENABLED: "0"$`).MatchString(ci) {
		t.Error("CGO_ENABLED is not set to 0 (C1.1)")
	}
	framed := regexp.MustCompile(`nix develop( --profile \S+)? --command `)
	for _, l := range strings.Split(ci, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "#") {
			continue
		}
		if regexp.MustCompile(`\bmake\b`).MatchString(l) && !framed.MatchString(l) {
			t.Errorf("make runs outside nix develop … --command: %s", l)
		}
		if strings.Contains(l, "image:") && !regexp.MustCompile(`image: \S+@sha256:[0-9a-f]{64}\s*$`).MatchString(l) {
			t.Errorf("image is not pinned by digest: %s", l)
		}
	}

	var doc map[string]yaml.Node
	if err := yaml.Unmarshal([]byte(ci), &doc); err != nil {
		t.Fatal(err)
	}
	type job struct {
		Rules []struct {
			If string `yaml:"if"`
		} `yaml:"rules"`
		Script []string `yaml:"script"`
	}
	const tagRule = `$CI_COMMIT_TAG =~ /^v\d+\.\d+\.\d+$/`
	for _, name := range []string{"upload", "release", "unstable-after-release"} {
		node, ok := doc[name]
		if !ok {
			t.Fatalf("no %s job", name)
		}
		var j job
		if err := node.Decode(&j); err != nil {
			t.Fatal(err)
		}
		if len(j.Rules) != 1 || j.Rules[0].If != tagRule {
			t.Errorf("%s job rules = %+v, want only the release-tag rule", name, j.Rules)
		}
	}
	for name, node := range doc {
		var j job
		if node.Kind != yaml.MappingNode || strings.HasPrefix(name, ".") || name == "workflow" || name == "variables" {
			continue
		}
		if err := node.Decode(&j); err != nil {
			t.Fatal(err)
		}
		if name == "upload" || name == "release" || name == "unstable" {
			continue
		}
		for _, s := range j.Script {
			if strings.Contains(s, "--upload-file") || strings.Contains(s, "release-cli") || strings.Contains(s, "publish-unstable") {
				t.Errorf("job %s publishes outside a release-tag pipeline: %s", name, s)
			}
		}
	}
	// C6.4: assets named explicitly, never globbed.
	for _, glob := range []string{"dist/*", "toolname-*", "acme-tool-*"} {
		if strings.Contains(ci, glob) {
			t.Errorf("the pipeline globs its assets: %s", glob)
		}
	}
}
