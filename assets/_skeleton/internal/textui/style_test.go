package textui

import (
	"reflect"
	"testing"
	"unicode/utf8"
)

func TestStyleOf(t *testing.T) {
	plain := Style{}
	full := Style{Links: true, Color: true, Width: 80}
	for _, c := range []struct {
		name     string
		terminal bool
		env      map[string]string
		want     Style
	}{
		{"a pipe", false, nil, plain},
		{"a pipe, with a TERM", false, map[string]string{"TERM": "xterm-256color"}, plain},
		{"a terminal", true, map[string]string{"TERM": "xterm-256color"}, full},
		{"a dumb terminal", true, map[string]string{"TERM": "dumb"}, Style{Width: 80}},
		{"NO_COLOR keeps the links", true, map[string]string{"NO_COLOR": "1"}, Style{Links: true, Width: 80}},
		{"any NO_COLOR value counts", true, map[string]string{"NO_COLOR": "0"}, Style{Links: true, Width: 80}},
		{"an empty NO_COLOR does not count", true, map[string]string{"NO_COLOR": ""}, full},
		{"links off, 0", true, map[string]string{"FORCE_HYPERLINK": "0"}, Style{Color: true, Width: 80}},
		{"links off, false", true, map[string]string{"FORCE_HYPERLINK": "false"}, Style{Color: true, Width: 80}},
		{"links off, FALSE", true, map[string]string{"FORCE_HYPERLINK": "FALSE"}, Style{Color: true, Width: 80}},
		{"an empty FORCE_HYPERLINK does not count", true, map[string]string{"FORCE_HYPERLINK": ""}, full},
		{"links in a pipe", false, map[string]string{"FORCE_HYPERLINK": "1"}, Style{Links: true}},
		{"links on a dumb terminal", true, map[string]string{"FORCE_HYPERLINK": "yes", "TERM": "dumb"}, Style{Links: true, Width: 80}},
	} {
		got := StyleOf(c.terminal, 80, func(k string) string { return c.env[k] })
		if got != c.want {
			t.Errorf("%s: %+v; want %+v", c.name, got, c.want)
		}
	}
}

// Each span of a cut cell keeps its codes, and the "…" is in the last one.
func TestFitCutsAcrossSpans(t *testing.T) {
	c := Cell{{Text: "12345", URL: "https://x/1"}, {Text: "6789 123456789 12345"}, {Text: "tail"}}
	got := Style{Width: 24}.Fit(4, c)
	want := Cell{{Text: "12345", URL: "https://x/1"}, {Text: "6789 123456789…"}}
	if utf8.RuneCountInString(got[0].Text+got[1].Text) != 20 || !reflect.DeepEqual(got, want) {
		t.Errorf("got %q; want %q", got, want)
	}
}

// A URL that OSC 8 cannot carry, or that is not a web address, gives no link.
func TestOnlyASafeWebAddressIsALink(t *testing.T) {
	s := Style{Links: true}
	for _, url := range []string{"http://x/1", "https://x:8443/a?b=c#d"} {
		if got, want := s.Line(Cell{{Text: "#1", URL: url}}), "\x1b]8;;"+url+"\a#1\x1b]8;;\a"; got != want {
			t.Errorf("%q: %q; want %q", url, got, want)
		}
	}
	for _, url := range []string{
		"", "javascript:alert(1)", "file:///etc/passwd", "x/1", "https://x/\x1b]8;;", "https://x/\a", "https://x/\n1",
		"https://x/\x7f", "https://x/\u009c", "https://x/\x9c", "https://x/a b", "https://x/é",
	} {
		if got := s.Line(Cell{{Text: "#1", URL: url}}); got != "#1" {
			t.Errorf("%q: %q; want no link", url, got)
		}
	}
}

func TestLineCleansTheTextAndKeepsItsSpaces(t *testing.T) {
	c := Cell{{Text: "  a\x1b[31mb "}, {Text: "✓", Color: Green}}
	if got := (Style{}).Line(c); got != "  a [31mb ✓" {
		t.Errorf("plain: %q", got)
	}
	if got := (Style{Color: true}).Line(c); got != "  a [31mb \x1b[32m✓\x1b[39m\x1b[0m" {
		t.Errorf("color: %q", got)
	}
	if got := (Style{Links: true, Color: true}).Line(Text("text")); got != "text" {
		t.Errorf("no span with a look: %q", got)
	}
}

func TestBoldAndDimNeedColor(t *testing.T) {
	c := Cell{{Text: "a "}, {Text: "b", Color: Red}}
	for name, tt := range map[string]struct{ got, want string }{
		"plain bold": {Style{}.Bold(c), "a b"},
		"plain dim":  {Style{}.Dim(c), "a b"},
		"bold":       {Style{Color: true}.Bold(c), "\x1b[1ma \x1b[31mb\x1b[39m\x1b[0m"},
		"dim":        {Style{Color: true}.Dim(c), "\x1b[2ma \x1b[31mb\x1b[39m\x1b[0m"},
	} {
		if tt.got != tt.want {
			t.Errorf("%s: %q; want %q", name, tt.got, tt.want)
		}
	}
}

// The text direction, zero width and line separator characters too.
func TestClean(t *testing.T) {
	if got, want := Clean("a\x1b[31mb\tc\nd\u009be\u202ef\u200bg\u2028h é✓─"), "a [31mb c d e f g h é✓─"; got != want {
		t.Errorf("got %q; want %q", got, want)
	}
}
