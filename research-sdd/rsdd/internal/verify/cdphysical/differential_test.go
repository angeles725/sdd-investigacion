//go:build !nodiff && unix

package cdphysical

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// Differential tests: the frozen legacy script (testdata/legacy, the bytes of verify-cd-physical.sh before the port)
// and the Go command must print the same stdout and stderr and exit with the same code on the same corpus. A host
// lacking bash, find, sort, grep or sed, or the C.UTF-8 locale, FAILS the differential with a typed message: a
// skipped differential proves nothing.

var (
	oracleOnce sync.Once
	oracleErr  error
)

func requireOracleHost(t *testing.T) {
	t.Helper()
	oracleOnce.Do(func() {
		for _, tool := range []string{"bash", "find", "sort", "grep", "sed", "tail"} {
			if _, err := exec.LookPath(tool); err != nil {
				oracleErr = fmt.Errorf("oracle tool %q not on PATH: %w", tool, err)
				return
			}
		}
		out, err := exec.Command("locale", "-a").Output()
		if err != nil {
			oracleErr = fmt.Errorf("cannot list locales (locale -a): %w", err)
			return
		}
		for _, l := range strings.Fields(string(out)) {
			if strings.EqualFold(strings.ReplaceAll(l, "-", ""), "C.UTF8") {
				return
			}
		}
		oracleErr = fmt.Errorf("the C.UTF-8 locale is not installed (locale -a lists none)")
	})
	if oracleErr != nil {
		t.Fatalf("differential: the oracle host is incomplete; the Go port is NOT proven against verify-cd-physical.sh: %v", oracleErr)
	}
}

// legacyTimeout bounds one run of the script; the process group is killed by PID when it passes.
const legacyTimeout = 60 * time.Second

// runLegacy runs `bash script args...` in cwd under LC_ALL=C.UTF-8 and a private HOME.
func runLegacy(t *testing.T, cwd, script string, args ...string) observed {
	t.Helper()
	requireOracleHost(t)
	ctx, cancel := context.WithTimeout(context.Background(), legacyTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "bash", append([]string{script}, args...)...)
	cmd.Dir = cwd
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + t.TempDir(), "LC_ALL=C.UTF-8"}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 5 * time.Second
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	code := 0
	if err := cmd.Run(); err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("legacy run: %v", err)
		}
		code = ee.ExitCode()
	}
	return observed{out.String(), errb.String(), code}
}

// legacyOf runs the frozen script on a built case: from the corpus root for a plain case, from the copy in the kit
// (through the symlink, when the case has one) for a default-scope case.
func legacyOf(t *testing.T, c runCase, dir string) observed {
	t.Helper()
	if c.kit {
		return runLegacy(t, dir, filepath.Join(dir, c.toolbelt(), "verify-cd-physical.sh"))
	}
	script, err := filepath.Abs(filepath.Join("testdata", "legacy", "verify-cd-physical.sh"))
	if err != nil {
		t.Fatalf("differential: cannot resolve the oracle path: %v", err)
	}
	return runLegacy(t, dir, script, goArgs(c, dir)...)
}

// interpreterNoise is the text bash prints on its own when the script's `done < "$f"` cannot open a file: it names
// the script's line, which the Go command has no analogue of (divergence 3 in the package doc).
var interpreterNoise = regexp.MustCompile(`(?m)^[^\n]*verify-cd-physical\.sh: line [0-9]+: [^\n]*\n`)

// assertSame runs both implementations on the case and compares everything observable.
func assertSame(t *testing.T, c runCase) observed {
	t.Helper()
	dir := build(t, c)
	want := legacyOf(t, c, dir)
	want.stderr = interpreterNoise.ReplaceAllString(want.stderr, "")
	got := runGo(dir, goArgs(c, dir)...)
	if got != want {
		t.Errorf("%s: Go differs from the legacy script\n legacy exit %d stdout %q stderr %q\n     go exit %d stdout %q stderr %q",
			c.name, want.code, want.stdout, want.stderr, got.code, got.stdout, got.stderr)
	}
	return got
}

// cannotRead is the line the Go command prints for a file in the list that cannot be opened.
var cannotRead = regexp.MustCompile(`(?m)^verify-cd-physical: cannot read [^\n]*\n`)

// assertSameModuloUnreadable is assertSame for a corpus with files the scan cannot open: the script's bash noise and
// the Go command's "cannot read" lines are different texts for the same event, so the two must agree on their NUMBER
// and on everything else.
func assertSameModuloUnreadable(t *testing.T, c runCase) (observed, int) {
	t.Helper()
	dir := build(t, c)
	want := legacyOf(t, c, dir)
	noise := len(interpreterNoise.FindAllString(want.stderr, -1))
	want.stderr = interpreterNoise.ReplaceAllString(want.stderr, "")
	got := runGo(dir, goArgs(c, dir)...)
	lines := len(cannotRead.FindAllString(got.stderr, -1))
	got.stderr = cannotRead.ReplaceAllString(got.stderr, "")
	if noise != lines {
		t.Errorf("%s: bash printed %d redirection errors, Go %d cannot-read lines", c.name, noise, lines)
	}
	if got != want {
		t.Errorf("%s: Go differs from the legacy script\n legacy exit %d stdout %q stderr %q\n     go exit %d stdout %q stderr %q",
			c.name, want.code, want.stdout, want.stderr, got.code, got.stdout, got.stderr)
	}
	return got, lines
}

func TestDifferentialNewlineNames(t *testing.T) {
	t.Parallel()
	for _, c := range newlineNameCases() {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if _, n := assertSameModuloUnreadable(t, c); n == 0 {
				t.Errorf("%s: no file was unreadable; the case proves nothing", c.name)
			}
		})
	}
}

func TestDifferentialUnreadableInputs(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("running as root: a mode 000 file is still readable, so the unreadable-input cases cannot be built")
	}
	for _, c := range unreadableCases() {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := build(t, c.runCase)
			for _, p := range c.locked {
				lock(t, filepath.Join(dir, p))
			}
			want := legacyOf(t, c.runCase, dir)
			noise := len(interpreterNoise.FindAllString(want.stderr, -1))
			want.stderr = interpreterNoise.ReplaceAllString(want.stderr, "")
			got := runGo(dir, goArgs(c.runCase, dir)...)
			lines := len(cannotRead.FindAllString(got.stderr, -1))
			got.stderr = cannotRead.ReplaceAllString(got.stderr, "")
			if noise != c.unreadable || lines != c.unreadable || got != want {
				t.Errorf("%s: want %d unreadable files; bash noise %d, Go lines %d\n legacy exit %d stdout %q stderr %q\n     go exit %d stdout %q stderr %q",
					c.name, c.unreadable, noise, lines, want.code, want.stdout, want.stderr, got.code, got.stdout, got.stderr)
			}
		})
	}
}

func TestDifferentialCases(t *testing.T) {
	t.Parallel()
	for _, c := range append(classCases(), edgeCases()...) {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := assertSame(t, c)
			if got.stdout == "" && got.stderr == "" {
				t.Errorf("%s: both implementations printed nothing; the case proves nothing", c.name)
			}
		})
	}
}

// TestDifferentialGenerated runs the seeded random corpora (genSeeds); the same corpora are recorded as goldens.
func TestDifferentialGenerated(t *testing.T) {
	t.Parallel()
	for _, c := range generatedCases() {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			assertSame(t, c)
		})
	}
}

// TestDifferentialKitTree runs both on the real kit trees (read-only), each as an explicit directory: the default
// scope cannot be had without writing a copy of the script beside the real toolbelt (it is covered on built kits).
func TestDifferentialKitTree(t *testing.T) {
	t.Parallel()
	kitDir, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "toolbelt"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(kitDir); err != nil {
		t.Fatalf("the kit toolbelt is not where the module expects it (%s): %v", kitDir, err)
	}
	for _, rel := range []string{".", "../install", "tests", "lib", "../templates"} {
		dir := filepath.Join(kitDir, rel)
		if _, err := os.Stat(dir); err != nil {
			continue
		}
		t.Run(rel, func(t *testing.T) {
			t.Parallel()
			want := legacyIn(t, dir)
			got := runGo(dir, dir)
			if got != want {
				t.Errorf("Go differs from the legacy script\n legacy exit %d stdout %q stderr %q\n     go exit %d stdout %q stderr %q", want.code, want.stdout, want.stderr, got.code, got.stdout, got.stderr)
			}
			if want.stdout == "" {
				t.Errorf("the legacy script printed no summary for %s", dir)
			}
		})
	}
}

func legacyIn(t *testing.T, dir string) observed {
	t.Helper()
	script, err := filepath.Abs(filepath.Join("testdata", "legacy", "verify-cd-physical.sh"))
	if err != nil {
		t.Fatal(err)
	}
	return runLegacy(t, t.TempDir(), script, dir)
}

func init() {
	recordOracle = func(t *testing.T, c runCase, dir string) observed {
		o := legacyOf(t, c, dir)
		o.stderr = interpreterNoise.ReplaceAllString(o.stderr, "")
		return o
	}
}
