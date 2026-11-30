# Issue triage 2026-11-28 (T9)

Read-only triage of the open issues of `angeles725/sdd-investigacion`, grouped by root cause, to plan the fix
units that follow the Go port. Nothing was edited: no issue, label, comment, code or git state.

## 0. Scope and method

| Item | Value |
|---|---|
| Open issues read | 238 (`gh issue list --state open --limit 500`; bodies through `gh api .../issues?state=open`) |
| Open PRs | 17 |
| Merged PRs, last 3 days | 7 (#2851, #2860, #2863, #2864, #2872, #2873, #2885) |
| `origin/main` read | `43affb93` (equal to the remote head; files read with `git show origin/main:<path>`) |
| Flake evidence | comments of the 34 flake issues that have any; artifacts of shards 1-3 of flake-hunt run 46150398759 (2026-11-28 13:35Z, head `02b7a577`, before #2851); job log of shard 4 |
| Proof run of #2851 | run 46198674536 (`workflow_dispatch` on `43affb93`): still `in_progress` on all 4 shards when this report was written |

Labels: `status:approved` is on 97 of the 238 issues. In the tables, **A** = carries `status:approved`, **-** = does not.

Priorities: P1 = wrong results or blocked work, P2 = speed or reliability, P3 = cleanup or docs.
Sizes: S = one package, under ~150 lines; M = one PR near the 400-line budget; L = needs slicing.

## 1. Counts per group

| Group | Root cause | Issues | Approved |
|---|---|---|---|
| G1 | Flake hunt ran without a usable `rsdd` (workflow had no Go 1.27, no `RSDD_BIN`) | 27 | 0 |
| G2 | Flake issues already fixed or not recurring | 6 | 3 |
| G3 | Runner image ubuntu-26.04 / bash 5.3 (masked by a pin) | 4 | 2 |
| G4 | Real load or timing flakes | 5 | 3 |
| G5 | Tests that depend on the ambient environment | 4 | 4 |
| G6 | Defects in bash scripts and libs still live on main | 8 | 8 |
| G7 | Silent zeros and untyped states in the Go ports and the shim | 12 | 10 |
| G8 | SessionStart hook budget and hook robustness | 6 | 6 |
| G9 | Go modularity: second copies of helpers, start cost, port cleanup | 11 | 9 |
| G10 | Teeth gate truthfulness and test hardening | 7 | 7 |
| G11 | CI and local gate throughput | 15 | 14 |
| G12 | Delivery tooling: merge gate, PR pipeline, RDD driver | 5 | 2 |
| G13 | Go port epic units | 15 | 14 |
| G14 | Installer and harness (gentle-shell, vendored agents) | 6 | 6 |
| G15 | Docs, registry and corpus chores | 7 | 7 |
| G16 | Retro deltas and target-labelled issues | 100 | 2 |
| | **Total** | **238** | **97** |

Every open issue is in exactly one group. Sections 3-6 are cross-cuts over the same issues.

## 2. Groups

### G1. Flake hunt ran without a usable rsdd (27 issues, none approved) — P1, no code

**Root cause.** `flake-hunt.yml` had no `actions/setup-go` and exported no `RSDD_BIN`. The hosted runner's own Go
was 1.26.11 while `research-sdd/rsdd/go.mod` requires 1.27, so each suite either could not build `rsdd` or ran its
shim with no binary. The flake hunt reported that as `broken 3/3 under CPU load`. No CPU load is involved: every
one of these fails 3/3, on every nightly run, with the same line.

**Correction to the known fact.** The runner was not without Go. The dominant line in the logs is not
`degraded: rsdd-unavailable` but:

```
FATAL: cannot build rsdd
go: go.mod requires go >= 1.27 (running go 1.26.11; GOTOOLCHAIN=local)
```

The issue body hides it, because the flake hunt quotes only a `  FAIL  ` line and these logs have none
(`exit=2, no '  FAIL  ' line`).

**Verdict per issue.** "Log" = read in the artifact of run 46150398759. "Body" = only the issue body or the shard 4
job log was read. All 27 are **closed by #2851 once the proof run is green**.

| Signature | Issues (suite) | Evidence |
|---|---|---|
| S1 `FATAL: cannot build rsdd` / `go.mod requires go >= 1.27 (running go 1.26.11; GOTOOLCHAIN=local)`; body says `exit=2, no '  FAIL  ' line` | #2649 capa, #2650 corroborate-ghidra, #2523 kit-pr-pipeline, #2723 kit-size-check, #2527 zip-metadata, #2516 kit-rdd-drive, #2780 kit-writer-check, #2524 squashfs-extract, #2518 zip-stored, #2653 corroborate-native-r2, #2655 firmware-carve, #2519 kit-rdd-start | Log (12) |
| S1, same body line, log not read | #2657 detect-tools, #2659 floss | Body (shard 4) |
| S2 `degraded: rsdd-unavailable — no sources at <sandbox>/rsdd` in the failing line | #2526 verify-registry-wired-exec, #2662 retro-grammar | Log; #2526 also shows `rsdd-source-hash-unavailable — no sha256 tool (sha256sum, shasum); go not found for the fallback` |
| S3 the shim returns 2 or 3, so the case reads STALE or THEATER: `verify-state printed no FAIL line (rc=2)`, `original rc=2 (want 1)`, `mutant rc=3 (want 0)` | #2343 research-sdd-status (63 failing cases), #2654 enforcement-e2e, #2667 state-update, #2719 scan-secrets, #2781 clean-check | Log |
| S3, same STALE line | #2651 research-sdd-status-queue | Body (shard 4) |
| S3 inferred: the body shows only `THEATER` teeth lines, no exit code | #2660 status-next-scope, #2661 status-unreadable-stop, #2666 status-followups | Log shows the teeth lines only; the signature is **not shown**, the proof run decides |
| S4 restricted PATH: `rsdd-exec.sh: line 110: sort: command not found`, then `rsdd-source-hash-unavailable — find or sort not found; go not found for the fallback` | #2779 fetch-doc | Log |
| S5 toolchain download on stderr: `rc=2 err=go: downloading go1.27.0 (linux/amd64)` | #2658 ensure-remote | Body and shard 4 job log |

#2343 had an earlier, different failure on its first two reports (2026-10-30/31): `exit 0 but malformed summary
line`. That one belongs to G3 (#2381 lists the same suite on the ubuntu-26.04 image). The 25 later reports are S3.

**Side effect seen in the same run.** Shard 4's artifact is 230 MB and its cleanup prints `rm: cannot remove
... /home/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.0.linux-amd64/...: Permission denied`: a suite with a
scratch `HOME` downloaded a whole Go toolchain into it. #2851 removes the cause in CI; a host with an older Go
would still do it.

**Fix units.**

| Unit | What | Files | Size | Contends with |
|---|---|---|---|---|
| U-G1a | Read the proof run. 0 broken: close the 27 (and G2). Any suite still failing moves to G4 with its new line | none | - | - |
| U-G1b | The flake hunt names an environment failure once instead of filing one issue per suite: when a log carries `FATAL: cannot build rsdd` or `degraded: rsdd-…`, classify the run as `environment`, quote that line, and file one issue for the workflow | `toolbelt/maint/kit-flake-hunt.sh` + its suite, or the Go port of PR #2865 | S | PR #2865, G4 (#2615) |
| U-G1c | #2410: the shim degrades with exit 3, not 2 (see G7) | `toolbelt/lib/rsdd-exec.sh` + every shim suite that asserts rc 2 | M | PR #2862 |

### G2. Flake issues already fixed or not recurring (6 issues) — close

| Issue | A | Proof |
|---|---|---|
| #2247 adapter-core | A | PR #2328 merged 2026-10-24; the suite is no longer on main (deleted with the Python adapters, #2699) |
| #2248 pi-hooks | A | PR #2328; PASS 3/3 in run 46150398759 (shard 1); last report 2026-10-24 |
| #2249 verify-skill-drift-hook | A | PR #2328; PASS 3/3 in run 46150398759 (shard 1) |
| #2517 verify-registry | - | Body shows S2 (`degraded: rsdd-unavailable — no sources at …`); PASS 3/3 in run 46150398759 (shard 2); no report since 2026-11-02 |
| #2514 verify-registry-json | - | One report, 2026-11-02 (`golden: default output drifted … 7,8c7`); not among the 4 broken suites of shard 4 on 2026-11-28 (40 stable). Cause never named |
| #2685 ci-path-filter-coverage | - | `NOT COVERED (push: research-sdd/bin/rsdd)`: a git-ignored build output. Fixed by #2762, merged 2026-11-06 12:52Z; last report 12:47Z |

### G3. Runner image ubuntu-26.04 / bash 5.3 (4 issues) — P2

**Root cause.** GitHub moved `ubuntu-latest` to ubuntu-26.04 (image 20261025): bash 5.3, a newer JDK and a changed
`timeout`. Evidence: #2381 lists `core/probe` `cmdv/empty_PATH` (bash prints `./foo`, Go the absolute path),
`core/gh` `run_TERMed_gh` (extra `Terminated …` line), gh-visibility cases 7 and 16, java-fidelity case 13.
The flake issues quote the same lines: #2344 `FAIL  7 gtimeout bound`, #2345
`FAIL  13 debuginfo … FIDELITY Broken mode=g verdict=FAILED reason=recompile`. Both stopped on 2026-10-31, when the
workflows were pinned. The pin is still there: `ubuntu-24.04` appears 9 times in `.github/workflows/`.

| Issue | A | Note |
|---|---|---|
| #2381 umbrella | A | |
| #2379 Go/bash parity on bash 5.3 | A | part of #2381 |
| #2344 gh-visibility | - | real failure, not a flake: `FAIL  7 gtimeout bound` |
| #2345 java-fidelity-experiment | - | real failure: case 13 debuginfo. The script is now a shim; re-check where case 13 lives |

**Fix unit U-G3 (M).** Reproduce each failure in an ubuntu-26.04 container; fix `internal/core/probe`,
`internal/core/gh`, `toolbelt/lib/gh-visibility.sh`, `internal/corroborate/fidelity`; remove the pins in
`toolbelt-tests.yml`, `rsdd-go.yml`, `flake-hunt.yml` and refresh `tests/fixtures/merge-gate/wf-real-toolbelt-tests.yml`.
Contends on the workflow files with PRs #2772/#2777 (#2753) and #2465.

### G4. Real load or timing flakes (5 issues) — P2

| Issue | A | Failing line | Root cause as far as known |
|---|---|---|---|
| #2529 hook-kit-run | A | `FAIL  teeth PORTABLE-DRIFT-ABSOLUTE: case FAILS on the unmutated SUT — tooth is vacuous`; second time `teeth ENV-INVALID-ACCEPTED: case FAILS on the unmutated SUT` | the baseline run of a teeth control fails under `run-all -j` on a PR shard; cause not named |
| #2553 ghidra-c-exporter | - | `FAIL  teeth FOREIGN-NOTE-DROPPED: case FAILS on the unmutated SUT — tooth is vacuous` | same shape as #2529, same day, another shard |
| #2554 mutant-jobs | - | `FAIL  jobs: throttle peak jobs=4 ->  (want 4)` | the peak probe read empty: an unproven zero in the test, not a throttle defect |
| #2615 kit-flake-hunt | A | `SCEN-BAD: the running suite survived an interrupted tool` | the case waits a fixed time; host load was 68 |
| #2454 rsdd-go `internal/formats` | A | goroutine dump after 0.711 s, no test name, header line cut | hypothesis only: out of memory under the 1 GiB `RLIMIT_AS`; the suite prints only the tail |

All four bash suites passed 3/3 under `--load 2` in run 46150398759, so `--load 2` does not reproduce #2529, #2553
or #2554; they were seen under `run-all -j 4` on PR shards.

**Fix unit U-G4 (M, bash tests).** (1) `tests/rsdd-go.test.sh` prints the first lines of a failing package, so the
next #2454 names itself (S). (2) Reproduce #2529/#2553 under `-j` with repeated runs, then make the baseline hermetic
(`tests/hook-kit-run.test.sh`, `tests/ghidra-c-exporter.test.sh`). (3) `tests/mutant-jobs.test.sh`: an empty peak
is a typed failure of the probe. (4) `tests/kit-flake-hunt.test.sh`: wait on the observable condition with a
deadline. Contends with PR #2865 (flake-hunt suite) and with #2627/#2571 on `rsdd-go.test.sh`.

### G5. Tests that depend on the ambient environment (4 issues, all A) — P2

| Issue | Root cause | Unit |
|---|---|---|
| #2601 | `signal 1 is 129` runs `kill -HUP $$`; under `nohup` SIGHUP is inherited as ignored, the shell exits 0 | S, `internal/corroborate/fidelity/units_test.go` |
| #2647 | `TestDifferentialContainmentArgv` fails when `TMPDIR`/`GOTMPDIR` is under the home tree, which the kit's own rules require; passes in CI (`/tmp`). Cause not confirmed | S-M, `internal/budget` (test or the containment path derivation) |
| #2757 | a caller-set `RSDD_BIN` built with cgo dies at random under `ulimit -v 1048576` | M, `internal/commands/version.go` (`cgo=on|off`), `tests/run-all.sh` + its suite |
| #2590 | looks fixed, see section 3 | - |

Parallel: the three touch different packages. #2647 contends with the `internal/budget` work of G7/G8.

### G6. Defects in bash scripts and libs still live on main (8 issues, all A) — mostly superseded by the port

**Root cause.** Silent-zero and parsing defects found while porting. The Go side already behaves correctly and
declares the divergence; the bash copy stays wrong until its last consumer is a shim.

| Issue | Bash file on main | Live consumers left | Recommendation |
|---|---|---|---|
| #2302 `delta_info` absent-file zero, `strip_bom` swallows read errors | `lib/retro-grammar.sh` (927 lines), `lib/retro-status.sh` (603) | only `research-sdd-status.sh` | no bash fix; closes when #2549 S8 makes the status script a shim |
| #2303 `row_titles` hand-copied id skip (`retro-grammar.sh:911`) | same | same | same; Go already uses the shared rule |
| #2304 second delta table's header counted as data | same | same | **decision**: counting rule; Go keeps the quirk on purpose |
| #2291 `target_paths_all`, `list_state_files` silent zeros | `lib/target-paths.sh` (no live consumer), `lib/state-files.sh` | `research-sdd-init.sh`, `research-sdd-status.sh`, `state-update.sh` | no bash fix; closes with the init and status ports |
| #2280 indented FOCUSES rows shift columns | `research-sdd-status.sh:948`, `focus-partition-audit.sh:242` | `focus-partition-audit.sh` is 513 lines of bash, not ported | fix in the port of `focus-partition-audit.sh`, or S bash fix now |
| #2278 `reason-codes.test.sh` scans a hard-coded list | `tests/reason-codes.test.sh:43` | list grew (now includes `stage-retro.sh`, `lib/rsdd-exec.sh`) but is still hand-written | one unit with #2450 (G9) |
| #2190 positional `sha256sum` readers | `install/research-sdd-install.sh:435,437`, `extract-pdf.sh`, `dynamic.sh`, `lib/tool-env.sh` | clean-check and verify-block are shims now | fold into #2739 (installer) and PR #2868 (extract-pdf) |
| #2794 `decompile-native.sh quick` fails on a PE | `decompile-native.sh` | - | PR #2793 open |

Priority: P1 for #2280 (wrong status cell, silently) and #2794 (tool unusable on a supported input); P3 for the rest.

### G7. Silent zeros and untyped states in the Go ports and the shim (12 issues) — P1/P2

**Root cause.** The ports kept legacy behaviour byte for byte. Where the legacy returned a zero it could not prove,
or an exit code with two meanings, the Go command does too.

| Issue | A | Defect | Unit (package) | Size | P |
|---|---|---|---|---|---|
| #2736 | A | `rsdd status show` prints an empty consistency block and exits 0 when verify-state could not run | `internal/status/show/reportnext.go` | S | P1 |
| #2410 | A | `rsdd-exec.sh` degrades with exit 2, the usage code. This is why G1's bodies read `exit=2` with no reason | `toolbelt/lib/rsdd-exec.sh` + shim suites | M | P1 |
| #2455 | A | budget verify: unescaped JSON payload; `wc -m` failure reads as 0 = within budget | `internal/budget` | S | P1 |
| #2750 | A | fetch-doc leaves `SOURCES.md` and `sources/` disagreeing after a mid-operation failure; `srcregistry.Append` has no lock | `internal/sources/place`, `sources/fetchdoc`, `core/srcregistry` | M | P1 |
| #2403 | - | strict pkill guard allows a malformed payload. Decided 2026-11-01: fail closed, lands with the phase 8 cutover to `rsdd guard pkill` | `templates/hook-pretool-pkill-guard.sh` → Go (parked branch `feat/2355-guard-kit-run`) | S | P1 |
| #2424 | A | squashfs entry cap only after extraction; silent stage cleanup; untyped python3 skip | `internal/formats` | M | P2 |
| #2428 | A | zip-metadata/zip-stored advisories | `internal/formats` | S | P3 |
| #2444 | A | bacnet: a late send error drops collected evidence; uncovered boundaries | `internal/bacnet` | S | P2 |
| #2497 | A | palette-lexicon: no XML depth or element cap, the Go runtime aborts instead of `status:failed` | `internal/niagara/palette/parse.go` | S | P2 |
| #2441 | A | `cli.Run` appends a `DEGRADED:` line on any exit 3 | `internal/cli/cli.go` | S | P3 |
| #2396 | - | kit-clean advisories; the timeout item looks handled (`kitclean.go:115` maps `git.ErrTimeout`) | `internal/verify/kitclean.go` | S | P3 |
| #2432 | A | SEC-15 unreadable modules dir reads as clean. The code is no longer in this repo (see section 5) | - | - | - |

Parallel: #2736 (status/show), #2455 (budget), #2750 (sources), #2424+#2428 (formats), #2444 (bacnet), #2497
(palette) are six disjoint packages. #2736 waits for PR #2854 (same package). #2441 touches the shared `cli`
package: serial with anything else that edits it. #2410 waits for PR #2862 (same lib).

### G8. SessionStart hook budget and hook robustness (6 issues, all A) — P1/P2

**Root cause.** The 8,000-character budget is enforced per failure path only. A normal path can grow without
bound, and the shared cap cuts the wrong end of a line.

| Issue | Defect | Evidence |
|---|---|---|
| #2773 | tool-catalog hook DRIFT context has no cap | "one tool name of 5,000 bytes gives 5,305 characters"; no cap found in `internal/verify/toolcatalog/hookctx.go` |
| #2775 | `FailureContext` cuts away the typed-state suffix of a lone long line | `internal/core/hookenv/failure.go` |
| #2756 | mixed state (one hook failing, the others normal) is not measured or bounded | measurement first |
| #2610 | item 1 (panic boundary) is on main for every hook (`fc9c133c`, #2629); item 2 (case 3t) and item 3 (one core locale helper; copies remain in `verify/registryhook.go:99`, `corpus/archive_quote.go:90`) are open | partial |
| #2386 | jq-byte-compatible string encoder in core; `core/envelope` has `jqValidUTF8`, a private `jqQuote` remains at `internal/verify/statehooks.go:495` | partial |
| #2215 | report a stale shared checkout first, so drift WARNs are not false alarms | not started |

**Fix units.** U-G8a (M): #2773 + #2775 (`internal/verify/toolcatalog`, `internal/core/hookenv`). U-G8b (M):
#2756 measurement in `internal/budget`, together with #2455 and #2647 (same package, one writer). U-G8c (S-M):
#2610 item 3 + #2386, a core helper replacing copies in five packages; do it with #2618 (G9), same family.
U-G8d (M): #2215 in `internal/sweep` (`all*.go`). U-G8a and U-G8d are parallel; U-G8c contends with everything
that edits verify, corpus, gate or retro.

### G9. Go modularity and port cleanup (11 issues) — P2/P3

**Root cause.** Each lane ported its own copy of shell-semantics helpers, and patterns compile at start whatever
command runs.

| Issue | A | State | Unit |
|---|---|---|---|
| #2644 | A | PR #2854 open | - |
| #2861 | A | PR #2862 open. Follow-up in the issue: convert verify, retro, corpus, maint, gate, status, core/kit and add an archtest rule | follow-up is L; one package per PR, last in the queue (it touches everything) |
| #2618 | A | spec S4/T4. Copies still on main: `budget/sandbox.go:162`, `gate/merge.go:114`, `core/hookwiring/wiredexec.go:126`, `gate/retrogate.go:392`, `install/detect_tools.go:113` | M, after #2854 |
| #2450 | A | no `reasons.Code` use found in `internal/sweep` or `internal/verify` | M, with #2278: emitters checked against the Go package |
| #2770 | A | phase 8 slice 2: 58 literals in 34 files | L, sliced; depends on #2758 (PR #2778) |
| #2321 | A | archtest does not ban `filepath.Abs` | S, `internal/testkit/archtest`, then `core/fsx` |
| #2579 | A | `dropDegraded`, `dropJQ` still in the untagged `gate/mergeharness_test.go` | S |
| #2407 | - | usage text still says `lint-block.sh`; phase 8 | S, at shim removal |
| #2411 | - | `(?i)` in the lint core regexes misses U+0130/U+0131 | S, `internal/lint` |
| #2600 | A | looks fixed, see section 3 | - |
| #2418 | A | one of the two zip readers is no longer in this repo, see section 5 | - |

### G10. Teeth gate truthfulness and test hardening (7 issues, all A) — P2

**Root cause.** A mutation result is trusted without proof that the unmutated package passes where the mutant runs,
and static test scans see only the literal forms their author wrote.

| Issue | State | Unit |
|---|---|---|
| #2592 | guard and debt list landed (#2682). `rsdd/teeth-debt.txt` still lists 8 packages: corpus, budget, maint, lint, gate, corroborate/kaitai, corroborate/native, corroborate/fidelity | one S-M unit per package, parallel (disjoint packages) |
| #2627 | equivalent-mutant allowlist, not started (`teeth-equivalent.txt` absent) | M, `tests/rsdd-go.test.sh` |
| #2571 | shard count 3 written twice in `rsdd-go.yml` (`[1,2,3]` and `format('{0}/3', …)`) | S, same suite and workflow |
| #2776 | three bypasses of the verify-block L29 checks | M, `internal/verify/block` tests |
| #2447 | skeleton advisories: `make parity` not exercised, race cap unproved | S |
| #2451 | merge-gate port follow-ups: gh watchdog note (decision), git timeout test, allow-path sweep | S-M, `internal/gate`, `internal/core/gh` |
| #2698 | every lane reported its classification in the comments; repoints landed in #2718 and #2720 | candidate to close, see section 3 |

#2627, #2571 and U-G4 item 1 all edit `tests/rsdd-go.test.sh`: one writer.

### G11. CI and local gate throughput (15 issues) — P2

**Root cause.** Gate time is the port's throughput limit: a Go-only change escalates to the full bash tier, and the
speed tools are not the default path.

| Issue | A | State |
|---|---|---|
| #2613 | A | PR #2768 open (`rsdd maint go-impact`, PR a) |
| #2753 | A | PRs #2772 and #2777 open (slices 8.1, 8.2a); 8.2b-8.5 not started |
| #2488 | A | looks fixed, see section 3 |
| #2501 | A | duplicate of closed #2858, fixed by #2864 |
| #2306 | A | looks fixed, see section 3 |
| #2465 | A | 8 shards: the workflow still has `shard: [1, 2, 3, 4]`; PR #2466 was closed unmerged. Decision |
| #2229 | A | partial: `rsdd maint pr-pipeline` plans restack, push, size-check, RDD, gate, CI wait + merge-gate. Writer-check, merge train and cache are not in the plan |
| #2230 | A | partial: `tests/suite-durations.txt` exists (hand-seeded); no `Slowest suites` line, no history file |
| #2231 | A | not started (no usage log on main); input for #2203 part 2 |
| #2232 | A | measurement, not started; needs #2230 |
| #2233, #2376 | A | quiet machine / machine-wide heavy-run lock: nothing on main |
| #2219 | A | nightly extras job installs no qemu/docker/frida and has no skip enforcement |
| #2244 | A | shared `emitters` cells and wrapper table still conflict; 46 files already under `reason-codes.d/` and `tool-registry.d/` |
| #2406 | - | stale `lint-block` line still at `tests/impact-blindspot.txt:36` |

**Fix units.** U-G11a (M): #2376 + #2233, one flock taken by `tests/run-all.sh`, `rsdd/Makefile` (`race`, `teeth`)
and the flake hunt. U-G11b (S): #2230 `Slowest suites` + history in `run-all.sh`. U-G11c (S): #2219 in
`toolbelt-tests.yml`. U-G11d (M): #2244 registry layout. U-G11e (S): #2406. `run-all.sh` is shared by U-G11a,
U-G11b and #2757 (G5): one writer. Workflow files are shared by U-G11c, U-G3, #2465 and #2753.

### G12. Delivery tooling: merge gate, PR pipeline, RDD driver (5 issues) — P1

**Root cause.** The delivery tools report a blocked state without its cause, or leave state behind when interrupted.

| Issue | A | Defect (quoted) | Unit | Size | P |
|---|---|---|---|---|---|
| #2869 | - | gate child "survived as an orphan (ppid 1) for 87 minutes and kept … gate.lock"; "The next pipeline waited for the lock for 62 minutes and its log held one line" | `internal/maint/prpipeline`, `internal/core/kitgate/locktimeout.go` | M | P1 |
| #2870 | - | `rdd-start-error: START did not start a review (action=None reason=None)` for `lens_context_budget_exceeded` | `internal/maint/rddstart.go` | S | P1 |
| #2412 | A | provider processes orphaned on interrupt; untyped exit at the 6 h bound | `internal/maint/rdd.go`, `rdddrive.go` | M | P2 |
| #2859 | - | the path-filter scanner reads workflow YAML line by line; quoted key, flow mapping and complex key are misread | `internal/gate/mergepf.go` | M | P1 |
| #2506 | A | merge-gate should accept a chain of per-commit acknowledgements | `internal/gate/merge*.go` | M-L | decision |

Parallel: #2869 (prpipeline) with #2870 (rddstart.go). #2870 and #2412 share the RDD files: serial.
#2859, #2506 and #2451 (G10) share `internal/gate/merge*`: serial. #2869 is the same class as #2412 (a child
outlives its driver) and as U-G11a (who holds the lock): consider one shared "stop the process group, name the
lock holder" helper in `internal/core`.

### G13. Go port epic units (15 issues) — tracked by the port, not new fix units

| State | Issues |
|---|---|
| Epic | #2270 (A) |
| Done on main, see section 3 | #2275, #2361, #2369, #2419 (all A) |
| Partial | #2370 (A): `sweep-all.sh` is a shim (#2692), `templates/hook-sessionstart.sh` is still 115 lines of bash. #2549 (A): S2-S7 merged, `research-sdd-status.sh` is still 2,642 lines (S8 open). #2739 (A): characterization and `internal/install/deploy` on main, the three scripts are still bash (548 + 351 + 1,729 lines) |
| Not started on main | #2467, #2468, #2469, #2470 (A): `research-sdd-init.sh` is 1,630 lines, no `internal/corpus/scaffold` |
| Parked for phase 8 | #2355 (A): WIP branch `feat/2355-guard-kit-run`; both templates stay bash (copied into targets) |
| PR open | #2758 (A): PR #2778 |
| Superseded | #2202 (-): evaluation-only issue, superseded by #2270 |

Open port PRs that reference only the epic: #2856 and #2909 (serial-console), #2865 (flake-hunt), #2866
(census-target), #2867 (install-tool), #2868 (extract-pdf).

### G14. Installer and harness (6 issues, all A) — P2/P3

| Issue | State |
|---|---|
| #2351 | vendor the SDD phase agents: not on main (no `research-sdd/agents/claude/research-sdd-phase-*`) |
| #2352 | notice still says "They are typically provided by gentle-ai" (`install/install.sh:451-455`); depends on #2351 |
| #2125 | gentle-shell behaviour tests: mostly covered per its 2026-10-12 comment; three items left need a decision |
| #2210 | default model and tier agents: model choice is user-owned |
| #2211 | study of how gentle-shell runs open models: not started |
| #2216 | guarded automatic update of the shared checkout: not started |

Units on the installer wait for the trio port (#2739): editing `install.sh` now is work the port redoes.

### G15. Docs, registry and corpus chores (7 issues, all A) — P3

| Issue | State |
|---|---|
| #2849 | PR #2850 open |
| #2782 | PR #2783 open |
| #2206 | overlaps #2849; the 14 absent targets need a per-row decision |
| #2205 | corpus work in niagara-research (pending §13 audit, escalated) |
| #2207 | 280 unrecorded tools: triage, not started |
| #2204 | doctrine diet: needs an agreed core size |
| #2203 | part 1 done (tiers, `suite-tiers.txt`); part 2 waits for #2231 data |

### G16. Retro deltas and target-labelled issues (100 issues, 2 approved)

| Kind | Count | Issues |
|---|---|---|
| Single retro delta | 68 | #2126, #2142-#2146, #2250-#2269, #2323, #2346-#2350, #2543, #2544, #2546, #2547, #2784-#2791, #2796-#2810, #2839, #2840, #2842-#2848 |
| Grouped deltas of one retro ("retro: open deltas …") | 20 | #2811-#2823, #2832-#2838 (82 checklist items) |
| Tool verdicts of one retro | 8 | #2824-#2831 (12 checklist items) |
| Return-token gate scope (bug, approved, PR #2855 open) | 2 | #2792, #2841 |
| Corpus decision | 1 | #2163 |
| Unclassifiable retro section | 1 | #2545 |

Only #2792 and #2841 carry `status:approved`. Every other delta needs approval before a PR can open (section 5).
The deltas are grouped by destination file in section 6.

## 3. Issues that look already fixed on origin/main

| Issue | Proof | Confidence |
|---|---|---|
| #2247, #2248, #2249 | PR #2328 merged; suite deleted or PASS 3/3 on 2026-11-28 | high |
| #2517, #2685 | see G2 | high |
| #2514 | not recurring since 2026-11-02; cause never named | medium |
| #2275 | `5bd2ff8c` added `toolbelt/lib/rsdd-exec.sh`; `internal/testkit/parity` is on main. `odd/tasks/go-port.md:244` still shows `[ ] U0.5` | high |
| #2361 | `4acd8c9f` (#2626) and `4494fb02` (#2769): `sweep-tools.sh`, its hook, `verify-tool-catalog.sh` and its hook are 12-15 line shims | high |
| #2369 | `8ab62326` (#2540): `templates/gen-catalog.py` deleted, `internal/corpus/catalog` present | high |
| #2419 | `53ab1a12` (#2427), #2533, `cbef8dc9` (#2542): `corroborate_java.py` deleted; `decompile-java.sh`, `java-fidelity-experiment.sh`, `corroborate-java.sh` are shims | high |
| #2488 | all four units visible: concurrency group with `cancel-in-progress` (`toolbelt-tests.yml:72-74`, `rsdd-go.yml:34`), `rsdd-go.test.sh` in the `dedicated` tier, `tests/suite-durations.txt`, explicit Go cache step keyed on the sources | high |
| #2501 | `c1649722` (#2864): `SUITE_PATTERN` accepts `_test.go` (`parse-red-evidence.cjs:21`); it closed #2858 and left this duplicate open | high |
| #2600 | `df7f2718` (#2652): `kit.ScriptsManifestRows`, `kit.BlockFileNameUnicode`, `kit.BlockPathUnicode`; L29 part in #2771; the rest is #2776 | high |
| #2306 | `tests/lib/stage-libs.sh` and `stage-libs.test.sh` on main; `RATCHET` is empty ("Empty since #2301") | high |
| #2590 | untagged `internal/corpus/archive_bin_test.go` defines `archiveRsddBin` (`7ed1f3bb`, #2634). Not run under `-tags nodiff` here | medium |
| #2698 | lane comments classify every hit; repoints in #2718, #2720. Not re-checked package by package | medium |
| #2202 | superseded by #2270 | high |
| Partial | #2610 item 1 (`fc9c133c`), #2396 timeout item (`kitclean.go:115`), #2370 (`sweep-all.sh`), #2278 (list extended), #2203 part 1, #2592 guard | - |

## 4. Duplicates and overlaps

| Keep | Duplicate or overlap | Note |
|---|---|---|
| #2792 | #2841 | same defect, one PR (#2855). #2811 item 7 asks for a related change (token from the active focus set) |
| #2794 | #2822 (item F6) | same defect, PR #2793 |
| closed #2858 | #2501 | fixed by #2864 |
| #2381 | #2379, #2344, #2345 | one root cause |
| #2849 | #2206, #2831 | registry row refresh; #2831 is the sullair row |
| #2814 item D2 | #2815 item M1 | `SOURCE_ROOTS` for verify-block; the retro says it recurred |
| #2253 | #2818 item 4 | same function, **opposite definitions** of `confidence` (section 5) |
| #2261 | #2814 item D3 | name the non-conforming Status token |
| #2250 | #2790 | fetch-doc target-dir and nested layout |
| #2803 | #2809 | probe-directory cites in verify-block |
| #2346 | #2832 item 1 | secrets pasted in chat |
| #2818 item 1 | #2819 item 1 | commit with a pathspec in a shared checkout |
| #2815 item M4 | #2816 item 4, #2818 item 2 | zsh dialect in sweeps and negative greps |
| #2829 | #2833 item 3, #2834 item 1 | `dcp-identify-set.ps1`, TIA over a tunnel |
| #2403 | #2821 item W4 | pkill guard reads the raw payload |
| #2787 | #2788 | the same new `SEDONA-SOX.md` |
| #2412 | #2869 | same class: a child outlives its driver |
| #2278 | #2450 | reason-code emitters are checked by a hand list |
| #2618 | #2610 item 3 | one core copy of a shell-semantics helper |
| G1 (27 issues) | each other | one cause |

## 5. Issues that need a human decision

| Issue | Decision |
|---|---|
| 98 retro deltas (G16 minus #2792, #2841) | none is approved. Approve or dismiss by destination-file batch (section 6), not one by one |
| #2253 vs #2818 item 4 | what skeptic `confidence` means: "how sure you are of your verdict" or "probability the claim is true as worded". The two deltas cannot both land |
| #2304 | count a second delta table's header row or not; it changes numbers several instruments print |
| #2506 vs #2870 | #2870 records "acknowledging every commit of a chain does not make the whole range reviewed … a large change is delivered as stacked PRs". Is the chain-walk of #2506 still wanted, or is it closed in favour of stacked PRs? |
| #2465 | 8 shards after PR #2466 was closed unmerged and shards were balanced by duration: still wanted? |
| G6 (#2302, #2303, #2291, #2190) | confirm "no bash fix, the port deletes the lib"; recommended |
| #2432, #2418 | their code (`internal/niagara/secaudit_scan.go`, `internal/niagara/bog`) is not on main; `internal/niagara` holds only `palette`. Close, or move to the niagara-go repository |
| #2859, #2869, #2870, #2396, #2403, #2406, #2407, #2411 | open without `status:approved`; three were filed in this campaign. Label them or decline them |
| #2206 / #2849 | per absent target: archived, or lives on another machine |
| #2163 | block B1201 documents a licence bypass: keep with a marker, downgrade, or remove. No agent acts on it |
| #2205 | apply or dismiss the niagara-research §13 audit (corpus work) |
| #2204 | the agreed size of the always-read doctrine core |
| #2210 | which default model and tier models (user-owned) |
| #2203 part 2, #2231 | whether to build the usage log that part 2 waits for |
| #2351, #2352 | vendoring the SDD phase agents: still wanted, and before or after the installer port? |
| #2842, #2845, #2820 item 1, #2814 item D5, #2825 | these ask to change niagara-research's own protocol card and tools, not the kit: route to the corpus |
| #2545 | restate the retro section in a canonical form, or dismiss |
| #2451 item 1 | should the Go gh runner print the watchdog note the bash lib printed? |
| #2846, #2847, #2848 | titles and bodies are in Spanish; kit artifacts are English. Restate when approved |

## 6. Retro deltas by the kit file they ask to change

`#N.k` = checklist item k of grouped issue #N. One delta can name two files; it is listed under each.

### Doctrine

| File | Section | Deltas |
|---|---|---|
| `METHODOLOGY.md` | §1 | #2268, #2838.1 |
| | §3 | #2812.1, #2817.1, #2832.2, #2259 (cross-ref) |
| | §4 | #2835.V2 |
| | §5 | #2259, #2347, #2791, #2818.6, #2833.5, #2835.V4 |
| | §6 | #2810, #2815.M10, #2816.1, #2816.4, #2819.2, #2847 |
| | §7 | #2834.5 |
| | §8 / §8b | #2260, #2261, #2811.9 |
| | §9 | #2816.2 |
| | §11 / §11a | #2267, #2544, #2817.2, #2836.T1 |
| | §12 | #2266, #2349, #2543, #2833.1, #2833.2, #2834.2 |
| | §14 | #2262, #2264, #2323, #2811.9, #2815.M3, #2832.3 |
| | §15 | #2833.6 |
| | §16 | #2811.8, #2811.10, #2820.1 |
| | §18 | #2815.M9 |
| | §19 | #2265, #2269 |
| | §20 | #2251, #2547, #2807, #2811.1, #2835.V1, #2835.V3, #2837.1, #2848 |
| | §21 | #2823.D3, #2834.3 |
| | renderer by deliverable role | #2839 |
| `PROMPT-LOOP.md` | hard rules, secrets | #2346, #2348, #2832.1, #2817.1, #2818.2, #2819.1 |
| | bootstrap | #2785, #2786 |
| | step 3 verify | #2256, #2800 |
| | step 4/5, seal, self-verify | #2255, #2258, #2815.M6, #2817.3, #2818.6 |
| | PDF extraction rules | #2263 |
| | delegation and writer contract | #2142, #2811.2, #2811.8, #2815.M4, #2815.M7, #2815.M8, #2815.M11, #2821.W17 |
| | return-token contract, close step | #2841, #2811.7, #2811.11, #2823.D2 |
| | compaction and resume | #2843 |
| | retro checkpoint | #2145 |
| | sources rules | #2811.4, #2820.2 |
| `PROMPT-LOOP-APPENDIX.md` | document cycle | #2789, #2796, #2798, #2802, #2804, #2805, #2806, #2808, #2837.2 |
| | delegation briefs, sub-agent verification | #2801, #2816.3, #2819.4 |
| | hard rules, loop mechanics, concurrent writers | #2844, #2818.1, #2840 (cross-ref) |
| `profiles/general` launcher | | #2839 |
| `TARGETS.md` (human-owned) | | #2831, #2846 |

### Instruments (code)

| Instrument (where the code is now) | Deltas |
|---|---|
| verify-block (`internal/verify/block`) | #2799, #2803, #2809, #2811.3, #2812.2, #2813.1, #2814.D2, #2815.M1, #2815.M2, #2817.3, #2835.V1, #2835.V2, #2838.1, #2257 |
| lint-block (`internal/lint`) | #2257, #2814.D1, #2815.M6, #2817.2, #2818.2 |
| verify-state (`internal/verify`) | #2260, #2323, #2784, #2143, #2811.11, #2814.D3, #2835.V3 |
| research-sdd-status (bash, port in #2549) | #2261, #2546, #2797, #2811.7, #2835.V3 |
| return-token gate (`internal/gate`) | #2792, #2841, #2811.7 |
| retro gate (`internal/gate`) | #2126 |
| fetch-doc (`internal/sources/fetchdoc`) | #2250, #2790, #2811.5, #2820.2 |
| adversarial verify / verdict (`.mjs`, `internal/adversarial`) | #2253, #2254, #2818.3, #2818.4 |
| verify-corrections (`internal/verify/corrections`) | #2262, #2264 |
| verify-sources | #2814.D4 |
| catalog (`internal/corpus/catalog`) | #2144 |
| kit-resolve | #2785 |
| state append / `--sync-state` | #2818.5 |
| `scan-firmware.sh` (bash) | #2823.D1 |
| `decompile-native.sh` (bash) | #2822.F6 (PR #2793), #2811.6 (docs) |
| `decompile-java`, `decompile-net` | #2826.T6, #2789 |
| pkill guard template | #2821.W4 |
| New tools proposed | #2811.1 (`coverage-map --documents`), #2811.4 (`stage-sources.sh`), #2823.D2 (`close-block.sh`), #2836.T1, #2146, #2824.T2, #2826.T5, #2827.T1, #2829 / #2834.1, #2833.4 |

### Toolbelt docs and templates

| File | Deltas |
|---|---|
| `toolbelt/tool-registry.md` | #2787, #2788, #2790, #2840, #2846, #2824.T9 |
| `toolbelt/DYNAMIC-SETUP.md` | #2350, #2829 (absorb item), #2836.T3, #2836.T5 |
| New how-to files | #2787 + #2788 (`SEDONA-SOX.md`), #2252, #2833.3, #2836.T4 |
| `toolbelt/NIAGARA-N4-FRAMEWORK.md` | #2817.4 |
| `toolbelt/GHIDRA-MCP.md`, `TOOLS.md` | #2811.5, #2811.6 |
| `toolbelt/DEPLOY-STATIC-VERCEL-CLOUDFLARE.md` | #2835.T1 |
| Shell, decompiler, caching, PLC notes | #2816.4, #2819.3, #2819.5, #2828, #2830 |
| `templates/block.template.md`, `toolbelt/capture-plan.v1.md` | #2813.2 |
| `templates/RESEARCH-STATE-document.template.md` | #2784 |

### Not a kit file

#2842, #2845, #2820.1, #2814.D5, #2825 (niagara-research's own card and tools); #2163 (corpus decision); #2545
(unclassifiable).

**How to batch.** Doctrine deltas all funnel into three files, so they are serial per file whatever the retro:
one writer per file, deltas grouped by section. The verify-block set is the densest code batch (14 deltas, one Go
package; the multi-root request appears in two retros) and is independent of the doctrine writers.

## 7. Parallelism summary

Shared files that force a serial order:

| File or package | Units that want it |
|---|---|
| `toolbelt/lib/rsdd-exec.sh` | PR #2862, #2410 |
| `tests/run-all.sh` | #2376/#2233, #2230, #2757 |
| `tests/rsdd-go.test.sh` | #2454, #2627, #2571 |
| `.github/workflows/*.yml` (+ the pinned fixture copy) | #2381/#2379, #2465, #2219, #2753 PRs, #2571 |
| flake hunt (`maint/kit-flake-hunt.sh` or PR #2865) | U-G1b, #2615 |
| `internal/status/show` | PR #2854, #2736, #2618 |
| `internal/budget` | #2455, #2756, #2647, #2618 |
| `internal/gate/merge*` | #2859, #2506, #2451, #2579, #2618 |
| `internal/maint` RDD files | #2870, #2412 |
| `internal/formats` | #2424, #2428 |
| `internal/cli` | #2441 |
| `METHODOLOGY.md`, `PROMPT-LOOP.md`, `PROMPT-LOOP-APPENDIX.md` | all doctrine deltas, one writer per file |

Disjoint, so they can run at the same time: `internal/sources` (#2750), `internal/bacnet` (#2444),
`internal/niagara/palette` (#2497), `internal/corroborate/fidelity` (#2601), `internal/verify/toolcatalog` +
`core/hookenv` (#2773, #2775), `internal/maint/prpipeline` (#2869), `internal/verify/block` (#2776 and the
verify-block deltas share it: serial with each other), each teeth-debt package of #2592.

## 8. Recommended order of the first 10 fix units

Before them, land what is already in review, because five units wait on it: PR #2854 (#2644), #2855
(#2792, #2841), #2862 (#2861), #2793 (#2794), #2850 (#2849), #2783 (#2782), and the port PR #2865.

| # | Unit | Issues | Why now | Files | Size | Parallel with |
|---|---|---|---|---|---|---|
| 1 | Read the proof run and close | G1 (27), G2 (6), plus #2501, #2488, #2275, #2361, #2369, #2419, #2600, #2306, #2202 | 42 of 238 issues are noise; no code | none | - | all |
| 2 | Pipeline stops its gate and names the lock holder | #2869 | P1: a silent 62-minute wait blocks every later unit | `internal/maint/prpipeline`, `core/kitgate` | M | 3, 4, 5, 6 |
| 3 | RDD driver names the native failure; stops its children | #2870, then #2412 | P1: the remedy (re-slice) is lost today | `internal/maint/rddstart.go`, `rdd.go` | S + M | 2, 4, 5, 6 |
| 4 | Status report types a verify-state that could not run | #2736 | P1: silent zero in the most-run instrument; after PR #2854 | `internal/status/show/reportnext.go` | S | 2, 3, 5, 6 |
| 5 | Hook context caps | #2773, #2775 | P1: one hook can take two-thirds of the session budget | `internal/verify/toolcatalog`, `core/hookenv` | M | 2, 3, 4, 6 |
| 6 | Budget instrument: escaped payload, typed `wc` failure, mixed worst case, home-tree test | #2455, #2756, #2647 | P1 + P2, one package, one writer | `internal/budget` | M | 2, 3, 4, 5 |
| 7 | Shim degrades with exit 3; flake hunt reports an environment failure once | #2410, U-G1b | P1: the cause of 27 misfiled issues; after PR #2862 and #2865 | `toolbelt/lib/rsdd-exec.sh` + shim suites; flake hunt | M + S | 8, 9 |
| 8 | Merge-gate path-filter reader decodes YAML | #2859 | P1: a path-filter exemption can be granted wrongly | `internal/gate/mergepf.go` | M | 7, 9 |
| 9 | fetch-doc keeps `SOURCES.md` and `sources/` consistent | #2750 | P1: stored data left inconsistent | `internal/sources/*`, `core/srcregistry` | M | 7, 8 |
| 10 | Real flakes and the failing-package header | #2454, #2529, #2553, #2554, #2615 | P2: each costs a re-run of a PR shard | four bash suites, `tests/rsdd-go.test.sh` | M | Go units; not with #2627, #2571 |

Next in line: T4 of the spec (#2618 with #2610 item 3 and #2386), ubuntu-26.04 parity and unpin (G3), the
machine-wide heavy-run lock (#2376, #2233), the teeth debt of #2592 one package at a time, and, once the deltas are
approved, the verify-block delta batch and one doctrine writer per file.

## 9. What was not read

- The proof run 46198674536 had not finished; G1's closure is conditional on it.
- Shard 4's artifact of run 46150398759 (230 MB) was not downloaded. For #2651, #2657, #2658, #2659 only the issue
  body and the shard 4 job log were read.
- #2660, #2661, #2666: the logs show teeth failures but no shim exit code; the G1 verdict is an inference.
- Bodies of #2758 and #2770 were read only up to about 1,400 characters.
- Comments were read for the flake issues and for #2125, #2203, #2210, #2355, #2379, #2403, #2419, #2506, #2549
  (partly), #2600, #2610, #2698, #2773; not for the other issues.
- The retro files in the target corpora were not opened: section 6 uses the `Target:` line and checklist text of
  each issue.
- "Looks fixed" in section 3 is from file presence, commits and one CI run; no suite was run here.
