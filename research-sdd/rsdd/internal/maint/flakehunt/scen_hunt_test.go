package flakehunt

// The hunt itself: classification, the results file, timeouts, skips, forwarded flags, the per-suite environment.

func suites(names ...string) []string {
	var a []string
	for _, n := range names {
		a = append(a, "--suite", "s/"+n+".test.sh")
	}
	return a
}

func with(base []string, more ...string) []string {
	return append(append([]string(nil), more...), base...)
}

func huntScenarios() []scenario {
	all4 := suites("stable", "flaky", "broken", "skip")
	return []scenario{
		{name: "classify", build: std, args: hunt(with(all4, "--runs", "4", "--load", "0")...), want: 1},
		{name: "clean", build: std, args: hunt(with(suites("stable", "skip"), "--runs", "2", "--load", "0")...), want: 0},
		{name: "broken-only", build: std, args: hunt(with(suites("broken"), "--runs", "3", "--load", "0")...), want: 1},
		{name: "runs-1-failure-reads-broken", build: std, args: hunt(with(suites("flaky"), "--runs", "1", "--load", "0")...), want: 1},
		{name: "single-flaky", build: std, args: hunt(with(suites("flaky"), "--runs", "2", "--load", "0")...), want: 1},
		{name: "order-flaky-first", build: std, args: hunt(with(suites("flaky", "stable", "skip"), "--runs", "2", "--load", "0")...), want: 1},
		{name: "order-flaky-middle", build: std, args: hunt(with(suites("stable", "flaky", "skip"), "--runs", "2", "--load", "0")...), want: 1},
		{name: "order-flaky-last", build: std, args: hunt(with(suites("stable", "skip", "flaky"), "--runs", "2", "--load", "0")...), want: 1},
		{name: "duplicate-suite-counts-twice", build: std, args: hunt(with(suites("broken", "broken"), "--runs", "2", "--load", "0")...), want: 1},
		{name: "absolute-suite-path", build: std, args: huntArgs(func(w *world) []string {
			return []string{"--runs", "2", "--load", "0", "--suite", w.repo + "/s/flaky.test.sh"}
		}), want: 1},
		{name: "timeout", build: func(w *world) { w.fake("slow.test.sh", "exec sleep 9.211") },
			args: hunt(with(suites("slow"), "--runs", "2", "--load", "0", "--suite-timeout", "1")...), want: 1},
		{name: "timeout-trapped-term-still-timeout", build: func(w *world) { w.fake("slow.test.sh", "trap 'exit 0' TERM; sleep 9.3 & wait") },
			args: hunt(with(suites("slow"), "--runs", "1", "--load", "0", "--suite-timeout", "1")...), want: 1},
		{name: "suite-exit-124-is-timeout", build: func(w *world) { w.fake("t.test.sh", "exit 124") },
			args: hunt(with(suites("t"), "--runs", "2", "--load", "0")...), want: 1},
		{name: "suite-killed-by-signal", build: func(w *world) { w.fake("k.test.sh", "kill -9 $$") },
			args: hunt(with(suites("k"), "--runs", "2", "--load", "0")...), want: 1},
		{name: "suite-exit-127", build: func(w *world) { w.fake("x.test.sh", "exit 127") },
			args: hunt(with(suites("x"), "--runs", "1", "--load", "0")...), want: 1},
		{name: "fail-line-tabs-become-spaces", build: func(w *world) { w.fake("f.test.sh", `printf 'noise\n  FAIL  a\tb\n  FAIL  second\n'; exit 1`) },
			args: hunt(with(suites("f"), "--runs", "2", "--load", "0")...), want: 1},
		{name: "fail-line-needs-two-space-indent", build: func(w *world) { w.fake("f.test.sh", `printf ' FAIL  one-space\n   FAIL  three\nFAIL  none\n'; exit 1`) },
			args: hunt(with(suites("f"), "--runs", "1", "--load", "0")...), want: 1},
		{name: "skip-mixed-with-pass-is-stable", build: func(w *world) {
			w.standard()
			w.fake("mixed.test.sh", `if [ "$FLAKE_HUNT_RUN" = 1 ]; then echo 'SKIP: first'; else echo '== 1 passed · 0 failed =='; fi; exit 0`)
		}, args: hunt(with(suites("mixed", "skip"), "--runs", "2", "--load", "0")...), want: 0},
		{name: "skip-line-anywhere", build: func(w *world) {
			w.fake("s.test.sh", `echo 'pre'; echo 'SKIP: late'; echo '== 1 passed · 0 failed =='`)
		},
			args: hunt(with(suites("s"), "--runs", "2", "--load", "0")...), want: 2},
		{name: "duplicate-skip-suite-reads-stable", build: func(w *world) { w.fake("s.test.sh", `echo 'SKIP: dup'`) },
			args: hunt(with(suites("s", "s"), "--runs", "2", "--load", "0")...), want: 0},
		{name: "skip-with-nonzero-exit-is-fail", build: func(w *world) { w.fake("s.test.sh", `echo 'SKIP: x'; exit 3`) },
			args: hunt(with(suites("s"), "--runs", "2", "--load", "0")...), want: 1},
		{name: "prove-teeth-off", build: func(w *world) {
			w.fake("args.test.sh", `echo "[$*]" >>"`+w.dir+`/args.log"; echo '== 1 passed · 0 failed =='`)
		},
			args: hunt(with(suites("args"), "--runs", "1", "--load", "0")...), want: 0},
		{name: "prove-teeth-on", build: func(w *world) {
			w.fake("args.test.sh", `echo "[$*]" >>"`+w.dir+`/args.log"; echo '== 1 passed · 0 failed =='`)
		},
			args: hunt(with(suites("args"), "--runs", "1", "--load", "0", "--prove-teeth")...), want: 0},
		{name: "suite-environment", build: func(w *world) {
			w.fake("env.test.sh", `{ echo "run=$FLAKE_HUNT_RUN suite=$FLAKE_HUNT_SUITE out=$FLAKE_HUNT_OUT"; echo "tmp=$TMPDIR"; pwd; [ -d "$TMPDIR" ] && echo tmp-exists; touch "$TMPDIR/junk"; echo "gh=${GH_TOKEN-unset} gt=${GITHUB_TOKEN-unset}"; } >>"`+w.dir+`/env.log"; echo '== 1 passed · 0 failed =='`)
		}, env: []string{"GH_TOKEN=secret-gh", "GITHUB_TOKEN=secret-gt"}, args: hunt(with(suites("env", "env"), "--runs", "2", "--load", "0")...), want: 0},
		{name: "suite-stdin-is-null", build: func(w *world) {
			w.fake("in.test.sh", `read -r x && echo "got:$x" >>"`+w.dir+`/in.log"; echo '== 1 passed · 0 failed =='`)
		},
			args: hunt(with(suites("in"), "--runs", "1", "--load", "0")...), want: 0},
		{name: "suite-stderr-in-log", build: func(w *world) {
			w.fake("e.test.sh", `echo out1; echo err1 >&2; echo out2; echo '== 1 passed · 0 failed =='`)
		},
			args: hunt(with(suites("e"), "--runs", "1", "--load", "0")...), want: 0},
	}
}
