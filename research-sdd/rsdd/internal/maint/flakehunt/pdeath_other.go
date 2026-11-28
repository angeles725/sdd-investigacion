//go:build unix && !linux

package flakehunt

import "os/exec"

// diesWithParent is Linux's PR_SET_PDEATHSIG; the other unixes have no equivalent, so a worker relies on its
// --load-timeout and on the hunt stopping it.
func diesWithParent(*exec.Cmd) {}
