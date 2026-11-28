//go:build !unix

package flakehunt

import "os/exec"

// Process groups are a unix notion: elsewhere the leader alone is stopped (worker.reap kills it through its handle).
type pgroup struct{}

func ownGroup(*exec.Cmd, bool) {}
func (*pgroup) record(int)     {}
func (*pgroup) stop(int, bool) {}
func groupAlive(int) bool      { return false }
