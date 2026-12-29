package doctor

import (
	"slices"
	"strings"

	"github.com/procrastivity/toolsmith/internal/checks"
	"github.com/procrastivity/toolsmith/internal/harness"
	"github.com/procrastivity/toolsmith/internal/readout"
)

const toolName = "toolsmith"

// textRows are the rows of the text readout: those of the harnesses, then one
// for each finding that no harness row shows. The text may leave out detail,
// but never a target that is not healthy or a finding that fails the run
// (C4.7).
func textRows(targets []checks.TargetState, findings []checks.Finding) []readout.Row {
	shown := make([]bool, len(findings))
	harnesses := make([]readout.Harness, 0, len(targets))
	for _, t := range targets {
		h := readout.Harness{Name: t.Harness, State: string(t.State), BareInstall: t.BareInstall}
		healthy := t.State == harness.Current || t.State == harness.Missing
		for i, f := range findings {
			// The row of a healthy harness shows no notes, so an advisory
			// about one needs a row of its own.
			if f.Harness != t.Harness || (healthy && !blocks(f)) {
				continue
			}
			shown[i] = true
			h.Blocks = h.Blocks || blocks(f)
			if f.Fix != "" {
				h.Fix = f.Fix
			}
			notes := f.Notes
			// The state and the fix say all that a person needs of a stale
			// file. A failing finding always shows.
			if len(notes) == 0 && blocks(f) {
				notes = []string{f.Message}
			}
			for _, note := range notes {
				if !slices.Contains(h.Notes, note) {
					h.Notes = append(h.Notes, note)
				}
			}
		}
		harnesses = append(harnesses, h)
	}

	rows := readout.HarnessRows(toolName, toolName, harnesses)
	for i, f := range findings {
		if shown[i] {
			continue
		}
		row := readout.Row{Section: toolName, Name: "check", Mark: readout.Warning, Detail: f.Code, Notes: f.Notes}
		if blocks(f) {
			row.Mark = readout.Problem
		}
		if len(row.Notes) == 0 {
			row.Notes = []string{f.Message}
		}
		if f.Fix != "" {
			row.Fixes = []string{f.Fix}
		}
		rows = append(rows, row)
	}
	return rows
}

// blocks reports whether f fails the run.
func blocks(f checks.Finding) bool {
	return !strings.HasPrefix(f.Code, "advisory.")
}
