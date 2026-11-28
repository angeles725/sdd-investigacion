package flakehunt

import (
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/golden"
)

// commands is this package's own table: a domain package cannot import internal/commands, so the golden cases
// dispatch `rsdd maint flake-hunt` the way the registry does (docs/adding-a-command.md section 3).
var commands = []cli.Command{{Name: "flake-hunt", Group: "maint", Summary: "golden", Run: Run}}

// TestGoldenCommand runs the cases of testdata/golden/<case>/: the usage and the typed refusals that need no process.
// The scenario goldens (testdata/golden/scenarios.json, recorded from the legacy script) sit beside them.
func TestGoldenCommand(t *testing.T) {
	golden.Run(t, "testdata/golden", func(a []string, s cli.Stdio) int { return cli.Run(commands, a, s) })
}
