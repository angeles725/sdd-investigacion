package flakehunt

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// The intended divergences of the port that the differential test cannot show (the legacy bash behaves otherwise or
// not at all), each pinned through the public command: stdout, stderr, exit code and the files written.

func goRunIn(w *world, env, args []string) ran {
	return w.goRun(w.cwd, w.env(false, env), args)
}

// The default repository is the kit checkout (the bash shim hands over its own with --repo).
func TestDefaultRepoIsTheKitCheckout(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.write("kit/research-sdd/toolbelt/maint/kit-flake-hunt.sh", "#!/bin/sh\n", 0o755)
	w.write("kit/s/where.test.sh", "#!/usr/bin/env bash\npwd >>\""+w.dir+"/where\"\necho '== 1 passed · 0 failed =='\n", 0o755)
	r := goRunIn(w, []string{"RESEARCH_SDD_KIT=@W@/kit/research-sdd"}, []string{"--out", w.out(), "--runs", "1", "--load", "0", "--suite", "s/where.test.sh"})
	if r.rc != 0 || !strings.Contains(r.out, "Flake hunt: runs=1 suites=1 load=0 flaky=0 broken=0 stable=1 skipped=0") {
		t.Fatalf("rc %d out %q err %q", r.rc, r.out, r.err)
	}
	if got := r.snap["where"]; got != "<W>/kit\n" {
		t.Errorf("the suite ran in %q, want the checkout above research-sdd (<W>/kit)", got)
	}
}

func TestDefaultRepoUnresolvedIsDegraded(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	r := goRunIn(w, []string{"RESEARCH_SDD_KIT=@W@/nowhere"}, []string{"--out", w.out(), "--runs", "1", "--load", "0", "--suite", "s/a.test.sh"})
	if r.rc != 2 || r.out != "" || !strings.HasPrefix(r.err, "degraded: kit-flake-hunt: repo directory not found: no --repo given and the kit checkout is unresolved (") {
		t.Errorf("rc %d out %q err %q, want a typed degraded line naming the unresolved kit", r.rc, r.out, r.err)
	}
}

// Numbers with leading zeros are decimal: the bash read `--runs 010` as octal 8 passes and `--runs 08` as an error.
func TestLeadingZeroNumbersAreDecimal(t *testing.T) {
	t.Parallel()
	for runs, rows := range map[string]int{"010": 10, "08": 8, "03": 3} {
		w := newWorld(t)
		w.standard()
		r := goRunIn(w, nil, []string{"--repo", w.repo, "--out", w.out(), "--runs", runs, "--load", "0", "--suite", "s/stable.test.sh"})
		if want := "Flake hunt: runs=" + runs + " suites=1 load=0 flaky=0 broken=0 stable=1 skipped=0\n"; r.rc != 0 || !strings.Contains(r.out, want) {
			t.Errorf("--runs %s: rc %d out %q err %q", runs, r.rc, r.out, r.err)
		}
		if got := strings.Count(r.snap["out1/results.tsv"], "\n"); got != rows {
			t.Errorf("--runs %s made %d passes, want %d", runs, got, rows)
		}
	}
}

// --load above the cap is refused before anything starts (the bash tool took any count: `--load 100000` would have
// started a hundred thousand busy loops). The cap is read through the public command; nothing is started at 257.
func TestLoadAboveTheCapIsRefused(t *testing.T) {
	t.Parallel()
	for _, load := range []string{"257", "1000", "99999999999999999999"} {
		w := newWorld(t)
		w.standard()
		r := goRunIn(w, nil, []string{"--repo", w.repo, "--out", w.out(), "--runs", "1", "--load", load, "--suite", "s/stable.test.sh"})
		if want := "kit-flake-hunt: --load must be at most 256 (got '" + load + "')\n"; r.rc != 2 || r.out != "" || r.err != want {
			t.Errorf("--load %s: rc %d out %q err %q, want exit 2 and %q", load, r.rc, r.out, r.err, want)
		}
		if _, ok := r.snap["out1/results.tsv"]; ok || len(procs("kit-flake-hunt-load:"+w.dir+"/out1")) != 0 {
			t.Errorf("--load %s: something was started", load)
		}
	}
}

func TestLoadCapBoundary(t *testing.T) {
	t.Parallel()
	for load, want := range map[string]bool{"0": true, "1": true, "0256": true, "256": true, "257": false, "9223372036854775807": false, "9223372036854775808": false} {
		if n, ok := loadCount(load); ok != want || ok && n != maxLoad && n > 1 {
			t.Errorf("loadCount(%q) = %d, %v; want ok=%v", load, n, ok, want)
		}
	}
	if n, _ := loadCount("256"); n != 256 || maxLoad != 256 {
		t.Errorf("the cap is 256: loadCount(256) = %d, maxLoad = %d", n, maxLoad)
	}
}

// Whatever the plan says, the worker loop never starts more than maxLoad: this is the independent second bound. The
// "timeout" of the worker is /bin/true, which exits at once, so even a loop without its bound (a mutant of this very
// guard) starts only a few hundred processes that are gone in a moment, never busy loops.
func TestLoadStartNeverExceedsTheCap(t *testing.T) {
	t.Parallel()
	true_, err := exec.LookPath("true")
	if err != nil {
		t.Skip("true is not installed")
	}
	p := &plan{loadN: maxLoad + 5, loadTimeout: "1", out: t.TempDir(), tools: map[string]string{"timeout": true_}}
	l := startLoad(p, []string{"PATH=" + os.Getenv("PATH")}, p.out)
	defer l.stop(time.Second)
	if len(l.workers) != maxLoad {
		t.Errorf("%d workers started for a count of cap+5, want the cap %d", len(l.workers), maxLoad)
	}
}

// The default --load-timeout is runs x suites x suite-timeout + 300: the worker's command line (the stub of the
// world records it) carries it, and the totals line prints the load.
func TestDefaultLoadBound(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	seesWorker(w)
	r := goRunIn(w, nil, []string{"--repo", w.repo, "--out", w.out(), "--runs", "2", "--load", "1", "--suite-timeout", "7", "--suite", "s/cl.test.sh", "--suite", "s/cl.test.sh"})
	want := "timeout 328 bash -c while :; do :; done kit-flake-hunt-load:<W>/out1\n"
	if r.rc != 0 || r.snap["timeout.log"] != want {
		t.Errorf("rc %d, the worker was started as %q, want %q (2 runs x 2 suites x 7 s + 300)", r.rc, r.snap["timeout.log"], want)
	}
}

// A worker that cannot start is a dead worker, decided at once: the hunt is degraded before its first suite. (The bash
// backgrounded the failing command and asked `jobs` right away, so whether it noticed was a race: the differential
// test cannot hold this case, the legacy answer changes from run to run.)
func TestWorkerThatCannotStartIsExpiredLoad(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.standard()
	w.drop("timeout")
	w.write("bin/timeout", "#!/bin/sh\nexit 0\n", 0o644) // found on PATH, not executable: the worker never starts
	r := goRunIn(w, nil, []string{"--repo", w.repo, "--out", w.out(), "--runs", "1", "--load", "1", "--suite", "s/stable.test.sh"})
	if r.rc != 2 || r.out != "Results: <W>/out1/results.tsv\n" || !strings.HasPrefix(r.err, "degraded: kit-flake-hunt: load expired at run 1 ") {
		t.Errorf("rc %d out %q err %q", r.rc, r.out, r.err)
	}
	if got := r.snap["out1/results.tsv"]; got != "" {
		t.Errorf("a suite ran without its load: %q", got)
	}
}
