package census

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The declared divergences from the frozen script (the package doc lists them; tool-registry.d/census-target.md
// repeats them). Each is asserted whole: stdout, stderr and the exit code. The differential cannot cover them,
// because the script looped forever or ran the shell on the text.

func goRun(t *testing.T, c ccase, args ...string) result {
	t.Helper()
	w := newWorld(t, c)
	return w.runGo(locC, w.resolve(args))
}

func TestFlagWithoutValueIsAUsageError(t *testing.T) {
	for _, flag := range []string{"--threshold-count", "--threshold-mb"} {
		got := goRun(t, ccase{files: n("a", "txt", 1)}, "@C@", flag)
		want := result{RC: 2, Stderr: "census-target: " + flag + " needs a value\n"}
		if got != want {
			t.Errorf("%s as the last argument: %+v, want %+v", flag, got, want)
		}
	}
	// A value that is present but empty still means the default, as in the script.
	got := goRun(t, ccase{files: n("a", "txt", 5)}, "@C@", "--threshold-count", "", "--threshold-mb", "")
	if got.RC != 0 || !strings.Contains(got.Stdout, "Threshold: >= 5 files OR >= 1 MB aggregate") {
		t.Errorf("empty values are the defaults: %+v", got)
	}
}

func TestThresholdMBMustBeAnInteger(t *testing.T) {
	for _, v := range []string{"1.5", "abc", "08", "1+1", "0x", "--3", "2#", "1 2", "$(true)", "a[0]"} {
		got := goRun(t, ccase{files: n("a", "txt", 9)}, "@C@", "--threshold-mb", v)
		want := result{RC: 2, Stderr: "census-target: --threshold-mb needs an integer (decimal, 0-octal, 0x-hex or base#n), got: " + v + "\n"}
		if got != want {
			t.Errorf("--threshold-mb %q: %+v, want %+v", v, got, want)
		}
	}
}

func TestThresholdMBIsReadAfterTheTarget(t *testing.T) {
	got := goRun(t, ccase{}, "@T@/absent", "--threshold-mb", "1.5")
	if got.RC != 2 || got.Stderr != usage+"\n" || got.Stdout != "" {
		t.Errorf("an absent target is reported before a bad threshold: %+v", got)
	}
}

func TestNoGawkDiagnosticForInvalidUTF8(t *testing.T) {
	c := ccase{files: map[string]string{"corpus/a.\xff": "x", "corpus/b.txt": "x"}}
	w := newWorld(t, c)
	got := w.runGo(locUTF8, w.resolve(nil))
	if got.RC != 0 || got.Stderr != "" || !strings.Contains(got.Stdout, "  (no ext)                 1         0.0  \n") {
		t.Errorf("a name that is not valid UTF-8 has no extension and no awk warning: %+v", got)
	}
}

func TestEscapesInTheCountAreLiteral(t *testing.T) {
	got := goRun(t, ccase{files: n("a", "txt", 3)}, "@C@", "--threshold-count", `\0063`)
	// awk -v would decode \006 and read "\x063" as 0 as well; the port reads the backslash text as it is: no digits, so 0.
	if got.RC != 0 || !strings.Contains(got.Stdout, "  txt                      3         0.0  *\n") {
		t.Errorf("a backslash text reads as 0, so every type is starred: %+v", got)
	}
}

// TestNoSubprocess keeps the port one process and one walk: the script started find, awk, sort, sed, grep, wc and
// mktemp; no source file of the package may import os/exec.
func TestNoSubprocess(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("no sources found: %v", err)
	}
	checked := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		must(t, err)
		af, err := parser.ParseFile(token.NewFileSet(), f, src, parser.ImportsOnly)
		must(t, err)
		for _, imp := range af.Imports {
			if imp.Path.Value == `"os/exec"` {
				t.Errorf("%s imports os/exec", f)
			}
		}
		checked++
	}
	if checked < 8 {
		t.Errorf("only %d source files checked: the guard does not see the package", checked)
	}
}
