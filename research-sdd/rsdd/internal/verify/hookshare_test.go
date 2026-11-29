//go:build unix

package verify

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/hookenv"
)

// The success path of every verify SessionStart hook goes through hookenv.Cap at the hook's declared share (kit issue
// #2944); the tool-catalog hook has its own test in its package.

func contextIn(t *testing.T, stdout string) string {
	t.Helper()
	var env struct {
		H struct {
			Ctx string `json:"additionalContext"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal([]byte(stdout), &env); err != nil {
		t.Fatalf("stdout is not an envelope: %v\n%s", err, stdout)
	}
	return env.H.Ctx
}

// wantCut checks a context over the share was cut to it: header first, a note naming the rerun command, nothing else
// over the share.
func wantCut(t *testing.T, got string, h hookenv.Hook, header, rerun string) []string {
	t.Helper()
	if w := hookenv.Width(got); w > hookenv.Share(h) {
		t.Errorf("width %d > share %d", w, hookenv.Share(h))
	}
	lines := strings.Split(got, "\n")
	if lines[0] != header || !strings.Contains(got, "line(s) dropped") || !strings.Contains(got, "`"+rerun+"`") {
		t.Errorf("not the header, a note naming %q:\n%s", rerun, got)
	}
	return lines
}

func TestRegistryHookCutsItsNormalContextToTheShare(t *testing.T) {
	t.Parallel()
	raw := readRaw(t, "verify-registry.raw")
	var b strings.Builder
	for i := 0; i < 8; i++ { // lines the filter does not know pass unchanged: the one way a report outgrows its compact form
		fmt.Fprintf(&b, "NOTE %d: %s\n", i, strings.Repeat("n", 200))
	}
	over := raw + "\n" + b.String()
	for _, u := range []awkChars{false, true} {
		whole := registryHookContext(over, true, u)
		if want := hdrRegistryOK + "\n" + over; whole != want {
			t.Errorf("--full is not the whole report, byte for byte")
		}
		compact := hdrRegistryOK + "\n" + compactRegistry(over, u)
		if hookenv.Width(compact) <= hookenv.Share(hookenv.HookRegistry) {
			t.Fatalf("the oversize report is %d wide, not over the share", hookenv.Width(compact))
		}
		got := registryHookContext(over, false, u)
		lines := wantCut(t, got, hookenv.HookRegistry, hdrRegistryOK, registryRerun)
		if !strings.HasPrefix(lines[1], "Summary: ") || !regexp.MustCompile(`(?m)^WARN: \+[0-9]+ more WARN line\(s\) omitted \([0-9]+ total\)$`).MatchString(got) ||
			!strings.Contains(got, "INFO: 1 per-row INFO line(s) omitted\n") || !strings.HasSuffix(got, "Full detail: toolbelt/verify-registry.sh (or this hook with --full).") {
			t.Errorf("chars=%v: the Summary line, the WARN count, the INFO count or the pointer was lost:\n%s", bool(u), got)
		}
	}
}

// A report that fills the share exactly is the uncapped one, byte for byte (the share is above FailureCap, so a hook
// that kept FailureCap as its limit would cut it); one unit more and it is cut.
func TestRegistryHookShareBoundaryIsExact(t *testing.T) {
	t.Parallel()
	share := hookenv.Share(hookenv.HookRegistry)
	raw := readRaw(t, "verify-registry.raw")
	ctx := func(pad int) string { return registryHookContext(raw+"\nNOTE "+strings.Repeat("n", pad), false, true) }
	base := hookenv.Width(hdrRegistryOK + "\n" + compactRegistry(raw+"\nNOTE ", true))
	if base > share {
		t.Fatalf("the frozen reading is %d wide, over the share %d", base, share)
	}
	if got := ctx(share - base); hookenv.Width(got) != share || strings.Contains(got, "line(s) dropped") || strings.Contains(got, "line(s) clipped") {
		t.Errorf("a context of exactly the share was cut (width %d):\n%s", hookenv.Width(got), got)
	}
	if got := ctx(share - base + 1); hookenv.Width(got) > share || !strings.Contains(got, "line(s) dropped") {
		t.Errorf("a context one unit over the share was not cut (width %d):\n%s", hookenv.Width(got), got)
	}
	if base <= hookenv.FailureCap {
		t.Errorf("the frozen reading (%d) fits FailureCap, so the boundary proves nothing about the share", base)
	}
}

func TestKitCleanHookCutsItsFindingToTheShare(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t)
	long := filepath.Join(sb.home, strings.Repeat("r", 200))
	if err := os.Mkdir(long, 0o755); err != nil {
		t.Fatal(err)
	}
	sb.env["PATH"] = sb.stubGit("stub-long", `case "$*" in
  *rev-parse*--show-toplevel*) echo `+long+`; exit 0 ;;
  *rev-parse*--abbrev-ref*HEAD*) echo `+strings.Repeat("b", 120)+`; exit 0 ;;
  *rev-parse*--abbrev-ref*upstream*) echo origin/`+strings.Repeat("u", 300)+`; exit 0 ;;
  *status*--porcelain*) echo ' M x'; exit 0 ;;
  *diff*--cached*) exit 0 ;;
  *diff*) echo x; exit 0 ;;
  *rev-list*) echo 3; exit 0 ;;
  *) exit 0 ;;
esac
`)
	stdout, stderr, rc := sb.run("verify", "kit-clean-hook", long)
	if rc != 0 || stderr != "" {
		t.Fatalf("rc %d, stderr %q", rc, stderr)
	}
	got := contextIn(t, stdout)
	lines := wantCut(t, got, hookenv.HookKitClean, hdrNotClean, kitCleanRerun)
	if !strings.HasPrefix(lines[1], "== verify-kit-clean: rrrr") || lines[len(lines)-1] != "== exit 1 ==" ||
		lines[len(lines)-2] != "   verdict      : NOT clean — commit/stash + push before staging a retro (else mixed history)" {
		t.Errorf("the verdict or the exit line was cut:\n%s", got)
	}
}

func TestSkillDriftHookCutsItsFindingToTheShare(t *testing.T) {
	t.Parallel()
	w := hookWorld(t)
	w.deploy(claudeRel, "stale\n")
	w.installStub(`for i in 1 2 3; do echo "verify harness=h$i status=degraded reason=` + strings.Repeat("r", 150) + `"; done; echo 'verify kit status=behind by 3'`)
	out, errs, rc := w.runGoHook()
	if rc != 0 || errs != "" {
		t.Fatalf("rc %d, stderr %q", rc, errs)
	}
	got := contextIn(t, out)
	lines := wantCut(t, got, hookenv.HookSkillDrift, hdrStale, skillDriftRerun)
	if lines[len(lines)-1] != "verify kit status=behind by 3" || !strings.HasPrefix(lines[1], "verify-skill-drift: fix: research-sdd-install.sh --harness claude") {
		t.Errorf("the first line or the last typed line was cut:\n%s", got)
	}
}
