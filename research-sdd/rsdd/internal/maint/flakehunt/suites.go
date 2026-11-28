package flakehunt

import (
	"fmt"
	"os"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/kitmaint"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/proc"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/shellx"
)

// selectSuites is the suite selection of the bash tool: a --suites file, the --suite arguments, or the suites
// `run-all.sh --list-suites` names. The second result is the degraded reason ("" when the selection holds suites).
func selectSuites(p *plan, s cli.Stdio, env []string) ([]string, string) {
	var suites []string
	if p.o.suitesFile != "" {
		f, why := readList(kitmaint.Abs(s.Cwd, p.o.suitesFile))
		if why != "" {
			return nil, "suite list not readable: " + p.o.suitesFile
		}
		suites = f
	} else if len(p.o.suiteArgs) > 0 {
		suites = nonEmpty(p.o.suiteArgs)
	} else {
		listed, why := listSuites(p, s, env)
		if why != "" {
			return nil, why
		}
		suites = nonEmpty(strings.Split(listed, "\n"))
	}
	if len(suites) == 0 {
		return nil, "no suites selected (an empty list is not a clean hunt)"
	}
	return suites, ""
}

func nonEmpty(in []string) []string {
	var out []string
	for _, l := range in {
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

// readList reads a --suites file: one path per line, `#` starts a comment, blanks and the whitespace around a path
// are dropped, and a final line without a newline is still read. A file that cannot be opened is the second result.
func readList(path string) ([]string, string) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err.Error()
	}
	defer f.Close()
	var body []byte
	if fi, err := f.Stat(); err == nil && fi.Mode().IsRegular() {
		if body, err = os.ReadFile(path); err != nil {
			return nil, err.Error()
		}
	}
	var out []string
	for _, l := range strings.Split(string(body), "\n") {
		l, _, _ = strings.Cut(l, "#")
		out = append(out, strings.Trim(l, shellx.WsClass))
	}
	return nonEmpty(out), ""
}

// listSuites is the suites run-all.sh would run. `--tier core` is tried first; a runner that rejects it gets the full
// list and a `note:` line says so (on stdout, as the bash echoed it).
func listSuites(p *plan, s cli.Stdio, env []string) (string, string) {
	runAll := p.repo + "/research-sdd/toolbelt/tests/run-all.sh"
	if fi, err := os.Stat(runAll); err != nil || !fi.Mode().IsRegular() {
		return "", "run-all.sh not found at " + runAll + "; pass --suite/--suites or a valid --repo"
	}
	list := func(extra ...string) (string, bool) {
		res, err := proc.Run(proc.Spec{Argv: append([]string{p.tools["bash"], runAll, "--list-suites"}, extra...), Dir: p.repo,
			Env: env, Timeout: kitmaint.ChildCeiling, MaxBytes: 64 << 20, Now: s.Clock})
		if err != nil || res.ReturnCode != 0 || res.Reason != "" {
			return "", false
		}
		return strings.TrimRight(string(res.Stdout), "\n"), true
	}
	if p.o.tier == "core" {
		if out, ok := list("--tier", "core"); ok {
			return out, ""
		}
		fmt.Fprintln(s.Out, "note: run-all.sh rejected --tier core; hunting the full suite list")
	}
	out, ok := list()
	if !ok {
		return "", "run-all.sh --list-suites failed"
	}
	return out, ""
}
