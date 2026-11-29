### census-target

- `Audit cross-check: DEGRADED — state file absent (<path>); starred types were NOT cross-checked`, `... state file not readable (<path>; a directory or no read
  permission) ...` and `... state has neither a '## Gap-backlog' nor a '## Dismissed file types' section outside comments and fenced blocks (<path>);
  no claim could be read` (census-target.sh, now `rsdd corpus census`, engine `internal/corpus/census`): stdout, exit 0. They are the typed
  DEGRADED states of the `--state` audit, in the report's own words rather than `degraded:` registry codes: the census itself ran, the cross-check did
  not, and none of them reads as OK. The third is followed by `note: state has an unterminated HTML comment ...` when a comment swallowed the rest of
  the file. Continuation: fix the path or the sections and re-run; an absent `## Dismissed file types` section alone is not degraded (the OK or WARNING
  line then ends with `note: state has no '## Dismissed file types' section`).
- `Audit cross-check: not run (pass --state ...)`, `NO-STARRED` and `INHERITED`: the three states of a run that had nothing to check, told apart from `OK` so
  that none reads as a clean audit. `INHERITED` is read only from the `## Dismissed file types` section (`- none — census inherited ...`, `--` accepted).
- `WARNING: N path(s) could not be traversed (permission denied); counts above may undercount the corpus.`: stdout, after the histogram and before the
  audit obligation, exit stays 0. N is the number of paths the walk could not enter or stat: an undercount that is invisible only on stderr would read as a
  clean census once the report is archived. Continuation: make the paths readable, or record the undercount in `## Dismissed file types`.
- An empty target prints the headers and no row: there is no `empty-input` line (kept from the script; see `tool-registry.d/census-target.md`).
