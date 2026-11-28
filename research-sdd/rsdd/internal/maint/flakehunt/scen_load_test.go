package flakehunt

import "fmt"

// The load generator: how many busy loops run, how they are bounded, and what a dead one means.

// cnt is the fake suites' prelude: c counts the busy workers tagged with this run's output directory, w N polls up to
// 5 s for N of them (the tool starts workers and suite back to back, so an immediate ps can run before `timeout` has
// exec'd bash).
const cnt = `c(){ ps -eo args= | grep -cE "^bash -c .*kit-flake-hunt-load:$FLAKE_HUNT_OUT\$"; }; w(){ for _ in $(seq 1 50); do [ "$(c)" -ge "$1" ] && break; sleep 0.1; done; }; `

// seesWorker is a fake suite that waits (up to 5 s) until the stub timeout has logged a worker start: the worker is
// started in the background, so a hunt that ends at once could otherwise stop it before its first line.
func seesWorker(w *world) {
	w.fake("cl.test.sh", `for _ in $(seq 1 50); do [ -s "`+w.dir+`/timeout.log" ] && break; sleep 0.1; done; echo '== 1 passed · 0 failed =='`)
}

// stableAfterWorkers makes the stable suite wait (up to 5 s) until n workers have logged their start, then pass.
func stableAfterWorkers(n int) func(*world) {
	return func(w *world) {
		w.fake("stable.test.sh", `for _ in $(seq 1 50); do c=0; [ -f "`+w.dir+`/timeout.log" ] && c=$(wc -l <"`+w.dir+`/timeout.log"); [ "$c" -ge `+fmt.Sprint(n)+` ] && break; sleep 0.1; done; echo '== 1 passed · 0 failed =='`)
	}
}

func loadScenarios() []scenario {
	return []scenario{
		{name: "load-workers-run-during-the-suite", build: func(w *world) {
			w.fake("mid.test.sh", cnt+`w 2; c >"`+w.dir+`/mid"; sleep 0.5; echo '== 1 passed · 0 failed ==' `)
		},
			args: hunt("--runs", "1", "--load", "2", "--load-timeout", "6", "--suite", "s/mid.test.sh"), want: 0},
		{name: "load-worker-command-line-default-timeout", build: seesWorker,
			args: hunt("--runs", "2", "--load", "1", "--suite-timeout", "7", "--suite", "s/cl.test.sh"), want: 0},
		{name: "load-worker-command-line-explicit-timeout", build: seesWorker,
			args: hunt("--runs", "1", "--load", "1", "--load-timeout", "0042", "--suite", "s/cl.test.sh"), want: 0},
		{name: "load-worker-dies-at-load-timeout", build: func(w *world) {
			w.fake("late.test.sh", cnt+`w 1; c >"`+w.dir+`/early"; sleep 6; c >"`+w.dir+`/late"; echo '== 1 passed · 0 failed =='`)
		}, args: hunt("--runs", "1", "--load", "1", "--load-timeout", "4", "--suite", "s/late.test.sh"), want: 0},
		{name: "load-expired-before-the-next-suite", build: func(w *world) {
			std(w)
			w.fake("first.test.sh", `echo '== 1 passed · 0 failed =='; sleep 4; exit 0`)
		}, args: hunt("--runs", "1", "--load", "2", "--load-timeout", "2", "--suite", "s/first.test.sh", "--suite", "s/stable.test.sh"), want: 2},
		{name: "load-expired-in-the-second-run", build: func(w *world) {
			w.fake("slowish.test.sh", `echo '== 1 passed · 0 failed =='; if [ "$FLAKE_HUNT_RUN" = 1 ]; then sleep 0.1; else sleep 4; fi; exit 0`)
		}, args: hunt("--runs", "3", "--load", "1", "--load-timeout", "3", "--suite", "s/slowish.test.sh"), want: 2},
		{name: "load-expired-files-no-issues", build: func(w *world) {
			std(w)
			w.fake("first.test.sh", `echo '  FAIL  x'; sleep 4; exit 1`)
		}, gh: true, args: hunt("--runs", "1", "--load", "2", "--load-timeout", "2", "--file-issues=apply", "--suite", "s/first.test.sh", "--suite", "s/stable.test.sh"), want: 2},
		{name: "load-long-timeout-never-expires", build: func(w *world) {
			std(w)
			w.fake("first.test.sh", `echo '== 1 passed · 0 failed =='; sleep 2; exit 0`)
		}, args: hunt("--runs", "1", "--load", "2", "--load-timeout", "30", "--suite", "s/first.test.sh", "--suite", "s/stable.test.sh"), want: 0},
		{name: "load-zero-never-expires", build: func(w *world) {
			std(w)
			w.fake("first.test.sh", `echo '== 1 passed · 0 failed =='; sleep 2; exit 0`)
		}, args: hunt("--runs", "1", "--load", "0", "--load-timeout", "1", "--suite", "s/first.test.sh", "--suite", "s/stable.test.sh"), want: 0},
		{name: "load-reported-in-the-totals", build: stableAfterWorkers(2), args: hunt("--runs", "1", "--load", "2", "--load-timeout", "20", "--suite", "s/stable.test.sh"), want: 0},
	}
}
