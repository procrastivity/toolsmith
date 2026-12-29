package readout

import (
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

func render(t *testing.T, home string, rows []Row) string {
	t.Helper()
	var b strings.Builder
	if err := Render(&b, "tool", home, rows); err != nil {
		t.Fatalf("Render: %v", err)
	}
	return b.String()
}

func TestRender_Rows(t *testing.T) {
	got := render(t, "/home/u", []Row{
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

func TestRender_MultiLineDetail(t *testing.T) {
	got := render(t, "", []Row{{Section: "s", Name: "n", Mark: OK, Detail: "one\ntwo"}})
	want := "s\n  ✓ n         one\n              two\n\nno issues found\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRender_Summary(t *testing.T) {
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
		rows := []Row{{Section: "s", Mark: OK}, {Section: "s", Mark: Info}}
		for range tt.problems {
			rows = append(rows, Row{Section: "s", Mark: Problem, Notes: []string{"a", "b"}})
		}
		for range tt.warnings {
			rows = append(rows, Row{Section: "s", Mark: Warning, Fixes: []string{"a", "b"}})
		}
		got := render(t, "", rows)
		if !strings.HasSuffix(got, "\n\n"+tt.want+"\n") {
			t.Errorf("%d problems, %d warnings: got %q, want the summary %q", tt.problems, tt.warnings, got, tt.want)
		}
	}
}

func TestRender_Empty(t *testing.T) {
	if got := render(t, "/home/u", nil); got != "no issues found\n" {
		t.Errorf("got %q", got)
	}
}

func TestRender_Home(t *testing.T) {
	const text = "/home/u/a /home/u /home/user/b /home/u/c /backup/home/u/d (/home/u/e)"
	tests := []struct{ home, want string }{
		{"/home/u", "~/a /home/u /home/user/b ~/c /backup/home/u/d (~/e)"},
		{"/home/u/", "~/a /home/u /home/user/b ~/c /backup/home/u/d (~/e)"},
		{"", text},
		{"/", text},
	}
	for _, tt := range tests {
		got := render(t, tt.home, []Row{{Section: "s", Name: "n", Detail: text, Notes: []string{text}, Fixes: []string{text}}})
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

func TestRender_WriteError(t *testing.T) {
	want := errors.New("closed")
	for _, rows := range [][]Row{nil, {{Section: "s", Name: "n"}}} {
		if err := Render(failWriter{want}, "tool", "", rows); !errors.Is(err, want) {
			t.Errorf("rows %v: err = %v, want %v", rows, err, want)
		}
	}
	if err := Render(io.Discard, "tool", "", nil); err != nil {
		t.Errorf("err = %v", err)
	}
}

func skills(mark Mark, detail string, fixes ...string) Row {
	return Row{Section: "tool", Name: "skills", Mark: mark, Detail: detail, Fixes: fixes}
}

func TestHarnessRows(t *testing.T) {
	tests := []struct {
		name string
		in   []Harness
		want []Row
	}{
		{name: "empty"},
		{
			name: "one current",
			in:   []Harness{{Name: "a", State: "current"}},
			want: []Row{skills(OK, "current: a")},
		},
		{
			name: "all current",
			in:   []Harness{{Name: "a", State: "current"}, {Name: "b", State: "current"}},
			want: []Row{skills(OK, "current: a, b")},
		},
		{
			name: "one missing",
			in:   []Harness{{Name: "a", State: "missing"}},
			want: []Row{skills(Info, "missing: a (optional: tool install a)")},
		},
		{
			name: "two missing",
			in:   []Harness{{Name: "a", State: "missing"}, {Name: "b", State: "missing"}},
			want: []Row{skills(Info, "missing: a, b (optional: tool install <harness>)")},
		},
		{
			name: "one stale",
			in:   []Harness{{Name: "a", State: "stale"}, {Name: "b", State: "current"}},
			want: []Row{skills(Warning, "stale: a", "tool install a"), skills(OK, "current: b")},
		},
		{
			name: "several stale, the bare command",
			in:   []Harness{{Name: "a", State: "stale", BareInstall: true}, {Name: "b", State: "current"}, {Name: "c", State: "stale", BareInstall: true}},
			want: []Row{skills(Warning, "stale: a, c", "tool install"), skills(OK, "current: b")},
		},
		{
			name: "several stale, one that the bare command skips",
			in:   []Harness{{Name: "a", State: "stale", BareInstall: true}, {Name: "b", State: "stale"}},
			want: []Row{skills(Warning, "stale: a, b", "tool install a", "tool install b")},
		},
		{
			name: "several stale, with a missing harness",
			in:   []Harness{{Name: "a", State: "stale", BareInstall: true}, {Name: "b", State: "stale", BareInstall: true}, {Name: "c", State: "missing"}},
			want: []Row{
				skills(Warning, "stale: a, b", "tool install a", "tool install b"),
				skills(Info, "missing: c (optional: tool install c)"),
			},
		},
		{
			name: "several stale, with a harness of its own",
			in:   []Harness{{Name: "a", State: "stale", BareInstall: true}, {Name: "b", State: "stale", BareInstall: true}, {Name: "c", State: "modified", Fix: "fix c"}},
			want: []Row{skills(Warning, "c: modified", "fix c"), skills(Warning, "stale: a, b", "tool install a", "tool install b")},
		},
		{
			name: "modified",
			in:   []Harness{{Name: "a", State: "modified", Fix: "tool install a --force"}},
			want: []Row{skills(Warning, "a: modified", "tool install a --force")},
		},
		{
			name: "unowned",
			in:   []Harness{{Name: "a", State: "unowned_conflict", Fix: "tool install a --force"}},
			want: []Row{skills(Warning, "a: unowned_conflict", "tool install a --force")},
		},
		{
			name: "incompatible keeps the fix of the caller",
			in:   []Harness{{Name: "a", State: "incompatible", Blocks: true, Fix: "tool install a --force"}},
			want: []Row{skills(Problem, "a: incompatible", "tool install a --force")},
		},
		{
			name: "incompatible with a pending operation",
			in:   []Harness{{Name: "a", State: "incompatible", Blocks: true, Fix: "tool install a --recover"}},
			want: []Row{skills(Problem, "a: incompatible", "tool install a --recover")},
		},
		{
			name: "incompatible with no fix",
			in:   []Harness{{Name: "a", State: "incompatible"}},
			want: []Row{skills(Warning, "a: incompatible")},
		},
		{
			name: "labels show, and the commands take the names",
			in: []Harness{
				{Name: "a", Label: "a (2 of 6)", State: "stale", Notes: []string{"n"}},
				{Name: "b", Label: "B", State: "current"},
				{Name: "c", Label: "C", State: "missing"},
				{Name: "d", Label: "D", State: "modified"},
			},
			want: []Row{
				skills(Warning, "D: modified"),
				{Section: "tool", Name: "skills", Mark: Warning, Detail: "stale: a (2 of 6)", Notes: []string{"a (2 of 6): n"}, Fixes: []string{"tool install a"}},
				skills(OK, "current: B"),
				skills(Info, "missing: C (optional: tool install c)"),
			},
		},
		{
			name: "unknown state",
			in:   []Harness{{Name: "a", State: "other"}},
			want: []Row{skills(Warning, "a: other")},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := HarnessRows("tool", "tool", tt.in); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got  %#v\nwant %#v", got, tt.want)
			}
		})
	}
}

func TestHarnessRows_Mixed(t *testing.T) {
	notes := []string{"a note"}
	got := HarnessRows("tool", "tool", []Harness{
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
	want := []Row{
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
func TestRender_HomeNotUTF8(t *testing.T) {
	got := render(t, "/h\xff", []Row{{Section: "s", Name: "n", Detail: "/h\xff/a /x/h\xff/b /h\xff/h\xff/c"}})
	want := "s\n  · n         ~/a /x/h\xff/b ~/h\xff/c\n\nno issues found\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
