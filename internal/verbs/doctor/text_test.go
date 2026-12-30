package doctor

import (
	"strings"
	"testing"

	"github.com/procrastivity/toolsmith/internal/checks"
	"github.com/procrastivity/toolsmith/internal/harness"
	"github.com/procrastivity/toolsmith/internal/textui"
)

func TestTextRows(t *testing.T) {
	target := func(name string, s harness.State) checks.TargetState {
		return checks.TargetState{Harness: name, State: s, BareInstall: true}
	}
	for _, tc := range []struct {
		name     string
		targets  []checks.TargetState
		findings []checks.Finding
		want     string
		blocks   bool
	}{
		{
			name:    "healthy",
			targets: []checks.TargetState{target("a", harness.Current), target("b", harness.Missing)},
			want: `toolsmith
  ✓ skills    current: a
  · skills    missing: b (optional: toolsmith install b)

no issues found
`,
		},
		{
			name:    "many stale files are one row and one command",
			targets: []checks.TargetState{target("a", harness.Stale), target("b", harness.Stale)},
			findings: []checks.Finding{
				{Code: checks.StaleHarnessCode, Message: "m1", Harness: "a", Fix: "toolsmith install a"},
				{Code: checks.StaleHarnessCode, Message: "m2", Harness: "a", Fix: "toolsmith install a"},
				{Code: checks.StaleHarnessCode, Message: "m3", Harness: "b", Fix: "toolsmith install b"},
			},
			want: `toolsmith
  ! skills    stale: a, b
              fix: toolsmith install

1 warning, nothing blocks toolsmith
`,
		},
		{
			name:     "a failing finding shows, also with no note and a healthy state",
			targets:  []checks.TargetState{target("a", harness.Current)},
			findings: []checks.Finding{{Code: "refusal.x", Message: "it is broken", Harness: "a"}},
			want: `toolsmith
  ✗ skills    a: current
              it is broken

1 problem blocks toolsmith
`,
			blocks: true,
		},
		{
			name:    "findings with no harness row get their own",
			targets: []checks.TargetState{target("a", harness.Current)},
			findings: []checks.Finding{
				{Code: "advisory.old-config", Message: "the config is old", Fix: "edit it"},
				{Code: "not-found.config", Message: "no config"},
				{Code: "advisory.about-a", Message: "a is slow", Harness: "a"},
			},
			want: `toolsmith
  ✓ skills    current: a
  ! check     advisory.old-config
              the config is old
              fix: edit it
  ✗ check     not-found.config
              no config
  ! check     advisory.about-a
              a is slow

1 problem blocks toolsmith, 2 warnings
`,
			blocks: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := textRows(tc.targets, tc.findings)
			var b strings.Builder
			if err := textui.RenderReadout(&b, textui.Style{}, toolName, "", rows); err != nil {
				t.Fatal(err)
			}
			if b.String() != tc.want {
				t.Errorf("got:\n%s\nwant:\n%s", b.String(), tc.want)
			}
			if err := findingsError(rows); (err != nil) != tc.blocks {
				t.Errorf("findingsError = %v, want an error: %v", err, tc.blocks)
			}
		})
	}
}
