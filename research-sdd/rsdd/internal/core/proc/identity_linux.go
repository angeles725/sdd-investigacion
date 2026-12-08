//go:build linux

package proc

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"syscall"
)

// Identity reports whether pid is a live process and a token for WHICH process it is: the start time of
// /proc/<pid>/stat (field 22, clock ticks since boot). A pid is reused, a pid together with its start time is not, so a
// record naming (pid, start) is still true only while Identity(pid) returns that start. A zombie (exited, not yet
// reaped) is not alive: it holds no lock and runs nothing. start is 0 when the platform cannot say, and a caller then
// compares liveness only; pid <= 0 is never alive.
func Identity(pid int) (start uint64, alive bool) {
	if pid <= 0 {
		return 0, false
	}
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) || errors.Is(err, syscall.ESRCH) {
			return 0, false
		}
		return 0, signalAlive(pid) // /proc unreadable (hidepid): liveness only
	}
	start, state, ok := parseStat(b)
	if !ok {
		return 0, signalAlive(pid)
	}
	if state == "Z" || state == "X" {
		return 0, false
	}
	return start, true
}

// parseStat reads the state (field 3) and the start time (field 22) of a /proc/<pid>/stat text. The command name is
// parenthesised and may hold spaces and parentheses, so the fields follow the LAST ")".
func parseStat(b []byte) (start uint64, state string, ok bool) {
	i := strings.LastIndexByte(string(b), ')')
	if i < 0 {
		return 0, "", false
	}
	f := strings.Fields(string(b[i+1:]))
	if len(f) < 20 {
		return 0, "", false
	}
	start, err := strconv.ParseUint(f[19], 10, 64)
	if err != nil {
		return 0, "", false
	}
	return start, f[0], true
}

// signalAlive is the existence probe: signal 0 is never delivered; EPERM means the process exists.
func signalAlive(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}
