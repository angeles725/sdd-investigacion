package parity

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The declared divergences from verify-parity.sh (tool-registry.d/verify-parity.md lists them). Each test states what the
// frozen script printed, so the difference is a recorded fact and not a guess.

// D1: an argument that starts with "-" is a path like any other. The script passed it unquoted-by-`--` to basename and
// find, so a deliverable named -x printed `basename: invalid option -- 'x'` on stderr and an empty name in the header
// (`== verify-parity:  vs b-block1.md ==`), a deliverable named --help printed basename's help text in the header, and a
// block directory named -d was read by find as its depth option (it listed the working directory instead).
func TestLeadingDashNamesArePaths(t *testing.T) {
	box := t.TempDir()
	for name, body := range map[string]string{"-x": "#111111\n", "--help": "#111111\n", "b-block1.md": "#111111\n", "-d/p-block1.md": "#111111\n"} {
		p := filepath.Join(box, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(box)
	for _, c := range []struct {
		args   []string
		header string
	}{
		{[]string{"-x", "b-block1.md"}, "== verify-parity: -x vs b-block1.md ==\n"},
		{[]string{"--help", "b-block1.md"}, "== verify-parity: --help vs b-block1.md ==\n"},
		{[]string{"-x", "-d"}, "== verify-parity: -x vs -d ==\n"},
	} {
		r := runGo(c.args...)
		if r.RC != 0 || r.Stderr != "" || !strings.HasPrefix(r.Stdout, c.header) || !strings.Contains(r.Stdout, "across 1 block file(s))") {
			t.Errorf("%q: rc=%d stderr=%q stdout=%q", c.args, r.RC, r.Stderr, r.Stdout)
		}
	}
}

// D2: a file holding a NUL byte is binary and yields no token, wherever the NUL is. grep reads 96 KiB buffers and, for a
// NUL in a later buffer, still printed the matches of the earlier ones (a 150 KB file with `#abc` first and a NUL at byte
// 150000 gave `#abc`); the Go command answers the same for every file, which is what the script did for any file under
// one buffer.
func TestNulAnywhereIsBinary(t *testing.T) {
	t.Parallel()
	src := append([]byte("#abc\n"), []byte(strings.Repeat(strings.Repeat("x", 80)+"\n", 2000))...)
	src = append(src, []byte("#def\x00\n")...)
	set := map[string]struct{}{}
	tokens(src, set)
	if len(set) != 0 {
		t.Errorf("a file with a NUL after 160 KB yielded %q, want no token", sorted(set))
	}
}
