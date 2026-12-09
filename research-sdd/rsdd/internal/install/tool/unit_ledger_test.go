package tool

import (
	"os"
	"strings"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/execfile"
)

// The ledger is INSTALLED-TOOLS.md beside the script: one header on creation, one row per outcome, the Target column
// from $RESEARCH_TARGET, the date from the clock (not date(1)).

const wantHeader = "# Installed tools log — Research-SDD\n\n> Append-only. Written by install-tool.sh. status: installed | already | needs-approval | failed\n\n| Tool | How | Status | Target | Date (UTC) | Notes |\n|---|---|---|---|---|---|\n"

func TestLedgerHeaderOnceThenRowsInOrder(t *testing.T) {
	dir := t.TempDir()
	s, _, errs := stdio(t, map[string]string{"RESEARCH_TARGET": "EduVolt"}, dir)
	for _, a := range [][]string{{"first", "how one", "t", "installed"}, {"second", "how|two", "t", "failed"}} {
		if rc := run(append([]string{"--prog", dir + "/install-tool.sh", "--log"}, a...), s, options{}); rc != 0 {
			t.Fatalf("exit %d: %s", rc, errs)
		}
	}
	got, err := os.ReadFile(dir + "/INSTALLED-TOOLS.md")
	if err != nil {
		t.Fatal(err)
	}
	want := wantHeader +
		"| first | `how one` | installed | EduVolt | 2026-11-28T23:59:58Z | external/manual |\n" +
		"| second | `how|two` | failed | EduVolt | 2026-11-28T23:59:58Z | external/manual |\n"
	if string(got) != want {
		t.Errorf("ledger:\n%q\nwant\n%q", got, want)
	}
	fi, _ := os.Stat(dir + "/INSTALLED-TOOLS.md")
	if fi.Mode().Perm() != 0o644 && fi.Mode().Perm() != 0o664 { // 0666 under the process umask
		t.Errorf("ledger mode %v", fi.Mode().Perm())
	}
}

func TestLedgerTargetColumnDefaultsToAQuestionMark(t *testing.T) {
	for _, env := range []map[string]string{{}, {"RESEARCH_TARGET": ""}} {
		dir := t.TempDir()
		s, _, _ := stdio(t, env, dir)
		run([]string{"--prog", dir + "/x.sh", "--log", "t", "h", "g", "installed"}, s, options{})
		b, _ := os.ReadFile(dir + "/INSTALLED-TOOLS.md")
		if !strings.Contains(string(b), "| installed | ? | 2026") {
			t.Errorf("%v: target column: %q", env, b)
		}
	}
}

func TestLedgerAppendKeepsAnExistingFileAsItIs(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/INSTALLED-TOOLS.md", []byte("hand written\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, _, _ := stdio(t, map[string]string{}, dir)
	run([]string{"--prog", dir + "/x.sh", "--log", "t", "h", "g", "installed"}, s, options{})
	b, _ := os.ReadFile(dir + "/INSTALLED-TOOLS.md")
	if !strings.HasPrefix(string(b), "hand written\n| t | `h` | installed |") || strings.Contains(string(b), "Installed tools log") {
		t.Errorf("an existing ledger must get a row and no header: %q", b)
	}
}

func TestLedgerSitsBesideTheScriptAsStarted(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(dir+"/sub/deeper", 0o755); err != nil {
		t.Fatal(err)
	}
	for prog, want := range map[string]string{
		"./sub/install-tool.sh":          dir + "/sub/INSTALLED-TOOLS.md",
		"sub/../sub/deeper/../tool.sh":   dir + "/sub/INSTALLED-TOOLS.md",
		"install-tool.sh":                dir + "/INSTALLED-TOOLS.md",
		dir + "/sub/deeper/install-tool": dir + "/sub/deeper/INSTALLED-TOOLS.md",
	} {
		s, _, errs := stdio(t, map[string]string{}, dir)
		run([]string{"--prog", prog, "--log", "t", "h", "g", "installed"}, s, options{})
		if _, err := os.Stat(want); err != nil {
			t.Errorf("--prog %s: no ledger at %s (%v) %s", prog, want, err, errs)
		}
		_ = os.Remove(want)
	}
}

// Without --prog (a direct `rsdd install tool`) the toolbelt is the kit's, resolved like the hooks resolve it.
func TestLedgerWithoutProgFollowsTheKit(t *testing.T) {
	kit := t.TempDir()
	if err := os.MkdirAll(kit+"/toolbelt", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := execfile.WriteFile(kit+"/toolbelt/install-tool.sh", []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	s, _, errs := stdio(t, map[string]string{"RESEARCH_SDD_KIT": kit, "HOME": t.TempDir()}, "/w")
	if rc := run([]string{"--log", "t", "h", "g", "installed"}, s, options{}); rc != 0 {
		t.Fatalf("exit %d %s", rc, errs)
	}
	if b, err := os.ReadFile(kit + "/toolbelt/INSTALLED-TOOLS.md"); err != nil || !strings.Contains(string(b), "| t | `h` | installed |") {
		t.Errorf("ledger of the kit: %q %v", b, err)
	}
}

func TestLedgerWithoutAKitSaysSoAndKeepsTheExitCode(t *testing.T) {
	s, _, errs := stdio(t, map[string]string{"HOME": t.TempDir()}, "/w")
	if rc := run([]string{"--log", "t", "h", "g", "installed"}, s, options{}); rc != 0 {
		t.Errorf("exit %d: a ledger that cannot be located must not change the exit code", rc)
	}
	if !strings.HasPrefix(errs.String(), "install-tool.sh: cannot locate INSTALLED-TOOLS.md: ") || !strings.Contains(errs.String(), "RESEARCH_SDD_KIT") {
		t.Errorf("no typed message: %q", errs.String())
	}
}
