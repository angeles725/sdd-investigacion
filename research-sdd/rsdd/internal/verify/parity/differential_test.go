//go:build !nodiff && unix

package parity

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/proc"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/observed"
)

// Differential tests: the frozen legacy script (testdata/legacy) and the Go command must print the same stdout and
// stderr and exit with the same code on the same box. A host without the oracle's tools FAILS the differential with a
// typed message, never skips it: a skipped differential proves nothing. The oracle runs under LC_ALL=C (the locale the
// Go command mirrors) and, for the declared cases, under C.UTF-8 as well.

var (
	oracleOnce sync.Once
	oracleErr  error
)

func requireOracleHost(t *testing.T) {
	t.Helper()
	oracleOnce.Do(func() {
		for _, tool := range []string{"bash", "find", "grep", "sort", "basename", "tr", "dirname", "readlink", "mapfile"} {
			if tool == "mapfile" {
				continue // a bash builtin
			}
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
		oracleErr = errors.New("the C.UTF-8 locale is not installed")
	})
	if oracleErr != nil {
		t.Fatalf("differential: the oracle host is incomplete; the Go port is NOT proven against verify-parity.sh: %v", oracleErr)
	}
}

var legacyScript, legacyScriptErr = filepath.Abs(filepath.Join("testdata", "legacy", "verify-parity.sh"))

// runLegacy runs the frozen script with args in cwd under the locale, with a hard timeout; the child's process group
// is killed on expiry.
func runLegacy(t *testing.T, cwd, locale string, args ...string) observed.Run {
	t.Helper()
	requireOracleHost(t)
	if legacyScriptErr != nil {
		t.Fatalf("differential: cannot resolve the oracle path: %v", legacyScriptErr)
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatalf("differential: bash not found: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bash, append([]string{legacyScript}, args...)...)
	cmd.Dir = cwd
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + t.TempDir(), "LC_ALL=" + locale}
	var g proc.Group
	proc.SetNewGroup(cmd)
	cmd.Cancel = func() error {
		if g.Pgid() == 0 {
			return cmd.Process.Kill()
		}
		return g.Signal(cmd.Process.Pid, syscall.SIGKILL)
	}
	cmd.WaitDelay = 5 * time.Second
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Start(); err != nil {
		t.Fatalf("legacy start: %v", err)
	}
	g.Record(cmd.Process.Pid)
	code := 0
	if err := cmd.Wait(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) || ctx.Err() != nil {
			t.Fatalf("legacy run: %v", err)
		}
		code = ee.ExitCode()
	}
	return observed.New(out.String(), errb.String(), code)
}

// legacyRun is the oracle's answer to a case in a locale, normalised like the Go side.
func (c dcase) legacyRun(t *testing.T, root, locale string) observed.Run {
	t.Helper()
	cwd := root
	if !c.rel {
		cwd = t.TempDir() // an unrelated working directory: absolute arguments must not depend on it
	}
	return tagged(runLegacy(t, cwd, locale, c.argv(root)...), root)
}

func updateRecordings() bool { return os.Getenv("VERIFYPARITY_UPDATE") == "1" }

func runDifferential(t *testing.T, sequential bool) {
	n := 0
	for _, c := range allCases() {
		if c.seq() != sequential {
			continue
		}
		n++
		t.Run(c.name, func(t *testing.T) {
			if !sequential {
				t.Parallel()
			}
			c.skipRoot(t)
			root := mkBox(t, c)
			want := c.legacyRun(t, root, "C")
			observed.Same(t, c.name, want, c.goRun(t, root))
			utf8 := c.legacyRun(t, root, "C.UTF-8")
			switch {
			case c.utf8 && utf8 == want:
				t.Errorf("%s is declared locale-dependent but the legacy script answered the same under C.UTF-8", c.name)
			case !c.utf8 && utf8 != want:
				observed.Same(t, c.name+" (legacy under C.UTF-8 vs C)", want, utf8)
			}
			if updateRecordings() {
				if err := os.WriteFile(recordPath(c.name), []byte(encodeRun(want)), 0o644); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
	if n == 0 {
		t.Fatal("no cases selected")
	}
}

func TestDifferential(t *testing.T)           { runDifferential(t, false) }
func TestDifferentialSequential(t *testing.T) { runDifferential(t, true) }

// goldenCase is one testdata/golden directory.
type goldenCase struct {
	Args []string          `json:"args"`
	Env  map[string]string `json:"env"`
}

// TestGoldenMatchesLegacy ties testdata/golden to the frozen script: its recorded streams and exit code are what the
// legacy script prints for the same arguments in this package directory.
func TestGoldenMatchesLegacy(t *testing.T) {
	t.Parallel()
	dirs, err := filepath.Glob(filepath.Join("testdata", "golden", "*"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no golden cases: %v", err)
	}
	pkg, _ := os.Getwd()
	for _, d := range dirs {
		t.Run(filepath.Base(d), func(t *testing.T) {
			t.Parallel()
			var spec goldenCase
			b, err := os.ReadFile(filepath.Join(d, "cmd.json"))
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(b, &spec); err != nil {
				t.Fatal(err)
			}
			if len(spec.Args) < 2 || spec.Args[0] != "verify" || spec.Args[1] != "parity" {
				t.Fatalf("golden args must start with verify parity: %v", spec.Args)
			}
			want := runLegacy(t, pkg, "C", spec.Args[2:]...)
			rd := func(f string) string { b, _ := os.ReadFile(filepath.Join(d, f)); return string(b) }
			rc, _ := strconv.Atoi(strings.TrimSpace(rd("exit")))
			observed.Same(t, filepath.Base(d), want, observed.New(rd("stdout"), rd("stderr"), rc))
		})
	}
}
