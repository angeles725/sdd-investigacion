package tool

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"syscall"
)

// The messages bash itself printed. They carry $0 and the number of the line in the frozen script, so they are
// rebuilt from those line numbers (the script is frozen: testdata/legacy/install-tool.sh) and the differential test
// compares them byte for byte.
const (
	lineLedgerHeader = 42 // [ -f "$LOG" ] || printf ... > "$LOG"
	lineLedgerRow    = 43 // printf ... >> "$LOG"
	lineCheck        = 52 // have "${1:?cmd}"
	lineLog          = 54 // log "${1:?tool}" "${2:?how}" "${4:?status}"
	lineRecipe       = 58 // RECIPE="${1:?usage: ...}"
)

// paramError is `${n:?word}` on an unset or empty parameter: bash prints it and the script ends with status 1.
func (t *tool) paramError(line, n int, word string) int {
	fmt.Fprintf(t.s.Err, "%s: line %d: %d: %s\n", t.prog, line, n, word)
	return 1
}

// unbound is `set -u` meeting an unset variable: bash prints it and the script ends with status 1.
func (t *tool) unbound(line int, name string) int {
	fmt.Fprintf(t.s.Err, "%s: line %d: %s: unbound variable\n", t.prog, line, name)
	return 1
}

// notFound is the `command not found` bash prints for a command that is not on PATH and whose stderr was not
// redirected.
func (t *tool) notFound(line int, name string) {
	fmt.Fprintf(t.s.Err, "%s: line %d: %s: command not found\n", t.prog, line, name)
}

// redirectError is a failed `> file` or `>> file`: bash names the file and the strerror text.
func (t *tool) redirectError(line int, path string, err error) {
	fmt.Fprintf(t.s.Err, "%s: line %d: %s: %s\n", t.prog, line, path, errnoText(err))
}

// errnoText is strerror(3) for the error of a file operation: Go spells the same errno in lower case.
func errnoText(err error) string {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		err = pe.Err
	}
	var en syscall.Errno
	if errors.As(err, &en) {
		s := en.Error()
		return strings.ToUpper(s[:1]) + s[1:]
	}
	return err.Error()
}
