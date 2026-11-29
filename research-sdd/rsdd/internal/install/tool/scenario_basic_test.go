//go:build unix

package tool

import "os"

func init() {
	register(basicScenarios)
	register(checkScenarios)
}

// sc builds a scenario: name, exit code, expected stub call labels, setup, args.
func sc(name string, rc int, calls string, setup func(*world), args ...string) scenario {
	return scenario{name: name, args: args, setup: setup, rc: rc, calls: calls}
}

// with is a setup that plants quiet stubs, then runs more setups.
func with(stubs string, more ...func(*world)) func(*world) {
	return func(w *world) {
		for _, n := range splitWords(stubs) {
			w.stub(n, 0)
		}
		for _, m := range more {
			m(w)
		}
	}
}

func splitWords(s string) []string {
	var out []string
	cur := ""
	for _, r := range s + " " {
		if r == ' ' {
			if cur != "" {
				out = append(out, cur)
			}
			cur = ""
			continue
		}
		cur += string(r)
	}
	return out
}

// Usage, help, unknown flags, no operand: nothing here may reach a package manager, so brew is planted as a sentinel
// that would exit 0 (and write a bogus ledger row) if a flag leaked into the generic recipe.
func basicScenarios() []scenario {
	sentinel := with("brew")
	out := []scenario{
		sc("help-long", 0, "", sentinel, "--help"),
		sc("help-short", 0, "", sentinel, "-h"),
		sc("help-extra-args", 0, "", sentinel, "--help", "jadx", "--foo"),
		sc("no-args", 1, "", sentinel),
		sc("empty-recipe", 1, "", sentinel, ""),
		sc("list", 0, "", nil, "--list"),
		sc("list-extra-args", 0, "", nil, "--list", "x", "y"),
		sc("list-with-managers", 0, "", sentinel, "--list"),
	}
	for name, f := range map[string]string{"unknown-long": "--foo", "unknown-short": "-x", "dash": "-", "dashdash": "--", "prog-word": "--prog", "help-upper": "--HELP",
		"help-single-dash": "-help", "check-suffix": "--check-", "h-suffix": "-h2", "list-eq": "--list=1", "glob": "-*"} {
		out = append(out, sc("flag-"+name, 2, "", sentinel, f))
	}
	out = append(out, sc("flag-then-recipe", 2, "", sentinel, "--foo", "jadx"))
	return out
}

// checkScenarios: --check is `have`: command -v (externals, builtins, keywords, the script's own functions) or
// [ -x path ]. The stub of a present tool is never executed, so the call log stays empty.
func checkScenarios() []scenario {
	exe := func(w *world) {
		w.put(w.cwd+"/rel", "#!/bin/sh\n", 0o755)
		w.put(w.root+"/data", "x", 0o644)
		_ = os.MkdirAll(w.root+"/adir", 0o755)
	}
	out := []scenario{
		sc("check-no-operand", 1, "", nil, "--check"),
		sc("check-empty-operand", 1, "", nil, "--check", ""),
		sc("check-present", 0, "", with("sometool"), "--check", "sometool"),
		sc("check-absent", 1, "", nil, "--check", "zzz_absent_9f3k"),
		sc("check-extra-args-ignored", 0, "", with("sometool"), "--check", "sometool", "absent", "--x"),
		sc("check-first-wins", 1, "", with("sometool"), "--check", "absent", "sometool"),
		sc("check-abs-exec", 0, "", exe, "--check", "<ROOT>/cwd/rel"),
		sc("check-rel-exec", 0, "", exe, "--check", "./rel"),
		sc("check-rel-missing", 1, "", exe, "--check", "./nope"),
		sc("check-file-not-exec", 1, "", exe, "--check", "<ROOT>/data"),
		sc("check-directory", 0, "", exe, "--check", "<ROOT>/adir"),
		sc("check-path-nonexec-file", 0, "", func(w *world) { w.put(w.bin+"/shy", "x", 0o644) }, "--check", "shy"),
		sc("check-path-directory", 1, "", func(w *world) { _ = os.MkdirAll(w.bin+"/adir", 0o755) }, "--check", "adir"),
		sc("check-path-empty-element", 0, "", func(w *world) { w.setenv("PATH", w.bin+":"); w.put(w.cwd+"/here", "#!/bin/sh\n", 0o755) }, "--check", "here"),
		sc("check-space-name", 0, "", func(w *world) { w.stub("a b", 0) }, "--check", "a b"),
		sc("check-odd-absent", 1, "", nil, "--check", "tool name with spaces"),
		sc("check-newline-name", 1, "", nil, "--check", "tool\nname"),
		sc("check-glob-name", 1, "", with("brew"), "--check", "*"),
		sc("check-dollar-name", 1, "", nil, "--check", "$HOME"),
		sc("check-unicode-name", 1, "", nil, "--check", "ünï-tøøl"),
		sc("check-long-name", 1, "", nil, "--check", longName()),
		sc("check-dash-name", 1, "", nil, "--check", "--x"),
	}
	for _, b := range []string{"echo", "if", "[", ".", ":", "[[", "}", "!", "time", "type", "cd", "readarray", "coproc", "have", "ts", "usage", "log", "sudo_n"} {
		out = append(out, sc("check-word-"+wordLabel(b), 0, "", nil, "--check", b))
	}
	// brew_install is defined AFTER the --check dispatch, so it is not a known name there
	out = append(out, sc("check-word-brew_install", 1, "", nil, "--check", "brew_install"))
	return out
}

func longName() string {
	b := make([]byte, 300)
	for i := range b {
		b[i] = 'x'
	}
	return string(b)
}

func wordLabel(s string) string {
	switch s {
	case "[":
		return "bracket"
	case ".":
		return "dot"
	case ":":
		return "colon"
	case "[[":
		return "dbracket"
	case "}":
		return "rbrace"
	case "!":
		return "bang"
	}
	return s
}
