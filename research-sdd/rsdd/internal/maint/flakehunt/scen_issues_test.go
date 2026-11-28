package flakehunt

// --file-issues: dry and apply, the dedupe against open issues, and every way gh can be missing or fail. gh is always
// the stub of the world: nothing here can reach a real remote.

func issueWorld(w *world) { w.standard(); w.ghStub() }

// existing is the stub's `issue list` answer.
func existing(body string) func(*world) { return put("gh-existing", body) }

func one(extra ...string) func(*world) []string {
	return hunt(with(suites("flaky"), append([]string{"--runs", "2", "--load", "0"}, extra...)...)...)
}

func issueScenarios() []scenario {
	both := func(extra ...string) func(*world) []string {
		return hunt(with(suites("stable", "flaky", "broken"), append([]string{"--runs", "2", "--load", "0"}, extra...)...)...)
	}
	return []scenario{
		{name: "issues-dry-create", build: issueWorld, gh: true, args: one("--file-issues"), want: 1},
		{name: "issues-dry-comment-on-existing", build: chain(issueWorld, existing("77\tflake: flaky.test.sh failed 1/2 under CPU load\n")), gh: true, args: one("--file-issues"), want: 1},
		{name: "issues-dry-near-miss-titles-do-not-dedupe", build: chain(issueWorld, existing(
			"88\tflake: myflaky.test.sh failed 1/2 under CPU load\n89\tflake: flaky.test.sh.old failed 1/2\n90\tFLAKE: flaky.test.sh failed\n91\tfix flake: flaky.test.sh failed\n92\tflake: flaky.test.sh\n")),
			gh: true, args: one("--file-issues"), want: 1},
		{name: "issues-dry-first-matching-title-wins", build: chain(issueWorld, existing("5\tother\n6\tflake: flaky.test.sh a\n7\tflake: flaky.test.sh b\n")), gh: true, args: one("--file-issues"), want: 1},
		{name: "issues-dry-list-line-forms", build: chain(issueWorld, existing("\t12\tflake: flaky.test.sh x\n")), gh: true, args: one("--file-issues"), want: 1},
		{name: "issues-dry-list-line-doubled-tab", build: chain(issueWorld, existing("13\t\tflake: flaky.test.sh x\n")), gh: true, args: one("--file-issues"), want: 1},
		{name: "issues-dry-list-line-without-a-tab", build: chain(issueWorld, existing("flake: flaky.test.sh x\n")), gh: true, args: one("--file-issues"), want: 1},
		{name: "issues-dry-list-no-final-newline", build: chain(issueWorld, existing("14\tflake: flaky.test.sh x")), gh: true, args: one("--file-issues"), want: 1},
		{name: "issues-dry-search-fails-says-not-checked", build: chain(issueWorld, put("gh-fail", "")), gh: true, args: one("--file-issues"), want: 1},
		{name: "issues-dry-without-gh-says-not-checked", build: issueWorld, args: one("--file-issues"), want: 1},
		{name: "issues-dry-gh-runs-in-the-repo", build: issueWorld, gh: true, args: one("--file-issues"), want: 1},
		{name: "issues-dry-flaky-and-broken-in-suite-order", build: issueWorld, gh: true, args: both("--file-issues"), want: 1},
		{name: "issues-dry-clean-hunt-calls-no-gh", build: issueWorld, gh: true, args: hunt(with(suites("stable", "skip"), "--runs", "2", "--load", "0", "--file-issues")...), want: 0},
		{name: "issues-apply-create", build: issueWorld, gh: true, args: one("--file-issues=apply"), want: 1},
		{name: "issues-apply-comment-on-existing", build: chain(issueWorld, existing("77\tflake: flaky.test.sh failed 1/2 under CPU load\n")), gh: true, args: one("--file-issues=apply"), want: 1},
		{name: "issues-apply-search-fails-files-nothing", build: chain(issueWorld, put("gh-fail", "")), gh: true, args: one("--file-issues=apply"), want: 2},
		{name: "issues-apply-create-fails", build: chain(issueWorld, put("gh-create-fail", "")), gh: true, args: both("--file-issues=apply"), want: 2},
		{name: "issues-apply-without-gh-is-degraded", build: issueWorld, args: one("--file-issues=apply"), want: 2},
		{name: "issues-apply-clean-hunt-needs-no-gh", build: issueWorld, args: hunt(with(suites("stable"), "--runs", "2", "--load", "0", "--file-issues=apply")...), want: 0},
		{name: "issues-apply-flaky-and-broken", build: issueWorld, gh: true, args: both("--file-issues=apply"), want: 1},
		{name: "issues-apply-broken-is-filed", build: issueWorld, gh: true, args: hunt(with(suites("stable", "broken"), "--runs", "2", "--load", "0", "--file-issues=apply")...), want: 1},
		{name: "issues-apply-gh-gets-the-token-suites-do-not", build: func(w *world) {
			issueWorld(w)
			w.fake("tok.test.sh", `echo "gh=${GH_TOKEN-unset} gt=${GITHUB_TOKEN-unset}" >>"`+w.dir+`/suite.tok"; echo '  FAIL x'; exit 1`)
		}, env: []string{"GH_TOKEN=secret-gh", "GITHUB_TOKEN=secret-gt"}, gh: true, args: hunt(with(suites("tok"), "--runs", "2", "--load", "0", "--file-issues=apply")...), want: 1},
		{name: "issues-evidence-url-in-the-body", build: issueWorld, gh: true, args: one("--file-issues=apply", "--evidence-url", "https://example.invalid/o/r/actions/runs/42"), want: 1},
		{name: "issues-no-evidence-line-without-the-flag", build: issueWorld, gh: true, args: one("--file-issues=apply"), want: 1},
		{name: "issues-evidence-without-file-issues-writes-nothing", build: issueWorld, gh: true, args: one("--evidence-url", "https://example.invalid/r"), want: 1},
		{name: "issues-unsafe-suite-name-is-not-filed", build: func(w *world) {
			issueWorld(w)
			w.fake("we ird.test.sh", `echo '  FAIL  x'; exit 1`)
			w.fake("ok.test.sh", `echo '  FAIL  y'; exit 1`)
		}, gh: true, args: hunt("--runs", "2", "--load", "0", "--file-issues=apply", "--suite", "s/we ird.test.sh", "--suite", "s/ok.test.sh"), want: 2},
		{name: "issues-unsafe-suite-name-dry", build: func(w *world) {
			issueWorld(w)
			w.fake("we$ird.test.sh", `echo '  FAIL  x'; exit 1`)
		}, gh: true, args: hunt("--runs", "2", "--load", "0", "--file-issues", "--suite", "s/we$ird.test.sh"), want: 2},
		{name: "issues-same-basename-in-two-directories", build: func(w *world) {
			issueWorld(w)
			w.write("repo/t/broken.test.sh", "#!/usr/bin/env bash\necho '  FAIL  other dir'; exit 1\n", 0o755)
		}, gh: true, args: hunt("--runs", "2", "--load", "0", "--file-issues=apply", "--suite", "s/broken.test.sh", "--suite", "t/broken.test.sh"), want: 1},
		{name: "issues-quoting-of-an-out-dir-with-specials", build: issueWorld, gh: true,
			args: func(w *world) []string {
				return []string{"--repo", w.repo, "--out", w.dir + "/o u~t,{x}", "--runs", "2", "--load", "0", "--file-issues", "--suite", "s/flaky.test.sh"}
			}, want: 1},
		{name: "issues-quoting-of-a-non-ascii-out-dir-in-the-c-locale", build: issueWorld, gh: true,
			args: func(w *world) []string {
				return []string{"--repo", w.repo, "--out", w.dir + "/é-out", "--runs", "2", "--load", "0", "--file-issues", "--suite", "s/flaky.test.sh"}
			}, want: 1},
		{name: "issues-quoting-of-a-non-ascii-out-dir-in-utf8", build: issueWorld, gh: true, env: []string{"LC_ALL=C.UTF-8"},
			args: func(w *world) []string {
				return []string{"--repo", w.repo, "--out", w.dir + "/é-out", "--runs", "2", "--load", "0", "--file-issues", "--suite", "s/flaky.test.sh"}
			}, want: 1},
		{name: "issues-first-failing-line-with-specials-in-the-body", build: func(w *world) {
			issueWorld(w)
			w.fake("sp.test.sh", `printf '  FAIL  100%% $x `+"`y`"+` \\n done\n'; exit 1`)
		}, gh: true, args: hunt("--runs", "2", "--load", "0", "--file-issues=apply", "--suite", "s/sp.test.sh"), want: 1},
	}
}
