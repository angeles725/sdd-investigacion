//go:build unix && !nodiff

package tool

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// Differential test: the frozen toolbelt/install-tool.sh (testdata/legacy) and `rsdd install tool` run the same
// scenario in two identical worlds and must agree on stdout, stderr, the exit code, the call log of every stubbed
// tool (argv, cwd, order, stdin of the checker) and every file written. A missing bash FAILS the test: a skipped
// differential proves nothing (the recorded replay, replay_test.go, is the bash-free guard).

func (w *world) legacyScript() string {
	b, err := os.ReadFile("testdata/legacy/install-tool.sh")
	if err != nil {
		w.t.Fatal(err)
	}
	s := string(b)
	// the two host paths the script hardcodes are relocated into the world, as the detect-tools differential does
	s = strings.ReplaceAll(s, "/home/linuxbrew/.linuxbrew/bin/python3", w.brewPython)
	s = strings.ReplaceAll(s, "/usr/bin/python3", w.usrPython)
	return w.put(w.scriptPath, s, 0o755)
}

func (w *world) legacy(args ...string) outcome {
	w.t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		w.t.Fatalf("bash is required for the differential test: %v", err)
	}
	var out, errs bytes.Buffer
	c := exec.Command(bash, append([]string{w.legacyScript()}, args...)...)
	c.Dir, c.Env, c.Stdout, c.Stderr = w.cwd, w.environ(), &out, &errs
	rc := 0
	if err := c.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			w.t.Fatalf("cannot run the legacy script: %v", err)
		}
		rc = ee.ExitCode()
	}
	return w.outcome(out.String(), errs.String(), rc)
}

func TestDifferential(t *testing.T) {
	for _, sc := range allScenarios() {
		t.Run(sc.name, func(t *testing.T) {
			t.Parallel()
			l := sc.run(t, (*world).legacy)
			g := sc.run(t, (*world).golang)
			sc.checkExpectations(t, "legacy", l)
			if !*updateRecorded {
				for _, p := range diffOutcomes(sc.name+" (recording vs live script)", readRecorded(t, sc.name).outcome(), l, "") {
					t.Error(p)
				}
			}
			for _, p := range diffOutcomes(sc.name, l, g, sc.loose) {
				t.Error(p)
			}
		})
	}
}
