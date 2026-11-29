package gitwalk

import (
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/kitmaint"
)

// Env is what a walk takes from the process: the lock that keeps two walks off one worktree, the INT/TERM source and
// the exit the signal handler ends the process with. Tests replace all three.
type Env interface {
	// Lock takes an exclusive, non-blocking lock on path (created when absent). held is false when another walk has
	// it; err is a file that cannot be opened. release is valid only when held.
	Lock(path string) (release func(), held bool, err error)
	// Signals delivers SIGINT and SIGTERM until stop is called.
	Signals() (ch <-chan os.Signal, stop func())
	// Exit ends the process (os.Exit) once the handler has restored HEAD.
	Exit(code int)
}

// OS is the real Env: flock(2), os/signal and os.Exit.
type OS struct{}

// Lock is Env.Lock.
func (OS) Lock(path string) (func(), bool, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, false, err
	}
	if !kitmaint.Flock(f, 0, time.Sleep) {
		_ = f.Close()
		return nil, false, nil
	}
	return func() { _ = f.Close() }, true, nil // closing the file drops the flock
}

// Signals is Env.Signals.
func (OS) Signals() (<-chan os.Signal, func()) {
	ch := make(chan os.Signal, 2)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	return ch, func() { signal.Stop(ch) }
}

// Exit is Env.Exit.
func (OS) Exit(code int) { os.Exit(code) }
