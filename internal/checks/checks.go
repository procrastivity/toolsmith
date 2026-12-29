// Package checks is doctor's pluggable check registry (C4.7): doctor grows
// by registering a new Check here and in the doctor verb's call site, never
// by a second command or a second output path. Findings are a flat list
// with no severity levels; a code with the
// "advisory." prefix never fails the run.
package checks

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/procrastivity/toolsmith/internal/buildinfo"
	"github.com/procrastivity/toolsmith/internal/harness"
	"github.com/procrastivity/toolsmith/internal/harness/registry"
	"github.com/procrastivity/toolsmith/internal/manifest"
)

// Finding is one reported condition: a stable dotted machine code, the
// human-readable message, and the optional fields of C4.7.
type Finding = harness.Finding

// Check is one doctor check. Every check reports every instance of its
// condition present at the time of the run — never just the first (C4.7).
type Check func() ([]Finding, error)

// Run executes checks in order and concatenates their findings. A check
// error aborts the run — that is an I/O failure, not a finding.
func Run(cs ...Check) ([]Finding, error) {
	var findings []Finding
	for _, c := range cs {
		fs, err := c()
		if err != nil {
			return nil, err
		}
		findings = append(findings, fs...)
	}
	return findings, nil
}

// StaleHarnessCode is the advisory code for a generated harness artifact
// the current binary would render differently — drift the user resolves by
// re-running install, so it never fails doctor.
const StaleHarnessCode = "advisory.stale-harness-artifact"

// TargetState is one registered harness's reported drift state — the
// per-target fact doctor's --json and text output carry beside findings
// (C4.5).
type TargetState struct {
	Harness    string                   `json:"harness"`
	Dir        string                   `json:"dir"`
	State      harness.State            `json:"state"`
	Components []harness.ComponentState `json:"components,omitempty"`
	// BareInstall says that install with no harness name reaches this harness.
	BareInstall bool `json:"-"`
}

// HarnessTargets derives every registered harness's drift state
// (harness.Status, C4.6's three comparisons folded into C4.5's six
// states) in registry.All's order, and returns both doctor's findings and
// the per-target states doctor reports beside them. root is the
// *cobra.Command NewRootCommand is assembling, captured by reference — the
// same pattern install uses — so the manifest this builds reflects every
// verb actually registered.
//
// One registry walk gives both, because the state already needs each
// target's install dir and generated files.
//
// Findings by state (C4.7: advisory codes never fail the run):
//   - Current, Missing: no finding.
//   - Stale: the per-file advisory.stale-harness-artifact findings, one
//     per drifted file, exhaustively.
//   - Modified: those same per-file findings too (binary-vs-stamp is
//     independent of disk, C4.6), plus one
//     advisory.modified-harness-target finding.
//   - UnownedConflict: one advisory.unowned-harness-target finding.
//   - Incompatible: one refusal.incompatible-harness-target finding, and
//     no per-file findings — a stamp Status could not trust cannot be
//     diffed against either. This is the one state that fails the run,
//     because its code keeps the "refusal." prefix.
func HarnessTargets(root *cobra.Command, build buildinfo.Info) ([]Finding, []TargetState, error) {
	m, err := manifest.Build(root, build)
	if err != nil {
		return nil, nil, err
	}

	var findings []Finding
	targets := make([]TargetState, 0, len(registry.All))

	for _, h := range registry.All {
		if h.Plan != nil {
			components, err := h.Plan(&m)
			if err != nil {
				return nil, nil, err
			}
			t, err := harness.NewTarget(h.Name, components)
			if err != nil {
				return nil, nil, err
			}
			i, err := t.Inspect()
			if err != nil {
				return nil, nil, err
			}
			targets = append(targets, TargetState{Harness: h.Name, Dir: t.Dir, State: i.State, Components: i.Components, BareInstall: h.Available()})
			findings = append(findings, i.Findings...)
			continue
		}
		dir, err := h.InstallDir()
		if err != nil {
			return nil, nil, err
		}
		files, err := h.Generate(m)
		if err != nil {
			return nil, nil, err
		}
		state, err := harness.Status(dir, files)
		if err != nil {
			return nil, nil, err
		}
		targets = append(targets, TargetState{Harness: h.Name, Dir: dir, State: state, BareInstall: h.Available()})

		var own []Finding
		if state == harness.Stale || state == harness.Modified {
			if own, err = staleFileFindings(h.Name, dir, files); err != nil {
				return nil, nil, err
			}
		}
		var d drift
		switch state {
		case harness.Modified, harness.UnownedConflict, harness.Incompatible:
			if d, err = describeDrift(dir, state, files); err != nil {
				return nil, nil, err
			}
			f := driftFinding(h.Name, dir, state)
			f.Paths, f.Notes = d.paths, d.notes
			own = append(own, f)
		}
		// Each finding gets the fix of the whole target.
		for i := range own {
			own[i].Fix = treeFix(h.Name, state, d)
		}
		findings = append(findings, own...)
	}

	return findings, targets, nil
}

// staleFileFindings reports the per-file advisory.stale-harness-artifact
// findings for a target whose stamp is known to parse and match
// manifest.SchemaVersion (Stale and Modified both establish that before
// calling this) — the binary-vs-stamp comparison, independent of whatever
// disk-vs-stamp said (C4.6). files is the current binary's generated
// output, already rendered by the caller, so this never re-generates it. The
// message has the full path: a harness with more than one target can have the
// same file name, such as SKILL.md, in each.
func staleFileFindings(harnessName, dir string, files map[string][]byte) ([]Finding, error) {
	stamp, ok, err := manifest.ReadStamp(dir)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, nil
	}

	want := manifest.ChecksumFiles(files)
	drifted := manifest.Drift(want, stamp)
	findings := make([]Finding, 0, len(drifted))
	for _, d := range drifted {
		path := filepath.Join(dir, filepath.FromSlash(d.Path))
		findings = append(findings, Finding{
			Code:    StaleHarnessCode,
			Harness: harnessName,
			Paths:   []string{path},
			Message: fmt.Sprintf("found: %s harness artifact %s %s since last install; run `toolsmith install %s` to refresh it",
				harnessName, path, d.Reason, harnessName),
		})
	}
	return findings, nil
}

// driftFindingCodes gives doctor's finding code for each unsafe state.
// Only incompatible fails the run, so it alone keeps the refusal code;
// the other two are advisory (C4.7).
var driftFindingCodes = map[harness.State]string{
	harness.UnownedConflict: "advisory.unowned-harness-target",
	harness.Modified:        "advisory.modified-harness-target",
	harness.Incompatible:    harness.CodeIncompatible,
}

// driftFinding reports an unsafe state with the same fact and remedy that
// install's refusal names (harness.Risk, harness.ForceRemedy).
func driftFinding(harnessName, dir string, state harness.State) Finding {
	return Finding{
		Code:    driftFindingCodes[state],
		Harness: harnessName,
		Message: fmt.Sprintf("found: %s — %s", harness.Risk(harnessName, dir, state), harness.ForceRemedy(harnessName, state)),
	}
}
