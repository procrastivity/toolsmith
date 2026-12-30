package textui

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

// markColors has no color for Info.
var markColors = map[Mark]Color{OK: Green, Warning: Yellow, Problem: Red}

// Entry is one row of the readout of a doctor verb: its section, its mark, and
// the notes and fixes under it.
type Entry struct {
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

// RenderReadout writes the rows and then the summary to w, with one call of
// Write. It writes home as "~" where a path starts with it. An empty home
// changes nothing. With color, the headings are bold, the marks and the fixes
// have a color, and the notes are dim. Without its codes, the styled text is
// the plain text.
func RenderReadout(w io.Writer, style Style, tool, home string, rows []Entry) error {
	var b strings.Builder
	// The home folder goes first: a code before a path would hide its start
	// from tilde.
	write := func(first, rest, text string, look Span, line string) {
		prefix := first
		for _, t := range strings.Split(strings.TrimRight(text, "\n"), "\n") {
			t = strings.TrimRight(t, " \r")
			if t == "" {
				// No line ends with a space, and an empty line has no codes.
				b.WriteString(strings.TrimRight(prefix, " ") + "\n")
			} else {
				look.Text = tilde(t, home)
				b.WriteString(prefix + style.write(Cell{look}, line) + "\n")
			}
			prefix = rest
		}
	}

	section := ""
	problems, warnings := 0, 0
	for _, r := range rows {
		if r.Section != section {
			section = r.Section
			write("", "", section, Span{}, boldOn)
		}
		switch r.Mark {
		case Problem:
			problems++
		case Warning:
			warnings++
		}
		mark := style.write(Cell{{Text: glyphs[r.Mark], Color: markColors[r.Mark]}}, "")
		write("  "+mark+tilde(fmt.Sprintf(" %-9s ", r.Name), home), indent, r.Detail, Span{}, "")
		for _, note := range r.Notes {
			if note = strings.TrimRight(note, "\n"); note != "" {
				write(indent, indent, note, Span{}, dimOn)
			}
		}
		for _, fix := range r.Fixes {
			if fix = strings.TrimRight(fix, "\n"); fix != "" {
				write(indent, indent+strings.Repeat(" ", len(fixLabel)), fixLabel+fix, Span{Color: Blue}, "")
			}
		}
	}
	if len(rows) > 0 {
		b.WriteString("\n")
	}
	b.WriteString(tilde(summary(tool, problems, warnings), home) + "\n")

	_, err := io.WriteString(w, b.String())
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

// harnessRowName is the name of each row that HarnessEntries makes.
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
	// Fix is what repairs this harness. HarnessEntries uses it only for a
	// harness that gets a row of its own. Leave it empty when nothing does.
	Fix string
	// BareInstall says that the install command with no harness name reaches
	// this harness.
	BareInstall bool
}

// HarnessEntries groups the harnesses into rows of one section, in this order:
// one row for each harness that blocks or needs a look of its own, one row for
// the stale harnesses, one for the current ones and one for the missing ones.
// Within a group the order of the input stays.
func HarnessEntries(section, tool string, harnesses []Harness) []Entry {
	var rows []Entry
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
		row := Entry{Section: section, Name: harnessRowName, Mark: Warning, Detail: label + ": " + h.State, Notes: slices.Clone(h.Notes)}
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
		row := Entry{Section: section, Name: harnessRowName, Mark: Warning, Detail: group(stateStale, staleLabels), Notes: staleNotes}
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
		rows = append(rows, Entry{Section: section, Name: harnessRowName, Mark: OK, Detail: group(stateCurrent, current)})
	}
	if len(missing) > 0 {
		target := "<harness>"
		if len(missing) == 1 {
			target = missing[0]
		}
		detail := group(stateMissing, missingLabels) + " (optional: " + tool + " install " + target + ")"
		rows = append(rows, Entry{Section: section, Name: harnessRowName, Mark: Info, Detail: detail})
	}
	return rows
}

func group(state string, names []string) string {
	return state + ": " + strings.Join(names, ", ")
}
