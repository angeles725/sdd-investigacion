package tool

// generic is the arm for a name with no recipe: brew install, else sudo apt. Never a pipe to a shell.
func (t *tool) generic(name string) int {
	if t.have("brew") && t.quiet("brew", "install", name) == 0 {
		t.log(name, "brew install "+name+" (generic)", "installed")
		return 0
	}
	rc := t.sudoN("apt-get", "install", "-y", "-q", name)
	switch rc {
	case 0:
		t.log(name, "sudo apt "+name+" (generic)", "installed")
		return 0
	case sudoPassword:
		t.log(name, "sudo apt "+name, "needs-approval", "sudo password required")
		return exitNeedsApproval
	}
	t.log(name, "generic", "failed", "no known recipe; add one to tool-registry.md")
	return exitFailed
}
