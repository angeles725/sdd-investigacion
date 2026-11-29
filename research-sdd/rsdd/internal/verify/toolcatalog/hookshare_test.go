package toolcatalog

import (
	"strconv"
	"strings"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/hookenv"
)

// The compact drift report is held to the hook's declared share of the SessionStart budget (kit issue #2944), the
// one table of core/hookenv/shares.go, and not to a limit of its own: an oversize report is cut to the share keeping
// its Summary line (the typed counts), the pointer and the command that prints the whole output; --full is not cut.
func TestHookDriftContextIsHeldToItsShare(t *testing.T) {
	t.Parallel()
	share := hookenv.Share(hookenv.HookToolCatalog)
	tools := numbered("tool", 300)
	ctx := driftContext(t, locales[0], tools)
	if w := hookenv.Width(ctx); w > share {
		t.Errorf("the drift context is %d wide, share %d", w, share)
	}
	n := strconv.Itoa(len(tools))
	if !strings.Contains(ctx, "\n"+summary(n, "0", n)+"\n") || !strings.HasSuffix(ctx, "\n"+hookFullList) || !strings.Contains(ctx, "`"+hookRerun+"`") {
		t.Errorf("the Summary line, the pointer or the rerun command was cut:\n%s", ctx)
	}
	if full := driftContext(t, locales[0], tools, "--full"); hookenv.Width(full) <= share || strings.Contains(full, "line(s) dropped") {
		t.Errorf("--full is cut or short: %d wide", hookenv.Width(full))
	}
}
