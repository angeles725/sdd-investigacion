package census

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/parity"
)

// This file is the shared test harness. It carries no build tag: gremlins builds with -tags nodiff, and the case
// tables, the Go runner and the golden replay need it. The tagged differential_test.go adds the live legacy run.
//
// A case lays a world out in a temp root: root/corpus is the target, anything else under root (a state file, a
// scratch directory) is reachable through @T@. The legacy script and the Go command read the SAME tree, which is
// fingerprinted before and after each run (propose-never-apply, CLAUDE.md section 8). The root is replaced by @T@
// in every recorded output.

// Locales a case can run under: the legacy script and the port both read LC_ALL.
const (
	locC    = "C"
	locUTF8 = "C.UTF-8"
)

type ccase struct {
	name string
	// files maps a path under root to its content; a key ending in "/" is an empty directory.
	files map[string]string
	// sparse maps a path under root to a file size (truncated, no data written).
	sparse map[string]int64
	// links maps a symlink path under root to its target text.
	links map[string]string
	// hardlinks maps a path under root to an existing path under root it is linked to.
	hardlinks map[string]string
	// fifos lists named pipes under root.
	fifos []string
	// modes maps a path under root to the mode applied AFTER the tree is laid out and the fingerprint is taken.
	modes map[string]os.FileMode
	// args replaces the argument list; @C@ is root/corpus and @T@ the temp root. nil is [@C@].
	args []string
	// cwd is the working directory, relative to root ("" is root).
	cwd string
	// env adds KEY=VALUE pairs to the run environment.
	env []string
	// locs restricts the locales; nil runs the case under both.
	locs []string
	// live marks a generated case: it runs in the live differential only, never in the golden replay.
	live bool
}

type result struct {
	RC     int    `json:"rc"`
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
}

// world is one laid-out case.
type world struct {
	t       *testing.T
	c       ccase
	root    string
	corpus  string
	scratch string // TMPDIR of the run, outside root
	orig    map[string]os.FileMode
}

func newWorld(t *testing.T, c ccase) *world {
	t.Helper()
	r, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	scratch, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	w := &world{t: t, c: c, root: r, corpus: filepath.Join(r, "corpus"), scratch: scratch, orig: map[string]os.FileMode{}}
	must(t, os.MkdirAll(w.corpus, 0o755))
	for _, p := range sortedKeys(c.files) {
		full := filepath.Join(r, p)
		if strings.HasSuffix(p, "/") {
			must(t, os.MkdirAll(full, 0o755))
			continue
		}
		must(t, os.MkdirAll(filepath.Dir(full), 0o755))
		must(t, os.WriteFile(full, []byte(c.files[p]), 0o644))
	}
	for _, p := range sortedKeys(c.sparse) {
		full := filepath.Join(r, p)
		must(t, os.MkdirAll(filepath.Dir(full), 0o755))
		must(t, os.WriteFile(full, nil, 0o644))
		must(t, os.Truncate(full, c.sparse[p]))
	}
	for _, p := range sortedKeys(c.links) {
		full := filepath.Join(r, p)
		must(t, os.MkdirAll(filepath.Dir(full), 0o755))
		must(t, os.Symlink(c.links[p], full))
	}
	for _, p := range sortedKeys(c.hardlinks) {
		must(t, os.Link(filepath.Join(r, c.hardlinks[p]), filepath.Join(r, p)))
	}
	for _, p := range c.fifos {
		full := filepath.Join(r, p)
		must(t, os.MkdirAll(filepath.Dir(full), 0o755))
		must(t, mkfifo(full))
	}
	for _, p := range sortedKeys(c.modes) {
		st, err := os.Stat(filepath.Join(r, p))
		must(t, err)
		w.orig[p] = st.Mode().Perm()
	}
	// Modes are restored before the temp dir is removed (cleanups run last-in first-out).
	t.Cleanup(func() { w.chmodAll(true) })
	return w
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// chmodAll applies the case modes (or restores 0755 on every path of the tree that has one).
func (w *world) chmodAll(restore bool) {
	keys := sortedKeys(w.c.modes)
	if !restore { // parents last: a child path must stay reachable while its mode is set
		sort.Sort(sort.Reverse(sort.StringSlice(keys)))
	}
	for _, p := range keys {
		mode := w.c.modes[p]
		if restore {
			mode = w.orig[p]
		}
		_ = os.Chmod(filepath.Join(w.root, p), mode)
	}
}

func (w *world) resolve(args []string) []string {
	if args == nil {
		return []string{w.corpus}
	}
	out := make([]string, len(args))
	for i, a := range args {
		out[i] = strings.NewReplacer("@C@", w.corpus, "@T@", w.root).Replace(a)
	}
	return out
}

func (w *world) env(loc string) []string {
	env := []string{"PATH=" + os.Getenv("PATH"), "LC_ALL=" + loc, "HOME=" + w.root, "TMPDIR=" + w.scratch}
	return append(env, w.c.env...)
}

func (w *world) dir() string { return filepath.Join(w.root, w.c.cwd) }

// norm hides the temp root in a recorded output.
func (w *world) norm(s string) string { return strings.ReplaceAll(s, w.root, "@T@") }

// runGo runs the command the way the shim does.
func (w *world) runGo(loc string, args []string) result {
	var so, se bytes.Buffer
	env := w.env(loc)
	get := func(k string) string {
		v := ""
		for _, kv := range env {
			if s, ok := strings.CutPrefix(kv, k+"="); ok {
				v = s
			}
		}
		return v
	}
	s := cli.Stdio{In: strings.NewReader(""), Out: &so, Err: &se, Env: get, Environ: func() []string { return env }, Cwd: w.dir()}
	rc := Run(args, s)
	return result{RC: rc, Stdout: so.String(), Stderr: se.String()}
}

// lock applies the modes; the returned func restores them.
func (w *world) lock() func() {
	if len(w.c.modes) == 0 {
		return func() {}
	}
	if os.Geteuid() == 0 {
		w.t.Skip("the case needs a non-root user: chmod does not deny traversal to root, so the fixture cannot produce the locked directory")
	}
	w.chmodAll(false)
	return func() { w.chmodAll(true) }
}

// guarded runs f over the world with modes applied and checks the tree was left as found.
func (w *world) guarded(f func()) {
	w.t.Helper()
	before, err := parity.Fingerprint(w.root)
	must(w.t, err)
	unlock := w.lock()
	f()
	unlock()
	after, err := parity.Fingerprint(w.root)
	must(w.t, err)
	if d := before.Diff(after); len(d) > 0 {
		w.t.Errorf("a run changed the tree (propose-never-apply): %v", d)
	}
}

func (c ccase) locations() []string {
	if c.locs != nil {
		return c.locs
	}
	return []string{locC, locUTF8}
}

func key(name, loc string) string { return name + "|" + loc }

const replayPath = "testdata/replay/cases.json"

// recording is one stored legacy result. The streams are Go-quoted strings: a file name that is not valid UTF-8
// prints raw bytes, which a plain JSON string would replace.
type recording struct {
	RC     int    `json:"rc"`
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
}

func record(r result) recording {
	return recording{RC: r.RC, Stdout: strconv.Quote(r.Stdout), Stderr: strconv.Quote(r.Stderr)}
}

func (r recording) result(t *testing.T) result {
	t.Helper()
	so, err1 := strconv.Unquote(r.Stdout)
	se, err2 := strconv.Unquote(r.Stderr)
	if err1 != nil || err2 != nil {
		t.Fatalf("a recording does not unquote: %v %v", err1, err2)
	}
	return result{RC: r.RC, Stdout: so, Stderr: se}
}

// compact stores one entry under the case name when both locales gave the same result: the entries that remain
// per locale are exactly the locale-sensitive cases.
func compact(all map[string]recording) map[string]recording {
	out := map[string]recording{}
	for k, v := range all {
		name, loc, _ := strings.Cut(k, "|")
		if other, ok := all[key(name, locUTF8)]; loc == locC && ok && other == v {
			out[name] = v
		} else if !(loc == locUTF8 && all[key(name, locC)] == v) {
			out[k] = v
		}
	}
	return out
}

// recorded finds the stored result of a case under a locale: its own entry, or the shared one.
func recorded(m map[string]recording, name, loc string) (recording, bool) {
	if r, ok := m[key(name, loc)]; ok {
		return r, true
	}
	r, ok := m[name]
	return r, ok
}

func readReplay(t *testing.T) map[string]recording {
	t.Helper()
	data, err := os.ReadFile(replayPath)
	if err != nil {
		t.Fatalf("%v (regenerate with CENSUS_UPDATE=1 go test -run TestDifferential)", err)
	}
	var m map[string]recording
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("%s: %v", replayPath, err)
	}
	return m
}

func diffResult(want, got result) string {
	var sb strings.Builder
	if want.RC != got.RC {
		fmt.Fprintf(&sb, "exit: want %d, got %d\n", want.RC, got.RC)
	}
	for _, p := range []struct{ name, w, g string }{{"stdout", want.Stdout, got.Stdout}, {"stderr", want.Stderr, got.Stderr}} {
		if p.w != p.g {
			fmt.Fprintf(&sb, "%s:\n  want %q\n  got  %q\n", p.name, p.w, p.g)
		}
	}
	return sb.String()
}
