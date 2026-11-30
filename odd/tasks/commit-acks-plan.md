# Plan: `kit-pr-pipeline` reviews a PR commit by commit (kit issue #2506, pipeline side)

Status: plan only (untracked). The merge-gate side is done (`rsdd gate merge` commit-chain walk). This is the separate
unit that makes the pipeline PRODUCE the per-commit acknowledgements the gate now accepts.

## 1. Why a separate unit

`internal/maint/prpipeline/rdd.go:31` (`rdd()`) reviews ONE candidate: `rdd-start --base-ref <o.base> <wt> <doc>` assesses
`<base>..HEAD` of the PR worktree and, when due, starts one native review of the whole range, then `rdd-drive` follows
it to acknowledgement. When the range is past the lens budget (about 1.5k lines or 80 files) the provider refuses it
(`lens_context_budget_exceeded`, rdd-start exit 16, pipeline `rdd-too-large` 26, #2870). Today that forces the port to be
cut into slices, one PR each. With the merge-gate walk, a PR whose commits were each reviewed against their parent
merges as one PR, so the pipeline must review per commit instead of refusing.

## 2. Facts the design rests on

- `gentle-ai review assess|start` select the candidate as `<--base-ref>..HEAD` of `--cwd`; there is no head flag.
- A review's authority is bound to the WORKTREE where it ran (#2213, measured again on PR #2914: same worktree
  `already_reviewed`, a detached temporary worktree at the same head `review_due high_risk`). So the pipeline must
  review each commit in the PR's own worktree, with HEAD at that commit.
- The gate side moves only the HEAD pointer (`git update-ref --no-deref HEAD <commit>`), records the original form,
  restores and verifies it. The pipeline reuses the same mechanism, not `checkout`/`reset`.
- The gate walks first-parent commits, oldest first, each against its first parent, and allows only
  `already_reviewed|passive|under_budget`. The pipeline's per-commit reviews must therefore use the SAME candidate per
  step: `--base-ref <commit>^1` with HEAD at `<commit>`.
- Typed lines the pipeline already owns: `rdd-not-due` (continue), `rdd-too-large` (26), `rdd-start-error` (14),
  `rdd-not-approved` (13), `consent-required` (15). Keep their meaning for the whole-range case.

## 3. Proposed behaviour (new step 4, `rddChain`, in `prpipeline/rddchain.go`)

1. Run the existing whole-range assess through `rdd-start` as today. Outcomes:
   - exit 0 (started) -> `rdd-drive` as today (unchanged: a PR within budget keeps ONE review, no behaviour change);
   - exit 10 (not due) -> unchanged;
   - exit 16 (too large) AND `--per-commit` is given (opt-in flag, default off) -> go to 2; without the flag the
     refusal stays byte-identical (`rdd-too-large` 26).
2. Preconditions (typed, before anything moves; same set as the gate, shared code): the PR worktree is a LINKED worktree,
   nothing is staged, no other walk holds `<git-dir>/rsdd-merge-walk.lock` (the SAME lock file, so a pipeline review and a
   gate walk exclude each other), at most 60 first-parent commits. Otherwise refuse with a typed state
   (`rdd-chain-not-walkable <why>`, exit 27, new) and do not move anything.
3. For each first-parent commit C of `<merge-base>..HEAD`, oldest first, with HEAD moved to C:
   - `rdd-start --base-ref C^1 <wt> <doc-C>`: exit 10 -> record `not-due`, next; exit 0 -> `rdd-drive <wt> <doc-C>` to
     acknowledgement; any other exit ends the walk with the same typed state the whole-range path would print, naming
     C (`rdd-too-large` for a single commit means THAT commit must be split: say which);
   - a merge commit is reviewed against its first parent like any other (usually too large: tell the user to rebase
     the lane instead of merging main).
4. Restore HEAD (form and sha verified, in a defer and on SIGINT/SIGTERM, exactly as `chainWalk` does) BEFORE the gate
   step runs. The review documents live in `<state>/rdd-<pr>-<sha8>.json` and `rdd-drive-<pr>-<sha8>.log`.
5. Then the existing gate step runs `rsdd gate merge`, which re-walks the chain read-only and allows it.
   `kit-pr-pipeline` prints one summary line: `rdd-chain: N commits: <sha8> <reviewed|not-due>, ...`.

## 4. What to share, what to add

- Share, do not copy: the HEAD-pointer record/move/restore/verify and the lock are in
  `internal/gate/mergechainhead.go` and `mergechainenv.go` (package `gate`). The pipeline lives in another domain
  (`internal/maint/prpipeline`), so archtest forbids importing `gate`. Move the pure part to `internal/core/gitwalk`
  (record form, `Move`, `Restore`, `Lock`, signal watcher; takes a `Git(dir, args...)` func), have `gate` and
  `prpipeline` both call it. That move is the first commit of the unit and must keep every `internal/gate` test green
  (the walk tests drive it through `mgRunner`).
- Add: `--per-commit` flag (args.go, help.txt, plan.go line for step 4), `rddChain` (<200 lines), the typed state
  `rdd-chain-not-walkable` (exit 27, reason-codes.d/kit-pr-pipeline.md, `kit-pr-pipeline` row in tool-registry.md).
- Do not touch: `rdd-start`/`rdd-drive` themselves (they already take `--base-ref` and a worktree), the gate step, the
  restack/push/size-check steps.

## 5. Tests (strict TDD, the unit's own RED first)

- fake `start`/`drive` steps (the injected `Step` seam in pipeline.go) + a fake git: whole range ok (no change), whole
  range too large without the flag (byte-identical 26), with the flag all commits acknowledged, one commit too large
  (names it), a drive that does not approve (13, names the commit), a merge commit, 61 commits, main worktree, staged
  changes, lock held, interrupt mid-walk (HEAD restored, exit 130/143), restore failure (never continues to the gate).
- one real-git test with stub `rdd-start`/`rdd-drive` that log `HEAD` at call time (as `mergechaingit_test.go` does).
- teeth on the new files; `make teeth TEETH_PKG=./internal/maint/prpipeline TEETH_EXCLUDE=/`.

## 6. Order and risks

Order: (1) `core/gitwalk` extraction (gate tests unchanged); (2) `rddChain` + flag + typed state + docs; (3) one dry run
of the pipeline on a real multi-commit PR (parent-owned: it runs review tools).

Risks to carry:
- A review acknowledged with HEAD attached to the lane branch might not read `already_reviewed` when assessed detached
  (the walk detaches HEAD). Probe once with a real acknowledged commit before step (2); if the binding includes the
  branch name, the walk needs `git symbolic-ref`-style stepping instead (move the branch ref, which is much riskier) and
  this plan must be re-decided.
- `rdd-drive` of a commit leaves its authority acknowledged in the worktree; a later `git commit` in the lane changes
  the range (the gate refuses until the new commit is reviewed). That is intended, but the pipeline summary must say so.
- Every review is minutes of provider time: 60 commits is the gate's bound, not a recommendation; the plan flag stays
  opt-in.
