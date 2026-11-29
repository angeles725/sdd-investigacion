//go:build unix && !linux

package proc

import (
	"errors"
	"syscall"
)

// Identity is liveness only off Linux (no /proc start time): start is always 0.
func Identity(pid int) (start uint64, alive bool) {
	if pid <= 0 {
		return 0, false
	}
	err := syscall.Kill(pid, 0)
	return 0, err == nil || errors.Is(err, syscall.EPERM)
}
