package parity

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/observed"
)

// rootTag stands for the box directory in every recorded output, so recordings do not depend on the temp dir.
const rootTag = "$R"

// dcase is one differential case: a box (files under a fresh temp dir), the arguments, and what is declared about it.
type dcase struct {
	name  string
	files map[string]string               // relative path -> content; a name ending in "/" is a directory
	setup func(t *testing.T, root string) // symlinks, modes, fifos
	args  []string                        // "{R}" is the box directory
	rel   bool                            // run with the box as the working directory; args are used as written
	utf8  bool                            // declared: the legacy script answers differently under a UTF-8 locale
	root  bool                            // the case needs a user that is not root (it relies on a file mode)
}

// stdio is a quiet Stdio writing to the given sinks.
func stdio(out, errw io.Writer) cli.Stdio {
	return cli.Stdio{
		In: strings.NewReader(""), Out: out, Err: errw,
		Env:     func(string) string { return "" },
		Environ: func() []string { return nil },
		Clock:   time.Now,
		Cwd:     "/",
	}
}

// runGo runs the command in-process.
func runGo(args ...string) observed.Run {
	var out, errb bytes.Buffer
	code := Run(args, stdio(&out, &errb))
	return observed.New(out.String(), errb.String(), code)
}

// mkBox writes the case's files under a fresh temp dir and returns it.
func mkBox(t *testing.T, c dcase) string {
	t.Helper()
	root := t.TempDir()
	for name, body := range c.files {
		p := filepath.Join(root, name)
		if strings.HasSuffix(name, "/") {
			if err := os.MkdirAll(p, 0o755); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if c.setup != nil {
		c.setup(t, root)
	}
	return root
}

// argv is the case's arguments with the box directory filled in.
func (c dcase) argv(root string) []string {
	out := make([]string, len(c.args))
	for i, a := range c.args {
		out[i] = strings.ReplaceAll(a, "{R}", root)
	}
	return out
}

// tagged replaces the box directory by rootTag in both streams.
func tagged(r observed.Run, root string) observed.Run {
	return observed.New(strings.ReplaceAll(r.Stdout, root, rootTag), strings.ReplaceAll(r.Stderr, root, rootTag), r.RC)
}

// goRun runs the Go command on the case. A relative case changes into the box, so it must not be parallel.
// skipRoot skips a case that relies on a file mode when the user can read everything. It is a skip with a reason, never
// a pass: the recordings were made as an ordinary user.
func (c dcase) skipRoot(t *testing.T) {
	t.Helper()
	if c.root && os.Geteuid() == 0 {
		t.Skipf("%s relies on a file mode and this user is root; NOT checked in this run", c.name)
	}
}

func (c dcase) goRun(t *testing.T, root string) observed.Run {
	t.Helper()
	if c.rel {
		t.Chdir(root)
	}
	return tagged(runGo(c.argv(root)...), root)
}

// seq reports whether the case must run sequentially (it changes the working directory).
func (c dcase) seq() bool { return c.rel }

// allCases is every differential case, in one list so the replay and the legacy run see the same set.
func allCases() []dcase {
	var all []dcase
	for _, f := range [](func() []dcase){argCases, hexCases, blockCases, fsCases, nameCases, relCases} {
		all = append(all, f()...)
	}
	return all
}
