//go:build unix

package tool

func init() {
	register(brewScenarios)
}

// brew recipes: brew_install <tool> <probe>: no brew -> exit 4 (jadx falls to apt), probe present -> already, else
// `brew install <probe>`; exit 0 installed, 4 failed.
func brewScenarios() []scenario {
	var out []scenario
	for _, r := range []struct{ name, probe string }{{"apktool", "apktool"}, {"yara", "yara"}, {"kaitai", "kaitai-struct-compiler"}, {"hexedit", "hexedit"}, {"bvi", "bvi"}} {
		out = append(out,
			sc(r.name+"-no-brew", 4, "", nil, r.name),
			sc(r.name+"-present", 0, "", with("brew "+r.probe), r.name),
			sc(r.name+"-installs", 0, "brew", with("brew"), r.name),
			sc(r.name+"-extra-operand", 0, "brew", with("brew"), r.name, "ignored"),
			sc(r.name+"-brew-fails", 4, "brew", func(w *world) { w.stub("brew", 1) }, r.name),
		)
	}
	out = append(out,
		sc("jadx-brew-present-tool", 0, "", with("brew jadx"), "jadx"),
		sc("jadx-brew-installs", 0, "brew", with("brew"), "jadx"),
		sc("jadx-no-brew-no-sudo", 3, "", nil, "jadx"),
		sc("jadx-no-brew-sudo-password", 3, "sudo", func(w *world) { w.sudo(1) }, "jadx"),
		sc("jadx-no-brew-apt-ok", 0, "sudo,sudo,apt-get", func(w *world) { w.sudo(0); w.stub("apt-get", 0) }, "jadx"),
		sc("jadx-no-brew-apt-100-is-needs-approval", 3, "sudo,sudo,apt-get", func(w *world) { w.sudo(0); w.stub("apt-get", 100) }, "jadx"),
		sc("jadx-no-brew-apt-fails", 4, "sudo,sudo,apt-get", func(w *world) { w.sudo(0); w.stub("apt-get", 1) }, "jadx"),
		sc("jadx-no-brew-no-apt-get", 4, "sudo,sudo", func(w *world) { w.sudo(0) }, "jadx"),
		sc("jadx-brew-fails-apt-ok", 0, "brew,sudo,sudo,apt-get", func(w *world) { w.stub("brew", 1); w.sudo(0); w.stub("apt-get", 0) }, "jadx"),
		sc("jadx-brew-fails-apt-fails", 4, "brew,sudo,sudo,apt-get", func(w *world) { w.stub("brew", 1); w.sudo(0); w.stub("apt-get", 2) }, "jadx"),
		sc("jadx-brew-fails-no-sudo", 3, "brew", func(w *world) { w.stub("brew", 1) }, "jadx"),
	)
	return out
}
