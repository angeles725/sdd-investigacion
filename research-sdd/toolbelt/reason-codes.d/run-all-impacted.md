### run-all-impacted

- `Impacted: NONE — the diff reaches no suite of --tier <t> (base <ref>, merge-base <sha>): <reach>; selected outside
  the tier: <suites|none>; 0 suites ran: nothing passed and nothing failed` (`tests/run-all.sh --impacted <ref>`, kit
  issue #2918; stderr, exit 3, BEFORE any suite runs): a typed answer, not a degraded state. `suite-impact.sh` printed
  its `Reach: go-test-only` line (every changed path is a Go test-only path of `research-sdd/rsdd`: the rsdd source hash
  excludes it and no non-test Go file embeds it) and no suite it selected is inside the tier. Exit 3 is neither a pass
  (0) nor a failure (1): a caller that reads only the exit code keeps treating "nothing ran" as not green. A caller that
  may go on without the toolbelt tier says so itself, for example as the pipeline's gate command:
  `kit-pr-pipeline.sh --gate-cmd 'bash research-sdd/toolbelt/tests/run-all.sh --impacted origin/main -j 4 --prove-teeth; rc=$?; [ "$rc" -eq 3 ] && rc=0; exit "$rc"'`
  (kit-gate echoes the `Impacted: NONE` line in its summary). The suites named as selected outside the tier (`rsdd-go`)
  run in their own CI job; the rsdd build itself is NOT checked in this state (a `*_test.go` with a broken package
  clause fails `go build`: the Go CI jobs and the unfiltered toolbelt shards report it).
- `Impacted: EMPTY — suite-impact selected N suite(s) but none is inside --tier <t> ...` (stderr, exit 1): the same
  empty intersection WITHOUT the `Reach:` line. The always-run set is in every other selection, so this means a broken
  manifest or tier, never "nothing to run".
- `Impacted: DEGRADED — <reason>; nothing ran ...` (stderr, exit 2): suite-impact could not answer (script absent, bad
  ref or no merge-base, no repository, exit != 0, no header / verdict / `Selected:` list, a header that disagrees with
  its list, a suite count that differs from the runner's, a suite the runner did not discover). A report of 0 suites
  with no `Reach: go-test-only` line, with another `Reach:` value, or next to `Escalated to FULL:` is DEGRADED too.
  None of the three is a row of the degraded table: `run-all.sh` lives in `tests/`, outside the scanned scripts.
