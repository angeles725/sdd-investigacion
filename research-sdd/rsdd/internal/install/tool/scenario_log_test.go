//go:build unix

package tool

import "os"

const ledgerName = "/INSTALLED-TOOLS.md"

func init() {
	register(logScenarios)
}

// --log records a manual install: tool, how and status come from the operands ($3, the target, is accepted and
// ignored; the Target column is $RESEARCH_TARGET), each is mandatory and non-empty, the first call writes the header.
func logScenarios() []scenario {
	preLedger := func(w *world) {
		w.put(w.tb+ledgerName, "# my own header\n| old | `row` | already | ? | d | n |\n", 0o644)
	}
	asDir := func(w *world) { _ = os.MkdirAll(w.tb+ledgerName, 0o755) }
	target := func(v string) func(*world) { return func(w *world) { w.setenv("RESEARCH_TARGET", v) } }
	out := []scenario{
		sc("log-ok", 0, "", nil, "--log", "mytool", "apt install mytool", "target", "installed"),
		sc("log-appends-without-header", 0, "", preLedger, "--log", "mytool", "how", "t", "already"),
		sc("log-twice-keeps-one-header", 0, "", func(w *world) { w.put(w.tb+ledgerName, "", 0o644) }, "--log", "a", "b", "c", "failed"),
		sc("log-no-operands", 1, "", nil, "--log"),
		sc("log-missing-how", 1, "", nil, "--log", "mytool"),
		sc("log-missing-status", 1, "", nil, "--log", "mytool", "how", "target"),
		sc("log-empty-tool", 1, "", nil, "--log", "", "how", "t", "installed"),
		sc("log-empty-how", 1, "", nil, "--log", "tool", "", "t", "installed"),
		sc("log-empty-status", 1, "", nil, "--log", "tool", "how", "t", ""),
		sc("log-empty-target-allowed", 0, "", nil, "--log", "tool", "how", "", "installed"),
		sc("log-extra-operands", 0, "", nil, "--log", "tool", "how", "t", "installed", "extra", "more"),
		sc("log-target-env", 0, "", target("EduVolt"), "--log", "tool", "how", "t", "installed"),
		sc("log-target-env-empty", 0, "", target(""), "--log", "tool", "how", "t", "installed"),
		sc("log-target-env-odd", 0, "", target("a|b `c` $d"), "--log", "tool", "how", "t", "installed"),
		sc("log-pipe-in-tool", 0, "", nil, "--log", "a|b", "how", "t", "installed"),
		sc("log-backticks-in-how", 0, "", nil, "--log", "tool", "run `id` $(id)", "t", "installed"),
		sc("log-newline-in-how", 0, "", nil, "--log", "tool", "line1\nline2", "t", "installed"),
		sc("log-printf-verbs", 0, "", nil, "--log", "%s%d%n", "%s", "t", "%%"),
		sc("log-backslashes", 0, "", nil, "--log", `a\nb\\c`, `\t\x41`, "t", `\0`),
		sc("log-unicode", 0, "", nil, "--log", "ünï-tøøl", "インストール", "t", "✓"),
		sc("log-leading-dash-tool", 0, "", nil, "--log", "-x", "--how", "t", "-s"),
		sc("log-long-fields", 0, "", nil, "--log", longName(), longName(), "t", longName()),
		sc("log-ledger-is-directory", 0, "", asDir, "--log", "tool", "how", "t", "installed"),
		sc("log-ledger-is-directory-recipe", 3, "", asDir, "diec"),
	}
	return out
}
