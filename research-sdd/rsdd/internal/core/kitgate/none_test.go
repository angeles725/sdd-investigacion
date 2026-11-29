package kitgate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/kitroot"
)

// The line `run-all.sh --impacted` prints for a diff that reaches no suite of the tier (kit issue #2918).
const (
	noneReason = "the diff reaches no suite of --tier core (base origin/main, merge-base abc1234): go-test-only — every changed path (1) is a Go test-only path of research-sdd/rsdd (not in the rsdd source hash, not embedded): the always-run set (34) is not added; selected outside the tier: research-sdd/toolbelt/tests/rsdd-go.test.sh"
	noneLine   = "Impacted: NONE — " + noneReason + "; 0 suites ran: nothing passed and nothing failed"
)

func TestImpactedNoneIsAPassOfTheGate(t *testing.T) {
	e := newEnv(t)
	res := Run(e.opts(`echo "run-all.sh: a note"; echo "` + noneLine + `" >&2; exit 3`))
	if res.Code != ExitPassed || res.GateRC != 3 || res.None != noneReason || res.Interrupted {
		t.Fatalf("res=%+v out=%s", res, e.out.String())
	}
	log := filepath.Join(e.state, "gate-lbl.log")
	say := "kit-gate: impacted-none: gate rc=3 is run-all's typed answer, counted as a pass of the local toolbelt gate (0 suites ran): " + noneReason + "\n"
	if want := noneLine + "\nkit-gate: gate rc=3 log=" + log + "\n" + say; e.out.String() != want {
		t.Errorf("out = %q\nwant  %q", e.out.String(), want)
	}
	if want := "run-all.sh: a note\n" + noneLine + "\ngate rc=3\ngate verdict=impacted-none (rc 3 counted as a pass, 0 suites ran): " + noneReason + "\n"; !strings.HasSuffix(e.log(), want) {
		t.Errorf("log = %q", e.log())
	}
}

// Exit 3 is `degraded` almost everywhere in the kit: only exit 3 together with the typed line as the LAST line of the
// gate's output is the answer. Everything else keeps failing the gate with the command's own rc beside it.
func TestOnlyTheTypedAnswerPasses(t *testing.T) {
	say := func(l string) string { return `echo "` + l + `"; ` }
	for _, c := range []struct {
		name, cmd string
		rc        int
	}{
		{"exit 3 and no output", `exit 3`, 3},
		{"a degraded tool", say("degraded: rsdd-unavailable - lib/rsdd-exec.sh missing") + `exit 3`, 3},
		{"the line followed by other output", say(noneLine) + say("DEGRADED: something else") + `exit 3`, 3},
		{"the line not at the start of its line", say("note: "+noneLine) + `exit 3`, 3},
		{"the prefix without the closing words", say("Impacted: NONE — "+noneReason) + `exit 3`, 3},
		{"the closing words under another state", say("Impacted: EMPTY — x; 0 suites ran: nothing passed and nothing failed") + `exit 3`, 3},
		{"no reason between the two", say("Impacted: NONE — ; 0 suites ran: nothing passed and nothing failed") + `exit 3`, 3},
		{"text after the closing words", say(noneLine+" (not)") + `exit 3`, 3},
		{"a line that is never ended", `printf '%s' "` + noneLine + `"; exit 3`, 3},
		{"the line with exit 1", say(noneLine) + `exit 1`, 1},
		{"the line with exit 2", say(noneLine) + `exit 2`, 2},
		{"the line with exit 4", say(noneLine) + `exit 4`, 4},
		{"run-all's EMPTY", say("Impacted: EMPTY — suite-impact selected 1 suite(s) but none is inside --tier core; nothing ran, so this is not a pass") + `exit 1`, 1},
		{"run-all's DEGRADED", say("Impacted: DEGRADED — suite-impact.sh exited 2; nothing ran") + `exit 2`, 2},
	} {
		e := newEnv(t)
		res := Run(e.opts(c.cmd))
		if res.Code != ExitGateFailed || res.GateRC != c.rc || res.None != "" {
			t.Errorf("%s: res=%+v, want gate-failed with rc %d", c.name, res, c.rc)
		}
		if strings.Contains(e.out.String(), "impacted-none") || strings.Contains(e.log(), "verdict") ||
			!strings.HasSuffix(e.out.String(), fmt.Sprintf("kit-gate: gate rc=%d log=%s\n", c.rc, filepath.Join(e.state, "gate-lbl.log"))) {
			t.Errorf("%s: out=%q log=%q", c.name, e.out.String(), e.log())
		}
	}
	// a gate that exits 0 passed on its own: the line changes nothing and no verdict is added
	e := newEnv(t)
	if res := Run(e.opts(say(noneLine) + `exit 0`)); res.Code != ExitPassed || res.None != "" || strings.Contains(e.out.String(), "impacted-none") || !strings.HasSuffix(e.log(), "\ngate rc=0\n") {
		t.Errorf("exit 0: res=%+v out=%q log=%q", res, e.out.String(), e.log())
	}
}

// The words the gate reads are the ones tests/run-all.sh prints: its echo under SENTINEL-IMPACTED-NONE starts and ends
// with them and is followed by the exit code the gate asks for.
func TestRunAllPrintsTheLineTheGateReads(t *testing.T) {
	b, err := os.ReadFile(kitroot.Path(t, "toolbelt", "tests", "run-all.sh"))
	if err != nil {
		t.Fatal(err)
	}
	_, after, found := strings.Cut(string(b), "# SENTINEL-IMPACTED-NONE")
	if !found {
		t.Fatal("run-all.sh has no SENTINEL-IMPACTED-NONE block")
	}
	lines := strings.Split(after, "\n")
	for i, l := range lines {
		l = strings.TrimSpace(l)
		if !strings.HasPrefix(l, "echo ") {
			continue
		}
		if !strings.HasPrefix(l, `echo "`+impactedNonePrefix) || !strings.HasSuffix(l, impactedNoneSuffix+`" >&2`) {
			t.Errorf("run-all.sh prints %q: the gate reads %q ... %q", l, impactedNonePrefix, impactedNoneSuffix)
		}
		if next := strings.TrimSpace(lines[i+1]); next != fmt.Sprintf("exit %d", ImpactedNoneRC) {
			t.Errorf("run-all.sh leaves with %q, the gate asks for exit %d", next, ImpactedNoneRC)
		}
		return
	}
	t.Error("no echo under SENTINEL-IMPACTED-NONE")
}
