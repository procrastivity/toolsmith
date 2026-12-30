// Package textui writes the human text of a command: styled lines, and the
// readout of a doctor verb. It imports only the standard library and holds no
// text about one tool, and its tests are in the package itself. So another
// tool can copy the directory unchanged.
package textui

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Style says what the output can carry besides text. The zero value is plain:
// text only, in its full length. It is for human text, never for JSON.
type Style struct {
	// Links makes the text of a span with a URL clickable (OSC 8).
	Links bool
	// Color writes the colors, and the bold and dim lines.
	Color bool
	// Width is the number of columns of the terminal. 0 means no limit.
	Width int
}

// StyleOf is the style for a stdout that is a terminal or not, with width
// columns, in the environment getenv. A width of 0 means no limit.
//
// No terminal can be asked if it supports links, and one without support shows
// the text only. So links are on for each terminal, and FORCE_HYPERLINK
// overrides that in both directions.
func StyleOf(terminal bool, width int, getenv func(string) string) Style {
	var s Style
	capable := terminal && getenv("TERM") != "dumb"
	switch strings.ToLower(getenv("FORCE_HYPERLINK")) {
	case "":
		s.Links = capable
	case "0", "false":
	default:
		s.Links = true
	}
	s.Color = capable && getenv("NO_COLOR") == ""
	if terminal {
		s.Width = width
	}
	return s
}

// Color is a foreground color, as its SGR code. The zero value is the color of
// the line.
type Color int

// The colors of a span.
const (
	Red     Color = 31
	Green   Color = 32
	Yellow  Color = 33
	Blue    Color = 34
	Magenta Color = 35
)

// Span is a piece of text with one look.
type Span struct {
	Text string
	// URL is the target of a link, or empty.
	URL   string
	Color Color
}

// Cell is the content of one cell, or of one line outside a table.
type Cell []Span

// Text is a cell of plain text.
func Text(s string) Cell { return Cell{{Text: s}} }

const (
	ellipsis = "…"
	// minCut is the least room that a cut text gets. Less text says nothing, so
	// a narrower terminal wraps the line.
	minCut = 20

	boldOn    = "\x1b[1m"
	dimOn     = "\x1b[2m"
	colorOff  = "\x1b[39m" // the default color: it leaves bold and dim on, and a full reset does not
	reset     = "\x1b[0m"
	linkStart = "\x1b]8;;"
	linkEnd   = "\a"
)

// Line is the text of c as one line outside a table. Each span goes through
// Clean.
func (s Style) Line(c Cell) string { return s.write(clean(c), "") }

// Dim is the text of c as one dim line outside a table. It is dim only with
// Color. Each span goes through Clean.
func (s Style) Dim(c Cell) string { return s.write(clean(c), dimOn) }

// Bold is the text of c as one bold line outside a table. It is bold only with
// Color. Each span goes through Clean.
func (s Style) Bold(c Cell) string { return s.write(clean(c), boldOn) }

// Fit cuts c, with "…", to the columns that stay after the first used ones. It
// does not cut when there is no limit, or when fewer than 20 columns stay. It
// counts one column for each rune.
func (s Style) Fit(used int, c Cell) Cell {
	room := s.Width - used
	if s.Width == 0 || room < minCut || c.width() <= room {
		return c
	}
	room -= utf8.RuneCountInString(ellipsis)
	var out Cell
	for _, sp := range c {
		runes := []rune(sp.Text)
		if len(runes) >= room {
			sp.Text = string(runes[:room]) + ellipsis
			return append(out, sp)
		}
		room -= len(runes)
		out = append(out, sp)
	}
	return out
}

// write puts the codes around the text of each span, and nothing else. line is
// the code for the whole line, or empty.
func (s Style) write(c Cell, line string) string {
	var b strings.Builder
	styled := false
	if line != "" && s.Color {
		b.WriteString(line)
		styled = true
	}
	for _, sp := range c {
		text := sp.Text
		if s.Links && text != "" && linkable(sp.URL) {
			text = linkStart + sp.URL + linkEnd + text + linkStart + linkEnd
		}
		if s.Color && sp.Text != "" && sp.Color != 0 {
			text = "\x1b[" + strconv.Itoa(int(sp.Color)) + "m" + text + colorOff
			styled = true
		}
		b.WriteString(text)
	}
	if styled {
		b.WriteString(reset)
	}
	return b.String()
}

// linkable is true for a web address of printable ASCII with no space. OSC 8
// allows no other character, and a control character could end the link code
// and start another one.
func linkable(url string) bool {
	if !strings.HasPrefix(url, "https://") && !strings.HasPrefix(url, "http://") {
		return false
	}
	return !strings.ContainsFunc(url, func(r rune) bool { return r <= ' ' || r > '~' })
}

func (c Cell) width() int {
	n := 0
	for _, sp := range c {
		n += utf8.RuneCountInString(sp.Text)
	}
	return n
}

func clean(c Cell) Cell {
	out := make(Cell, len(c))
	for i, sp := range c {
		sp.Text = Clean(sp.Text)
		out[i] = sp
	}
	return out
}

// Clean replaces each character of s that is not printable with a space, so
// that text from another program cannot break a line, send an escape code,
// change the text direction or hide a character.
func Clean(s string) string {
	return strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return ' '
		}
		return r
	}, s)
}
