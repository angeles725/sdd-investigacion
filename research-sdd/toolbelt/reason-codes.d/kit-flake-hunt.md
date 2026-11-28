### kit-flake-hunt

- `degraded: kit-flake-hunt: <reason>` (`maint/kit-flake-hunt.sh`, kit issue #2209; Go: `rsdd maint flake-hunt`, the script is a
  shim): the hunt could not measure, and says so on stderr with exit 2 instead of reporting a clean run. It lives under `maint/`,
  outside the scanned scripts, so it is NOT a row of the degraded table in `reason-codes.v1.md` (section "Degraded class").
  Reasons: `required tool 'bash'|'timeout'|'nproc' not found on PATH; the hunt cannot run`; `nproc gave no usable CPU count; pass
  --load N explicitly`; `repo directory not found: <dir>`; `run-all.sh not found at <path>; pass --suite/--suites or a valid
  --repo`; `run-all.sh --list-suites failed`; `suite list not readable: <file>`; `no suites selected (an empty list is not a
  clean hunt)`; `suite not found: <suite>`; `required tool 'node' not found on PATH; the selected *.test.mjs suites cannot
  run`; the output-directory refusals (`output directory <dir> is the repo or inside it (<repo>); choose another --out`,
  `... exists and is not empty; choose a fresh --out`, `... has a '.' or '..' component below its first missing directory; pass
  a normalized --out`, `cannot resolve output directory <dir>`, `cannot create output directory <dir>`); `load expired at run
  <R> (a worker is gone: --load-timeout <S> s was too short); the partial results are not a load measurement` (a suite measured
  without its load would read as stable); `nothing measured: all <N> suite(s) skipped in every run`; and, with `--file-issues`,
  `gh not found; --file-issues=apply cannot file anything`, `suite name '<name>' is not filename-safe; not filing`, `gh issue
  search failed for <suite>; nothing filed for it`, `gh failed for <suite>`. A bad flag or value is a usage refusal, also exit 2:
  the usage text after `kit-flake-hunt: unknown argument: <arg>` or alone (`-h` prints it and exits 0), `kit-flake-hunt: --runs
  must be an integer >= 1 (got '<v>')`, `--load must be an integer >= 0`, `--load must be at most 256 (got '<v>')`, `--load-timeout must be an integer >= 1`,
  `--suite-timeout must be an integer >= 1`, `--tier must be core or all`, `--evidence-url must be an http(s) URL`, `--suites and
  --suite are mutually exclusive`. Findings (exit 1, not degraded): `flaky: <suite> failed X/K — <line>` (some runs failed) and
  `broken: <suite> failed K/K — <line>` (every run failed: a defect, not a flake). Notes (never fail): `note: run-all.sh rejected
  --tier core; hunting the full suite list`, `would run: gh issue ...` (dry), `# dedupe not checked: gh unavailable or search
  failed`. Continuation: install the missing tool, fix the path or the list, or raise `--load-timeout`, then re-run; an interrupt
  (INT 130, TERM 143) stops the suite and the load workers by their recorded process groups, never by name.
