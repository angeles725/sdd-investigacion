package census

import (
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/golden"
)

// The golden cases of docs/adding-a-command.md section 3: the command line as `rsdd corpus census` receives it.
// A domain package cannot import internal/commands, so the table is its own. They hold what needs no tree (usage,
// help, refusals); the tree and the audit are covered by the replay of the legacy script's recorded output.
func TestGolden(t *testing.T) {
	table := []cli.Command{{Name: "census", Group: "corpus", Summary: Summary, Run: Run}}
	golden.Run(t, "testdata/golden", func(a []string, s cli.Stdio) int { return cli.Run(table, a, s) })
}
