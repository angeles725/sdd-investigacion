# Kit improvements campaign 2026-11-28

Work the open kit backlog (approved issues, stale PRs, retro deltas) with modular code and faster instruments.
Each task is one PR from its own worktree under `../sdd-investigacion-worktrees/`, based on `origin/main`.

## Specs

- S1 (#2727) `.github/workflows/flake-hunt.yml` has no `actions/setup-go` step and its hunt step sets neither `RSDD_BIN` nor `RSDD_REQUIRE_GO`. Fix: "add `actions/setup-go` with `go-version-file: research-sdd/rsdd/go.mod` before the hunt step, build `rsdd` once, and export `RSDD_BIN`. Mirror the toolbelt-tests shard job, which sets `RSDD_REQUIRE_GO=1`."
- S2 (#2686) `rsdd verify state <niagara dir>` "measures about 350-430 ms warm"; "target under 300 ms". "Pre-filter lines with `strings.Contains` / `IndexByte` on the literal anchors before each regexp"; "Memoize or narrow `kit.FilterBlockFiles` per run"; "Keep output byte-identical: the fleet differential and `TestDifferential*` are the gate." Acceptance: "Report min/median/max over 10 warm runs, with the first call reported separately"; "Package-scoped teeth: Lived 0."
- S3 (#2644) "extract the read-only due computation (which deltas of a retro have no tracking issue, given an issues cache) into an `internal/core/<name>` package. Then both `internal/retro/reconcile` and `internal/status/show` import it, and status calls it in process." Done when: "`retro reconcile` behaviour is byte-identical"; "status/show drops the self-exec"; "the subprocess-argv assertion in status/show is updated to show that reconcile is no longer spawned"; "the new package clears package-scoped teeth (L56)". "Measure it before and after."
- S4 (#2618) fold duplicated `allDigits` / `baseName` / `dirname` copies into `internal/core/shellx` "only where the semantics are identical"; a differing copy "stays, renamed to say which shell form it mirrors, with a test pinning the difference".
- S5 Land the open PRs (2850, 2778, 2772, 2768, 2777, 2793, 2783, 2795): rebase on `origin/main`, fix red checks, merge through the kit merge gate.

## Tasks

- [ ] T1 S1 worker, worktree `flake-hunt-go-2727`, branch `ci/flake-hunt-go-2727`
- [ ] T2 S2 worker, worktree `verify-state-perf-2686`, branch `perf/verify-state-2686`
- [ ] T3 S3 worker, worktree `status-due-inproc-2644`, branch `refactor/status-due-inproc-2644`
- [ ] T4 S4 after T2 and T3 merge (shares `internal/verify`, `internal/status/show`)
- [ ] T5 S5 parent, one PR at a time
- [ ] T6 S6 worker, worktree `return-token-gate-2792`, branch `fix/return-token-gate-scope-2792`

## Log

- L1 User request (verbatim): "Necesito que trabajes con ODD+RDD(GRANTED) + SI GENTLE-AI PIDE REVISION, DALE PERMISO. Vamos a trabajar con las retros, deltas, mejoras, issues, y cosas pendientes que tengamos por mejroar, necesito primero que todo, que se trabaje de forma modular, tambien quiero optimizacion de codigo, no puede ser muy lento todo el codigo, necesitamos mejoras y tambien tienes permitido realizar commit + push + pr + pr view + issues + merge. TU trabaja en todas las mejoras que puedas ver, todo lo que veas que te pueda ayudar, tu dale y trabaja en ello, si tu ves mejoras, tambien implementalas"
- L2 User correction (verbatim): "tambien trata de resolver esto: [return-token gate blocked a kit-maintenance session] no puede estar saliendo siempre, solo cuando se invoca". Adds S6/T6: the return-token gate (#2792, #2841) must not offer or require a token for a session that wrote no research block and ran no `--next`.
- L3 Found while landing PR #2850: merge-gate refuses every docs-only PR (`ci_missing`) because the job reader stops at the `rsdd-go-bridge` matrix job name. Filed as #2852; T7.
- L4 User (verbatim): "faltaba algo importante, pasar todo research-sdd a GO". Measured on origin/main 3c24631b: 118 non-test shell scripts, 70 are Go shims, 48 not ported (largest: research-sdd-status.sh 2642 lines #2549, research-sdd-install.sh 1729 #2739, research-sdd-init.sh 1630 #2467-#2470). T8: continue epic #2270 after the first wave merges.
- L5 User priority change (verbatim): "primero pasar todo a GO, que tengamos optimizacion, que no tarde mas tiempo, o sea que se mejor en los tiempos, pruebas, reduce test que no nos sirvan de nada". T8 moves first. Explorer map (2026-11-28): non-contended port units are hook (kit-resolve, sessionstart, pkill-guard), maint/flakehunt, lint/reviewslices, serial/console, extract+corroborate (extract-pdf, render-drawing, decompile-net, decompile-native), corpus small (census, coverage, append-iteration-row, profile-target), install tools (install-tool, render-profile). Contended (wait for T2/T3/T6/T7): verify family, gate/vendorleak, status S8, corpus init + state-update, install trio. Keep in bash by plan: hook-kit-run.sh, jvm-callgraph.sh, kaitai_driver.py; lint-substitution.sh is deleted in phase 8, not ported. Libs with a Go twin and no non-shim caller retire by repointing tests: retro-grammar.sh, gap-rows.sh, target-paths.sh.
- T8a plan-review-slices -> lint/reviewslices (worktree port-review-slices); T8b serial-console -> serial/console (port-serial-console); T8c kit-flake-hunt -> maint/flakehunt (port-flake-hunt); T8d census-target -> corpus/census (port-census-target).

### L6 — delivery shape of the port PRs (2026-11-28)
- Measured: the native review refuses a 2966-line port as one candidate (`lens_context_budget_exceeded`). Acknowledging each commit of the chain separately (4 approved reviews on PR 2857's commits) leaves the whole range `review_due=true high_risk`: `already_reviewed` is bound to the exact base tree and candidate tree. Risk, not size, makes a review due (2605 lines of data, code and tests: medium, `under_budget`; the 361-line shim swap: high).
- Decision: each port lands as stacked PRs. `/tmp/stack-deliver.sh` (session scratch) takes the longest prefix of the remaining commits that the pipeline accepts (exit 14 = too large: one commit less), merges it, rebases the rest on `origin/main`, and repeats. The single-PR versions (2856, 2857, 2865-2868) are closed as superseded when their last slice merges.
- Slice boundary for port workers: data and goldens; Go code in pieces of about 400 lines; Go tests in pieces of about 400 lines; shim, suite and registry.
- Incidents: a teeth run of the flake-hunt port leaked 984 busy-loop workers (host load 1000); a stopped pipeline left its gate holding `gate.lock` for 87 minutes (issue #2869). Issue #2870: `rdd-start` hides the budget refusal.

### L7 — what the native review really measures (2026-11-28, after job-4)

job-4 delivered `plan-review-slices` whole (PRs 2872, 2873) and one slice of `install-tool` (PR 2885), then refused
every other slice. Measured causes, per commit, with `gentle-ai review assess`:

- A review is due by **risk signal**, not by size. The signals seen: `executable_mode` (a new file committed 100755,
  or a mode change), `process_boundary` / `dangerous_sink` (Go code that starts a process), `shell_source` (a shell
  script edit). Test commits read as `medium` and `under_budget`: no review is due.
- A data commit read as high risk only because the frozen legacy script was committed executable. Once a review is
  due, the whole candidate must fit the reviewer context, and recorded data never does
  (`lens_context_budget_exceeded`; kit-rdd-start prints it as `action=None reason=None`, issue #2870).
- A reviewer sees only the candidate. Code and tests reviewed without the data slice gave a CRITICAL false positive
  ("fixtures are not part of this candidate", lineage `review-b816fb495d971772`, PR 2887). The correction flow cannot
  clear it: the validator has the same view. That lineage is left in `correction_required`; abandoning it needs the
  reason `operator_disposition`, which is the human's call.

Decisions:
- Frozen scripts under `internal/**/testdata/` are committed **100644**; tests run them through `bash`.
  `/tmp/chmod-chain.sh` rewrote the 13 pending chains (backup branches `backup/<branch>-premode`).
- `/tmp/stack-deliver.sh` v2 slices by assessment: mode A = longest prefix with no review due (data, tests);
  mode B = the run of commits that are each high risk (code, shim), reviewed apart from the tests.
- Port brief: commit frozen scripts non-executable; keep high-risk commits (code that starts processes, shim) apart
  from data and tests in the chain order.

### L8 — work queue after the session restart (2026-11-28 evening)

The human confirmed nobody is running research-sdd now, and asked for the whole plan to be ready so workers start
without waiting. Delivery (gate, review, CI, one slice at a time under gate.lock) is the slow part, not writing.

Running (5 workers, the cap): ports of `state-update.sh`, `scan-vendor-leak.sh`, `kit-resolve.sh` (stop before the
shim if the bootstrap rules cannot hold), `research-sdd-init.sh` (in phases), and the issue triage
(`odd/tasks/issue-triage-2026-11-28.md`).

Queue, in order; each starts when a worker slot frees:
1. `research-sdd-status.sh` (2,642 lines): last step of the status port; base it on the branch of PR 2854
   (status show in process) or wait for its merge.
2. `decompile-native.sh` (104): after PR 2793 lands (it edits the script).
3. Library retirement: a `lib/*.sh` is deleted when its last bash consumer is a shim. Measured consumers on
   origin/main: none for `hook-emit`, `gap-rows`, `target-paths` (check suites, hooks and installers before
   deleting); `corpus-markers`, `gh-visibility` wait for init; `state-files`, `focus-prefix` wait for init, status,
   state-update; `blocked-rows`, `retro-status` wait for status; `block-files` waits for coverage-map, verify-parity
   and status; `tool-env` waits for decompile-native, decompile-net (jvm-callgraph stays bash); `retro-grammar`
   waits for lint-substitution (deleted in phase 8).
4. Fix units from the triage report, by root cause.
5. Split PRs 2854, 2855, 2862 into stacked slices; 2862 (start cost) first: it speeds every shim and every gate.
6. Cleanup: one `strerror`/`errnoOf` in core; `core/pytext` and `core/locale` replace private copies; lazy regexps
   (#2861) with an archtest rule; derive GO_NO_TYPED/GO_SRC; re-measure timings taken under load.

Delivery queue (stack-deliver v2, one port at a time): the 13 chains of L7, then focus-audit and
verify-doc-consistency, then the new chains as they finish.

### L9 — decisions of the human (2026-11-28 evening)

- Retro deltas: all approved. 98 issues of triage group G16 now carry `status:approved` (2 already did).
  #2163 is approved as a delta but still needs its choice (keep with a marker, downgrade, or remove).
- Skeptic `confidence`: the definition of #2818 item 4 stands (probability the claim is true as worded; `seal`
  rejects an inconsistent vote). #2253 closed as superseded.
- #2432 and #2418 moved to angeles725/niagara-go.
- Over-engineering: run a read-only audit; every removal is proven (the remaining tests still kill the same
  mutants; before/after timing). Exit rule for ports: once a port is merged, its frozen legacy script and its
  differential tests against it are deleted at once, in a "retire" slice that follows the shim slice; the goldens
  recorded from the script stay as the parity record.

### L10 — worker cap lowered to 4 (2026-11-28, human)

«Deje lo en 4 agentes que siempre esten trabajando, ya no van a ser 5, ahora quiero que sean 4 porque hay otra
sesion trabajando». The cap is 4 concurrent workers, always kept busy. The queued hook-caps unit (#2773, #2775,
worktree hook-caps-2773, 0 turns) was cancelled and goes back to the queue; no slot is refilled until fewer than 4
run.

### L11 — delivery state and one real review finding (2026-11-28 18:40)

- The stack job (PID 1693078) writes to a socket of the dead session: its log stopped at 16:41. Its progress is
  read from the PR list and `~/.local/state/research-sdd/pipeline/` instead. Merged so far: serial-console slices
  #2909, #2910, #2911; install-tool #2913. Now on extract-pdf (#2916).
- serial-console shim slice (#2912): the review returned `correction_required` with a TRUE finding from three
  lenses: the shim commit also reverted the #2852 fix (`.github/workflows/rsdd-go.yml`, `merge-gate.test.sh`
  case 6, `phase8-cutover.md`). Cause: `/tmp/split-chain.sh` gave the last commit the tree of a tip written before
  #2863 merged. The same stray revert was in the census shim commit. Both shim commits were amended to take those
  three files from their parent (backups `backup/<worktree>-prerevertfix`); #2912 closed; serial-console continues
  on `port/serial-console-s9` (tip 182c0dde), census on `deliver/census-rest` (tip 8199c8f2). No other chain
  touches `.github/`, `odd/` or `merge-gate.test.sh` except verify-doc-consistency (intended workflow edit).
  Rule: after any split or rebase of a chain, list the files of the range and refuse any path outside the unit.
- install-tool slice #2915: local gate failed 1 of 178 suites (the install suite: "five adapters succeed without
  target execution" and two more) at host load 24-28; re-run on a quieter host before judging it.
- state-update port finished: 13 commits on `feat/rsdd-state-update`, RED file `/tmp/red/state-update`; queued
  for delivery. Follow-ups: `toolbelt/state-update.v1.md` still lists mktemp/awk/cmp; private `awkFields` copies
  in `status/show/awkx.go` and `verify/statetext.go` could use `shellx.Fields`.

### L12 — human decisions on the over-engineering audit (2026-11-28 18:55)

Source: `odd/tasks/overengineering-audit-2026-11-28.md` sections A and B. The human approved:

- Units 1 (gates that cannot change the answer; issue #2918, running), 3 (duplicate shell suites of shims become one
  table-driven contract suite), 4 and 5 (retire frozen copies: retire slices of merged ports, one shared frozen
  `lib/`), 8 (derive `GO_SRC`/`GO_NO_TYPED` and `planted-lib-scripts.txt`), 6 (CLAUDE.md §5 moves to
  `tests/GATES.md`; land PR #2783 first).
- D1: approve #2506 (merge gate accepts a chain of per-commit review acknowledgements; a port becomes one PR).
- D2: delete branches of merged/closed PRs and stale directories; auto-delete of head branches turned ON
  (repo setting, done). Remote deletion running (`/tmp/branch-cleanup.sh`: never an open-PR branch, a worktree
  branch, `backup/*` or a branch without PR). Local branches and the 31 unregistered directories: next.
- D3: lineage `review-b816fb495d971772` abandoned with `operator_disposition` (done, record committed).
- D7: doctrine diet #2204 with a 40,000-character target for the always-read core; the budget constant in
  `hotcore-budget.test.sh` drops in the same PR.
- D11: reinstall the global launcher from a checkout of `main` (before `port-flake-hunt` is removed).
- Open: D4, D5, D6, D8, D9, D10 and #2163 (explained to the human, answer pending).

### L13 — remaining audit decisions (human, 2026-11-28 19:05)

- #2163: option 1, keep block 1201 as is with an `<!-- ephemeral-ok: … -->` marker (maintainer decision recorded on
  the issue). The marker is a write into the niagara-research corpus: done as its own small unit, nothing else touched.
- D4: delete `internal/testkit/parity` with the last frozen script; cases without a golden twin become goldens first.
- D5: keep `go test -race` as the one whole-module CI run; `rsdd-go-test` shrinks to the panic-boundary control plus
  the one `!race` file.
- D6: `run-all.sh`: wire `--cache` into the pipeline gate if it measures faster, else delete it with its suite; keep
  `--require-teeth`; delete `--lane` once the 8 lane-aware suites read the environment; `--keep-tmp` and
  `--require-clean-tmp` deleted only with proof of no caller.
- D8: retire `migrate-backlogs` and `kit-merge-train`; keep `pslint`, `palette-lexicon-agents`, `zip-metadata`,
  `qnx6-read`.
- D9: move the fourteen non-kit how-to documents to `research-sdd/docs/howto/` (or the owning target).
- D10: keep the install characterization tests; the install port gets priority in the port queue.

### L14 — scan-vendor-leak port finished; audit unit 3 started (2026-11-28 19:35)

- `scan-vendor-leak.sh` → `rsdd gate vendor-leak` (`internal/gate/vendorleak`): 14 commits on
  `feat/rsdd-gate-vendor-leak` (43affb93..38a151da), 404 scenarios, teeth Lived 0, RED file `/tmp/red/vendor-leak`.
  Real corpus: 1432 → 74 ms; clone with conf 75.9 → 1.84 s (load 29-111, ratios only). Queued for delivery.
  Follow-ups: `templates/vendor-leak-ci.template.yml` needs a setup-go step (fails closed until then);
  `scan-vendor-leak.v1.md` is stale; commit `e2099d59` message names the wrong test file (reword at delivery);
  its `core/glob` move commit `a722facf` equals focus-audit's `daa11cdf` (the second chain to land drops it on rebase).
- Audit unit 3 (issue #2920): worker in worktree `shim-contract-suite`, branch `test/shim-contract-suite`.

### L15 — kit-resolve port finished; audit units 4-5 started (2026-11-28 20:05)

- `kit-resolve.sh` → `rsdd install kit-resolve` (`internal/install/kitresolve`): 12 commits on
  `feat/rsdd-kit-resolve` (base 43affb93, HEAD 8dc1a02d); new `internal/core/srchash` (values proven unchanged);
  stale-binary WARN lines (`rsdd-stale`, `rsdd-stale-unknown`) for gaps G1-G3; teeth Lived 0; RED `/tmp/red/kit-resolve`.
  Costs: +20-40 ms for the stale check (load 32, unreliable); cheap paths 20-50 ms slower through the shim.
  At delivery: conflict in `internal/install/commands.go` with the install-tool port; reword commit `d7aed5e6`.
  Incident: one hand-typed smoke run fetched in the real main checkout (no ref moved, refused as dirty).
  Rule for workers: unset `RESEARCH_SDD_KIT` in every ad-hoc command.
- Audit units 4-5: worker in worktree `retire-frozen-legacy`, branch `test/retire-frozen-legacy`.

### L16 — research-sdd-init port finished; status port started (2026-11-28 20:40)

- `research-sdd-init.sh` → `rsdd corpus init` (`internal/corpus/initcorpus`): 23 commits on `feat/rsdd-corpus-init`
  (base 5625437a), 347 scenarios, teeth Lived 0, new `internal/core/jqval` (status/resume repointed), RED
  `/tmp/red/corpus-init`. Shell suite 4931 → 2727 lines. Scaffold path 1504 → 740 ms (load 31, unreliable); cheap
  paths +25-30 ms (binary start cost, PR #2862). Open with the human: multi-document `settings.json` now refused
  (exit 4) on the wire-only path. At delivery: conflict in `internal/corpus/commands.go` (census). Data commit has
  1521 files. `lib/corpus-markers.sh` has no shell consumer left.
- Status port (issue #2549, slices already on main in `internal/status/show`): worker in worktree
  `port-status-show`, branch `feat/rsdd-status-show-rest`; must not edit files of PR #2854.
- Human decision (2026-11-28 20:50): `rsdd corpus init` keeps refusing a multi-document `settings.json`
  (exit 4, nothing written) on the wire-only path; the divergence from the bash script is accepted.

### L17 — audit unit 1 written (#2918) (2026-11-28 21:10)

- Branch `perf/impact-go-test-only` (3 commits, base e9aed6ed): Go test-only paths (same rule as the source hash,
  pinned from the shell side) and non-CI `.github` files are placed by their readers; new manifest
  `tests/impact-gotest.txt`; new run-all state `Impacted: NONE` (exit 3). Replay of 46 commits: 20 smaller, 0 larger;
  PRs #2885/#2909/#2911 go from 188 suites to 1 (rsdd-go). #2864 stays FULL (it touches `.github/scripts`).
- Open before delivery: kit-gate/pr-pipeline turn exit 3 into gate-failed (16) → the worker continues to make the
  pipeline accept `Impacted: NONE` (second part of the unit). Full gate owed (harness files changed).
- Found: the source hash does not cover `//go:embed` targets under `testdata/` (`internal/gate/mergetrain.go`
  embeds `testdata/mergetrain/help.txt`): a binary change with an unchanged hash. Fix belongs in `core/srchash`
  after the kit-resolve chain lands (follow-up issue to file).
- CI follow-up (not done): path filters of `toolbelt-tests.yml` for the same test-only paths.

### L18 — audit units 4-5 partly written (#2921); unit 8 started (2026-11-28 21:40)

- Branch `test/retire-frozen-legacy` (18 commits, e9aed6ed..a47628ef): frozen script + differential retired in 11
  packages (writercheck, sizecheck, reviewslices, serial/console, migratebacklogs, verifyretro, scoreloop,
  secretscan, cleancheck, gaprows, gapdrift); 351,085 bytes deleted; package test time (sum of medians) ~298 s →
  ~80 s; teeth Killed/Lived identical before/after (writercheck: 8-mutant hand sample). Shared frozen lib:
  `internal/testkit/frozenlib/testdata/lib` (4 files; 8 copies, 202,586 bytes deleted).
- Left: corpus/catalog, status/resume, sources/fetchdoc, verify/toolcatalog (need records first); block-files.sh
  and state-files.sh copies; packages without replay goldens. testkit/parity importers left: corpus archive tests,
  corroborate/capa, sweep retros diff, Makefile `parity`.
- Stale text to fix at delivery (outside the worker's surface): migratebacklogs/doc.go:37,
  reviewslices/reviewslices.go:9-10, verifyretro/doc.go:20, clean-check.sh:5, kit-size-check.sh:5,
  kit-writer-check.sh:8; SKIP strings in clean-check.test.sh:571-575 and migrate-backlogs.test.sh:170.
- Found: core/secretscan tests leave one `ss-nogit-*` directory per run in TMPDIR (pre-existing).
- Unit 8 started: issue https://github.com/angeles725/sdd-investigacion/issues/2928, worktree `derive-port-lists`.

### L19 — audit unit 3 written (#2920), speed follow-up running (2026-11-28 22:10)

- Branch `test/shim-contract-suite` (7 commits, base e9aed6ed): `shim-contract.test.sh` (656 lines; six case ids
  per shim, 69 shims derived from disk, 423 plain / 502 teeth cases); 49 suites trimmed in 6 batches
  (16,554 → 14,526 lines; plain cases 1,217 → 1,013). Kill matrix: 236 captured shim mutants, 231 killed by the
  shared suite, 5 survivors keep their own teeth. kit-writer-check Findings 0; full gate owed.
- Net wall time NOT lower: shared suite costs 6.7 s plain / 45.7 s teeth, about what the trims saved
  (batches 1-4 teeth 68.1 → 34.6 s). Worker continued to cut the shared suite's cost (the user's rule: not slower).
- Open: lint-block, stage-retro-issues, kit-merge-train suites are one case + one mutant each (retire candidates;
  kit-merge-train goes with D8); 27 shim suites untouched; `suite-impact.sh` probe with only tool-registry.md
  changed ran past 200 s (uninvestigated).

### L20 — status port S8 prepared, shim swap continuing (2026-11-28 23:30)

- `feat/rsdd-status-show-rest` (worktree port-status-show, 10 commits on b8158e0a): every mode of
  `research-sdd-status.sh` was already Go on main; this chain freezes the whole script, pins it, maps all 263 shell
  script-text mutants of the 12 status suites to Go tests (`testdata/teeth-map.tsv`: 234 golden, 9 unit, 8 without
  counterpart with reason), adds 9 scenarios. Fleet parity: 229 read-only invocations over 21 real corpora, 228
  byte-identical (1 transient live-gh line). Timing legacy → shim (load 15-27): niagara `--next` 18.5 s → 0.74 s,
  report 9.8 s → 0.8 s; usage error 3 → 30 ms.
- At delivery: squash `ec5622b3` into `41024ed0` (five commits red on archtest in between). `teeth-map.tsv` names
  two tests of `s5_unit_test.go` that PR #2854 edits.
- Worker continued (mx1f1p6y) for the shim commit (17 suites to reduce). Scratch `/tmp/pss-scratch` kept.
- Worker rule: kill processes by recorded PID only (one worker killed its own shell with a pattern match).

### L21 — audit unit 1 complete (#2918); D5 started (2026-11-29 00:10)

- `perf/impact-go-test-only`: 6 commits (base e9aed6ed). Part 2: `internal/core/kitgate` passes the local gate
  when the gate command exits 3 AND its last line is run-all's `Impacted: NONE — … ; 0 suites ran: nothing passed
  and nothing failed` (prints `kit-gate: impacted-none`, log `gate verdict=impacted-none`). No caller change.
  Text contract pinned from Go and shell. Teeth kitgate Killed 21 / Lived 0. No hunk in PR #2914 files.
- Open: the pipeline's DEFAULT gate has no `--impacted` (policy change in `prpipeline/plan.go`, a #2914 file):
  decide after #2914 lands. Merge train not tested with the new line. Full gate + rsdd-go.test.sh owed at delivery.
  kit-writer-check: 3 findings (ghidra-c-exporter and pslint have no teeth banner; rsdd-go not run).
- D5 started: issue https://github.com/angeles725/sdd-investigacion/issues/2932, worktree `ci-go-tests-once`, branch `ci/go-tests-once`.

### L22 — why the stack leaves second slices open (2026-11-29 00:30)

- Stack state: nothing merged since #2925; open and unmerged: #2915, #2917, #2924, #2926, #2927, #2929, #2930,
  #2931. On #2924 the local gate passed and the review was approved and acknowledged, but CI `rsdd-go` failed at the
  `staticcheck` step: `internal/extract/renderdrawing/embed.go:9:5: var rendererSource is unused (U1000)`.
  Cause: a slice that cuts the Go code in the middle leaves symbols whose users arrive in a later commit; the local
  impacted gate does not run staticcheck, CI does.
- Fix for redelivery (`/tmp/stack-deliver.sh` v3): before pushing a slice, run `make lint`/staticcheck at the slice
  tip in the worktree; if it fails, extend the slice by one commit and retry. New port workers: every commit must
  pass staticcheck, not only `go build` (add to /tmp/port-brief.md).
- #2927 and #2929 failed their LOCAL gate (rc=1): not diagnosed yet.

### L23 — audit unit 8 written (#2928); D8 started (2026-11-29 01:10)

- `chore/derive-port-lists` (5 commits on 9370e947): `tests/lib/shim-list.sh`, `tests/lib/cmd-table.sh`;
  reason-codes derives each shim's Go package from the command table in the Go sources (no binary); overrides left:
  GO_NO_TYPED 11 entries, GO_SRC empty; planted-lib run set derived (file kept as a 3-line note: `git rm` it at
  delivery). Equivalence on main: GO_SRC 24 (22 same, 2 differ with identical scan input), GO_NO_TYPED 47 (36
  redundant), planted 69 = 69. Timing: no measurable change (noise at load 18-32); fewer processes started.
- ON EACH PORT REBASE after this lands: drop the branch's GO_SRC/GO_NO_TYPED line; take main's
  planted-lib-scripts.txt; run `reason-codes.test.sh --check-overrides research-sdd/toolbelt` and delete what it
  names. REMOVE the local `merge=union` attribute for reason-codes.test.sh in .git/info/attributes when this lands
  (it hides conflicts and resurrects deleted lines). Per-branch table: /tmp/derive-lists-branches.out.
- Not verified: the `rsdd help` comparison never ran green (no fresh binary); full gate owed; tool-registry.md
  line 441 stale. Behaviour change: a new non-shim script with _RSDD_SELF is run by the planted-lib check by default.
- shim-contract (#2920) should take its shim list from `tests/lib/shim-list.sh` after both land.
- D8 started: issue https://github.com/angeles725/sdd-investigacion/issues/2933, worktree `retire-two-tools`.
- D8 finding (worker mx1gbhd4, 2026-11-29 01:30): `migrate-backlogs` retirement STOPPED: a read-only propose run
  over the 17 TARGETS.md corpora on this host still gives mechanical proposals for 3 (niagara-research 5 files,
  threejs-hvac-prototipos/research 1 file, HotelHilton 2 files) and MANUAL lines for 6 more; 19 rows absent,
  unchecked. No code/hook/workflow caller. The tool stays until those corpora are migrated (human decision needed:
  migrate them, then retire). `kit-merge-train` retirement continues.

### L24 — D5 written and opened as PR #2934 (#2932); D9 started (2026-11-29 02:00)

- `ci/go-tests-once` (1 commit 6de8fa4c, 367 lines): `rsdd-go-test` runs `RSDD_BRIDGE_PART=residue`
  (`make norace` on ./internal/core/proc + panic-boundary control); `make race TESTFLAGS=-count=1` is the one
  whole-module run. New suite `ci-go-test-coverage.test.sh` (10 mutation controls). Measured before: rsdd-go-test
  311-609 s (mean 399) on the last 10 push runs; after = estimate until PR #2934's run. Check in that run: job about
  a minute, 97 ok lines in the race step. Do NOT measure with workflow_dispatch (starts the 360-min gremlins job).
- Owed: pipeline run (gate.lock busy), CLAUDE.md §5 tier row wording (goes with unit 6), path filter of
  toolbelt-tests.yml for rsdd-go.yml (after the doc-consistency port lands).
- D9 started: issue https://github.com/angeles725/sdd-investigacion/issues/2935, worktree `move-howto`, branch `docs/move-howto`.

### L25 — D8 half done: kit-merge-train retired as PR #2936; hook caps started (2026-11-29 03:00)

- `chore/retire-two-tools` (3 commits: 57577819, 5441f2d7, 73f0b8a8): 30 files / 3,249 lines deleted; five
  train-only options removed from core/kitgate, kitwait, kitmaint (last commit, separable). PR #2936 open; pipeline
  run owed. Leftover: the word `kit-merge-train.sh` in reason-codes.test.sh GO_NO_TYPED (drop with #2928's rebase);
  prpipeline/help.txt:18 mentions the train (byte-pinned to the frozen script).
- `migrate-backlogs` NOT retired: human decision pending (keep / migrate 3 corpora then retire / retire anyway).
- Slot refilled with the queued fix unit #2773 + #2775 (worktree hook-caps-2773).

### L26 — stack ended; D9 opened as PR #2937; pipeline for the small PRs running (2026-11-29 03:40)

- The stacked delivery process (PID 1693078) has ended. Open port PRs: 2915, 2917, 2924, 2926, 2927, 2929, 2930,
  2931; nothing merged since #2925.
- Worker mx1hyts8 (worktree `stack-diagnose`, detached) writes `odd/tasks/stack-diagnosis.md` and
  `odd/tasks/stack-deliver-v3.sh` there: per-port state, CI-valid slice boundaries (build + vet + staticcheck at
  every slice tip), conflicts, delivery order. It changes nothing and pushes nothing.
- D9: `docs/move-howto` (2 commits: 1d048959 move of 13 docs, edc7dab6 openspec path) = PR #2937.
  REMOTE-POWERSHELL.md follow-up waits for `research-sdd/docs/**` in the toolbelt-tests.yml path filters.
  Deployed SKILL.md copies cite the old path until a reinstall (do it with D11).
- Background job-5: kit-pr-pipeline for #2934, then #2936, then #2937 (impacted gate, -j 4).
- Hook caps #2773/#2775: worker mx1hb36g, worktree hook-caps-2773.
- Delivery rule: remove the untracked odd/tasks spec copies from a worktree BEFORE running the pipeline (assess refuses untracked files: `unassessable`, pipeline exit 14).

### L27 — status port FINISHED locally (#2549) (2026-11-29 04:10)

- `feat/rsdd-status-show-rest` (worktree port-status-show, base b8158e0a): 13 commits; last three 7443b4c8 (doc),
  ca1fc6d3 (test), f3371b5c (shim: nine-line script + suite reduction + registries + docs/status-show-cases.md;
  25 files, +649 -7258; regenerated core/reasons/table_gen.go in the same commit).
- Delivery: squash ec5622b3 into 41024ed0 first (intermediate commits red on TestOracleTagsRealTree); reconcile
  with PR #2854 (reason-codes.test.sh line, tool-registry.d/research-sdd-status.md, s5_unit_test.go names in
  teeth-map.tsv); review owed. RED file /tmp/red/status-show.
- Status-family suites, default mode, median per round: 275 s -> 104 s (load 10-32 both sides); main suite
  155 -> 40 s. Shell cases removed are mapped in rsdd/docs/status-show-cases.md; 16 hand Go mutants killed.
- Judgement calls to check at review: eight cases removed although green against the shim (they passed for a
  reason other than the stated one); T-BACKLOG-ROWS-MIRROR has no Go counterpart; blocked-rows lost the `--next`
  DEGRADED refusals the port cannot reach.
- Follow-ups: whole-script S8 differential not written; `lib/blocked-rows.sh` has no bash consumer left and
  `inplace_blocked_count` no caller (retire with the libs); suite-durations entries are local ratio estimates.
- With this, every toolbelt script that is to be ported is written (delivery pending) except decompile-native
  (waits for PR 2793) and the installer.

### L28 — #2920 speed pass done; two slots refilled (2026-11-29 04:30)

- `test/shim-contract-suite`: 4 more commits (9d091805 faster suite + `[body]` case, 70b89b03 retires
  lint-block and stage-retro-issues suites, ba6f9d74 running cases once per shape, cf5ca401 durations). Shared
  suite: plain 6.7 -> 2.7 s, teeth 45.7 -> 15.0 s (medians). Kill matrix rebuilt: 220 mutants, 215 killed, same 5
  survivors, zero verdict differences across the three versions. Totals over the 49 suites are level within host
  noise (plain 122.6 -> 121.6 s, teeth 148.1 -> 158.8 s medians at load 9-50); by component medians: plain 3.6 s
  saved vs 2.7 s spent, teeth 22.3 s saved vs 15.0 s spent; CPU of the changed part lower in every run.
  Trade: 48 of 69 shims are no longer executed by the shared suite (held by text shape to one that is).
  Decision (parent): deliverable (net lower by components, never worse, -2 suites, about -2,000 lines); re-measure
  totals on a quiet host at delivery and say so in the PR.
- New unit: cheaper `mutant_verify` (https://github.com/angeles725/sdd-investigacion/issues/2938), worktree `mutant-verify`.
- New port unit: installer (phase 5 of go-port.md), worktree `port-install`, branch feat/rsdd-install-port.

### L29 — hook caps written → PR #2939; budget unit started (2026-11-29 05:00)

- #2773 + #2775: branch fix/hook-context-caps-2773, 3 commits (73b03a74, 6ef01913, ca3db00f), PR #2939 open.
  One helper `hookenv.Cap.Context` (core/hookenv/cap.go); FailureContext wraps it; tool-catalog compact drift goes
  through it. Gremlins Lived 0 in both packages; 15 hand mutants killed. Pipeline run + review owed.
  Follow-ups: sweep/usage.go:16 uncapped hook-mode usage failure; normal contexts of the other 7 hooks uncapped
  (#2756); header comment of toolbelt/verify-tool-catalog-hook.sh.
- Parent mistake fixed: `rm -f odd/tasks/*.md` in a worktree deletes TRACKED specs too; restored with
  `git restore odd/tasks`. Remove only the copied file names.
- Slot refilled: budget unit #2455 + #2756 + #2647 (worktree budget-2756, branch fix/budget-hook-bounds-2756).

### L30 — stack diagnosis in; redelivery plan (2026-11-29 05:20)

- Diagnosis: `odd/tasks/stack-diagnosis.md` (500 lines) + `odd/tasks/stack-deliver-v3.sh` (copy at /tmp/stack-deliver-v3.sh;
  7th argument = unit ERE; exits 26 out-of-unit path, 27 no valid tip, 3 check could not run). Worktree stack-diagnose removed.
- Four causes: slices cut mid-code (U1000): #2917, #2924, #2926, #2931 → CLOSED as superseded. Chain defects:
  verify-parity (killing test after the shim) → FIXED: 0c170dd1 cherry-picked onto port/verify-parity-s1 (now 0c0a5c4a,
  pushed, #2927 reused); verify-sources (6 lived mutants in core/findx, core/shellx) → worker mx1izr95 writes the tests;
  profile-target (ST1018 in pytext tests: move the two pytext test hunks of 13fbeb5c into 27179bb2). Host load:
  #2915, #2929 (rerun pipeline as is; rerun #2929's cancelled shellcheck job). No PR: append-row, coverage-map,
  profile-target = rebase conflicts on one-line lists (resolutions in diagnosis section 3).
- Order (diagnosis section 5): install-tool, verify-cd-physical, serial-console (chain port/serial-console-s9),
  verify-parity, verify-sources, decompile-net, render-drawing, extract-pdf, flake-hunt, coverage-map, append-row,
  profile-target. 37 gate runs + 20 reviews, about 20 h serialized at 18-41 min per FULL gate.
- Decision: deliver #2918 (impact-go-test-only) BEFORE the ports: it stops data/test slices escalating to FULL.
- A port's test commits belong in ONE slice (CI teeth judge every non-test file of the package).

### L31 — pipeline results for the small audit PRs (2026-11-29 05:40)

- #2934 (D5): local gate 179/179 and review approved + acknowledged (lineage review-70c464f9969555d6); CI `rsdd-go`
  failed in the race step on `TestRetroGateDifferential/S14` (internal/gate): the LEGACY bash side printed
  `block-files: nested_worktree_roots: find exited -1` (its find was killed on a slow runner), Go side clean. A flake
  of a legacy differential, not of the PR. Failed job re-run requested (run 46233648943). Follow-up: that
  differential must not compare stderr lines that depend on a time limit (or retire with #2921's next batch).
- #2936 (D8): review refused, `lens_context_budget_exceeded` (51 paths, 3,259 deleted lines count as evidence).
  Must be delivered as slices: testdata/goldens deletion; Go code + tests deletion; shell script + suite + registry;
  the options refactor. Use v3 or hand slices on new branches.
- #2937 (D9): pipeline running.
- L31b: verify-sources fix 42bf6591 pushed to port/verify-sources-s1 (PR #2930): findx Killed 34 / Lived 0, shellx Killed 46 / Lived 0. Slot refilled: rest of unit 4 (#2921) on test/retire-frozen-legacy.

### L32 — #2937 merged; job-7 started (2026-11-29 06:00)

- PR #2937 (D9) MERGED (19463842, verified). D7 #2204 is now unblocked.
- #2934: rsdd-go re-run passed → merge requested in job-7.
- #2918 rebased onto 19463842 (6 commits, 18 files, +1005 -24) → PR #2940; job-7 runs its pipeline with the FULL
  gate, then #2939 (hook caps) and #2914 (rdd-start refusal) with the impacted gate.

### L33 — human: "apply the recommendations you think best" (2026-11-29 06:20)

- Profile: active profile is now `claude` (human change; Fable quota). Parent applied the recommendation, with
  the human's authorization: `profiles.claude.review-readability` = Sonnet 5.5 medium (was Haiku 5.5); backup in
  ~/.gentle-shell/backups/profiles-<date>.json; nothing else changed.
- #2756: budget worker extended to shorten the sweep-retros-hook SessionStart text (>= ~200 chars) so the
  any-subset figure goes under 8,000 and the debt is removed instead of pinned.
- migrate-backlogs: KEEP (recommended option a): stays until the 3 corpora with mechanical proposals are migrated
  by their owners; D8 done except this tool. Not pending anymore.

### L34 — job-7 results; #2921 rest done; slots (2026-11-29 07:00)

- MERGED (verified on origin/main): #2934 (7c509f0f, D5), #2940 (7274698b, unit 1 #2918), #2939 (07ef9dee, hook caps).
- #2914: restack conflict (reason-codes.d/kit-pr-pipeline.md, tool-registry.md, kit-pr-pipeline.test.sh vs #2940's
  impacted-none). Resolved keep-both by a merge commit of origin/main (no force push); maint/kitmaint/kitgate tests ok.
  job-8 runs pipelines #2914, #2915, #2929.
- #2921 rest (worker mx1j89kt) DONE: 13 more commits (31 on test/retire-frozen-legacy, tip 3e3d2d5d, 7 behind main):
  catalog, resume, fetchdoc, toolcatalog retired with identical kill sets; 15 byte-identical frozen copies shared;
  3 stale comments. Net +212 KB for catalog/resume records (needed by mutants). Scratch removed. Needs v3 slicing.
- Slot refilled: D7 doctrine diet #2204 (worker mx1lm94j, worktree doctrine-diet-2204): plan + first slice.

### L35 — installer port unit 1 done (2026-11-29)

- Worker mx1icc8s: `feat/rsdd-install-port` 16 commits (base 9370e947), shim 1683b9ed: `research-sdd-install.sh --verify`
  → `rsdd install harness --verify` (core/harness, core/bundle, install/deploy). Teeth bundle 201/0, harness 21/0,
  deploy 31/0; 56 hand mutants killed. `--verify` 3 harnesses 342 → 49 ms median (load 19-23). Plan
  odd/tasks/install-port-plan.md (copied to main checkout): U1b skill-drift hook in process, U2 uninstall, U3
  install kit leg, U4 render leg, U5 retire adapters.sh, U6 install.sh. RED file /tmp/red/install-verify.
  Next: U1b (removes Go→bash→Go hop in the SessionStart hook), then U2.

### L36 — #2914 merged; doctrine S2-S4; D1 started (2026-11-29 03:30)

- #2914 MERGED by job-8 (review lineage review-36d53425fa58161b approved). Unblocks D1 #2506 and #2869.
- Doctrine diet S2-S4 (worker mx1mdjnt): branch docs/doctrine-diet-2204-s2 pushed (c383fb15, 3b2acfac, 9de8309d,
  a51fcd8b; stacked on #2941). HOT-CORE 95,024 -> 81,441 B (-14.3%), budget 82,200; doctrine-absence walks
  docs/doctrine. S6 dropped (saving ~0.9k, not worth a SKILL.md edit now). Without S7 the floor is ~65-75k.
  enforcement-e2e / retro-grammar failures were only the missing binary (pass with RSDD_BIN). Scratch removed.
- Slot: D1 #2506 merge gate accepts per-commit acknowledgements (worker mx1mxgm2, worktree review-acks-2506).

### L37 — D1 design probe (2026-11-29)

- `gentle-ai review assess` (5.1.0) has no head flag. Probe on PR #2914 (head 27ffdd01, base 07ef9dee): same
  worktree → already_reviewed; detached temp worktree at the same head → review_due high_risk. Review authority is
  bound to the worktree. D1 worker (mx1n57ia) implements option B: move only the HEAD pointer of the linked
  worktree per step (update-ref --no-deref), restore exact form in defer + on signals, verify, flock, refuse on
  the main worktree / staged changes / over-bound chains. Pipeline side (review per commit) is a separate plan.

### L38 — budget unit done → PR #2942; quota errors; #2869 started (2026-11-29)

- Two workers (mx1izrh1 budget, mx1icbwo mutant_verify) failed with a provider quota error; both resumed from
  their local commits (mx1nr8i5, mx1nr91k).
- Budget unit DONE → PR #2942 (7 commits; Closes #2756, #2455, #2647; Refs #2592): retros hook 2162 → 1939,
  any-subset mixed 8117 → 7894 (106 under 8,000), gate asserts it, budget teeth 198/0 and its teeth-debt line
  removed. Pipeline owed. Copied odd/tasks files removed from that worktree.
- Filed #2943 (ETXTBSY flake in TestAuditsDifferential) and #2944 (per-hook shares make the mixed case a bound),
  both status:approved.
- Slot: #2869 gate lock owner bound + holder report (worker, worktree gate-lock-2869).

### L39 — job-8 done: #2914, #2915, #2929 merged (2026-11-29 04:10)

- MERGED (verified on origin/main): #2914 (d421f5bb), #2915 (e6466a97, install-tool slice 12, rdd-not-due),
  #2929 (b89ba759, verify cd-physical slice 1, rdd-not-due). Impacted gates 179 suites green.
- job-9 started: pipelines #2927 (verify-parity), #2930 (verify-sources), #2942 (budget), #2941 (doctrine S1).

### L40 — #2869 done → PR #2945; #2946 filed; #2944 started (2026-11-29)

- #2869 (worker mx1nxb6b): 5 commits → PR #2945 (gate in own group + Pdeathsig + StopLeftovers; owner record
  gate.lock.owner; waiting notes on stderr every 60 s; holder named in exit 22). kitgate teeth 30 → 48 killed, 0 lived;
  gate --cmd true 23.5 → 23.0 ms. Scratch removed; copied odd/tasks removed. Pipeline owed.
- Filed #2946 (approved): merge train StopLeftovers + cancellable gate.lock wait.
- Slot: #2944 per-hook context shares (worktree hook-shares-2944).

### L41 — D1 (#2506) done → PR #2947; detached-HEAD probe; #2948 filed; #2946 started (2026-11-29)

- D1 worker mx1n57ia: 3 commits → PR #2947 (type:feature). Merge-gate walks the first-parent chain, moving only HEAD
  of the linked worktree, restoring and verifying it; guards + flock; old path unchanged (timing not slower).
- Parent probe (rdd-start-2870, reviewed head 27ffdd01, base 07ef9dee): assess reads already_reviewed with HEAD
  attached AND detached at the same commit → the worker's main risk is closed. HEAD restored to the branch.
- Filed #2948 (approved): pipeline --per-commit review (plan odd/tasks/commit-acks-plan.md copied to main checkout).
- Slot: #2946 merge train StopLeftovers + cancellable lock wait (worktree train-leftovers-2946, on #2945's branch).

### L42 — mutant_verify (#2938) done → PR #2949; #2943 started (2026-11-29)

- Worker mx1nr91k: 2 commits → PR #2949 (type:chore). mutant_verify median 29.3 → 10.3 ms (forks 16 → 3),
  mutant_chain 53.3 → 20.7, 19 sample suites forks −19% / CPU −7.4%; all refusals proven by hand mutants; 24 suites
  byte-identical output; 300-seed differential clean. Scratch removed. Pipeline owed.
- Slot: #2943 ETXTBSY flake, shared testkit helper (worktree etxtbsy-2943).

### L43 — job-9 partial; #2946 done (local); #2948 started (2026-11-29)

- job-9: #2927 MERGED (rc=0). #2930 rc=11 restack-conflict in verify/commands.go (parity vs sources): parent merge
  commit 8563864a keeps both, verify/sources/parity tests ok, pushed; re-pipeline owed. #2942 rc=17 ci-failed:
  rsdd-go-bridge teeth on internal/budget LIVED (session.go:249-263 shard 1; hookrun.go:76 shard 3) although local
  read Lived 0 → worker resumed (mx1qhpy1) to kill them hermetically. #2941 running.
- #2946 DONE locally (worker mx1pb6a8, branch fix/train-leftovers-2946, 4 commits incl. merge of #2945's branch):
  cancellable Flock(ctx), signal→cancel, train StopLeftovers+Live, test-held flock. Deliver after #2945 merges.
  Closes trailer is on commits 3 and 4 (no rewrite allowed). Scratch removed.
- Slot: #2948 pipeline --per-commit + core/gitwalk (worktree per-commit-2948, on #2947's branch).
- #2942 CI fix: 9125302c (3 hermetic tests; budget teeth in a CI-like env without bwrap/node 197/0) pushed;
  re-pipeline owed after job-9 (with #2930, #2945).

### L44 — installer U1b + U2 done (local); D6 started (2026-11-29)

- Worker mx1lzd9n: feat/rsdd-install-port now U1 + U1b + U2 (tip 793c5724, not pushed).
  U1b: skill-drift hook calls bundle.Verify in process (hook 147 → 70 ms median; 22 recorded worlds; RED recorded).
  U2: `rsdd install harness --uninstall`; script 1454 → ~1180 lines; 147-case differential + real-installer home
  identical; apply on installed home 2533 → 29 ms (shim+RSDD_BIN). Teeth: deploy 153/1 (Close error after write,
  unprovokable), bundle 205/0.
  Delivery notes (v3 slicing): squash 0923ddca into 9cfa5bdb (staticcheck U1000); shim 1b19b93a is followed by
  45fd0ccc + 2e8707f3 → reorder at delivery; four commits over ~400 lines. Follow-up: a sixth realpath copy
  (deploy/realpath.go) → one core helper. Plan sections 7.1/7.2 copied to main checkout. Scratch removed.
- Slot: D6 run-all dead flags (worktree runall-flags-d6).

### L45 — job-9 end: #2941 gate-failed on a flaky tooth; job-10 started (2026-11-29 05:32)

- job-9 summary: #2927 MERGED; #2930 rc=11 (fixed, pushed); #2942 rc=17 (CI teeth; fixed 9125302c, pushed);
  #2941 rc=16: impacted gate 178/179, the failure is gh-visibility tooth handler-no-disarm-p THEATER (timing,
  unrelated to a docs PR) → filed #2950 (approved).
- job-10: pipelines #2930, #2942, #2945, #2941 (retry), #2949, #2947.

### L46 — #2944 done (pushed, PR after #2942); #2950 started (2026-11-29)

- Worker mx1p3aae: 4 commits on fix/hook-shares-2944 (pushed, no PR yet): one shares table hookenv/shares.go,
  every SessionStart hook through Cap.Context; Σ max(share,800) = 7,935 (65 under 8,000). retros share 1,960
  needs #2942's 1,939 → open the PR only after #2942 merges (else retros is cut on main). Headroom thin:
  retros +21, registry +20 (cut is visible with a rerun note). Teeth 0 lived on touched files; no hook slower.
  Follow-up: wire budget's mixed gate to hookenv.Bound() once both are on main. Scratch removed.
- Slot: #2950 gh-visibility flaky tooth (worktree ghv-tooth-2950).

### L47 — #2948 done (pushed, PR after #2947); #2750 started (2026-11-29)

- Worker mx1qon6y: 5 commits on feat/pipeline-per-commit-2948 (pushed; on #2947's branch; open the PR after #2947
  merges). core/gitwalk (HEAD form/move/restore/lock/guards via Prepare) shared by merge-gate and pipeline;
  `--per-commit` opt-in on rdd-start exit 16; state rdd-chain-not-walkable (27). prpipeline teeth 52 → 88 killed,
  0 lived; gitwalk 73/0; whole-range path not slower (28.1 vs 28.7 ms, noise). Real review not yet exercised:
  first real use = PR #2862 after both merge. Scratch removed.
- Slot: #2750 fetch-doc consistency (undo/repair, lock on srcregistry.Append) (worktree fetchdoc-atomic-2750).

### L48 — #2750 done → PR #2951; #2859 started (2026-11-29)

- Worker mx1shmqr: 3 commits → PR #2951 (fetch-doc undo/repair on archive and register failures; exclusive flock
  on sources/ for Append/Retarget with typed BUSY; kitmaint.FlockWait). Teeth 0 lived on 4 packages; timing noise.
  Note: #2946's branch also changes kitmaint.Flock (ctx) → expect a conflict to resolve at its delivery.
  gate/maint importers of kitmaint not run by the worker; the impacted gate covers them. Scratch removed.
- Slot: #2859 path-filter scanner shapes, fail-closed (worktree pathfilter-2859).

### L49 — #2950 done → PR #2952; #2953 filed + started (2026-11-29)

- Worker mx1sdzmb: 1 commit → PR #2952. Root cause: sigcase signalled before the watchdog's sleep existed and the
  pgrep check passed on absence; fix = armed-watchdog marker via a sleep stub, then kill -0 on the exact pid.
  Three teeth 50/50 red under load (were 12/30, 4/20, 6/20 THEATER); real lib 50/50 held. Suite median
  147.4 → 151.2 s (+2.6%, inside load noise of 30–70; the before runs that failed were THEATER). Scratch removed.
- Filed #2953 (approved): retro-gate differential `find exited -1` flake; worker started (worktree retrogate-find-2953).
- #2859 worker answers: q1 lower mergepf.go's exact modularity line (no padding); q2 consistent CRLF stays unknown
  (fail-closed), only mixed endings get the new note.
- #2953 first result (worker mx1vrpxa): cause is in the frozen/live lib, not Go: `wait "$!"` on a `< <(find)` process
  substitution in toolbelt/lib/block-files.sh loses find's status under load (bash 5.2.21; 1 in 4800 probes) →
  false "traversal incomplete" WARN in PRODUCTION too. Worker's first fix was an oracle retry in the differential;
  parent rejected it as hiding the defect → resumed (mx1yp567) to fix the lib's status read and drop the retry.

### L50 — job-10: #2942 rc=16 (unrelated K1800-h flake) → #2954 (2026-11-29)

- job-10: #2930 rc=0 (merged); #2942 rc=16: gate 979/1, the one failure `research-sdd-init.test.sh K1800-h not
  bounded: 6s` (wall-clock < 6 s vs an 8 s stall, host load 30–60). Unrelated to #2942 → re-run #2942 after job-10.
- Filed #2954 (approved); parent fix on fix/k1800h-bound-2954: stall 20 s, assert < 15 s (pass path unchanged).
  Suite + teeth running (job-11).

### L51 — #2943 done → PR #2955; installer U3 started (2026-11-29)

- Worker mx1qgsr4: 3 commits → PR #2955. Cause: parallel subtests wrote exec fixtures with os.WriteFile while a
  sibling forked (inherited write fd → ETXTBSY). Rename does NOT fix it (same inode): 1200 rounds, 4 forkers:
  plain 122, rename 47, under syscall.ForkLock.RLock 0. testkit/execfile.WriteFile is the one helper (replaced a
  private copy in verify/toolcatalog); ~45 sites moved; a guard test flags exec-mode literal writes outside it.
  TestAuditsDifferential 2/50 → 50/50. User CPU flat; secretscan +9% unresolved (probably load). Scratch removed.
- K1800-h (#2954): first run used a non-existent run-all `--only`; rerun as the suite directly (job-12).
- Slot: installer U3 (kit-source leg, profile claude) on feat/rsdd-install-port (worker started).

### L52 — #2954 → PR #2956, #2859 → PR #2957, D6 local, T4 started (2026-11-29)

- #2954 (parent fix): PR #2956. Suite with teeth: K1800-h 3s < 15s PASS, M-1800-WD PASS; the one other failure was
  `tmpdir hygiene (#1691)` from running the suite directly in the shared session TMPDIR (other processes' entries).
- #2859 (worker mx1tpjmh): 3 commits → PR #2957. Fail-closed on 9 shapes, consistent CRLF unchanged; mergepf.go
  402 → 327 lines (debt line lowered). Fleet dry run 93 workflow files: 0 changed; 9 synthetic all changed.
  Scan 250 → 139 µs. Note: PR #2853 was CLOSED unmerged. Scratch removed.
- D6 (worker mx1r9o9x, partial→continued mx20nl8z): 3 commits remove --cache (+run-all-cache.test.sh), --lane,
  --keep-tmp, --require-clean-tmp (no callers; cache measured: impacted gate reuses ≤1 suite, key setup ~56 CPU s).
  run-all.sh 2018 → 1712 lines; survivor flags byte-identical on 21 invocations; harness overhead not slower.
  Continuation: docs (CLAUDE.md §5, METHODOLOGY), dead suite-impact --deps/--deps-all, registry pin.
- Slot: T4 #2618 fold shell helpers into core/shellx (worktree shellx-2618).

### L53 — #2953 lib fix, shellx decisions, D6 surfaces (2026-11-29)

- #2953 (mx1yp567): lib fix in block-files.sh via in-band status record (`find; printf rc=`): stress old 4/48000
  lost, new 0/48000; teeth 17/17; oracle retry removed (4 commits, Closes on commit 2 → move at delivery).
  REJECTED for delivery as is: +12 ms wall / +2 ms CPU per probe (extra fork) → violates "not slower".
  Continued (mx21cj49): keep direct wait, re-run find once in the foreground only when wait gives -1/empty/127.
  Follow-up: a real 127 (find missing) still reads as complete → type it.
- T4 #2618 (mx20opqj → mx21bf5g): edge tables over 485 inputs: show.dirname and gate.baseName identical to
  shellx; budget/sweep allDigits identical to each other; gate allDigits differs only on "" (unreachable:
  guarded at all 5 call sites) → replaced; install dirname (filepath.Dir cleans) kept as dirnameCleaned
  (fidelity question), fetchdoc → urlBaseName, parity wrapper → cmdSubBasename; new shellx.AllDigits and
  shellx.ParamBase (`${s##*/}` for hookwiring + gate path0Base/lastSegment). Other-name copies (isDigits,
  bashDirname, posixDir, baseOf) → follow-up issue.
- D6 continuation needed a formal edit-surface section (prose is not authority for workers) → resent (mx20s6w5).

### L54 — job-10: #2945 rc=16 on four load flakes (2026-11-29)

- #2945 gate failed on 4 cases, none from the PR: gh-visibility THEATER ×2 (fixed by #2952), K1800-h (fixed by
  #2956), detect-tools z_guard empty guard log (filed #2958), mutant-jobs `foreign` tooth THEATER (filed #2959).
- Delivery order change: after job-10, the flake-fix PRs go FIRST (#2956, #2952, #2955), then the re-runs (#2942,
  #2945, any other rc=16), so gates stop failing on known flakes.

### L55 — SESSION CLOSED by the human (2026-11-29 ~10:20). Handoff for the next session

Stopped: job-10 (was running the gate of #2941; nothing merged by it after #2930; its orphan run-all group and a
shellx worker's orphan go test were killed by PGID); 4 workers cancelled. gate.lock is free. Stale waiters
job-1/job-2 stopped. Merged worktrees removed (rdd-start-2870, port-install-tool, port-verify-cd-physical,
port-verify-sources, port-verify-parity).

Open PRs (all need the pipeline; merge order: flake fixes FIRST):
1. #2956 K1800-h bound, #2952 gh-visibility tooth, #2955 ETXTBSY (flake fixes; gates fail without them).
2. Re-run #2942 (budget) and #2945 (gate lock owner): both rc=16 only on load flakes.
3. #2941 (doctrine S1; its gate was interrupted), #2949 mutant_verify, #2947 D1 merge-gate commit acks.
4. #2951 fetch-doc consistency (#2750), #2957 path-filter scanner (#2859).
Then open: #2944 hook shares (after #2942; branch fix/hook-shares-2944), #2946 train leftovers (local
fix/train-leftovers-2946, after #2945; expect a kitmaint.Flock conflict with #2951), #2948 --per-commit (pushed
feat/pipeline-per-commit-2948, after #2947), doctrine S2–S4 (docs/doctrine-diet-2204-s2, after #2941).

Local branches with unfinished worker work (no push):
- port-install / feat/rsdd-install-port: U1+U1b+U2 + U3 in progress (commits 59e385b6, 23536e8b, 2e94a69f,
  3d2c2cca; 1 dirty tracked file). Resume U3 from these commits. Delivery fixes still owed: squash 0923ddca
  into 9cfa5bdb, shim last, split >400-line commits.
- retrogate-find-2953 / fix/retrogate-find-flake-2953: 5 commits; 75124a28 is the fallback (re-run find once
  when wait gives -1/empty/127) — UNVERIFIED (worker cancelled before stress/teeth/timing). Closes #2953 sits on
  b00d05af → move at delivery. Verify "not slower" vs old lib before PR.
- runall-flags-d6 / chore/run-all-dead-flags-d6: 5 commits incl. ad8934f2 (--deps/--deps-all removed) and
  f94c6c87 (docs) — continuation worker cancelled before its checks: run suite-impact*, registry-layout,
  reason-codes, lints before PR.
- shellx-2618 / refactor/shellx-fold-2618: 2 commits (92f8e2f8 AllDigits+ParamBase, e44fe2a2 allDigits fold) +
  23 UNCOMMITTED tracked files (WIP of the rest of the fold). Inspect/finish; do not discard blindly.
- Also local: test/retire-frozen-legacy (#2921), status show port, ports queue (see Next Steps above).

Approved issues not started: #2958 detect-tools z_guard, #2959 mutant-jobs foreign tooth, #2736 (after #2854).
Follow-ups to file: real 127 in block-files reads as complete; other-name shellx copies (isDigits,
bashDirname, posixDir, baseOf); install dirnameCleaned fidelity; L37 list.
Stashes left untouched (stash@{0} ptwork-b1, @{1}, @{2}): review, do not drop blindly.
