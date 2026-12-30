package textui

import (
	"errors"
	"io"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func render(t *testing.T, home string, rows []Entry) string {
	t.Helper()
	var b strings.Builder
	if err := RenderReadout(&b, Style{}, "tool", home, rows); err != nil {
		t.Fatalf("RenderReadout: %v", err)
	}
	return b.String()
}

func TestRenderReadout_Rows(t *testing.T) {
	got := render(t, "/home/u", []Entry{
		{Section: "tool", Name: "config", Mark: OK, Detail: "shipped defaults"},
		{Section: "tool", Name: "zulip", Mark: Info, Detail: "not checked"},
		{
			Section: "project", Name: "labels", Mark: Warning, Detail: "2 labels do not exist",
			Notes: []string{"a, b\nsecond line\n\nfourth line\n", ""},
		},
		{
			Section: "project", Name: "gitlab", Mark: Problem, Detail: "no token",
			Fixes: []string{"set the token", "or log in:\nrun login", ""},
		},
	})
	want := `tool
  ✓ config    shipped defaults
  · zulip     not checked
project
  ! labels    2 labels do not exist
              a, b
              second line

              fourth line
  ✗ gitlab    no token
              fix: set the token
              fix: or log in:
                   run login

1 problem blocks tool, 1 warning
`
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestRenderReadout_MultiLineDetail(t *testing.T) {
	got := render(t, "", []Entry{{Section: "s", Name: "n", Mark: OK, Detail: "one\ntwo"}})
	want := "s\n  ✓ n         one\n              two\n\nno issues found\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRenderReadout_Summary(t *testing.T) {
	tests := []struct {
		problems, warnings int
		want               string
	}{
		{0, 0, "no issues found"},
		{0, 1, "1 warning, nothing blocks tool"},
		{0, 2, "2 warnings, nothing blocks tool"},
		{1, 0, "1 problem blocks tool"},
		{2, 0, "2 problems block tool"},
		{1, 1, "1 problem blocks tool, 1 warning"},
		{2, 1, "2 problems block tool, 1 warning"},
		{1, 2, "1 problem blocks tool, 2 warnings"},
	}
	for _, tt := range tests {
		// OK and Info rows do not count, and notes and fixes do not either.
		rows := []Entry{{Section: "s", Mark: OK}, {Section: "s", Mark: Info}}
		for range tt.problems {
			rows = append(rows, Entry{Section: "s", Mark: Problem, Notes: []string{"a", "b"}})
		}
		for range tt.warnings {
			rows = append(rows, Entry{Section: "s", Mark: Warning, Fixes: []string{"a", "b"}})
		}
		got := render(t, "", rows)
		if !strings.HasSuffix(got, "\n\n"+tt.want+"\n") {
			t.Errorf("%d problems, %d warnings: got %q, want the summary %q", tt.problems, tt.warnings, got, tt.want)
		}
	}
}

func TestRenderReadout_Empty(t *testing.T) {
	if got := render(t, "/home/u", nil); got != "no issues found\n" {
		t.Errorf("got %q", got)
	}
}

func TestRenderReadout_Home(t *testing.T) {
	const text = "/home/u/a /home/u /home/user/b /home/u/c /backup/home/u/d (/home/u/e)"
	tests := []struct{ home, want string }{
		{"/home/u", "~/a /home/u /home/user/b ~/c /backup/home/u/d (~/e)"},
		{"/home/u/", "~/a /home/u /home/user/b ~/c /backup/home/u/d (~/e)"},
		{"", text},
		{"/", text},
	}
	for _, tt := range tests {
		got := render(t, tt.home, []Entry{{Section: "s", Name: "n", Detail: text, Notes: []string{text}, Fixes: []string{text}}})
		want := "s\n  · n         " + tt.want + "\n" +
			"              " + tt.want + "\n" +
			"              fix: " + tt.want + "\n\nno issues found\n"
		if got != want {
			t.Errorf("home %q:\ngot  %q\nwant %q", tt.home, got, want)
		}
	}
}

type failWriter struct{ err error }

func (w failWriter) Write([]byte) (int, error) { return 0, w.err }

func TestRenderReadout_WriteError(t *testing.T) {
	want := errors.New("closed")
	for _, rows := range [][]Entry{nil, {{Section: "s", Name: "n"}}} {
		if err := RenderReadout(failWriter{want}, Style{}, "tool", "", rows); !errors.Is(err, want) {
			t.Errorf("rows %v: err = %v, want %v", rows, err, want)
		}
	}
	if err := RenderReadout(io.Discard, Style{}, "tool", "", nil); err != nil {
		t.Errorf("err = %v", err)
	}
}

func skills(mark Mark, detail string, fixes ...string) Entry {
	return Entry{Section: "tool", Name: "skills", Mark: mark, Detail: detail, Fixes: fixes}
}

func TestHarnessRows(t *testing.T) {
	tests := []struct {
		name string
		in   []Harness
		want []Entry
	}{
		{name: "empty"},
		{
			name: "one current",
			in:   []Harness{{Name: "a", State: "current"}},
			want: []Entry{skills(OK, "current: a")},
		},
		{
			name: "all current",
			in:   []Harness{{Name: "a", State: "current"}, {Name: "b", State: "current"}},
			want: []Entry{skills(OK, "current: a, b")},
		},
		{
			name: "one missing",
			in:   []Harness{{Name: "a", State: "missing"}},
			want: []Entry{skills(Info, "missing: a (optional: tool install a)")},
		},
		{
			name: "two missing",
			in:   []Harness{{Name: "a", State: "missing"}, {Name: "b", State: "missing"}},
			want: []Entry{skills(Info, "missing: a, b (optional: tool install <harness>)")},
		},
		{
			name: "one stale",
			in:   []Harness{{Name: "a", State: "stale"}, {Name: "b", State: "current"}},
			want: []Entry{skills(Warning, "stale: a", "tool install a"), skills(OK, "current: b")},
		},
		{
			name: "several stale, the bare command",
			in:   []Harness{{Name: "a", State: "stale", BareInstall: true}, {Name: "b", State: "current"}, {Name: "c", State: "stale", BareInstall: true}},
			want: []Entry{skills(Warning, "stale: a, c", "tool install"), skills(OK, "current: b")},
		},
		{
			name: "several stale, one that the bare command skips",
			in:   []Harness{{Name: "a", State: "stale", BareInstall: true}, {Name: "b", State: "stale"}},
			want: []Entry{skills(Warning, "stale: a, b", "tool install a", "tool install b")},
		},
		{
			name: "several stale, with a missing harness",
			in:   []Harness{{Name: "a", State: "stale", BareInstall: true}, {Name: "b", State: "stale", BareInstall: true}, {Name: "c", State: "missing"}},
			want: []Entry{
				skills(Warning, "stale: a, b", "tool install a", "tool install b"),
				skills(Info, "missing: c (optional: tool install c)"),
			},
		},
		{
			name: "several stale, with a harness of its own",
			in:   []Harness{{Name: "a", State: "stale", BareInstall: true}, {Name: "b", State: "stale", BareInstall: true}, {Name: "c", State: "modified", Fix: "fix c"}},
			want: []Entry{skills(Warning, "c: modified", "fix c"), skills(Warning, "stale: a, b", "tool install a", "tool install b")},
		},
		{
			name: "modified",
			in:   []Harness{{Name: "a", State: "modified", Fix: "tool install a --force"}},
			want: []Entry{skills(Warning, "a: modified", "tool install a --force")},
		},
		{
			name: "unowned",
			in:   []Harness{{Name: "a", State: "unowned_conflict", Fix: "tool install a --force"}},
			want: []Entry{skills(Warning, "a: unowned_conflict", "tool install a --force")},
		},
		{
			name: "incompatible keeps the fix of the caller",
			in:   []Harness{{Name: "a", State: "incompatible", Blocks: true, Fix: "tool install a --force"}},
			want: []Entry{skills(Problem, "a: incompatible", "tool install a --force")},
		},
		{
			name: "incompatible with a pending operation",
			in:   []Harness{{Name: "a", State: "incompatible", Blocks: true, Fix: "tool install a --recover"}},
			want: []Entry{skills(Problem, "a: incompatible", "tool install a --recover")},
		},
		{
			name: "incompatible with no fix",
			in:   []Harness{{Name: "a", State: "incompatible"}},
			want: []Entry{skills(Warning, "a: incompatible")},
		},
		{
			name: "labels show, and the commands take the names",
			in: []Harness{
				{Name: "a", Label: "a (2 of 6)", State: "stale", Notes: []string{"n"}},
				{Name: "b", Label: "B", State: "current"},
				{Name: "c", Label: "C", State: "missing"},
				{Name: "d", Label: "D", State: "modified"},
			},
			want: []Entry{
				skills(Warning, "D: modified"),
				{Section: "tool", Name: "skills", Mark: Warning, Detail: "stale: a (2 of 6)", Notes: []string{"a (2 of 6): n"}, Fixes: []string{"tool install a"}},
				skills(OK, "current: B"),
				skills(Info, "missing: C (optional: tool install c)"),
			},
		},
		{
			name: "unknown state",
			in:   []Harness{{Name: "a", State: "other"}},
			want: []Entry{skills(Warning, "a: other")},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := HarnessEntries("tool", "tool", tt.in); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got  %#v\nwant %#v", got, tt.want)
			}
		})
	}
}

func TestHarnessRows_Mixed(t *testing.T) {
	notes := []string{"a note"}
	got := HarnessEntries("tool", "tool", []Harness{
		{Name: "a", State: "missing"},
		{Name: "b", State: "current"},
		{Name: "c", State: "stale", Notes: []string{"old"}},
		{Name: "d", State: "current", Blocks: true, Notes: notes, Fix: "tool install d --recover"},
		{Name: "e", State: "stale", Blocks: true},
		{Name: "f", State: "missing", Blocks: true},
		{Name: "g", State: "modified"},
	})
	pending := skills(Problem, "d: current", "tool install d --recover")
	pending.Notes = []string{"a note"}
	stale := skills(Warning, "stale: c", "tool install c")
	stale.Notes = []string{"c: old"}
	want := []Entry{
		pending,
		skills(Problem, "e: stale"),
		skills(Problem, "f: missing"),
		skills(Warning, "g: modified"),
		stale,
		skills(OK, "current: b"),
		skills(Info, "missing: a (optional: tool install a)"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %#v\nwant %#v", got, want)
	}
	got[0].Notes[0] = "changed"
	if notes[0] != "a note" {
		t.Error("the rows share the notes of the input")
	}
}

// The home folder can hold bytes that are not valid UTF-8.
func TestRenderReadout_HomeNotUTF8(t *testing.T) {
	got := render(t, "/h\xff", []Entry{{Section: "s", Name: "n", Detail: "/h\xff/a /x/h\xff/b /h\xff/h\xff/c"}})
	want := "s\n  · n         ~/a /x/h\xff/b ~/h\xff/c\n\nno issues found\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRenderReadout_Color(t *testing.T) {
	rows := []Entry{
		{Section: "tool", Name: "config", Mark: OK, Detail: "shipped"},
		{Section: "tool", Name: "zulip", Detail: "/home/u/z"},
		{
			Section: "project", Name: "labels", Mark: Warning, Detail: "two\nlines",
			Notes: []string{"/home/u/a\n\n/home/u/b"},
		},
		{Section: "project", Name: "gitlab", Mark: Problem, Detail: "no token", Fixes: []string{"/home/u/c\n/home/u/d"}},
	}
	var b strings.Builder
	if err := RenderReadout(&b, Style{Color: true, Links: true, Width: 20}, "tool", "/home/u", rows); err != nil {
		t.Fatal(err)
	}
	got := b.String()
	want := "\x1b[1mtool\x1b[0m\n" +
		"  \x1b[32m✓\x1b[39m\x1b[0m config    shipped\n" +
		"  · zulip     ~/z\n" +
		"\x1b[1mproject\x1b[0m\n" +
		"  \x1b[33m!\x1b[39m\x1b[0m labels    two\n" +
		"              lines\n" +
		"              \x1b[2m~/a\x1b[0m\n" +
		"\n" +
		"              \x1b[2m~/b\x1b[0m\n" +
		"  \x1b[31m✗\x1b[39m\x1b[0m gitlab    no token\n" +
		"              \x1b[34mfix: ~/c\x1b[39m\x1b[0m\n" +
		"                   \x1b[34m~/d\x1b[39m\x1b[0m\n" +
		"\n1 problem blocks tool, 1 warning\n"
	if got != want {
		t.Errorf("got:\n%q\nwant:\n%q", got, want)
	}
	plain := regexp.MustCompile("\x1b\\[[0-9]+m").ReplaceAllString(got, "")
	if p := render(t, "/home/u", rows); plain != p {
		t.Errorf("without the codes:\n%s\nwant the plain text:\n%s", plain, p)
	}
}
