// Package iostreams carries the stdout/stderr writer pair every verb
// constructor receives, so the stdout-carries-exactly-one-thing discipline is
// structural (threaded in) rather than a matter of remembering not to call
// fmt.Println (CONTRACT.md C2.1).
package iostreams

import (
	"io"
	"os"

	"github.com/procrastivity/toolsmith/internal/textui"
)

// Streams is the writer pair threaded into every verb constructor.
type Streams struct {
	Out io.Writer
	Err io.Writer
	// Style is what the human text on Out can carry, for any verb. The zero
	// value is plain, so a test with buffers gets plain text. It never applies
	// to JSON.
	Style textui.Style
}

// System returns the real process streams.
func System() *Streams { return streamsOf(os.Stdout, os.Stderr, os.Getenv) }

// streamsOf takes the style from out alone: a terminal on err says nothing
// about a redirected out. It does not read the width of the terminal, so the
// style has no limit.
func streamsOf(out, err *os.File, getenv func(string) string) *Streams {
	return &Streams{Out: out, Err: err, Style: textui.StyleOf(isTerminal(out), 0, getenv)}
}

// isTerminal is also true for another character device, such as /dev/null,
// where the codes do no harm.
func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
