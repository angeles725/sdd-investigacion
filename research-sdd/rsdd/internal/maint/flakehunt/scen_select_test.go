package flakehunt

// Suite selection: --suites files, --suite, and the `run-all.sh --list-suites` default with its --tier fallback.

func chain(fs ...func(*world)) func(*world) {
	return func(w *world) {
		for _, f := range fs {
			f(w)
		}
	}
}

func put(rel, body string) func(*world) { return func(w *world) { w.write(rel, body, 0o644) } }

// runAll installs a fake run-all.sh in the repo; body is its script.
func runAll(body string) func(*world) {
	return func(w *world) {
		w.write("repo/research-sdd/toolbelt/tests/run-all.sh", "#!/usr/bin/env bash\n"+body+"\n", 0o755)
	}
}

// tierRunAll logs its arguments, rejects --tier core unless <W>/accept-tier exists, and lists two suites otherwise.
func tierRunAll(w *world) {
	runAll(`echo "$*" >>"` + w.dir + `/ra.log"
case "$*" in
  *"--tier core"*) [ -f "` + w.dir + `/accept-tier" ] || { echo "usage: run-all.sh ..." >&2; exit 2; }; echo s/stable.test.sh; exit 0 ;;
esac
printf 's/stable.test.sh\ns/skip.test.sh\n'`)(w)
}

// stubNode is a node that holds no JavaScript engine: it passes a suite it was given alone and fails one that got extra
// arguments. A real node dies under the address-space cap of `make test`, and what is checked here is only that the
// suite runs under the `node` of PATH and never gets --prove-teeth.
func stubNode(w *world) {
	w.replaceTool("node", "#!/usr/bin/env bash\nif [ \"$#\" -gt 1 ]; then echo \"  FAIL  got args $*\"; exit 1; fi\necho '== 1 passed · 0 failed =='\n")
}

func listArg(w *world) []string {
	return []string{"--runs", "2", "--load", "0", "--suites", w.dir + "/list"}
}

func selectionScenarios() []scenario {
	return []scenario{
		{name: "suites-file-edges", build: chain(std, put("list", "# header\n\n  s/stable.test.sh  # trailing\ns/skip.test.sh\ns/flaky.test.sh")),
			args: huntArgs(listArg), want: 1},
		{name: "suites-file-crlf-and-tabs", build: chain(std, put("list", "\ts/stable.test.sh\r\r\n s/flaky.test.sh \t\r\n")), args: huntArgs(listArg), want: 1},
		{name: "suites-file-hash-truncates", build: chain(std, put("list", "s/stable.test.sh#x\ns/flaky.test.sh# s/broken.test.sh\n")), args: huntArgs(listArg), want: 1},
		{name: "suites-file-only-comments", build: chain(std, put("list", "# a\n   \n\t# b\n")), args: huntArgs(listArg), want: 2},
		{name: "suites-file-relative-to-cwd", build: chain(std, func(w *world) { w.write("cwd/list", "s/stable.test.sh\ns/flaky.test.sh\n", 0o644) }),
			args: hunt("--runs", "2", "--load", "0", "--suites", "list"), want: 1},
		{name: "suites-and-suite-are-exclusive", build: chain(std, put("list", "s/stable.test.sh\n")),
			args: huntArgs(func(w *world) []string { return []string{"--suites", w.dir + "/list", "--suite", "s/stable.test.sh"} }), want: 2},
		{name: "suite-then-suites-are-exclusive", build: chain(std, put("list", "s/stable.test.sh\n")),
			args: huntArgs(func(w *world) []string { return []string{"--suite", "s/stable.test.sh", "--suites", w.dir + "/list"} }), want: 2},
		{name: "suites-twice-last-wins", build: chain(std, put("l1", "s/broken.test.sh\n"), put("l2", "s/stable.test.sh\n")),
			args: huntArgs(func(w *world) []string {
				return []string{"--runs", "1", "--load", "0", "--suites", w.dir + "/l1", "--suites", w.dir + "/l2"}
			}), want: 0},
		{name: "tier-default-passes-no-flag", build: chain(std, tierRunAll), args: hunt("--runs", "1", "--load", "0"), want: 0},
		{name: "tier-all-explicit", build: chain(std, tierRunAll), args: hunt("--runs", "1", "--load", "0", "--tier", "all"), want: 0},
		{name: "tier-core-rejected-falls-back-with-note", build: chain(std, tierRunAll), args: hunt("--runs", "1", "--load", "0", "--tier", "core"), want: 0},
		{name: "tier-core-accepted", build: chain(std, tierRunAll, put("accept-tier", "")), args: hunt("--runs", "1", "--load", "0", "--tier", "core"), want: 0},
		{name: "tier-core-with-explicit-suites-does-not-list", build: chain(std, tierRunAll), args: hunt("--runs", "1", "--load", "0", "--tier", "core", "--suite", "s/stable.test.sh"), want: 0},
		{name: "run-all-list-fails", build: chain(std, runAll(`exit 1`)), args: hunt("--runs", "1", "--load", "0"), want: 2},
		{name: "run-all-core-and-plain-both-fail", build: chain(std, runAll(`exit 1`)), args: hunt("--runs", "1", "--load", "0", "--tier", "core"), want: 2},
		{name: "run-all-lists-nothing", build: chain(std, runAll(`exit 0`)), args: hunt("--runs", "1", "--load", "0"), want: 2},
		{name: "run-all-lists-a-missing-suite", build: chain(std, runAll(`echo s/stable.test.sh; echo s/nope.test.sh`)), args: hunt("--runs", "1", "--load", "0"), want: 2},
		{name: "run-all-list-keeps-whitespace", build: chain(std, runAll(`printf '  s/stable.test.sh\n'`)), args: hunt("--runs", "1", "--load", "0"), want: 2},
		{name: "run-all-list-no-final-newline-and-blank-lines", build: chain(std, runAll(`printf '\ns/stable.test.sh\n\n\ns/flaky.test.sh'`)), args: hunt("--runs", "2", "--load", "0"), want: 1},
		{name: "run-all-stderr-is-dropped", build: chain(std, runAll(`echo noise >&2; echo s/stable.test.sh`)), args: hunt("--runs", "1", "--load", "0"), want: 0},
		{name: "run-all-runs-in-the-repo", build: chain(std, func(w *world) { runAll(`pwd >>"` + w.dir + `/ra.cwd"; echo s/stable.test.sh`)(w) }), args: hunt("--runs", "1", "--load", "0"), want: 0},
		{name: "mjs-runs-under-node-without-prove-teeth", build: chain(stubNode, std, put("repo/s/m.test.mjs", "// no engine needed: node is a stub\n")),
			args: hunt("--runs", "2", "--load", "0", "--prove-teeth", "--suite", "s/m.test.mjs", "--suite", "s/stable.test.sh"), want: 0},
		{name: "mjs-without-node-is-degraded", build: chain(std, put("repo/s/m.test.mjs", "x\n"), func(w *world) { w.drop("node") }),
			args: hunt("--runs", "1", "--load", "0", "--suite", "s/m.test.mjs"), want: 2},
		{name: "shell-only-hunt-without-node-runs", build: chain(std, func(w *world) { w.drop("node") }), args: hunt("--runs", "1", "--load", "0", "--suite", "s/stable.test.sh"), want: 0},
		{name: "suite-path-with-a-space", build: chain(std, func(w *world) { w.fake("a b.test.sh", `echo '== 1 passed · 0 failed =='`) }),
			args: hunt("--runs", "1", "--load", "0", "--suite", "s/a b.test.sh"), want: 0},
		{name: "runs-with-leading-zero-prints-as-given", build: std, args: hunt("--runs", "03", "--load", "0", "--suite", "s/stable.test.sh"), want: 0},
		{name: "suite-is-a-directory", build: chain(std, func(w *world) { w.write("repo/s/d/x", "", 0o644) }), args: hunt("--runs", "1", "--load", "0", "--suite", "s/d"), want: 2},
	}
}
