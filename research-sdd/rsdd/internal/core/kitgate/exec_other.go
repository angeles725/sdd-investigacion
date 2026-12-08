//go:build !unix

package kitgate

import (
	"os/exec"
	"time"
)

// gateGroup is nothing off unix: there are no process groups, and the lock is never contended (kitmaint.Flock).
type gateGroup struct{}

func (*gateGroup) prepare(*exec.Cmd)  {}
func (*gateGroup) started(int)        {}
func (*gateGroup) signal(bool)        {}
func (*gateGroup) stop(time.Duration) {}
