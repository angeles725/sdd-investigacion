//go:build unix && !nodiff

package tool

import (
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// bashList runs `compgen <flag>` in the host bash.
func bashList(t *testing.T, flag string) []string {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatalf("bash is required: %v", err)
	}
	out, err := exec.Command(bash, "-c", "compgen "+flag).Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.Fields(string(out))
}

// have() answers for what `command -v` finds besides programs: the tables must be the host bash's builtins and
// reserved words (a drift means a bash release added one, or the tables were edited by hand).
func TestShellWordTablesMatchTheHostBash(t *testing.T) {
	for flag, table := range map[string][]string{"-b": shellBuiltins, "-k": shellKeywords} {
		want := bashList(t, flag)
		slices.Sort(want)
		got := slices.Sorted(slices.Values(table))
		if !slices.Equal(want, got) {
			t.Errorf("compgen %s: host bash %v\ntable %v", flag, want, got)
		}
	}
}

// The script's own functions are the ones defined before the --check arm.
func TestScriptFunctionsAreTheOnesDefinedBeforeTheCheckArm(t *testing.T) {
	b := mustRead(t, frozenPath)
	head := string(b)[:strings.Index(string(b), `case "${1:-}" in`)]
	var defined []string
	def := regexp.MustCompile(`^([a-z_]+)\(\)\s*\{`)
	for _, line := range strings.Split(head, "\n") {
		if m := def.FindStringSubmatch(line); m != nil {
			defined = append(defined, m[1])
		}
	}
	slices.Sort(defined)
	if want := slices.Sorted(slices.Values(scriptFunctions)); !slices.Equal(defined, want) {
		t.Errorf("functions defined before the --check arm %v, table %v", defined, want)
	}
	if !strings.Contains(string(b)[len(head):], "brew_install() {") {
		t.Error("brew_install must be defined after the --check arm: --check does not know it")
	}
}

// --list sorts by byte; the script's sort used the caller's locale. Where a locale with different collation is
// installed the two orders are logged, not asserted: the difference is a declared divergence (doc.go).
func TestListOrderUnderTheCallersLocale(t *testing.T) {
	forkMu.Lock()
	w := newWorld(t)
	forkMu.Unlock()
	forkMu.RLock()
	defer forkMu.RUnlock()
	c := w.legacy("--list")
	g := w.golang("--list")
	if c.Out != g.Out {
		t.Fatalf("under LC_ALL=C the script and rsdd differ:\n%s", firstDiff(c.Out, g.Out))
	}
	for _, loc := range []string{"en_US.UTF-8", "de_DE.UTF-8"} {
		w.setenv("LC_ALL", loc)
		if l := w.legacy("--list"); l.Out != g.Out {
			t.Logf("LC_ALL=%s: the script lists in another order than rsdd (byte order): %s", loc, firstDiff(l.Out, g.Out))
		}
	}
}
