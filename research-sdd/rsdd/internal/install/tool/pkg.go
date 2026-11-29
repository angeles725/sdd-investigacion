package tool

// The pip, pipx, dotnet and cargo recipes. Each is idempotent through have(), and every outcome is a ledger row.

// uncompyle6 installs decompyle3 into the user site: `pip --user`.
func (t *tool) uncompyle6() int {
	if t.quiet("python3", "-m", "pip", "install", "--user", "-q", "decompyle3") == 0 {
		t.log("uncompyle6", "pip --user decompyle3", "installed")
		return 0
	}
	t.log("uncompyle6", "pip decompyle3", "failed")
	return exitFailed
}

// ilspycmd is a dotnet global tool; present on PATH or in ~/.dotnet/tools counts as installed.
func (t *tool) ilspycmd() int {
	present := t.have("ilspycmd")
	if !present {
		h, ok := t.home(lineIlspyHome)
		if !ok {
			return 1
		}
		present = t.have(h + "/.dotnet/tools/ilspycmd")
	}
	if present {
		t.log("ilspycmd", "dotnet tool (present)", "already")
		return 0
	}
	if t.quiet("dotnet", "tool", "install", "-g", "ilspycmd") == 0 {
		t.log("ilspycmd", "dotnet tool install -g ilspycmd", "installed")
		return 0
	}
	t.log("ilspycmd", "dotnet tool ilspycmd", "failed")
	return exitFailed
}

// frida installs frida-tools through pipx (system python is PEP-668 externally managed, pip --user is blocked);
// pipx itself is bootstrapped with pip --user when it is missing.
func (t *tool) frida() int {
	if t.have("frida") && t.have("frida-trace") {
		t.log("frida", "pipx (present)", "already", "frida + frida-trace on PATH")
		return 0
	}
	if !t.have("pipx") {
		t.quiet("python3", "-m", "pip", "install", "--user", "-q", "pipx")
	}
	if t.have("pipx") && t.quiet("pipx", "install", "frida-tools") == 0 {
		t.log("frida", "pipx install frida-tools", "installed", "frida + frida-trace -> ~/.local/bin")
		return 0
	}
	t.log("frida", "pipx install frida-tools", "failed", "pipx missing or install failed; ensure ~/.local/bin on PATH")
	return exitFailed
}

// capa is flare-capa through pipx, forced onto python3.12. The script's `have pipx || return 4` sits outside a
// function, where `return` is a silent no-op, so a missing pipx fell through to the same failed row; kept.
func (t *tool) capa() int {
	if t.have("capa") {
		t.log("capa", "pipx (present)", "already")
		return 0
	}
	if t.have("pipx") && t.quiet("pipx", "install", "--python", "python3.12", "flare-capa") == 0 {
		t.log("capa", "pipx --python python3.12 flare-capa", "installed", "capa -> ~/.local/bin")
		return 0
	}
	t.log("capa", "pipx flare-capa", "failed", "pipx/python3.12 missing")
	return exitFailed
}

// brewPython is BREW_PY="$(command -v /home/linuxbrew/.linuxbrew/bin/python3 2>/dev/null || true)".
func (t *tool) brewPython() string {
	if p, err := t.prober.LookPath(t.brewPy); err == nil {
		return p
	}
	return ""
}

// floss compiles C++ bindings and needs a python with dev headers: linuxbrew's.
func (t *tool) floss() int {
	if t.have("floss") {
		t.log("floss", "pipx (present)", "already")
		return 0
	}
	if py := t.brewPython(); t.have("pipx") && py != "" && t.quiet("pipx", "install", "--python", py, "flare-floss") == 0 {
		t.log("floss", "pipx --python <brew> flare-floss", "installed", "floss -> ~/.local/bin")
		return 0
	}
	t.log("floss", "pipx flare-floss", "failed", "needs pipx + a python with dev headers (brew python)")
	return exitFailed
}

// unblob is pipx, with linuxbrew's python when there is one.
func (t *tool) unblob() int {
	if t.have("unblob") {
		t.log("unblob", "pipx (present)", "already")
		return 0
	}
	argv := []string{"pipx", "install"}
	if py := t.brewPython(); py != "" {
		argv = append(argv, "--python", py)
	}
	if t.have("pipx") && t.quiet(append(argv, "unblob")...) == 0 {
		t.log("unblob", "pipx unblob", "installed", "unblob -> ~/.local/bin")
		return 0
	}
	t.log("unblob", "pipx unblob", "failed", "needs pipx")
	return exitFailed
}

// krak2 (Krakatau v2, Rust) is the one modify-capable tool; it has no crates.io release, so it builds from git.
func (t *tool) krak2() int {
	if t.have("krak2") {
		t.log("krak2", "cargo (present)", "already")
		return 0
	}
	if !t.have("cargo") {
		t.log("krak2", "cargo missing", "needs-approval", "install rust first (brew install rust)")
		return exitNeedsApproval
	}
	h, ok := t.home(lineKrakHome)
	if !ok {
		return 1
	}
	if t.quiet("cargo", "install", "--git", "https://github.com/Storyyeller/Krakatau", "--root", h+"/.local") == 0 {
		t.log("krak2", "cargo install --git Storyyeller/Krakatau", "installed", "krak2 -> ~/.local/bin")
		return 0
	}
	t.log("krak2", "cargo install Krakatau", "failed", "cargo build failed")
	return exitFailed
}

// Lines of the frozen script that read $HOME (the `unbound variable` message names them).
const (
	lineBlutterHome = 71
	linePycdcHome   = 109
	lineIlspyHome   = 127
	lineKrakHome    = 235
)
