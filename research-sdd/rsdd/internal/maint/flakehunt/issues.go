package flakehunt

import (
	"fmt"
	"os"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/kitmaint"
)

// listQuery is the jq program of `gh issue list`: one `<number>\t<title>` line per open issue.
const listQuery = `.[] | "\(.number)\t\(.title)"`

// fileIssues prints (dry) or runs (apply) the `gh issue create|comment` per flaky or broken suite and returns the
// exit code: rc as given, or 2 when anything could not be filed. gh runs in the repo, so it targets that checkout's
// remote; an open issue whose title starts with `flake: <suite file> ` is commented on, never duplicated, and a
// failed search files nothing in apply mode. Dry mode never reaches the mutating call.
func (h *hunter) fileIssues(t tally, rc int) int {
	apply := h.p.o.fileMode == "apply"
	haveGH := len(kitmaint.MissingDeps(h.env, h.s.Cwd, "gh")) == 0
	if !haveGH && apply {
		fmt.Fprintf(h.s.Err, "degraded: %s: gh not found; --file-issues=apply cannot file anything\n", tool)
		return exitDegraded
	}
	run := &kitmaint.Runner{Env: h.env, Cwd: h.s.Cwd, Now: h.s.Clock, Getenv: h.s.Env}
	loc := utf8Locale(h.s.Env)
	for _, s := range t.issues {
		base := s[strings.LastIndex(s, "/")+1:]
		if !filenameSafe(base) {
			fmt.Fprintf(h.s.Err, "degraded: %s: suite name '%s' is not filename-safe; not filing\n", tool, base)
			rc = exitDegraded
			continue
		}
		existing, checked := "", haveGH
		if haveGH {
			res := run.Gh(h.p.repo, "issue", "list", "--state", "open", "--search", base+" in:title", "--limit", "100", "--json", "number,title", "-q", listQuery)
			if res.OK() {
				existing = findExisting(res.Out, base)
			} else if apply {
				fmt.Fprintf(h.s.Err, "degraded: %s: gh issue search failed for %s; nothing filed for it\n", tool, base)
				rc = exitDegraded
				continue
			} else {
				checked = false
			}
		}
		body := h.p.out + "/issue-" + base + ".md"
		_ = os.WriteFile(body, []byte(h.issueBody(s, t.kind[s])), 0o666)
		cmd := h.issueCommand(s, base, existing, body)
		if !apply {
			fmt.Fprint(h.s.Out, "would run: "+quoteAll(cmd, loc))
			if !checked {
				fmt.Fprint(h.s.Out, "# dedupe not checked: gh unavailable or search failed")
			}
			fmt.Fprintln(h.s.Out)
			continue
		}
		fmt.Fprintln(h.s.Out, "running: "+quoteAll(cmd, loc))
		res := run.Gh(h.p.repo, cmd[1:]...)
		fmt.Fprint(h.s.Out, res.Out)
		fmt.Fprint(h.s.Err, res.Err)
		if !res.OK() {
			fmt.Fprintf(h.s.Err, "degraded: %s: gh failed for %s\n", tool, base)
			rc = exitDegraded
		}
	}
	return rc
}

// issueBody is the text of an issue (and of its comment): what was found and where the evidence is.
func (h *hunter) issueBody(suite, kind string) string {
	prove := 0
	if h.p.o.prove {
		prove = 1
	}
	b := fmt.Sprintf("Load %s found by kit-flake-hunt (kit issue #2209).\n\nsuite: %s\nclassification: %s\nfailed: %d/%s runs under load=%s (prove-teeth=%d)\nfirst failing line: %s\nresults: %s/results.tsv\n",
		kind, suite, kind, h.fails[suite], h.p.o.runs, h.p.load, prove, h.first[suite], h.p.out)
	if h.p.o.evidence != "" {
		b += "evidence: " + h.p.o.evidence + "\n"
	}
	return b
}

// issueCommand is the gh call for a suite: a comment on the existing issue, else a new `type:bug` issue.
func (h *hunter) issueCommand(suite, base, existing, body string) []string {
	if existing != "" {
		return []string{"gh", "issue", "comment", existing, "--body-file", body}
	}
	return []string{"gh", "issue", "create", "--title", fmt.Sprintf("flake: %s failed %d/%s under CPU load", base, h.fails[suite], h.p.o.runs),
		"--label", "type:bug", "--body-file", body}
}

// quoteAll is `printf '%q ' "${cmd[@]}"`: every word quoted and followed by a space.
func quoteAll(cmd []string, utf8 bool) string {
	var b strings.Builder
	for _, w := range cmd {
		b.WriteString(quote(w, utf8) + " ")
	}
	return b.String()
}

// filenameSafe is the case `*[!A-Za-z0-9._-]*`: only those bytes (an empty name passes).
func filenameSafe(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(letterOrDigit(c) || c == '.' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}

// findExisting is the number of the first listed issue whose title starts with `flake: <base> ` (a search hit is not
// a match). Each line is read as `IFS=$'\t' read -r num title`: leading tabs dropped, the first run of tabs separates
// the fields, and the title loses its trailing tabs.
func findExisting(listing, base string) string {
	for _, line := range strings.Split(listing, "\n") {
		num, title, _ := strings.Cut(strings.TrimLeft(line, "\t"), "\t")
		if strings.HasPrefix(strings.Trim(title, "\t"), "flake: "+base+" ") {
			return num
		}
	}
	return ""
}
