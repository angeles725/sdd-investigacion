# Over-engineering audit of the research-sdd kit — 2026-11-28

Read-only audit asked for in `odd/tasks/kit-improvements-2026-11-28.md` L9. Nothing was built, no suite, gate,
mutation tool or fleet sweep was run, and no file other than this report was written.

Layout: the two summary lists come first (first 10 units, then the human decisions), then sections 1-12, then
what could not be measured.

## Method

Code state: `origin/main` at `b73a6712` (2026-11-28 18:27 -0500), read from a `git archive` extract. The shared
checkout was not touched (it is at `3c24631b`, 11 commits behind).

Each number below carries one of these tags:

| Tag | How the number was obtained |
|---|---|
| M1 | `wc -l`, `wc -m`, `du -sb`, `find \| wc -l` on the `origin/main` extract |
| M2 | `grep` / a short Python script over the extract (static; heuristics are named where used) |
| M3 | `gh run list` + `gh api .../actions/runs/<id>/jobs` (job and step start/end times) |
| M4 | CI job logs: toolbelt shards of run 46201687259 (main, 2026-11-28), `go test -race` job of run 46201687286 (main) |
| M5 | Local pipeline gate logs `~/.local/state/research-sdd/pipeline/gate-pr*.log` (15 files, 2026-11-28); gate wall time = file birth time to last write, only for logs written by one run |
| M6 | `git log` counts on `origin/main` (30-day window = since 2026-10-29: 262 commits) |
| M7 | `gh pr list --state all` (1,260 PRs), `gh issue list --state all` (1,653 issues), `git branch`, `git worktree list` |
| M8 | Text of issues, the campaign document (L3-L9) and `odd/tasks/issue-triage-2026-11-28.md` |

Size of the kit on `origin/main` (M1): 6,312 files, 38.7 MB. Go module: 755 production files / 95,250 lines,
835 test files / 137,637 lines, 3,524 testdata files / 15.9 MB, 131 package directories, 64 registered commands.
Shell: 118 non-test scripts (71 call `rsdd_exec`; 69 are thin shims), 183 toolbelt suites / 85,705 lines plus
2 install suites / 3,693 lines.

## A. First 10 units, ranked by benefit per effort

Each is one PR. "Contends" names files that the running Go-port work also edits.

| # | Kind | Unit | Evidence (section) | Saving | Proof needed | Contends |
|---|---|---|---|---|---|---|
| 1 | rule-change | `suite-impact.sh`: a diff whose files are all under `research-sdd/rsdd/` and are `*_test.go` or under a `testdata/` segment selects no toolbelt suite; `.github/` files that are not workflows or scripts do not escalate. Same path filter for the `toolbelt-tests` workflow. | 7.1 | 13-27 min of local gate per such PR (3 of 13 gates on 2026-11-28: 3,362 s), plus 4 CI shards per run | The rsdd source hash excludes those paths, so the binary is byte-identical: compare the `rsdd: built — source hash` line of the gate with main's | `tests/suite-impact.sh`, `toolbelt-tests.yml` + its fixture copy (PR #2768 edits the same script) |
| 2 | derive | Refresh `suite-durations.txt` from a measured run, then make run-all write seconds into the shard manifest so the file is regenerated, not hand-kept | 4.1, 6 | CI toolbelt wall about 500 s to about 290 s; flake hunt 48-66 min to about 30 min | Shard step times of the next 5 runs within 20% of each other | `tests/suite-durations.txt` (port PRs touch it), `run-all.sh` |
| 3 | merge | One table-driven `shim-contract.test.sh` (a row per shim: command words, extra arguments, one end-to-end smoke) replaces the contract cases of 58 slim shim suites | 1.1 | about 9,000 of 9,669 lines, 57 suite files, 57 `go build` fallbacks | Each mutant the old suites built (arguments dropped, wrong command, exit code laundered, lib guard removed) still fails the table suite, per shim | New file first (no contention); deleting old suites contends with every open port slice that adds one |
| 4 | delete | "Retire" slice for the merged ports that already have a golden replay (first batch: `maint/writercheck`, `maint/sizecheck`, `lint/reviewslices`, `serial/console`, `corpus/migratebacklogs`, `retro/verifyretro`, `eval/scoreloop`, `core/secretscan`, `core/cleancheck`) | 2 | per package: the frozen script, its `!nodiff` files; batch total about 4,900 frozen lines and 900 test lines; `maint/writercheck` alone is 111 s of every `-race` run | `go test -tags nodiff ./<pkg>` green (it already builds without those files) and package teeth "Lived 0" before and after | Only the named packages; none is in a running port |
| 5 | delete | Drop the 30 redundant frozen library copies by pointing each differential test at one shared frozen `lib/` | 2.3 | 380,884 bytes, 30 files | The `legacy_pin` hashes stay equal; differential tests green in CI | `internal/verify`, `internal/retro/*` testdata (T4 and the status port read them) |
| 6 | move | Land PR #2783 (CLAUDE.md §5 detail to `tests/GATES.md`, open since 2026-11-11) and move the rest of §5 with it | 9 | up to 26,343 of 57,425 characters read by every session in this repo | `ci-workflow-doc-consistency` and `doctrine-absence` suites green; every `SENTINEL-` term still found by grep | `CLAUDE.md` (8 commits in 30 days) |
| 7 | delete | Retire `lib/gap-rows.sh` and `lib/target-paths.sh`; inline the 39-line `lib/hook-emit.sh` into `lib/rsdd-exec.sh` | 5.1 | 354 lib lines, `target-paths.test.sh` (560), `hook-emit.test.sh` (145) | The Go tests that read the live files (`core/kit/differential_test.go`, `testkit/parity/crosscheck_test.go`) are repointed to frozen copies first | `lib/rsdd-exec.sh` (PR #2862), `tests/suite-impact.sh` |
| 8 | derive | Replace `GO_SRC` / `GO_NO_TYPED` and `planted-lib-scripts.txt` by lists computed from the shims and the command table | 6 | two files that 24 and 26 of the last 262 commits edited | The derived list equals the hand list on `origin/main` (diff shown in the PR) | `tests/reason-codes.test.sh`, the fixture list (every port PR) |
| 9 | merge | One `rsdd hook sessionstart` command runs the eight SessionStart checks in one process and emits one envelope; `rsdd sweep all` calls them in process | 8, 10 | 8 bash starts + 8 rsdd starts per session become 1; 16 hook/non-hook shim files become 2 | Envelope byte-identical to the concatenation of today's eight on the frozen fixtures; aggregate characters reported before and after | `.claude/settings.json`, `internal/sweep`, `internal/verify`, `internal/hook` (the hook port unit of L5) |
| 10 | rule-change | Flake hunt files one issue for an environment failure (`FATAL: cannot build rsdd`, `degraded: rsdd-…`) instead of one per suite; the three warnings that fire on every gate are fixed or removed | 11 | 27 false issues in one class; 4 permanent warning lines per gate | Re-run the classifier over the artifacts of run 46150398759: 1 issue, not 27 | `maint/kit-flake-hunt.sh` or the port in PR #2865 |

## B. Items that need a human decision

| # | Decision | Evidence | Recommendation |
|---|---|---|---|
| D1 | Accept a chain of per-commit review acknowledgements in the merge gate (#2506), so a port lands as one PR instead of 8-12 stacked slices | L6, L7; each slice pays one local gate (13-27 min, M5) and one CI round (8-11 min, M3) | Approve #2506. It removes the slicing that the review budget forces, which is the largest process cost found |
| D2 | Clean the branch and worktree backlog | M7: 505 remote branches, 381 of them with a merged PR and 58 with a closed PR; 463 local branches (158 merged PR, 52 closed PR, 234 no PR, 23 `backup/`); 42 worktrees; 31 directories under `sdd-investigacion-worktrees/` that are not registered worktrees; 2.5 GB | Delete remote branches of merged and closed PRs and turn on "automatically delete head branches". Deletion is destructive, so it needs your word; the `backup/*-premode` branches go once their chains merge |
| D3 | Review lineage `review-b816fb495d971772` is stuck in `correction_required` on a false positive (L7) | L7 | Abandon it with `operator_disposition` |
| D4 | Fate of `internal/testkit/parity` once the frozen scripts are gone | 1,810 production lines, 2,770 test lines, 582 testdata files; imported by 5 test packages; `make parity` has no caller in CI (M2) | Delete it with the last frozen script; convert its cases that have no golden twin to goldens first |
| D5 | Run the whole Go test set twice per CI run (`go test -race` 373-623 s and plain `make test` 311-546 s) | M3 | Keep `-race` as the one whole-module run; reduce `rsdd-go-test` to the panic-boundary control plus the one `!race` file. Saves 5-9 runner-minutes per run, not wall time |
| D6 | `run-all.sh` flags with no caller in CI, scripts, Go code or skills: `--cache`, `--lane`, `--require-teeth`, `--keep-tmp`, `--require-clean-tmp` | section 8 | Wire `--cache` into the pipeline gate or delete it with its 326-line suite; keep `--require-teeth` (it alone reports teeth debt); delete `--lane` only if the 8 lane-aware suites take the lane from the environment, which they already do |
| D7 | Doctrine diet (#2204, approved 2026-10-12, not started): the size of the always-read core | section 9: HOT-CORE of METHODOLOGY is 94,245 characters against a 100,000 budget; PROMPT-LOOP 136,904 | Set a target (suggest 40,000 characters for the core) and lower the budget constant in `hotcore-budget.test.sh` in the same PR, so the ratchet shrinks |
| D8 | Tools with no reference outside their own registry row, suite and Go port: `kit-merge-train`, `migrate-backlogs` (a one-time migration), `pslint`, `palette-lexicon-agents`, `zip-metadata`, `qnx6-read` | M2, section 8 | Usage is not logged (#2231 not started), so this audit cannot say "unused". Decide per tool; `migrate-backlogs` and `kit-merge-train` are the two I would retire |
| D9 | Fourteen how-to documents in `toolbelt/` that are not about the kit (Cloudflare, Vercel, Windows SSH, mini-PC deploy, BACnet trend log; about 170 KB) | M1 | Move them to `research-sdd/docs/howto/` or to the target that owns them; three have no reference at all |
| D10 | Characterization tests of scripts that are not ported yet run in every CI run (`internal/install/deploy`: 8 production lines, 1,153 test lines, 182 testdata files, 76 s under `-race`, on main since 2026-11-06) | M1, M4 | Keep, and give the install port priority; or move them behind an opt-in tag until the Go code lands |
| D11 | The globally installed launcher names a port worktree as the kit checkout (`.../sdd-investigacion-worktrees/port-flake-hunt/research-sdd`, from the session's AGENTS.md) | this session's instructions | Reinstall from a checkout of `main`. When that worktree is removed every session's sweeps lose their kit |
| D12 | #2163 still needs its choice (keep with a marker, downgrade, or remove), as L9 already says | L9 | Not audited here |

## 1. Duplicate test coverage: shell suites of shims against the Go tests

69 scripts are thin `rsdd_exec` shims (9-42 lines). 62 of them have their own suites: 76 suites, 23,903 lines,
2,319 cases in the core tier (M1; case counts are the `== N passed` lines of the CI shard logs, M4). Seven shims
have no suite of their own (`corroborate-capa`, `corroborate-floss`, `corroborate-kaitai`, `kit-gate`,
`kit-wait-merge`, `palette-lexicon-agents`, `research-sdd-archive`), which already contradicts CLAUDE.md §5
"Every toolbelt script must have a companion `*.test.sh`".

### 1.1 Slim shim suites: 58 suites, 9,669 lines, 787 cases

Split used: at most 300 lines and at most 30 cases (M2). Each one re-writes by hand the same contract for a
9-15 line file: the shim exists and is executable (38 of 58 mention it), the arguments reach the binary verbatim
(50), a missing `rsdd-exec.sh` is a typed degraded line (36), an unusable binary is a typed degraded line (45), a
symlinked invocation (28), then 2-5 end-to-end cases and 3-5 shim mutants (57). 43 of the 58 carry their own
`go build` fallback block. The behaviour behind most of these cases lives once, in `lib/rsdd-exec.sh`, which has
its own suite (`rsdd-exec.test.sh`, 1,496 lines, 604 cases).

- Only re-assert what is pinned elsewhere: the missing-lib, unusable-binary and symlink cases (they test
  `rsdd-exec.sh` again), and every end-to-end case whose header says the rule "is pinned in Go" (for example
  `sweep-audits.test.sh` cases 8-12, mapped one by one in `odd/tasks/sweep-audits-go.md` L3).
- Must stay, as the only black-box proof of the shim: per shim, the command words and the fixed extra arguments
  (`--kit`, `--toolbelt`, `--prog`), verbatim argument pass-through, exit code pass-through, and one smoke case
  through the real binary. That is one table row per shim.
- Proposed: unit 3 (one table-driven suite). Saving about 9,000 lines and 57 files. Risk: a shim with unusual
  argument mapping (`scan-firmware.sh`, `corroborate-java.sh`, 31-42 lines) needs its own row shape.

### 1.2 Fat shim suites: 18 suites, 14,234 lines, 1,532 cases

These are the old rule suites, kept and pointed at the shim. Their headers say the rule is pinned in Go, and
`--prove-teeth` in all of them now mutates only the shim, so by the kit's own maxim ("a test that never goes red
is theater") the rule cases have no shell mutant behind them any more.

| Suite | Lines | Cases | Go package that pins the rules | Shim cases that must stay |
|---|---|---|---|---|
| `verify-state.test.sh` | 3,850 | 294 | `internal/verify` (`statecases_test.go`, `state-goldens.json`, fuzz, mutants) | the SHIM-1..3 cases behind teeth A-C |
| `verify-registry.test.sh` | 2,304 | 137 | `internal/verify` (`registry_diff_test.go`, `registry_prod_diff_test.go`) | S1-S5 |
| `detect-tools.test.sh` | 1,239 | 39 | `internal/install` | the `--prog` hand-off and harness-level controls |
| `fetch-doc.test.sh` | 1,105 | 59 | `internal/sources/fetchdoc` (52 recorded scenarios) | shim mutants block; 10 cases are already typed SKIPs |
| `scan-secrets.test.sh` | 1,072 | 93 | `internal/core/secretscan` (296 recorded cases) | shim mutants block; 8 typed SKIPs |
| `clean-check.test.sh` | 610 | 130 | `internal/core/cleancheck` (90 recorded scenarios) | #1659 symlinked invocation, shim mutants |
| `kit-writer-check.test.sh` | 464 | 180 | `internal/maint/writercheck` (163 recorded scenarios) | shim mutants block |
| `verify-corrections-{binding,precision,residuals}.test.sh` | 961 | 120 | `internal/verify/corrections` | `lib/vc-shim-teeth.sh` (3 mutants, shared) |
| `kit-size-check.test.sh` | 381 | 104 | `internal/maint/sizecheck` (83 recorded scenarios) | dispatch tooth |
| `kit-pr-pipeline.test.sh` | 362 | 45 | `internal/maint/prpipeline`, `gate`, `waitmerge` | the only end-to-end run of the three shims together |
| `verify-registry-json`, `-wired-exec` | 649 | 81 | `internal/verify`, `core/hookwiring` | the shim failure arm |
| `verify-tool-catalog.test.sh` | 335 | 20 | `internal/verify/toolcatalog` | cases 13-16 |
| `check-gap-drift.test.sh` | 309 | 63 | `internal/verify/gapdrift`, `core/gaprows` | S1, S2 |
| `return-token-gate.test.sh` | 281 | 42 | `internal/gate` | none marked; the header says "TEETH: none here" |
| `resume-state.test.sh`, `resume-render.test.sh` | 523 | 150 | `internal/status/resume` (202 golden files) | the `shim-$_n` mutants |

- Proposed: reduce each to its shim cases plus 3-5 end-to-end smoke cases, one suite per PR, starting with the
  two largest. Saving: about 12,000 lines and about 1,400 cases; 449 s of recorded duration (stale figures, see
  4.1). `kit-pr-pipeline.test.sh` stays whole.
- Proof a removal needs: for every deleted case, the Go test that pins it is named (the port documents already
  hold such maps), and the Go package's teeth read "Lived 0" before and after.
- Risk: after the retire slices (section 2) the Go side keeps goldens only; a shell case that Go pins only
  through the live differential loses its pin. Order per port: goldens complete, then retire, then slim the suite.
- Contends: `verify-state.test.sh` and `verify-registry.test.sh` with T4 and the status port.

## 2. Frozen legacy scripts and differential tests

43 packages keep frozen copies of the bash (or Python) originals under `testdata/legacy`, `testdata/frozen`,
`testdata/*-legacy` or `testdata/<tool>/legacy`: 206 files, 43,760 lines, 2,556,034 bytes (M1). 84 test files
tagged `!nodiff` (13,616 lines) run them, and 13 untagged test files still execute them (6 are on the
`oracleAllow` debt list in `testkit/archtest/oracletags_test.go`).

Columns (M2, a static scan; "helpers" is a regex match of names, so read it as "check these files", not as proof):
frozen = files / lines; diff = `!nodiff` files that run the frozen script (their lines); untagged = files that
exec it and are built in every mode; replay = test files that read a golden without the `!nodiff` tag / recorded
cases found in golden JSON maps or case directories (`0?` = none found by the scan); helpers = other test files
that use a name defined in the files to delete; race = seconds of the package in the `go test -race` CI job (M4).

| Package | frozen | diff | untagged | replay | helpers | race s |
|---|---|---|---|---|---|---|
| `bacnet` | 1 / 386 | 1 (227) | - | 0 / 0? | 1 | 5 |
| `budget` | 1 / 321 | 2 (647) | `helpers_test.go` | 1 / 0? | 4 | 8 |
| `core/adapter` | 4 / 1917 | 1 (604) | - | 2 / 463 | 7 | 12 |
| `core/cleancheck` | 2 / 637 | 2 (150) | - | 1 / 90 | 2 | 13 |
| `core/gaprows` | 2 / 110 | 1 (184) | - | 1 / 1 | 2 | 4 |
| `core/hookwiring` | 3 / 511 | 0 (0) | `differential_test.go` | 0 / 0? | 2 | 8 |
| `core/secretscan` | 1 / 664 | 1 (116) | - | 2 / 296 | 3 | 36 |
| `corpus` | 1 / 755 | 2 (244) | `archive_harness_test.go` | 3 / 127 | 7 | 34 |
| `corpus/catalog` | 1 / 70 | 1 (198) | - | 2 / 75 | 0 | 5 |
| `corpus/migratebacklogs` | 2 / 399 | 1 (150) | - | 1 / 283 | 0 | 5 |
| `corroborate/capa` | 1 / 615 | 4 (1019) | - | 3 / 5 | 5 | 36 |
| `corroborate/floss` | 1 / 519 | 2 (441) | `world_test.go` | 2 / 2 | 9 | 3 |
| `corroborate/java` | 1 / 849 | 1 (352) | - | 1 / 0? | 2 | 13 |
| `corroborate/pcap` | 2 / 502 | 2 (245) | - | 2 / 808 | 1 | 18 |
| `eval/scoreloop` | 1 / 960 | 1 (104) | - | 1 / 340 | 0 | 53 |
| `formats` | 4 / 1115 | 4 (934) | - | 2 / 3959 | 17 | 33 |
| `gate` | 7 / 2245 | 4 (510) | `mergeharness_test.go`, `retrogate_harness_test.go` | 3 / 10 | 23 | 82 |
| `install` | 2 / 725 | 2 (389) | - | 2 / 1 | 2 | 30 |
| `install/deploy` | 2 / 2080 | 2 (164) | - | 4 / 180 | 4 | 76 |
| `install/tool` | 1 / 254 | 0 (0) | - | 0 / 1694 | 0 | n/a |
| `lint` | 8 / 1686 | 1 (132) | `helpers_test.go` | 1 / 10 | 8 | 82 |
| `lint/reviewslices` | 1 / 136 | 1 (70) | - | 2 / 142 | 0 | 12 |
| `maint` | 54 / 181 | 0 (0) | - | 0 / 0? | 3 | 1 |
| `maint/gate` | 2 / 135 | 1 (174) | - | 0 / 0? | 2 | 2 |
| `maint/prpipeline` | 4 / 412 | 1 (214) | - | 0 / 0? | 6 | 11 |
| `maint/sizecheck` | 1 / 335 | 1 (59) | - | 1 / 83 | 0 | 17 |
| `maint/waitmerge` | 2 / 154 | 1 (148) | - | 0 / 0? | 0 | 3 |
| `maint/writercheck` | 1 / 382 | 1 (81) | - | 1 / 163 | 5 | 112 |
| `retro/reconcile` | 4 / 2968 | 2 (148) | `guards_test.go` | 4 / 354 | 9 | 37 |
| `retro/stage` | 3 / 1054 | 2 (127) | `harness_test.go` | 2 / 51 | 3 | 19 |
| `retro/stageissues` | 5 / 3787 | 1 (78) | - | 2 / 1934 | 10 | 28 |
| `retro/verifyretro` | 2 / 1178 | 2 (148) | - | 2 / 158 | 0 | 4 |
| `serial` | 2 / 1096 | 1 (401) | - | 2 / 262 | 3 | 13 |
| `serial/console` | 1 / 140 | 1 (99) | - | 3 / 192 | 0 | 6 |
| `sources/fetchdoc` | 1 / 649 | 2 (87) | - | 1 / 52 | 7 | 6 |
| `status/resume` | 3 / 319 | 1 (126) | - | 3 / 202 | 0 | 39 |
| `status/show` | 23 / 2725 | 7 (1273) | - | 5 / 9 | 34 | 65 |
| `sweep` | 13 / 1651 | 10 (1009) | - | 10 / 5 | 16 | 51 |
| `verify` | 22 / 6125 | 6 (1397) | `kitclean_test.go`, `statehelpers_test.go`, `differential_test.go`, `skilldrift_helpers_test.go` | 3 / 0? | 25 | 82 |
| `verify/block` | 3 / 1697 | 2 (255) | - | 4 / 0? | 6 | 57 |
| `verify/corrections` | 3 / 682 | 3 (424) | - | 0 / 0? | 4 | 23 |
| `verify/gapdrift` | 4 / 404 | 1 (196) | - | 1 / 1 | 0 | 7 |
| `verify/toolcatalog` | 4 / 230 | 2 (292) | - | 2 / 1 | 0 | 3 |

Notes on the table: `verify` has `testdata/state-goldens.json` and `registry-hook` goldens and `verify/block` has
`block-goldens.json` (822 KB) with `block-cases.txt` (44,083 lines); the scan counted no cases there because they
are not JSON maps in a `golden` directory. `install/tool` and `install/deploy` are ports in progress (data and
tests landed before the code). `core/adapter/testdata/frozen` holds the Python `analysis_manifest.py` oracle that
`corroborate/floss` and `corroborate/pcap` also run.

### 2.1 How many bash runs one `go test` makes

Not measured (it needs a run). Two proxies:

- Where the differential walks a scenario list recorded as one golden map, each scenario is one legacy run:
  `maint/writercheck` 163 (plus two git clones per scenario: 112 s under `-race`, the slowest package),
  `lint/reviewslices` 142, `eval/scoreloop` 340, `retro/reconcile` 354, `retro/verifyretro` 158,
  `corpus/migratebacklogs` 283, `core/secretscan` 296, `core/cleancheck` 90, `maint/sizecheck` 83,
  `serial/console` 179, `sources/fetchdoc` 52, `retro/stage` 51 (M2: keys of the golden JSON).
- CI cost: the 43 packages sum to 1,153 s of the 1,315 s of package time in the `-race` job (M4), which
  runs on 4 CPUs in 373-623 s wall. The same tests run a second time without `-race` in `rsdd-go-test`.

### 2.2 What a "retire" commit deletes, per merged port

Rule that makes it mechanical: `make teeth` already builds every package with `-tags nodiff`, so a package is
known to compile and pass without its `!nodiff` files. A retire commit therefore deletes:

1. the frozen directory (column "frozen");
2. every `!nodiff` file that runs it (column "diff");
3. the `legacy_pin_test.go` hash pins of the deleted files (present in `retro/stage`, `retro/reconcile`,
   `verify`, `install/deploy`);
4. the build tag of the `nodiff` twin files, which become the only variant (`maint/writercheck/oracle_nodiff_test.go`,
   `core/adapter/world_golden_test.go`);
5. the package's line in `oracleAllow` when it has one.

It keeps: every golden (`testdata/golden*`, `goldens`, `recorded`, `replay`, `*-goldens.json`, `*-cases.txt`),
the golden replay tests, the unit tests, and the `-update-golden` flag only if it can still regenerate from the
Go command (otherwise the flag goes too, since its source is gone).

It breaks, and the commit must fix: the "untagged" files, which exec the frozen script in every build mode and
are shared harnesses (`gate/mergeharness_test.go`, `gate/retrogate_harness_test.go`, `lint/helpers_test.go`,
`corpus/archive_harness_test.go`, `retro/stage/harness_test.go`, `retro/reconcile/guards_test.go`,
`budget/helpers_test.go`, `core/hookwiring/differential_test.go`, `corroborate/floss/world_test.go`, four files in
`verify`); and any `-update` path that records goldens from the script.

Ready now (replay present, no untagged runner, few helper users): `maint/writercheck`, `maint/sizecheck`,
`lint/reviewslices`, `serial/console`, `corpus/migratebacklogs`, `corpus/catalog`, `retro/verifyretro`,
`eval/scoreloop`, `core/secretscan`, `core/cleancheck`, `core/gaprows`, `status/resume`, `sources/fetchdoc`,
`verify/gapdrift`, `verify/toolcatalog`.

Need goldens recorded first (no replay found): `bacnet`, `corroborate/java`, `maint/gate`, `maint/prpipeline`,
`maint/waitmerge`, `maint`, `core/hookwiring`, `verify/corrections`, and the registry and skill-drift halves of
`verify`. For these, deleting the differential today would delete the only parity proof.

Proof per retire commit (L9): package teeth "Lived 0" before and after, and the `-race` seconds of the package
before and after. Saving if all 43 retire: 43,760 frozen lines, 13,616 test lines, 2.5 MB, and most of the
bash-spawning share of the Go test time.

### 2.3 Redundant copies inside the frozen trees

30 frozen files are byte-identical copies of another frozen file: 380,884 bytes (M2, sha1). `block-files.sh` is
frozen 6 times, `target-paths.sh`, `retro-status.sh` and `kit-maint-common.sh` 4 times each, `retro-grammar.sh`,
`kit-wait-merge.sh`, `kit-gate.sh`, `state-files.sh`, `gap-rows.sh` 3 times each. 35 frozen files are also
byte-identical to a file still live in `toolbelt/` or `install/` (unported scripts and live libs), so the "frozen"
copy and the original can drift apart silently once the live file is edited. Unit 5 removes the copies; the
retire slices remove the rest.

Contention: `internal/verify`, `internal/status/show`, `internal/retro/*`, `internal/gate` are read by T2-T4 and
the status port; retire those packages only after their open PRs (2854, 2855, 2772) land.

## 3. Oversized recorded data

Totals (M1): Go `testdata` 3,524 files / 15,862,904 bytes; `toolbelt/tests/fixtures` 554 files / 398,589 bytes
(46 directories); `install/tests` 5 files / 290,085 bytes. The shell fixtures are small; the weight is in the Go
goldens.

Top 20 Go testdata trees by bytes (per `internal/<pkg>/testdata/<entry>`):

| Bytes | Files | Tree | Could it be generated or reduced? |
|---|---|---|---|
| 1,633,407 | 9 | `status/show/testdata/golden` | Five files of 211-451 KB each (`s3`-`s7.golden`): whole-report goldens of large synthetic corpora. Reduce: keep one large case, shrink the others to the rows each scenario asserts |
| 1,549,185 | 1 | `core/retrogrammar/testdata/oracle-cases.txt` | Recorded answers of the bash grammar for generated inputs. Cannot be regenerated once the bash lib is deleted; keep, but it is a candidate for compression of repeated cases |
| 1,357,917 | 5 | `corroborate/capa/testdata/goldens` | `wrap.json` and `jsonread.json` are 450 KB each: generated-case tables. Reduce by sampling boundaries instead of the full product |
| 1,187,330 | 3 | `core/adapter/testdata/goldens` | 319 + 93 manifest cases recorded from the Python oracle; same remark |
| 928,138 | 12 | `formats/testdata/zip` | `inventory.json` 600 KB, `stored_inspect.json` 257 KB (1,274 cases) |
| 822,227 | 1 | `verify/block/testdata/block-goldens.json` | pairs with `block-cases.txt` (737,579 bytes, 44,083 lines): the cases could be generated at test time from a seed, only the goldens stored |
| 737,579 | 1 | `verify/block/testdata/block-cases.txt` | see above |
| 467,247 | 454 | `retro/stageissues/testdata/golden` | one file per case; fine in bytes, heavy in file count for reviews |
| 453,197 | 202 | `status/resume/testdata/golden` | same |
| 377,324 | 6 | `corroborate/pcap/testdata/goldens` | 808 recorded cases |
| 253,492 | 180 | `install/deploy/testdata/golden` | port in progress |
| 252,077 | 15 | `verify/testdata/legacy` | frozen scripts: deleted by retire |
| 249,598 | 1 | `serial/console/testdata/recorded` | 179 scenarios |
| 246,487 | 1 | `core/retrogrammar/testdata/oracle-docs.txt` | inputs of the first row |
| 227,869 | 5 | `retro/stageissues/testdata/legacy` | frozen: deleted by retire |
| 215,777 | 509 | `corpus/testdata/archive` | 508 small files of archive scenarios |
| 213,164 | 335 | `install/tool/testdata/recorded` | port in progress |
| 204,542 | 1 | `retro/reconcile/testdata/golden` | 354 cases |
| 201,852 | 1 | `core/gaprows/testdata/golden` | one golden for a 304-line package |
| 190,436 | 23 | `status/show/testdata/legacy` | frozen: deleted by retire |

By file count the largest are `testkit/parity/testdata/parity` (582 files, 155 KB; decision D4), `corpus/testdata/archive`
(509), `retro/stageissues/testdata/golden` (454), `install/tool/testdata/recorded` (335).

Findings:

- Recorded data is what the native review cannot hold: L7 records `lens_context_budget_exceeded` on data slices.
  One file per case (454, 335, 202, 180 files) also made PRs of 80-500 files (#2885: 100 files, #2909: 80,
  #2867: 501). Proposed rule: one golden map per scenario family (as `maint/writercheck/scenarios.json` does),
  not one file per case. Saving: file count, not bytes.
- Frozen trees are 2.5 MB of the 15.9 MB and go away with section 2.
- Generated-case goldens above 400 KB (`capa`, `adapter`, `zip`, `verify/block`, `status/show`) are 6.7 MB, 42%
  of all testdata. Reducing them needs a per-package look at which cases kill mutants; the proof is package teeth
  "Lived 0" with the reduced set. Risk: medium, these are the parity record that stays after retire.
- Largest shell files are suites, not fixtures: `research-sdd-status.test.sh` 536 KB, `research-sdd-init.test.sh`
  401 KB, `research-sdd-install.test.sh` 262 KB, `verify-state.test.sh` 246 KB, `run-all.test.sh` 245 KB.

Contention: every running port adds testdata under its own package only; the rule change affects their briefs.

## 4. Slow suites and gates

### 4.1 Recorded suite durations (`tests/suite-durations.txt`)

The file was seeded on 2026-11-02 (#2504) and holds 145 entries summing to 7,241 s (M1). It is stale, and the
staleness is measurable:

- 41 of the 178 core suites are not listed and weigh the default 6 s, among them the two largest suites of the
  corpus: `research-sdd-status.test.sh` (7,683 lines, 672 cases) and `research-sdd-init.test.sh` (4,931 lines,
  980 cases). 8 entries name suites that no longer exist (the aggregate prints them on every run) (M4).
- Five of the ten heaviest weights belong to suites that were since rewritten as shim suites, and a sixth names a deleted suite.
- Result in CI (M3, last 5 runs): the run step of shard 1 takes 475-517 s, shards 2-4 take 142-279 s, while the
  aggregate prints "predicted 1803 s for this shard (all 4 shards: min 1802 s, max 1803 s)".

Top 20 by recorded seconds, with what the file on `origin/main` looks like now (M1, M2, M4):

| Recorded s | Suite | Lines / cases now | Likely reason for the time (from reading) |
|---|---|---|---|
| 691 | `pi-hooks` | 314 / 81 | 22 `node` runs with type stripping, 10 mutants |
| 686 | `mutant` | 926 / 251 | 218 mutant-helper calls; each builds and runs a mutant copy |
| 649 | `java-fidelity-experiment` | 159 / 11 | weight is from before the port: now a shim suite |
| 537 | `merge-gate` | 174 / 26 | same: now a shim suite |
| 469 | `verify-session-budget` | 127 / 13 | same; 6 `bwrap` uses, 2 `go build` fallbacks |
| 410 | `stage-retro-issues` | 116 / 11 | same |
| 206 | `research-sdd-status-deferred-populations` | 184 / 14 | runs the 2,642-line status script per case |
| 203 | `run-all-cache` | 326 / 79 | runs `run-all.sh` on staged corpora, 7 `bwrap` uses |
| 198 | `research-sdd-archive` | deleted | stale entry |
| 193 | `decompile-java` | 166 / 17 | weight from before the port |
| 152 | `table-reader-parity` | 209 / 42 | sources six scripts and libs per case |
| 143 | `mutant-jobs` | 173 / 32 | 11 `sleep` calls, 54 mutant calls (job-slot timing) |
| 133 | `verify-registry` | 2,304 / 137 | 137 end-to-end runs through shim and binary in sandbox kits, 13 `bwrap` uses |
| 131 | `verify-skill-drift-hook` | 171 / 15 | weight from before the port |
| 130 | `kit-merge-train` | 125 / 16 | weight from before the port |
| 130 | `ensure-remote` | 228 / 18 | weight from before the port |
| 121 | `research-sdd-install` | 3,440 / 420 | 420 cases, 60 mutant calls, each in a scratch HOME |
| 120 | `gh-visibility` | 529 / 92 | 18 `sleep` calls and 14 `timeout` uses (hung-gh cases) |
| 118 | `sweep-retros` | 189 / 16 | weight from before the port |
| 118 | `run-all` | 3,414 / 268 | runs `run-all.sh` itself per case, 34 mutant calls |

Real per-suite seconds could not be measured: run-all prints none, and with `-j` the CI log has one timestamp
for all suites (#2230 is open). Proposed: unit 2. Saving: about 200 s of wall per CI run of `toolbelt-tests`
(two runs per merged PR: the PR and the push), and about half of the flake-hunt wall.

### 4.2 CI wall time, last 5 completed runs per workflow (M3)

| Workflow | Wall s (newest first) | Where it goes |
|---|---|---|
| `toolbelt-tests` | 664, 511, 535, 496, 493 | shard 1: 475-517 s; shards 2-4: 184-279 s; shellcheck 61-88 s; join 6-12 s. Sum of the four run steps in run 46201687259: 988 s |
| `rsdd-go` | 697, 488, 419, 596, 416 | `go test -race`: 373-623 s; `rsdd-go-test` (the same tests without race): 311-546 s; three teeth shards: 38-261 s each |
| `pr-check` | 208, 197, 47, 93, 162 | five jobs of 3-9 s each; the wall is runner pick-up, not work. One cancelled duplicate run per PR push |
| `flake-hunt` | 2,859, 2,944, 3,961, 3,619, 3,034 | shard 1: 2,854-3,956 s; shards 2-4: 937-1,972 s (same stale weights). The four scheduled runs failed; the newest (dispatch, after #2851) passed |

Slowest Go packages under `-race` (M4, run 46201687286): `maint/writercheck` 112 s, `lint` 82, `verify` 82,
`gate` 82, `install/deploy` 76, `status/show` 65, `verify/block` 57, `eval/scoreloop` 53, `sweep` 51,
`status/resume` 39; 96 packages, 1,315 s of package time in total.

### 4.3 Local gate (M5)

Full gate (`run-all.sh --impacted origin/main --prove-teeth`, escalated to all 178 suites, 10,724 cases):
1,079-1,619 s at `-j 4` (five single-run logs) and 759-1,197 s at `-j 6` (four logs), while other workers loaded
the host. A non-escalated gate (59 suites) took 406 s. The gate holds `gate.lock`, so these times are serial
across all deliveries.

Contention: `suite-durations.txt` and `run-all.sh` (one writer; #2230, #2376, #2757 also want `run-all.sh`).

## 5. Dead or unreferenced code

### 5.1 The three libs the triage called consumer-free (M2, grep over scripts, suites, hooks, installers, CI, Go)

| Lib | Lines | Real consumers on `origin/main` | Verdict |
|---|---|---|---|
| `lib/hook-emit.sh` | 39 | **`lib/rsdd-exec.sh:325` sources it at run time** for the degraded SessionStart headline; `rsdd-exec.test.sh` stages and deletes it; `hook-emit.test.sh` (145 lines); `suite-impact.sh` `WIDE_NAMED` | Not dead. The triage is wrong here. Inline its one function into `rsdd-exec.sh`, then delete the file and its suite |
| `lib/gap-rows.sh` | 109 | No script. `table-reader-parity.test.sh` sources it for one case and one tooth; `stage-libs.test.sh` names it in fixture text. Go uses its own frozen copy | Deletable after removing that case and tooth |
| `lib/target-paths.sh` | 206 | No script. `target-paths.test.sh` (560 lines), `retro-grammar.test.sh` (`LIB_TP`), `enforcement-e2e.test.sh` (stages it), `suite-impact.sh` `WIDE_NAMED`, and two Go tests that read the **live** file: `core/kit/differential_test.go:45`, `testkit/parity/crosscheck_test.go:13` | Deletable after those two Go tests are repointed to a frozen copy (or retired) and the three suites edited |

No installer or template copies `toolbelt/lib` (grep of `install/*.sh`, `templates/*`: no match), and no workflow
or `.claude/settings.json` names these files.

Other libs, consumers still in bash (confirms L8): `corpus-markers` (init), `gh-visibility` (init, status),
`state-files` (state-update, init, status), `focus-prefix` (state-update, status), `blocked-rows` (status),
`retro-status` (status), `block-files` (verify-parity, coverage-map, status), `tool-env` (corroborate-java,
jvm-callgraph, decompile-net, decompile-native), `retro-grammar` (lint-substitution), `hook-wiring` (status).

A wider fact behind this: 31 Go test files name a path under the live `toolbelt/` (M2). Each is a reason a bash
file cannot be deleted without touching Go tests, and the reason 8 packages sit in `teeth-debt.txt` (#2592).

### 5.2 Go packages and exported functions

- Packages no production code imports (M2, import scan): `core/reasons/gen` (a generator, 225 lines),
  `install/deploy` (8 production lines; tests only, see D10), `sources/runner/runnertest` and the `testkit/*`
  packages (test support, expected). No dead domain package was found.
- Exported functions of `internal/core/*` and `internal/cli` with no caller outside their package: the grep
  heuristic found none. This is weak evidence (it cannot see methods or aliased imports); the pinned
  `staticcheck` U1000 run is the real instrument and was not run.
- `ExitMap` in the command table has one user (`verify state`).

### 5.3 Registry rows and reason codes for things that no longer exist

- `tool-registry.md` + `tool-registry.d/`: no row names a script that is missing from the tree, except in prose
  about former tools (`maint/kit-rdd-start.py`, `kit-rdd-drive.py`, `serial-frame_analyze.py`,
  `serial-frame_capture.py`) and one admitted gap (`ghidra-string-selector.test.sh`: "there is no" such suite).
- `reason-codes.v1.md` + `reason-codes.d/`: every script named as an emitter exists.
- `rsdd/docs/adding-a-command.md` section 6 says "`make parity` is a placeholder until the differential runner
  lands"; the Makefile has a real `parity` target. Stale sentence.
- `suite-durations.txt`: 8 entries for deleted suites (section 4.1). `impact-blindspot.txt:36`: a stale
  `lint-block` line (#2406, open since 2026-11-01).
- `sweep-all.sh` and `rsdd sweep all`: see section 8 (a layer that only forwards).

Proposed: unit 7. Saving: 354 lib lines, 705 suite lines, 3 entries of `WIDE_NAMED`. Proof: after the delete,
`grep -r` for the three file names over scripts, suites, Go and CI returns only frozen copies and history text;
the full gate and the Go bridge are green. Risk: low for `gap-rows`, medium for `target-paths` (two Go oracles).
Contention: `lib/rsdd-exec.sh` is edited by PR #2862; `tests/suite-impact.sh` by PR #2768.

## 6. Hand-kept lists that could be derived

"Commits" = commits on `origin/main` that touch the file, all time / since 2026-10-29 (M6; 262 commits in that
window). Conflict counts were not measured; commit frequency under parallel port lanes is the proxy.

| List | Entries | Commits | Who edits it | Could be derived from |
|---|---|---|---|---|
| `tests/fixtures/lib-resolution/planted-lib-scripts.txt` | 68 | 25 / 24 | every port PR (a script changes how it finds `lib/`) | `grep -l` of the scripts that source `lib/` or call `rsdd_exec`; the list is that enumeration written down |
| `GO_SRC` / `GO_NO_TYPED` in `tests/reason-codes.test.sh` | 24 + 46 | 36 / 26 (whole file) | every port PR | shim to command from the shim's last line; command to package from the command table (a `rsdd commands --json` that prints group, name and package path). `GO_NO_TYPED` is then "mapped shims whose package emits no registry state", which the scan already computes |
| `core/reasons/table_gen.go` | generated | 17 / 15 | regenerated by hand from `reason-codes.v1.md` | already generated; the hand step is the conflict. Generate in the test (compare) instead of committing, or generate in one place only |
| `toolbelt/tool-registry.md` (main table) | 85 rows, 206 KB | 220 / 38 | every port PR ("the row above still describes...") | not derivable, but 23 tools have both a main-table row and a `.d` file, and 11 `.d` files defer to the main row. Finish #2244: one file per tool, main table generated or reduced to an index |
| `toolbelt/reason-codes.v1.md` | 202 lines | 46 / 14 | every PR that adds a typed state | the `emitters` cells are the conflict point (#2244); derive them from the scan that `reason-codes.test.sh` already runs |
| `tests/suite-durations.txt` | 145 | 6 / 6 | nobody since the seed, which is the defect | per-suite seconds written by run-all into the shard manifest (unit 2) |
| `tests/impact-blindspot.txt` | 85 | 16 / 7 | port PRs, when a suite stops or starts staging libs | `suite-impact.sh --audit` already re-derives the set and fails on a missing entry; the reach globs are the hand part. Editing it escalates the gate to FULL (section 7.1) |
| `tests/impact-always.txt` | 34 | 5 / 3 | rarely | partly: "whole-tree readers" is a property the audit detector could report |
| `tests/suite-tiers.txt` | 10 | 6 / 5 | when a suite is retired or moved | not derivable (a decision), small; keep |
| `rsdd/modularity-debt.txt` | 151 (30 over 400 lines) | 3 / 3 | lowered by `RSDD_MODULARITY_UPDATE=1` | already tool-maintained downward; keep. Its header admits it cannot stop a diff that adds an entry |
| `rsdd/teeth-debt.txt` | 8 | 6 / 6 | #2592 slices | keep until #2592 is paid, then delete the file and its reader |
| `oracleAllow` in `archtest/oracletags_test.go` | 6 | 4 / 4 | retire slices | disappears with section 2 |
| `tests/teeth-helper-waivers.txt` | 0 | 3 / 0 | nobody | empty: the waiver gate, its four aggregate lines and its parser guard a list with no entries. Candidate to delete with `--require-teeth`'s waiver half (D6) |
| `tests/writer-check-waivers.txt` | 5 | 5 / 4 | port PRs | keep |
| `tests/retired-phrases.txt` | 3 | 2 / 0 | rarely | keep |
| `tests/fixtures/merge-gate/wf-real-toolbelt-tests.yml` | byte copy of the workflow | 14 / 6 | every workflow edit (`cp`) | read the live workflow in the test; the copy exists only so the fixture is frozen, and a byte-equality case then forces it to track the live file anyway |
| `allScripts` in `internal/sweep/allscripts.go` | 8 | - | when a hook is added | parsed back by `sweep-all.test.sh` against `.claude/settings.json`; goes away with unit 9 |

Findings:

- Four lists are edited by almost every port PR (`planted-lib-scripts.txt`, `reason-codes.test.sh`,
  `tool-registry.md`, `table_gen.go`). With several port chains open at once they are the files where slices
  collide and where a rebase of a stacked chain most often needs a hand merge.
- `reason-codes.test.sh` itself says why `GO_SRC` exists: "The command -> package lookup is not derivable from
  the shim". It is derivable from the binary, which knows which package registered each command.

Proposed: unit 8 for the first two rows; the registry rows belong to #2244. Proof: the derived list equals the
hand list at the commit that removes it. Risk: low. Contention: all four files with every running port; do it
between port waves or as the first commit all open chains rebase onto.

## 7. Process weight: the gates a PR passes

### 7.1 What each gate costs and what it alone catches

| Gate | Cost (measured) | What it alone catches | False refusals on record |
|---|---|---|---|
| Local gate (pipeline step 5, under `gate.lock`) | full: 759-1,619 s; partial (59 suites): 406 s (M5) | hermeticity leaks (kit tree, TMPDIR, `/tmp/rsdd`); shell mutation controls of unported scripts; a red suite before CI time is spent | 12 of 13 completed gates on 2026-11-28 escalated to FULL (below). #2869: an orphan gate held the lock 87 min, the next pipeline waited 62 min in silence |
| Size check (step 3) | not measured (a `git diff`) | a PR over the 400-line budget before review | none found |
| Native review (step 4) | not measured | defects by reading: the only gate that reads the change | L6: a 2,966-line port refused whole (`lens_context_budget_exceeded`), printed as `action=None reason=None` (#2870). L7: a CRITICAL false positive because the reviewer could not see the data slice; lineage stuck in `correction_required`. #2506: per-commit acknowledgements do not add up to a reviewed range |
| CI `toolbelt-tests` (required) | 493-664 s wall (M3) | the same suites on a clean runner image; `RSDD_REQUIRE_*` turns skips into failures | none in the window |
| CI `shellcheck` (required) | 61-88 s | shell lint on the whole tree | none |
| CI `rsdd-go` + bridge + `rsdd-go-test` | 416-697 s wall | race detector, staticcheck, cross-build, gremlins teeth on changed files | #2592: teeth read "Lived 0" vacuously for 8 packages (now typed DEBT) |
| `pr-check`: issue reference, `status:approved`, `type:*` label | 3-9 s per job | process only: a PR with no approved issue | CLAUDE.md §10 records PR #2127 refused after a green gate for a missing label |
| `pr-check`: RED evidence | 6-7 s | a production change with no executed failing test named | #2501 (opened 2026-11-02) to #2858 (fixed 2026-11-28): the check rejected Go test files, "so every Go port PR fails PR Validation" for 26 days |
| Merge gate (`rsdd gate merge`) | not measured | head moved since review; required checks green, not skipped; review due | #2852: every docs-only PR refused (`ci_missing`) because of a job-name shape; #2859 (open): the path-filter reader parses YAML line by line |
| Closure evidence | one comment after merge | nothing (a record, cannot fail the run) | none |
| Writer check (CLAUDE.md §4, manual) | not measured | stale or missing teeth logs, name-based kills in the diff | not in the pipeline plan (#2229 partial); no caller in CI |

The FULL escalations of 2026-11-28, from the gate logs (M5):

| Reason printed | Gates | Example |
|---|---|---|
| "no suite reaches the changed file" for a production Go file | 5 | #2772 `internal/gate/merge.go`, #2860, #2872, #2910, #2913 |
| the same, for a file under `testdata/` | 2 | #2885 (100 files, all testdata): 1,492 s; #2909 (80 files, all testdata): 759 s |
| "deleted kit-content file" for a `_test.go` | 1 | #2911 (12 files, all `_test.go`): 1,111 s |
| "CI configuration changed" | 3 | #2851, #2863, and #2864 for `.github/PULL_REQUEST_TEMPLATE.md` |
| "harness file changed" | 1 | #2873 `tests/impact-blindspot.txt` |

For #2885, #2909 and #2911 the bash tier could not have given a different answer: the rsdd source hash excludes
`*_test.go` and `testdata`, so the binary the 178 suites ran was byte-identical to main's. The logs show it: the
gates of #2872, #2873 and #2885 print the same `source hash sha256:1a62f67a…`. Those three gates cost 3,362 s
(56 min) of serialized gate time, plus two CI rounds of four toolbelt shards each.

### 7.2 Candidates

1. **Rule change (unit 1).** Test-only Go paths select no toolbelt suite; non-workflow `.github` files do not
   escalate. What the skipped gate alone would have caught: nothing, by the hash argument. Risk: a Go test that
   writes into the kit tree is then only caught by the Go bridge, which has no kit-tree snapshot.
2. **Land #2613 / PR #2768** (production Go file to the shims of its commands to their suites), in slices: it
   has been open since 2026-11-06 at 3,953 lines, which is the size the review refuses. Covers the 5 remaining
   escalations. What a full gate alone catches there: a shell suite that reaches the changed package by a path
   the map does not know; the map must keep escalating when it cannot place a file.
3. **Merge the three label/issue jobs of `pr-check` into one job** (they are 3-9 s each and wait for three
   runners). Nothing is lost.
4. **D1 (#2506)**: one PR per port. Today the review budget, not the code, decides the slice boundaries, and
   every slice pays gates 1-9.
5. **Do not drop**: the local gate's hermeticity checks (nothing else has them), the RED evidence check (it is
   the only place an executed RED is demanded), the merge gate's head and skipped-check rules.

Contention: `tests/suite-impact.sh` (PR #2768), `.github/workflows/*` with its fixture copy (PRs #2772, #2777),
`internal/gate/merge*` (#2859, #2506, T7).

## 8. One-user abstractions, unused options, forwarding layers

### 8.1 `run-all.sh` flags against real callers

`run-all.sh` is 1,992 lines (155 of header comment, 62 `SENTINEL-` anchors), and its own tests are
`run-all.test.sh` (3,414 lines, 268 cases), `run-all-cache.test.sh` (326), `run-all-shard.test.sh` (237) (M1).
Callers were searched in `.github/`, `.claude/`, non-test scripts, Go production code, skills and agents (M2).

| Flag | Callers found | Lines mentioning it in `run-all.sh` | CLAUDE.md §5 cost |
|---|---|---|---|
| `--prove-teeth` | CI (3 workflows), pipeline default (`core/kitgate`), flake hunt | 15 | row "Mutation" |
| `-j N` | CI, pipeline default (`-j 4`) | 35 | row "Parallel" 1,158 chars |
| `--tier` | CI (2 workflows), flake hunt, one skill | 88 | row 3,124 chars |
| `--shard`, `--shard-manifest` | CI `toolbelt-tests` | 103 | row 4,040 chars |
| `--list-suites` | flake hunt, `shard-join.sh` | 10 | - |
| `--impacted` | none in the repo; the campaign's delivery script passes it (L6) | 77 | row 1,341 chars |
| `--cache` / `--no-cache` | **none** | 85 | row 2,211 chars |
| `--lane` | **none** (8 suites read `RSDD_TEST_LANE`; nothing sets it through the flag) | 24 | row |
| `--require-teeth` | **none** (hand-run; refused with `--shard`, `--cache`, `--impacted`, explicit `--tier`) | 26 | row 2,400 chars |
| `--keep-tmp`, `--require-clean-tmp` | **none** | 36 | inside the 4,535-char "Test suite" row |

Five flags have no caller. `--cache` is the clearest: its key includes "the hash of every file under
`research-sdd/rsdd/`", so a testdata change invalidates every suite, which is exactly the case section 7.1 shows
it should have served. Decision D6.

### 8.2 Layers that only forward

- `rsdd sweep all` execs eight bash shims, each of which sources `lib/rsdd-exec.sh` (468 lines) and execs `rsdd`
  again: rsdd, bash, rsdd, eight times (`internal/sweep/allscripts.go`: "the aggregator execs them instead of
  importing the sweep and verify domains together"). The layering rule (a domain never imports a domain) is paid
  for with 16 process starts. The same shape was already judged a defect for `status show` (#2644).
- Every shim call pays the staleness check of `rsdd-exec.sh`: #2861 measures "a walk of 5535 source-tree entries
  (it walks `testdata` and filters afterwards)" and 8.8 ms of package init from 364 package-level
  `regexp.MustCompile` (378 by my grep on `origin/main`). PR #2862 is open for it.
- Eight SessionStart hooks have a hook shim and a non-hook shim each (16 files) plus `sweep-all.sh`. Unit 9.
- `sweep-*.sh` take `--kit "$_RSDD_SELF/.."`, `--toolbelt "$_RSDD_SELF"`, `--prog "$0"` because "the binary
  cannot see this file's directory": 31 shims pass their own directory or name. A binary that finds the kit from its own
  path (it is built into `<kit>/bin`) would not need the flag; `core/kit` `ResolveKitScript` already exists.

### 8.3 Abstractions with one user or none

- `testkit/parity`: a legacy-vs-Go differential runner with process-group containment, `/proc` leak scan,
  symlink refusal, normalisers and corpus mode (1,810 lines; 2,770 lines of tests; 582 testdata files), imported
  by 5 test packages, while 38 other packages wrote their own differential harness. `make parity` needs
  `RSDD_PARITY_LEGACY`, which nothing in CI sets (M2). Decision D4.
- Private test harnesses: 48 files named `world_test.go`, `*harness_test.go`, `helpers_test.go` or
  `fakes_test.go` (8,697 lines), 24 packages with their own `newKase` / `newWorld` / `newHarness`, 38 stub scripts
  for `gh` / `git` under testdata (M2). `testkit/kitworld` (222 lines, 8 importers) was the attempt to share this.
- `ExitMap`: one command.
- `tests/lib/vc-shim-teeth.sh`: three shim mutants shared by the `verify-corrections*` suites only, while 57
  other shim suites re-implement the same three mutants. This is the helper unit 3 should generalise.
- `tests/lib/test-lane.sh` and the lane concept: 8 suites.
- `kit-writer-check` has six modes (`--worktree`, `--teeth-log`, `--write-teeth-log`, `--classify`,
  `--format json`, `--print-binding`) and no caller in the pipeline or CI.

Proposed: units 3 and 9; D4; D6. Saving: `--cache` alone is about 85 lines of run-all, a 326-line suite, 203 s of
recorded suite time and 2,211 characters of always-read doctrine. Proof for a flag removal: the grep above is
empty at the removal commit, and `run-all.test.sh` still kills the mutants of the flags that stay.
Contention: `run-all.sh` (one writer), `internal/sweep` and `internal/verify` (hook port, T4).

## 9. Doctrine and always-read text

Sizes on `origin/main` (M1, `wc -l` / `wc -m`):

| File | Lines | Characters | Read when |
|---|---|---|---|
| `CLAUDE.md` | 521 | 57,425 | every session in this repo (loaded as project instructions) |
| `research-sdd/METHODOLOGY.md` | 4,680 | 511,898 | HOT-CORE sections once per context (94,245 characters: §1 §2 §3 §4 §7 §8 §8b §9 §11 §17); the rest on trigger |
| `research-sdd/PROMPT-LOOP.md` | 1,369 | 136,904 | each research session |
| `research-sdd/PROMPT-LOOP-APPENDIX.md` | 1,070 | 93,446 | on pointer |
| `skills/research-sdd/SKILL.md` | 317 | 28,909 | each research session |
| `kit-branch-pr`, `kit-chained-pr`, `kit-issue-creation` SKILL.md | 230 / 178 / 200 | 7,571 / 5,941 / 5,968 | on use |
| `PROMPT-AUDIT.md`, `PROMPT-REFRESH.md` | 82 / 99 | 5,878 / 6,505 | on use |
| `research-sdd/TARGETS.md` | 807 | 82,682 | when resolving a target |
| `toolbelt/tool-registry.md` | 483 | 205,308 | tool discovery |

No file named BOOTSTRAP exists on `origin/main` (`find -iname 'BOOTSTRAP*'`: empty); the bootstrap text lives in
the skill and the profile.

Findings:

1. **CLAUDE.md §5 is 26,343 characters, 46% of the file**, in 13 table rows; four rows are 2,200-4,535
   characters each and describe flags of section 8.1 that nothing calls (`--cache` 2,211; `--require-teeth`
   2,400). The file names 25 `SENTINEL-` anchors and 53 distinct issue numbers. PR #2783 (move §5 detail to
   `tests/GATES.md`, +90/-63) has been open since 2026-11-11.
2. **Incident narratives in rule sections.** §3 (5,705 characters), §7 (8,577) and §12 (3,356) carry the story
   next to each rule (dates, PR numbers, sha, measurements). The rule is usually one sentence. Moving the stories
   to a history file with an anchor per rule would leave roughly a third of those sections; the same holds for
   METHODOLOGY, which cites 187 issue numbers, 35 dates and the word "retro" 355 times (M2).
3. **Rules an instrument now enforces**, so the prose can shrink to one line naming the instrument:
   §4 writer checklist (the `Check RED Evidence` job, the pkill-guard hook, `kit-writer-check`); §5 "every suite
   prints the summary line" (`summary-line-lint.test.sh`); §5 hermeticity text (the aggregate lines themselves);
   §5 shard, tier, cache, impacted rows (the script's own header repeats them: 155 comment lines);
   §11 path portability, marked "RESOLVED" in its own title (1,860 characters about a finished migration).
4. **Rules that contradict the code or each other.**
   - §5 "No suite or case counts are recorded here, deliberately" against §11 "All 18 `TARGETS.md` rows", §7 "the
     last field of all 18 rows", §6 "whose 18 rows carried 25 distinct field shapes": `TARGETS.md` has 37 numbered
     rows (M2) and PR #2795 registers "target #41".
   - §5 "Every toolbelt script must have a companion `*.test.sh`": seven shims have none (section 1).
   - §4 "Mutate the implementation and confirm the test goes red" for every suite, against 18 fat shim suites
     whose rule cases have no shell mutant (section 1.2).
   - §2 names model roles by `~/.claude/agents/` files, and says itself the toolbelt cannot enforce them; the
     running harness in this campaign is a different one (workers under a different launcher).
   - `rsdd/docs/adding-a-command.md` still calls `make parity` a placeholder.
5. **Duplicated lists between documents**: the HOT-CORE / SITUATIONAL tier lists are written by hand in both
   `SKILL.md` and `PROMPT-LOOP.md`; a 1,190-line suite (`hotcore-budget.test.sh`) exists to keep the two copies
   equal. One copy plus a reference would retire most of that suite.
6. **The HOT-CORE budget is a ratchet that only loosens.** `HOTCORE_BUDGET_BYTES=100000` was set above the
   measured 85,929 bytes (2026-09-24); the core is now 94,245 characters. Largest METHODOLOGY sections: §18
   self-retrospective 61,305, §12 dynamic phase 51,743, §5 sources 38,640, §8 stopping criterion 33,967 (HOT).

Relation to #2204 (doctrine diet, approved 2026-10-12, not started): its step 1 (measure what a session loads)
is partly answered by the table above; its step 2 needs the size target of D7. This audit adds two things #2204
does not list: CLAUDE.md is not in its scope and is 57 KB of every kit session, and the budget constant must go
down with the text or the diet does not hold.

Proposed: unit 6 now; then one PR per CLAUDE.md section that moves the narrative to `docs/CLAUDE-HISTORY.md` and
leaves rule + instrument. Estimated result: CLAUDE.md from 57,425 to about 20,000 characters. Proof: the doctrine
suites (`ci-workflow-doc-consistency`, `doctrine-absence`, `skill-invariants`, `hotcore-budget`) stay green and
each removed sentence is found verbatim in the history file. Risk: a rule loses the incident that makes it
credible; the anchor link keeps it one click away. Contention: `CLAUDE.md` (8 commits in 30 days; #2870 wants a
paragraph in §4), `METHODOLOGY.md` (5 commits in 30 days; 100 approved retro deltas of triage G16 target it).

## 10. Session cost

Read from `.claude/settings.json`, the hook shims and the Go sources on `origin/main`; no hook was run, so the
current output sizes are **not measured**.

| SessionStart hook (in order) | Timeout s | What it reports |
|---|---|---|
| `sweep-retros-hook.sh` | 30 | pending self-retrospective proposals across the fleet |
| `sweep-audits-hook.sh` | 30 | pending audit reports |
| `sweep-breakthroughs-hook.sh` | 30 | unindexed or drifted breakthrough ledger entries |
| `verify-registry-hook.sh` | 30 | `TARGETS.md` rows that drifted from disk |
| `verify-kit-clean-hook.sh` | 15 | kit checkout dirty or unpushed |
| `sweep-tools-hook.sh` | 30 | tools installed but not recorded |
| `verify-tool-catalog-hook.sh` | 15 | installed tools missing a catalog entry |
| `verify-skill-drift-hook.sh` | 10 | deployed skill differs from the kit source |

Plus one PreToolUse hook on every Bash call (`hook-pretool-pkill-guard.sh --strict-name-kill`, a 144-line bash
script, timeout 10 s, fail-closed).

Budget: under 8,000 characters for the eight together (`internal/budget/session.go:56` `sessionCap = 8000`;
`openspec/specs/kit-session-cost/spec.md`). The only recorded readings found are the incident figures in
CLAUDE.md §7 (#2128: 9,514 and 9,578 decoded characters, over budget at that time) and the open defects of
triage group G8 (M8): #2773 "one tool name of 5,000 bytes gives 5,305 characters" (the drift context of the
tool-catalog hook has no cap), #2775 (the shared cap cuts the typed-state suffix), #2756 (the mixed state, one
hook failing and seven normal, is neither measured nor bounded).

Cost shape (M2): eight hooks = eight bash processes, each sourcing `lib/rsdd-exec.sh` (468 lines), each running
the source-staleness walk (#2861: 5,535 entries), each starting `rsdd` (about 11 ms of fixed start, #2861). The
worst case allowed by the timeouts is 190 s.

Warnings that can fire every session and that a session cannot clear (reasoned from the state of this host, not
observed in a hook output):

1. **Kit dirty / behind.** The shared checkout never advances (CLAUDE.md §12.4): today it is 11 commits behind
   `origin/main` and has an uncommitted change (next item). `verify-kit-clean` and every drift check that
   compares against it report that state each session. #2215 ("report a stale shared checkout FIRST so
   downstream drift WARNs are not false alarms") is approved and not started.
2. **A test or tool run wrote into the live ledger.** `research-sdd/toolbelt/INSTALLED-TOOLS.md` in the shared
   checkout has three identical uncommitted rows, `| ilspycmd | dotnet tool install -g ilspycmd | installed | ? |`
   stamped 2026-11-28T10:36:23Z, 11:03:43Z and 11:13:12Z (`git diff`). They appeared while the `install-tool`
   port was being worked. `TARGETS.md`-class ledgers are "never auto-edited" by doctrine (§8); here one was, three
   times, with no uniqueness check. The tool-ledger sweeps will now report on it until a human reverts it.
3. **Skill drift / kit path.** The installed launcher's "Kit checkout" is a port worktree (D11), so the deployed
   skill is compared against a feature branch.
4. **Return-token gate** blocked kit-maintenance sessions that never ran the loop (L2, #2792, #2841; PR #2855
   is open). The retro gate blocks a finished run once when the retro is missing.
5. **Every gate aggregate** prints four lines nobody acts on (M5, all 13 logs): `TMPDIR leftovers: 1 —
   [kit-flake-hunt.test.sh: 1]`, `Suites without teeth: 1 — [corroborate-java]`, `Suites with teeth but no
   banner: 21 — [...]`, `Suites with teeth not using lib/mutant.sh: 4 — [...]`, plus (in CI) `Shard: stale
   duration entries 8`.

Proposed: unit 9 (one process, one envelope, one place to cap the total); revert item 2 by hand and file the
leak as a defect of the `install-tool` tests or of the worker's run; #2215. Saving: 7 bash starts, 7 rsdd starts
and 7 staleness walks per session; the aggregate cap becomes one constant instead of eight per-path caps.
Proof: the single envelope equals the concatenation of the eight on the frozen hook fixtures, and
`verify-session-budget` prints the aggregate before and after. Risk: one crashing check must not blank the other
seven (the panic boundary of #2629 already exists per hook). Contention: `.claude/settings.json`,
`internal/sweep`, `internal/verify`, `internal/hook`, `install/` (the installer wires the hooks; install port).

## 11. Things that harm

### 11.1 Instruments and gates with recorded false refusals or false findings

Listed with their sources in section 7.1. The pattern across them: each one refused a whole class of PR for days
before anyone traced it to the instrument (RED evidence against Go tests: 26 days; docs-only PRs at the merge
gate; data slices at the review; test-only diffs at the impact map). Two more:

- **Flake hunt.** The scheduled run failed every night from at least 2026-11-22 to 2026-11-28 (M3, 7 runs
  listed). Triage G1 (M8): 27 open issues, one per suite, all with one cause (the workflow had no Go 1.27), filed
  as "broken 3/3 under CPU load". 47 `flake:` issues exist in total, 8 still open (M7). An instrument that files
  one issue per symptom turns one environment fault into 27 backlog items. Unit 10.
- **Process leaks from mutation runs.** L6: a teeth run of the flake-hunt port left 984 busy-loop workers (host
  load 1000). The same class as #2869 and #2412 (a child outlives its driver). Triage already proposes one shared
  "stop the process group, name the lock holder" helper; this audit agrees and adds nothing.

### 11.2 Registries that drifted from the code or outgrew their purpose

- `tool-registry.md` is 205,308 characters in 483 lines, plus 117,257 characters in 33 `tool-registry.d/` files
  (M1). 28 rows are over 2,000 characters; the longest are `research-sdd-init.sh` 11,425, `research-sdd-status.sh`
  9,057, `focus-partition-audit.sh` 6,958, `score-loop-transcript.sh` 5,777. A table cell of 11 KB is a manual,
  not a registry row, and nobody can review a diff of it. 23 tools are described twice (main row and `.d` file);
  11 `.d` files say "the row above still describes". It is the most edited file of the kit (220 commits, 38 in
  the last 30 days). Proposed: one file per tool with the contract; the main table becomes name + one line +
  link, generated. This is #2244 taken to its end.
- `INSTALLED-TOOLS.md`: three duplicate uncommitted rows written by a run (section 10, item 2); several rows
  carry `?` as scope.
- `suite-durations.txt`, `impact-blindspot.txt:36`, `adding-a-command.md` section 6: stale (sections 4, 5).
- CLAUDE.md counts of `TARGETS.md` rows: stale (section 9).

### 11.3 Tools with more modes than users

`run-all.sh`: 12 flags, 5 with no caller (section 8.1). `kit-writer-check`: 6 modes, no automated caller.
`research-sdd-status.sh`: its registry row needs 9,057 characters to list its options. `rsdd gate merge-train`:
9 options, 16 typed exit codes, no reference outside its own registry row and suite while the pipeline
(`rsdd maint pr-pipeline`) is what the campaign uses (D8).

### 11.4 Backlog noise

| Measure (M7, 2026-11-28) | Value |
|---|---|
| Issues, all time / open | 1,653 / 203 |
| Created in the last 30 days / of those, closed | 306 / 161 |
| Open issues with `status:approved` | 191 of 203 |
| Open issues labelled `status:needs-review` | 76 |
| Age of open issues, median / p90 / max | 26 / 46 / 48 days |
| Open retro-delta and target-labelled issues (triage G16) | 100 (niagara-research 36, sullair 36 by label) |
| Kit retros in `retros/` still `review-status: pending` | 3 of 9: 2026-09-20 (69 days), 2026-10-04 (55), 2026-10-22 (37) |

Issues are created about twice as fast as they are closed, and since L9 almost every open issue is "approved",
so the label no longer orders anything. The automatic classes are the flake hunt (above) and the retro-delta
seeding (`stage-retro-issues --apply`: one issue per delta, 100 open). Proposed: batch retro deltas by
destination file into one issue per file (CLAUDE.md §3 already says to group by destination), and let the flake
hunt comment on one issue per cause. Pending retros across the fleet were not measured (the sweep was not run).

### 11.5 Branch, worktree and PR clutter (M7)

| Item | Count |
|---|---|
| Remote branches | 505: 381 with a merged PR, 58 with a closed PR, 19 with an open PR, 47 with no PR |
| Local branches | 463: 158 merged PR, 52 closed PR, 19 open PR, 234 no PR; 23 are `backup/*` |
| Worktrees | 42 registered: 37 under `sdd-investigacion-worktrees/` (5 on branches whose PR is merged or closed, 20 on branches with no PR), 1 under `.claude/worktrees`, 3 review candidate views |
| Directories in `sdd-investigacion-worktrees/` that are not worktrees | 31 (`*-data`, `*-gotmp`, `vr-scratch`, ...) of 68; the folder is 2.5 GB |
| PRs | 1,260: 1,172 merged, 69 closed unmerged, 19 open |
| Closed unmerged in the last 30 days / last 3 days | 55 / 37 (single-PR ports superseded by stacked slices, L6) |
| Open PRs older than 10 days | 7 (#2768, #2772, #2777, #2778 from 2026-11-06; #2783, #2793, #2795) |
| Entries in `/tmp` / size | 320 / 1.1 GB |

Stacked delivery is what multiplies branches and closed PRs: one port became 8-12 slice PRs plus one superseded
PR. D1 and D2 address it. Nothing here was deleted.

## 12. Long-term shape of the Go module

### 12.1 Where the layout will hurt as it grows (M1, M2)

- **Packages that hold several commands.** `internal/verify` registers 11 commands and is 5,331 production lines
  in 25 files with 38 test files (7,608 lines) and 82 s under `-race`; `internal/gate` holds 4 commands in 5,095
  lines (29 test files, 82 s); `internal/status/show` 5,080 lines in 34 files (46 test files); `internal/formats`
  4,788; `internal/sweep` 2,708 with 48 test files. In a multi-command package every change reruns and re-mutates
  the tests of all its commands, and two ports cannot work in it at once (the campaign document lists `verify`,
  `gate` and `status` as "contended"). The newer ports already take a sub-package each (`verify/block`,
  `verify/corrections`, `verify/gapdrift`, `verify/toolcatalog`), and `reason-codes.test.sh` notes the benefit
  ("its own sub-package ... so no GO_FILES glob is needed").
- **Dispatcher and registration.** `internal/commands/commands.go` imports 24 domains and concatenates their
  `Commands`; a new domain edits it (5 commits in 30 days), a new command does not. This part is sound. The
  missing piece is that the table cannot be asked "which package owns this command", which is what
  `GO_SRC`, the impact map (#2613) and `planted-lib-scripts.txt` each re-derive by hand (section 6).
- **Near-twin helpers.** Function names defined in several packages, with their distinct bodies (M2, bodies
  compared after stripping comments and whitespace):

  | Helper | Copies | Distinct bodies | Lines |
  |---|---|---|---|
  | `pyRepr` | 12 | 8 | 445 |
  | `realpath` | 4 | 4 | 244 |
  | `firstLine` | 9 | 8 | 51 |
  | `asciiLower` / `lowerASCII` | 7 + 3 | 5 + 3 | 95 |
  | `strerror` / `errnoOf` / `osErrorText` / `osError` | 7 / 6 / 6 / 5 | 3 / 1 / 3 / 3 | 225 |
  | `isoZ` | 7 | 3 | 52 |
  | `resolveStrict` | 6 | 6 | 81 |
  | `pySpace` / `isPySpace` / `pyNorm` | 3 / 3 / 3 | 3 / 3 / 2 | 169 |
  | `truthy`, `canExec`, `openNoFollow`, `envValue`, `canonical`, `writeCanonical`, `splitLines`, `errText` | 4-5 each | 3-5 each | 355 |

  27 such names were checked: about 1,290 lines beyond one copy of each. A copy with a different body is either a
  deliberate mirror of a different shell or Python form or a silent divergence; nothing says which. #2618 (S4 of
  the campaign) covers `allDigits` / `baseName` / `dirname` only; L8 item 6 plans `strerror`, `pytext`, `locale`.
- **Test support.** `testkit` has 10 packages, but 48 private harness files (8,697 lines), 24 private
  `newKase`/`newWorld`/`newHarness` constructors and 38 `gh`/`git` stub scripts live in the domain packages
  (section 8.3). Two differential styles coexist: `testkit/parity` (5 users) and hand-written ones (38 packages).
- **Start cost.** 378 `regexp.MustCompile` in production files, compiled at start whatever command runs (#2861,
  PR #2862 open).
- **Tests larger than the code.** 137,637 test lines against 95,250 production lines; 56 test files are over 400
  lines (largest: `lint/lookaround_cases_test.go` 2,633). Section 2 removes 13,616 of them.

### 12.2 Ratchets that already cover it

| Ratchet | Covers | Gap |
|---|---|---|
| `archtest.Check` (layering) | core tier imports only core; domains never import domains or `commands` | forces the rsdd-bash-rsdd hop of `sweep all` and `status show` instead of a core package; does not see duplicated helpers |
| `archtest` ambient-state rule | `os.Getenv`, `os.Getwd`, `time.Now` only in `cli/stdio.go` | none found |
| `archtest.CheckFileSizes` + `modularity-debt.txt` | production file over 200 lines needs an entry, over 400 cannot grow (151 entries, 30 over 400, largest `core/adapter/manifest.go` 1,010) | test files, package size, commands per package and testdata size are unlimited; the header admits a diff can still add a debt entry unseen |
| `archtest.CheckOracleTags` | a test that execs an oracle must be `!nodiff` (6 allowlisted) | disappears with the frozen scripts |
| Teeth (gremlins) + `teeth-debt.txt` | no lived mutant in changed files | 8 packages are debt (#2592) because their tests read the live kit |

### 12.3 The smallest rules that keep it simple

1. **One command, one package** (`internal/<domain>/<command>`); a domain root holds only `commands.go`. Enforce
   in archtest: a package may register at most one command, with a debt list for today's `verify`, `gate`,
   `sweep`, `formats`, `corroborate` roots.
2. **A helper needed by two packages lives in `internal/core`**, and archtest fails on a new package-private
   function whose name is on a short deny-list (`pyRepr`, `strerror`, `errnoOf`, `asciiLower`, `isoZ`,
   `firstLine`, `realpath`, `truthy`), with a debt list of today's copies. A copy that must differ is renamed for
   the form it mirrors and pinned by a test (the rule #2618 already states).
3. **A Go test never reads a path outside the module except through `testkit/kitroot`** (pays `teeth-debt.txt`
   and makes bash deletions independent of Go tests).
4. **No frozen legacy script outlives its port's merge** (L9); archtest fails on a `testdata/**/legacy` directory
   whose package is not on a "port in progress" list.
5. **No package-level `regexp.MustCompile`** (the follow-up of #2861).
6. **The command table can print its owners** (`rsdd commands --json`): the single source for unit 8, the impact
   map and the shim-contract table of unit 3.

Contention: rules 1 and 2 touch `verify`, `gate`, `status/show`, `sweep` (T2-T4, status port, hook port); add the
archtest rules with debt lists first (new files in `testkit/archtest`, no contention) and pay the debt after the
port waves.

## C. What could not be measured

| Item | Why | What would measure it |
|---|---|---|
| Real seconds per shell suite | run-all prints none; with `-j` the CI log carries one timestamp for all suites; `~/.local/state/research-sdd/suite-timings.log` holds only 8 fixture lines from 2026-10-13 | #2230, or one quiet-host run with per-suite timing |
| Bash invocations per `go test` of a package | needs a run; section 2.1 gives golden-key counts and CI seconds as proxies | a counter in `kitworld.RunBash` printed under an env switch |
| Local gate wall time, exactly | derived from log birth time to last write (M5); two logs were written by more than one run and were discarded; the host was loaded by other workers | the pipeline printing start and end of step 5 |
| Native review duration and cost | no timing in `rdd-*.json` was read | timestamps in the pipeline state file |
| Current SessionStart output per hook and in total | hooks were not run (host rule) | `verify-session-budget` on a quiet host |
| Which hook warnings actually fire every session | reasoned from repository state, not observed | the recorded `additionalContext` of a few sessions |
| Pending retros and audits across the fleet, and their age | the sweeps were not run; only the kit's own `retros/` was read (3 pending) | `sweep-retros.sh`, `sweep-audits.sh` |
| How often the hand-kept lists really conflict | only commit frequency was counted | merge-conflict records of the stacked chains |
| Dead exported Go functions | grep heuristic only (it found none; it cannot see methods or aliased imports) | the pinned `staticcheck` (U1000) |
| Which fat-suite shell case maps to which Go test, case by case | 1,532 cases; only the suite headers and the port documents' maps were read | the per-port documents (`odd/tasks/*-go.md`), completed where missing |
| Whether reduced generated-case goldens still kill the same mutants | needs gremlins runs | package teeth before and after, per package |
| Tool usage in research sessions (which instruments are never called) | no usage log exists (#2231 not started) | #2231 |
| Time of mutation runs per package (`make teeth`) | not run; only the CI teeth shard times (38-261 s on changed files) are known | the nightly whole-module bridge log |
| Sections of the retire table marked `0?` or "helpers" | static regex scan; "helpers" matches names, not uses | `go vet -tags nodiff ./<pkg>` after the delete, per package |

Scratch left behind by this audit: `/tmp/audit-main-6KwQQb` (a `git archive` extract of `origin/main` with the
downloaded CI logs and the scan outputs under `.scratch/`; 58 MB; not a git worktree). It can be deleted.
