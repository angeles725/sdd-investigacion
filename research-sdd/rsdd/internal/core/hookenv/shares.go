package hookenv

// Hook is a registered SessionStart hook, named as in .claude/settings.json: its script name without ".sh".
type Hook string

// The eight SessionStart hooks. TestSharesAreTheRegisteredHooks keeps this list equal to the registered ones.
const (
	HookRetros        Hook = "sweep-retros-hook"
	HookAudits        Hook = "sweep-audits-hook"
	HookBreakthroughs Hook = "sweep-breakthroughs-hook"
	HookTools         Hook = "sweep-tools-hook"
	HookRegistry      Hook = "verify-registry-hook"
	HookKitClean      Hook = "verify-kit-clean-hook"
	HookSkillDrift    Hook = "verify-skill-drift-hook"
	HookToolCatalog   Hook = "verify-tool-catalog-hook"
)

// shares is the ONE place a hook's share of the SessionStart budget is declared (kit issue #2944): the widest whole
// additionalContext, in Width units, that the hook prints on its success path, that is, every context that is not the
// could-not-run one (FailureCap bounds that). A hook passes its share as Cap.Limit, so a context over it is cut with a
// note naming the command that prints the whole output; a context at or under it is untouched. --full is never cut:
// it is what the note points at.
//
// A hook that cannot run in a mixed session costs max(share, FailureCap), so the whole session is bounded by Bound,
// which TestSharesFitTheSessionBudget holds under the 8,000-character budget with a margin (kit issues #2756, #2944):
// a bound, not a reading of today's contexts. The retro sweep and the registry check have a share above FailureCap
// because their normal contexts are larger than it (measured: retros 1,939, registry 1,155 characters); every other
// hook is far under FailureCap, and a share below it would buy nothing since the hook counts FailureCap anyway. Raising
// a share is a change to this table and to its test, never to a hook.
//
// The bound is the claude one (each hook is its own process and nobody trims the sum). pi joins the hooks itself and
// cuts its own total (install/pi/research-sdd-hooks.ts), so the shares do not promise pi anything beyond that.
var shares = map[Hook]int{
	HookRetros:        1960,
	HookRegistry:      1175,
	HookAudits:        FailureCap,
	HookBreakthroughs: FailureCap,
	HookTools:         FailureCap,
	HookKitClean:      FailureCap,
	HookSkillDrift:    FailureCap,
	HookToolCatalog:   FailureCap,
}

// Share is the declared share of h in Width units; 0 for a name that is not in the table, which cuts every context
// of that hook to its header, so a typo is loud instead of unbounded.
func Share(h Hook) int { return shares[h] }

// Hooks is every hook of the table.
func Hooks() []Hook {
	hs := make([]Hook, 0, len(shares))
	for h := range shares {
		hs = append(hs, h)
	}
	return hs
}

// Bound is the widest the SessionStart contexts of every hook can be together in any mix of hooks that ran and hooks
// that could not run: the sum over the hooks of max(share, FailureCap).
func Bound() int {
	n := 0
	for _, s := range shares {
		n += max(s, FailureCap)
	}
	return n
}
