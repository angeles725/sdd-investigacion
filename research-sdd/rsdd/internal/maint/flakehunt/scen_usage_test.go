package flakehunt

import "strings"

// The command line: every refusal before anything runs, and every typed degraded state of the startup checks.

func usageScenarios() []scenario {
	var all []scenario
	add := func(name string, want int, args ...string) {
		all = append(all, scenario{name: "usage-" + name, build: std, args: raw(args...), want: want})
	}
	for _, f := range []string{"--repo", "--runs", "--load", "--load-timeout", "--suite-timeout", "--suites", "--suite", "--tier", "--out", "--evidence-url"} {
		add("missing-value-"+strings.TrimPrefix(f, "--"), 2, f)
		add("missing-value-after-others-"+strings.TrimPrefix(f, "--"), 2, "--prove-teeth", "--runs", "2", f)
	}
	add("help-short", 0, "-h")
	add("help-long", 0, "--help")
	add("help-after-valid-flags", 0, "--runs", "2", "--help")
	add("help-before-unknown", 0, "--help", "--bogus")
	add("unknown-before-help", 2, "--bogus", "--help")
	add("unknown-flag", 2, "--bogus")
	add("unknown-flag-value-form", 2, "--runs=3")
	add("positional", 2, "s/stable.test.sh")
	add("file-issues-unknown-mode", 2, "--file-issues=bogus")
	add("file-issues-empty-mode", 2, "--file-issues=")
	add("prove-teeth-with-value", 2, "--prove-teeth=1")
	add("flag-value-may-look-like-a-flag", 2, "--repo", "--runs", "--bogus")
	return all
}

// bad is one refused value: the flags are given after --repo/--out, with the stable suite selected.
func bad(name string, want int, args ...string) scenario {
	return scenario{name: "invalid-" + name, build: std, args: hunt(append([]string{"--suite", "s/stable.test.sh", "--load", "0"}, args...)...), want: want}
}

func degradedScenarios() []scenario {
	fakeNproc := func(body string) func(*world) {
		return func(w *world) { w.replaceTool("nproc", "#!/usr/bin/env bash\n"+body+"\n") }
	}
	noLoad := func(name, nproc string, want int) scenario {
		workers := 2
		if nproc == "echo 1" {
			workers = 1
		}
		return scenario{name: "nproc-" + name, build: chain(std, fakeNproc(nproc), stableAfterWorkers(workers)), args: hunt("--runs", "1", "--load-timeout", "20", "--suite", "s/stable.test.sh"), want: want}
	}
	return []scenario{
		bad("runs-zero", 2, "--runs", "0"), bad("runs-word", 2, "--runs", "abc"), bad("runs-empty", 2, "--runs", ""), bad("runs-negative", 2, "--runs", "-1"),
		bad("runs-fraction", 2, "--runs", "1.5"), bad("runs-trailing-space", 2, "--runs", "1 "), bad("runs-huge", 2, "--runs", "99999999999999999999"),
		bad("load-negative", 2, "--load", "-1"), bad("load-word", 2, "--load", "abc"),
		bad("load-timeout-zero", 2, "--load-timeout", "0"), bad("load-timeout-word", 2, "--load-timeout", "x"),
		bad("suite-timeout-zero", 2, "--suite-timeout", "0"), bad("suite-timeout-word", 2, "--suite-timeout", "x"), bad("suite-timeout-empty", 2, "--suite-timeout", ""),
		bad("tier-word", 2, "--tier", "mid"), bad("tier-empty", 2, "--tier", ""), bad("tier-extras", 2, "--tier", "extras"),
		bad("evidence-not-http", 2, "--evidence-url", "ftp://x"), bad("evidence-bare-word", 2, "--evidence-url", "not a url"),
		bad("evidence-whitespace", 2, "--evidence-url", "https://a b"), bad("evidence-tab", 2, "--evidence-url", "http://a\tb"),
		bad("evidence-scheme-only-is-accepted", 1, "--evidence-url", "http://", "--suite", "s/broken.test.sh", "--runs", "1"),
		bad("evidence-empty-is-accepted", 0, "--evidence-url", "", "--runs", "1"),
		{name: "load-timeout-empty-is-the-default", build: std, args: hunt("--suite", "s/stable.test.sh", "--load", "0", "--load-timeout", "", "--runs", "1"), want: 0},
		{name: "load-empty-is-the-default-from-nproc", build: chain(std, fakeNproc("echo 1"), stableAfterWorkers(1)), args: hunt("--suite", "s/stable.test.sh", "--load", "", "--load-timeout", "20", "--runs", "1"), want: 0},
		{name: "tool-missing-timeout", build: chain(std, func(w *world) { w.drop("timeout") }), args: hunt("--runs", "1", "--load", "0", "--suite", "s/stable.test.sh"), want: 2},
		{name: "tool-missing-nproc", build: chain(std, func(w *world) { w.drop("nproc") }), args: hunt("--runs", "1", "--load", "0", "--suite", "s/stable.test.sh"), want: 2},
		{name: "tool-missing-bash", build: chain(std, func(w *world) { w.drop("bash") }), args: hunt("--runs", "1", "--load", "0", "--suite", "s/stable.test.sh"), want: 2},
		{name: "tool-missing-several-reports-the-first", build: chain(std, func(w *world) { w.drop("nproc", "timeout") }), args: hunt("--runs", "1", "--load", "0", "--suite", "s/stable.test.sh"), want: 2},
		{name: "tool-missing-checked-before-the-values", build: chain(std, func(w *world) { w.drop("timeout") }), args: hunt("--runs", "0", "--suite", "s/stable.test.sh"), want: 2},
		noLoad("5-gives-load-2", "echo 5", 0), noLoad("1-gives-load-1", "echo 1", 0), noLoad("4-gives-load-2", "echo 4", 0),
		noLoad("zero-is-degraded", "echo 0", 2), noLoad("word-is-degraded", "echo abc", 2), noLoad("empty-is-degraded", "exit 0", 2),
		noLoad("fails-is-degraded", "echo 4; exit 1", 2),
		{name: "nproc-not-needed-when-load-is-given", build: chain(std, fakeNproc("exit 1")), args: hunt("--runs", "1", "--load", "0", "--suite", "s/stable.test.sh"), want: 0},
		{name: "run-all-missing", build: std, args: hunt("--runs", "1", "--load", "0"), want: 2},
		{name: "suite-list-unreadable", build: std, args: huntArgs(func(w *world) []string { return []string{"--load", "0", "--suites", w.dir + "/none"} }), want: 2},
		{name: "suite-list-empty", build: chain(std, put("empty", "")), args: huntArgs(func(w *world) []string { return []string{"--load", "0", "--suites", w.dir + "/empty"} }), want: 2},
		{name: "suite-missing", build: std, args: hunt("--load", "0", "--suite", "s/nope.test.sh"), want: 2},
		{name: "suite-empty-name-is-ignored", build: std, args: hunt("--runs", "1", "--load", "0", "--suite", "", "--suite", "s/stable.test.sh"), want: 0},
		{name: "only-empty-suite-names", build: std, args: hunt("--runs", "1", "--load", "0", "--suite", ""), want: 2},
		{name: "nothing-measured-all-skipped", build: std, args: hunt(with(suites("skip"), "--runs", "2", "--load", "0")...), want: 2},
		{name: "nothing-measured-files-no-issues", build: std, gh: true, args: hunt(with(suites("skip"), "--runs", "2", "--load", "0", "--file-issues=apply")...), want: 2},
	}
}
