package probe

import "path/filepath"

// ProbeRunner starts argv with extraEnv ("KEY=value", each replacing the caller's value) over the caller's
// environment and reports whether it exited 0. The Prober starts nothing itself: detect-tools hands it a plain
// exec, decompile-net a bounded proc run, and both get the same resolution order.
type ProbeRunner func(extraEnv, argv []string) bool

// probeTimeout is "${RSDD_PROBE_TIMEOUT:-10}".
func (p *Prober) probeTimeout() string {
	if t := p.get("RSDD_PROBE_TIMEOUT"); t != "" {
		return t
	}
	return "10"
}

// DotnetProbe is _rsdd_dotnet_probe: root holds shared/Microsoft.NETCore.App and `ilspycmd --version` exits 0 with
// DOTNET_ROOT=root, under timeout(1) when it is executable on PATH. Diagnostics are off so a killed probe leaves
// no IPC files behind.
func (p *Prober) DotnetProbe(root, ilspy string, run ProbeRunner) bool {
	if !p.isDir(root + "/shared/Microsoft.NETCore.App") {
		return false
	}
	argv := []string{p.abs(ilspy), "--version"}
	if tb, err := p.LookPath("timeout"); err == nil && p.isExec(tb) {
		argv = append([]string{tb, p.probeTimeout()}, argv...)
	}
	return run([]string{"DOTNET_EnableDiagnostics=0", "DOTNET_ROOT=" + root}, argv)
}

// DotnetRoot is rsdd_resolve_dotnet_root: RSDD_DOTNET_ROOT (authoritative: unusable fails closed with the
// shell's stderr message), then the ambient DOTNET_ROOT (falls through when unusable), then the directory of the
// dotnet binary on PATH (symlinks resolved) and its libexec sibling. ok is the shell's rc == 0; msg is what the
// shell wrote to stderr.
func (p *Prober) DotnetRoot(ilspy string, run ProbeRunner) (root, msg string, ok bool) {
	if r := p.get("RSDD_DOTNET_ROOT"); r != "" {
		if p.DotnetProbe(r, ilspy, run) {
			return r, "", true
		}
		return "", "ERROR: RSDD_DOTNET_ROOT='" + r + "' is set but ilspycmd --version failed with it (usability probe failed). Fix or unset RSDD_DOTNET_ROOT.\n", false
	}
	if r := p.get("DOTNET_ROOT"); r != "" && p.DotnetProbe(r, ilspy, run) {
		return r, "", true
	}
	bin, _ := p.LookPath("dotnet")
	if !p.isExec(bin) {
		return "", "", false
	}
	real, err := filepath.EvalSymlinks(p.abs(bin))
	if err != nil {
		real = p.abs(bin)
	}
	dir := filepath.Dir(real)
	for _, c := range []string{dir, filepath.Dir(dir) + "/libexec"} {
		if p.DotnetProbe(c, ilspy, run) {
			return c, "", true
		}
	}
	return "", "", false
}
