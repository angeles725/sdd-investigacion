//go:build unix

package tool

func init() {
	register(genericScenarios)
}

// An unknown recipe: brew install, else non-interactive sudo apt, never a pipe to a shell. Exit 3 when sudo would
// need a password (or when anything answers 100: apt-get itself exits 100 on an error, a legacy conflation kept).
func genericScenarios() []scenario {
	apt := func(code int) func(*world) { return func(w *world) { w.sudo(0); w.stub("apt-get", code) } }
	out := []scenario{
		sc("generic-brew-installs", 0, "brew", with("brew"), "somepkg"),
		sc("generic-brew-fails-apt-ok", 0, "brew,sudo,sudo,apt-get", func(w *world) { w.stub("brew", 1); apt(0)(w) }, "somepkg"),
		sc("generic-no-brew-apt-ok", 0, "sudo,sudo,apt-get", apt(0), "somepkg"),
		sc("generic-no-brew-no-sudo", 3, "", nil, "somepkg"),
		sc("generic-sudo-password", 3, "sudo", func(w *world) { w.sudo(1) }, "somepkg"),
		sc("generic-apt-100", 3, "sudo,sudo,apt-get", apt(100), "somepkg"),
		sc("generic-apt-fails", 4, "sudo,sudo,apt-get", apt(1), "somepkg"),
		sc("generic-apt-signal-exit", 4, "sudo,sudo,apt-get", apt(137), "somepkg"),
		sc("generic-brew-fails-no-sudo", 3, "brew", func(w *world) { w.stub("brew", 1) }, "somepkg"),
		sc("generic-extra-operands", 0, "brew", with("brew"), "somepkg", "more", "-x"),
		sc("generic-case-sensitive-jadx", 0, "brew", with("brew"), "Jadx"),
		sc("generic-builtin-name", 0, "brew", with("brew"), "echo"),
		sc("generic-numeric", 0, "brew", with("brew"), "1"),
	}
	for name, recipe := range map[string]string{"space": "foo bar", "pipe": "a|b", "slash": "x/y", "newline": "two\nlines", "cmdsubst": "$(touch pwned)", "glob": "*",
		"unicode": "ünï-tøøl", "quote": "it's", "backtick": "`id`", "equals": "a=b", "percent": "%s%d", "backslash": `a\nb`, "long": longName(), "dot": ".", "tilde": "~root"} {
		out = append(out, sc("generic-odd-"+name, 0, "brew", with("brew"), recipe), sc("generic-odd-apt-"+name, 0, "sudo,sudo,apt-get", apt(0), recipe))
	}
	return out
}
