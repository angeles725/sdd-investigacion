package tool

import (
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
)

// Command is the registry entry of `rsdd install tool`; internal/install registers it. Exit 3 is the script's
// needs-approval (a sudo password or a manual step), not a degraded state, so the table must not append a
// DEGRADED line to it.
var Command = cli.Command{Name: "tool", Group: "install", Summary: "install one RE tool from a known recipe, probe one (--check), list the recipes (--list) or log a manual install (--log)", Run: Run, PlainExit3: true}

// progName is $0 of the script when the shim did not pass --prog.
const progName = "install-tool.sh"

// Exit codes of the script (usage and parameter errors aside).
const (
	exitNeedsApproval = 3
	exitFailed        = 4
	exitIncompatible  = 5
)

// Run is the Main contract of `rsdd install tool`. The shim passes `--prog "$0"` first: it names the script in the
// messages bash printed with $0 and locates INSTALLED-TOOLS.md, which sits beside the script.
func Run(args []string, s cli.Stdio) int { return run(args, s, options{}) }

func run(args []string, s cli.Stdio, o options) int {
	prog, named := progName, false
	if len(args) >= 2 && args[0] == "--prog" {
		prog, args, named = args[1], args[2:], true
	}
	return newTool(s, o, prog, named).dispatch(args)
}

// dispatch is the first `case` of the script: the options, then the recipe name.
func (t *tool) dispatch(args []string) int {
	first := ""
	if len(args) > 0 {
		first = args[0]
	}
	switch first {
	case "--help", "-h":
		t.usage(t.s.Out)
		return 0
	case "--check":
		return t.check(args[1:])
	case "--list":
		t.list()
		return 0
	case "--log":
		return t.manualLog(args[1:])
	}
	if strings.HasPrefix(first, "-") {
		t.usage(t.s.Err)
		return 2
	}
	if first == "" {
		return t.paramError(lineRecipe, 1, "usage: "+progName+" <recipe> | --check <cmd> | --list")
	}
	for _, r := range catalog() {
		if r.name == first {
			return r.run(t, args)
		}
	}
	return t.generic(first)
}

// check is `--check <cmd|path>`: available? exit 0/1, no install.
func (t *tool) check(rest []string) int {
	if len(rest) == 0 || rest[0] == "" {
		return t.paramError(lineCheck, 1, "cmd")
	}
	if t.have(rest[0]) {
		return 0
	}
	return 1
}

// manualLog is `--log <tool> "<how>" <target> <status>`: record an external install. The target operand is accepted
// and ignored (the Target column is $RESEARCH_TARGET); tool, how and status are mandatory and non-empty.
func (t *tool) manualLog(rest []string) int {
	at := func(i int) string {
		if i < len(rest) {
			return rest[i]
		}
		return ""
	}
	for _, p := range []struct {
		i    int
		word string
	}{{0, "tool"}, {1, "how"}, {3, "status"}} {
		if at(p.i) == "" {
			return t.paramError(lineLog, p.i+1, p.word)
		}
	}
	t.log(at(0), at(1), at(3), "external/manual")
	return 0
}
