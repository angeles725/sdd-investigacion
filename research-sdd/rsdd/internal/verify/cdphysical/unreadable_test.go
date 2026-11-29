package cdphysical

import (
	"os"
	"testing"
)

// newlineNameCases: find prints a path holding a newline as two lines, and the script's `read` loop takes each for a
// file: both are counted as scanned, and neither can be opened.
func newlineNameCases() []runCase {
	return []runCase{
		{name: "a file name with a newline", files: map[string]string{"box/a\nb.sh": lines(bad), "box/c.sh": lines(pad)}, args: []string{"{D}/box"}},
		{name: "a directory name with a newline", files: map[string]string{"bo\nx/a.sh": lines(bad)}, args: []string{"{D}/bo\nx"}},
		{name: "a file name with two newlines in a row", files: map[string]string{"box/a\n\nb.sh": lines(bad)}, args: []string{"{D}/box"}},
	}
}

// unreadableCase is a corpus where each path of locked (relative to the corpus) is made mode 000 after it is built;
// unreadable is how many files of the list cannot be opened.
type unreadableCase struct {
	runCase
	locked     []string
	unreadable int
}

func unreadableCases() []unreadableCase {
	f := map[string]string{"box/a.sh": lines(bad), "box/b.sh": lines(bad), "box/c.sh": lines(bad)}
	return []unreadableCase{
		{runCase{name: "the first file is unreadable", files: f, args: []string{"{D}/box"}}, []string{"box/a.sh"}, 1},
		{runCase{name: "a middle file is unreadable", files: f, args: []string{"{D}/box"}}, []string{"box/b.sh"}, 1},
		{runCase{name: "the last file is unreadable", files: f, args: []string{"{D}/box"}}, []string{"box/c.sh"}, 1},
		{runCase{name: "the only file is unreadable", files: map[string]string{"box/a.sh": lines(bad)}, args: []string{"{D}/box"}}, []string{"box/a.sh"}, 1},
		{runCase{name: "every file is unreadable", files: f, args: []string{"{D}/box"}}, []string{"box/a.sh", "box/b.sh", "box/c.sh"}, 3},
		{runCase{name: "an unreadable subdirectory is skipped", files: map[string]string{"box/a.sh": lines(bad), "box/sub/b.sh": lines(bad)}, args: []string{"{D}/box"}}, []string{"box/sub"}, 0},
		{runCase{name: "an unreadable scan directory is empty-input", files: map[string]string{"box/a.sh": lines(bad)}, args: []string{"{D}/box"}}, []string{"box"}, 0},
		{runCase{name: "an unreadable scan directory beside a readable one", files: map[string]string{"box/a.sh": lines(bad), "ok/b.sh": lines(bad)}, args: []string{"{D}/box", "{D}/ok"}}, []string{"box"}, 0},
	}
}

// lock makes p unreadable and restores its mode when the test ends, so the temporary directory can be removed.
func lock(t *testing.T, p string) {
	t.Helper()
	fi, err := os.Stat(p)
	must(t, err)
	must(t, os.Chmod(p, 0))
	t.Cleanup(func() { _ = os.Chmod(p, fi.Mode().Perm()|0o700) })
}
