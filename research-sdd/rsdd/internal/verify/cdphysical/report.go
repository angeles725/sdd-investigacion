package cdphysical

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/fsview"
)

// tally is what the run counts and prints, in the order of the script's loop.
type tally struct {
	scanned, hits, allowed, unclassifiable int
	climbSeen                              bool
}

const hintMarker = `(add "# LINT-CD-PHYSICAL-OK: <reason>" on this line or the one before it if intentional)`

// scanFiles runs the line scan over every file and prints each finding: ALLOWED on stdout; HIT, UNCLASSIFIABLE and
// an unreadable file on stderr. A file that cannot be read counts as scanned (the script's loop did the same, after
// bash printed its own redirection error).
func scanFiles(s cli.Stdio, view fsview.View, files []string) tally {
	var t tally
	for _, f := range files {
		t.scanned++
		raw, err := view.Read(f)
		if err != nil {
			fmt.Fprintf(s.Err, "verify-cd-physical: cannot read %s: %s\n", f, whyUnreadable(err))
			continue
		}
		lines := readLines(raw)
		for _, fd := range scanLines(lines) {
			t.report(s, f, lines, fd)
		}
	}
	return t
}

func (t *tally) report(s cli.Stdio, f string, lines []string, fd finding) {
	if fd.reason == reasonUnclassifiable {
		t.unclassifiable++
		fmt.Fprintf(s.Err, "UNCLASSIFIABLE %s:%d  quote/substitution context did not balance (heredoc text, $'..', case-arm, multi-line $( )) — read this line by hand\n", f, fd.line)
		return
	}
	t.climbSeen = true
	if fd.reason == reasonOK {
		return
	}
	if why, ok := allowReason(lines, fd.line); ok {
		t.allowed++
		fmt.Fprintf(s.Out, "ALLOWED  %s:%d  %s  — reason: %s\n", f, fd.line, fd.reason, why)
		return
	}
	t.hits++
	fmt.Fprintf(s.Err, "HIT      %s:%d  %s  %s\n", f, fd.line, fd.reason, hintMarker)
}

// readLines is what `while IFS= read -r line` sees: NUL bytes are dropped, "\n" ends a line, and a final fragment
// without one is NOT a line (read fails on it, so the loop never runs for it).
func readLines(raw []byte) []string {
	raw = bytes.ReplaceAll(raw, []byte{0}, nil)
	lines := strings.Split(string(raw), "\n")
	return lines[:len(lines)-1]
}

// summary prints the totals and the no-match state, and returns the exit code: 1 on a HIT, else 0.
func (t *tally) summary(s cli.Stdio, dirs []string) int {
	fmt.Fprintf(s.Out, "verify-cd-physical: scanned=%d files hit=%d allowed=%d unclassifiable=%d\n", t.scanned, t.hits, t.allowed, t.unclassifiable)
	if !t.climbSeen {
		fmt.Fprintf(s.Err, "verify-cd-physical: no-match: no climbing dirname($0)/BASH_SOURCE-derived cd/pwd construct found under: %s\n", strings.Join(dirs, " "))
	}
	if t.hits > 0 {
		return exitHit
	}
	return cli.ExitOK
}

// whyUnreadable is the cause of a failed read without the operation and path that Error() prefixes to it.
func whyUnreadable(err error) string {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return pe.Err.Error()
	}
	return err.Error()
}
