package sweep

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/hookenv"
)

// The frozen hook scripts print their whole context; the port holds it to the hook's declared share (kit issue
// #2944). The differentials compare the port with the frozen script, so a frozen context that is over the share is
// cut here as the port cuts it, and one at or under the share is compared byte for byte, untouched. A fixture's paths
// are long (a temp directory), so some of its contexts are over a share the real fleet's are under; the cut itself
// is pinned by hookshare_test.go.
func legacyCapped(t testing.TB, r result, h hookenv.Hook, header string, pin int, rerun string) result {
	t.Helper()
	var env struct {
		H struct {
			Event string `json:"hookEventName"`
			Ctx   string `json:"additionalContext"`
		} `json:"hookSpecificOutput"`
	}
	if r.rc != 0 || json.Unmarshal([]byte(r.out), &env) != nil || hookenv.Width(env.H.Ctx) <= hookenv.Share(h) {
		return r
	}
	rest, ok := strings.CutPrefix(env.H.Ctx, header+"\n")
	if !ok {
		t.Fatalf("the frozen hook does not start with %q:\n%s", header, env.H.Ctx)
	}
	var b bytes.Buffer
	hookenv.WriteSessionStart(&b, hookenv.Cap{Limit: hookenv.Share(h), Pin: pin, Rerun: rerun}.Context(header, rest))
	r.out = b.String()
	return r
}

func cappedRetros(t testing.TB, r result) result {
	return legacyCapped(t, r, hookenv.HookRetros, hookHeader, retrosPinned, retrosRerun)
}

func cappedAudits(t testing.TB, r result) result {
	return legacyCapped(t, r, hookenv.HookAudits, auditsHookHeader, auditsPinned, auditsRerun)
}

func cappedBT(t testing.TB, r result) result {
	return legacyCapped(t, r, hookenv.HookBreakthroughs, btHookHeader, btPinned, btRerun)
}
