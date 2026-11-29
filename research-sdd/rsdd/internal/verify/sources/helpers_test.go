package sources

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
)

// observed is what a caller sees of one run: both streams and the exit code.
type observed struct {
	stdout, stderr string
	code           int
}

func stdio(out, errw io.Writer) cli.Stdio {
	return cli.Stdio{
		In: strings.NewReader(""), Out: out, Err: errw,
		Env:     func(string) string { return "" },
		Environ: func() []string { return nil },
		Clock:   time.Now,
		Cwd:     "/",
	}
}

// runGo runs the command in process.
func runGo(args ...string) observed {
	var out, errb bytes.Buffer
	code := Run(args, stdio(&out, &errb))
	return observed{out.String(), errb.String(), code}
}

// fixture is one corpus: files (a name ending in "/" is a directory), symlinks (path -> target text) and modes
// applied after everything exists (every mode is restored before the temporary directory is removed). The target
// handed to the command is <tmp>/c, so the report's basename is always "c".
type fixture struct {
	files map[string]string
	links map[string]string
	modes map[string]os.FileMode
}

func (f fixture) build(t *testing.T) string {
	t.Helper()
	parent := t.TempDir()
	dir := filepath.Join(parent, "c")
	must(t, os.Mkdir(dir, 0o755))
	must(t, os.Symlink("c", filepath.Join(parent, "ln"))) // {L}: a symlink to the target
	for name, body := range f.files {
		p := filepath.Join(dir, name)
		if strings.HasSuffix(name, "/") {
			must(t, os.MkdirAll(p, 0o755))
			continue
		}
		must(t, os.MkdirAll(filepath.Dir(p), 0o755))
		must(t, os.WriteFile(p, []byte(body), 0o644))
	}
	for name, to := range f.links {
		p := filepath.Join(dir, name)
		must(t, os.MkdirAll(filepath.Dir(p), 0o755))
		must(t, os.Symlink(to, p))
	}
	for name, m := range f.modes {
		p := filepath.Join(dir, name)
		must(t, os.Chmod(p, m))
		t.Cleanup(func() {
			if st, err := os.Stat(p); err == nil && st.IsDir() {
				_ = os.Chmod(p, 0o755)
			} else {
				_ = os.Chmod(p, 0o644)
			}
		})
	}
	return dir
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// shaOf is the hex sha256 of s.
func shaOf(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

const regHead = "# External sources preserved\n\n| File | Type | Origin (URL) | Date (UTC) | sha256 | Citing blocks |\n|---|---|---|---|---|---|\n"

// reg is a SOURCES.md: the template header and the given rows, one per line.
func reg(rows ...string) string {
	var b strings.Builder
	b.WriteString(regHead)
	for _, r := range rows {
		b.WriteString(r + "\n")
	}
	return b.String()
}

// row is a registry row.
func row(file, sha, blocks string) string {
	return "| " + file + " | doc | http://x | 2026-01-01 | " + sha + " | " + blocks + " |"
}

// block is a block file: a title, an optional legend with its fence, and the lines of the body.
func block(n string, body ...string) string {
	return "# Block " + n + "\n" + strings.Join(body, "\n") + "\n"
}

// legend is the blockquote header every block opens with, closed by the `---` fence.
const legend = "> `[CERT-a]` = asserted by a source; `[CERT-doc]` = from a preserved doc; `[CERT-web]` = web.\n\n---\n\n"

// keysOf are the keys of a string map, sorted.
func keysOf(m map[string]string) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// The digests of EMPTY input (sha256, sha1, md5): what a hasher prints for a file that was missing or empty.
const (
	emptySHA256 = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	emptySHA1   = "da39a3ee5e6b4b0d3255bfef95601890afd80709"
	emptyMD5    = "d41d8cd98f00b204e9800998ecf8427e"
)

// toUpper upper-cases the hex letters of s.
func toUpper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'f' {
			b[i] = c - 32
		}
	}
	return string(b)
}
