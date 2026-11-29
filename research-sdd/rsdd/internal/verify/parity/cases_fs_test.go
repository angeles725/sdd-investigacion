//go:build unix

package parity

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// chmod sets a mode for the case and puts it back so the temp dir can be removed.
func chmod(t *testing.T, p string, mode os.FileMode) {
	t.Helper()
	if err := os.Chmod(p, mode); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(p, 0o755) })
}

func link(t *testing.T, target, name string) {
	t.Helper()
	if err := os.Symlink(target, name); err != nil {
		t.Fatal(err)
	}
}

// unreadable marks a case that sets a mode the owner cannot read through.
func unreadable(c dcase) dcase { c.root = true; return c }

func fifo(t *testing.T, p string) {
	t.Helper()
	if err := syscall.Mkfifo(p, 0o644); err != nil {
		t.Fatal(err)
	}
}

// fsCases: symlinks, FIFOs and modes - what the filesystem makes of the two arguments and of the files under them.
// The box is a deliverable and corpus/proj-block1.md.
func fsCases() []dcase {
	fx := func(name string, setup func(t *testing.T, r string), args ...string) dcase {
		c := mk(name, corpus("#111111 #222222\n", map[string]string{"proj-block1.md": "#111111\n"}), args...)
		c.setup = setup
		return c
	}
	std := []string{dArg, cArg}
	blk := func(r, n string) string { return filepath.Join(r, "corpus", n) }
	return []dcase{
		fx("fs/dir-symlink-to-file-excluded", func(t *testing.T, r string) { link(t, blk(r, "proj-block1.md"), blk(r, "proj-block2.md")) }, std...),
		fx("fs/dir-only-symlinks", func(t *testing.T, r string) {
			if err := os.Remove(blk(r, "proj-block1.md")); err != nil {
				t.Fatal(err)
			}
			link(t, filepath.Join(r, "tokens.css"), blk(r, "proj-block1.md"))
		}, std...),
		fx("fs/block-arg-symlink-to-dir", func(t *testing.T, r string) { link(t, filepath.Join(r, "corpus"), filepath.Join(r, "lnk")) }, dArg, "{R}/lnk"),
		fx("fs/block-arg-symlink-to-dir-slash", func(t *testing.T, r string) { link(t, filepath.Join(r, "corpus"), filepath.Join(r, "lnk")) }, dArg, "{R}/lnk/"),
		fx("fs/block-arg-symlink-to-file", func(t *testing.T, r string) { link(t, blk(r, "proj-block1.md"), filepath.Join(r, "lnk.md")) }, dArg, "{R}/lnk.md"),
		fx("fs/block-arg-broken-symlink", func(t *testing.T, r string) { link(t, filepath.Join(r, "gone"), filepath.Join(r, "lnk")) }, dArg, "{R}/lnk"),
		fx("fs/deliverable-symlink", func(t *testing.T, r string) { link(t, filepath.Join(r, "tokens.css"), filepath.Join(r, "lnk.css")) }, "{R}/lnk.css", cArg),
		fx("fs/deliverable-broken-symlink", func(t *testing.T, r string) { link(t, filepath.Join(r, "gone"), filepath.Join(r, "lnk.css")) }, "{R}/lnk.css", cArg),
		fx("fs/block-arg-fifo", func(t *testing.T, r string) { fifo(t, filepath.Join(r, "fifo")) }, dArg, "{R}/fifo"),
		fx("fs/deliverable-fifo", func(t *testing.T, r string) { fifo(t, filepath.Join(r, "fifo")) }, "{R}/fifo", cArg),
		unreadable(fx("fs/block-file-unreadable", func(t *testing.T, r string) { chmod(t, blk(r, "proj-block1.md"), 0) }, std...)),
		unreadable(fx("fs/block-file-unreadable-of-two", func(t *testing.T, r string) {
			if err := os.WriteFile(blk(r, "proj-block2.md"), []byte("#222222\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			chmod(t, blk(r, "proj-block1.md"), 0)
		}, std...)),
		unreadable(fx("fs/deliverable-unreadable", func(t *testing.T, r string) { chmod(t, filepath.Join(r, "tokens.css"), 0) }, std...)),
		unreadable(fx("fs/dir-unreadable", func(t *testing.T, r string) { chmod(t, filepath.Join(r, "corpus"), 0) }, std...)),
		unreadable(fx("fs/dir-list-only", func(t *testing.T, r string) { chmod(t, filepath.Join(r, "corpus"), 0o444) }, std...)),
		unreadable(fx("fs/dir-search-only", func(t *testing.T, r string) { chmod(t, filepath.Join(r, "corpus"), 0o111) }, std...)),
	}
}
