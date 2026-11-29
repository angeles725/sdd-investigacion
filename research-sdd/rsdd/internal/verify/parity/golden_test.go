package parity

import (
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/golden"
)

// goldenTable is the registration the verify domain makes of this package, so the golden cases dispatch through the
// real `rsdd verify parity` route (a domain package cannot import internal/commands).
var goldenTable = []cli.Command{{Name: "parity", Group: "verify", Summary: "test table", Run: Run}}

// TestGolden runs testdata/golden: arguments relative to this package directory, expected streams and exit code as the
// legacy script printed them (TestGoldenMatchesLegacy proves that against the frozen bytes).
func TestGolden(t *testing.T) {
	golden.Run(t, "testdata/golden", func(a []string, s cli.Stdio) int { return cli.Run(goldenTable, a, s) })
}
