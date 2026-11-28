package census

import (
	"fmt"
	"io"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
)

// usage is the line of the script, kept verbatim: the shim still answers to census-target.sh.
const usage = "usage: census-target.sh <target-path> [--threshold-count N] [--threshold-mb M] [--state <RESEARCH-STATE.md>]"

// options is the parsed command line. The thresholds stay as written: the report prints them back, and each has
// its own reader (awk number for the count, bash arithmetic for the megabytes).
type options struct {
	target    string
	countText string
	mbText    string
	state     string
}

// parsed is the outcome of the command line: options to run with, or an exit code (with its message already written).
type parsed struct {
	options
	exit int
	done bool
}

// parseArgs reads the arguments in order, like the script's case loop: the first problem ends the run, and --help
// answers (exit 0, on stderr) as soon as it is reached, whatever follows it.
func parseArgs(args []string, errw io.Writer) parsed {
	o := options{countText: "5", mbText: "1"}
	bad := func(format string, a ...any) parsed {
		fmt.Fprintf(errw, "census-target: "+format+"\n", a...)
		return parsed{done: true, exit: cli.ExitUsage}
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--threshold-count" || a == "--threshold-mb":
			// The script took ${2:-default} and shifted two: with no value it shifted nothing and looped forever.
			if i+1 >= len(args) {
				return bad("%s needs a value", a)
			}
			i++
			if a == "--threshold-count" {
				o.countText = orDefault(args[i], "5")
			} else {
				o.mbText = orDefault(args[i], "1")
			}
		case a == "--state":
			if i+1 >= len(args) || args[i+1] == "" {
				return bad("--state needs a non-empty path")
			}
			i++
			o.state = args[i]
		case a == "-h" || a == "--help":
			fmt.Fprintln(errw, usage)
			return parsed{done: true, exit: cli.ExitOK}
		case strings.HasPrefix(a, "-"):
			return bad("unknown flag: %s", a)
		case o.target == "":
			o.target = a
		default:
			return bad("unexpected extra arg: %s", a)
		}
	}
	return parsed{options: o}
}

func orDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}
