//go:build unix

package kitmaint

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFlockWaitSaysWhyItGaveUp(t *testing.T) {
	p := filepath.Join(scratch(t), "lock")
	a, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := os.OpenFile(p, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	sleeps := 0
	count := func(time.Duration) { sleeps++ }
	if err := FlockWait(a, 0, count); err != nil || sleeps != 0 {
		t.Fatalf("a free lock is taken at once: %v (sleeps=%d)", err, sleeps)
	}
	if err := FlockWait(b, 0, count); !errors.Is(err, ErrLockHeld) || sleeps != 0 {
		t.Errorf("a held lock with no wait is ErrLockHeld after one try: %v (sleeps=%d)", err, sleeps)
	}
	if err := FlockWait(b, 1, count); !errors.Is(err, ErrLockHeld) || sleeps != 20 {
		t.Errorf("a lock held for the whole wait is ErrLockHeld after 20 polls: %v (sleeps=%d)", err, sleeps)
	}
	if err := FlockWait(os.NewFile(^uintptr(0), "bad"), 0, count); err == nil || errors.Is(err, ErrLockHeld) {
		t.Errorf("a descriptor that cannot be locked is a system error, not a held lock: %v", err)
	}
	released := false
	if err := FlockWait(b, 5, func(time.Duration) {
		if !released {
			released = true
			a.Close()
		}
	}); err != nil {
		t.Errorf("a lock freed during the wait is taken: %v", err)
	}
}
