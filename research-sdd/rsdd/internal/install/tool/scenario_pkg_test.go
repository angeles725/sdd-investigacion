//go:build unix

package tool

import "os"

func init() {
	register(pkgScenarios)
}

// The pip / pipx / dotnet / cargo / apt recipes and the manual one (diec).
func pkgScenarios() []scenario {
	apt := func(code int) func(*world) { return func(w *world) { w.sudo(0); w.stub("apt-get", code) } }
	homeTool := func(w *world) { w.put(w.home+"/.dotnet/tools/ilspycmd", "#!/bin/sh\n", 0o755) }
	// a pip stub that makes pipx appear, as `pip install --user pipx` does
	bootstrap := func(w *world) {
		w.stubAt(w.root+"/pending/pipx", "pipx", 0, "")
		w.stub("python3", 0, `mv '`+w.root+`/pending/pipx' '`+w.bin+`/pipx'`)
	}
	brewPy := func(w *world) { w.stubAt(w.brewPython, "brewpy", 0, "") }
	out := []scenario{
		sc("uncompyle6-installs", 0, "python3", with("python3"), "uncompyle6"),
		sc("uncompyle6-pip-fails", 4, "python3", func(w *world) { w.stub("python3", 1) }, "uncompyle6"),
		sc("uncompyle6-no-python", 4, "", nil, "uncompyle6"),

		sc("ilspycmd-on-path", 0, "", with("ilspycmd dotnet"), "ilspycmd"),
		sc("ilspycmd-in-dotnet-tools", 0, "", with("dotnet", homeTool), "ilspycmd"),
		sc("ilspycmd-dotnet-tools-not-executable", 0, "dotnet", func(w *world) { w.put(w.home+"/.dotnet/tools/ilspycmd", "x", 0o644); w.stub("dotnet", 0) }, "ilspycmd"),
		sc("ilspycmd-installs", 0, "dotnet", with("dotnet"), "ilspycmd"),
		sc("ilspycmd-install-fails", 4, "dotnet", func(w *world) { w.stub("dotnet", 1) }, "ilspycmd"),
		sc("ilspycmd-no-dotnet", 4, "", nil, "ilspycmd"),
		sc("ilspycmd-home-unset", 1, "", func(w *world) { w.unsetenv("HOME"); w.stub("dotnet", 0) }, "ilspycmd"),
		sc("ilspycmd-home-unset-but-on-path", 0, "", func(w *world) { w.unsetenv("HOME"); w.stub("ilspycmd", 0) }, "ilspycmd"),
		sc("ilspycmd-home-empty", 0, "dotnet", func(w *world) { w.setenv("HOME", ""); w.stub("dotnet", 0) }, "ilspycmd"),

		sc("frida-both-present", 0, "", with("frida frida-trace pipx"), "frida"),
		sc("frida-only-frida", 0, "pipx", with("frida pipx"), "frida"),
		sc("frida-only-trace", 0, "pipx", with("frida-trace pipx"), "frida"),
		sc("frida-pipx-installs", 0, "pipx", with("pipx"), "frida"),
		sc("frida-pipx-fails", 4, "pipx", func(w *world) { w.stub("pipx", 1) }, "frida"),
		sc("frida-no-pipx-pip-bootstraps", 0, "python3,pipx", bootstrap, "frida"),
		sc("frida-no-pipx-pip-does-not-help", 4, "python3", with("python3"), "frida"),
		sc("frida-no-pipx-no-python", 4, "", nil, "frida"),

		sc("capa-present", 0, "", with("capa pipx"), "capa"),
		sc("capa-installs", 0, "pipx", with("pipx"), "capa"),
		sc("capa-pipx-fails", 4, "pipx", func(w *world) { w.stub("pipx", 1) }, "capa"),
		sc("capa-no-pipx-is-still-a-failed-row", 4, "", nil, "capa"),

		sc("floss-present", 0, "", with("floss"), "floss"),
		sc("floss-installs-with-brew-python", 0, "pipx", with("pipx", brewPy), "floss"),
		sc("floss-no-brew-python", 4, "", with("pipx"), "floss"),
		sc("floss-no-pipx", 4, "", brewPy, "floss"),
		sc("floss-pipx-fails", 4, "pipx", func(w *world) { w.stub("pipx", 1); brewPy(w) }, "floss"),
		sc("floss-brew-python-not-executable", 4, "", func(w *world) { w.stub("pipx", 0); w.put(w.brewPython, "x", 0o644) }, "floss"),

		sc("unblob-present", 0, "", with("unblob"), "unblob"),
		sc("unblob-with-brew-python", 0, "pipx", with("pipx", brewPy), "unblob"),
		sc("unblob-without-brew-python", 0, "pipx", with("pipx"), "unblob"),
		sc("unblob-pipx-fails", 4, "pipx", func(w *world) { w.stub("pipx", 1) }, "unblob"),
		sc("unblob-no-pipx", 4, "", nil, "unblob"),

		sc("krak2-present", 0, "", with("krak2"), "krak2"),
		sc("krak2-no-cargo", 3, "", nil, "krak2"),
		sc("krak2-installs", 0, "cargo", with("cargo"), "krak2"),
		sc("krak2-cargo-fails", 4, "cargo", func(w *world) { w.stub("cargo", 1) }, "krak2"),
		sc("krak2-home-unset", 1, "", func(w *world) { w.unsetenv("HOME"); w.stub("cargo", 0) }, "krak2"),
		sc("krak2-no-cargo-home-unset", 3, "", func(w *world) { w.unsetenv("HOME") }, "krak2"),

		sc("bwrap-present", 0, "", with("bwrap"), "bwrap"),
		sc("bwrap-no-sudo", 3, "", nil, "bwrap"),
		sc("bwrap-sudo-password", 3, "sudo", func(w *world) { w.sudo(1) }, "bwrap"),
		sc("bwrap-apt-ok", 0, "sudo,sudo,apt-get", apt(0), "bwrap"),
		sc("bwrap-apt-100", 3, "sudo,sudo,apt-get", apt(100), "bwrap"),
		sc("bwrap-apt-fails", 4, "sudo,sudo,apt-get", apt(1), "bwrap"),

		sc("diec-present", 0, "", with("diec"), "diec"),
		sc("diec-absent-needs-approval", 3, "", nil, "diec"),
		sc("diec-present-extra-operand", 0, "", with("diec"), "diec", "x"),
		sc("diec-dir-named-diec-is-not-a-tool", 3, "", func(w *world) { _ = os.MkdirAll(w.bin+"/diec", 0o755) }, "diec"),
	}
	return out
}
