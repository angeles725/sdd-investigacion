### kit-pr-pipeline

- `kit-pr-pipeline: <state>` (maint/kit-pr-pipeline.sh, kit-gate.sh, kit-wait-merge.sh: shims to `rsdd maint pr-pipeline`, `gate`, `wait-merge`; kit issue #2212): the PR
  pipeline ends in one typed state, each with its own exit code and exactly one continuation. It relays the RDD
  states in `reason-codes.d/kit-rdd.md` (`rdd-not-approved` 13, `rdd-start-error` 14, `consent-required` 15, `degraded` 3); `rdd-too-large` is exit 16 of
  `kit-rdd-start.sh` and exit 26 here, because 16 is `gate-failed` in this table.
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
  | `gate-lock-timeout` | 22 | another gate holds the lock; the `kit-gate: gate-lock-timeout: ...` line above names the holder (`held by pid <P>, label <L>, age <A>, command: <C>`, or `holder unknown (stale record)`: its process is gone, so look for a leftover of its gate that still holds the lock and ends by itself); re-run when it finishes, or raise `--lock-timeout` on `kit-gate.sh`. The wait itself printed the same holder on stderr at once and every 60 s |
  | `ci-failed` | 17 | read the printed failing check, fix, push, then re-run |
  | `merge-degraded` | 18 | fix the failure merge-gate printed (`merge-gate: degraded: ...`), then re-run `kit-wait-merge.sh` |
  | `not-merged` | 19 | read the printed merge-gate refusal, then re-run |
  | `size-check-failed` | 20 | fix what the `--size-check` command reported, then re-run |
  | `rdd-too-large` | 26 | the native review refused the candidate for its size (the `kit-rdd-start: rdd-too-large: <code>: <message>` line above names it): split the PR into smaller slices and run each one; a retry of the same candidate cannot succeed |

- `kit-gate: impacted-none: gate rc=3 is run-all's typed answer, counted as a pass of the local toolbelt gate (0 suites
  ran): <reason>` (`rsdd maint gate`, and through it the pipeline and the merge train; kit issue #2918): not an end
  state but a passed gate, exit 0 from `kit-gate.sh`, and the pipeline goes on to CI and the merge. It is printed only
  when the gate command exited 3 and the last line it wrote is `run-all.sh --impacted`'s `Impacted: NONE — ...; 0 suites
  ran: nothing passed and nothing failed` (`reason-codes.d/run-all-impacted.md`); the gate log gets `gate
  verdict=impacted-none ...` after `gate rc=3`. Every other non-zero exit of the gate command is `gate-failed` (16),
  a `degraded` tool that exits 3 included.
