package tool

// sudoPassword is what sudo_n answers when `sudo -n` would need a password. apt-get itself exits 100 on an error,
// so the script's answer conflates the two; kept, because the ledger rows and exit codes depend on it.
const sudoPassword = 100

// sudoN is sudo_n: run sudo non-interactively, 100 when a password would be required (or sudo is absent).
func (t *tool) sudoN(argv ...string) int {
	if t.probeQuiet("sudo", "-n", "true") != 0 {
		return sudoPassword
	}
	return t.quiet(append([]string{"sudo"}, argv...)...)
}

// aptSpec is one apt-get recipe: the rows it writes.
type aptSpec struct{ tool, pkg, how, failHow string }

// aptInstall installs through `sudo -n apt-get`: row installed (0), needs-approval (3, a password is needed), or
// failed (4).
func (t *tool) aptInstall(a aptSpec) int {
	switch t.sudoN("apt-get", "install", "-y", "-q", a.pkg) {
	case 0:
		t.log(a.tool, a.how, "installed")
		return 0
	case sudoPassword:
		t.log(a.tool, a.how, "needs-approval", "sudo password required")
		return exitNeedsApproval
	}
	t.log(a.tool, a.failHow, "failed")
	return exitFailed
}

// bwrap is the sandbox that gates the slow test lane: it must be root-owned (apt), never brew.
func (t *tool) bwrap() int {
	if t.have("bwrap") {
		t.log("bwrap", "apt (present)", "already")
		return 0
	}
	return t.aptInstall(aptSpec{tool: "bwrap", pkg: "bubblewrap", how: "sudo apt bubblewrap", failHow: "apt bubblewrap"})
}

// diec has only a distro .deb, which needs sudo and a matching release: a manual step.
func (t *tool) diec() int {
	if t.have("diec") {
		t.log("diec", "apt (present)", "already")
		return 0
	}
	t.log("diec", "manual", "needs-approval", "install the matching .deb from horsicq/DIE-engine releases with sudo apt install ./die_<ver>_Ubuntu_<rel>_amd64.deb")
	return exitNeedsApproval
}
