//go:build unix && !linux

package proc

import "os/exec"

// BindToParent is a no-op off Linux: no other platform has a parent-death signal. A caller there is bounded by
// StopGroup alone.
func BindToParent(*exec.Cmd) {}
