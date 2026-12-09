package fetchdoc

import (
	"errors"
	"io/fs"
	"os"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/sources/place"
)

// dropInstalled is the undo of an install whose row could not be written: dest is the file this run installed, sha
// the hash taken before the install. The file goes only while it still holds exactly those bytes (path and content
// hash), so a file another run put there is never removed. Whatever cannot be undone is said with the exact command
// that finishes the job, because a file in sources/ with no row is what verify-sources reports as unregistered and
// what the next run refuses with exit 4.
func (x *exe) dropInstalled(dest, sha string) {
	rm := "rm -- " + place.ShellQuote(dest)
	got, err := x.hasher()(dest)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		x.printf("fetch-doc: %s is already gone; nothing is installed\n", dest)
	case err != nil || got != sha:
		x.printf("fetch-doc: ERROR: %s is installed but not registered, and its bytes are not the ones this run installed, so it was left in place; inspect it, then drop it with: %s\n", dest, rm)
	default:
		if rerr := x.remove(dest); rerr != nil {
			x.printf("fetch-doc: ERROR: %s is installed but not registered and could not be removed: %v; repair: %s\n", dest, rerr, rm)
			return
		}
		x.printf("fetch-doc: %s was removed again because it could not be registered; nothing is installed\n", dest)
	}
}

func (x *exe) remove(path string) error {
	if x.d.Remove != nil {
		return x.d.Remove(path)
	}
	return os.Remove(path)
}
