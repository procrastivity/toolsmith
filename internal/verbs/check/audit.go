package check

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	toolsmith "github.com/procrastivity/toolsmith"
	toolmanifest "github.com/procrastivity/toolsmith/internal/manifest"
	"gopkg.in/yaml.v3"
)

// Finding is one reported condition: a clause tag ("C1.1", "C3.4", ...)
// and its human-readable message. Audit appends these in exactly the
// order contrib/check-contract's find_it calls fire (port spec §3.1,
// §4.1) — never sorted, never grouped by clause.
type Finding struct {
	Clause  string
	Message string
}

// Audit runs every mechanical check from CONTRACT.md against repo (an
// absolute path) and returns its findings in exactly the source order
// contrib/check-contract emits them (port spec §4.1), plus any
// stderr-only notes (port spec §5.1) — today, only the
// multiple-cmd/-entries note (§4.1 step 1) can fire.
//
// Like the oracle, Audit never hard-fails on a missing or unreadable
// file, an absent go/git binary, or a failing subprocess — every one of
// those input shapes folds into a Finding (or, for the git-gated check,
// silently into no finding at all), exactly as contrib/check-contract's
// `set -e`-exempted `grep ... || find_it ...` pattern does. There is
// nothing left for Audit itself to report as a Go error.
func Audit(repo string) (findings []Finding, notes []string) {
	a := &auditor{repo: repo}

	tool := a.toolName()    // §4.1 step 1
	a.cgoEnabled()          // §4.1 step 2, extended to CI by step-37 (CONTRACT.md C1.1)
	a.flakeAndEnvrc()       // §4.1 step 3
	a.forbidigo()           // §4.1 step 4
	a.manifestVerb(tool)    // §4.1 step 5
	a.tagNamespace()        // §4.1 step 6, §9.6
	a.changelogTracked()    // §4.1 step 7
	a.workflows()           // §4.1 step 8, §7
	a.conventionalCommits() // §4.1 step 9
	a.golangciSchema()      // §4.1 step 10
	a.readme()              // §4.1 step 11

	return a.findings, a.notes
}

// auditor accumulates findings and stderr notes across one audit pass —
// the Go equivalent of the oracle's mutable `findings` counter (port spec
// §3.1) plus the two lines it writes straight to stderr mid-script.
type auditor struct {
	repo     string
	findings []Finding
	notes    []string

	gitlabParsed bool
	gitlabNode   *yaml.Node
}

func (a *auditor) find(clause, message string) {
	a.findings = append(a.findings, Finding{Clause: clause, Message: message})
}

func (a *auditor) note(message string) {
	a.notes = append(a.notes, message)
}

// isFile mirrors contrib/check-contract's has_file: `[[ -f "$repo/$1" ]]`.
// Any stat failure — not found, permission denied, a parent that isn't a
// directory — reads as false, exactly like the bash test does.
func (a *auditor) isFile(rel string) bool {
	info, err := os.Stat(filepath.Join(a.repo, rel))
	return err == nil && info.Mode().IsRegular()
}

func (a *auditor) isDir(rel string) bool {
	info, err := os.Stat(filepath.Join(a.repo, rel))
	return err == nil && info.IsDir()
}

// read returns rel's contents, or nil if it can't be read. A nil slice
// contains no fixed string and matches no regexp, so a file that passed
// isFile a moment ago but became unreadable before this read (or simply
// can't be read for any other reason) falls through to the same
// "pattern not found" finding a failing `grep` would produce under the
// oracle's `grep ... || find_it ...` idiom — not a Go error.
func (a *auditor) read(rel string) []byte {
	data, err := os.ReadFile(filepath.Join(a.repo, rel))
	if err != nil {
		return nil
	}
	return data
}

// toolName reproduces the oracle's tool-name discovery (port spec §4.1
// step 1). Exactly one cmd/ entry names the tool silently; two or more
// picks the alphabetically first (after sort) and notes the rest to
// stderr; zero (cmd/ missing, or present but empty — indistinguishable)
// leaves the tool name empty and raises C1.2.
func (a *auditor) toolName() string {
	var cmds []string
	if a.isDir("cmd") {
		if entries, err := os.ReadDir(filepath.Join(a.repo, "cmd")); err == nil {
			for _, e := range entries {
				if e.IsDir() {
					cmds = append(cmds, e.Name())
				}
			}
		}
		// port spec §7: sort.Strings is a byte-wise sort. It agrees with
		// the oracle's locale-dependent `find ... | sort` for every name
		// the corpus and contrib/new-tool.sh produce
		// (^[a-z][a-z0-9]*$), but check-contract places no format
		// constraint on cmd/ subdirectory names in the repo under audit
		// — a non-ASCII cmd/ entry could sort differently under a
		// non-C locale. Unexercised by the corpus (port spec §7, §10).
		sort.Strings(cmds)
	}

	var tool string
	switch len(cmds) {
	case 0:
		// tool stays "" — cmd/ missing and cmd/ present-but-empty are
		// indistinguishable in the output, exactly like the oracle.
	case 1:
		tool = cmds[0]
	default:
		tool = cmds[0]
		a.note(fmt.Sprintf("note: multiple cmd/ entries (%s); auditing as \"%s\"", strings.Join(cmds, " "), tool))
	}
	if tool == "" {
		a.find("C1.2", "no cmd/<tool> main package found")
	}
	return tool
}

// cgoFlakePattern is the oracle's C1.1 flake pattern
// `CGO_ENABLED *= *0|env\.CGO_ENABLED *= *0` (port spec §4.1 step 2).
var cgoFlakePattern = regexp.MustCompile(`CGO_ENABLED *= *0|env\.CGO_ENABLED *= *0`)

// ciCGOPattern is step-37's C1.1 CI pattern. It accepts either a shell
// assignment (`CGO_ENABLED=0`, the form a `run:` step uses) or a YAML env
// mapping (`CGO_ENABLED: 0`, unquoted or quoted with either quote style,
// the form a job- or step-level `env:` block uses) — both are legitimate
// ways to set the variable in a GitHub Actions workflow, and a
// fixed-string test would misreport the YAML form as non-conformant
// (port spec §1: never misreport conformance). The trailing \b rejects
// CGO_ENABLED=01 while still matching before a CRLF line's \r.
var ciCGOPattern = regexp.MustCompile(`CGO_ENABLED(=|: *)["']?0\b`)

// cgoEnabled reproduces the oracle's C1.1 Makefile/flake.nix checks (port
// spec §4.1 step 2), then extends them to CI (step-37, CONTRACT.md C1.1's
// widened marker). "CI" means .github/workflows/ci.yml or .gitlab-ci.yml
// (T42): C6.5 names
// ci.yml as CI and says CI never publishes, while release.yml is the
// release workflow (C6.4) and builds through `make cross-compile`, which
// the Makefile sub-check above already covers.
//
// Three independent sub-checks, in this order so the pre-existing finding
// order is preserved: Makefile (missing file is its own finding; present
// but lacking the string is a different one); flake.nix, only if it
// exists (a missing flake.nix produces no C1.1 finding at all here —
// that gap is covered, under a different clause label, by flakeAndEnvrc
// below); ci.yml, only if it exists — a missing ci.yml produces no C1.1
// finding either, since workflows below already reports "C6.5: no
// .github/workflows/ci.yml". A missing file is reported once, under the
// clause that owns its existence.
func (a *auditor) cgoEnabled() {
	if a.isFile("Makefile") {
		if !bytes.Contains(a.read("Makefile"), []byte("CGO_ENABLED=0")) {
			a.find("C1.1", "Makefile does not set CGO_ENABLED=0")
		}
	} else {
		a.find("C1.1", "no Makefile")
	}
	if a.isFile("flake.nix") {
		if !cgoFlakePattern.Match(a.read("flake.nix")) {
			a.find("C1.1", "flake.nix does not set CGO_ENABLED = 0")
		}
	}
	ciPath := filepath.Join(".github", "workflows", "ci.yml")
	if a.isFile(ciPath) {
		if !ciCGOPattern.Match(a.read(ciPath)) {
			a.find("C1.1", "ci.yml does not set CGO_ENABLED=0")
		}
	}
	// GitLab (T42): the same rule, the same pattern, over the one file
	// that holds the whole pipeline. A tree with both forges gets both
	// audits (D4).
	if a.auditsGitLab() {
		doc := a.gitlabDoc()
		if !ciCGOPattern.Match(a.read(gitlabCI)) && (doc == nil || !gitlabSetsCGO(doc)) {
			a.find("C1.1", ".gitlab-ci.yml does not set CGO_ENABLED=0")
		}
	}
}

// gitlabCI is the GitLab pipeline file (T42: CI and the release
// pipeline in one file).
const gitlabCI = ".gitlab-ci.yml"

// auditsGitHub and auditsGitLab implement forge detection (D4, parity
// divergence D10): audit each forge whose files exist. GitLab alone is
// audited only when .github/workflows/ is absent and .gitlab-ci.yml is
// present. A tree with neither falls through to the GitHub audit, so its
// findings and wording stay what they were before GitLab support.
func (a *auditor) auditsGitHub() bool {
	return a.isDir(filepath.Join(".github", "workflows")) || !a.isFile(gitlabCI)
}

func (a *auditor) auditsGitLab() bool {
	return a.isFile(gitlabCI)
}

// flakeAndEnvrc reproduces the oracle's C1.6 checks (port spec §4.1
// step 3). flake.nix's existence is checked again here, this time with
// an else — "no flake.nix" is a C1.6 finding, not C1.1. The
// postInstall/share/ sub-check only runs when both flake.nix and an
// assets/ dir exist.
func (a *auditor) flakeAndEnvrc() {
	hasFlake := a.isFile("flake.nix")
	if !hasFlake {
		a.find("C1.6", "no flake.nix")
	}
	if a.isFile(".envrc") {
		if !bytes.Contains(a.read(".envrc"), []byte("use flake")) {
			a.find("C1.6", ".envrc does not 'use flake'")
		}
	} else {
		a.find("C1.6", "no .envrc")
	}
	if hasFlake && a.isDir("assets") {
		if !bytes.Contains(a.read("flake.nix"), []byte("share/")) {
			a.find("C1.6", "flake.nix postInstall does not install assets into $out/share")
		}
	}
}

// forbidigo reproduces the oracle's C2.1 checks (port spec §4.1 step 4).
func (a *auditor) forbidigo() {
	if !a.isFile(".golangci.yml") {
		a.find("C2.1", "no .golangci.yml")
		return
	}
	data := a.read(".golangci.yml")
	if !bytes.Contains(data, []byte("forbidigo")) {
		a.find("C2.1", ".golangci.yml does not enable forbidigo")
	}
	// port spec §7: `grep -qF 'fmt\.Print'` is a fixed-string match for
	// the ten literal bytes f-m-t-\-.-P-r-i-n-t, backslash included. It
	// works only because forbidigo's own ban patterns are written as
	// regex source inside YAML strings (e.g. 'fmt\.Print('), so that
	// exact byte sequence genuinely appears; a differently-spelled ban
	// on the same function would trip a false C2.1 finding here despite
	// correctly banning fmt.Print* (this is an accident with a
	// consumer, not a spec — reproduced as measured).
	if !bytes.Contains(data, []byte(`fmt\.Print`)) {
		a.find("C2.1", ".golangci.yml forbidigo does not ban fmt.Print*")
	}
}

// manifestVerb reproduces the oracle's C3.1/C3.4/C3.6 checks (port spec
// §4.1 step 5). Guarded on a non-empty tool name, `go` on PATH, and
// go.mod present; any failure of that guard, or a non-zero exit from the
// manifest run itself, collapses to the single C3.1 finding the oracle
// can't further distinguish (port spec §4.1 step 1, §6). On a successful
// run, checkManifestDoc applies the C3.1/C3.4/C3.6 field checks (§9.1).
func (a *auditor) manifestVerb(tool string) {
	if tool == "" || !goAvailable() || !a.isFile("go.mod") {
		a.find("C3.1", "cannot run the manifest verb (need go, go.mod, and cmd/<tool>)")
		return
	}
	out, err := runManifestJSON(a.repo, tool)
	if err != nil {
		a.find("C3.1", fmt.Sprintf("`%s manifest --json` failed or is not implemented", tool))
		return
	}
	a.findings = append(a.findings, checkManifestDoc(out)...)
	a.findings = append(a.findings, checkShapeDocuments(a.repo, out)...)
}

const (
	groupPrefix = "plumbing toolsmith "
	shapePrefix = "plumbing toolsmith shape "
	assetVerb   = "plumbing toolsmith asset"
)

// checkShapeDocuments audits C8.4 and C8.6: for a repo that has
// assets/flows/, every flow <x> (assets/flows/<x>.md) needs its document
// verb. The manifest lists leaf verbs only, never group commands, so a
// grouped tool shows `plumbing toolsmith shape <x>` per shape. A tool is
// grouped when any verb sits under `plumbing toolsmith`; otherwise it is
// flat and needs `plumbing <x>`. A repo without assets/flows/ gets no
// finding whether assets/flows/ is absent or unreadable, and an unparsable
// manifest is already reported by checkManifestDoc. The manifest lists
// leaves only, so a group `plumbing <x>` that has children is not a
// document verb.
func checkShapeDocuments(repo string, raw []byte) []Finding {
	var m toolmanifest.Manifest
	if json.Unmarshal(raw, &m) != nil {
		return nil
	}
	entries, err := os.ReadDir(filepath.Join(repo, "assets", "flows"))
	if err != nil {
		return nil
	}
	var flows []string
	for _, e := range entries {
		if name, ok := strings.CutSuffix(e.Name(), ".md"); ok && !e.IsDir() {
			flows = append(flows, name)
		}
	}
	sort.Strings(flows)

	verbs := map[string]bool{}
	grouped := false
	for _, v := range m.Verbs {
		verbs[v.Name] = true
		if strings.HasPrefix(v.Name, groupPrefix) {
			grouped = true
		}
	}

	var findings []Finding
	if !grouped {
		for _, x := range flows {
			if !verbs["plumbing "+x] {
				findings = append(findings, Finding{"C8.4", fmt.Sprintf("flow assets/flows/%s.md has no document verb `plumbing %s`", x, x)})
			}
		}
		return findings
	}

	isFlow := map[string]bool{}
	for _, x := range flows {
		isFlow[x] = true
		if !verbs[shapePrefix+x] {
			findings = append(findings, Finding{"C8.6", fmt.Sprintf("flow assets/flows/%s.md has no document verb `plumbing toolsmith shape %s`", x, x)})
		}
	}
	if !verbs[assetVerb] {
		findings = append(findings, Finding{"C8.6", "the grouped layout has no asset verb `plumbing toolsmith asset`"})
	}
	var names []string
	for _, v := range m.Verbs {
		names = append(names, v.Name)
	}
	sort.Strings(names)
	for _, n := range names {
		switch {
		case strings.HasPrefix(n, shapePrefix):
			if x := strings.TrimPrefix(n, shapePrefix); !isFlow[x] {
				findings = append(findings, Finding{"C8.6", fmt.Sprintf("verb `%s` has no flow assets/flows/%s.md", n, x)})
			}
		case n == assetVerb:
		case n == "plumbing toolsmith shape":
			findings = append(findings, Finding{"C8.6", "verb `plumbing toolsmith shape` takes the shape as an argument; each shape needs its own document verb `plumbing toolsmith shape <x>`"})
		case strings.HasPrefix(n, groupPrefix):
			findings = append(findings, Finding{"C8.6", fmt.Sprintf("verb `%s` is not a member of the reserved `plumbing toolsmith` group (shape, asset)", n)})
		}
	}
	return findings
}

func goAvailable() bool {
	_, err := exec.LookPath("go")
	return err == nil
}

// runManifestJSON runs `go run ./cmd/<tool> manifest --json` with the
// audited repo as the working directory and CGO_ENABLED=0 forced in the
// environment (port spec §6), discarding the
// child's stderr exactly as the oracle's `2>/dev/null` does — a crash, a
// compile failure, and "go isn't on PATH but go.mod exists" all surface
// identically to the caller as a non-nil error.
func runManifestJSON(repo, tool string) ([]byte, error) {
	cmd := exec.Command("go", "run", "./cmd/"+tool, "manifest", "--json")
	cmd.Dir = repo

	env := make([]string, 0, len(os.Environ())+1)
	for _, e := range os.Environ() {
		if strings.HasPrefix(e, "CGO_ENABLED=") {
			continue
		}
		env = append(env, e)
	}
	cmd.Env = append(env, "CGO_ENABLED=0")

	return cmd.Output()
}

// checkManifestDoc applies the C3.1/C3.4/C3.6 field checks to a
// `manifest --json` document's raw bytes.
//
// port spec §9.1: parse, don't grep. The oracle greps the raw bytes for
// `"manifest_digest":"sha256:` and `"contract":"toolsmith/` — both
// patterns assume compact JSON with no space after the colon, so a
// pretty-printed manifest trips a false finding even when the fields are
// present and correct. This instead parses into internal/manifest.Manifest
// and checks the fields' values directly, so formatting cannot produce a
// false finding: SchemaVersion's zero value is indistinguishable from
// "absent" (the field carries no omitempty and every real schema starts
// at 1, so zero is exactly the "carries no schemaVersion" case), and the
// digest/contract checks require the same "sha256:" / "toolsmith/"
// prefixes the oracle's grep patterns required. A document that isn't
// valid JSON at all reports all three findings, since none of the three
// fields can be verified.
func checkManifestDoc(raw []byte) []Finding {
	var findings []Finding
	var m toolmanifest.Manifest
	parseErr := json.Unmarshal(raw, &m)

	if parseErr != nil || m.SchemaVersion == 0 {
		findings = append(findings, Finding{"C3.1", "manifest --json carries no schemaVersion"})
	}
	if parseErr != nil || !strings.HasPrefix(m.ManifestDigest, "sha256:") {
		findings = append(findings, Finding{"C3.4", "manifest --json carries no manifest_digest"})
	}
	if parseErr != nil || !strings.HasPrefix(m.Contract, "toolsmith/") {
		findings = append(findings, Finding{"C3.6", "manifest --json declares no toolsmith contract version"})
	}

	findings = append(findings, checkReconciliationMinor(raw, parseErr, m)...)
	return findings
}

type contractHistoryEntry struct {
	Minor   int
	Clauses string
}

var contractHistoryPattern = regexp.MustCompile(`(?m)^\|\s*v1\.(\d+)\s*\|\s*([^|]+)\|`)

func contractHistory() ([]contractHistoryEntry, error) {
	matches := contractHistoryPattern.FindAllSubmatch(toolsmith.Contract(), -1)
	entries := make([]contractHistoryEntry, 0, len(matches))
	for _, match := range matches {
		minor, err := strconv.Atoi(string(match[1]))
		if err != nil {
			return nil, fmt.Errorf("invalid contract history minor %q", match[1])
		}
		entries = append(entries, contractHistoryEntry{Minor: minor, Clauses: strings.TrimSpace(string(match[2]))})
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("contract history is empty")
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Minor < entries[j].Minor })
	return entries, nil
}

func checkReconciliationMinor(raw []byte, parseErr error, m toolmanifest.Manifest) []Finding {
	const invalid = "manifest --json carries an invalid contractReconciledMinor"
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return []Finding{reconciliationFinding(invalid)}
	}
	_, ok := fields["contractReconciledMinor"]
	if !ok {
		return []Finding{reconciliationFinding("manifest --json carries no contractReconciledMinor")}
	}
	if parseErr != nil {
		return []Finding{reconciliationFinding(invalid)}
	}
	if m.ContractReconciledMinor <= 0 {
		return []Finding{reconciliationFinding(invalid)}
	}

	history, err := contractHistory()
	if err != nil {
		return []Finding{reconciliationFinding("cannot derive the current contract minor: " + err.Error())}
	}
	current := history[len(history)-1].Minor
	if m.ContractReconciledMinor > current {
		return []Finding{reconciliationFinding(fmt.Sprintf("manifest --json records future contractReconciledMinor %d; current minor is %d", m.ContractReconciledMinor, current))}
	}
	if m.ContractReconciledMinor == current {
		return nil
	}

	var later []string
	for _, entry := range history {
		if entry.Minor > m.ContractReconciledMinor {
			later = append(later, fmt.Sprintf("v1.%d (%s)", entry.Minor, entry.Clauses))
		}
	}
	return []Finding{reconciliationFinding(fmt.Sprintf("manifest --json reconciliation is stale at v1.%d; current minor is v1.%d; later additions: %s; review manually with `toolsmith doc playbook/reconcile.md`", m.ContractReconciledMinor, current, strings.Join(later, "; ")))}
}

func reconciliationFinding(message string) Finding {
	return Finding{Clause: "C3.10", Message: message}
}

// cliffTagPattern matches the C6.2 tag_pattern line. The oracle accepted
// only `tag_pattern *= *"v\[0-9\]\*"` (port spec §4.1 step 6; a BRE where
// every metacharacter around the literal "[0-9]*" is escaped to match it
// literally; only the surrounding " *" runs of spaces are genuinely
// variable-width). This port deliberately accepts three spellings
// (parity-divergences.md D9):
//
//   - the legacy literal "v[0-9]*";
//   - the anchored ^v[0-9]+\.[0-9]+\.[0-9]+$ as a TOML basic string
//     (double backslashes);
//   - the same pattern as a TOML literal string (single backslashes).
//
// The legacy pattern is unanchored, so it also matches the bin-vX.Y.Z
// tags the release kit writes, and git-cliff then spans several releases
// in one set of notes. The anchored form keeps those tags out.
var cliffTagPattern = regexp.MustCompile(
	`tag_pattern *= *(?:"v\[0-9\]\*"` +
		`|"\^v\[0-9\]\+\\\\\.\[0-9\]\+\\\\\.\[0-9\]\+\$"` +
		`|'\^v\[0-9\]\+\\\.\[0-9\]\+\\\.\[0-9\]\+\$')`)

// cliffLegacyPattern is the one spelling cliffTagPattern accepts only
// while the repo has no bin-v* tags (T42, D9 as amended).
var cliffLegacyPattern = regexp.MustCompile(`(?m)^[ \t]*tag_pattern *= *"v\[0-9\]\*"`)

// cliffLegacyFinding is the C6.2 message for the legacy pattern when the
// repo has bin-v* tags. The pattern is a regex, so it matches inside
// bin-v0.1.3 and git-cliff spans every earlier release in one set of
// notes (the bin-v release-notes bug, step-38).
const cliffLegacyFinding = `cliff.toml tag_pattern "v[0-9]*" also matches this repo's bin-v tags, so release notes span every earlier release; use the anchored ^v[0-9]+\.[0-9]+\.[0-9]+$`

// cliffPatternFinding is the C6.2 message for a rejected tag_pattern.
const cliffPatternFinding = `cliff.toml tag_pattern is neither "v[0-9]*" nor the anchored ^v[0-9]+\.[0-9]+\.[0-9]+$`

// describeFinding is the C6.2 message for a Makefile with neither accepted
// describe form.
const describeFinding = "Makefile git describe lacks --match 'v[0-9]*' (or the pair --match 'v[0-9]*.[0-9]*.[0-9]*' --exclude 'v*[!0-9.]*')"

// describeStrictMatch and describeStrictExclude are the stricter pair from the GitLab kit's source tool
// (parity-divergences.md D11, T42). The glob alone is not enough: it still
// matches v1.2.3-rc1, so the pair is accepted only together.
const (
	describeLegacyMatch   = `--match 'v[0-9]*'`
	describeStrictMatch   = `--match 'v[0-9]*.[0-9]*.[0-9]*'`
	describeStrictExclude = `--exclude 'v*[!0-9.]*'`
)

// describeNamespaceOK reports whether the Makefile carries one of the two
// accepted describe forms: the legacy `--match 'v[0-9]*'`, or the strict
// --match glob together with its --exclude, in either order. The check is a
// substring test on the whole file, as the legacy one always was; it does not
// parse the git describe line. --always beside either form is accepted: it
// changes only what an untagged repo stamps (a bare sha rather than dev),
// not which tags are in the namespace, and C6.2 guards the namespace.
func describeNamespaceOK(makefile []byte) bool {
	if bytes.Contains(makefile, []byte(describeLegacyMatch)) {
		return true
	}
	return bytes.Contains(makefile, []byte(describeStrictMatch)) &&
		bytes.Contains(makefile, []byte(describeStrictExclude))
}

// tagNamespace checks C6.2's git-describe/cliff.toml tag-pattern
// agreement. Each file is audited independently when present: a Makefile
// lacking both accepted describe forms (D11), or a cliff.toml whose tag_pattern is neither
// `"v[0-9]*"` nor the anchored form, each reports its own C6.2 finding, Makefile first. A
// missing Makefile reports nothing here: cgoEnabled above already owns
// "no Makefile" under C1.1, and a missing file is reported once, under
// the clause that owns its existence. A missing cliff.toml has no other
// owner, so it is what this function reports under C6.2 — there is no
// tag_pattern for --match to agree with.
//
// Until step-18 (toolsmith-binary Stage 8), this guarded the whole
// comparison on Makefile AND cliff.toml both being present, so a
// Makefile-only repo reported the condition under the wrong label (C6.3)
// and a cliff.toml-only repo reported nothing at all — an oracle defect
// reproduced for the parity window (port spec §9.6; parity-divergences.md
// R1). Cutover retired the gate that required carrying it, so step-18
// corrected the label and closed the hole; the probe-c62-no-cliff and
// probe-c62-no-makefile goldens (golden_test.go) pin the corrected shape.
func (a *auditor) tagNamespace() {
	if a.isFile("Makefile") {
		if !describeNamespaceOK(a.read("Makefile")) {
			a.find("C6.2", describeFinding)
		}
	}
	if !a.isFile("cliff.toml") {
		a.find("C6.2", "no cliff.toml (no tag_pattern for git describe --match to agree with)")
		return
	}
	cliff := a.read("cliff.toml")
	switch {
	case !cliffTagPattern.Match(cliff):
		a.find("C6.2", cliffPatternFinding)
	case cliffLegacyPattern.Match(cliff) && a.hasBinTags():
		a.find("C6.2", cliffLegacyFinding)
	}
}

// hasBinTags reports whether the audited directory's git repo has any
// bin-v* tag (T39's promote-stable tags). Not a git repo, no git binary,
// or no tags all read as false: the D9 tolerance then holds, and no
// finding or error comes out of it.
func (a *auditor) hasBinTags() bool {
	out, err := exec.Command("git", "-C", a.repo, "tag", "--list", "bin-v*").Output()
	return err == nil && len(bytes.TrimSpace(out)) > 0
}

// changelogTracked reproduces the oracle's C6.3 CHANGELOG.md check (port
// spec §4.1 step 7). It only runs inside a git working tree; a non-git
// directory skips it silently,
// exactly like `git -C "$repo" rev-parse --git-dir` gates the oracle's
// version. A missing git binary, or any other failure of either
// subprocess, is folded into "skip silently" the same way — the oracle
// has no other fallback for it either.
func (a *auditor) changelogTracked() {
	if err := exec.Command("git", "-C", a.repo, "rev-parse", "--git-dir").Run(); err != nil {
		return
	}
	out, err := exec.Command("git", "-C", a.repo, "ls-files", "CHANGELOG.md").Output()
	if err != nil {
		return
	}
	if len(bytes.TrimSpace(out)) > 0 {
		a.find("C6.3", "CHANGELOG.md is tracked; the contract generates it per release instead")
	}
}

// usesLinePattern is the oracle's C6.5 uses-line filter
// `^\s*-? *uses:` (port spec §4.1 step 8): leading whitespace, an
// optional single dash, more spaces, then the literal "uses:"
// immediately. A '#' anywhere in that prefix (a commented-out uses:
// line) breaks the match, so that line is never seen at all — neither
// flagged nor exempted, just never reached (port spec §7).
var usesLinePattern = regexp.MustCompile(`^\s*-? *uses:`)

// shaPattern is the 40-hex-character full-SHA test each stripped ref is
// checked against (port spec §4.1 step 8).
var shaPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)

// workflows audits each forge whose files exist (D4, parity divergence
// D10).
func (a *auditor) workflows() {
	if a.auditsGitHub() {
		a.githubWorkflows()
	}
	if a.auditsGitLab() {
		a.gitlabPipeline()
	}
}

// githubWorkflows reproduces the oracle's C6.5 workflow checks (port spec
// §4.1 step 8): `for wf in ci.yml release.yml`, in that order, each
// independently checked for nix-develop framing and then walked
// line-by-line for SHA-pinning.
func (a *auditor) githubWorkflows() {
	for _, wf := range []string{"ci.yml", "release.yml"} {
		rel := filepath.Join(".github", "workflows", wf)
		if !a.isFile(rel) {
			a.find("C6.5", "no .github/workflows/"+wf)
			continue
		}
		data := a.read(rel)
		if !bytes.Contains(data, []byte("nix develop --command")) {
			a.find("C6.5", wf+" does not run through 'nix develop --command'")
		}
		a.findings = append(a.findings, shaPinFindings(wf, data)...)
	}
	a.githubImages()
}

// githubImages audits the container images of ci.yml and release.yml for
// a digest pin (T43, parity divergence D12): `container:`, `services:` and
// `uses: docker://`. It reads the YAML. It reads the two files the
// `uses:` SHA-pin audit above reads, which are C6.5's GitHub scope, and no
// other workflow file.
func (a *auditor) githubImages() {
	for _, wf := range []string{"ci.yml", "release.yml"} {
		rel := filepath.Join(".github", "workflows", wf)
		if a.isFile(rel) {
			a.findings = append(a.findings, githubImageFindings(wf, a.read(rel))...)
		}
	}
}

// githubImageFindings reports the container images in one workflow file
// that a digest does not pin (T43, parity divergence D12):
//   - `jobs.<id>.container`, a scalar or a mapping with `image:`;
//   - `jobs.<id>.services.<name>`, a mapping with `image:` or a scalar
//     (GitHub allows both), and a `services:` value that is a scalar
//     expression;
//   - `uses: docker://<image>` in a step.
//
// A reference with no literal `@sha256:` digest is a finding, even when a
// variable or an expression would supply one (`${{ matrix.image }}`), as
// GitLab reports `$IMAGE`. A service with an empty image does not start,
// so it is skipped. Identical findings print once. A file that is not YAML
// gets one finding.
func githubImageFindings(wf string, data []byte) []Finding {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return []Finding{{"C6.5", wf + ": not valid YAML; container and service image pins not checked"}}
	}
	var findings []Finding
	seen := map[string]bool{}
	check := func(label, ref string) {
		if imageDigestPattern.MatchString(ref) {
			return
		}
		if ref == "" {
			ref = "(empty)"
		}
		msg := fmt.Sprintf("%s: %s not pinned by @sha256: digest: %s", wf, label, ref)
		if !seen[msg] {
			seen[msg] = true
			findings = append(findings, Finding{"C6.5", msg})
		}
	}
	if len(doc.Content) == 0 {
		return nil
	}
	jobs := mapLookup(doc.Content[0], "jobs")
	if jobs == nil || jobs.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(jobs.Content); i += 2 {
		job := resolveAlias(jobs.Content[i+1])
		if c := mapLookup(job, "container"); c != nil {
			check("container image", imageField(c))
		}
		if svcs := mapLookup(job, "services"); svcs != nil {
			switch svcs.Kind {
			case yaml.ScalarNode:
				if svcs.Value != "" { // `services:` with no value starts nothing
					check("service image", svcs.Value)
				}
			case yaml.MappingNode:
				for j := 0; j+1 < len(svcs.Content); j += 2 {
					svc := resolveAlias(svcs.Content[j+1])
					ref := imageField(svc)
					if svc.Kind != yaml.ScalarNode && svc.Kind != yaml.MappingNode || ref == "" {
						continue // no image: the service does not start
					}
					check("service image", ref)
				}
			}
		}
		if steps := mapLookup(job, "steps"); steps != nil && steps.Kind == yaml.SequenceNode {
			for _, step := range steps.Content {
				if u := mapLookup(step, "uses"); u != nil && u.Kind == yaml.ScalarNode && strings.HasPrefix(u.Value, dockerUsesPrefix) {
					check("docker:// reference", u.Value)
				}
			}
		}
	}
	return findings
}

// imageField returns the image a container or service value names: the
// scalar itself, or the `image:` of a mapping.
func imageField(v *yaml.Node) string {
	v = resolveAlias(v)
	switch v.Kind {
	case yaml.ScalarNode:
		return v.Value
	case yaml.MappingNode:
		if im := mapLookup(v, "image"); im != nil && im.Kind == yaml.ScalarNode {
			return im.Value
		}
	}
	return ""
}

// dockerUsesPrefix starts a `uses:` value that names a container image,
// not an action.
const dockerUsesPrefix = "docker://"

// gitlabMakeCmd finds `make` in command position: first on the line, or
// right after a shell separator, subshell paren, or `then`/`do`/`else`
// keyword. `nix develop … --command make x` does not match, because that
// make follows `--command `, so a match means a make that nothing frames.
var gitlabMakeCmd = regexp.MustCompile(`(?:^|[;&|(]\s*|\b(?:then|do|else)\s+)make(?:\s|$)`)

// gitlabFramed finds `nix develop`, any flags (T42 allows `--profile
// <path>`), then `--command`.
var gitlabFramed = regexp.MustCompile(`\bnix develop\b[^#]*\s--command\b`)

// gitlabFramedStart is the same framing, anchored at the start of a line.
// A line that starts this way runs everything after it inside the dev
// shell (`nix develop … --command bash -c '… && make x'`), so such a line
// is accepted as a whole.
var gitlabFramedStart = regexp.MustCompile(`^nix develop\b[^#]*\s--command\b`)

// gitlabScriptKeys are the keys whose values are shell, in any job or
// hidden template.
var gitlabScriptKeys = map[string]bool{"script": true, "before_script": true, "after_script": true}

// gitlabDoc parses .gitlab-ci.yml once. A nil result means the file is
// not YAML.
func (a *auditor) gitlabDoc() *yaml.Node {
	if !a.gitlabParsed {
		a.gitlabParsed = true
		var doc yaml.Node
		if err := yaml.Unmarshal(a.read(gitlabCI), &doc); err == nil {
			a.gitlabNode = &doc
		}
	}
	return a.gitlabNode
}

func resolveAlias(n *yaml.Node) *yaml.Node {
	for n != nil && n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	return n
}

// gitlabPipeline audits .gitlab-ci.yml's C6.5 rules (T42). It reads the
// YAML, so a script written as a scalar, a quoted item, a flow sequence,
// an alias or a merge key is seen like any other. The framing test is per
// shell line, not per job: the decoded `script`, `before_script` and
// `after_script` values are split into lines (a `\` + newline continuation
// is joined first), and every line that runs `make` must be a
// `nix develop … --command` line. A line that starts with that framing is
// accepted whole, since the rest of it runs in the dev shell. The file
// must also frame at least one command. There is no job model (`extends`
// and `!reference` stay unresolved, and `!reference` items are skipped).
// The publish-job rule is read, not checked (C6.5), so nothing here looks
// at rules. Invalid YAML gets one finding and nothing else.
func (a *auditor) gitlabPipeline() {
	doc := a.gitlabDoc()
	if doc == nil {
		a.find("C6.5", ".gitlab-ci.yml is not valid YAML; framing and image pins not checked")
		return
	}
	seen := map[string]bool{}
	report := func(msg string) {
		if !seen[msg] {
			seen[msg] = true
			a.find("C6.5", msg)
		}
	}
	framedAny := false
	checkLines := func(s string) {
		s = strings.ReplaceAll(s, "\\\r\n", " ")
		s = strings.ReplaceAll(s, "\\\n", " ")
		for _, line := range strings.Split(s, "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			if gitlabFramed.MatchString(line) {
				framedAny = true
			}
			if gitlabFramedStart.MatchString(line) {
				continue
			}
			if gitlabMakeCmd.MatchString(line) {
				report(fmt.Sprintf(".gitlab-ci.yml: make not run through 'nix develop … --command': %s", line))
			}
		}
	}
	// visited bounds the alias walk: yaml.v3 accepts an anchor that
	// contains its own alias, and a fan-out of aliases grows as 2^n. A node
	// is read once, however many aliases reach it.
	visited := map[*yaml.Node]bool{}
	var scripts func(n *yaml.Node)
	scripts = func(n *yaml.Node) {
		n = resolveAlias(n)
		if n == nil || visited[n] {
			return
		}
		visited[n] = true
		switch {
		case n.Tag == "!reference":
		case n.Kind == yaml.ScalarNode:
			checkLines(n.Value)
		case n.Kind == yaml.SequenceNode:
			for _, c := range n.Content {
				scripts(c)
			}
		}
	}
	var walk func(n *yaml.Node)
	walk = func(n *yaml.Node) {
		switch n.Kind {
		case yaml.DocumentNode, yaml.SequenceNode:
			for _, c := range n.Content {
				walk(c)
			}
		case yaml.MappingNode:
			for i := 0; i+1 < len(n.Content); i += 2 {
				k, v := n.Content[i], n.Content[i+1]
				switch {
				case gitlabScriptKeys[k.Value] && resolveAlias(v).Kind != yaml.MappingNode:
					scripts(v)
				case k.Value == "image":
					a.imageFinding(v, report)
				case k.Value == "services" && resolveAlias(v).Kind == yaml.SequenceNode:
					a.servicesFindings(v, report)
				default:
					walk(v)
				}
			}
		}
	}
	walk(doc)
	if !framedAny {
		report(".gitlab-ci.yml does not run through 'nix develop … --command'")
	}
}

// imageDigestPattern is a full sha256 digest after the image name.
var imageDigestPattern = regexp.MustCompile(`@sha256:[0-9a-f]{64}\b`)

// mapLookup returns the value of key in mapping n, with aliases resolved.
// A key set in the mapping wins over one that a `<<` merge key brings (a
// mapping, or a sequence of mappings, as YAML defines). It returns nil
// when the key is absent. A merge source is read once per lookup, in
// depth-first order, so a merge that cycles or fans out stays bounded and
// the first source still wins.
func mapLookup(n *yaml.Node, key string) *yaml.Node {
	return mapLookupSeen(n, key, map[*yaml.Node]bool{})
}

func mapLookupSeen(n *yaml.Node, key string, seen map[*yaml.Node]bool) *yaml.Node {
	n = resolveAlias(n)
	if n == nil || n.Kind != yaml.MappingNode || seen[n] {
		return nil
	}
	seen[n] = true
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key && n.Content[i].Tag != "!!merge" {
			return resolveAlias(n.Content[i+1])
		}
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Tag != "!!merge" {
			continue
		}
		m := resolveAlias(n.Content[i+1])
		if m == nil {
			continue
		}
		sources := []*yaml.Node{m}
		if m.Kind == yaml.SequenceNode {
			sources = m.Content
		}
		for _, src := range sources {
			if v := mapLookupSeen(src, key, seen); v != nil {
				return v
			}
		}
	}
	return nil
}

// imageRef returns the reference an image value names. An image takes two
// shapes: a scalar, and a mapping whose name: is the reference
// (`image: {name: …, entrypoint: …}`). Either may be an alias, and the
// mapping may take name: from a `<<` merge. The result is empty when the
// value names nothing.
func imageRef(v *yaml.Node) string {
	v = resolveAlias(v)
	switch v.Kind {
	case yaml.ScalarNode:
		return v.Value
	case yaml.MappingNode:
		if nv := mapLookup(v, "name"); nv != nil && nv.Kind == yaml.ScalarNode {
			return nv.Value
		}
	}
	return ""
}

// imageFinding reports an `image:` value not pinned by digest (T42).
func (a *auditor) imageFinding(v *yaml.Node, report func(string)) {
	a.refFinding("image", v, report)
}

// servicesFindings reports each `services:` entry not pinned by digest
// (T43). An entry is a scalar (`- postgres:16`) or a mapping whose name:
// is the reference (`- name: postgres:16`, with alias:, command: and the
// like beside it). The list and each entry may be an alias.
func (a *auditor) servicesFindings(v *yaml.Node, report func(string)) {
	if v.Tag == "!reference" || resolveAlias(v).Tag == "!reference" {
		return
	}
	for _, entry := range resolveAlias(v).Content {
		a.refFinding("service image", entry, report)
	}
}

// refFinding reports an image reference not pinned by digest. A reference
// that holds a variable (`$IMAGE`) names no digest in the file, so it is
// reported like any other unpinned reference.
func (a *auditor) refFinding(label string, v *yaml.Node, report func(string)) {
	if v.Tag == "!reference" || resolveAlias(v).Tag == "!reference" {
		return // unresolved, like the script walker; no job model
	}
	if rv := resolveAlias(v); rv.Kind == yaml.MappingNode {
		if nv := mapLookup(rv, "name"); nv != nil && nv.Tag == "!reference" {
			return
		}
	}
	ref := imageRef(v)
	if !imageDigestPattern.MatchString(ref) {
		if ref == "" {
			ref = "(empty)"
		}
		report(fmt.Sprintf(".gitlab-ci.yml: %s not pinned by @sha256: digest: %s", label, ref))
	}
}

// gitlabSetsCGO reports CGO_ENABLED = 0 in a `variables:` mapping (the
// top-level one or a job's), in the scalar form or the expanded
// `{value: "0"}` form. The line pattern finds every other spelling.
func gitlabSetsCGO(doc *yaml.Node) bool {
	zero := func(v *yaml.Node) bool {
		v = resolveAlias(v)
		if v.Kind == yaml.MappingNode {
			for j := 0; j+1 < len(v.Content); j += 2 {
				if v.Content[j].Value == "value" {
					v = resolveAlias(v.Content[j+1])
					break
				}
			}
		}
		return v.Kind == yaml.ScalarNode && v.Value == "0"
	}
	visited := map[*yaml.Node]bool{} // see gitlabPipeline: aliases can cycle
	var walk func(n *yaml.Node) bool
	walk = func(n *yaml.Node) bool {
		if visited[n] {
			return false
		}
		visited[n] = true
		switch n.Kind {
		case yaml.DocumentNode, yaml.SequenceNode:
			for _, c := range n.Content {
				if walk(c) {
					return true
				}
			}
		case yaml.MappingNode:
			for i := 0; i+1 < len(n.Content); i += 2 {
				k, v := n.Content[i], resolveAlias(n.Content[i+1])
				if k.Value == "variables" && v.Kind == yaml.MappingNode {
					for j := 0; j+1 < len(v.Content); j += 2 {
						if v.Content[j].Value == "CGO_ENABLED" && zero(v.Content[j+1]) {
							return true
						}
					}
				}
				if walk(v) {
					return true
				}
			}
		}
		return false
	}
	return walk(doc)
}

// shaPinFindings reproduces the oracle's per-line string surgery over
// every uses: line (port spec §4.1 step 8, §7):
//   - ref is the text after the LAST '@' in the line — unchanged if no
//     '@' is present at all (`${line##*@}` returns its operand
//     untouched when the pattern doesn't match, so an unpinned local
//     composite action's whole line, indentation included, becomes ref;
//     stripping from the first space in that then leaves ref empty,
//     which never matches the SHA pattern — "not SHA-pinned" fires for
//     the right conclusion but the wrong mechanical reason);
//   - ref is then narrowed to its first whitespace-delimited token,
//     splitting only on a literal space character, not general
//     whitespace (`${ref%% *}`);
//   - trimmed is the line with leading whitespace stripped, for the
//     message text only — it is computed independently and never feeds
//     back into ref.
//
// One deliberate divergence here (port spec §9.7): bufio.ScanLines drops
// a line's trailing carriage return, and the oracle's `read -r` keeps it.
// On a CRLF workflow file the oracle therefore tests `<40 hex>\r` against
// its SHA pattern, fails, and reports a correctly pinned action as not
// SHA-pinned. That is a false finding, so the port does not reproduce it —
// unlike the C6.2 else-branch's old mislabel (§9.6), which was reproduced
// through the parity window because the condition it reported was real,
// only its label was wrong. Do not "restore" the carriage return.
func shaPinFindings(wf string, data []byte) []Finding {
	var findings []Finding
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := scanner.Text()
		if !usesLinePattern.MatchString(line) {
			continue
		}
		// A docker:// reference is an image, not an action (parity divergence
		// D12). The image audit
		// (githubImageFindings) owns it and wants a sha256 digest, which
		// the 40-hex test below would reject even when the image is pinned.
		if loc := usesLinePattern.FindStringIndex(line); loc != nil {
			if v := strings.Trim(strings.TrimSpace(line[loc[1]:]), `"'`); strings.HasPrefix(v, dockerUsesPrefix) {
				continue
			}
		}
		ref := line
		if i := strings.LastIndexByte(line, '@'); i >= 0 {
			ref = line[i+1:]
		}
		if i := strings.IndexByte(ref, ' '); i >= 0 {
			ref = ref[:i]
		}
		trimmed := strings.TrimLeft(line, " \t\n\r\f\v")
		if !shaPattern.MatchString(ref) {
			findings = append(findings, Finding{"C6.5", fmt.Sprintf("%s: action not SHA-pinned: %s", wf, trimmed)})
		}
	}
	return findings
}

// hooksTargetPattern is the oracle's C6.6 hooks-target pattern
// `^hooks:` (port spec §4.1 step 9), matched against any line in the
// Makefile (grep -E, no -x — multiline anchors).
var hooksTargetPattern = regexp.MustCompile(`(?m)^hooks:`)

// conventionalCommits reproduces the oracle's C6.6 checks (port spec
// §4.1 step 9).
//
// The final sub-check is gated on the Makefile containing a `^hooks:`
// line, but the `--hook-type commit-msg` grep it guards then searches
// the WHOLE Makefile, not that target's own recipe body — despite the
// oracle's own comment describing it as scoped. Reproduced exactly as
// written (port spec §7): a Makefile with `--hook-type commit-msg`
// anywhere in it and a `hooks:` line anywhere else both satisfy this
// check, even if the two are unrelated.
func (a *auditor) conventionalCommits() {
	if !a.isFile("contrib/check-commit-msg") {
		a.find("C6.6", "no contrib/check-commit-msg hook")
	}
	if a.isFile(".pre-commit-config.yaml") {
		if !bytes.Contains(a.read(".pre-commit-config.yaml"), []byte("commit-msg")) {
			a.find("C6.6", ".pre-commit-config.yaml has no commit-msg stage hook")
		}
	} else {
		a.find("C6.6", "no .pre-commit-config.yaml")
	}
	if a.isFile("Makefile") {
		mk := a.read("Makefile")
		if hooksTargetPattern.Match(mk) && !bytes.Contains(mk, []byte("--hook-type commit-msg")) {
			a.find("C6.6", "make hooks does not install the commit-msg stage")
		}
	}
}

// golangciSchema reproduces the oracle's C6.7 checks (port spec §4.1
// step 10). Only runs if .golangci.yml exists — already established by
// forbidigo above, but re-checked here exactly as the oracle re-checks
// it.
func (a *auditor) golangciSchema() {
	if !a.isFile(".golangci.yml") {
		return
	}
	data := a.read(".golangci.yml")
	if !bytes.Contains(data, []byte(`version: "2"`)) {
		a.find("C6.7", ".golangci.yml is not schema version 2")
	}
	if !bytes.Contains(data, []byte("default: none")) {
		a.find("C6.7", ".golangci.yml does not use 'default: none'")
	}
}

// readme reproduces the oracle's C7.5 README check (port spec §4.1
// step 11).
func (a *auditor) readme() {
	if !a.isFile("README.md") {
		a.find("C7.5", "no README.md")
	}
}
