package tool

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

// The filesystem work the script left to mkdir, mktemp, mv and rm, done in process. Their error texts are rsdd's
// own (the coreutils quote with the locale's quote characters); the effects and the statuses are theirs.

// isFile is `[ -f path ]`: a regular file, symlinks followed.
func (t *tool) isFile(p string) bool {
	fi, err := os.Stat(t.abs(p))
	return p != "" && err == nil && fi.Mode().IsRegular()
}

// exists is `[ -e path ]`.
func (t *tool) exists(p string) bool {
	_, err := os.Stat(t.abs(p))
	return p != "" && err == nil
}

// mkdirP is `mkdir -p path`: false (after a message) when the directory cannot be made.
func (t *tool) mkdirP(p string) bool {
	if err := os.MkdirAll(t.abs(p), 0o777); err != nil {
		fmt.Fprintf(t.s.Err, "mkdir: cannot create directory '%s': %s\n", p, errnoText(err))
		return false
	}
	return true
}

// mktemp is `TMP="$(mktemp)"`: a new 0600 file named tmp.* in $TMPDIR (else /tmp). The script never checked the
// status, so a failure prints the message and leaves TMP empty, which the next steps then trip over.
func (t *tool) mktemp() string {
	dir := t.env.get("TMPDIR")
	if dir == "" {
		dir = "/tmp"
	}
	f, err := os.CreateTemp(t.abs(dir), "tmp.")
	if err != nil {
		fmt.Fprintf(t.s.Err, "mktemp: failed to create file via template '%s/tmp.XXXXXXXXXX': %s\n", dir, errnoText(err))
		return ""
	}
	_ = f.Close()
	return dir + "/" + filepath.Base(f.Name())
}

// removeF is `rm -f path`.
func (t *tool) removeF(p string) {
	if p != "" {
		_ = os.Remove(t.abs(p))
	}
}

// mv is `mv src dst`: into dst when it is a directory, replacing a file, copying across devices. False (after a
// message) when the move fails.
func (t *tool) mv(src, dst string) bool {
	from, to := t.abs(src), t.abs(dst)
	if fi, err := os.Stat(to); err == nil && fi.IsDir() {
		to = filepath.Join(to, filepath.Base(from))
	}
	err := os.Rename(from, to)
	if errors.Is(err, syscall.EXDEV) {
		err = copyThenRemove(from, to)
	}
	if err != nil {
		fmt.Fprintf(t.s.Err, "mv: cannot move '%s' to '%s': %s\n", src, dst, errnoText(err))
		return false
	}
	return true
}

// copyThenRemove is what mv does when rename(2) crosses a filesystem: the destination is REPLACED (as rename replaces
// it), so it ends with the source's content and mode, and the source goes.
func copyThenRemove(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	fi, err := in.Stat()
	if err != nil {
		return err
	}
	if err := os.Remove(to); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	out, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, fi.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	if err := out.Chmod(fi.Mode().Perm()); err != nil { // the umask must not narrow what rename would have kept
		_ = out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Remove(from)
}
