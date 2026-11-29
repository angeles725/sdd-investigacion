package sources

import (
	"os"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/shellx"
)

// registry is sources/SOURCES.md as the script sees it: `[ -f ]` says it exists (a symlink counts), and a file it
// cannot read behaves like an empty one for every reader (grep and awk fail quietly, `done < file` fails), except
// for the empty-digest scan, which reports its own failure.
type registry struct {
	path    string
	exists  bool
	data    []byte
	readErr error
}

func loadRegistry(path string) registry {
	r := registry{path: path}
	if st, err := os.Stat(path); err != nil || !st.Mode().IsRegular() {
		return r
	}
	r.exists = true
	r.data, r.readErr = os.ReadFile(path)
	return r
}

// records are the lines awk and grep read: a last line without "\n" counts.
func (r registry) records() []string { return shellx.RecordLines(string(r.data)) }

// loopLines are the lines a `while read` body runs for: a last line without "\n" does not.
func (r registry) loopLines() []string { return shellx.ReadLoopLines(r.data) }

// contains is `grep -qF "$pat" SOURCES.md`.
func (r registry) contains(pat string) bool { return r.readErr == nil && grepQF(r.data, pat) }

// rowFields are the "|"-separated fields of one row after the escaped pipes are masked (field 1 is the text before
// the leading pipe, so the first cell is field 2).
func rowFields(line string) []string { return strings.Split(maskPipes(line), "|") }

// fileKey is the File cell as LEVEL 5, 6 and the uncovered-surface count read it: backticks and blanks gone.
func fileKey(cell string) string { return shellx.RemoveBytes(cell, "` \t") }
