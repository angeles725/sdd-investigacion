package tool

import (
	"fmt"
	"os"
)

// linePycdcCd is the line of the frozen script that holds `( cd "$DEST" && cmake . && make )`.
const linePycdcCd = 112

// pycdc (Python bytecode decompiler) is built from a clone with cmake and make. A missing compiler or a failed build
// is a manual step (needs-approval, exit 3), not a failure.
func (t *tool) pycdc() int {
	home, ok := t.home(linePycdcHome)
	if !ok {
		return 1
	}
	dest := home + "/dev/pycdc"
	if t.have(dest + "/pycdc") {
		t.log("pycdc", "build (present)", "already", dest)
		t.say(dest + "/pycdc")
		return 0
	}
	t.mkdirP(home + "/dev")
	if t.quiet("git", "clone", "--depth", "1", "https://github.com/zrax/pycdc.git", dest) == 0 && t.have("cmake") && t.build(dest) {
		t.log("pycdc", "git clone zrax/pycdc + cmake make", "installed", dest)
		t.say(dest + "/pycdc")
		return 0
	}
	t.log("pycdc", "git clone zrax/pycdc + cmake", "needs-approval", "cmake/compiler missing or build failed")
	return exitNeedsApproval
}

// build is `( cd "$DEST" && cmake . && make )`: both run inside the clone.
func (t *tool) build(dir string) bool {
	if fi, err := os.Stat(t.abs(dir)); err != nil || !fi.IsDir() {
		reason := "Not a directory"
		if err != nil {
			reason = errnoText(err)
		}
		fmt.Fprintf(t.s.Err, "%s: line %d: cd: %s: %s\n", t.prog, linePycdcCd, dir, reason)
		return false
	}
	c := t.at(dir)
	return c.quiet("cmake", ".") == 0 && c.quiet("make") == 0
}
