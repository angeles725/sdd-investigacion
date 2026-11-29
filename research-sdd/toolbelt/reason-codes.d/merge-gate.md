### merge-gate

- `merge-gate: refuse: <verdict> (head=<sha>) — CI for this exact head must be green before merging` (`rsdd gate merge --merge`, kit issue #1426; `merge-gate.sh` is a shim over it). The CI `<verdict>` is one of `ci_failed (names)`, `ci_pending (names)`, `ci_skipped (names)` and `ci_missing (names)`, in that precedence. `ci_skipped` is new in phase 8 slice 8.0 and a declared divergence from the frozen bash original, which allowed it: a REQUIRED check whose latest run concluded `skipped` or `neutral`. Exit 1 (refuse), like the other three.

  | state | exit | continuation |
  |---|---|---|
  | `ci_skipped` | 1 | a required check did not run to success: find why the job was skipped (its `if:`, an upstream job) and re-run it; do not remove the name from `--required-checks` to get past it unless the check is genuinely not required for this PR |

- `merge-gate: note: required check <name> not evaluated against path filters: cannot parse the jobs of <workflow> (<why>, <head|base> tree); stays required` (`rsdd gate merge --merge`, path filters of kit issue #1867). The path-filter reader never decodes YAML; a shape it cannot read with certainty makes the whole workflow unknown and the check stays required (exit and verdict as for any missing check: `ci_missing`). `<why>` values from the job and line shapes of kit issue #2859: `job name shape of <job>` (a name key it cannot decode: quoted, complex or differently cased key, a job that is not a block mapping, a `name:` that is empty, templated, a node property or a `Null`/`NULL`, or a tab-led line or quoted scalar that runs over several lines inside the job), `line endings are not consistently CRLF` (some lines end with LF only, or a CR sits inside a line), `multi-line scalar or tab-led line outside a job`. A workflow that ends every line with CRLF stays `jobs is not a block mapping`: it is deliberately not decoded.

  | state | exit | continuation |
  |---|---|---|
  | `job name shape of <job>`, `line endings are not consistently CRLF`, `multi-line scalar or tab-led line outside a job` | 1 | the check stays required: rewrite the workflow in the plain block form (`name: <text>` unquoted key, one line per scalar, LF endings), or wait for the check to report |
