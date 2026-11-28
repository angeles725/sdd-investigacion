package flakehunt

import (
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/shellx"
)

// maxLoad is the most busy loops a hunt starts. The bash tool took any count; a machine has far fewer CPUs than this,
// and a count that large is a typo or a bug that would starve the host (see TestLoadStartNeverExceedsTheCap).
const maxLoad = 256

// options is what the command line said. The numbers stay text: the report prints them as given, and the checks that
// refuse them (isint, `[ -ge ]`) run after the dependency probe, as in the bash tool.
type options struct {
	repo, out, suitesFile, tier, evidence string
	runs, load, loadTimeout, suiteTimeout string
	prove                                 bool
	fileMode                              string // "", "dry" or "apply"
	suiteArgs                             []string
}

// failure is a refused command line: help is -h/--help (usage, exit 0), msg an optional line before the usage text.
type failure struct {
	msg  string
	help bool
}

// parse is the argument loop of the bash tool: a flag that needs a value and has none ends in the usage text, an
// unknown argument adds a line, and the first problem wins.
func parse(args []string) (options, *failure) {
	o := options{runs: "3", suiteTimeout: "900", tier: "all"}
	for i := 0; i < len(args); i++ {
		a := args[i]
		var dst *string
		switch a {
		case "--repo":
			dst = &o.repo
		case "--runs":
			dst = &o.runs
		case "--load":
			dst = &o.load
		case "--load-timeout":
			dst = &o.loadTimeout
		case "--suite-timeout":
			dst = &o.suiteTimeout
		case "--suites":
			dst = &o.suitesFile
		case "--tier":
			dst = &o.tier
		case "--out":
			dst = &o.out
		case "--evidence-url":
			dst = &o.evidence
		case "--suite":
			if i+1 >= len(args) {
				return o, &failure{}
			}
			i++
			o.suiteArgs = append(o.suiteArgs, args[i])
			continue
		case "--prove-teeth":
			o.prove = true
			continue
		case "--file-issues":
			o.fileMode = "dry"
			continue
		case "--file-issues=apply":
			o.fileMode = "apply"
			continue
		case "-h", "--help":
			return o, &failure{help: true}
		default:
			return o, &failure{msg: "kit-flake-hunt: unknown argument: " + a}
		}
		if i+1 >= len(args) {
			return o, &failure{}
		}
		i++
		*dst = args[i]
	}
	return o, nil
}

// integer is `isint X && [ X -ge min ]`: only ASCII digits, within int64, and at least min.
func integer(s string, min int64) (int64, bool) {
	n, ok := shellx.Decimal(s)
	return n, ok && n >= min
}

func isDigits(s string) bool { return s != "" && strings.Trim(s, "0123456789") == "" }

func validPositive(s string) bool { _, ok := integer(s, 1); return ok }

// evidenceOK is the --evidence-url rule: empty, or one http(s) URL without whitespace.
func evidenceOK(u string) bool {
	if u == "" {
		return true
	}
	return (strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://")) && !strings.ContainsAny(u, shellx.WsClass)
}

func evidenceMessage(u string) string {
	if strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://") {
		return "--evidence-url must be one http(s) URL without whitespace"
	}
	return "--evidence-url must be an http(s) URL (got '" + u + "')"
}
