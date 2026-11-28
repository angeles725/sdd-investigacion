package tool

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/proc"
)

// Unit tests of the pieces whose behaviour the differential cannot reach (a bound, the locale, a copy across
// devices) or must pin on its own (message formats, the catalog). Each names the guard it protects.

// stdio builds a Stdio over env (as Environ, so unset and empty differ) and a working directory.
func stdio(t *testing.T, env map[string]string, cwd string) (cli.Stdio, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	var out, errs bytes.Buffer
	var environ []string
	for k, v := range env {
		environ = append(environ, k+"="+v)
	}
	return cli.Stdio{In: strings.NewReader(""), Out: &out, Err: &errs, Env: func(k string) string { return env[k] },
		Environ: func() []string { return environ }, Clock: func() time.Time { return time.Date(2026, 11, 28, 23, 59, 58, 0, time.UTC) }, Cwd: cwd}, &out, &errs
}

// fakeRunner records every spec and answers from a function.
type fakeRunner struct {
	specs  []proc.Spec
	stdins []string
	answer func(proc.Spec) (proc.Result, error)
}

func (f *fakeRunner) Run(s proc.Spec) (proc.Result, error) {
	f.specs = append(f.specs, s)
	return f.answer(s)
}

func (f *fakeRunner) RunStdin(s proc.Spec, in string) (proc.Result, error) {
	f.stdins = append(f.stdins, in)
	return f.Run(s)
}

func TestTimestampIsDateUFormat(t *testing.T) {
	// date -u +%FT%TZ: a local clock must not leak into the ledger
	loc := time.FixedZone("x", 3*3600)
	if got := timestamp(time.Date(2026, 1, 2, 3, 4, 5, 0, loc)); got != "2026-01-02T00:04:05Z" {
		t.Errorf("timestamp = %q", got)
	}
}

func TestErrnoTextIsStrerror(t *testing.T) {
	for want, err := range map[string]error{
		"No such file or directory": &fs.PathError{Op: "open", Path: "x", Err: syscall.ENOENT},
		"Is a directory":            syscall.EISDIR,
		"Permission denied":         &fs.PathError{Err: syscall.EACCES},
		"plain":                     errors.New("plain"),
	} {
		if got := errnoText(err); got != want {
			t.Errorf("errnoText(%v) = %q, want %q", err, got, want)
		}
	}
}

func TestBashMessages(t *testing.T) {
	s, _, errs := stdio(t, map[string]string{}, "/w")
	tl := newTool(s, options{}, "./x/install-tool.sh", true)
	if rc := tl.paramError(52, 1, "cmd"); rc != 1 {
		t.Errorf("paramError exit %d, want 1", rc)
	}
	if rc := tl.unbound(71, "HOME"); rc != 1 {
		t.Errorf("unbound exit %d, want 1", rc)
	}
	tl.notFound(134, "sha256sum")
	tl.redirectError(42, "/l", syscall.EISDIR)
	want := "./x/install-tool.sh: line 52: 1: cmd\n./x/install-tool.sh: line 71: HOME: unbound variable\n" +
		"./x/install-tool.sh: line 134: sha256sum: command not found\n./x/install-tool.sh: line 42: /l: Is a directory\n"
	if errs.String() != want {
		t.Errorf("messages:\n%q\nwant\n%q", errs.String(), want)
	}
}

func TestUTF8LocalePrecedence(t *testing.T) {
	for _, c := range []struct {
		env  map[string]string
		want bool
	}{
		{map[string]string{}, false},
		{map[string]string{"LANG": "en_US.UTF-8"}, true},
		{map[string]string{"LANG": "en_US.utf8"}, true},
		{map[string]string{"LANG": "C"}, false},
		{map[string]string{"LC_ALL": "C", "LANG": "en_US.UTF-8"}, false}, // LC_ALL beats LANG
		{map[string]string{"LC_CTYPE": "C.UTF-8", "LANG": "C"}, true},    // LC_CTYPE beats LANG
		{map[string]string{"LC_ALL": "C.UTF-8", "LC_CTYPE": "C"}, true},  // LC_ALL beats LC_CTYPE
		{map[string]string{"LC_ALL": "", "LANG": "en_US.UTF-8"}, true},   // an empty LC_ALL is not set
		{map[string]string{"LANG": "de_DE.ISO-8859-1"}, false},
	} {
		s, _, _ := stdio(t, c.env, "/w")
		if got := newTool(s, options{}, progName, false).utf8Locale(); got != c.want {
			t.Errorf("%v: utf8Locale = %v, want %v", c.env, got, c.want)
		}
	}
}

func TestPrefixCountsCharactersOrBytes(t *testing.T) {
	const text = "ünï-ço-dé" // 9 characters, 13 bytes
	bytesMode, _, _ := stdio(t, map[string]string{"LC_ALL": "C"}, "/w")
	runesMode, _, _ := stdio(t, map[string]string{"LC_ALL": "C.UTF-8"}, "/w")
	for _, c := range []struct {
		s      cli.Stdio
		n      int
		want   string
		layout string
	}{
		{bytesMode, 0, "", "bytes"}, {bytesMode, 3, "ün", "bytes"}, {bytesMode, 99, text, "bytes"},
		{runesMode, 0, "", "chars"}, {runesMode, 3, "ünï", "chars"}, {runesMode, 9, text, "chars"}, {runesMode, 99, text, "chars"},
	} {
		if got := newTool(c.s, options{}, progName, false).prefix(text, c.n); got != c.want {
			t.Errorf("%s prefix(%d) = %q, want %q", c.layout, c.n, got, c.want)
		}
	}
	// a truncated multibyte tail stays whole in a UTF-8 locale and is cut in a byte locale
	if got := newTool(runesMode, options{}, progName, false).prefix("\xff\xfeab", 3); got != "\xff\xfea" {
		t.Errorf("invalid bytes count one each: %q", got)
	}
}

func TestEnvViewDistinguishesUnsetFromEmpty(t *testing.T) {
	s, _, _ := stdio(t, map[string]string{"A": "", "B": "x"}, "/w")
	e := newEnvView(s)
	if !e.isSet("A") || e.get("A") != "" || !e.isSet("B") || e.isSet("C") {
		t.Errorf("env view: A set=%v B set=%v C set=%v", e.isSet("A"), e.isSet("B"), e.isSet("C"))
	}
	// a Stdio with no Environ (the golden harness) is rebuilt from the keys the command reads; PATH is always there
	var bare cli.Stdio
	bare.Env = func(k string) string { return map[string]string{"HOME": "/h", "TMPDIR": ""}[k] }
	got := newEnvView(bare)
	if len(got.environ) != 2 || got.environ[0] != "PATH=" || got.environ[1] != "HOME=/h" {
		t.Errorf("rebuilt environment = %q", got.environ)
	}
	if !got.isSet("HOME") || got.isSet("TMPDIR") {
		t.Errorf("rebuilt: HOME set=%v TMPDIR set=%v", got.isSet("HOME"), got.isSet("TMPDIR"))
	}
}

func TestAbsKeepsTheEmptyPathEmpty(t *testing.T) {
	// the kernel answers "" with ENOENT; the working directory must never stand in for it (mv "" DEST once renamed the cwd)
	s, _, _ := stdio(t, map[string]string{}, "/w")
	tl := newTool(s, options{}, progName, false)
	for in, want := range map[string]string{"": "", "/a": "/a", "a": "/w/a", "./a": "/w/./a"} {
		if got := tl.abs(in); got != want {
			t.Errorf("abs(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMvRefusesAnEmptySource(t *testing.T) {
	dir := t.TempDir()
	s, _, errs := stdio(t, map[string]string{}, dir)
	tl := newTool(s, options{}, progName, false)
	if tl.mv("", dir+"/dest") {
		t.Fatal("mv of an empty source reported success")
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("the working directory was moved: %v", err)
	}
	if !strings.Contains(errs.String(), "mv: cannot move '' to") {
		t.Errorf("no mv message: %q", errs.String())
	}
}

func TestCopyThenRemoveKeepsContentAndMode(t *testing.T) {
	dir := t.TempDir()
	from, to := dir+"/from", dir+"/to"
	if err := os.WriteFile(from, []byte("payload"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(to, []byte("a much longer previous content"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := copyThenRemove(from, to); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(to)
	fi, _ := os.Stat(to)
	if string(b) != "payload" {
		t.Errorf("content %q: the old content was not truncated", b)
	}
	if _, err := os.Stat(from); !os.IsNotExist(err) {
		t.Errorf("the source survived the move: %v", err)
	}
	if fi.Mode().Perm() != 0o600 { // rename would have put the source's inode, mode included, in place of the old file
		t.Errorf("mode %v, want the source's 0600", fi.Mode().Perm())
	}
	if err := copyThenRemove(dir+"/absent", dir+"/x"); err == nil {
		t.Error("copy of a missing source succeeded")
	}
}
