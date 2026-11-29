package gate

import (
	"encoding/json"
	"strconv"
)

// assessFailWhy is the degraded text of a gentle-ai assess that exited non-zero: its own first error line, plus our
// hint for the common untracked-files cause (cwd is the worktree the assess ran in).
func assessFailWhy(c mgCmd, cwd string) string {
	errLine := cmdSub(firstLine(c.Stderr, 200))
	hint := ""
	if containsFold(string(c.Stderr), "untracked") {
		hint = " — clean or ignore untracked files in " + cwd + " and retry"
	}
	why := "gentle-ai review assess failed (exit " + strconv.Itoa(c.RC) + ")"
	if errLine != "" {
		why += ": " + errLine
	}
	return why + hint
}

// readAssessment reads the stdout of a successful assess: whether review is due and why, or (why != "") the typed
// reason the answer cannot be trusted. A not-due answer must carry a reason the gate knows; it never guesses.
func readAssessment(stdout string) (due bool, reason, why string) {
	vals, ok := jqStream(stdout)
	if !hookReadable(vals, ok) { // `jq -e .`
		return false, "", "assess output is unparseable JSON"
	}
	schema := jqEach(vals, jqOptKey("schema"))
	if schema != "gentle-ai.review-assessment/v1" {
		if schema == "" {
			schema = "<none>"
		}
		return false, "", "unexpected assess schema: " + schema
	}
	rawDue := jqEach(vals, func(v json.RawMessage) (string, bool) {
		f, ok := jqIndex(v, "review_due")
		if !ok {
			return "", false
		}
		if jqType(f) == "boolean" {
			return jqRaw(f), true
		}
		return "invalid", true
	})
	if rawDue != "true" && rawDue != "false" {
		return false, "", "assess review_due is missing or not a boolean"
	}
	reason = jqEach(vals, jqOptKey("review_due_reason"))
	if reason == "" {
		return false, "", "assess review_due_reason is missing"
	}
	if rawDue == "true" {
		return true, reason, ""
	}
	switch reason {
	case "passive", "already_reviewed", "under_budget":
		return false, reason, ""
	}
	return false, "", "unknown not-due reason from gentle-ai: " + reason + " (refusing to guess)"
}
