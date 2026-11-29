package srcregistry

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/fsx"
)

// SourcesFile is the registry's file name inside a sources directory.
const SourcesFile = "SOURCES.md"

// defaultMode is the mode of a SOURCES.md this package creates (the umask-free default of a text file).
const defaultMode os.FileMode = 0o644

// SHA256Hex is the bare 64-hex sha256 of b.
func SHA256Hex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// Identity is the identity of the document at path: its resolved path, size and "sha256:<hex>" (fsx.Identity
// with no size cap). A symlink, a non-regular file or a file that changed while it was read is an error.
func Identity(path string) (fsx.Ident, error) { return fsx.Identity(path, fsx.NoLimit) }

// FileSHA256 is the bare 64-hex sha256 of the regular file at path, the form the sha256 cell stores.
// It streams the file through crypto/sha256, so it works on every OS (Identity needs a platform file identity that
// is unavailable off Linux); a symlink or a non-regular file is an error, as in Identity.
func FileSHA256(path string) (string, error) {
	fi, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !fi.Mode().IsRegular() {
		return "", fmt.Errorf("%s is not a regular file", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Append registers row in SOURCES.md of sdir: it creates the document with Header when absent, inserts row at the
// end of the first table (InsertRow) and replaces the file atomically, keeping an existing file's mode. The whole
// read-modify-write runs under the registry lock (see locked): a writer that waits longer than LockWait fails with ErrBusy.
func Append(sdir, row string) error { return AppendWait(sdir, row, LockWait) }

func appendRow(sdir, row string) error {
	md, mode, err := read(filepath.Join(sdir, SourcesFile))
	if err != nil {
		return err
	}
	if md == nil {
		md = []byte(Header)
	}
	return fsx.WriteAtomicMode(filepath.Join(sdir, SourcesFile), InsertRow(md, row), mode)
}

// Retarget is RetargetFile on SOURCES.md of sdir, under the same lock as Append; a missing document is not an error
// (others is 0).
func Retarget(sdir, oldFile, newFile, sha string) (others int, err error) {
	return RetargetWait(sdir, oldFile, newFile, sha, LockWait)
}

func retarget(sdir, oldFile, newFile, sha string) (others int, err error) {
	path := filepath.Join(sdir, SourcesFile)
	md, mode, err := read(path)
	if err != nil || md == nil {
		return 0, err
	}
	out, others := RetargetFile(md, oldFile, newFile, sha)
	return others, fsx.WriteAtomicMode(path, out, mode)
}

// Has is HasRow on SOURCES.md of sdir; a missing document has no row.
func Has(sdir, file, sha string) (bool, error) {
	md, _, err := read(filepath.Join(sdir, SourcesFile))
	if err != nil || md == nil {
		return false, err
	}
	return HasRow(md, file, sha), nil
}

// read returns the document and its mode; a missing file is (nil, default, nil), never an empty document.
func read(path string) ([]byte, os.FileMode, error) {
	md, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, defaultMode, nil
	}
	if err != nil {
		return nil, 0, err
	}
	mode := defaultMode
	if fi, err := os.Stat(path); err == nil {
		mode = fi.Mode().Perm()
	}
	return md, mode, nil
}
