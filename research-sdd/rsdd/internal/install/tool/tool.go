package tool

import (
	"fmt"
	"strings"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/probe"
)

// Host paths the script hardcodes; tests relocate them through options.
const (
	hostBrewPython = "/home/linuxbrew/.linuxbrew/bin/python3"
	hostUsrPython  = "/usr/bin/python3"
)

// options are the test seams of one run; the zero value is production.
type options struct {
	brewPython string // the python3 floss and unblob look for in linuxbrew
	usrPython  string // blutter's venv fallback
	runner     runner // how a child process runs
}

// tool is one run: the Stdio, the environment the children see, the prober that answers `command -v`, and the
// script's name for the messages bash printed with $0.
type tool struct {
	s      cli.Stdio
	env    envView
	prober *probe.Prober
	prog   string
	named  bool // --prog was given: the ledger sits beside it
	run    runner
	brewPy string
	usrPy  string
	limits limits
}

func newTool(s cli.Stdio, o options, prog string, named bool) *tool {
	t := &tool{s: s, env: newEnvView(s), prog: prog, named: named, run: o.runner, brewPy: o.brewPython, usrPy: o.usrPython}
	t.prober = probe.New(t.env.environ, s.Cwd)
	if t.run == nil {
		t.run = procRunner{}
	}
	if t.brewPy == "" {
		t.brewPy = hostBrewPython
	}
	if t.usrPy == "" {
		t.usrPy = hostUsrPython
	}
	t.limits = t.parseLimits()
	return t
}

// say is `echo`: one line on stdout.
func (t *tool) say(line string) { fmt.Fprintln(t.s.Out, line) }

// sayErr is `echo ... >&2`.
func (t *tool) sayErr(line string) { fmt.Fprintln(t.s.Err, line) }

// at is the tool as it behaves after `cd dir`: its children start there.
func (t *tool) at(dir string) *tool {
	c := *t
	c.s.Cwd = t.abs(dir)
	return &c
}

// abs anchors a relative path at the working directory, as the kernel resolves it for the script.
// An empty path stays empty: the kernel answers it with ENOENT, and the cwd must never stand in for it.
func (t *tool) abs(p string) string {
	if p == "" || strings.HasPrefix(p, "/") {
		return p
	}
	return t.s.Cwd + "/" + p
}

// home is "$HOME" under `set -u`: an unset HOME ends the script with bash's message at the line of the use. An
// empty HOME is set and allowed.
func (t *tool) home(line int) (string, bool) {
	if !t.env.isSet("HOME") {
		t.unbound(line, "HOME")
		return "", false
	}
	return t.env.get("HOME"), true
}

// toolHome is ${RESEARCH_SDD_TOOL_HOME:-$HOME/.local/share/research-sdd-tools}: HOME is read only when needed.
func (t *tool) toolHome(line int) (string, bool) {
	if v := t.env.get("RESEARCH_SDD_TOOL_HOME"); v != "" {
		return v, true
	}
	h, ok := t.home(line)
	return h + "/.local/share/research-sdd-tools", ok
}

// utf8Locale reports whether bash would count characters (not bytes) in ${var:0:n}: the first of LC_ALL, LC_CTYPE
// and LANG that is set decides.
func (t *tool) utf8Locale() bool {
	for _, k := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if v := t.env.get(k); v != "" {
			l := strings.ToLower(v)
			return strings.Contains(l, "utf-8") || strings.Contains(l, "utf8")
		}
	}
	return false
}

// timestamp is ts(): date -u +%FT%TZ.
func timestamp(now time.Time) string { return now.UTC().Format("2006-01-02T15:04:05Z") }
