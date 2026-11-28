package tool

import "slices"

// `command -v NAME` answers for more than programs on PATH: bash also finds its builtins, its reserved words and the
// functions the script defined. have() is that command, so --check says "available" for `echo`, `if` or `log`.
// The lists are those of bash 5.2 (`compgen -b`, `compgen -k`); a test compares them with the host's bash.
var (
	shellBuiltins = []string{".", ":", "[", "alias", "bg", "bind", "break", "builtin", "caller", "cd", "command", "compgen", "complete", "compopt",
		"continue", "declare", "dirs", "disown", "echo", "enable", "eval", "exec", "exit", "export", "false", "fc", "fg", "getopts", "hash", "help",
		"history", "jobs", "kill", "let", "local", "logout", "mapfile", "popd", "printf", "pushd", "pwd", "read", "readarray", "readonly", "return",
		"set", "shift", "shopt", "source", "suspend", "test", "times", "trap", "true", "type", "typeset", "ulimit", "umask", "unalias", "unset", "wait"}
	shellKeywords = []string{"!", "[[", "]]", "{", "}", "case", "coproc", "do", "done", "elif", "else", "esac", "fi", "for", "function", "if", "in",
		"select", "then", "time", "until", "while"}
	// scriptFunctions are defined before the --check arm runs; brew_install comes after it, so --check does not know it.
	scriptFunctions = []string{"have", "ts", "usage", "log", "sudo_n"}
)

func isShellWord(name string) bool {
	return slices.Contains(shellBuiltins, name) || slices.Contains(shellKeywords, name) || slices.Contains(scriptFunctions, name)
}

// have is the script's have(): `command -v "$1" >/dev/null 2>&1 || [ -x "$1" ]`.
func (t *tool) have(name string) bool {
	if isShellWord(name) {
		return true
	}
	if _, err := t.prober.LookPath(name); err == nil {
		return true
	}
	return t.prober.IsExec(name)
}
