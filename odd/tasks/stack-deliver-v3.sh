#!/usr/bin/env bash
# stack-deliver-v3.sh <worktree> <slug> <red-file> <script-name> <old-pr|-> [<chain-branch>|-] [<unit-ere>]
# Delivers the local commit chain of a port worktree as a sequence of stacked PRs.
#
# Slicing follows what the native review measures (gentle-ai review assess), not line counts:
#   mode A  the longest prefix of the remaining commits for which no review is due. It lands with the gate and CI only.
#   mode B  when the first remaining commit is itself due: the run of commits that are each high risk on their own
#           (the Go code, the shim). They are reviewed together, apart from the tests that read fixtures, because a
#           reviewer sees only the candidate and reports committed fixtures of an earlier slice as missing.
#           kit-pr-pipeline exit 14 means the review refused the size: retry at the next smaller valid boundary.
#
# v3 (odd/tasks/kit-improvements-2026-11-28.md L11 and L22; measurements in odd/tasks/stack-diagnosis.md):
#   1. CI-valid boundary. A slice is pushed only when, at its tip and in this worktree, `make fmt-check`, `go build ./...`,
#      `make vet` and `make lint` (the Makefile's pinned staticcheck) pass: CI job rsdd-go runs them on every slice, and a
#      slice cut where later commits hold the first users of a symbol fails there with U1000.
#        mode A  takes the LONGEST valid prefix inside the no-review prefix, so the slice stays review-free. When no tip
#                inside it is valid, the slice is extended by one commit until the checks pass (mode A+: the commits
#                added are due, so the pipeline starts the review for the whole slice).
#        mode B  starts at the end of the high-risk run and is extended by one commit until the checks pass (when no
#                tip from there on is valid: the largest valid tip inside the run).
#      A chain with no valid tip at all stops with exit 27. A check that could not run (missing tool, timeout) is
#      `degraded`, exit 3: it is never read as a failed check and never extended over.
#   2. Unit paths. After every rebase the files of the remaining range are listed; a path that does not match <unit-ere>
#      (default: research-sdd/rsdd/ and research-sdd/toolbelt/) stops the run with exit 26 before anything is pushed.
#      Pass the port's own ERE as the 7th argument to make the check tight (the per-port values are in
#      odd/tasks/stack-diagnosis.md); a deliberate path outside research-sdd/ must be named there.
#   3. One machine-readable line per slice attempt, on stdout:
#        STACK-SLICE slug=<slug> k=<n|-> pr=<n|-> mode=<A|A+|B|-> first=<sha|-> last=<sha|-> commits=<take> of=<left>
#                    checks=<ok|fail:<step>|degraded:<step>|-> unit=<ok|refused|-> result=<state> rc=<code>
#      result: merged | refused-size | stopped | pr-create-failed | unit-refused | no-valid-boundary | degraded |
#              rebase-conflict | unsplittable. Lines with k=- describe the chain, not one slice.
#
# Exits: 0 done, 2 usage or git failure, 3 degraded (a tool is missing or a check could not run), 11 rebase conflict,
#        14 the review refuses the smallest valid slice, 24 dirty tree, 26 a path outside the unit, 27 no valid slice
#        boundary in the chain, other = the pipeline's code.
# Environment: STACK_GO_PROCS (default 6) bounds the Go tools' parallelism; STACK_CHECK_TIMEOUT (default 1500 s) bounds
#              each check step; STACK_CHECK_LOGDIR (default /tmp) receives stack-<slug>-check-<sha>.log.
# The CI teeth (rsdd-go-bridge) are NOT checked here: a slice that holds a _test.go of a package is judged on every
# non-test file of that package, so the test commits of a package belong in one slice.
set -uo pipefail

say() { echo "[stack $SLUG $(date +%H:%M)] $*"; }
# status <k> <pr> <mode> <first> <last> <take> <left> <checks> <unit> <result> <rc>
status() { echo "STACK-SLICE slug=$SLUG k=$1 pr=$2 mode=$3 first=$4 last=$5 commits=$6 of=$7 checks=$8 unit=$9 result=${10} rc=${11}"; }
short() { git rev-parse --short=8 "$1" 2>/dev/null || echo -; }

# due <base> <commit>: prints "<due> <risk>" for the candidate base..commit
due() {
  git switch -q --detach "$2" || return 1
  gentle-ai review assess --cwd . --base-ref "$1" --committed-only --json 2>/dev/null |
    python3 -c 'import sys,json; d=json.load(sys.stdin); print(("1" if d["review_due"] else "0"), d["risk"])'
}

# tip_ok <commit>: the checks CI job rsdd-go runs before its tests, at <commit>, in this worktree. The verdict is kept
# per commit in CHK: "ok", "fail:<step>" or "degraded:<step>". Returns 0 ok, 1 a check failed, 3 a check could not run.
declare -A CHK=()
LAST=
tip_ok() {
  local sha=$1 step rc log
  LAST=$sha
  if [ -z "${CHK[$sha]:-}" ]; then
    git switch -q --detach "$sha" || { CHK[$sha]=degraded:checkout; return 3; }
    [ -f research-sdd/rsdd/Makefile ] || { CHK[$sha]=degraded:no-makefile; return 3; }
    log="$LOGDIR/stack-$SLUG-check-$(short "$sha").log"; : > "$log" || { CHK[$sha]=degraded:log; return 3; }
    CHK[$sha]=ok
    for step in fmt-check build vet lint; do
      echo "## $step" >> "$log"
      if [ "$step" = build ]; then
        # shellcheck disable=SC2086  # $U is a list of -u NAME words
        (cd research-sdd/rsdd && env $U GOFLAGS="-p=$PROCS" GOMAXPROCS="$PROCS" timeout -k 30 "$CHECK_TMO" go build ./...) >> "$log" 2>&1
      else
        # shellcheck disable=SC2086
        (cd research-sdd/rsdd && env $U GOFLAGS="-p=$PROCS" GOMAXPROCS="$PROCS" timeout -k 30 "$CHECK_TMO" make "$step") >> "$log" 2>&1
      fi
      rc=$?
      [ "$rc" -eq 0 ] && continue
      # 124/137: timeout stopped the step; 126/127: the tool could not start. Neither says the tip is wrong.
      case "$rc" in 124 | 126 | 127 | 137) CHK[$sha]="degraded:$step" ;; *) CHK[$sha]="fail:$step" ;; esac
      break
    done
    [ -z "$(git status --porcelain)" ] || CHK[$sha]=degraded:checks-left-the-tree-dirty
    say "checks at $(short "$sha"): ${CHK[$sha]} (log $log)"
  fi
  case "${CHK[$sha]}" in ok) return 0 ;; degraded:*) return 3 ;; *) return 1 ;; esac
}

# valid_down <from>: pick = the largest i in 1..<from> whose tip passes the checks, 0 when none. Returns 3 on degraded.
valid_down() {
  local i rc
  pick=0
  for ((i = $1; i >= 1; i--)); do
    tip_ok "${commits[$((i - 1))]}"; rc=$?
    [ "$rc" -eq 0 ] && { pick=$i; return 0; }
    [ "$rc" -eq 3 ] && return 3
  done
  return 0
}
# valid_up <from>: pick = the smallest i in <from>..n whose tip passes the checks, 0 when none. Returns 3 on degraded.
valid_up() {
  local i rc
  pick=0
  for ((i = $1; i <= n; i++)); do
    tip_ok "${commits[$((i - 1))]}"; rc=$?
    [ "$rc" -eq 0 ] && { pick=$i; return 0; }
    [ "$rc" -eq 3 ] && return 3
  done
  return 0
}

# choose_slice: reads commits[] (n entries) and base; sets mode (A, A+ or B) and take (0 = no tip of the chain passes
# the checks). Returns 3 when a check could not run (LAST names the tip).
choose_slice() {
  local i d r prev run takeA=0
  mode=-; take=0
  # mode A: longest prefix with no review due
  for ((i = 1; i <= n; i++)); do
    read -r d _ < <(due "$base" "${commits[$((i - 1))]}"); [ "${d:-1}" = 0 ] || break; takeA=$i
  done
  if [ "$takeA" -ge 1 ]; then
    mode=A
    valid_down "$takeA" || return 3
    take=$pick
    if [ "$take" -eq 0 ]; then
      # no review-free tip passes CI: grow into the commits that are due
      mode=A+
      valid_up $((takeA + 1)) || return 3
      take=$pick
    fi
    return 0
  fi
  # mode B: the run of commits that are each high risk on their own, extended until the checks pass
  mode=B; run=1; prev=${commits[0]}
  for ((i = 2; i <= n; i++)); do
    read -r _ r < <(due "$prev" "${commits[$((i - 1))]}"); [ "${r:-}" = high ] || break; run=$i; prev=${commits[$((i - 1))]}
  done
  valid_up "$run" || return 3
  take=$pick
  if [ "$take" -eq 0 ]; then
    valid_down $((run - 1)) || return 3
    take=$pick
  fi
  return 0
}

# degraded <mode>: the last tip checked (LAST) could not be judged
degraded() {
  say "degraded: a check could not run at $(short "$LAST"): ${CHK[$LAST]:-unknown}"
  status - - "$1" - "$(short "$LAST")" 0 "$n" "${CHK[$LAST]:-degraded}" - degraded 3
  exit 3
}

# Sourced (a test harness with its own due and tip_ok): only the functions above are defined.
[ "${BASH_SOURCE[0]}" = "$0" ] || return 0

[ $# -ge 5 ] || { echo "usage: stack-deliver-v3.sh <worktree> <slug> <red-file> <script-name> <old-pr|-> [<chain-branch>|-] [<unit-ere>]" >&2; exit 2; }
DEFAULT_UNIT='^research-sdd/(rsdd|toolbelt)/'
WT=$1; SLUG=$2; RED=$3; SCRIPT=$4; OLD=$5; CHAIN=${6:-}; UNIT=${7:-$DEFAULT_UNIT}
[ "$CHAIN" = - ] && CHAIN=
KIT=/home/cristian/investigacion/sdd-investigacion
PROCS=${STACK_GO_PROCS:-6}; CHECK_TMO=${STACK_CHECK_TIMEOUT:-1500}; LOGDIR=${STACK_CHECK_LOGDIR:-/tmp}
U=$(env | grep -E '^(PI_|GENTLE_|RESEARCH_SDD_KIT=)' | cut -d= -f1 | sed 's/^/-u /' | tr '\n' ' ')
G="env $U bash research-sdd/toolbelt/tests/run-all.sh --impacted origin/main --prove-teeth -j 6"
n=0

for tool in git gh gentle-ai python3 go gofmt make timeout; do
  command -v "$tool" >/dev/null 2>&1 || { say "degraded: $tool is not on PATH"; status - - - - - 0 0 - - degraded 3; exit 3; }
done
[ -r "$RED" ] || { say "the RED file $RED is not readable"; exit 2; }
# An ERE grep cannot compile would make the unit filter print nothing, which reads as "no path outside the unit".
printf '' | grep -E -- "$UNIT" >/dev/null 2>&1; [ $? -le 1 ] || { say "the unit ERE does not compile: $UNIT"; exit 2; }
cd "$WT" || exit 2
[ -z "$(git status --porcelain)" ] || { say "dirty tree"; exit 24; }
git fetch -q origin
work="deliver/$SLUG-rest"
if [ -n "$CHAIN" ]; then git switch -q -C "$work" "$CHAIN" || exit 2; else git switch -q -C "$work" || exit 2; fi
git rebase -q origin/main >/dev/null 2>&1 || {
  say "REBASE-CONFLICT on the first rebase: $(git diff --name-only --diff-filter=U | tr '\n' ' ')"
  git rebase --abort; status - - - - - 0 0 - - rebase-conflict 11; exit 11
}

k=$(git ls-remote --heads origin "port/$SLUG-s*" 2>/dev/null | sed -E 's/.*-s([0-9]+)$/\1/' | sort -n | tail -1); k=${k:-0}
while :; do
  git switch -q "$work"
  mapfile -t commits < <(git rev-list --reverse origin/main.."$work")
  n=${#commits[@]}
  [ "$n" -eq 0 ] && { say "DONE: every slice merged"; break; }
  base=$(git rev-parse origin/main)
  # L11: after any split or rebase, the files of the range must stay inside the port's unit.
  # -z: git quotes a name holding a tab, a backslash or a non-ASCII byte unless -z is given, and a quoted name
  # starts with '"' and would never match the ERE (the recorded replay trees hold such names).
  mapfile -d '' -t outside < <(git diff --name-only -z "$base" "$work" | grep -zvE -- "$UNIT")
  if [ "${#outside[@]}" -gt 0 ]; then
    say "UNIT-REFUSED: the remaining range touches ${#outside[@]} path(s) outside the unit ($UNIT):"
    for p in "${outside[@]}"; do
      say "  $(printf '%q' "$p")  (first changed by $(git log --format=%h --reverse "$base..$work" -- "$p" | sed -n 1p))"
    done
    status - - - "$(short "${commits[0]}")" "$(short "$work")" "$n" "$n" - refused unit-refused 26
    exit 26
  fi
  choose_slice || degraded "$mode"
  if [ "$take" -eq 0 ]; then
    say "NO-VALID-BOUNDARY: no tip of the $n remaining commit(s) passes fmt-check, build, vet and lint; fix the chain"
    status - - "$mode" "$(short "${commits[0]}")" "$(short "${commits[$((n - 1))]}")" 0 "$n" "${CHK[${commits[$((n - 1))]}]:--}" ok no-valid-boundary 27
    exit 27
  fi
  merged=0
  while [ "$take" -ge 1 ]; do
    end=${commits[$((take - 1))]}
    first=$(short "${commits[0]}"); last=$(short "$end")
    k=$((k + 1)); br="port/$SLUG-s$k"
    git switch -q -C "$br" "$end" || exit 2
    git push -q -u origin "$br" 2>&1 | grep -v '^remote'
    title=$(git log -1 --format=%s "$end")
    {
      echo "type:feature"; echo "Refs #2270"; echo
      cat "$RED"; echo
      echo "## What"
      echo "One slice of the port of \`$SCRIPT\` to the Go binary ($take of the $n commits still to land). The port is delivered as stacked PRs because the native review refuses the whole change as one candidate."
      case "$mode" in
        A) echo "This slice holds only commits for which the native review is not due (recorded data, tests): it lands with the local gate and CI." ;;
        A+) echo "This slice starts with commits for which the native review is not due and was extended to the first tip where gofmt, go build, go vet and staticcheck pass; the commits added are reviewed." ;;
        *) echo "This slice holds the commits the native review reads as high risk (code that starts processes, or the shim swap), up to the first tip where gofmt, go build, go vet and staticcheck pass. The fixtures and the tests of this port are in the neighbouring slices." ;;
      esac
      [ "$OLD" != "-" ] && echo "Supersedes #$OLD, which holds the description, measurements and declared divergences of the whole port."
      echo; echo "## Commits"; git log --format='- %s' origin/main.."$end"
    } > "/tmp/stack-$SLUG-body.md"
    pr=$(gh pr create --title "$title (slice $k)" --label type:feature --body-file "/tmp/stack-$SLUG-body.md" 2>&1 | grep -oE '[0-9]+$' | tail -1)
    [ -n "$pr" ] || { say "PR creation failed"; status "$k" - "$mode" "$first" "$last" "$take" "$n" ok ok pr-create-failed 2; exit 2; }
    say "slice $k mode $mode: PR #$pr, $take of $n commit(s), head $last"
    (cd "$KIT" && bash research-sdd/toolbelt/maint/kit-pr-pipeline.sh --consent granted --gate-cmd "$G" "$WT" "$pr" "$br" 2>&1) | grep -vE '^\s+PASS' | tail -25
    rc=${PIPESTATUS[0]}
    if [ "$rc" -eq 0 ]; then
      say "slice $k merged (#$pr)"
      status "$k" "$pr" "$mode" "$first" "$last" "$take" "$n" ok ok merged 0
      git fetch -q origin
      git switch -q "$work"
      git rebase -q --onto origin/main "$end" "$work" >/dev/null 2>&1 || {
        say "REBASE-CONFLICT after #$pr: $(git diff --name-only --diff-filter=U | tr '\n' ' ')"
        status - - - - - 0 $((n - take)) - - rebase-conflict 11; exit 11
      }
      merged=1; break
    elif [ "$rc" -eq 14 ]; then
      status "$k" "$pr" "$mode" "$first" "$last" "$take" "$n" ok ok refused-size 14
      say "slice $k (#$pr) is refused by the review as too large; closing it and retrying at the next smaller valid boundary"
      gh pr close "$pr" --comment "Too large for one native review; re-sliced smaller." >/dev/null 2>&1
      git switch -q "$work"
      valid_down $((take - 1)) || degraded "$mode"
      take=$pick
    else
      status "$k" "$pr" "$mode" "$first" "$last" "$take" "$n" ok ok stopped "$rc"
      say "STOP: pipeline rc=$rc on #$pr (branch $br)"; exit "$rc"
    fi
  done
  if [ "$merged" -ne 1 ]; then
    say "UNSPLITTABLE: the smallest slice that passes CI is refused by the review; split the commits so each tip passes staticcheck"
    status - - "$mode" "$(short "${commits[0]}")" - 0 "$n" - ok unsplittable 14
    exit 14
  fi
done
[ "$OLD" != "-" ] && gh pr close "$OLD" --comment "Superseded: delivered as stacked slices (see the PRs titled '(slice N)')." >/dev/null 2>&1
exit 0
