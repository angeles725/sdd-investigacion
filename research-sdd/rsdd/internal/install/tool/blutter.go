package tool

import "strings"

// blutter (Dart/Flutter AOT reverse engineering, worawit/blutter) compiles a Dart VM from source, so it needs the
// build deps first, a clone and a venv (brew's python is PEP-668 externally managed). It supports ARM64 only: an
// x64 or x86 target is declined with exit 5 BEFORE anything is built (a 20-minute dead end turned into a decline).
func (t *tool) blutter(args []string) int {
	home, ok := t.home(lineBlutterHome)
	if !ok {
		return 1
	}
	dest := home + "/dev/blutter"
	t.mkdirP(home + "/dev")
	if rc, declined := t.blutterPrecheck(args); declined {
		return rc
	}
	if t.have("brew") {
		t.brewDeps()
	}
	if !t.isFile(dest + "/blutter.py") {
		if t.quiet("git", "clone", "--depth", "1", "https://github.com/worawit/blutter.git", dest) != 0 {
			t.log("blutter", "git clone worawit/blutter", "failed", "clone error")
			return exitFailed
		}
	}
	if !t.prober.IsExec(dest + "/.venv/bin/python") {
		if t.quiet("python3", "-m", "venv", dest+"/.venv") != 0 {
			t.quiet(t.usrPy, "-m", "venv", dest+"/.venv")
		}
	}
	if t.prober.IsExec(dest + "/.venv/bin/pip") {
		t.quiet(dest+"/.venv/bin/pip", "install", "-q", "capstone", "pyelftools", "requests")
	}
	t.log("blutter", "brew(cmake ninja dart-sdk capstone icu4c pkg-config) + git clone worawit/blutter + venv(capstone pyelftools requests)", "installed",
		dest+"; run via .venv: "+dest+"/.venv/bin/python "+dest+"/blutter.py <dir-with-app.so+libflutter.so> <out>")
	t.say(dest + "/blutter.py")
	return 0
}

// brewDeps installs what is missing of the build deps, user-space; every failure is ignored (the clone decides).
func (t *tool) brewDeps() {
	for _, d := range []struct{ probe, pkg string }{{"cmake", "cmake"}, {"ninja", "ninja"}, {"dart", "dart-sdk"}, {"pkg-config", "pkg-config"}} {
		if !t.have(d.probe) {
			t.quiet("brew", "install", d.pkg)
		}
	}
	t.quiet("brew", "install", "capstone", "icu4c") // C libs with no probe command; brew install is idempotent
}

// blutterPrecheck is the compatibility precheck: the target is $2, else $BLUTTER_TARGET; when it exists, `file -b`
// must not say x64 or x86. declined is true with exit 5 (and the ledger row and the stderr line) for those.
func (t *tool) blutterPrecheck(args []string) (rc int, declined bool) {
	tgt := ""
	if len(args) > 1 {
		tgt = args[1]
	}
	if tgt == "" {
		tgt = t.env.get("BLUTTER_TARGET")
	}
	if tgt == "" || !t.exists(tgt) {
		return 0, false
	}
	// ARCH="$(file -b "$TGT" 2>/dev/null)": stdout without its trailing newlines; a missing file(1) leaves it empty
	arch := strings.TrimRight(string(t.exec(true, nil, "file", "-b", tgt).out), "\n")
	if strings.Contains(arch, "aarch64") || strings.Contains(arch, "arm64") {
		return 0, false
	}
	for _, x := range []string{"x86-64", "x86_64", "Intel 80386", "PE32"} {
		if strings.Contains(arch, x) {
			t.log("blutter", "compat precheck (file: "+t.prefix(arch, 40)+")", "incompatible",
				"ARM64-only tool; target is x64/x86 -> NOT building (saves ~20min dead-end). Use strings/manual or an x64 Dart-AOT tool")
			t.sayErr("INCOMPATIBLE: blutter supports ARM64 only; target is not ARM64 (" + arch + ")")
			return exitIncompatible, true
		}
	}
	return 0, false
}

// prefix is ${s:0:n}: n characters in a UTF-8 locale (a byte that is not valid UTF-8 counts as one), n bytes
// otherwise.
func (t *tool) prefix(s string, n int) string {
	if !t.utf8Locale() {
		return s[:min(n, len(s))]
	}
	seen := 0
	for i := range s { // i is the byte offset of each character
		if seen == n {
			return s[:i]
		}
		seen++
	}
	return s
}
