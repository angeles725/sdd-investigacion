// Package verify owns the rsdd commands for verification instruments (verify block, registry, state, ...).
// See docs/adding-a-command.md.
package verify

import (
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/verify/block"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/verify/cdphysical"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/verify/corrections"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/verify/gapdrift"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/verify/parity"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/verify/sources"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/verify/toolcatalog"
)

// Commands is this domain's contribution to the command table. A unit adds
// its entries here and never edits internal/commands.
var Commands = []cli.Command{
	{Name: "block", Group: "verify", Summary: "mechanical self-verify aid for a Research-SDD block: marker tally, file:line citations, digests, ephemeral paths (port of verify-block.sh)", Run: block.Run},
	{Name: "kit-clean", Group: "verify", Summary: "is the kit repo clean, committed and pushed (port of verify-kit-clean.sh)", Run: RunKitClean},
	{Name: "state", Group: "verify", Summary: "RESEARCH-STATE living-mirror consistency lint (port of verify-state.sh)", Run: RunState, ExitMap: map[int]int{Stale: 1}},
	{Name: "kit-clean-hook", Group: "verify", Summary: "SessionStart hook: emit the kit-clean report when the kit is not clean", Run: RunKitCleanHook},
	{Name: "registry", Group: "verify", Summary: "reconcile TARGETS.md against the corpora on disk (port of verify-registry.sh)", Run: RunRegistry},
	{Name: "registry-hook", Group: "verify", Summary: "SessionStart hook: emit the compact registry check (--full for the whole report)", Run: RunRegistryHook},
	{Name: "corrections", Group: "verify", Summary: "section-14 reciprocal-backlink lint of a corpus (port of verify-corrections.sh)", Run: corrections.Run},
	{Name: "gap-drift", Group: "verify", Summary: "flag backlog rows whose text drifted from their child-gap bullet (port of check-gap-drift.sh)", Run: gapdrift.Run},
	{Name: "cd-physical", Group: "verify", Summary: "lint: a script-dir or kit-root derivation that climbs with .. must resolve with cd -P (port of verify-cd-physical.sh)", Run: cdphysical.Run},
	{Name: "tool-catalog", Group: "verify", Summary: "drift guard: tools logged in INSTALLED-TOOLS.md vs the capability catalog tool-registry.md (port of verify-tool-catalog.sh)", Run: toolcatalog.Run},
	{Name: "tool-catalog-hook", Group: "verify", Summary: "SessionStart hook: emit the tool-catalog drift report (--full for every WARN line)", Run: toolcatalog.RunHook},
	{Name: "parity", Group: "verify", Summary: "corpus-to-deliverable PARITY gate: every hex colour of a deliverable must exist in the certified block palette (port of verify-parity.sh)", Run: parity.Run},
	{Name: "sources", Group: "verify", Summary: "SOURCES.md preservation linter: registry, citations, web-snapshot hashes (port of verify-sources.sh)", Run: sources.Run},
	{Name: "skill-drift", Group: "verify", Summary: "is a deployed SKILL.md the kit's source (port of verify-skill-drift.sh; --hook is the SessionStart hook)", Run: RunSkillDrift},
}
