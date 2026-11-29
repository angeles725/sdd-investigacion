// Package budget owns the rsdd commands for session-context budget measurement.
//
// session.go is the port of research-sdd/toolbelt/verify-session-budget.sh (kit issues #2129 and #2174):
//
//	rsdd budget session [--toolbelt DIR] [--harness claude|pi|both] <target-dir>
//
// It measures what a target's SessionStart hooks (Claude Code) or its pi / gentle-shell extensions hand to the
// model, against the 10,000-character per-field cap and the kit's < 8,000-character budget. Hooks are run in a
// bubblewrap sandbox, never against the live tree. The bash shim passes `--toolbelt <its own directory>`: the
// pi helper lib/session-budget-pi.mjs (JavaScript on purpose: it loads TypeScript extensions through node) and
// the default kit are found from it; run directly, the toolbelt is the one of the resolved kit (core/kit).
// The legacy output, exit codes and typed states are reproduced byte for byte; testdata/legacy holds the frozen
// script and differential_test.go compares the two over hand-built targets.
//
// Deliberate differences from the script, each pinned by a test (settings_test.go, count_test.go,
// session_test.go):
//
//   - jq is not needed: settings.json and the hook output are parsed in Go, so the script's
//     `state: degraded (jq unavailable; no hook was run)` has no equivalent.
//   - The characters of a plain-text hook are counted in Go (code points; bytes that are not valid UTF-8 are not
//     counted, as `wc -m` does), so the script's locale probe and its `degraded(no-utf8-locale ...)` do not exist.
//   - settings.json must be exactly one JSON object (the script's jq judged the last of a stream of values), and a
//     hook whose stdout is several concatenated JSON values is counted as plain text.
//   - A SessionStart or hooks value that is not an array selects nothing (jq iterated the values of an object).
//   - Matcher regular expressions use Go's RE2, not jq's Oniguruma: ordinary patterns agree, lookaround does not
//     compile here and degrades the run. The text after "cannot select SessionStart hooks for source <s>: " is
//     this program's own error text, not jq's.
//   - A non-string additionalContext or systemMessage is measured as compact JSON with the number's source
//     spelling kept (jq writes 1E2 as 1E+2); a JSON stdout with a lone-surrogate escape, which jq rejects, is
//     decoded with U+FFFD instead of being counted as plain text.
//   - A hookSpecificOutput that is not an object counts 0 without the script's stray `[: integer expression
//     expected` line on stderr.
//   - A timeout or settings value written with a leading zero is read as decimal; a number too large for int is
//     ignored (the script's bash arithmetic would have failed).
//   - `mktemp`'s own complaint on stderr when the temp dir cannot be created is not reproduced; the typed
//     `state: degraded (cannot create a temp dir)` line on stdout is.
//   - The glob order of .claude entries is bytewise (the script's followed the caller's collation).
//   - The SessionStart payload on a hook's stdin is encoded JSON: a quote, a backslash or a control character in
//     the target path is escaped (the script pasted the path between quotes, so the payload was invalid JSON or
//     named another path). An ordinary path gives the same bytes (kit issue #2455, payload_test.go).
//   - A hook whose output cannot be captured is `degraded(capture: cannot create the output file)` or
//     `degraded(capture: cannot read the output file)`. The script counted an unreadable capture, and a `wc -m`
//     that failed after its locale probe, as `chars=0 status=ok`; the count here is in process, so there is no wc
//     to fail (kit issue #2455, payload_test.go).
//   - The Claude report carries `mixed[<source>]:` and `mixed:` lines, and the pi report one `mixed:` line, which
//     the script never printed: what the hooks hand the model when some of them fail (kit issue #2756, mixed.go).
//     Every other line is unchanged. The differential tests remove these lines through one helper; the goldens
//     and mixed*_test.go pin them.
//
// See docs/adding-a-command.md.
package budget

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/kit"
)

const (
	hookCap     = 10000 // characters Claude Code keeps of one hook field
	sessionCap  = 8000  // the kit budget for SessionStart in total
	usageLine   = "usage: verify-session-budget.sh [--harness claude|pi|both] <target-dir>"
	defaultHook = 60
)

// RunSession is the `budget session` command.
func RunSession(args []string, s cli.Stdio) int {
	toolbelt := ""
	if len(args) >= 2 && args[0] == "--toolbelt" {
		toolbelt, args = args[1], args[2:]
	}
	harness := "claude"
	if len(args) > 0 && args[0] == "--harness" {
		v := ""
		if len(args) > 1 {
			v = args[1]
		}
		switch v {
		case "claude", "pi", "both":
			harness, args = v, args[2:]
		default:
			fmt.Fprintln(s.Err, usageLine)
			return cli.ExitUsage
		}
	}
	if len(args) != 1 || args[0] == "" {
		fmt.Fprintln(s.Err, usageLine)
		return cli.ExitUsage
	}
	dir := args[0]
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(s.Cwd, dir)
	}
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		fmt.Fprintln(s.Err, usageLine)
		return cli.ExitUsage
	}
	target, err := filepath.EvalSymlinks(dir)
	if err != nil {
		fmt.Fprintln(s.Err, usageLine)
		return cli.ExitUsage
	}
	m := &meter{env: env{s}, out: s.Out, target: target, toolbelt: toolbelt}
	m.toCap = defaultHook
	if v := s.Env("RSDD_BUDGET_HOOK_TIMEOUT"); allDigits(v) && v != "0" {
		if n, ok := atoiOr(v); ok {
			m.toCap = n
		}
	}
	switch harness {
	case "both":
		m.claude()
		m.pi()
		m.say("%s", piMixedLine())
	case "pi":
		m.pi()
		m.say("%s", piMixedLine())
	default:
		m.claude()
	}
	return cli.ExitOK
}

// meter is one measurement run.
type meter struct {
	env
	out      io.Writer
	target   string
	toolbelt string
	toCap    int
}

func (m *meter) say(format string, a ...any) { fmt.Fprintf(m.out, format+"\n", a...) }

func verdict(total int) string {
	if total >= sessionCap {
		return "OVER BUDGET"
	}
	return "OK"
}

// tmpRoot is where `mktemp -d` puts a directory: $TMPDIR, else /tmp.
func (m *meter) tmpRoot() string {
	if t := m.s.Env("TMPDIR"); t != "" {
		return t
	}
	return "/tmp"
}

// toolbeltDir is the directory holding lib/session-budget-pi.mjs: the flag, else the resolved kit's.
func (m *meter) toolbeltDir() string {
	if m.toolbelt != "" {
		return m.toolbelt
	}
	if p, _, err := kit.ResolveKitScript("toolbelt/lib/session-budget-pi.mjs", kit.Getenv(m.s.Env)); err == nil {
		return filepath.Dir(filepath.Dir(p))
	}
	return ""
}

// claude is the default harness: the SessionStart hooks of <target>/.claude/settings.json, per source.
func (m *meter) claude() {
	m.say("verify-session-budget: %s", m.target)
	settings := filepath.Join(m.target, ".claude", "settings.json")
	if fi, err := os.Stat(settings); err != nil || !fi.Mode().IsRegular() {
		m.say("state: absent-input (no %s)", settings)
		return
	}
	data, err := os.ReadFile(settings)
	doc, ok := parseSettings(data)
	if err != nil || !ok {
		m.say("state: degraded (settings.json is not a readable JSON object; no hook was run)")
		return
	}
	work, err := os.MkdirTemp(m.tmpRoot(), "tmp.")
	if err != nil {
		m.say("state: degraded (cannot create a temp dir)")
		return
	}
	defer os.RemoveAll(work)

	streams := map[string][]record{}
	anyrec := false
	for _, src := range sources {
		stream, err := selectHooks(doc, src)
		if err != nil {
			m.say("state: degraded (cannot select SessionStart hooks for source %s: %s); no hook was run", src, err)
			return
		}
		streams[src] = splitRecords(stream)
		if stream != "" {
			anyrec = true
		}
	}
	if !anyrec {
		m.say("state: empty-input (no SessionStart command hook matches startup, resume, clear, compact or fork in %s)", settings)
		return
	}

	h := &hookRunner{meter: m, work: work}
	h.probe()

	worstTotal, worstSrc := -1, ""
	mixed := newMixedWorst()
	ndegAll, ntoAll, nhooksAll, ntruncAll := 0, 0, 0, 0
	degSrcs := ""
	for _, src := range sources {
		recs := streams[src]
		if len(recs) == 0 {
			m.say("source %s: (no matching SessionStart hooks)", src)
			continue
		}
		m.say("source %s:", src)
		h.prep()
		n, total, ndeg := 0, 0, 0
		var rds []reading
		seen := map[string]bool{}
		for _, rec := range recs {
			if seen[rec.cmd] {
				continue
			}
			seen[rec.cmd] = true
			n++
			nhooksAll++
			line, chars, kind := h.run(src, rec.cmd, rec.decl)
			shown := strings.ReplaceAll(rec.cmd, "\n", " \\n ")
			if kind == kindDeg {
				m.say("hook[%d] chars=n/a status=%s cmd=%s", n, line, shown)
				ndeg++
				rds = append(rds, reading{name: hookName(rec.cmd), deg: true})
				continue
			}
			m.say("hook[%d] chars=%d status=%s cmd=%s", n, chars, line, shown)
			total += chars
			rds = append(rds, reading{name: hookName(rec.cmd), chars: chars})
			if kind == kindTrunc {
				ntruncAll++
			}
			if kind == kindZero {
				ntoAll++
			}
		}
		partial := ""
		if ndeg > 0 {
			partial = fmt.Sprintf(" (partial: %d degraded)", ndeg)
		}
		m.say("aggregate[%s]: %d chars (budget < %d) %s%s", src, total, sessionCap, verdict(total), partial)
		ms := mixedOf(src, rds)
		m.say("%s", ms.line)
		mixed.add(src, ms)
		ndegAll += ndeg
		if ndeg > 0 {
			if degSrcs != "" {
				degSrcs += ","
			}
			degSrcs += src
		}
		if total > worstTotal {
			worstTotal, worstSrc = total, src
		}
	}
	partial := ""
	if ndegAll > 0 {
		partial = fmt.Sprintf(" (partial: %d degraded in %s)", ndegAll, degSrcs)
	}
	m.say("aggregate: %d chars (budget < %d) %s%s worst-source=%s", worstTotal, sessionCap, verdict(worstTotal), partial, worstSrc)
	m.say("%s", mixed.line(ndegAll))
	if ndegAll > 0 {
		m.say("state: degraded (%d of %d hook runs could not be measured; %d timed-out)", ndegAll, nhooksAll, ntoAll)
	} else {
		m.say("state: ok (%d hook runs, %d truncated, %d timed-out)", nhooksAll, ntruncAll, ntoAll)
	}
}
