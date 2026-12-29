package check

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// TestAudit_EmptyRepo pins the exact finding order (port spec §4.1) for
// the emptiest input shape the oracle still runs to completion on: a
// directory with nothing in it at all. Every step that has an
// unconditional "missing" finding fires; every step gated on another
// file's presence (the flake.nix CGO_ENABLED sub-check, the postInstall
// sub-check, the git-gated CHANGELOG.md check, the golangci schema
// checks) is silently skipped, exactly as contrib/check-contract skips
// them.
func TestAudit_EmptyRepo(t *testing.T) {
	repo := t.TempDir()

	findings, notes := Audit(repo)

	want := []Finding{
		{"C1.2", "no cmd/<tool> main package found"},
		{"C1.1", "no Makefile"},
		{"C1.6", "no flake.nix"},
		{"C1.6", "no .envrc"},
		{"C2.1", "no .golangci.yml"},
		{"C3.1", "cannot run the manifest verb (need go, go.mod, and cmd/<tool>)"},
		{"C6.2", "no cliff.toml (no tag_pattern for git describe --match to agree with)"},
		{"C6.5", "no .github/workflows/ci.yml"},
		{"C6.5", "no .github/workflows/release.yml"},
		{"C6.6", "no contrib/check-commit-msg hook"},
		{"C6.6", "no .pre-commit-config.yaml"},
		{"C7.5", "no README.md"},
	}
	if !reflect.DeepEqual(findings, want) {
		t.Fatalf("findings =\n%#v\nwant\n%#v", findings, want)
	}
	if len(notes) != 0 {
		t.Fatalf("notes = %v, want none", notes)
	}
}

// TestAudit_MultipleCmdEntries exercises §4.1 step 1's second branch: two
// or more cmd/ entries pick the alphabetically first (after sort) and
// note the rest to stderr — the note must name every entry, space
// separated, in sorted order, and quote the chosen tool name.
func TestAudit_MultipleCmdEntries(t *testing.T) {
	repo := t.TempDir()
	for _, name := range []string{"zed", "alpha", "mid"} {
		if err := os.MkdirAll(filepath.Join(repo, "cmd", name), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	_, notes := Audit(repo)

	want := []string{`note: multiple cmd/ entries (alpha mid zed); auditing as "alpha"`}
	if !reflect.DeepEqual(notes, want) {
		t.Fatalf("notes = %v, want %v", notes, want)
	}
}

// TestAudit_TagNamespace pins tagNamespace's C6.2 behavior after step-18
// (toolsmith-binary Stage 8) corrected the ported oracle's mislabel and
// closed its coverage hole (port spec §9.6; parity-divergences.md R1):
// each file is audited independently when present, and a missing
// Makefile reports nothing here because cgoEnabled already owns "no
// Makefile" under C1.1.
func TestAudit_TagNamespace(t *testing.T) {
	noCliff := Finding{"C6.2", "no cliff.toml (no tag_pattern for git describe --match to agree with)"}
	badMakefile := Finding{"C6.2", describeFinding}
	badCliff := Finding{"C6.2", cliffPatternFinding}

	tests := []struct {
		name      string
		makefile  *string
		cliffToml *string
		want      []Finding
	}{
		{
			name:      "Makefile only, non-conformant: its own finding plus no-cliff",
			makefile:  strPtr("\tgit describe\n"),
			cliffToml: nil,
			want:      []Finding{badMakefile, noCliff},
		},
		{
			name:      "cliff.toml only, non-conformant: tag_pattern finding only",
			makefile:  nil,
			cliffToml: strPtr("tag_pattern = \"v*\"\n"),
			want:      []Finding{badCliff},
		},
		{
			name:      "cliff.toml only, conformant: no findings",
			makefile:  nil,
			cliffToml: strPtr(`tag_pattern = "v[0-9]*"` + "\n"),
			want:      nil,
		},
		{
			name:      "cliff.toml only, anchored basic string: no findings",
			cliffToml: strPtr(`tag_pattern = "^v[0-9]+\\.[0-9]+\\.[0-9]+$"` + "\n"),
			want:      nil,
		},
		{
			name:      "cliff.toml only, anchored literal string: no findings",
			cliffToml: strPtr(`tag_pattern='^v[0-9]+\.[0-9]+\.[0-9]+$'` + "\n"),
			want:      nil,
		},
		{
			name:      "cliff.toml only, anchored near miss: tag_pattern finding",
			cliffToml: strPtr(`tag_pattern = "^v[0-9]+"` + "\n"),
			want:      []Finding{badCliff},
		},
		{
			name:      "cliff.toml only, single backslashes in a basic string: tag_pattern finding",
			cliffToml: strPtr(`tag_pattern = "^v[0-9]+\.[0-9]+\.[0-9]+$"` + "\n"),
			want:      []Finding{badCliff},
		},
		{
			name:      "neither file: only the no-cliff finding",
			makefile:  nil,
			cliffToml: nil,
			want:      []Finding{noCliff},
		},
		{
			name:      "both present, both conformant: no findings",
			makefile:  strPtr("\tgit describe --match 'v[0-9]*'\n"),
			cliffToml: strPtr(`tag_pattern = "v[0-9]*"` + "\n"),
			want:      nil,
		},
		{
			name:      "strict pair: no findings",
			makefile:  strPtr("\tgit describe --tags --match 'v[0-9]*.[0-9]*.[0-9]*' --exclude 'v*[!0-9.]*' --dirty\n"),
			cliffToml: strPtr(`tag_pattern = "^v[0-9]+\\.[0-9]+\\.[0-9]+$"` + "\n"),
			want:      nil,
		},
		{
			name:      "strict pair, exclude first: no findings",
			makefile:  strPtr("\tgit describe --exclude 'v*[!0-9.]*' --match 'v[0-9]*.[0-9]*.[0-9]*'\n"),
			cliffToml: strPtr(`tag_pattern = "v[0-9]*"` + "\n"),
			want:      nil,
		},
		{
			// --always only changes the untagged stamp (sha, not dev); the
			// namespace is what C6.2 guards (D11).
			name:      "strict pair with --always: no findings",
			makefile:  strPtr("\tgit describe --tags --match 'v[0-9]*.[0-9]*.[0-9]*' --exclude 'v*[!0-9.]*' --always\n"),
			cliffToml: strPtr(`tag_pattern = "v[0-9]*"` + "\n"),
			want:      nil,
		},
		{
			name:      "strict glob without its exclude: finding (rc tags would match)",
			makefile:  strPtr("\tgit describe --match 'v[0-9]*.[0-9]*.[0-9]*'\n"),
			cliffToml: strPtr(`tag_pattern = "v[0-9]*"` + "\n"),
			want:      []Finding{badMakefile},
		},
		{
			name:      "exclude without the strict glob: finding",
			makefile:  strPtr("\tgit describe --exclude 'v*[!0-9.]*'\n"),
			cliffToml: strPtr(`tag_pattern = "v[0-9]*"` + "\n"),
			want:      []Finding{badMakefile},
		},
		{
			name:      "malformed pair (exclude drops the dot): finding",
			makefile:  strPtr("\tgit describe --match 'v[0-9]*.[0-9]*.[0-9]*' --exclude 'v*[!0-9]*'\n"),
			cliffToml: strPtr(`tag_pattern = "v[0-9]*"` + "\n"),
			want:      []Finding{badMakefile},
		},
		{
			name:      "malformed pair (glob lacks a segment): finding",
			makefile:  strPtr("\tgit describe --match 'v[0-9]*.[0-9]*' --exclude 'v*[!0-9.]*'\n"),
			cliffToml: strPtr(`tag_pattern = "v[0-9]*"` + "\n"),
			want:      []Finding{badMakefile},
		},
		{
			name:      "both present, neither conformant: two findings, Makefile then cliff.toml",
			makefile:  strPtr("\tgit describe\n"),
			cliffToml: strPtr("tag_pattern = \"v*\"\n"),
			want:      []Finding{badMakefile, badCliff},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := t.TempDir()
			if tc.makefile != nil {
				writeFile(t, repo, "Makefile", *tc.makefile)
			}
			if tc.cliffToml != nil {
				writeFile(t, repo, "cliff.toml", *tc.cliffToml)
			}
			a := &auditor{repo: repo}
			a.tagNamespace()
			if !reflect.DeepEqual(a.findings, tc.want) {
				t.Fatalf("findings = %v, want %v", a.findings, tc.want)
			}
		})
	}
}

func strPtr(s string) *string { return &s }

// TestCgoEnabled_CI covers step-37's ci.yml sub-check in isolation:
// cgoEnabled is called directly, with a conformant Makefile and
// flake.nix present in every case, so only the ci.yml content varies.
func TestCgoEnabled_CI(t *testing.T) {
	const conformantMakefile = "CGO_ENABLED=0\n"
	const conformantFlake = "{ env.CGO_ENABLED = 0; }\n"

	tests := []struct {
		name   string
		noFile bool // true: don't create ci.yml at all
		ciYML  string
		want   []Finding
	}{
		{
			name:   "ci.yml absent: no CI finding",
			noFile: true,
		},
		{
			name:  "shell assignment form: CGO_ENABLED=0",
			ciYML: "jobs:\n  build:\n    steps:\n      - run: CGO_ENABLED=0 go build ./...\n",
		},
		{
			name:  "YAML env form, unquoted: CGO_ENABLED: 0",
			ciYML: "jobs:\n  build:\n    env:\n      CGO_ENABLED: 0\n",
		},
		{
			name:  `YAML env form, double-quoted: CGO_ENABLED: "0"`,
			ciYML: "jobs:\n  build:\n    env:\n      CGO_ENABLED: \"0\"\n",
		},
		{
			name:  "YAML env form, single-quoted: CGO_ENABLED: '0'",
			ciYML: "jobs:\n  build:\n    env:\n      CGO_ENABLED: '0'\n",
		},
		{
			name:  "shell assignment set to 1: finding",
			ciYML: "jobs:\n  build:\n    steps:\n      - run: CGO_ENABLED=1 go build ./...\n",
			want:  []Finding{{"C1.1", "ci.yml does not set CGO_ENABLED=0"}},
		},
		{
			name:  `YAML env form set to "1": finding`,
			ciYML: "jobs:\n  build:\n    env:\n      CGO_ENABLED: \"1\"\n",
			want:  []Finding{{"C1.1", "ci.yml does not set CGO_ENABLED=0"}},
		},
		{
			name:  "no mention at all: finding",
			ciYML: "jobs:\n  build:\n    steps:\n      - run: go build ./...\n",
			want:  []Finding{{"C1.1", "ci.yml does not set CGO_ENABLED=0"}},
		},
		{
			// port spec §9.7's CRLF concern, checked the other direction:
			// a CRLF-terminated YAML env line still matches.
			name:  `CRLF file, YAML env form CGO_ENABLED: "0": no finding`,
			ciYML: "jobs:\r\n  build:\r\n    env:\r\n      CGO_ENABLED: \"0\"\r\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := t.TempDir()
			writeFile(t, repo, "Makefile", conformantMakefile)
			writeFile(t, repo, "flake.nix", conformantFlake)
			if !tt.noFile {
				writeFile(t, repo, filepath.Join(".github", "workflows", "ci.yml"), tt.ciYML)
			}
			a := &auditor{repo: repo}
			a.cgoEnabled()
			if !reflect.DeepEqual(a.findings, tt.want) {
				t.Fatalf("findings = %v, want %v", a.findings, tt.want)
			}
		})
	}
}

// TestCheckManifestDoc covers §9.1's "parse, don't grep" field checks
// against synthetic manifest documents, including the case the oracle's
// grep gets wrong: a pretty-printed (spaced) document that is otherwise
// fully conformant.
func TestCheckManifestDoc(t *testing.T) {
	tests := []struct {
		name string
		doc  string
		want []Finding
	}{
		{
			name: "conformant, compact JSON",
			doc:  `{"schemaVersion":1,"contract":"toolsmith/v1","contractReconciledMinor":13,"manifest_digest":"sha256:abc"}`,
			want: nil,
		},
		{
			// port spec §9.1's repro: MarshalIndent-style spacing. The
			// oracle's `"manifest_digest":"sha256:` and
			// `"contract":"toolsmith/` grep patterns would both miss
			// this (a space follows each colon); the port's field
			// checks do not, because they parse.
			name: "conformant, pretty-printed JSON",
			doc: `{
  "schemaVersion": 1,
  "contract": "toolsmith/v1",
  "contractReconciledMinor": 13,
  "manifest_digest": "sha256:abc"
}`,
			want: nil,
		},
		{
			name: "missing schemaVersion (zero value)",
			doc:  `{"contract":"toolsmith/v1","contractReconciledMinor":13,"manifest_digest":"sha256:abc"}`,
			want: []Finding{{"C3.1", "manifest --json carries no schemaVersion"}},
		},
		{
			name: "digest missing the sha256: prefix",
			doc:  `{"schemaVersion":1,"contract":"toolsmith/v1","contractReconciledMinor":13,"manifest_digest":"abc"}`,
			want: []Finding{{"C3.4", "manifest --json carries no manifest_digest"}},
		},
		{
			name: "contract missing the toolsmith/ prefix",
			doc:  `{"schemaVersion":1,"contract":"other/v1","contractReconciledMinor":13,"manifest_digest":"sha256:abc"}`,
			want: []Finding{{"C3.6", "manifest --json declares no toolsmith contract version"}},
		},
		{
			name: "not JSON at all: all three findings",
			doc:  `not json`,
			want: []Finding{
				{"C3.1", "manifest --json carries no schemaVersion"},
				{"C3.4", "manifest --json carries no manifest_digest"},
				{"C3.6", "manifest --json declares no toolsmith contract version"},
				{"C3.10", "manifest --json carries an invalid contractReconciledMinor"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := checkManifestDoc([]byte(tt.doc))
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("checkManifestDoc(%q) = %v, want %v", tt.doc, got, tt.want)
			}
		})
	}
}

func TestCheckManifestDoc_ReconciliationMinor(t *testing.T) {
	base := func(minor string) string {
		return `{"schemaVersion":1,"contract":"toolsmith/v1","contractReconciledMinor":` + minor + `,"manifest_digest":"sha256:abc"}`
	}
	tests := []struct {
		name string
		doc  string
		want string
	}{
		{"current is clean", base("13"), ""},
		{"stale names every later history row", base("2"), "v1.3 (C8.1–C8.4 (T30, T31)); v1.4 (C8.5, C3.9 (T32)); v1.5 (C3.10 (T25)); v1.6 (C5.5 (T38)); v1.7 (C4.2, C4.4, C4.6–C4.9 (T40)); v1.8 (C1.1, C6.2, C6.4, C6.5 (T42)); v1.9 (C6.5 (T43)); v1.10 (C4.6 (T45)); v1.11 (C7.1, C7.2 (ADR-0021)); v1.12 (C8.1, C8.4, C8.6 (ADR-0023)); v1.13 (C4.6, C4.7 (ADR-0024))"},
		{"stale points to manual reconciliation guide", base("2"), "toolsmith doc playbook/reconcile.md"},
		{"missing is deterministic", `{"schemaVersion":1,"contract":"toolsmith/v1","manifest_digest":"sha256:abc"}`, "carries no contractReconciledMinor"},
		{"zero is invalid", base("0"), "carries an invalid contractReconciledMinor"},
		{"malformed is invalid", base(`"two"`), "carries an invalid contractReconciledMinor"},
		{"future is invalid", base("14"), "records future contractReconciledMinor 14"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings := checkManifestDoc([]byte(tt.doc))
			var got string
			for _, finding := range findings {
				if finding.Clause == "C3.10" {
					got = finding.Message
				}
			}
			if tt.want == "" {
				if got != "" {
					t.Fatalf("C3.10 finding = %q, want none", got)
				}
				return
			}
			if !strings.Contains(got, tt.want) {
				t.Fatalf("C3.10 finding = %q, want substring %q", got, tt.want)
			}
		})
	}
}

// TestShaPinFindings covers §7's uses: line surgery, both worked edge
// cases named there: a line with no '@' at all, and a commented-out
// uses: line that never reaches the loop.
func TestShaPinFindings(t *testing.T) {
	tests := []struct {
		name string
		data string
		want []Finding
	}{
		{
			name: "properly SHA-pinned action: no finding",
			data: "      - uses: actions/checkout@1111111111111111111111111111111111111111\n",
			want: nil,
		},
		{
			name: "version-tag pinned action: not SHA-pinned",
			data: "      - uses: actions/checkout@v4\n",
			want: []Finding{{"C6.5", "wf.yml: action not SHA-pinned: - uses: actions/checkout@v4"}},
		},
		{
			name: "local composite action with no @ at all",
			data: "      - uses: ./.github/actions/foo\n",
			want: []Finding{{"C6.5", "wf.yml: action not SHA-pinned: - uses: ./.github/actions/foo"}},
		},
		{
			name: "commented-out uses: line is never seen",
			data: "      # - uses: actions/checkout@v4\n",
			want: nil,
		},
		{
			name: "uses: line with no leading dash",
			data: "        uses: actions/checkout@2222222222222222222222222222222222222222\n",
			want: nil,
		},
		{
			// port spec §9.7, the deliberate divergence. The oracle reads
			// this line with the carriage return attached, tests
			// "3333…\r" against its 40-hex pattern, fails, and calls a
			// correctly pinned action unpinned. The port reads pinned.
			name: "CRLF: a SHA-pinned action stays pinned (port spec §9.7)",
			data: "      - uses: actions/checkout@3333333333333333333333333333333333333333\r\n",
			want: nil,
		},
		{
			// The same divergence on a genuinely unpinned line: the
			// finding fires in both implementations, and only the
			// oracle's message carries the stray carriage return.
			name: "CRLF: an unpinned action still fires, with no stray CR",
			data: "      - uses: actions/checkout@v4\r\n",
			want: []Finding{{"C6.5", "wf.yml: action not SHA-pinned: - uses: actions/checkout@v4"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := shaPinFindings("wf.yml", []byte(tt.data))
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("shaPinFindings(%q) = %v, want %v", tt.data, got, tt.want)
			}
		})
	}
}

func writeFile(t *testing.T, repo, rel, content string) {
	t.Helper()
	full := filepath.Join(repo, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

const testDigest = "@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

// TestGitlabServiceImages covers the T43 services: audit: scalar and
// mapping entries, job level, top level and default:, and aliases.
func TestGitlabServiceImages(t *testing.T) {
	const script = "  script:\n    - nix develop --command true\n"
	unpinned := func(label, ref string) Finding {
		return Finding{"C6.5", ".gitlab-ci.yml: " + label + " not pinned by @sha256: digest: " + ref}
	}
	tests := []struct {
		name string
		yml  string
		want []Finding
	}{
		{"scalar pinned", "job:\n" + script + "  services:\n    - postgres:16" + testDigest + "\n", nil},
		{
			"scalar unpinned", "job:\n" + script + "  services:\n    - postgres:16\n",
			[]Finding{unpinned("service image", "postgres:16")},
		},
		{"mapping pinned", "job:\n" + script + "  services:\n    - name: postgres:16" + testDigest + "\n      alias: db\n", nil},
		{
			"mapping unpinned", "job:\n" + script + "  services:\n    - name: postgres:16\n      alias: db\n      command: [\"-c\", \"x\"]\n",
			[]Finding{unpinned("service image", "postgres:16")},
		},
		{
			"mapping without name", "job:\n" + script + "  services:\n    - alias: db\n",
			[]Finding{unpinned("service image", "(empty)")},
		},
		{
			"mixed entries report only the unpinned one",
			"job:\n" + script + "  services:\n    - postgres:16" + testDigest + "\n    - redis:7\n",
			[]Finding{unpinned("service image", "redis:7")},
		},
		{
			"variable reference is unpinned", "job:\n" + script + "  services:\n    - $DB_IMAGE\n",
			[]Finding{unpinned("service image", "$DB_IMAGE")},
		},
		{"variable reference with a digest is pinned", "job:\n" + script + "  services:\n    - $REGISTRY/db" + testDigest + "\n", nil},
		{
			"top level services", "services:\n  - redis:7\njob:\n" + script,
			[]Finding{unpinned("service image", "redis:7")},
		},
		{
			"default services", "default:\n  services:\n    - name: redis:7\njob:\n" + script,
			[]Finding{unpinned("service image", "redis:7")},
		},
		{
			"hidden job services", ".tpl:\n  services:\n    - redis:7\njob:\n" + script,
			[]Finding{unpinned("service image", "redis:7")},
		},
		{"list alias, pinned", ".s: &svc\n  - postgres:16" + testDigest + "\njob:\n" + script + "  services: *svc\n", nil},
		{
			"list alias, unpinned, reported once",
			"x:\n  services: &svc\n    - postgres:16\njob:\n" + script + "  services: *svc\n",
			[]Finding{unpinned("service image", "postgres:16")},
		},
		{
			"entry alias", "job:\n" + script + "  services:\n    - &pg postgres:16\n    - *pg\n",
			[]Finding{unpinned("service image", "postgres:16")},
		},
		{
			"merge key reaches the anchor definition",
			".base: &base\n  services:\n    - redis:7\njob:\n  <<: *base\n" + script,
			[]Finding{unpinned("service image", "redis:7")},
		},
		{"services !reference is skipped", ".b:\n  services:\n    - redis:7" + testDigest + "\njob:\n" + script + "  services: !reference [.b, services]\n", nil},
		{
			"services entry !reference is skipped", ".b:\n  services:\n    - redis:7" + testDigest + "\njob:\n" + script + "  services:\n    - !reference [.b, services]\n    - redis:7\n",
			[]Finding{unpinned("service image", "redis:7")},
		},
		{"image !reference is skipped", "job:\n" + script + "  image: !reference [.b, image]\n", nil},
		{"merge key supplies a pinned name", ".pg: &pg\n  name: postgres:16" + testDigest + "\njob:\n" + script + "  services:\n    - <<: *pg\n      alias: db\n", nil},
		{
			"merge key supplies an unpinned name", ".pg: &pg\n  name: postgres:16\njob:\n" + script + "  services:\n    - <<: *pg\n      alias: db\n",
			[]Finding{unpinned("service image", "postgres:16")},
		},
		{"image mapping merge supplies a pinned name", ".i: &i\n  name: golang:1.23" + testDigest + "\njob:\n" + script + "  image:\n    <<: *i\n    entrypoint: [\"\"]\n", nil},
		{"name !reference is skipped", "job:\n" + script + "  image:\n    name: !reference [.b, image]\n", nil},
		{
			"merge cycle with fan-out returns", ".i: &i\n  entrypoint: [\"\"]\n  <<: [*i, *i, *i, *i, *i, *i]\njob:\n" + script + "  image: *i\n",
			[]Finding{unpinned("image", "(empty)")},
		},
		{"a job named services is not a services list", "services:\n" + script, nil},
		{
			"image and services together",
			"job:\n" + script + "  image: golang:1.23\n  services:\n    - redis:7\n",
			[]Finding{unpinned("image", "golang:1.23"), unpinned("service image", "redis:7")},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := t.TempDir()
			writeFile(t, repo, ".gitlab-ci.yml", tt.yml)
			a := &auditor{repo: repo}
			a.gitlabPipeline()
			if !reflect.DeepEqual(a.findings, tt.want) {
				t.Fatalf("findings = %v, want %v", a.findings, tt.want)
			}
		})
	}
}

// TestGithubImageFindings covers the T43 container:, services: and
// uses: docker:// audit of a workflow file.
func TestGithubImageFindings(t *testing.T) {
	unpinned := func(label, ref string) Finding {
		return Finding{"C6.5", "wf.yml: " + label + " not pinned by @sha256: digest: " + ref}
	}
	tests := []struct {
		name string
		yml  string
		want []Finding
	}{
		{"container scalar pinned", "jobs:\n  a:\n    container: alpine:3" + testDigest + "\n", nil},
		{
			"container scalar unpinned", "jobs:\n  a:\n    container: alpine:3\n",
			[]Finding{unpinned("container image", "alpine:3")},
		},
		{"container mapping pinned", "jobs:\n  a:\n    container:\n      image: alpine:3" + testDigest + "\n      options: --user 1\n", nil},
		{
			"container mapping unpinned", "jobs:\n  a:\n    container:\n      image: alpine:3\n      env:\n        A: b\n",
			[]Finding{unpinned("container image", "alpine:3")},
		},
		{
			"container mapping without image", "jobs:\n  a:\n    container:\n      options: --user 1\n",
			[]Finding{unpinned("container image", "(empty)")},
		},
		{"service scalar pinned", "jobs:\n  a:\n    services:\n      db: postgres:16" + testDigest + "\n", nil},
		{
			"service scalar unpinned", "jobs:\n  a:\n    services:\n      db: postgres:16\n",
			[]Finding{unpinned("service image", "postgres:16")},
		},
		{
			"service scalar expression", "jobs:\n  a:\n    services:\n      db: ${{ matrix.db }}\n",
			[]Finding{unpinned("service image", "${{ matrix.db }}")},
		},
		{
			"services value is an expression", "jobs:\n  a:\n    services: ${{ fromJSON(inputs.svcs) }}\n",
			[]Finding{unpinned("service image", "${{ fromJSON(inputs.svcs) }}")},
		},
		{"service with an empty image does not start", "jobs:\n  a:\n    services:\n      db:\n        image:\n      cache:\n        ports: [\"1:1\"]\n", nil},
		{"service image from a merge key", "x:\n  pg: &pg\n    image: postgres:16" + testDigest + "\njobs:\n  a:\n    services:\n      db:\n        <<: *pg\n        ports: [\"1:1\"]\n", nil},
		{
			"container image from a merge key", "x:\n  c: &c\n    image: alpine:3\njobs:\n  a:\n    container:\n      <<: *c\n      options: --user 1\n",
			[]Finding{unpinned("container image", "alpine:3")},
		},
		{
			"identical findings print once", "jobs:\n  a:\n    container: alpine:3\n  b:\n    container: alpine:3\n",
			[]Finding{unpinned("container image", "alpine:3")},
		},
		{"services with no value", "jobs:\n  a:\n    services:\n", nil},
		{"services empty string", "jobs:\n  a:\n    services: ''\n", nil},
		{
			"merge cycle with fan-out returns", "jobs:\n  a: &a\n    runs-on: x\n    container: alpine:3\n    <<: [*a, *a, *a, *a, *a, *a]\n",
			[]Finding{unpinned("container image", "alpine:3")},
		},
		{"service pinned", "jobs:\n  a:\n    services:\n      db:\n        image: postgres:16" + testDigest + "\n", nil},
		{
			"service unpinned", "jobs:\n  a:\n    services:\n      db:\n        image: postgres:16\n        ports: [\"5432:5432\"]\n",
			[]Finding{unpinned("service image", "postgres:16")},
		},
		{
			"two services, one unpinned",
			"jobs:\n  a:\n    services:\n      db:\n        image: postgres:16" + testDigest + "\n      cache:\n        image: redis:7\n",
			[]Finding{unpinned("service image", "redis:7")},
		},
		{"docker uses pinned", "jobs:\n  a:\n    steps:\n      - uses: docker://alpine:3" + testDigest + "\n", nil},
		{
			"docker uses unpinned", "jobs:\n  a:\n    steps:\n      - uses: docker://alpine:3\n",
			[]Finding{unpinned("docker:// reference", "docker://alpine:3")},
		},
		{
			"docker uses quoted", "jobs:\n  a:\n    steps:\n      - uses: \"docker://alpine:3\"\n",
			[]Finding{unpinned("docker:// reference", "docker://alpine:3")},
		},
		{"action uses is not an image", "jobs:\n  a:\n    steps:\n      - uses: actions/checkout@v4\n", nil},
		{
			"expression container is unpinned", "jobs:\n  a:\n    container: ${{ matrix.image }}\n",
			[]Finding{unpinned("container image", "${{ matrix.image }}")},
		},
		{
			"expression service image is unpinned", "jobs:\n  a:\n    services:\n      db:\n        image: ${{ matrix.db }}\n",
			[]Finding{unpinned("service image", "${{ matrix.db }}")},
		},
		{
			"alias to the image", "x:\n  img: &img alpine:3\njobs:\n  a:\n    container: *img\n",
			[]Finding{unpinned("container image", "alpine:3")},
		},
		{"no jobs", "name: ci\n", nil},
		{
			"invalid YAML", "jobs: [\n",
			[]Finding{{"C6.5", "wf.yml: not valid YAML; container and service image pins not checked"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := githubImageFindings("wf.yml", []byte(tt.yml))
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("findings = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestShaPinFindings_DockerUses: the line audit leaves docker:// to the
// image audit, so a docker:// reference is reported once, by it (T43).
func TestShaPinFindings_DockerUses(t *testing.T) {
	for _, data := range []string{
		"      - uses: docker://alpine:3" + testDigest + "\n",
		"      - uses: docker://alpine:3\n",
		"      - uses: 'docker://alpine:3'\n",
	} {
		if got := shaPinFindings("wf.yml", []byte(data)); got != nil {
			t.Errorf("shaPinFindings(%q) = %v, want none", data, got)
		}
	}
}

// TestAudit_GithubImagesScope: the image audit reads ci.yml and
// release.yml, the files the uses: audit reads, and no other workflow
// file. The finding names the file.
func TestAudit_GithubImagesScope(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, repo, ".github/workflows/ci.yml", "jobs:\n  a:\n    container: alpine:3\n")
	writeFile(t, repo, ".github/workflows/release.yml", "jobs:\n  a:\n    services:\n      db: postgres:16\n")
	writeFile(t, repo, ".github/workflows/extra.yaml", "jobs:\n  a:\n    container: alpine:3\n")
	writeFile(t, repo, ".github/workflows/sync-integration.yml", "jobs:\n  a:\n    services:\n      db:\n        image: postgres:17\n")
	a := &auditor{repo: repo}
	a.githubImages()
	want := []Finding{
		{"C6.5", "ci.yml: container image not pinned by @sha256: digest: alpine:3"},
		{"C6.5", "release.yml: service image not pinned by @sha256: digest: postgres:16"},
	}
	if !reflect.DeepEqual(a.findings, want) {
		t.Fatalf("findings = %v, want %v", a.findings, want)
	}
}

func parseMap(t *testing.T, src string) *yaml.Node {
	t.Helper()
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(src), &doc); err != nil {
		t.Fatal(err)
	}
	return doc.Content[0]
}

// TestMapLookup covers key lookup through `<<` merge keys.
func TestMapLookup(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string // "" means nil
	}{
		{"plain key", "k: v\n", "v"},
		{"absent key", "x: v\n", ""},
		{"explicit beats a merge written first", "m: &m {k: merged}\nt:\n  <<: *m\n  k: own\n", "own"},
		{"explicit beats a merge written last", "m: &m {k: merged}\nt:\n  k: own\n  <<: *m\n", "own"},
		{"earlier map wins in a merge list", "a: &a {k: first}\nb: &b {k: second}\nt:\n  <<: [*a, *b]\n", "first"},
		{"later map fills a gap", "a: &a {x: 1}\nb: &b {k: second}\nt:\n  <<: [*a, *b]\n", "second"},
		{"null merge value", "t:\n  <<:\n", ""},
		{"scalar merge value", "t:\n  <<: x\n", ""},
		{"merge cycle", "t: &t\n  <<: [*t, *t, *t, *t, *t, *t]\n", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := parseMap(t, tt.src)
			n := root
			for i := 0; i+1 < len(root.Content); i += 2 {
				if root.Content[i].Value == "t" {
					n = root.Content[i+1]
				}
			}
			got := mapLookup(n, "k")
			switch {
			case tt.want == "" && got != nil:
				t.Fatalf("mapLookup = %q, want nil", got.Value)
			case tt.want != "" && (got == nil || got.Value != tt.want):
				t.Fatalf("mapLookup = %v, want %q", got, tt.want)
			}
		})
	}
}

// TestCheckShapeDocuments covers the C8.4/C8.6 audit. The manifest lists
// leaf verbs only, so a grouped tool's documents appear as
// `plumbing toolsmith shape <x>` and group commands never appear.
func TestCheckShapeDocuments(t *testing.T) {
	manifest := func(verbs ...string) string {
		var parts []string
		for _, v := range verbs {
			parts = append(parts, `{"name":"`+v+`","kind":"plumbing"}`)
		}
		return `{"verbs":[` + strings.Join(parts, ",") + `]}`
	}
	tests := []struct {
		name  string
		flows []string          // nil: no assets/flows directory; non-nil: it exists, holding these (empty: none)
		extra map[string]string // other files under the repo
		doc   string
		want  []Finding
	}{
		{
			name: "no assets/flows: no finding",
			doc:  manifest("plumbing sessions"),
		},
		{
			name:  "flat complete",
			flows: []string{"retro", "wake"},
			doc:   manifest("plumbing retro", "plumbing wake", "plumbing doc"),
		},
		{
			name:  "flat missing a document",
			flows: []string{"retro", "wake"},
			doc:   manifest("plumbing retro"),
			want:  []Finding{{"C8.4", "flow assets/flows/wake.md has no document verb `plumbing wake`"}},
		},
		{
			name:  "grouped complete",
			flows: []string{"retro", "wake"},
			doc:   manifest("plumbing toolsmith shape retro", "plumbing toolsmith shape wake", "plumbing toolsmith asset", "plumbing retro"),
		},
		{
			name:  "grouped missing a document",
			flows: []string{"retro", "wake"},
			doc:   manifest("plumbing toolsmith shape retro", "plumbing toolsmith asset"),
			want:  []Finding{{"C8.6", "flow assets/flows/wake.md has no document verb `plumbing toolsmith shape wake`"}},
		},
		{
			name:  "grouped document with no flow",
			flows: []string{"retro"},
			doc:   manifest("plumbing toolsmith shape retro", "plumbing toolsmith shape ghost", "plumbing toolsmith asset"),
			want:  []Finding{{"C8.6", "verb `plumbing toolsmith shape ghost` has no flow assets/flows/ghost.md"}},
		},
		{
			name:  "grouped stray member",
			flows: []string{"retro"},
			doc:   manifest("plumbing toolsmith shape retro", "plumbing toolsmith asset", "plumbing toolsmith extra"),
			want:  []Finding{{"C8.6", "verb `plumbing toolsmith extra` is not a member of the reserved `plumbing toolsmith` group (shape, asset)"}},
		},
		{
			name:  "grouped with no asset verb",
			flows: []string{"retro"},
			doc:   manifest("plumbing toolsmith shape retro"),
			want:  []Finding{{"C8.6", "the grouped layout has no asset verb `plumbing toolsmith asset`"}},
		},
		{
			name:  "grouped asset child is a stray, not the asset verb",
			flows: []string{"retro"},
			doc:   manifest("plumbing toolsmith shape retro", "plumbing toolsmith asset export"),
			want: []Finding{
				{"C8.6", "the grouped layout has no asset verb `plumbing toolsmith asset`"},
				{"C8.6", "verb `plumbing toolsmith asset export` is not a member of the reserved `plumbing toolsmith` group (shape, asset)"},
			},
		},
		{
			name:  "grouped bare shape leaf",
			flows: []string{"retro"},
			doc:   manifest("plumbing toolsmith shape retro", "plumbing toolsmith shape", "plumbing toolsmith asset"),
			want:  []Finding{{"C8.6", "verb `plumbing toolsmith shape` takes the shape as an argument; each shape needs its own document verb `plumbing toolsmith shape <x>`"}},
		},
		{
			name:  "empty flows directory, flat",
			flows: []string{},
			doc:   manifest("plumbing sessions"),
		},
		{
			name:  "empty flows directory, grouped: asset still required",
			flows: []string{},
			doc:   manifest("plumbing toolsmith asset"),
		},
		{
			name:  "non-md file and subdirectory are ignored",
			flows: []string{"retro"},
			extra: map[string]string{"assets/flows/notes.txt": "x", "assets/flows/sub.md/keep": "x"},
			doc:   manifest("plumbing retro"),
		},
		{
			name: "no assets/flows with a stray group member: no finding",
			doc:  manifest("plumbing toolsmith extra"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := t.TempDir()
			if tt.flows != nil {
				if err := os.MkdirAll(filepath.Join(repo, "assets", "flows"), 0o755); err != nil {
					t.Fatal(err)
				}
				for _, f := range tt.flows {
					writeFile(t, repo, "assets/flows/"+f+".md", "# "+f+"\n")
				}
			}
			for rel, c := range tt.extra {
				writeFile(t, repo, rel, c)
			}
			got := checkShapeDocuments(repo, []byte(tt.doc))
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("checkShapeDocuments = %v, want %v", got, tt.want)
			}
		})
	}
}
