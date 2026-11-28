//go:build unix

package tool

import "os"

func init() {
	register(buildScenarios)
}

// blutter and pycdc build from a git clone. git, cmake, make and the venv python are stubs: the git stub creates the
// directory it is asked to clone into (the last argument), the python stub creates the venv with the two stubs
// planted under <root>/pending, so the whole recipe is exercised without a clone, a compiler or a network.
func buildScenarios() []scenario {
	const fileX86 = `printf '%s\n' 'ELF 64-bit LSB pie executable, x86-64, version 1 (SYSV)'`
	clone := `for a in "$@"; do last="$a"; done; mkdir -p "$last"; : > "$last/blutter.py"`
	venv := func(w *world) {
		w.stubAt(w.root+"/pending/venv-python", "venv-python", 0, "")
		w.stubAt(w.root+"/pending/venv-pip", "venv-pip", 0, "")
		w.stub("python3", 0, `mkdir -p "$3/bin"; mv '`+w.root+`/pending/venv-python' "$3/bin/python"; mv '`+w.root+`/pending/venv-pip' "$3/bin/pip"`)
	}
	file := func(w *world, text string) { w.stub("file", 0, "printf '%s\\n' '"+text+"'") }
	target := func(w *world) string { return w.put(w.root+"/app.so", "so", 0o644) }
	full := func(w *world) { w.stub("git", 0, clone); venv(w) }
	out := []scenario{
		sc("blutter-no-target-no-brew", 0, "git,python3,venv-pip", full, "blutter"),
		sc("blutter-extra-operand", 0, "git,python3,venv-pip", full, "blutter", "<ROOT>/nothing", "more"),
		sc("blutter-brew-installs-every-dep", 0, "brew,brew,brew,brew,brew,git,python3,venv-pip", func(w *world) { full(w); w.stub("brew", 0) }, "blutter"),
		sc("blutter-brew-deps-present", 0, "brew,git,python3,venv-pip", func(w *world) { full(w); w.stubs("cmake", "ninja", "dart", "pkg-config"); w.stub("brew", 0) }, "blutter"),
		sc("blutter-brew-fails-is-ignored", 0, "brew,brew,brew,brew,brew,git,python3,venv-pip", func(w *world) { full(w); w.stub("brew", 1) }, "blutter"),
		sc("blutter-already-cloned", 0, "python3,venv-pip", func(w *world) { w.put(w.home+"/dev/blutter/blutter.py", "", 0o644); venv(w) }, "blutter"),
		sc("blutter-clone-fails", 4, "git", func(w *world) { w.stub("git", 128) }, "blutter"),
		sc("blutter-no-git", 4, "", nil, "blutter"),
		sc("blutter-venv-present", 0, "git,venv-pip", func(w *world) {
			w.stub("git", 0, clone)
			w.stubAt(w.home+"/dev/blutter/.venv/bin/python", "venv-python", 0, "")
			w.stubAt(w.home+"/dev/blutter/.venv/bin/pip", "venv-pip", 0, "")
		}, "blutter"),
		sc("blutter-venv-python-without-pip", 0, "git", func(w *world) {
			w.stub("git", 0, clone)
			w.stubAt(w.home+"/dev/blutter/.venv/bin/python", "venv-python", 0, "")
		}, "blutter"),
		sc("blutter-python3-fails-usr-python3-fallback", 0, "git,python3,usr-python3", func(w *world) {
			w.stub("git", 0, clone)
			w.stub("python3", 1)
			w.stubAt(w.usrPython, "usr-python3", 0, "")
		}, "blutter"),
		sc("blutter-both-pythons-fail", 0, "git,python3,usr-python3", func(w *world) {
			w.stub("git", 0, clone)
			w.stub("python3", 1)
			w.stubAt(w.usrPython, "usr-python3", 1, "")
		}, "blutter"),
		sc("blutter-no-python", 0, "git", func(w *world) { w.stub("git", 0, clone) }, "blutter"),
		sc("blutter-pip-fails-is-ignored", 0, "git,python3,venv-pip", func(w *world) {
			w.stub("git", 0, clone)
			w.stubAt(w.root+"/pending/venv-python", "venv-python", 0, "")
			w.stubAt(w.root+"/pending/venv-pip", "venv-pip", 3, "")
			w.stub("python3", 0, `mkdir -p "$3/bin"; mv '`+w.root+`/pending/venv-python' "$3/bin/python"; mv '`+w.root+`/pending/venv-pip' "$3/bin/pip"`)
		}, "blutter"),
		sc("blutter-home-unset", 1, "", func(w *world) { w.unsetenv("HOME"); full(w) }, "blutter"),

		sc("blutter-x86-64-target", 5, "file", func(w *world) { target(w); w.stub("file", 0, fileX86) }, "blutter", "<ROOT>/app.so"),
		sc("blutter-x86_64-underscore", 5, "file", func(w *world) { target(w); file(w, "ELF x86_64 thing") }, "blutter", "<ROOT>/app.so"),
		sc("blutter-i386-target", 5, "file", func(w *world) { target(w); file(w, "ELF 32-bit LSB, Intel 80386, version 1") }, "blutter", "<ROOT>/app.so"),
		sc("blutter-pe32-target", 5, "file", func(w *world) { target(w); file(w, "PE32 executable (console) Intel 80386") }, "blutter", "<ROOT>/app.so"),
		sc("blutter-arm64-target", 0, "file,git,python3,venv-pip", func(w *world) { target(w); file(w, "ELF 64-bit LSB shared object, ARM aarch64"); full(w) }, "blutter", "<ROOT>/app.so"),
		sc("blutter-arm64-word-target", 0, "file,git,python3,venv-pip", func(w *world) { target(w); file(w, "Mach-O 64-bit arm64 executable"); full(w) }, "blutter", "<ROOT>/app.so"),
		sc("blutter-aarch64-wins-over-x86", 0, "file,git,python3,venv-pip", func(w *world) { target(w); file(w, "aarch64 but also x86-64 text"); full(w) }, "blutter", "<ROOT>/app.so"),
		sc("blutter-unknown-arch-proceeds", 0, "file,git,python3,venv-pip", func(w *world) { target(w); file(w, "data"); full(w) }, "blutter", "<ROOT>/app.so"),
		sc("blutter-file-prints-nothing", 0, "file,git,python3,venv-pip", func(w *world) { target(w); w.stub("file", 0); full(w) }, "blutter", "<ROOT>/app.so"),
		sc("blutter-no-file-tool", 0, "git,python3,venv-pip", func(w *world) { target(w); full(w) }, "blutter", "<ROOT>/app.so"),
		sc("blutter-target-does-not-exist", 0, "git,python3,venv-pip", func(w *world) { w.stub("file", 0, fileX86); full(w) }, "blutter", "<ROOT>/missing.so"),
		sc("blutter-target-relative", 5, "file", func(w *world) { w.put(w.cwd+"/app.so", "so", 0o644); w.stub("file", 0, fileX86) }, "blutter", "app.so"),
		sc("blutter-target-directory", 5, "file", func(w *world) { w.stub("file", 0, fileX86) }, "blutter", "<ROOT>/home"),
		sc("blutter-target-empty-operand", 0, "git,python3,venv-pip", func(w *world) { w.stub("file", 0, fileX86); full(w) }, "blutter", ""),
		sc("blutter-target-from-env", 5, "file", func(w *world) { target(w); w.stub("file", 0, fileX86); w.setenv("BLUTTER_TARGET", w.root+"/app.so") }, "blutter"),
		sc("blutter-operand-beats-env", 0, "file,git,python3,venv-pip", func(w *world) {
			target(w)
			file(w, "ARM aarch64")
			full(w)
			w.setenv("BLUTTER_TARGET", "/nowhere")
		}, "blutter", "<ROOT>/app.so"),
		sc("blutter-empty-operand-uses-env", 5, "file", func(w *world) { target(w); w.stub("file", 0, fileX86); w.setenv("BLUTTER_TARGET", w.root+"/app.so") }, "blutter", ""),
		sc("blutter-long-arch-truncated-in-ledger", 5, "file", func(w *world) {
			target(w)
			file(w, "ELF 64-bit LSB pie executable, x86-64, version 1 (SYSV), dynamically linked, interpreter /lib64/ld-linux-x86-64.so.2")
		}, "blutter", "<ROOT>/app.so"),
		sc("blutter-arch-exactly-40", 5, "file", func(w *world) { target(w); file(w, "x86-64 0123456789012345678901234567890") }, "blutter", "<ROOT>/app.so"),
		sc("blutter-arch-41", 5, "file", func(w *world) { target(w); file(w, "x86-64 01234567890123456789012345678901") }, "blutter", "<ROOT>/app.so"),
		sc("blutter-arch-39", 5, "file", func(w *world) { target(w); file(w, "x86-64 012345678901234567890123456789") }, "blutter", "<ROOT>/app.so"),
		sc("blutter-arch-non-ascii-c-locale", 5, "file", func(w *world) { target(w); file(w, "x86-64 ünï-ço-dé-ünï-ço-dé-ünï-ço-dé-ünï-ço-dé") }, "blutter", "<ROOT>/app.so"),
		sc("blutter-arch-non-ascii-utf8", 5, "file", func(w *world) {
			target(w)
			file(w, "x86-64 ünï-ço-dé-ünï-ço-dé-ünï-ço-dé-ünï-ço-dé")
			w.setenv("LC_ALL", "C.UTF-8")
		}, "blutter", "<ROOT>/app.so"),
		sc("blutter-target-with-spaces", 5, "file", func(w *world) { w.put(w.root+"/my app.so", "so", 0o644); w.stub("file", 0, fileX86) }, "blutter", "<ROOT>/my app.so"),

		sc("pycdc-already-built", 0, "", func(w *world) { w.put(w.home+"/dev/pycdc/pycdc", "#!/bin/sh\n", 0o755) }, "pycdc"),
		sc("pycdc-built-not-executable", 3, "git", func(w *world) { w.put(w.home+"/dev/pycdc/pycdc", "x", 0o644); w.stub("git", 128) }, "pycdc"),
		sc("pycdc-builds", 0, "git,cmake,make", func(w *world) {
			w.stub("git", 0, `for a in "$@"; do last="$a"; done; mkdir -p "$last"`)
			w.stubs("cmake", "make")
		}, "pycdc"),
		sc("pycdc-clone-fails", 3, "git", func(w *world) { w.stub("git", 128); w.stubs("cmake", "make") }, "pycdc"),
		sc("pycdc-no-git", 3, "", with("cmake make"), "pycdc"),
		sc("pycdc-no-cmake", 3, "git", func(w *world) {
			w.stub("git", 0, `for a in "$@"; do last="$a"; done; mkdir -p "$last"`)
			w.stub("make", 0)
		}, "pycdc"),
		sc("pycdc-cmake-fails", 3, "git,cmake", func(w *world) {
			w.stub("git", 0, `for a in "$@"; do last="$a"; done; mkdir -p "$last"`)
			w.stub("cmake", 1)
			w.stub("make", 0)
		}, "pycdc"),
		sc("pycdc-make-fails", 3, "git,cmake,make", func(w *world) {
			w.stub("git", 0, `for a in "$@"; do last="$a"; done; mkdir -p "$last"`)
			w.stub("cmake", 0)
			w.stub("make", 2)
		}, "pycdc"),
		sc("pycdc-clone-creates-no-dir", 3, "git", func(w *world) { w.stub("git", 0); w.stub("cmake", 0); w.stub("make", 0) }, "pycdc"),
		sc("pycdc-home-unset", 1, "", func(w *world) { w.unsetenv("HOME"); w.stubs("git", "cmake", "make") }, "pycdc"),
		sc("pycdc-home-with-spaces", 0, "git,cmake,make", func(w *world) {
			w.setenv("HOME", w.root+"/my home")
			_ = os.MkdirAll(w.root+"/my home", 0o755)
			w.stub("git", 0, `for a in "$@"; do last="$a"; done; mkdir -p "$last"`)
			w.stubs("cmake", "make")
		}, "pycdc"),
		sc("pycdc-home-relative", 0, "git,cmake,make", func(w *world) {
			w.setenv("HOME", "relhome")
			w.stub("git", 0, `for a in "$@"; do last="$a"; done; mkdir -p "$last"`)
			w.stubs("cmake", "make")
		}, "pycdc"),
	}
	return out
}
