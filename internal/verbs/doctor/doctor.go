// Package doctor implements the `toolsmith doctor` verb: it reports every
// registered harness target's drift state (C4.5) and every finding, with no
// severity levels (C4.7). Only a code without the "advisory." prefix fails the
// run. --json lists each target and finding; the text groups them into one row
// for each set of harnesses in the same state (text.go). A tool grows doctor by registering checks, never
// by a second command or a second output path.
package doctor

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/procrastivity/toolsmith/internal/buildinfo"
	"github.com/procrastivity/toolsmith/internal/checks"
	"github.com/procrastivity/toolsmith/internal/cliflags"
	"github.com/procrastivity/toolsmith/internal/iostreams"
	"github.com/procrastivity/toolsmith/internal/surface"
	"github.com/procrastivity/toolsmith/internal/textui"
)

import "github.com/procrastivity/toolsmith/internal/toolsmitherr"

// Command constructs the `toolsmith doctor` verb. root is the
// *cobra.Command NewRootCommand is assembling, captured by reference — the
// same pattern manifest/install use — so checks.HarnessTargets reads the
// manifest every verb ultimately registered on it.
func Command(streams *iostreams.Streams, build buildinfo.Info, root *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "diagnose this host's toolsmith installation",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			flags := cliflags.FromContext(cmd.Context())

			// HarnessTargets returns both findings and per-target state
			// from one registry walk (internal/checks), so there is
			// nothing left for the generic checks.Run to compose here;
			// a future check with no per-target state would run through
			// checks.Run and have its findings appended below.
			findings, targets, err := checks.HarnessTargets(root, build)
			if err != nil {
				return err
			}

			rows := textRows(targets, findings)

			if flags.JSON {
				out := findings
				if out == nil {
					out = []checks.Finding{}
				}
				b, err := json.Marshal(struct {
					Findings []checks.Finding     `json:"findings"`
					Targets  []checks.TargetState `json:"targets"`
				}{Findings: out, Targets: targets})
				if err != nil {
					return err
				}
				if _, err := fmt.Fprintln(streams.Out, string(b)); err != nil {
					return err
				}
				return findingsError(rows)
			}

			home, err := os.UserHomeDir()
			if err != nil {
				home = "" // the paths stay in full
			}
			if err := textui.RenderReadout(streams.Out, streams.Style, toolName, home, rows); err != nil {
				return err
			}
			return findingsError(rows)
		},
	}
	surface.Annotate(cmd, surface.Plumbing)
	return cmd
}

// findingsError signals doctor's exit posture: nil when no row fails the
// run, else one error that counts the rows that do, as the summary of the text
// does. Each failing finding has a row that fails (textRows), and an
// advisory finding never does (C4.7).
func findingsError(rows []textui.Entry) error {
	failing := 0
	for _, r := range rows {
		if r.Mark == textui.Problem {
			failing++
		}
	}
	switch failing {
	case 0:
		return nil
	case 1:
		return toolsmitherr.New("doctor.findings-present", "1 problem blocks toolsmith; see above")
	}
	return toolsmitherr.New("doctor.findings-present", fmt.Sprintf("%d problems block toolsmith; see above", failing))
}
