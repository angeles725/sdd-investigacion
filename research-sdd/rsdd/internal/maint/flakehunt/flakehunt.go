// Package flakehunt is `rsdd maint flake-hunt`, the port of toolbelt/maint/kit-flake-hunt.sh (kit issue #2209,
// Go port of the maint batch): it runs test suites repeatedly under bounded synthetic CPU load and reports every
// suite that failed at least once (a load flake), so timing flakes are found before they fail a gate (incident
// #2197: a teeth case failed at exactly its 5000 ms ceiling under load and cost four full gates).
//
// Exit codes: 0 clean, 1 at least one flaky or broken suite, 2 degraded or bad usage (a missing bash/timeout/nproc/
// node, no run-all.sh, no suites, an unreadable suite list, a refused --out, expired load, a failed issue search, or
// nothing measured): a degraded run is not a clean hunt.
//
// Intended divergences from the bash, each pinned by a test and listed in tool-registry.d/kit-flake-hunt.md:
//   - a suite that outlives --suite-timeout, and an interrupt, stop the suite's whole process group (TERM, then KILL
//     after a grace) instead of timeout(1)'s TERM to the direct command: a suite that ignores TERM can no longer hang
//     the hunt, and its background jobs are stopped too. Every group is a recorded child group, signalled through
//     core/proc's guard, never by name;
//   - an interrupt also removes the per-suite TMPDIR it interrupted (the bash left it behind);
//   - numbers with leading zeros are decimal (bash arithmetic read 010 as octal and 08 as an error), and a summary
//     count is judged by its digits (bash arithmetic wrapped a count beyond 18 digits);
//   - --load above 256 is refused (the bash took any count), the worker loop stops at 256 whatever the plan says, and a
//     worker started on Linux dies with its parent (PR_SET_PDEATHSIG) even when the hunt is killed without cleanup;
//   - the stdout of the command is released when it returns (the cli contract), so the typed lines appear at the end;
//   - without --repo the repository is resolved from the kit like the portable hooks do (the bash shim passes its
//     own checkout with --repo);
//   - gh reads /dev/null on stdin and its output is written once it returns.
package flakehunt

import (
	_ "embed"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
)

//go:embed help.txt
var help string

// stopGrace is how long a stopped process group gets between TERM and KILL.
const stopGrace = time.Duration(2e9) // two seconds

// Run is `rsdd maint flake-hunt`.
func Run(args []string, s cli.Stdio) int {
	return run(args, s, deps{pid: os.Getpid, grace: stopGrace, notify: func() (<-chan os.Signal, func()) {
		ch := make(chan os.Signal, 4)
		signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
		return ch, func() { signal.Stop(ch) }
	}})
}

func run(args []string, s cli.Stdio, d deps) int {
	o, f := parse(args)
	if f != nil {
		if f.msg != "" {
			fmt.Fprintln(s.Err, f.msg)
		}
		fmt.Fprint(s.Err, help)
		if f.help {
			return exitOK
		}
		return exitDegraded
	}
	env := environ(s)
	p, code := prepare(o, s, env, d)
	if p == nil {
		return code
	}
	env = append(env, "FLAKE_HUNT_OUT="+p.out)
	return (&hunter{p: p, s: s, env: env, d: d}).execute()
}

// environ is the environment children get: the caller's, or, for a Stdio that has none (a golden test), just its PATH.
func environ(s cli.Stdio) []string {
	if env := s.Environment(); env != nil {
		return append([]string(nil), env...)
	}
	return []string{"PATH=" + s.Env("PATH")}
}

// execute starts the load, runs the passes, and reports. The load is stopped on every way out, as the bash EXIT trap did.
func (h *hunter) execute() int {
	if h.d.notify != nil {
		var stop func()
		h.sig, stop = h.d.notify()
		defer stop()
	}
	results, err := os.Create(h.p.out + "/results.tsv")
	if err != nil {
		return die(h.s, "cannot create output directory "+h.p.out)
	}
	defer results.Close()
	h.results = results
	h.fails, h.skips, h.first = map[string]int{}, map[string]int{}, map[string]string{}
	h.load = startLoad(h.p, h.env, h.s.Cwd)
	defer h.load.stop(h.d.grace)
	oc := h.passes()
	if oc.interrupted != nil {
		return interruptCode(oc.interrupted)
	}
	if oc.expired > 0 {
		fmt.Fprintf(h.s.Err, "degraded: %s: load expired at run %d (a worker is gone: --load-timeout %s s was too short); the partial results are not a load measurement\n",
			tool, oc.expired, h.p.loadTimeout)
		fmt.Fprintf(h.s.Out, "Results: %s/results.tsv\n", h.p.out)
		return exitDegraded
	}
	t := h.report()
	// All-skipped looked at nothing; that is not a clean hunt.
	if t.flaky+t.broken+t.stable == 0 {
		return die(h.s, fmt.Sprintf("nothing measured: all %d suite(s) skipped in every run", len(h.p.suites)))
	}
	rc := exitOK
	if t.flaky+t.broken > 0 {
		rc = exitFindings
	}
	if h.p.o.fileMode == "" || len(t.issues) == 0 {
		return rc
	}
	if sig := h.pending(); sig != nil {
		return interruptCode(sig)
	}
	return h.fileIssues(t, rc)
}

// interruptCode is the shell's exit status for a signal: 128 plus its number (130 for INT, 143 for TERM).
func interruptCode(sig os.Signal) int {
	if s, ok := sig.(syscall.Signal); ok {
		return 128 + int(s)
	}
	return 1
}
