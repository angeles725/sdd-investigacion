package install

import (
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
)

// The domain table keeps detect-tools exactly as it was registered and adds `tool`; the whole table must still
// validate (no duplicate, no nil Run).
func TestCommandsRegisterDetectToolsAndTool(t *testing.T) {
	if err := cli.Validate(Commands); err != nil {
		t.Fatal(err)
	}
	got := map[string]cli.Command{}
	for _, c := range Commands {
		got[c.Group+" "+c.Name] = c
	}
	if len(got) != 2 {
		t.Errorf("install registers %d commands, want detect-tools and tool: %v", len(got), got)
	}
	d, ok := got["install detect-tools"]
	if !ok || d.PlainExit3 || d.ExitMap != nil || d.Run == nil {
		t.Errorf("detect-tools entry changed: %+v", d)
	}
	if tl, ok := got["install tool"]; !ok || !tl.PlainExit3 {
		t.Errorf("tool entry missing or not PlainExit3: %+v", tl)
	}
}
