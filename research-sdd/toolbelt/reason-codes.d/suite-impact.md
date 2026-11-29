### suite-impact

- `degraded: suite-impact-oracle: <reason>` (`tests/suite-impact-oracle.sh`, kit issue #2201): same contract as the line
  that follows for the mutation oracle (missing tool, bad `--ref`, `<file> does not exist at <ref>`, `mutation did not change
  <file>`, `the instrument selected no suite`, `ran N of M unselected suites (could not look)`); exit 2.
- `degraded: suite-impact: <reason>` (`tests/suite-impact.sh` and `tests/suite-impact-replay.sh`, kit issue #2201): the
  impact map could not look, and says so on stderr with exit 2 instead of printing an empty selection. These two live
  under `tests/`, outside the scanned scripts, so they are NOT rows of the degraded table in `reason-codes.v1.md` (section "Degraded class"). Reasons: a runtime
  dependency (git, grep, sort, awk, tar, mktemp, find) is not on PATH; `not a git repository`; `bad base ref` / `bad head
  ref`; `head <ref> has no research-sdd/ tree to analyse`; `manifest absent` (`impact-always.txt` or
  `impact-blindspot.txt` missing from the analysed tree); `no test suites found`; `empty inventory of research-sdd/`;
  `SUITE_IMPACT_WIDE_THRESHOLD must be a positive integer`; `empty selection` (the always-run manifest selected nothing); and, for the replay, `instrument absent`, `bad ref`, and
  `no commit could be analysed (nothing was measured)`. An INVALID manifest line (no reason, a suite that does not exist,
  a duplicate, or a malformed `reach=` scope in `impact-blindspot.txt`: no globs, an empty glob, a glob not starting with
  `research-sdd/` or containing `..`, or `reach=` in `impact-always.txt`) is a finding, not a degraded state: exit 1 and no
  selection is printed. `--audit` also exits 1 on `AUDIT dead reach glob in impact-blindspot.txt: <glob> (<suite>)`, a reach
  glob that matches no file (it would silently never select its suite). Continuation: install the missing
  tool, fix the ref or the manifest, then re-run; never read an empty selection as "nothing is impacted".
- `Reach: go-test-only — every changed path (N) is a Go test-only path of research-sdd/rsdd (not in the rsdd source
  hash, not embedded): the always-run set (K) is not added` (`tests/suite-impact.sh`, kit issue #2918; a report line,
  exit 0): the ONE case where the selection may be empty and is still an answer. The report then prints `Impacted: 0 of
  M suites` and an empty `Selected:` list; `--format list` prints nothing on stdout and
  `suite-impact: no toolbelt suite reached: go-test-only — ...` on stderr. Related report lines, none degraded:
  `Go test-only: N changed path(s) placed by the suites that read them`; `Go embedded: N changed path(s) look test-only
  but a non-test Go file embeds them (//go:embed): placed as kit content`; `Go test-only rule: off (no impact-gotest.txt
  in <dir>): N path(s) placed as kit content` (the manifest directory does not carry the reader list, so the paths
  escalate as before). Escalations of the same rule: `a non-suite file reads the changed Go test-only path <path>:
  <file>`; `impact-gotest.txt is incomplete: <suite> names testdata or _test.go without a rsdd/ path (list it)` and
  `impact-gotest.txt has a dead reach glob: <glob> (<suite>)` (an incomplete reader list never narrows a selection); and,
  for a `.github` file outside `workflows/`, `actions/` and `scripts/`, `a non-suite file names the changed repository
  metadata file <path>: <file>`. `--audit` also exits 1 on `AUDIT dead reach glob in impact-gotest.txt:
  <glob> (<suite>)` and on `AUDIT missing from impact-gotest.txt: <suite> (names testdata or _test.go without a rsdd/
  path)`; `reach=none` outside `impact-gotest.txt` is an INVALID manifest line. Any other empty selection is still
  `degraded: suite-impact: empty selection`.
