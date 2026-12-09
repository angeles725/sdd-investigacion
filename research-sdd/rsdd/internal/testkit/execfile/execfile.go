// Package execfile writes the fake executables of tests.
//
// A test that writes an executable while parallel tests fork child processes can fail to run it with ETXTBSY
// (golang/go#22315): a fork that happens while the new file is still open for writing hands a copy of that
// descriptor to the child until the child execs, and Linux refuses to exec a file that is open for writing.
// os/exec forks while holding syscall.ForkLock for writing, so Write holds it for reading from open to close:
// no fork can start while the descriptor is open, and no child can carry it.
//
// Renaming a temporary file into place does NOT avoid the race: the rename moves the inode, so a child that
// inherited the descriptor still has the final path open for writing (measured: 47 ETXTBSY in 1200 write+exec
// rounds with a rename, 122 with a plain write, 0 under the fork lock).
package execfile

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// Write creates (or replaces) path with body, mode 0755 whatever the umask, creating its parent directories. Any
// failure fails the test.
func Write(tb testing.TB, path, body string) {
	tb.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		tb.Fatal(err)
	}
	if err := write(path, body); err != nil {
		tb.Fatal(err)
	}
}

func write(path, body string) error {
	if err := WriteFile(path, []byte(body), 0o755); err != nil {
		return err
	}
	return os.Chmod(path, 0o755)
}

// WriteFile is os.WriteFile for a file a test will execute (or copy into a tree it executes from): the open, the
// write and the close all happen while syscall.ForkLock is held for reading, so a parallel test's fork neither
// starts in that window nor can have inherited the descriptor. It does not create parent directories and, like
// os.WriteFile, applies the umask to perm.
func WriteFile(path string, data []byte, perm os.FileMode) error {
	syscall.ForkLock.RLock()
	defer syscall.ForkLock.RUnlock()
	return os.WriteFile(path, data, perm)
}
