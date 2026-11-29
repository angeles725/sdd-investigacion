package budget

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Kit issue #2455: the SessionStart payload a hook reads on stdin, and what the report says when the hook's output
// cannot be counted. Each case runs through a stand-in bwrap (a shell script on PATH), so it runs in every
// environment, and each shows the frozen script's behaviour first: a divergence the oracle no longer shows is stale.

const probeLine = "#!/bin/sh\nif [ \"$*\" = \"--ro-bind / / true\" ]; then exit 0; fi\n"

const oneHook = `{"hooks":{"SessionStart":[{"matcher":"startup|fork","hooks":[{"type":"command","command":"true"}]}]}}`

// payloads runs one implementation with a bwrap that records its stdin, one payload per line.
func payloads(t *testing.T, sb *sbx, run func([]string, ...string) observed, target string) []string {
	t.Helper()
	logPath := filepath.Join(sb.root, "stdin.log")
	bin := sb.mkbin("bin-stdin", "bwrap")
	sb.shim(bin, "bwrap", probeLine+"cat >> \"$RSDD_SHIM_LOG\"\necho >> \"$RSDD_SHIM_LOG\"\n")
	if err := os.WriteFile(logPath, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if o := run(sb.environ("PATH="+bin, "RSDD_SHIM_LOG="+logPath), target); o.rc != 0 {
		t.Fatalf("rc %d: %+v", o.rc, o)
	}
	return lines(readFile(t, logPath))
}

func TestDivergenceStdinPayloadIsEncoded(t *testing.T) {
	sb := newSbx(t)
	plain := sb.mkTarget("plain", oneHook, nil)
	want := []string{
		`{"session_id":"budget-probe","hook_event_name":"SessionStart","source":"startup","cwd":"` + plain + `"}`,
		`{"session_id":"budget-probe","hook_event_name":"SessionStart","source":"fork","cwd":"` + plain + `"}`,
	}
	for name, run := range map[string]func([]string, ...string) observed{"legacy": sb.legacy, "go": sb.golang} {
		if got := payloads(t, sb, run, plain); strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("%s: an ordinary path is pasted as is, one payload per matching source:\n got %q\nwant %q", name, got, want)
		}
	}

	// A quote and a backslash end the string early or start an escape; a tab is not allowed raw inside one.
	odd := sb.mkTarget("we\"ird\\dir\t<&> é", oneHook, nil)
	for _, l := range payloads(t, sb, sb.legacy, odd) {
		if json.Valid([]byte(l)) {
			t.Fatalf("the oracle must show the defect (an unescaped path makes the payload invalid JSON), got %q", l)
		}
	}
	got := payloads(t, sb, sb.golang, odd)
	if len(got) != 2 {
		t.Fatalf("want one payload per matching source (startup, fork), got %d: %q", len(got), got)
	}
	for i, src := range []string{"startup", "fork"} {
		var p map[string]string
		if err := json.Unmarshal([]byte(got[i]), &p); err != nil {
			t.Fatalf("payload %d is not JSON: %v\n%s", i+1, err, got[i])
		}
		if len(p) != 4 || p["session_id"] != "budget-probe" || p["hook_event_name"] != "SessionStart" || p["source"] != src || p["cwd"] != odd {
			t.Errorf("payload %d decodes to %q; want source %q and cwd %q", i+1, p, src, odd)
		}
	}
	// the encoding is jq's: only what JSON requires is escaped, so `<&>` and non-ASCII reach the hook as they are
	if wantTail := `,"cwd":"` + filepath.Dir(odd) + `/we\"ird\\dir\t<&> é"}`; !strings.HasSuffix(got[0], wantTail) {
		t.Errorf("payload %q does not end with %q", got[0], wantTail)
	}
}

// Both strings of the payload go through the encoder, whatever the callers pass today (the source is one of five
// fixed words, which need no escaping).
func TestSessionStartPayload(t *testing.T) {
	got := sessionStartPayload("st\"art\\up", "/a \"b\"\\c\n\x01\x7f<é>")
	want := `{"session_id":"budget-probe","hook_event_name":"SessionStart","source":"st\"art\\up","cwd":"/a \"b\"\\c\n\u0001\u007f<é>"}`
	if got != want {
		t.Errorf("\n got %s\nwant %s", got, want)
	}
	var p map[string]string
	if err := json.Unmarshal([]byte(got), &p); err != nil || p["source"] != "st\"art\\up" || p["cwd"] != "/a \"b\"\\c\n\x01\x7f<é>" {
		t.Errorf("the payload does not decode to what went in: %v %q", err, p)
	}
}

// The script counted a plain-text hook with `wc -m`; when wc failed after the locale probe, the count stayed empty
// and the hook read `chars=0 status=ok`. The port counts in process: there is no wc to fail.
func TestDivergenceCountNeedsNoWc(t *testing.T) {
	sb := newSbx(t)
	bin := sb.mkbin("bin-wcfail", "bwrap", "wc")
	sb.shim(bin, "bwrap", probeLine+"cat >/dev/null\nprintf hello\n")
	sb.shim(bin, "wc", "#!/bin/sh\nif [ \"$(cat)\" = \"é\" ]; then echo 1; exit 0; fi\nexit 1\n")
	env := sb.environ("PATH=" + bin)
	d := sb.mkTarget("wcfail", oneHook, nil)
	if l := sb.legacy(env, d); !has(l.stdout, `^hook\[1\] chars=0 status=ok`) {
		t.Fatalf("the oracle must show the silent zero of a failing wc, got %+v", l)
	}
	g := sb.golang(env, d)
	if !has(g.stdout, `^hook\[1\] chars=5 status=ok`) || !has(g.stdout, `^aggregate: 5 chars`) || !has(g.stdout, `^state: ok \(2 hook runs, 0 truncated, 0 timed-out\)`) || g.rc != 0 || g.stderr != "" {
		t.Errorf("the count does not depend on wc: %+v", g)
	}
}

// A hook that ran but whose captured output cannot be read back was never measured. The script read it as
// `chars=0 status=ok`; the port said `degraded(exit 1)`, the status of a hook that exited 1, which this hook did not.
func TestDivergenceCaptureUnreadableIsTyped(t *testing.T) {
	sb := newSbx(t)
	bin := sb.mkbin("bin-rmout", "bwrap")
	// $9 is the throwaway .claude copy inside the run's work directory, where the capture file lives
	sb.shim(bin, "bwrap", probeLine+"cat >/dev/null\nprintf hello\nrm -f \"$(dirname \"$9\")\"/out*\n")
	env := sb.environ("PATH=" + bin)
	d := sb.mkTarget("rmout", oneHook, nil)
	if l := sb.legacy(env, d); !has(l.stdout, `^hook\[1\] chars=0 status=ok`) {
		t.Fatalf("the oracle must show the silent zero of an unreadable capture, got %+v", l)
	}
	g := sb.golang(env, d)
	for _, re := range []string{
		`^hook\[1\] chars=n/a status=degraded\(capture: cannot read the output file\) cmd=true$`,
		`^aggregate\[startup\]: 0 chars \(budget < 8000\) OK \(partial: 1 degraded\)$`,
		`^state: degraded \(2 of 2 hook runs could not be measured; 0 timed-out\)$`,
	} {
		if !has(g.stdout, re) {
			t.Errorf("no line /%s/ in\n%s", re, g.stdout)
		}
	}
	if has(g.stdout, `chars=0 `) || has(g.stdout, `degraded\(exit `) || g.rc != 0 {
		t.Errorf("an unreadable capture is neither a zero nor a hook exit code: %+v", g)
	}
}

// The capture file is created before the hook runs: when it cannot be, no hook ran and the status says which step
// failed, not `exit 1`.
func TestCaptureCannotBeCreated(t *testing.T) {
	h := &hookRunner{meter: &meter{toCap: 5}, work: filepath.Join(t.TempDir(), "gone")}
	line, chars, kind := h.run("startup", "true", "")
	if line != "degraded(capture: cannot create the output file)" || chars != 0 || kind != kindDeg {
		t.Errorf("run = %q, %d, %v; want a typed capture failure, never counted", line, chars, kind)
	}
}
