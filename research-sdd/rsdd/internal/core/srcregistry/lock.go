package srcregistry

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/kitmaint"
)

// ErrBusy is the typed busy state: another writer held the lock of the registry for the whole wait, so nothing was
// read and nothing was written. Test it with errors.Is.
var ErrBusy = errors.New("SOURCES.md is locked by another writer")

// LockWait is how many seconds Append and Retarget wait for the lock. A writer holds it for one read and one
// atomic replace of a text file, so a wait this long means a stuck writer, not a busy one.
const LockWait = 30

// AppendWait is Append with an explicit bound (seconds) on the wait for the lock.
func AppendWait(sdir, row string, seconds int) error {
	return locked(sdir, seconds, func() error { return appendRow(sdir, row) })
}

// RetargetWait is Retarget with an explicit bound (seconds) on the wait for the lock.
func RetargetWait(sdir, oldFile, newFile, sha string, seconds int) (others int, err error) {
	err = locked(sdir, seconds, func() (e error) {
		others, e = retarget(sdir, oldFile, newFile, sha)
		return e
	})
	return others, err
}

// locked runs fn holding an exclusive flock on the sources directory itself. The lock is on the directory, not on
// SOURCES.md, because the atomic replace swaps the file's inode under any lock held on it, and not on a lock file,
// because a file of its own would sit in sources/ for verify-sources to find. Writers of one target serialise here;
// readers (Has) need no lock: they see the old document or the new one, never a half-written one. The lock goes
// with the descriptor, so a crashed writer releases it. A lock that cannot be asked for (a filesystem without
// locks) is an error, never a silent unlocked write.
func locked(sdir string, seconds int, fn func() error) error {
	d, err := os.Open(sdir)
	if err != nil {
		return err
	}
	defer d.Close()
	switch err := kitmaint.FlockWait(d, seconds, time.Sleep); {
	case errors.Is(err, kitmaint.ErrLockHeld):
		return fmt.Errorf("%w (waited %d s): %s", ErrBusy, seconds, sdir)
	case err != nil:
		return fmt.Errorf("cannot lock %s: %w", sdir, err)
	}
	return fn()
}
