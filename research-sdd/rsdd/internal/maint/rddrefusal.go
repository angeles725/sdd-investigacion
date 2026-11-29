package maint

import (
	"slices"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/kitmaint"
)

// sizeRefusals are the provider codes that say the candidate does not fit the reviewer context (kit issue #2870).
// A retry of the same candidate cannot succeed: the remedy is a smaller slice.
var sizeRefusals = []string{"lens_context_budget_exceeded"}

const sizeHint = "deliver this change as smaller slices and review each one; a retry of the same candidate cannot succeed"

// Bounds, in characters, of the provider text shown inside a typed line.
const (
	refusalCodeMax = 80
	refusalTextMax = 400
	refusalDocMax  = 300
)

// refused reports a START answer that carries no continuation, so nothing was started. It reads the shapes the
// provider answers in: the failure envelope (gentle-ai.review-integration.failure: code, message, optional cause) and
// the older refused answer (action, reason_code). Any other object is shown as itself, cut short.
// A size refusal is its own state, rdd-too-large (exit 16); every other one stays rdd-start-error (exit 14).
func (st *starter) refused(doc *obj) error {
	field := func(key string, max int) string {
		s, _ := doc.get(key).(string)
		return kitmaint.OneLine(s, max)
	}
	action, code := field("action", refusalCodeMax), field("code", refusalCodeMax)
	if code == "" {
		code = field("reason_code", refusalCodeMax)
	}
	detail := ""
	if msg := field("message", refusalTextMax); msg != "" {
		detail = ": " + msg
	}
	if cause := field("cause", refusalTextMax); cause != "" {
		detail += " (cause: " + cause + ")"
	}
	if slices.Contains(sizeRefusals, code) {
		st.say("rdd-too-large", code+detail)
		st.say("hint", sizeHint)
		return &exit{rddTooLarge}
	}
	var named []string
	if action != "" {
		named = append(named, "action="+action)
	}
	if code != "" {
		named = append(named, "reason="+code)
	}
	what := strings.Join(named, " ")
	if what == "" && detail == "" {
		what, detail = "unrecognised answer", ": "+kitmaint.OneLine(pyDumps(doc), refusalDocMax)
	} else if what == "" {
		what = "no reason code"
	}
	return st.bad("START did not start a review (" + what + ")" + detail)
}
