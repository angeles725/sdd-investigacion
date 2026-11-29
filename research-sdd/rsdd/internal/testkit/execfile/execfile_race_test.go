package execfile_test

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/execfile"
)

// WriteFile is the drop-in for os.WriteFile of the tests that execute the file: a fork in progress (os/exec holds
// syscall.ForkLock for writing) must keep it from opening the file, or the child inherits the write descriptor.
func TestWriteFileWaitsForAForkInProgress(t *testing.T) {
	p := filepath.Join(t.TempDir(), "stub")
	syscall.ForkLock.Lock()
	done := make(chan error, 1)
	go func() { done <- execfile.WriteFile(p, []byte("#!/bin/sh\n"), 0o755) }()
	select {
	case <-done:
		syscall.ForkLock.Unlock()
		t.Fatal("WriteFile completed while a fork held syscall.ForkLock")
	case <-time.After(200 * time.Millisecond):
	}
	if _, err := os.Stat(p); err == nil {
		syscall.ForkLock.Unlock()
		t.Fatal("the file was created while a fork held syscall.ForkLock")
	}
	syscall.ForkLock.Unlock()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("WriteFile did not complete after the fork released syscall.ForkLock")
	}
}

func TestWriteFileKeepsTheOSWriteFileContract(t *testing.T) {
	p := filepath.Join(t.TempDir(), "stub")
	if err := execfile.WriteFile(p, []byte("one"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := execfile.WriteFile(p, []byte("2"), 0o640); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(p); err != nil || string(b) != "2" {
		t.Fatalf("content = %q, %v; want the file truncated and rewritten", b, err)
	}
	if err := execfile.WriteFile(filepath.Join(t.TempDir(), "no", "dir", "stub"), nil, 0o755); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing parent: err = %v, want ErrNotExist (WriteFile creates no directories)", err)
	}
}

// The reproduction of kit issue #2943: workers write a script and exec it while others fork in a loop. With a
// plain os.WriteFile about one round in ten fails with ETXTBSY (measured 122 of 1200 on a loaded host); under the
// fork lock none may.
func TestExecAfterWriteFileUnderConcurrentForks(t *testing.T) {
	dir := t.TempDir()
	stop := make(chan struct{})
	var forkers sync.WaitGroup
	for range 4 {
		forkers.Add(1)
		go func() {
			defer forkers.Done()
			for {
				select {
				case <-stop:
					return
				default:
					_ = exec.Command("/bin/true").Run()
				}
			}
		}()
	}
	defer func() { close(stop); forkers.Wait() }()
	var mu sync.Mutex
	var busy []string
	var writers sync.WaitGroup
	for w := range 4 {
		writers.Add(1)
		go func() {
			defer writers.Done()
			p := filepath.Join(dir, fmt.Sprintf("stub%d.sh", w))
			for n := range 75 {
				if err := execfile.WriteFile(p, fmt.Appendf(nil, "#!/bin/sh\nexit 0 # %d\n", n), 0o755); err != nil {
					t.Error(err)
					return
				}
				if err := exec.Command(p).Run(); err != nil {
					mu.Lock()
					busy = append(busy, fmt.Sprintf("worker %d round %d: %v (ETXTBSY: %v)", w, n, err, errors.Is(err, syscall.ETXTBSY)))
					mu.Unlock()
				}
			}
		}()
	}
	writers.Wait()
	if len(busy) > 0 {
		t.Fatalf("%d of 300 rounds failed to exec the file just written, first: %s", len(busy), busy[0])
	}
}
