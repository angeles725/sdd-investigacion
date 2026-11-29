package gitwalk

import (
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestOSLockExcludesASecondWalk(t *testing.T) {
	path := filepath.Join(t.TempDir(), LockName)
	release, held, err := OS{}.Lock(path)
	if err != nil || !held || release == nil {
		t.Fatalf("first lock: held=%v err=%v", held, err)
	}
	if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("the lock file is created 0600: %v %v", fi, err)
	}
	if r2, held2, err2 := (OS{}).Lock(path); held2 || err2 != nil || r2 != nil {
		t.Fatalf("a second walk got the lock: held=%v err=%v", held2, err2)
	}
	release()
	r3, held3, err3 := OS{}.Lock(path)
	if !held3 || err3 != nil {
		t.Fatalf("the lock is free after the release: held=%v err=%v", held3, err3)
	}
	r3()
}

func TestOSLockReportsAFileThatCannotBeOpened(t *testing.T) {
	release, held, err := OS{}.Lock(filepath.Join(t.TempDir(), "no-such-dir", LockName))
	if err == nil || held || release != nil {
		t.Fatalf("held=%v err=%v", held, err)
	}
}

func TestOSSignalsDeliversIntAndTermUntilStopped(t *testing.T) {
	// a subscription of its own keeps the test process alive whatever Signals does
	guard := make(chan os.Signal, 4)
	signal.Notify(guard, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(guard)
	ch, stop := OS{}.Signals()
	defer stop()
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
		if err := syscall.Kill(os.Getpid(), sig); err != nil {
			t.Fatal(err)
		}
		select {
		case got := <-ch:
			if got != sig {
				t.Errorf("got %v, want %v", got, sig)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("%v was not delivered", sig)
		}
	}
}
