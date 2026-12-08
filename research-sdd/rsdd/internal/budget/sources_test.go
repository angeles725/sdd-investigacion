package budget

import (
	"strings"
	"testing"
)

// The per-source and overall aggregate lines over several sources, and what the sandbox's throwaway copy holds,
// through stand-in `timeout` and `bwrap` scripts: the cases run on a runner with no usable bwrap too (the
// sandbox-bound goldens skip there), so they are what keeps the source loop and the copy covered by the mutation
// run (kit issue #2756, CI teeth of PR #2942).

// srcBin is a PATH whose timeout exits 124 for a command named deg* (a hook that hits the script's cap) and
// whose bwrap answers by the hook command, its last argument: plain:<n> prints n characters, mark prints the first two
// characters of hooks/m in the throwaway copy of .claude (bwrap's ninth argument, the source of the second bind).
func srcBin(sb *sbx) string {
	return runnerBin(sb, "bin-src",
		"for a in \"$@\"; do c=$a; done\ncase \"$c\" in deg*) exit 124 ;; esac\nshift 3\nexec \"$@\"\n",
		"cat >/dev/null\nfor a in \"$@\"; do c=$a; done\ncase \"$c\" in\nplain:*) head -c \"${c#*:}\" /dev/zero | tr '\\0' a ;;\nmark) cut -c1-2 \"$9/hooks/m\" | head -1 | tr -d '\\n' ;;\nesac\n")
}

// sourceHooks is a settings.json with one matcher per source and one command hook per command.
func sourceHooks(bySource [][2]string) string {
	var groups []string
	for _, s := range sources {
		var hooks []string
		for _, e := range bySource {
			if e[0] == s {
				hooks = append(hooks, `{"type":"command","command":"`+e[1]+`"}`)
			}
		}
		if len(hooks) > 0 {
			groups = append(groups, `{"matcher":"`+s+`","hooks":[`+strings.Join(hooks, ",")+`]}`)
		}
	}
	return `{"hooks":{"SessionStart":[` + strings.Join(groups, ",") + `]}}`
}

// A source with every hook measured prints no "partial" note; a degraded one prints its count; the overall line names
// the degraded sources in order and joined by a comma, and its worst source is the FIRST one with the largest total.
func TestAggregateLinesPerSource(t *testing.T) {
	sb := newSbx(t)
	bin := srcBin(sb)
	d := sb.mkTarget("agg", sourceHooks([][2]string{
		{"startup", "deg1"}, {"startup", "plain:5"}, {"resume", "plain:5"}, {"clear", "plain:3"}, {"fork", "deg2"},
	}), nil)
	o := sb.golang(sb.environ("PATH="+bin), d)
	for _, re := range []string{
		`^aggregate\[startup\]: 5 chars \(budget < 8000\) OK \(partial: 1 degraded\)$`,
		`^aggregate\[resume\]: 5 chars \(budget < 8000\) OK$`,
		`^aggregate\[clear\]: 3 chars \(budget < 8000\) OK$`,
		`^aggregate\[fork\]: 0 chars \(budget < 8000\) OK \(partial: 1 degraded\)$`,
		`^aggregate: 5 chars \(budget < 8000\) OK \(partial: 2 degraded in startup,fork\) worst-source=startup$`,
		`^state: degraded \(2 of 5 hook runs could not be measured; 0 timed-out\)$`,
	} {
		if !has(o.stdout, re) {
			t.Errorf("no line /%s/ in\n%s", re, o.stdout)
		}
	}
}

// A later source with a larger total takes over as the worst one; a later tie does not.
func TestWorstSourceTakesTheFirstLargest(t *testing.T) {
	sb := newSbx(t)
	bin := srcBin(sb)
	d := sb.mkTarget("worst", sourceHooks([][2]string{{"startup", "plain:3"}, {"resume", "plain:5"}, {"clear", "plain:5"}}), nil)
	o := sb.golang(sb.environ("PATH="+bin), d)
	for _, re := range []string{
		`^aggregate: 5 chars \(budget < 8000\) OK worst-source=resume$`,
		`^state: ok \(3 hook runs, 0 truncated, 0 timed-out\)$`,
	} {
		if !has(o.stdout, re) {
			t.Errorf("no line /%s/ in\n%s", re, o.stdout)
		}
	}
}

// The hook sees a throwaway copy of <target>/.claude: its hooks directory is in it (the script's first line, "#!", is read back).
func TestSandboxCopyHoldsTheClaudeDir(t *testing.T) {
	sb := newSbx(t)
	bin := srcBin(sb)
	d := sb.mkTarget("copy", sourceHooks([][2]string{{"startup", "mark"}}), map[string]string{"m": "echo hi\n"})
	o := sb.golang(sb.environ("PATH="+bin), d)
	if re := `^hook\[1\] chars=2 status=ok cmd=mark$`; !has(o.stdout, re) {
		t.Errorf("no line /%s/ in\n%s", re, o.stdout)
	}
}
