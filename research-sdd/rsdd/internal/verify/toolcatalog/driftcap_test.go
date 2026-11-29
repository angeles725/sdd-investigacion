package toolcatalog

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/hookenv"
)

// The drift context of the hook is capped at the hook's share of the SessionStart budget (kit issue #2773): the two
// reproductions of the issue (many names, one huge name), in ASCII and multibyte, through the real check.

const driftNote = "… 0 line(s) dropped, 1 line(s) clipped to fit the SessionStart budget — run `rsdd verify tool-catalog` for the full output"

func numbered(prefix string, n int) []string {
	names := make([]string, n)
	for i := range names {
		names[i] = fmt.Sprintf("%s-%03d", prefix, i)
	}
	return names
}

// driftContext runs the hook over a kit whose log names tools and whose registry catalogs none.
func driftContext(t *testing.T, loc string, tools []string, args ...string) string {
	t.Helper()
	dir := kit(t, files(logOf(tools...), regHead))
	o := runGo(dir, loc, RunHook, append([]string{dir}, args...)...)
	if o.code != 0 || o.stderr != "" {
		t.Fatalf("exit %d, stderr %q", o.code, o.stderr)
	}
	return contextOf(t, o.stdout)
}

func TestHookDriftContextIsCapped(t *testing.T) {
	t.Parallel()
	for name, tools := range map[string][]string{
		"300 names":               numbered("tool", 300),
		"one 5,000-byte name":     {strings.Repeat("x", 5000)},
		"120 multibyte names":     numbered("herramienta-ñandú", 120),
		"one huge multibyte name": {strings.Repeat("ñ", 2500)},
		"astral names":            numbered("🔧🔧🔧", 200),
	} {
		for _, loc := range locales {
			ctx := driftContext(t, loc, tools)
			if w := hookenv.Width(ctx); w > hookenv.FailureCap || utf8.RuneCountInString(ctx) > hookenv.FailureCap {
				t.Errorf("%s [%s]: the drift context is %d units (%d characters) wide, cap %d", name, loc, w, utf8.RuneCountInString(ctx), hookenv.FailureCap)
			}
			if !utf8.ValidString(ctx) || strings.ContainsRune(ctx, utf8.RuneError) {
				t.Errorf("%s [%s]: the cut split a character: %q", name, loc, ctx)
			}
			n := strconv.Itoa(len(tools))
			lines := strings.Split(ctx, "\n")
			if len(lines) != 5 || lines[0] != hookDriftHeader || lines[2] != driftNote || lines[3] != summary(n, "0", n) || lines[4] != hookFullList {
				t.Errorf("%s [%s]: not header, collapsed line, note, Summary and pointer:\n%s", name, loc, ctx)
				continue
			}
			first := []rune(tools[0])
			if lead := "WARN  installed-but-not-cataloged (" + n + "): " + string(first[:min(len(first), 20)]); !strings.HasPrefix(lines[1], lead) {
				t.Errorf("%s [%s]: the collapsed line lost its count or its first name: %q", name, loc, lines[1])
			}
			if !strings.HasSuffix(lines[1], " — add a tool-registry.md row each (propose-never-apply).") {
				t.Errorf("%s [%s]: the collapsed line lost its end: %q", name, loc, lines[1])
			}
		}
	}
}

// A context that fills the cap exactly is the uncapped one, byte for byte; one character more and it is cut. The
// width is counted in characters: a multibyte name passes whole long after its bytes outgrew the cap.
func TestHookDriftCapBoundaryIsExact(t *testing.T) {
	t.Parallel()
	whole := func(name string) string {
		return hookDriftHeader + "\n" + fmt.Sprintf(hookCollapsedFmt, 1, name) + "\n" + summary("1", "0", "1") + "\n" + hookFullList
	}
	fixed := hookenv.Width(whole(""))
	for _, ch := range []string{"x", "ñ", "深"} {
		fits := strings.Repeat(ch, hookenv.FailureCap-fixed)
		if got := driftContext(t, "C.UTF-8", []string{fits}); got != whole(fits) {
			t.Errorf("%q: a context of exactly the cap (%d bytes) was changed: width %d\n%s", ch, len(whole(fits)), hookenv.Width(got), got)
		}
		over := driftContext(t, "C.UTF-8", []string{fits + ch})
		if w := hookenv.Width(over); w > hookenv.FailureCap || !strings.Contains(over, "\n"+driftNote+"\n") {
			t.Errorf("%q: one character over the cap was not cut: width %d\n%s", ch, w, over)
		}
	}
}

// --full is the whole report on request (the capped context names how to see it): never cut.
func TestHookDriftFullIsNeverCapped(t *testing.T) {
	t.Parallel()
	ctx := driftContext(t, "C", numbered("tool", 300), "--full")
	if n := strings.Count(ctx, "\n"+notCatalogedWarn); n != 300 || strings.Contains(ctx, "clipped to fit") {
		t.Errorf("--full shows %d of 300 WARN lines, or carries the cap note", n)
	}
}

// Lines that do not fit are dropped with their exact count, and the Summary and the pointer still close the context.
func TestHookDriftCapCountsDroppedLines(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	const others = 30
	for i := 0; i < others; i++ {
		fmt.Fprintf(&out, "WARN  another check, line %02d: %s\n", i, strings.Repeat("y", 100))
	}
	out.WriteString(warn("typst") + "\n" + warn("bkcrack") + "\n\n" + summary("4", "2", "2"))
	ctx := contextOfOutput(t, hookRun(printing(out.String(), 0)))
	lines := strings.Split(ctx, "\n")
	if w := hookenv.Width(ctx); w > hookenv.FailureCap || len(lines) < 5 || lines[0] != hookDriftHeader {
		t.Fatalf("width %d, cap %d:\n%s", w, hookenv.FailureCap, ctx)
	}
	m := regexp.MustCompile(`^… ([0-9]+) line\(s\) dropped, 0 line\(s\) clipped to fit the SessionStart budget — run .rsdd verify tool-catalog. for the full output$`).FindStringSubmatch(lines[2])
	if m == nil {
		t.Fatalf("no note on the third line:\n%s", ctx)
	}
	body := others + 3 // the other WARN lines, the collapsed line, the Summary and the pointer
	if shown := len(lines) - 2; m[1] != strconv.Itoa(body-shown) {
		t.Errorf("the note says %s dropped; %d of %d lines are not shown:\n%s", m[1], body-shown, body, ctx)
	}
	if lines[1] != "WARN  another check, line 00: "+strings.Repeat("y", 100) || lines[len(lines)-2] != summary("4", "2", "2") || lines[len(lines)-1] != hookFullList {
		t.Errorf("the first line, the Summary or the pointer is missing:\n%s", ctx)
	}
	if want := fmt.Sprintf(hookCollapsedFmt, 2, "typst, bkcrack"); lines[len(lines)-3] != want {
		t.Errorf("the collapsed line (it fits whole) is %q, want %q", lines[len(lines)-3], want)
	}
}

// Behind another WARN line the collapsed line is still shown, cut in its middle, with its count: it is pinned like
// the Summary and the pointer, so the names are never the line that is dropped.
func TestHookDriftCapKeepsTheCollapsedLineBehindAnotherWarn(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	out.WriteString("WARN  something else entirely\n")
	for _, name := range numbered("tool", 300) {
		out.WriteString(warn(name) + "\n")
	}
	out.WriteString("\n" + summary("300", "0", "300"))
	ctx := contextOfOutput(t, hookRun(printing(out.String(), 0)))
	lines := strings.Split(ctx, "\n")
	if w := hookenv.Width(ctx); w > hookenv.FailureCap || len(lines) != 6 || lines[0] != hookDriftHeader || lines[1] != "WARN  something else entirely" ||
		lines[2] != driftNote || lines[4] != summary("300", "0", "300") || lines[5] != hookFullList {
		t.Fatalf("width %d, cap %d:\n%s", w, hookenv.FailureCap, ctx)
	}
	if !strings.HasPrefix(lines[3], "WARN  installed-but-not-cataloged (300): tool-000, tool-001, ") ||
		!strings.HasSuffix(lines[3], ", tool-299 — add a tool-registry.md row each (propose-never-apply).") {
		t.Errorf("the collapsed line lost its count or an end: %q", lines[3])
	}
	if w := hookenv.Width(ctx); w < hookenv.FailureCap-4 { // the note is reserved two digits wider than it prints
		t.Errorf("the cut wastes room: %d of %d units used", w, hookenv.FailureCap)
	}
}
