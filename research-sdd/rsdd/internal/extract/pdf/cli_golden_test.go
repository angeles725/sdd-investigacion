package pdf

import (
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/golden"
)

// TestGolden pins the command through the real dispatcher (docs/adding-a-command.md section 3). The domain cannot
// import internal/commands, so the table under test is this package's own Commands. The kit fixes the clock, the
// working directory (/work, which does not exist) and an empty PATH, so these are the cases that end before any
// tool runs: the help, the usage errors and the input errors. The runs with tools are the differential's.
func TestGolden(t *testing.T) {
	golden.Run(t, "testdata/golden", func(a []string, s cli.Stdio) int { return cli.Run(Commands, a, s) })
}

func TestTheCommandIsRegisteredInItsDomain(t *testing.T) {
	if len(Commands) != 1 {
		t.Fatalf("%d commands", len(Commands))
	}
	c := Commands[0]
	if c.Group != "extract" || c.Name != "pdf" || c.Run == nil || c.Summary == "" || c.PlainExit3 || len(c.ExitMap) != 0 {
		t.Errorf("%+v", c)
	}
	if err := cli.Validate(Commands); err != nil {
		t.Error(err)
	}
}
