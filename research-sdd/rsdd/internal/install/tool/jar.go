package tool

import "strings"

// jar is one pinned-release recipe (a Java decompiler). The line numbers are those of the frozen script, for the
// messages bash printed: where $HOME is read, the idempotency check, the download line and the verification line.
type jar struct {
	name, file, pin, url string
	homeLine, idemLine   int
	downloadLine, vfLine int
}

var jars = []jar{
	{"vineflower", "vineflower.jar", "1dfcfe974395734fa467ce620661c7623d05ba83670de0529b1fbd63ff548b9d",
		"https://github.com/Vineflower/vineflower/releases/download/1.12.0/vineflower-1.12.0.jar", 131, 134, 141, 144},
	{"cfr", "cfr.jar", "f686e8f3ded377d7bc87d216a90e9e9512df4156e75b06c655a16648ae8765b2",
		"https://github.com/leibnitz27/cfr/releases/download/0.152/cfr-0.152.jar", 154, 157, 164, 167},
	{"procyon", "procyon.jar", "821da96012fc69244fa1ea298c90455ee4e021434bc796d3b9546ab24601b779",
		"https://github.com/mstrobel/procyon/releases/download/v0.6.0/procyon-decompiler-0.6.0.jar", 178, 181, 188, 191},
}

// jar installs a pinned release jar into the canonical tool home. Idempotent: a jar that is there and matches the
// pin is left alone. The download is verified BEFORE it is moved into place, so a bad file never reaches DEST.
func (t *tool) jar(j jar) int {
	home, ok := t.toolHome(j.homeLine)
	if !ok {
		return 1
	}
	dest := home + "/java/" + j.file
	if t.isFile(dest) && t.pinned(j, dest, j.idemLine) {
		t.log(j.name, "pinned jar present", "already", "sha256 "+j.pin)
		t.say(dest)
		return 0
	}
	dir := dest[:strings.LastIndex(dest, "/")]
	if !t.mkdirP(dir) {
		t.log(j.name, j.url, "failed", "cannot create dir "+dir)
		return exitFailed
	}
	tmp := t.mktemp()
	if !t.download(j, tmp) {
		t.removeF(tmp)
		t.log(j.name, j.url, "failed", "download error")
		return exitFailed
	}
	if !t.pinned(j, tmp, j.vfLine) {
		t.removeF(tmp)
		t.log(j.name, j.url, "failed", "sha256 mismatch")
		return exitFailed
	}
	if !t.mv(tmp, dest) {
		t.removeF(tmp)
		t.log(j.name, j.url, "failed", "mv to DEST failed")
		return exitFailed
	}
	t.log(j.name, j.url, "installed", "pinned "+j.pin)
	t.say(dest)
	return 0
}

// pinned is `echo "PIN  FILE" | sha256sum -c --status -`: the system's sha256sum checks the file against the pin.
func (t *tool) pinned(j jar, file string, line int) bool {
	in := j.pin + "  " + file + "\n"
	c := t.exec(true, &in, "sha256sum", "-c", "--status", "-")
	if c.notFound {
		t.notFound(line, "sha256sum")
	}
	return c.rc == 0
}

// download is `curl -fsSL URL -o TMP || wget -q URL -O TMP`; neither tool's output was redirected.
func (t *tool) download(j jar, tmp string) bool {
	c := t.forwarded("curl", "-fsSL", j.url, "-o", tmp)
	if c.notFound {
		t.notFound(j.downloadLine, "curl")
	}
	if c.rc == 0 {
		return true
	}
	c = t.forwarded("wget", "-q", j.url, "-O", tmp)
	if c.notFound {
		t.notFound(j.downloadLine, "wget")
	}
	return c.rc == 0
}
