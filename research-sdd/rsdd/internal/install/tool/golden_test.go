package tool

import (
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/golden"
)

// The golden cases (docs/adding-a-command.md section 3) pin the command through the table, the way the shim calls
// it: usage and help text, every parameter error with its bash line number, --list, --check on shell words, the
// exit 3 that is NOT a degraded state (no DEGRADED line is appended), and the ledger errors bash printed. A domain
// package cannot import internal/commands, so the cases dispatch through the command's own registry entry.
// Every case is a path with no child process: the golden Stdio has no PATH, so nothing could run anyway.
func TestGolden(t *testing.T) {
	golden.Run(t, "testdata/golden", func(args []string, s cli.Stdio) int { return cli.Run([]cli.Command{Command}, args, s) })
}
