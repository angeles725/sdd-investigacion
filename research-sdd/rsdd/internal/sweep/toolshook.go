package sweep

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/hookenv"
)

// Port of research-sdd/toolbelt/sweep-tools-hook.sh (kit issue #2361), `rsdd sweep tools --hook`: the
// SessionStart hook that runs the census and surfaces its headline when tools are unrecorded or registered
// targets could not be traversed. It is silent only when every tool is ledgered AND every target was reached;
// the per-target detail stays behind `rsdd sweep tools`. Like the script it always exits 0: a hook never fails
// the session.
//
// The census runs in process (the script ran sweep-tools.sh with `2>&1`), so its stdout and stderr share one
// buffer and keep the order they were written in. The seam is the pure function toolsHookContext. The envelope
// is hookenv.WriteSessionStart, and hookenv.Guard turns a panic in the census into the could-not-run context.

const (
	toolsHookFailedFmt  = "Research-SDD tools sweep could not run (exit %d — check TARGETS.md and lib/ helper):"
	toolsRerun          = "rsdd sweep tools" // the command whose own output a capped failure context points at (#2631)
	toolsHookNoSummary  = "Research-SDD tools sweep: missing Summary line — unexpected output from sweep-tools.sh:"
	toolsHookAbsentHdr  = "Research-SDD tool ledger (targets not traversed):"
	toolsHookUnrecorded = "Research-SDD tool ledger (unrecorded tools found):"
	toolsHookBreakdown  = "Run toolbelt/sweep-tools.sh for per-target breakdown."
)

var reUnrecorded = regexp.MustCompile(`([0-9]+) unrecorded`)

func runToolsHook(o options, s cli.Stdio, read readFunc) int {
	var buf bytes.Buffer // one writer for both streams: the script's `2>&1`
	// sweepTools exits 1 only when the census could not run, so a panic (cli.ExitOperational, also 1) shares that
	// header truthfully; no finished flag is needed, unlike kit-clean whose 1 means "dirty".
	rc := hookenv.Guard(&buf, func() int { return sweepTools(o, s, &buf, &buf, read) })
	if ctx, emit := toolsHookContext(strings.TrimRight(buf.String(), "\n"), rc); emit {
		hookenv.WriteSessionStart(s.Out, ctx)
	}
	return cli.ExitOK
}

// linesWith is the lines of out that satisfy keep, joined by newlines (what `grep` printed).
func linesWith(out string, keep func(string) bool) string {
	var got []string
	for _, l := range strings.Split(out, "\n") {
		if keep(l) {
			got = append(got, l)
		}
	}
	return strings.Join(got, "\n")
}

// toolsHookContext is the additionalContext for the output of one census run (trailing newlines stripped) and
// its exit code, and whether anything is to be said at all.
func toolsHookContext(out string, rc int) (ctx string, emit bool) {
	if rc != 0 {
		return hookenv.FailureContext(fmt.Sprintf(toolsHookFailedFmt, rc), out, toolsRerun), true
	}
	summary := linesWith(out, func(l string) bool { return strings.HasPrefix(l, "Summary:") })
	// ANTI-SILENT-ZERO: a census that ran but printed no Summary line is a broken instrument, not a clean fleet.
	if summary == "" {
		return hookenv.FailureContext(toolsHookNoSummary, out, toolsRerun), true // a broken instrument is capped too
	}
	unrecorded := "0"
	if m := reUnrecorded.FindStringSubmatch(summary); m != nil {
		unrecorded = m[1]
	}
	absent := linesWith(out, func(l string) bool { return strings.HasPrefix(l, "INFO:") && strings.Contains(l, "not traversed") })
	if unrecorded == "0" && absent == "" {
		return "", false
	}
	warn := linesWith(out, func(l string) bool { return strings.HasPrefix(l, "WARN:") })
	if unrecorded == "0" {
		detail := summary + "\n" + absent
		if warn != "" {
			detail += "\n" + warn
		}
		return toolsCap().Context(toolsHookAbsentHdr, detail+"\n"+toolsHookBreakdown), true
	}
	detail := summary
	if warn != "" {
		detail += "\n" + warn
	}
	if absent != "" {
		detail += "\n" + absent
	}
	return toolsCap().Context(toolsHookUnrecorded, detail+"\n"+toolsHookBreakdown), true
}

// toolsCap holds the census report to the hook's share of the session budget (kit issue #2944).
func toolsCap() hookenv.Cap {
	return hookenv.Cap{Limit: hookenv.Share(hookenv.HookTools), Pin: toolsPinned, Rerun: toolsRerun}
}
