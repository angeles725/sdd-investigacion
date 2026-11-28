//go:build !nodiff && unix

package sources

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// Differential tests: the frozen legacy script (testdata/legacy, the bytes of verify-sources.sh before the port) and
// the Go command must print the same stdout and stderr and exit with the same code on the same corpus. A host
// lacking bash, find, grep, sort, sed, tr, cut, sha256sum or GNU awk, or the C.UTF-8 locale, FAILS the differential
// with a typed message: a skipped differential proves nothing.

var (
	oracleOnce sync.Once
	oracleErr  error
)

func requireOracleHost(t *testing.T) {
	t.Helper()
	oracleOnce.Do(func() {
		for _, tool := range []string{"bash", "find", "grep", "sort", "sed", "tr", "cut", "sha256sum", "basename", "dirname", "awk"} {
			if _, err := exec.LookPath(tool); err != nil {
				oracleErr = fmt.Errorf("oracle tool %q not on PATH: %w", tool, err)
				return
			}
		}
		if out, err := exec.Command("awk", "--version").CombinedOutput(); err != nil || !strings.HasPrefix(string(out), "GNU Awk") {
			oracleErr = fmt.Errorf("the default awk is not GNU awk (gawk): %q", strings.SplitN(string(out), "\n", 2)[0])
			return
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
		t.Fatalf("differential: the oracle host is incomplete; the Go port is NOT proven against verify-sources.sh: %v", oracleErr)
	}
}

var legacyScript, legacyScriptErr = filepath.Abs(filepath.Join("testdata", "legacy", "verify-sources.sh"))

// runLegacy runs the frozen script with args (cwd is the first path's parent when it is absolute).
func runLegacy(t *testing.T, args ...string) observed {
	t.Helper()
	requireOracleHost(t)
	if legacyScriptErr != nil {
		t.Fatalf("differential: cannot resolve the oracle path; the Go port is NOT proven against verify-sources.sh: %v", legacyScriptErr)
	}
	cmd := exec.Command("bash", append([]string{legacyScript}, args...)...)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + t.TempDir(), "LC_ALL=C.UTF-8"}
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	timer := time.AfterFunc(2*time.Minute, func() { _ = cmd.Process.Kill() })
	defer timer.Stop()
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

// withoutToolNoise drops what bash, awk, grep, cat, find, sort and basename print on their own about a file they
// cannot read, a name they take for an option, or a line the shell skipped. It is the tools' text, not the report's,
// and the Go command has no tools to print it (stderr divergence in tool-registry.d/verify-sources.md).
func withoutToolNoise(s string) string {
	var keep []string
	for _, l := range strings.SplitAfter(s, "\n") {
		switch {
		case strings.HasPrefix(l, legacyScript+": "), strings.HasPrefix(l, "awk: "), strings.HasPrefix(l, "cat: "),
			strings.HasPrefix(l, "grep: "), strings.HasPrefix(l, "find: "), strings.HasPrefix(l, "sort: "),
			strings.HasPrefix(l, "basename: "), strings.HasPrefix(l, "dirname: "), strings.HasPrefix(l, "sed: "),
			strings.HasPrefix(l, "Try '"), strings.HasPrefix(l, "Usage: "), strings.HasPrefix(l, "Valid arguments are:"), strings.HasPrefix(l, "  - ‘"):
			continue
		}
		keep = append(keep, l)
	}
	return strings.Join(keep, "")
}

// assertSame runs both implementations with args and compares everything observable.
func assertSame(t *testing.T, name string, args ...string) observed {
	t.Helper()
	want := runLegacy(t, args...)
	want.stderr = withoutToolNoise(want.stderr)
	got := runGo(args...)
	if got != want {
		t.Errorf("%s: Go differs from the legacy script\n legacy exit %d\n stdout %q\n stderr %q\n     go exit %d\n stdout %q\n stderr %q",
			name, want.code, want.stdout, want.stderr, got.code, got.stdout, got.stderr)
	}
	return got
}

func TestDifferentialCases(t *testing.T) {
	t.Parallel()
	for _, c := range allCases() {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			skipRoot(t, c)
			dir := c.fx.build(t)
			got := assertSame(t, c.name, c.argsFor(dir)...)
			for _, w := range c.want {
				if !strings.Contains(got.stdout+got.stderr, w) {
					t.Errorf("%s: the report lacks %q (the case no longer exercises what it names):\n%s", c.name, w, got.stdout)
				}
			}
			for _, w := range c.absent {
				if strings.Contains(got.stdout+got.stderr, w) {
					t.Errorf("%s: the report holds %q (the quirk the case pins is gone):\n%s", c.name, w, got.stdout)
				}
			}
		})
	}
}
