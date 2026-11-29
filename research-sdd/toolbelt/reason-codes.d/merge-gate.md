### merge-gate

- `merge-gate: refuse: <verdict> (head=<sha>) — CI for this exact head must be green before merging` (`rsdd gate merge --merge`, kit issue #1426; `merge-gate.sh` is a shim over it). The CI `<verdict>` is one of `ci_failed (names)`, `ci_pending (names)`, `ci_skipped (names)` and `ci_missing (names)`, in that precedence. `ci_skipped` is new in phase 8 slice 8.0 and a declared divergence from the frozen bash original, which allowed it: a REQUIRED check whose latest run concluded `skipped` or `neutral`. Exit 1 (refuse), like the other three.

  | state | exit | continuation |
  |---|---|---|
  | `ci_skipped` | 1 | a required check did not run to success: find why the job was skipped (its `if:`, an upstream job) and re-run it; do not remove the name from `--required-checks` to get past it unless the check is genuinely not required for this PR |

- `merge-gate: allow: commit_chain_reviewed (N commits: <sha8> <reason>, ...) (head=<sha> base=<ref> merge_base=<sha>) ...` and its refusals and degrades (`rsdd gate merge`, kit issue #2506). When the whole range is `review_due` and holds several commits, the gate walks the first-parent commits (at most 60) and assesses each against its first parent with HEAD of `--cwd` moved to the commit (only the HEAD pointer moves; the original form is restored and verified). `<reason>` is `already_reviewed`, `passive` or `under_budget`. A merge commit is a step like any other. `rsdd maint pr-pipeline --per-commit` (kit issue #2948) produces the per-commit acknowledgements this walk reads and takes the same lock file `<git-dir>/rsdd-merge-walk.lock`, so a pipeline review and a gate walk of one worktree exclude each other.

  | state | exit | continuation |
  |---|---|---|
  | `allow: commit_chain_reviewed` | 0 | nothing to repair; every commit of the range was reviewed against its parent |
  | `refuse: review_due (commit <sha> <subject>: <reason>)` | 1 | the first still-due commit: review it against its parent in this worktree (`gentle-ai review ... --base-ref <sha>^1`), then re-run; if it is a merge of main, rebase the lane instead of merging main |
  | `refuse: review_due (<reason>) ... (commit chain not walked: main-worktree, ...)` | 1 | the chain may not be walked from the repository's main worktree: run the gate from the linked worktree of the lane |
  | `refuse: review_due (<reason>) ... (commit chain not walked: staged-changes, ...)` | 1 | commit or unstage the staged changes, then re-run |
  | `refuse: review_due (<reason>) ... (commit chain not walked: chain-too-long, ...)` | 1 | the range has more than 60 first-parent commits: deliver it as smaller PRs |
  | `degraded: walk-locked (another merge-gate commit-chain walk holds <file>)` | 3 | wait for the other walk (or remove the lock file if no walk runs), then re-run; nothing was moved |
  | `degraded: head-restore-failed (original <form> <sha>) — restore by hand: <command>` | 3 | HEAD of `--cwd` could not be put back: run the printed command, check `git status`, then re-run; this state never allows |
  | `degraded: commit <sha>: <why>` | 3 | a step's assess failed, was unparseable, off-schema or answered an unknown not-due reason: same repair as the whole-range `degraded:` lines; HEAD was restored |
  | `degraded: HEAD moved during the commit-chain walk (<a> -> <b>); rerun` | 3 | something else moved HEAD during the walk (HEAD was restored to the recorded form); stop the other process and re-run |
  | `degraded: interrupted (SIGINT\|SIGTERM) during the commit-chain walk; HEAD restored` | 3 | the gate was interrupted; HEAD is back as it was; re-run |
