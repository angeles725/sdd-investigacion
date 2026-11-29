package hookenv

import (
	"slices"
	"strings"
	"testing"
)

// shareMargin is the room the declared shares must leave under the budget: the mixed worst case measured 106
// characters of margin before shares existed (kit issue #2756), so a bound with less than half of that is no better
// than the reading it replaces.
const shareMargin = 50

// measuredNormal are the normal success-path contexts of the hooks on the real fleet, measured on 2026-11-29 with the
// advice block of the retro hook as one line (kit issue #2756; 2,162 characters with the five-line block): a context
// that shows more than its share is cut, so each share must hold these whole. The skill-drift hook read 384 on a
// stale checkout the same day.
var measuredNormal = map[Hook]int{
	HookRetros: 1939, HookRegistry: 1155, HookAudits: 672, HookBreakthroughs: 594,
	HookKitClean: 447, HookTools: 308, HookToolCatalog: 326, HookSkillDrift: 384,
}

func hookNames(hs []Hook) []string {
	names := make([]string, len(hs))
	for i, h := range hs {
		names[i] = string(h)
	}
	slices.Sort(names)
	return names
}

// The table names exactly the hooks .claude/settings.json registers and the failure path caps: a ninth hook with no
// share, or a share for a hook that is gone, turns this red instead of leaving the bound short.
func TestSharesAreTheRegisteredHooks(t *testing.T) {
	reg := registeredHooks(t)
	slices.Sort(reg)
	if got := hookNames(Hooks()); !slices.Equal(got, reg) {
		t.Fatalf("shares for %v, hooks registered: %v", got, reg)
	}
	for _, h := range Hooks() {
		if _, ok := cappedHooks[string(h)]; !ok {
			t.Errorf("%s has a share but its failure path is not capped", h)
		}
	}
}

// The mixed worst case, any subset of the hooks failing, is the sum of max(share, FailureCap) and is a bound: it holds
// whatever the hooks print, because every one of them is cut to its share.
func TestSharesFitTheSessionBudget(t *testing.T) {
	sum := 0
	for _, h := range Hooks() {
		if Share(h) < FailureCap {
			t.Errorf("%s: share %d is below FailureCap %d, which it costs anyway", h, Share(h), FailureCap)
		}
		sum += max(Share(h), FailureCap)
	}
	if sum != Bound() {
		t.Errorf("Bound() = %d, the sum of max(share, FailureCap) is %d", Bound(), sum)
	}
	if sum >= claudeBudget-shareMargin {
		t.Errorf("shares sum to %d (max(share, FailureCap) per hook): over %d - margin %d", sum, claudeBudget, shareMargin)
	}
	t.Logf("%d hooks: Σ max(share, %d) = %d, %d under the %d budget (margin required: %d)", len(Hooks()), FailureCap, sum, claudeBudget-sum, claudeBudget, shareMargin)
}

// A share never cuts a context the fleet prints today.
func TestSharesHoldTheMeasuredNormalContexts(t *testing.T) {
	if len(measuredNormal) != len(Hooks()) {
		t.Fatalf("%d measured contexts for %d hooks", len(measuredNormal), len(Hooks()))
	}
	for h, n := range measuredNormal {
		if Share(h) < n {
			t.Errorf("%s: share %d cuts the measured normal context of %d", h, Share(h), n)
		}
	}
}

// A name that is not in the table has no share, so a typo cuts to the header instead of passing unbounded.
func TestShareOfUnknownHookIsZero(t *testing.T) {
	if n := Share(Hook("not-a-hook")); n != 0 {
		t.Errorf("share of an unknown hook: %d", n)
	}
	got := Cap{Limit: Share(Hook("not-a-hook")), Rerun: "rsdd x"}.Context("header", strings.Repeat("line\n", 50))
	if got != "…" {
		t.Errorf("a context under a zero share: %q", got)
	}
}
