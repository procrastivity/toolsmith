// Package readout renders the text output of a doctor verb: rows under section
// headings, the notes and fixes of each row, and a one-line summary. It imports
// only the standard library and holds no text about one tool, so another tool
// can copy it unchanged. The tool name is always a parameter.
package readout

import (
	"cmp"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
)

// Mark says how much a row needs the reader. The zero value is Info.
type Mark int

// The marks of a row.
const (
	// Info is a row that states a fact.
	Info Mark = iota
	// OK is a healthy row.
	OK
	// Warning is a row that does not stop the tool.
	Warning
	// Problem is a row that fails the run.
	Problem
)

var glyphs = map[Mark]string{Info: "·", OK: "✓", Warning: "!", Problem: "✗"}

// Row is one entry of the readout.
type Row struct {
	// Section is the heading of the row. A heading is printed each time it
	// differs from the one of the row before.
	Section string
	Name    string
	Mark    Mark
	Detail  string
	// Notes explain the row. Each can have more than one line.
	Notes []string
	// Fixes are what the reader can do. Each gets its own "fix:" line.
	Fixes []string
}

// The indents are the column where the detail of a row starts.
const (
	fixLabel = "fix: "
	indent   = "              "
)

// Render writes the rows and then the summary to w, with one call of Write.
// It writes home as "~" where a path starts with it. An empty home
// changes nothing.
func Render(w io.Writer, tool, home string, rows []Row) error {
	var b strings.Builder
	section := ""
	problems, warnings := 0, 0
	for _, r := range rows {
		if r.Section != section {
			section = r.Section
			b.WriteString(section + "\n")
		}
		switch r.Mark {
		case Problem:
			problems++
		case Warning:
			warnings++
		}
		writeText(&b, fmt.Sprintf("  %s %-9s ", glyphs[r.Mark], r.Name), indent, r.Detail)
		for _, note := range r.Notes {
			if note = strings.TrimRight(note, "\n"); note != "" {
				writeText(&b, indent, indent, note)
			}
		}
		for _, fix := range r.Fixes {
			if fix = strings.TrimRight(fix, "\n"); fix != "" {
				writeText(&b, indent+fixLabel, indent+strings.Repeat(" ", len(fixLabel)), fix)
			}
		}
	}
	if len(rows) > 0 {
		b.WriteString("\n")
	}
	b.WriteString(summary(tool, problems, warnings) + "\n")

	_, err := io.WriteString(w, tilde(b.String(), home))
	return err
}

// tilde writes home as "~" in text, only where a path starts with it: a path
// separator follows, and no character of a longer path comes before.
func tilde(text, home string) string {
	sep := string(filepath.Separator)
	if home = strings.TrimRight(home, sep); home == "" {
		return text
	}
	// A string scan, because home can hold bytes that are not valid UTF-8.
	var out strings.Builder
	done := 0
	for from := 0; ; {
		i := strings.Index(text[from:], home+sep)
		if i < 0 {
			break
		}
		i += from
		if i > 0 && inPath(text[i-1]) {
			from = i + 1
			continue
		}
		out.WriteString(text[done:i] + "~" + sep)
		done = i + len(home+sep)
		from = done
	}
	return out.String() + text[done:]
}

// inPath reports whether c before a path makes it part of a longer path.
func inPath(c byte) bool {
	return c == '_' || c == '.' || c == '/' || c == '\\' || c == '-' ||
		c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// writeText writes text with first before its first line and rest before each
// other line. No line ends with a space.
func writeText(b *strings.Builder, first, rest, text string) {
	prefix := first
	for _, line := range strings.Split(strings.TrimRight(text, "\n"), "\n") {
		b.WriteString(strings.TrimRight(prefix+line, " \r") + "\n")
		prefix = rest
	}
}

// summary counts rows, not findings.
func summary(tool string, problems, warnings int) string {
	switch {
	case problems == 0 && warnings == 0:
		return "no issues found"
	case problems == 0:
		return count(warnings, "warning") + ", nothing blocks " + tool
	}
	verb := "block"
	if problems == 1 {
		verb = "blocks"
	}
	s := count(problems, "problem") + " " + verb + " " + tool
	if warnings > 0 {
		s += ", " + count(warnings, "warning")
	}
	return s
}

func count(n int, noun string) string {
	if n != 1 {
		noun += "s"
	}
	return fmt.Sprintf("%d %s", n, noun)
}

// The harness states. Any other state gets a row of its own.
const (
	stateCurrent = "current"
	stateStale   = "stale"
	stateMissing = "missing"
)

// harnessRowName is the name of each row that HarnessRows makes.
const harnessRowName = "skills"

// Harness is the state of the skills in one harness.
type Harness struct {
	// Name is what the install command takes.
	Name string
	// Label is the name that the rows show, for example with a count of the
	// skills. Empty means Name.
	Label string
	State string
	// Blocks says that this harness fails the run. It can be true for any
	// state, for example "current" with a pending operation.
	Blocks bool
	Notes  []string
	// Fix is what repairs this harness. HarnessRows uses it only for a
	// harness that gets a row of its own. Leave it empty when nothing does.
	Fix string
	// BareInstall says that the install command with no harness name reaches
	// this harness.
	BareInstall bool
}

// HarnessRows groups the harnesses into rows of one section, in this order:
// one row for each harness that blocks or needs a look of its own, one row for
// the stale harnesses, one for the current ones and one for the missing ones.
// Within a group the order of the input stays.
func HarnessRows(section, tool string, harnesses []Harness) []Row {
	var rows []Row
	var stale, staleLabels, staleNotes, current, missing, missingLabels []string
	bare := true // the bare install reaches every stale harness
	for _, h := range harnesses {
		label := cmp.Or(h.Label, h.Name)
		if !h.Blocks {
			switch h.State {
			case stateStale:
				stale = append(stale, h.Name)
				staleLabels = append(staleLabels, label)
				bare = bare && h.BareInstall
				// The stale harnesses share one row, so each note names its
				// harness.
				for _, note := range h.Notes {
					staleNotes = append(staleNotes, label+": "+note)
				}
				continue
			case stateCurrent:
				current = append(current, label)
				continue
			case stateMissing:
				missing = append(missing, h.Name)
				missingLabels = append(missingLabels, label)
				continue
			}
		}
		row := Row{Section: section, Name: harnessRowName, Mark: Warning, Detail: label + ": " + h.State, Notes: slices.Clone(h.Notes)}
		if h.Blocks {
			row.Mark = Problem
		}
		if h.Fix != "" {
			row.Fixes = []string{h.Fix}
		}
		rows = append(rows, row)
	}
	alone := len(rows) // the rows of the harnesses that are not in a group

	if len(stale) > 0 {
		row := Row{Section: section, Name: harnessRowName, Mark: Warning, Detail: group(stateStale, staleLabels), Notes: staleNotes}
		// The bare command also installs into each available harness that has
		// no skills, so it is the fix only when no such harness can exist. It
		// skips a harness that it does not detect, so it must reach them all.
		if len(stale) > 1 && len(missing) == 0 && alone == 0 && bare {
			row.Fixes = []string{tool + " install"}
		} else {
			for _, name := range stale {
				row.Fixes = append(row.Fixes, tool+" install "+name)
			}
		}
		rows = append(rows, row)
	}
	if len(current) > 0 {
		rows = append(rows, Row{Section: section, Name: harnessRowName, Mark: OK, Detail: group(stateCurrent, current)})
	}
	if len(missing) > 0 {
		target := "<harness>"
		if len(missing) == 1 {
			target = missing[0]
		}
		detail := group(stateMissing, missingLabels) + " (optional: " + tool + " install " + target + ")"
		rows = append(rows, Row{Section: section, Name: harnessRowName, Mark: Info, Detail: detail})
	}
	return rows
}

func group(state string, names []string) string {
	return state + ": " + strings.Join(names, ", ")
}
