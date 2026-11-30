# Stack delivery diagnosis (T8, kit-improvements-2026-11-28)

Read-only diagnosis of the stacked delivery of the bash-to-Go ports, taken on 2026-11-29 with `origin/main` at
`9370e947` (#2925). No tracked file, branch, PR or port worktree was changed. Companion: `odd/tasks/stack-deliver-v3.sh`.

## 0. Method, controls and limits

- Sources: `~/.local/state/research-sdd/pipeline/` (gate and review logs), `gh pr view|checks`, the CI job logs
  (`gh api .../actions/jobs/<id>/logs`), the reflog and branches of each port worktree, `git merge-tree`.
- Pipeline order (help text of `rsdd maint pr-pipeline`): restack, push, review, gate, CI wait, merge. A gate failure
  is exit 16 and CI is never waited for; a CI failure is exit 17. The stack job's own log was lost (L11), so the exit
  code of each port below is inferred from the last stage that left evidence, except exit 11 (reflog).
- Slice validity: every commit of every remaining chain (107 tips) was checked out in a scratch worktree and judged
  with `gofmt -l .`, `go build ./...`, `go vet ./...` and `go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...`
  (the Makefile's `lint`). These are the steps of CI job `rsdd-go` before its tests. The chains' own commits were
  tested, not a rebased state. Per-tip logs: `/tmp/stack-diag-scratch/out/`.
- Controls of the instrument: `origin/main` passes all four; `35baf22b` (head of #2917) fails lint with the same 56
  U1000 lines CI printed; a compile error in a non-test file (Go `-overlay`, no file written in the tree) fails
  `go build`; a compile error in a `_test.go` passes `go build` and fails `go vet`.
- Not measured: `go test`, the CI teeth (`rsdd-go-bridge`), and `gentle-ai review assess` (no test, no gate and no
  review tool was allowed). Where a slice already ran in CI its teeth result is quoted; elsewhere it is a stated risk.
  The review kind of a commit is ground truth where a delivered slice shows it (the mode sentence of the PR body) and
  a prediction elsewhere, marked `(predicted)`.
- All 107 tips pass gofmt, build and vet. Every failing tip fails only at staticcheck: U1000 everywhere, plus ST1018
  on four tips of profile-target.

## 1. State per port

Legend: `ok` = the tip passes gofmt, build, vet and staticcheck; `U1000` / `ST1018` = staticcheck fails there.
`git cherry origin/main <chain>` marks every remaining commit `+`, and a simulated replay on `origin/main` drops none
as empty: nothing listed as "still to deliver" is already on main.

### review-slices (plan-review-slices.sh) — complete
- Merged: #2872 `88a1aa5b` (freeze, Go command, tests: 3 commits squashed), #2873 `43dd86df` (shim).
- `deliver/review-slices-rest` is 0 commits ahead. Old PR #2857 closed.

### census (census-target.sh) — complete
- Merged: #2919 `cbbbfeda` (freeze, Go command, tests), #2922 `b8158e0a` (shim). Both squash trees are identical to
  the pushed slice heads (`git diff` of `cbbbfeda`/`port/census-s1` and `b8158e0a`/`port/census-s2` is empty).
- `deliver/census-rest` is 0 ahead. Old PR #2866 closed.

### serial-console — shim pending, no open slice PR
- Merged: #2909 `5625437a` (freeze), #2910 `9149636a` (Go command, reviewed), #2911 `b73a6712` (tests).
- #2912 (shim) closed: the review returned `correction_required` (`rdd-drive-2912.log`: "candidate-caused severe
  findings"), the stray revert of L11. Pipeline exit 13 (inferred).
- To deliver: `182c0dde` on `port/serial-console-s9` (1 commit, 6 behind main, replays clean). `ok`.
  It also adds 5 lines to `odd/tasks/go-port.md` (a log entry, outside `research-sdd/`) and changes
  `tests/serial-console.test.sh` from 100644 to 100755. `deliver/serial-console-rest` still points at the pre-fix
  commit `f3898b67`: do not deliver that branch. Old PR #2856 is open.

### install-tool — tests slice open (#2915), shim pending
- Merged: #2885 `a34065df` (freeze), #2913 `4dd538fb` (command core + recipes, 1315 lines, reviewed and approved).
- #2915 `port/install-tool-s12`, head `5e3c1563`, 4 test commits, mode A. **CI is fully green** (rsdd-go, rsdd-go-test,
  rsdd-go-bridge 1-3, shellcheck, toolbelt-tests; `MERGEABLE`, `CLEAN`). Not merged because the **local gate** failed
  (exit 16): `gate-pr2915.log`, 177 of 178 suites, failed suite `corroborate-java.test.sh`, cases
  "five adapters succeed without target execution", "canonical launchers and diagnostics" and "stable report is
  deterministic and secret-free" (`java-corroboration.v1: completed with issues (cfr)` / `(vineflower)`).
  Verdict: host load. The slice changes only `_test.go` files under `internal/install/`; the suite and its SUT are
  untouched. (L11 names the install suite; the log names `corroborate-java.test.sh`.)
- To deliver: `7fbc465c` U1000, `b75fc990` U1000, `a60db713` U1000, `5e3c1563` ok (= #2915), `46be957f` ok (shim).

### extract-pdf — second slice open (#2917), invalid
- Merged: #2916 `e9aed6ed` (freeze).
- #2917 `port/extract-pdf-s12`, head `35baf22b`, 2 code commits, mode B, review approved and acknowledged
  (`review-cb06cd171089d949`). Two independent failures:
  - local gate rc=1 (`gate-pr2917.log`, 176 of 178): `lib-resolution-lint.test.sh` "planted lib/ check failed (1 of 68
    scripts): verify-cd-physical.sh(timed out after 30s)" and `mutant-jobs.test.sh` "teeth foreign: mutated helper did
    NOT fail case [jobs: foreign-job peak]". Verdict: host load (a 30 s timeout and a concurrency-peak case; the slice
    adds Go files of a package nothing imports yet). Pipeline exit 16. The task statement lists #2917 as having passed
    the local gate; the log on disk says it did not.
  - CI `rsdd-go`, step staticcheck: 56 U1000, first `internal/extract/pdf/args.go:9:5: var helpText is unused`.
    Verdict: defect of the slice (cut before `cd4eef15`, which holds the first users). Deterministic.
- To deliver: `21b1fb21` U1000, `35baf22b` U1000, `cd4eef15` ok | `9dca51ae` U1000, `43c15fbd` U1000,
  `2df8849e` U1000, `cad5f582` U1000, `9ec51cc4` ok | `477d13a0` ok (shim). Old PR #2868 is open.

### render-drawing — second slice open (#2924), invalid
- Merged: #2923 `3a6ead7b` (freeze; tree identical to `port/render-drawing-s1`).
- #2924 head `7cf308e9`, 1 commit, mode B, review approved (`review-4252a363bf296b22`), gate rc=0. CI `rsdd-go`:
  `internal/extract/renderdrawing/embed.go:9:5: var rendererSource is unused (U1000)`. Defect of the slice. Exit 17.
- To deliver: `7cf308e9` U1000, `f016c884` ok | `2ed893ca` U1000, `15fa17cb` ok | `4ff2116a` ok (shim).

### decompile-net — second slice open (#2926), invalid
- Merged: #2925 `9370e947` (core/probe dotnet-root refactor + freeze; tree identical to `port/decompile-net-s1`).
- #2926 head `a24af0ad`, 1 commit, mode B, review approved (`review-79ab44db21cc41d0`), gate rc=0. CI `rsdd-go`:
  9 U1000, first `internal/decompile/net/env.go:6:6: func envGet is unused`. Defect of the slice. Exit 17.
- To deliver: `a24af0ad` U1000, `92a9c9b8` ok | `5c047997` U1000, `29493850` ok, `9f1ee73d` ok | `c24782a8` ok (shim).

### verify-parity — nothing merged, #2927 open
- #2927 head `32521a23`, the first 6 of 8 commits (freeze, Go code, tests), mode A. staticcheck passes (CI `rsdd-go`
  green). Two failures:
  - local gate rc=1 (`gate-pr2927.log`, 177 of 178): `run-all.test.sh`, case "teeth-j-widen: mutant still names the
    suite — mutation not exercised (THEATER)" (the whole-second run-window tolerance, a timing case). Verdict: host
    load; the slice touches no file of that suite. Exit 16.
  - CI `rsdd-go-bridge (1)`: `gremlins: killed=37 lived=1 timed_out=2 ... LIVED at hex.go:25:29`, package
    `./internal/verify/parity`. Verdict: **defect of the chain order.** The mutant is the boundary of the NUL guard in
    `tokens()`; the commit that kills it, `0c170dd1` "verify parity NUL at the first and last byte", sits AFTER the
    shim commit `3322c957`, so mode A stopped before it. Deterministic: a re-run will fail again.
- To deliver: `ccd3370c` ok, `cca7cdf3` ok, `5a0190d0` U1000, `491c69bc` ok, `cba8d14f` ok, `32521a23` ok,
  `3322c957` ok (shim), `0c170dd1` ok.
- Fix (verified without touching the worktree): `0c170dd1` replays clean on `32521a23`, the shim replays clean on top,
  the final tree equals the current chain tip, and the reordered tip passes gofmt, build, vet and staticcheck.

### verify-cd-physical — nothing merged, #2929 open
- #2929 head `122dc055`, the first 9 of 10 commits, mode A. CI: rsdd-go, rsdd-go-test, rsdd-go-bridge 1-3 and
  toolbelt-tests all pass. Two failures, neither caused by the slice:
  - local gate rc=1 (`gate-pr2929.log`, 177 of 178): `detect-tools.test.sh`, case "teeth-tmpdir-contained: mutant did
    not leak rc=0 leaked=0" (two neighbouring controls print `DEGRADED ... leak not reproducible on this host`).
    Verdict: host-dependent teeth case, not the slice. Exit 16.
  - CI job `shellcheck`: `cancelled`, annotation "The job has exceeded the maximum execution time of 10m0s", stopped
    in step 3 "Lint toolbelt shell scripts". The step lints only `research-sdd/toolbelt` and `research-sdd/install`,
    which this PR does not touch (all 65 files are under `research-sdd/rsdd/internal/verify/`). Verdict: runner
    stall; re-run the job. Steps 4 and 5 of that job never ran for this head.
- To deliver: `b9511dfc` ok, `fa7a1747` U1000, `a1f78326` U1000, `ffdb05af` ok, `fe4d6aaa` U1000, `a84ee6de` ok,
  `c75ba182` ok, `c6ff929a` ok, `122dc055` ok (= #2929) | `4fa2cd07` ok (shim).

### verify-sources — nothing merged, #2930 open
- #2930 head `f9d34b18`, the first 11 of 12 commits, mode A. Local gate rc=0 (178 of 178). Exit 17 on CI:
  - `rsdd-go-bridge (1)`: `./internal/core/shellx killed=3 lived=1`, `LIVED at readloop.go:17:30`.
  - `rsdd-go-bridge (2)`: `./internal/core/findx killed=13 lived=5`, `LIVED at iname.go:23:19` (twice), `23:31`,
    `26:13`, `26:28`. `./internal/verify/sources` itself: lived 0 in every shard.
  Verdict: **real defect of the chain** (missing tests in the two new core packages; the port's package-scoped teeth
  covered only `verify/sources`). `iname.go` 23 and 26 are the `>= 'A'` / `<= 'Z'` comparisons of `asciiLower`: no
  case folds a name whose upper-case letter is `A` or `Z`, first and later in the string. `readloop.go:17` is
  `strings.IndexByte(l, 0) >= 0`: no case has a NUL as the first byte of a line. Deterministic.
- To deliver: `d1066090` ok, `9325e038` ok, `2cacaa71` ok, `8b6b182a` U1000, `d1e3b92c` U1000, `0dd7d5a0` ok,
  `947ccc62` U1000, `c89bc731` U1000, `ffb3dc74` U1000, `966d9fd2` U1000, `f9d34b18` ok | `de8cfa5f` ok (shim).

### flake-hunt — nothing merged, #2931 open, invalid
- #2931 head `b4495311`, 2 commits (freeze + command line/classification code), mode A, gate rc=0. CI `rsdd-go`:
  28 U1000 in `args.go`, `classify.go`, `quote.go`, first `internal/maint/flakehunt/args.go:11:7: const maxLoad is
  unused`. Defect of the slice. Exit 17.
- To deliver: `de44faba` ok (freeze), `b4495311` U1000, `9143dc4a` U1000, `cde4a3e9` ok | `5557758b` ok,
  `fc545fc0` ok | `86321636` ok (shim; also appends a log line to `odd/tasks/writer-check-go.md`). Old PR #2865 open.

### append-row, coverage-map, profile-target — no PR: exit 11, rebase conflict on the first rebase
All three trees are clean (`git status --porcelain` empty), no `port/<slug>-s*` branch and no `/tmp/stack-<slug>-body.md`
exist, and each reflog ends with `rebase (abort): returning to refs/heads/deliver/<slug>-rest` after partial picks.
The same conflicts reproduce against the current `origin/main` with `git merge-tree`:

| port | reflog time | commit that stops the rebase | file | hunk (ours = origin/main, theirs = the commit) |
|---|---|---|---|---|
| append-row | 11-28 20:52 | `9c6bcfb2` shim (10th of 10; 9 picked) | `toolbelt/tests/fixtures/lib-resolution/planted-lib-scripts.txt` | line 2: `census-target.sh` vs `append-iteration-row.sh` (both add one line at the same place; main's side from #2922) |
| coverage-map | 11-28 21:38 | `523044aa` registration (4th of 11; 3 picked) | `rsdd/internal/corpus/commands.go` | import line `corpus/census` vs `corpus/coverage`; table entry `{Name: "census", ...}` vs `coverage.Command` (main's side from #2919) |
| profile-target | 11-28 23:25 | `7d830d79` shim (8th of 23; 7 picked) | `planted-lib-scripts.txt` | line 26: `plan-review-slices.sh` vs `profile-target.sh` (main's side from #2873) |

profile-target has two more stops further on: `112fbaff` on `rsdd/internal/install/commands.go` (see section 3) and
`d37633f2` on `planted-lib-scripts.txt` once render-drawing's shim has merged.

Commits to deliver:
- append-row: `ceb646d0` ok (freeze), `cce1261f` U1000, `6513fe01` U1000, `5b95d0dd` ok | `66918ae5` U1000,
  `f0dacfa9` U1000, `39428abb` U1000, `d16231f4` U1000, `1f6a4ae9` ok | `9c6bcfb2` ok (shim).
- coverage-map: `36375b7c` ok (freeze), `872791c1` U1000, `d489b483` U1000, `523044aa` ok | `ec753074` U1000,
  `2f8bb74a` U1000, `1991a977` ok, `57d80549` ok, `3fec2c3e` ok, `8611feb7` ok | `55f23bba` ok (shim; one mode change).
- profile-target (two ports and one core package in one chain): `e6aae778` ok (freeze), `ec3ec769` U1000,
  `8e6d0fb0` ok | `0d722126` ok, `30bef18d` ok, `a25d8978` ok, `79487265` ok | `7d830d79` ok (shim) |
  `cd6abf93` ok, `bca375fa` ok, `062f5ec3` ok | `87333a05` ok (core/pytext), `27179bb2` **ST1018** |
  `6f28fd53` ST1018 (render-profile freeze, 1380 files), `ef0fc1e6` ST1018+U1000, `112fbaff` ST1018, `13fbeb5c` ok |
  `9e842b41` ok, `c3abb588` ok, `8a975046` ok | `d37633f2` ok (shim) | `43c7642c` ok, `d5e13f69` ok.
  ST1018 is `pytext_test.go` / `pytext_diff_test.go` holding raw U+00AD and U+200B in string literals; the escapes
  arrive only inside `13fbeb5c` (a refactor of other packages). **Defect of the chain**: the first valid tip after
  `87333a05` is `13fbeb5c`, so the pytext tests can only land together with the render-profile freeze and its
  review-due code, which the review refuses for size (L7).

### Summary of causes

| PR / port | stage that stopped it | cause | class |
|---|---|---|---|
| #2915 install-tool | local gate | corroborate-java, 3 cases | host load |
| #2917 extract-pdf | local gate; CI rsdd-go | 2 timing cases; 56 U1000 | host load; slice cut mid-code |
| #2924 render-drawing | CI rsdd-go | 1 U1000 | slice cut mid-code |
| #2926 decompile-net | CI rsdd-go | 9 U1000 | slice cut mid-code |
| #2927 verify-parity | local gate; CI bridge (1) | run-all teeth-j-widen; 1 lived mutant | host load; chain order |
| #2929 verify-cd-physical | local gate; CI shellcheck | detect-tools teeth case; job timeout | host; CI runner |
| #2930 verify-sources | CI bridge (1), (2) | 6 lived mutants in core/shellx, core/findx | chain (missing tests) |
| #2931 flake-hunt | CI rsdd-go | 28 U1000 | slice cut mid-code |
| serial-console | review of #2912 | stray revert (fixed locally in s9) | chain (fixed) |
| append-row, coverage-map, profile-target | first rebase | one-line list conflicts with merged ports | conflict |

Four of the thirteen gate runs of this delivery failed on a timing or host-dependent case, each in a different suite
that passed in every other run (`gate-pr2915`, `2917`, `2927`, `2929`). No load figure is recorded in the gate logs;
L11 records load 24-28 for #2915. Under CLAUDE.md section 3 each is a flaky case to file, not a slice defect.

## 2. Slicing plan

Rules applied:
1. A boundary is valid only where the tip is `ok` above.
2. CI teeth (measured on the slices that ran): a slice holding a `_test.go` of a package is judged on every non-test
   file of that package; a code-only slice of a package with no test yet is all "not covered" and passes (#2917,
   #2924, #2926 passed the bridge). So the test commits of one package go in ONE slice, even where an inner tip is
   lint-valid (inner valid tips are listed as "optional split, teeth unverified").
3. Review (L6, L7): data and tests need none; process-starting code, shell edits and mode changes do, and a reviewed
   slice must not hold recorded data. Reviewed code up to 1315 lines was approved (#2913).

Format: `<first sha>..<last sha>  kind  staticcheck=ok` then the size and notes.

### serial-console
```
182c0dde..182c0dde  review     staticcheck=ok   # shim, +212 -360; odd/tasks/go-port.md needs the unit ERE of the appendix
```

### install-tool
```
7fbc465c..5e3c1563  no-review  staticcheck=ok   # 4 test commits, +2000; this is #2915 as it stands (CI green, teeth passed)
46be957f..46be957f  review     staticcheck=ok   # shim, +136 -413
```
No smaller test slice is valid (the first three tips fail U1000).

### verify-cd-physical
```
b9511dfc..122dc055  no-review  staticcheck=ok   # freeze + code + tests, +4209; this is #2929 as it stands (teeth passed)
4fa2cd07..4fa2cd07  review     staticcheck=ok   # shim, +110 -527
```
Optional splits at `b9511dfc`, `ffdb05af`, `a84ee6de`, `c75ba182`, `c6ff929a` (all `ok`); they only add gate runs.

### verify-parity (after moving `0c170dd1` before `3322c957`)
```
ccd3370c..0c170dd1' no-review  staticcheck=ok   # freeze + code + tests + the NUL cases, +1955; verified on the reordered tip
3322c957'..3322c957' review    staticcheck=ok   # shim, +92 -209
```
As the chain stands the only valid first slice is `ccd3370c..32521a23` (staticcheck=ok), and it fails the CI teeth.

### verify-sources (after a test commit that kills the six mutants of section 1)
```
d1066090..f9d34b18+fix  no-review  staticcheck=ok for f9d34b18; the fix commit is not written yet
de8cfa5f..de8cfa5f      review     staticcheck=ok   # shim, +106 -711
```
Optional splits at `d1066090`, `9325e038`, `2cacaa71`, `0dd7d5a0`: `9325e038` and `2cacaa71` each hold code and its
test of a core package, so each would fail the teeth alone until the fix lands in the same slice.

### decompile-net
```
a24af0ad..92a9c9b8  review     staticcheck=ok   # code, +439 -4 (2 commits; the first alone fails U1000)
5c047997..9f1ee73d  no-review  staticcheck=ok   # tests, +1188 (optional split at 29493850, teeth unverified)
c24782a8..c24782a8  review     staticcheck=ok   # shim, +199 -610
```

### render-drawing
```
7cf308e9..f016c884  review     staticcheck=ok   # code, +413 -3
2ed893ca..15fa17cb  no-review  staticcheck=ok   # tests, +762
4ff2116a..4ff2116a  review     staticcheck=ok   # shim, +138 -309
```

### extract-pdf
```
21b1fb21..cd4eef15  review     staticcheck=ok   # code, +1329 -6: the ONLY valid code boundary
9dca51ae..9ec51cc4  no-review  staticcheck=ok   # tests, +2025: the only valid test boundary
477d13a0..477d13a0  review     staticcheck=ok   # shim, +250 -498
```
Risk: 1329 reviewed lines is 14 above the largest approved slice (#2913, 1315). If the review refuses it (exit 14)
there is no smaller valid slice: the three code commits must be re-split so each tip passes staticcheck.

### flake-hunt
```
de44faba..de44faba  no-review  staticcheck=ok   # freeze, +4359 (44 data files, 1 test file)
b4495311..cde4a3e9  review     staticcheck=ok   # code, +1366: the only valid code boundary (same size risk as extract-pdf)
5557758b..fc545fc0  no-review  staticcheck=ok   # tests, +1747 (optional split at 5557758b, teeth unverified)
86321636..86321636  review     staticcheck=ok   # shim, +150 -720; odd/tasks/writer-check-go.md needs the unit ERE
```

### append-row (after the rebase of section 3)
```
ceb646d0..ceb646d0  no-review             staticcheck=ok   # freeze, +4001
cce1261f..5b95d0dd  review (predicted)    staticcheck=ok   # code, +754; 6513fe01 runs a hook through core/proc
66918ae5..1f6a4ae9  no-review             staticcheck=ok   # tests, +1557: the only valid test boundary
9c6bcfb2..9c6bcfb2  review                staticcheck=ok   # shim, +232 -503
```

### coverage-map (after the rebase of section 3)
```
36375b7c..8611feb7  no-review (predicted) staticcheck=ok   # freeze + code + tests, +4671: no process-starting code found
55f23bba..55f23bba  review                staticcheck=ok   # shim, +196 -943, one mode change
```
If the assessment reads the code as due: `36375b7c..36375b7c` no-review, `872791c1..523044aa` review (+930),
`ec753074..8611feb7` no-review (+1525; inner valid tips at `1991a977`, `57d80549`, `3fec2c3e`), then the shim.

### profile-target + core/pytext + render-profile
After the rebase, and after moving the two pytext test hunks of `13fbeb5c` into `27179bb2`.
Verified on a reconstructed chain (objects only): the amended `27179bb2'` is `ok`, `6f28fd53'` ok, `ef0fc1e6'` U1000,
`112fbaff'` ok, `13fbeb5c'` ok with a tree identical to today's `13fbeb5c`.
```
e6aae778..e6aae778    no-review            staticcheck=ok   # profile-target freeze, 516 files
ec3ec769..8e6d0fb0    review (predicted)   staticcheck=ok   # profile-target code, +759
0d722126..79487265    no-review            staticcheck=ok   # profile-target tests, +1005
7d830d79..7d830d79    review               staticcheck=ok   # profile-target shim, +97 -226
cd6abf93..6f28fd53'   no-review (predicted) staticcheck=ok  # follow-up tests and bracket forms, core/pytext with its tests, render-profile freeze
ef0fc1e6'..112fbaff'  review (predicted)   staticcheck=ok   # render-profile code, +614
13fbeb5c'..8a975046'  no-review (predicted) staticcheck=ok  # locale refactor + render-profile tests, +970 -60
d37633f2'..d37633f2'  review               staticcheck=ok   # render-profile shim, +142 -639
43c7642c'..d5e13f69'  no-review (predicted) staticcheck=ok  # symlink fix + its test, +17 -2
```
Without the amendment the fifth slice can end at `87333a05` at most and the next valid tip is `13fbeb5c`, which puts
1380 data files inside a reviewed slice. Teeth of `core/pytext` and of the new `core/shellx/locale.go` are unverified
(the same class of gap as verify-sources).

## 3. Conflicts

`git merge-tree` replay of each chain, commit by commit. `tests/reason-codes.test.sh` is touched by every shim commit
at the same line but never conflicts locally: `.git/info/attributes` (untracked, this clone only) sets `merge=union`
for it. GitHub does not see that attribute; the pipeline's local restack hides it.

### Against current origin/main (`9370e947`)
| chain | result |
|---|---|
| serial-console (s9), install-tool, extract-pdf, render-drawing, decompile-net, verify-parity, verify-cd-physical, verify-sources, flake-hunt | clean |
| append-row | `9c6bcfb2`: `planted-lib-scripts.txt`, one-line list conflict (trivial: keep both, in sorted order) |
| coverage-map | `523044aa`: `rsdd/internal/corpus/commands.go`, one import line + one table entry (trivial: keep both) |
| profile-target | `7d830d79`: `planted-lib-scripts.txt` one line (trivial); `112fbaff`: `rsdd/internal/install/commands.go`, the import statement became a block on both sides (`install/tool` vs `install/renderprofile`) plus one table entry: a small hand merge, not a pure list conflict |

`planted-lib-scripts.txt` is `LC_ALL=C` sorted today: keep the order when resolving.

### Against each other, in the delivery order of section 5
Replay of all twelve chains in sequence, each on the result of the previous ones (trivial conflicts resolved by
keeping both sides):

| arriving chain | commit | file | against | kind |
|---|---|---|---|---|
| verify-sources | `0dd7d5a0` | `rsdd/internal/verify/commands.go` | verify-parity | trivial: one import line + one table entry |
| extract-pdf | `cd4eef15` | `rsdd/internal/extract/commands.go` | render-drawing | **not trivial**: both replace the stub (package comment, import, and `var Commands`: a literal with the render-drawing entry vs `append([]cli.Command(nil), pdf.Commands...)`); about 10 lines by hand |
| coverage-map | `523044aa` | `rsdd/internal/corpus/commands.go` | main (census) | trivial: one import line + one table entry |
| append-row | `9c6bcfb2` | `planted-lib-scripts.txt` | main (census) | trivial, one line |
| profile-target | `7d830d79` | `planted-lib-scripts.txt` | main (review-slices) | trivial, one line |
| profile-target | `112fbaff` | `rsdd/internal/install/commands.go` | main (install-tool) | small hand merge (import block + one entry) |
| profile-target | `d37633f2` | `planted-lib-scripts.txt` | render-drawing | trivial, one line |

Everything else replays clean in that order, including the verify-cd-physical registration against verify-parity, the
three `corpus/commands.go` writers against each other, and every `planted-lib-scripts.txt` line not listed.
The order changes which chain meets a conflict, not how many there are: extract-pdf and render-drawing always meet
once in `extract/commands.go`, verify-parity and verify-sources once in `verify/commands.go`.
Any resolution in a Go file must keep the import block gofmt-sorted (`make fmt-check` is the first CI step).

## 4. stack-deliver-v3.sh

`odd/tasks/stack-deliver-v3.sh`: `bash -n` clean, `shellcheck` clean at every severity. It was not run.

Changes against `stack-deliver.sh`:
1. `tip_ok`: at a candidate tip, in the port worktree, `make fmt-check`, `go build ./...`, `make vet`, `make lint`,
   each under `timeout`. Mode B starts at the end of the high-risk run and extends by one commit until the checks
   pass. Mode A takes the longest valid prefix inside the no-review prefix, and extends past it only when no
   review-free tip is valid (mode `A+`). The plain "extend" rule alone would have turned flake-hunt's first slice into
   freeze + code, which the review refuses for size; shrinking first keeps the freeze review-free.
   On pipeline exit 14 it retries at the next smaller valid tip, and stops with 14 when there is none.
2. Exit 26 when the remaining range touches a path outside the unit ERE (7th argument; default `research-sdd/rsdd/`
   and `research-sdd/toolbelt/`). Checked after every rebase, before any push. Names are read with `-z`: git quotes
   names with a tab, a backslash or non-ASCII bytes, and profile-target's replay trees hold such names.
3. `STACK-SLICE slug=... k=... pr=... mode=... first=... last=... commits=... of=... checks=... unit=... result=... rc=...`
   once per slice attempt, and once for a chain-level stop.
4. Also: exit 27 when no tip of the chain is valid; exit 3 (`degraded`) when a tool is missing or a check timed out
   (never read as a failed check); the conflicting files are printed on exit 11; `RESEARCH_SDD_KIT` is unset for the
   gate and the checks; the selection is a function (`choose_slice`) and the file can be sourced for tests.

Verification done without running it: `choose_slice` was sourced into a harness whose `tip_ok` answers from the 107
measured tips and whose `due` answers from the review kinds of section 2. It reproduces every plan of section 2.
Three mutants of the selection go red: mode A without the check yields `de44faba..b4495311` (exactly #2931), mode B
without the check yields `21b1fb21..35baf22b` (exactly #2917), and no extension yields exit 27 on flake-hunt.
The tight unit EREs of the appendix accept every file of their chain and refuse the four paths of the L11 incident
class (`.github/workflows/rsdd-go.yml`, `tests/merge-gate.test.sh`, `odd/tasks/phase8-cutover.md`,
`internal/commands/commands.go`).

Not covered by v3 (deliberately left to the operator):
- CI teeth are not run locally. A chain whose tests leave a mutant alive still stops at CI (exit 17).
- A gate failure (exit 16) still stops the port; v3 does not retry. Four of thirteen gates failed that way.
- v3 always opens a new PR. For a slice whose open PR is already right (#2915, #2929), run
  `kit-pr-pipeline.sh` on that PR instead, then start v3 for the rest.
- A review acknowledged on a narrower candidate (#2917, #2924, #2926) does not carry over: `already_reviewed` is
  bound to the exact trees (L6), so each widened code slice is reviewed again.

## 5. Delivery order and gate runs

Before any gate run:
- Close as superseded (wrong boundary): #2917, #2924, #2926, #2931.
- Chain fixes, each a local commit operation in its port worktree:
  1. verify-parity: move `0c170dd1` before `3322c957` (verified clean); `port/verify-parity-s1` then fast-forwards by
     one commit and #2927 can be reused.
  2. verify-sources: add the six missing cases (section 1) as a test commit before the shim; reuse #2930.
  3. profile-target: move the two pytext test hunks of `13fbeb5c` into `27179bb2` (verified clean).
  4. append-row, coverage-map, profile-target: rebase by hand with the resolutions of section 3.
- Re-run the cancelled `shellcheck` job of #2929.

Order (cheapest and already-proven first; ports that share a `commands.go` next to each other; the largest last):

| # | port | action | gate runs | reviews |
|---|---|---|---|---|
| 1 | install-tool | pipeline on #2915 as is, then v3 for the shim | 2 | 1 |
| 2 | verify-cd-physical | pipeline on #2929 as is, then v3 for the shim | 2 | 1 |
| 3 | serial-console | v3 with chain `port/serial-console-s9` | 1 | 1 |
| 4 | verify-parity | pipeline on #2927 after fix 1, then v3 for the shim | 2 | 1 |
| 5 | verify-sources | pipeline on #2930 after fix 2 and after resolving `verify/commands.go` (keep both), then the shim | 2 | 1 |
| 6 | decompile-net | v3 | 3 | 2 |
| 7 | render-drawing | v3 | 3 | 2 |
| 8 | extract-pdf | v3 after hand-merging `extract/commands.go` | 3 | 2 |
| 9 | flake-hunt | v3 | 4 | 2 |
| 10 | coverage-map | v3 after the manual rebase | 2 (4 if the code is due) | 1 (2) |
| 11 | append-row | v3 after the manual rebase | 4 | 2 |
| 12 | profile-target | v3 after fix 3 and the manual rebase | 9 | 4 |

Estimate: **37 gate runs** if nothing fails (39 if coverage-map's code is due), and 20 reviews. Every gate of this
delivery escalated to the full core tier ("Impacted escalated: FULL — no suite reaches the changed file", 178 suites)
and took 18 to 41 minutes (median about 33; read from the timestamps of the pipeline artifacts, eight runs) on the
loaded host, so about 20 hours of serialized gate time. At the
observed failure rate under load (4 of 13) expect about 11 more runs; on a quiet host, close to none.
Two things outside this task would cut that: the Go-only impact mapping being written in worktree
`impact-go-test-only` (RED line in `/tmp/red/impact-go-test-only`) would stop data and test slices from escalating to
FULL; and delivering while fewer workers run removes most reruns.

Open risks, in order of cost:
1. extract-pdf (+1329) and flake-hunt (+1366) code slices are at the size of the largest approved review and have no
   smaller valid boundary.
2. Teeth of every test slice not yet run in CI are unverified (decompile-net, render-drawing, extract-pdf, flake-hunt,
   append-row, coverage-map, profile-target, `core/pytext`).
3. Review kinds marked `(predicted)` were not assessed.
4. `go test` was not run at any tip; the CI evidence covers only the eight heads already pushed.
5. `/tmp/red/profile-target` holds one RED line, for `profile-target.sh`; the render-profile slices of the same chain
   would carry it too. Add a RED line for `render-profile.sh` before its shim slice.

## 6. Scratch left

- No scratch worktree remains (`scratch-diag-1` was removed with `git worktree remove`).
- `/tmp/stack-diag-scratch/` (1.8 MB): the check driver, the 107 per-tip logs and `out/*.tsv`, the CI job logs, the
  merge-tree helpers, the harness and three mutant copies of v3. Not deleted (deletion is not allowed to this worker).
- Unreferenced git objects in the shared object store: the simulated replay commits and trees (no ref points at them;
  `git gc` prunes them).

## Appendix: unit ERE per port (7th argument of v3)

Each was checked against its chain (0 paths outside) and against the four control paths (all refused).

Quote each ERE in single quotes on the command line.

### serial-console
```
^research-sdd/toolbelt/serial-console\.sh$|^research-sdd/toolbelt/tests/serial-console\.test\.sh$|^research-sdd/toolbelt/(tool-registry|reason-codes)\.d/serial-console\.md$|^research-sdd/toolbelt/tests/(reason-codes\.test\.sh|suite-durations\.txt|impact-(always|blindspot)\.txt|fixtures/lib-resolution/planted-lib-(scripts|exclusions)\.txt)$|^odd/tasks/go-port\.md$
```
### install-tool
```
^research-sdd/rsdd/internal/install/(tool/|commands_test\.go$)|^research-sdd/toolbelt/install-tool\.sh$|^research-sdd/toolbelt/tests/install-tool\.test\.sh$|^research-sdd/toolbelt/(tool-registry|reason-codes)\.d/install-tool\.md$|^research-sdd/toolbelt/tool-registry\.md$|^research-sdd/toolbelt/tests/(reason-codes\.test\.sh|suite-durations\.txt|impact-(always|blindspot)\.txt|fixtures/lib-resolution/planted-lib-(scripts|exclusions)\.txt)$
```
### verify-cd-physical
```
^research-sdd/rsdd/internal/verify/(cdphysical/|commands\.go$)|^research-sdd/toolbelt/verify-cd-physical\.sh$|^research-sdd/toolbelt/tests/verify-cd-physical\.test\.sh$|^research-sdd/toolbelt/(tool-registry|reason-codes)\.d/verify-cd-physical\.md$|^research-sdd/toolbelt/tests/(reason-codes\.test\.sh|suite-durations\.txt|impact-(always|blindspot)\.txt|fixtures/lib-resolution/planted-lib-(scripts|exclusions)\.txt)$
```
### verify-parity
```
^research-sdd/rsdd/internal/verify/(parity/|commands\.go$)|^research-sdd/toolbelt/verify-parity\.sh$|^research-sdd/toolbelt/tests/(verify-parity|block-files|lib-resolution-lint)\.test\.sh$|^research-sdd/toolbelt/tests/fixtures/lib-resolution/self-dir-fixed\.sh$|^research-sdd/toolbelt/(tool-registry|reason-codes)\.d/verify-parity\.md$|^research-sdd/toolbelt/tests/(reason-codes\.test\.sh|suite-durations\.txt|impact-(always|blindspot)\.txt|fixtures/lib-resolution/planted-lib-(scripts|exclusions)\.txt)$
```
### decompile-net
```
^research-sdd/rsdd/internal/decompile/(net/|commands(_test)?\.go$)|^research-sdd/toolbelt/decompile-net\.sh$|^research-sdd/toolbelt/tests/decompile-net\.test\.sh$|^research-sdd/toolbelt/(tool-registry|reason-codes)\.d/decompile-net\.md$|^research-sdd/toolbelt/tests/(reason-codes\.test\.sh|suite-durations\.txt|impact-(always|blindspot)\.txt|fixtures/lib-resolution/planted-lib-(scripts|exclusions)\.txt)$
```
### render-drawing
```
^research-sdd/rsdd/internal/extract/(renderdrawing/|commands(_test)?\.go$)|^research-sdd/rsdd/docs/render-drawing\.md$|^research-sdd/toolbelt/render-drawing\.sh$|^research-sdd/toolbelt/tests/render-drawing\.test\.sh$|^research-sdd/toolbelt/(tool-registry|reason-codes)\.d/render-drawing\.md$|^research-sdd/toolbelt/tests/(reason-codes\.test\.sh|suite-durations\.txt|impact-(always|blindspot)\.txt|fixtures/lib-resolution/planted-lib-(scripts|exclusions)\.txt)$
```
### extract-pdf
```
^research-sdd/rsdd/internal/extract/(pdf/|commands\.go$)|^research-sdd/toolbelt/extract-pdf\.sh$|^research-sdd/toolbelt/tests/extract-pdf\.test\.sh$|^research-sdd/toolbelt/(tool-registry|reason-codes)\.d/extract-pdf\.md$|^research-sdd/toolbelt/tests/(reason-codes\.test\.sh|suite-durations\.txt|impact-(always|blindspot)\.txt|fixtures/lib-resolution/planted-lib-(scripts|exclusions)\.txt)$
```
### flake-hunt
```
^research-sdd/rsdd/internal/maint/(flakehunt/|commands\.go$)|^research-sdd/toolbelt/maint/kit-flake-hunt\.sh$|^research-sdd/toolbelt/tests/kit-flake-hunt\.test\.sh$|^research-sdd/toolbelt/(tool-registry|reason-codes)\.d/kit-flake-hunt\.md$|^research-sdd/toolbelt/tests/(reason-codes\.test\.sh|suite-durations\.txt|impact-(always|blindspot)\.txt|fixtures/lib-resolution/planted-lib-(scripts|exclusions)\.txt)$|^odd/tasks/writer-check-go\.md$
```
### verify-sources
```
^research-sdd/rsdd/internal/(verify/(sources/|commands\.go$)|core/(findx|shellx)/)|^research-sdd/toolbelt/verify-sources\.sh$|^research-sdd/toolbelt/tests/(verify-sources|table-reader-parity)\.test\.sh$|^research-sdd/toolbelt/(tool-registry|reason-codes)\.d/verify-sources\.md$|^research-sdd/toolbelt/tests/(reason-codes\.test\.sh|suite-durations\.txt|impact-(always|blindspot)\.txt|fixtures/lib-resolution/planted-lib-(scripts|exclusions)\.txt)$
```
### append-row
```
^research-sdd/rsdd/internal/corpus/(appendrow/|commands\.go$)|^research-sdd/toolbelt/append-iteration-row\.sh$|^research-sdd/toolbelt/tests/append-iteration-row\.test\.sh$|^research-sdd/toolbelt/(tool-registry|reason-codes)\.d/append-iteration-row\.md$|^research-sdd/toolbelt/tool-registry\.md$|^research-sdd/toolbelt/tests/(reason-codes\.test\.sh|suite-durations\.txt|impact-(always|blindspot)\.txt|fixtures/lib-resolution/planted-lib-(scripts|exclusions)\.txt)$
```
### coverage-map
```
^research-sdd/rsdd/internal/corpus/(coverage/|commands\.go$)|^research-sdd/toolbelt/coverage-map\.sh$|^research-sdd/toolbelt/tests/coverage-map\.test\.sh$|^research-sdd/toolbelt/(tool-registry|reason-codes)\.d/coverage-map\.md$|^research-sdd/toolbelt/tests/(reason-codes\.test\.sh|suite-durations\.txt|impact-(always|blindspot)\.txt|fixtures/lib-resolution/planted-lib-(scripts|exclusions)\.txt)$
```
### profile-target
```
^research-sdd/rsdd/internal/(corpus/(profiletarget/|commands\.go$)|install/(renderprofile/|commands\.go$|deploy/(kitfiles|world)_test\.go$)|core/(pytext|shellx)/|verify/skilldrift_helpers_test\.go$)|^research-sdd/toolbelt/(profile-target|render-profile)\.sh$|^research-sdd/toolbelt/tests/(profile-target|render-profile)\.test\.sh$|^research-sdd/toolbelt/tool-registry\.d/(profile-target|render-profile)\.md$|^research-sdd/toolbelt/tests/(reason-codes\.test\.sh|suite-durations\.txt|impact-(always|blindspot)\.txt|fixtures/lib-resolution/planted-lib-(scripts|exclusions)\.txt)$
```

## Appendix: v3 invocations

Arguments: `<worktree> <slug> <red-file> <script-name> <old-pr|-> <chain-branch|-> '<unit-ere>'`. `W` is
`/home/cristian/investigacion/sdd-investigacion-worktrees`. The slug keeps the `port/<slug>-s<k>` numbering.

| slug | worktree | RED file | script name | old PR | chain branch |
|---|---|---|---|---|---|
| serial-console | `W/port-serial-console` | `/tmp/red/serial-console` | `serial-console.sh` | 2856 | `port/serial-console-s9` |
| install-tool | `W/port-install-tool` | `/tmp/red/install-tool` | `install-tool.sh` | 2867 | `deliver/install-tool-rest` |
| verify-cd-physical | `W/port-verify-cd-physical` | `/tmp/red/verify-cd-physical` | `verify-cd-physical.sh` | - | `deliver/verify-cd-physical-rest` |
| verify-parity | `W/port-verify-parity` | `/tmp/red/verify-parity` | `verify-parity.sh` | - | the reordered chain |
| verify-sources | `W/port-verify-sources` | `/tmp/red/verify-sources` | `verify-sources.sh` | - | the chain with the test fix |
| decompile-net | `W/port-decompile-net` | `/tmp/red/decompile-net` | `decompile-net.sh` | - | `deliver/decompile-net-rest` |
| render-drawing | `W/port-render-drawing` | `/tmp/red/render-drawing` | `render-drawing.sh` | - | `deliver/render-drawing-rest` |
| extract-pdf | `W/port-extract-pdf` | `/tmp/red/extract-pdf` | `extract-pdf.sh` | 2868 | `deliver/extract-pdf-rest` |
| flake-hunt | `W/port-flake-hunt` | `/tmp/red/flake-hunt` | `kit-flake-hunt.sh` | 2865 | `deliver/flake-hunt-rest` |
| coverage-map | `W/port-coverage-map` | `/tmp/red/coverage-map` | `coverage-map.sh` | - | the rebased chain |
| append-row | `W/port-append-iteration-row` | `/tmp/red/append-row` | `append-iteration-row.sh` | - | the rebased chain |
| profile-target | `W/port-profile-target` | `/tmp/red/profile-target` | `profile-target.sh` and `render-profile.sh` | - | the fixed, rebased chain |

The old-PR column was read from the open PR list (the single-PR versions of L6 still open); `-` where none was found
open. v3 switches the worktree to `deliver/<slug>-rest` reset to the chain branch: every port worktree is clean today.
