package budget

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// The hook runner's decisions, through stand-in `timeout` and `bwrap` scripts on PATH: the cases run in every
// environment and in milliseconds, with no sandbox and no sleeping hook. The differential tests pin the same
// decisions against the frozen script with real hooks; these are the ones that also run under -tags nodiff.

// runnerBin is a PATH whose timeout and bwrap are the given shell bodies (bwrap still answers the start probe).
func runnerBin(sb *sbx, name, timeoutBody, bwrapBody string) string {
	bin := sb.mkbin(name, "bwrap", "timeout")
	sb.shim(bin, "timeout", "#!/bin/sh\n"+timeoutBody)
	sb.shim(bin, "bwrap", probeLine+bwrapBody)
	return bin
}

// startupHooks is a settings.json whose startup source runs the given hook objects.
func startupHooks(hooks ...string) string {
	return `{"hooks":{"SessionStart":[{"matcher":"startup","hooks":[` + strings.Join(hooks, ",") + `]}]}}`
}

// The seconds handed to timeout(1): the hook's own timeout (600 when it declares none), never above the
// instrument's cap (10 here) and never below 1.
func TestEffectiveTimeout(t *testing.T) {
	sb := newSbx(t)
	logPath := filepath.Join(sb.root, "timeout.log")
	// timeout -k 2 <seconds> bwrap ...: record the seconds, then run the rest
	bin := runnerBin(sb, "bin-eff", "echo \"$3\" >> \"$RSDD_SHIM_LOG\"\nshift 3\nexec \"$@\"\n", "cat >/dev/null\n")
	var hooks []string
	for i, to := range []string{``, `,"timeout":3`, `,"timeout":0`, `,"timeout":99`, `,"timeout":10`, `,"timeout":"7"`, `,"timeout":1`, `,"timeout":11`, `,"timeout":9`} {
		hooks = append(hooks, fmt.Sprintf(`{"type":"command","command":"true # %d"%s}`, i, to))
	}
	d := sb.mkTarget("eff", startupHooks(hooks...), nil)
	o := sb.golang(sb.environ("PATH="+bin, "RSDD_SHIM_LOG="+logPath), d)
	if got, want := strings.Join(lines(readFile(t, logPath)), " "), "10 3 1 10 10 7 1 10 9"; got != want || !has(o.stdout, `^state: ok \(9 hook runs, 0 truncated, 0 timed-out\)$`) ||
		!has(o.stdout, `^aggregate: 0 chars \(budget < 8000\) OK worst-source=startup$`) { // hooks that print nothing still have a worst source
		t.Errorf("seconds handed to timeout: %s; want %s\n%s", got, want, o.stdout)
	}
}

// A hook killed by the timeout counts 0 with a note when it outlived its OWN timeout (declared, and not above the
// instrument's cap: equal to it is still its own); otherwise only the instrument's cap was hit and it is degraded.
func TestTimeoutMeaning(t *testing.T) {
	for _, rc := range []string{"124", "137"} {
		sb := newSbx(t)
		bin := runnerBin(sb, "bin-to", "exit "+rc+"\n", "cat >/dev/null\n")
		d := sb.mkTarget("to", startupHooks(
			`{"type":"command","command":"a","timeout":10}`, `{"type":"command","command":"b","timeout":11}`,
			`{"type":"command","command":"c"}`, `{"type":"command","command":"d","timeout":9}`), nil)
		o := sb.golang(sb.environ("PATH="+bin), d)
		for _, re := range []string{
			`^hook\[1\] chars=0 status=timed-out\(hook timeout 10s\) cmd=a$`,
			`^hook\[2\] chars=n/a status=degraded\(timeout 10s: this script's cap; the hook allows 11s\) cmd=b$`,
			`^hook\[3\] chars=n/a status=degraded\(timeout 10s: this script's cap; the hook allows 600s\) cmd=c$`,
			`^hook\[4\] chars=0 status=timed-out\(hook timeout 9s\) cmd=d$`,
			`^aggregate\[startup\]: 0 chars \(budget < 8000\) OK \(partial: 2 degraded\)$`,
			`^state: degraded \(2 of 4 hook runs could not be measured; 2 timed-out\)$`,
		} {
			if !has(o.stdout, re) {
				t.Errorf("timeout exit %s: no line /%s/ in\n%s", rc, re, o.stdout)
			}
		}
	}
}

// TRUNCATED is a field OVER 10,000 characters, each field on its own: exactly 10,000 is kept whole.
func TestFieldCapBoundary(t *testing.T) {
	sb := newSbx(t)
	// the hook command is bwrap's last argument, `<shape>:<characters>`
	body := "cat >/dev/null\nfor a in \"$@\"; do c=$a; done\nx=$(head -c \"${c#*:}\" /dev/zero | tr '\\0' a)\ncase \"$c\" in\n" +
		"plain:*) printf %s \"$x\" ;;\nctx:*) printf '{\"hookSpecificOutput\":{\"additionalContext\":\"%s\"}}' \"$x\" ;;\n" +
		"msg:*) printf '{\"systemMessage\":\"%s\"}' \"$x\" ;;\nesac\n"
	bin := runnerBin(sb, "bin-cap", "shift 3\nexec \"$@\"\n", body)
	var hooks []string
	for _, c := range []string{"plain:10000", "plain:10001", "ctx:10000", "ctx:10001", "msg:10000", "msg:10001"} {
		hooks = append(hooks, `{"type":"command","command":"`+c+`"}`)
	}
	o := sb.golang(sb.environ("PATH="+bin), sb.mkTarget("cap", startupHooks(hooks...), nil))
	for _, re := range []string{
		`^hook\[1\] chars=10000 status=ok cmd=plain:10000$`, `^hook\[2\] chars=10001 status=TRUNCATED cmd=plain:10001$`,
		`^hook\[3\] chars=10000 status=ok cmd=ctx:10000$`, `^hook\[4\] chars=10001 status=TRUNCATED cmd=ctx:10001$`,
		`^hook\[5\] chars=10000 status=ok cmd=msg:10000$`, `^hook\[6\] chars=10001 status=TRUNCATED cmd=msg:10001$`,
		`^state: ok \(6 hook runs, 3 truncated, 0 timed-out\)$`,
	} {
		if !has(o.stdout, re) {
			t.Errorf("no line /%s/ in\n%s", re, o.stdout)
		}
	}
}
