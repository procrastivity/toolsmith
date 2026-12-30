package iostreams

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/procrastivity/toolsmith/internal/textui"
)

// The streams carry the style of the environment. A file stands for a
// redirected stdout.
func TestStreamsOf_File(t *testing.T) {
	f, err := os.Create(filepath.Join(t.TempDir(), "out"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	for value, want := range map[string]textui.Style{"": {}, "1": {Links: true}} {
		s := streamsOf(f, os.Stderr, func(k string) string {
			return map[string]string{"TERM": "xterm-256color", "FORCE_HYPERLINK": value}[k]
		})
		if s.Out != f || s.Err != os.Stderr || s.Style != want {
			t.Errorf("FORCE_HYPERLINK=%q: style = %+v; want %+v", value, s.Style, want)
		}
	}
}

// A character device stands for a terminal.
func TestStreamsOf_CharDevice(t *testing.T) {
	f, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	for value, want := range map[string]textui.Style{"": {Links: true, Color: true}, "1": {Links: true}} {
		s := streamsOf(f, os.Stderr, func(k string) string {
			return map[string]string{"TERM": "xterm-256color", "NO_COLOR": value}[k]
		})
		if s.Style != want {
			t.Errorf("NO_COLOR=%q: style = %+v; want %+v", value, s.Style, want)
		}
	}
}
