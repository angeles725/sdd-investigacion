package cdphysical

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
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

func stdio(out, errw io.Writer, cwd string, env map[string]string) cli.Stdio {
	return cli.Stdio{
		In: strings.NewReader(""), Out: out, Err: errw,
		Env:     func(k string) string { return env[k] },
		Environ: func() []string { return nil },
		Clock:   time.Now,
		Cwd:     cwd,
	}
}

// runGo runs the command in-process in cwd.
func runGo(cwd string, args ...string) observed {
	return runGoEnv(cwd, nil, args...)
}

func runGoEnv(cwd string, env map[string]string, args ...string) observed {
	var out, errb bytes.Buffer
	code := Run(args, stdio(&out, &errb, cwd, env))
	return observed{out.String(), errb.String(), code}
}

// runCase is one command run on a corpus: files (relative path -> content; a name ending in "/" is a directory),
// symlinks (path -> target), the arguments ({D} stands for the corpus directory) and, for the default scope, kit:
// the corpus holds a kit at kitRoot (default "kit": kitRoot/toolbelt, kitRoot/install) and the command runs with no
// directory argument, either as the shim does (Go: --toolbelt <dir>) or as the script did (bash: the script copied
// into kitRoot/toolbelt). kitVia names a symlink to kitRoot/toolbelt through which the run is made.
type runCase struct {
	name    string
	files   map[string]string
	links   map[string]string
	args    []string
	kit     bool
	kitRoot string
	kitVia  string
}

// toolbelt is the directory, relative to the corpus, the case runs the kit from.
func (c runCase) toolbelt() string {
	if c.kitVia != "" {
		return c.kitVia
	}
	if c.kitRoot != "" {
		return c.kitRoot + "/toolbelt"
	}
	return "kit/toolbelt"
}

func (c runCase) realToolbelt() string {
	if c.kitRoot != "" {
		return c.kitRoot + "/toolbelt"
	}
	return "kit/toolbelt"
}

func expand(s, dir string) string { return strings.ReplaceAll(s, "{D}", dir) }

// build writes the case's corpus under a fresh directory and returns it. A kit case always holds the frozen script at
// kit/toolbelt/verify-cd-physical.sh, so both implementations scan the same files.
func build(t *testing.T, c runCase) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	files := c.files
	if c.kit {
		files = map[string]string{c.realToolbelt() + "/verify-cd-physical.sh": frozenScript(t)}
		for k, v := range c.files {
			files[k] = v
		}
	}
	for name, body := range files {
		p := filepath.Join(dir, name)
		if strings.HasSuffix(name, "/") {
			must(t, os.MkdirAll(p, 0o755))
			continue
		}
		must(t, os.MkdirAll(filepath.Dir(p), 0o755))
		must(t, os.WriteFile(p, []byte(body), 0o644))
	}
	for name, target := range c.links {
		p := filepath.Join(dir, name)
		must(t, os.MkdirAll(filepath.Dir(p), 0o755))
		must(t, os.Symlink(expand(target, dir), p))
	}
	if c.kitVia != "" {
		must(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, c.kitVia)), 0o755))
		must(t, os.Symlink(filepath.Join(dir, c.realToolbelt()), filepath.Join(dir, c.kitVia)))
	}
	return dir
}

// goArgs are the arguments the Go command gets for the case.
func goArgs(c runCase, dir string) []string {
	if c.kit {
		return []string{"--toolbelt", filepath.Join(dir, c.toolbelt())}
	}
	a := make([]string, len(c.args))
	for i, x := range c.args {
		a[i] = expand(x, dir)
	}
	return a
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// fx is a fixture script of testdata/fixtures (stored as .sh.txt so the shell lints of the kit never read them).
func fx(name string) string {
	b, err := os.ReadFile(filepath.Join("testdata", "fixtures", name+".sh.txt"))
	if err != nil {
		panic("fixture " + name + ": " + err.Error())
	}
	return string(b)
}

func frozenScript(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "legacy", "verify-cd-physical.sh"))
	if err != nil {
		t.Fatalf("the frozen script is unreadable (an absent oracle proves nothing): %v", err)
	}
	return string(b)
}

// recordOracle runs the frozen script on a built case; the default build sets it (differential_test.go), the nodiff
// build has no bash to run and leaves it nil.
var recordOracle func(t *testing.T, c runCase, dir string) observed
