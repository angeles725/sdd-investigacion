### kit-pr-pipeline

- `kit-pr-pipeline: <state>` (maint/kit-pr-pipeline.sh, kit-gate.sh, kit-wait-merge.sh: shims to `rsdd maint pr-pipeline`, `gate`, `wait-merge`; kit issue #2212): the PR
  pipeline ends in one typed state, each with its own exit code and exactly one continuation. It relays the RDD
  states in `reason-codes.d/kit-rdd.md` (`rdd-not-approved` 13, `rdd-start-error` 14, `consent-required` 15, `degraded` 3); `rdd-too-large` is exit 16 of
  `kit-rdd-start.sh` and exit 26 here, because 16 is `gate-failed` in this table. With `--per-commit` (kit issue #2948) a range
  refused for its size is reviewed one first-parent commit at a time; the states of a step (`rdd-too-large`, `rdd-not-approved`,
  `rdd-start-error`, `consent-required`) then name the commit (`#<pr> commit <sha8> <subject>`), and a chain that cannot be
  walked is `rdd-chain-not-walkable` (27).
  `tests/kit-pr-pipeline.test.sh` pins them; `maint/` is not a scanned directory, so they are listed here and not
  as table rows.

  | state | exit | continuation |
  |---|---|---|
  | `merged` | 0 | nothing to repair |
  | `restack-conflict` | 11 | resolve the conflict with the base by hand (the merge was aborted), then re-run |
  | `push-failed` | 12 | check network and credentials, then re-run |
  | `fetch-failed` | 21 | check network and the remote name, then re-run |
  | `bad-base-ref` | 23 | fix `--base-ref` / `--remote` (the base does not resolve), then re-run |
  | `dirty-tree` | 24 | commit or stash the tracked changes, then re-run |
  | `restack-error` | 25 | read the git error above (the merge failed without a conflict), fix by hand, then re-run |
  | `gate-failed` | 16 | read `<state-dir>/gate-pr<N>.log`, fix, then re-run (`--serial` for the section 5 reference run) |
  | `interrupted` | 16 | the gate was stopped by INT/TERM and gate.lock was released; re-run when ready (CI and merge were not attempted) |
  | `gate-lock-timeout` | 22 | another gate holds the lock; re-run when it finishes, or raise `--lock-timeout` on `kit-gate.sh` |
  | `ci-failed` | 17 | read the printed failing check, fix, push, then re-run |
  | `merge-degraded` | 18 | fix the failure merge-gate printed (`merge-gate: degraded: ...`), then re-run `kit-wait-merge.sh` |
  | `not-merged` | 19 | read the printed merge-gate refusal, then re-run |
  | `size-check-failed` | 20 | fix what the `--size-check` command reported, then re-run |
  | `rdd-too-large` | 26 | the native review refused the candidate for its size (the `kit-rdd-start: rdd-too-large: <code>: <message>` line above names it): split the PR into smaller slices and run each one; a retry of the same candidate cannot succeed |
  | `rdd-chain-not-walkable` | 27 | `--per-commit` did not (or could not safely) review the commits of a range refused for its size; the text after `#<pr>:` says why. `main-worktree`: run the pipeline from the linked worktree of the PR. `staged-changes`: commit or unstage. `chain-too-long`: more than 60 first-parent commits, deliver smaller slices. `walk-locked (another kit-pr-pipeline commit-chain walk holds <git-dir>/rsdd-merge-walk.lock)`: another pipeline or merge-gate walk uses the worktree; wait for it (or remove the lock file if none runs), then re-run. `cannot ...` or `HEAD moved ...; rerun`: git could not answer or something else moved HEAD; nothing was left moved, re-run. `interrupted (SIGINT\|SIGTERM) during the commit-chain review; HEAD restored`: re-run when ready. `head-restore-failed (original <form> <sha>) — restore by hand: <command>`: HEAD of the worktree could not be put back; run the printed command and check `git status` before anything else (the gate and CI were not attempted). Commits reviewed before a stop stay acknowledged, so a re-run starts from the first one that is still due |

- `kit-gate: impacted-none: gate rc=3 is run-all's typed answer, counted as a pass of the local toolbelt gate (0 suites
  ran): <reason>` (`rsdd maint gate`, and through it the pipeline and the merge train; kit issue #2918): not an end
  state but a passed gate, exit 0 from `kit-gate.sh`, and the pipeline goes on to CI and the merge. It is printed only
  when the gate command exited 3 and the last line it wrote is `run-all.sh --impacted`'s `Impacted: NONE — ...; 0 suites
  ran: nothing passed and nothing failed` (`reason-codes.d/run-all-impacted.md`); the gate log gets `gate
  verdict=impacted-none ...` after `gate rc=3`. Every other non-zero exit of the gate command is `gate-failed` (16),
  a `degraded` tool that exits 3 included.
