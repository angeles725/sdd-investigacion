#!/usr/bin/env bash
# kit-pr-pipeline.test.sh — kit issue #2212: maint/kit-pr-pipeline.sh, kit-gate.sh, kit-wait-merge.sh.
#
# The pipeline (restack -> push -> RDD -> flock'd full gate -> CI wait -> merge-gate --merge) is driven end to end
# against PATH shims for git / gh / gentle-ai / flock (fixtures/kit-pr-pipeline/shim.sh), which record each call in
# one ordered log and answer from fixtures. The real kit-rdd-start.sh / kit-rdd-drive.sh run against the gentle-ai
# shim, so the whole chain is exercised. Nothing here reaches the network, a real repository or gentle-ai.
# Typed exit states are asserted by exit code AND by the `kit-pr-pipeline: <state>` line (table in the SUT header).
#
# Usage: kit-pr-pipeline.test.sh [--prove-teeth]     Exit: 0 all held · 1 regression · 2 harness error
#        kit-pr-pipeline.test.sh --scenario NAME STAGEDIR  (internal: one case against the tools staged in STAGEDIR)
#        kit-pr-pipeline.test.sh --e2e none|mixed RUN_ALL  (internal: the real gate over RUN_ALL in a tiny kit repo)
set -uo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"  # LINT-CD-PHYSICAL-OK: test driver locating its SUT; run from the kit checkout by path
SELF="$HERE/kit-pr-pipeline.test.sh"
TB="$(cd "$HERE/.." && pwd)"  # LINT-CD-PHYSICAL-OK: as above
MAINT="$TB/maint"
FIX="$HERE/fixtures/kit-pr-pipeline"
# shellcheck source=fixtures/kit-pr-pipeline/harness.sh
. "$FIX/harness.sh" || exit 2
# shellcheck source=lib/mutant.sh
. "$HERE/lib/mutant.sh" || exit 2
mutant_bootstrap mutant_sed mutant_tooth || exit 2
# shellcheck source=lib/stage-run-all.sh
. "$HERE/lib/stage-run-all.sh" || exit 2
for f in kit-pr-pipeline.sh kit-gate.sh kit-wait-merge.sh kit-rdd-start.sh kit-rdd-drive.sh; do
  [ -f "$MAINT/$f" ] || { echo "FATAL: SUT not found: $MAINT/$f" >&2; exit 2; }
done
TMP="$(mktemp -d)" || exit 2
trap 'rm -rf "$TMP"' EXIT

# kit-rdd-start.sh / kit-rdd-drive.sh are compatibility shims over the Go binary (kit issue #2394): $RSDD_BIN
# wins, otherwise one binary is built into the suite temp dir (never into the tree) and exported so the
# scenario children reuse it. $TMP/lib lets the shims of a staged copy of maint/ (the teeth) find
# ../lib/rsdd-exec.sh.
if [ -z "${RSDD_BIN:-}" ] || [ ! -x "${RSDD_BIN:-}" ]; then
  if ! command -v go >/dev/null 2>&1; then
    why="go not in PATH"
    [ -z "${RSDD_BIN:-}" ] || why="RSDD_BIN is not an executable file ($RSDD_BIN) and go is not in PATH"
    if [ "${RSDD_REQUIRE_GO:-}" = "1" ]; then
      echo "  FAIL  rsdd-unavailable: $why (RSDD_REQUIRE_GO=1)"; echo "== 0 passed · 1 failed =="; exit 1
    fi
    echo "SKIP rsdd-unavailable: $why (tool-missing; set RSDD_REQUIRE_GO=1 to fail instead)"
    echo "== 0 passed · 0 failed =="; exit 0
  fi
  RSDD_BIN="$TMP/rsdd"
  ( cd "$TB/../rsdd" && CGO_ENABLED=0 GOTOOLCHAIN=local GOFLAGS='' GOWORK=off go build -o "$RSDD_BIN" ./cmd/rsdd ) >"$TMP/build.log" 2>&1 \
    || { echo "FATAL: cannot build rsdd" >&2; tail -n 20 "$TMP/build.log" >&2; exit 2; }
fi
export RSDD_BIN
[ "${1:-}" != "--guard-only" ] || { echo "guard-only: rsdd reachable"; exit 0; }
ln -s "$TB/lib" "$TMP/lib"
pass=0; fail=0
ok() { printf '  PASS  %s\n' "$1"; pass=$((pass+1)); }
no() { printf '  FAIL  %s\n' "$1"; fail=$((fail+1)); }
OUT=''; RC=0; CALLS=''
STAGE="$MAINT"

happy_rules() { # defaults, appended AFTER a case's own rules (the first matching rule wins)
  kh_rule git '*fetch*' 0
  kh_rule git '*merge-base --is-ancestor*' 1
  kh_rule git '*merge -q --no-edit*' 0
  kh_rule git '*push*' 0
  kh_rule git '*status --porcelain*' 0
  kh_rule git '*ls-files -u*' 0
  kh_rule git '*merge --abort*' 0
  kh_rule git '*rev-parse --short HEAD' 0 head.txt
  kh_rule gentle-ai 'review assess*' 0 assess-due.json
  kh_rule gentle-ai 'review status --cwd /x --contract*' 0 status-start.json
  kh_rule gentle-ai 'review start --cwd /x --contract*' 0 consent.json
  kh_rule gentle-ai 'review start --cwd /x --consent granted*' 0 start-granted.json
  kh_rule gentle-ai 'review status --cwd /x --lineage*' 0 status-collect.json
  kh_rule gentle-ai 'review capture-result --lens risk' 0 capture-pending.json - barrier=cap:2
  kh_rule gentle-ai 'review capture-result --lens resilience' 0 capture-final-approved.json - barrier=cap:2
  kh_rule gentle-ai 'review acknowledge-approved*' 0 ack.json
  kh_rule flock '*' 0
  kh_rule gh 'pr checks*' 0 pr-checks-pass.txt
  kh_rule gh 'pr view*' 0 pr-state-merged.txt
  kh_rule merge-gate.sh '*' 0 merge-gate-merged.txt
}
GATE_OK='echo GATE-RAN >> "$SHIM_STATE/calls.log"'
# run-all.sh --impacted's typed "the diff reaches no suite of the tier" (kit issue #2918): this line, last, and exit 3.
NONE_LINE='Impacted: NONE — the diff reaches no suite of --tier core (base origin/main, merge-base abc1234): go-test-only — every changed path (1) is a Go test-only path; selected outside the tier: none; 0 suites ran: nothing passed and nothing failed'

# run_pipeline NAME [pipeline args...] — builds the case, runs STAGE/kit-pr-pipeline.sh <wt> 7 feat/x
run_pipeline() {
  local name="$1"; shift
  kh_init "$TMP" || return 2
  ln -s "$FIX/shim.sh" "$KH_CASE/merge-gate.sh"
  ln -s "$KH_WT" "$KH_CASE/wtlink"   # @LINK@ in an argument: a symlink INTO the worktree
  mkdir -p "$KH_WT/research-sdd/toolbelt/tests"
  printf '#!/usr/bin/env bash\necho "RUNALL $*" >> "$SHIM_STATE/calls.log"\n' > "$KH_WT/research-sdd/toolbelt/tests/run-all.sh"
  case "$name" in
    happy|dry|nogate|sizecheck-ok|sizefail|usage-state-in-repo|usage-state-link|serial|defaultgate) ;;
    conflict) kh_rule git '*merge -q --no-edit*' 1; kh_rule git '*ls-files -u*' 0 unmerged.txt ;;
    mergeerr) kh_rule git '*merge -q --no-edit*' 1 ;;
    badbase) kh_rule git '*merge-base --is-ancestor*' 128 ;;
    dirty) kh_rule git '*status --porcelain*' 0 dirty.txt ;;
    driveconsent) kh_rule gentle-ai 'review status --cwd /x --lineage*' 0 consent.json ;;
    fetchfail) kh_rule git '*fetch*' 1 ;;
    pushfail) kh_rule git '*push*' 1 ;;
    pushblip) kh_rule git '*push*' 1 - 1 ;;
    consent-none) ;;
    notdue) kh_rule gentle-ai 'review assess*' 0 assess-notdue.json ;;
    rdd-stop) kh_rule gentle-ai 'review status --cwd /x --lineage*' 0 status-stop-budget.json ;;
    rdd-correction) kh_rule gentle-ai 'review status --cwd /x --lineage*' 0 status-correction.json ;;
    rdd-err) kh_rule gentle-ai 'review assess*' 0 head.txt ;;
    rdd-toolarge) kh_rule gentle-ai 'review start --cwd /x --consent granted*' 1 start-failure-budget.json ;;
    gatefail|gatenone|gate3|gate3late|gateempty|gatedegraded) ;;
    cifail) kh_rule gh 'pr checks*' 1 pr-checks-fail.txt ;;
    degraded-then-ok) kh_rule merge-gate.sh '*' 3 merge-gate-degraded.txt 1; kh_rule gh 'pr view*' 0 pr-state-open.txt 1 ;;
    degraded-forever) kh_rule merge-gate.sh '*' 3 merge-gate-degraded.txt; kh_rule gh 'pr view*' 0 pr-state-open.txt ;;
    review-due) kh_rule merge-gate.sh '*' 1 merge-gate-review-due.txt; kh_rule gh 'pr view*' 0 pr-state-open.txt ;;
    nogh) kh_drop gh ;;
    noflock) kh_drop flock ;;
  esac
  happy_rules
  local -a extra=("$@")
  [ "$name" = usage-state-link ] && extra=(--state-dir @LINK@/state "${extra[@]}")
  extra=("${extra[@]//@WT@/"$KH_WT"}")   # a literal @WT@ in an argument stands for this case's worktree
  extra=("${extra[@]//@LINK@/"$KH_CASE/wtlink"}")
  case "$name" in
    happy|nogate|sizecheck-ok|sizefail|fetchfail|mergeerr|badbase|dirty|driveconsent|pushfail|pushblip|conflict|cifail|degraded-then-ok|degraded-forever|review-due|rdd-stop|rdd-correction|notdue|rdd-err|rdd-toolarge|nogh|noflock)
      extra=(--consent granted --gate-cmd "$GATE_OK" "${extra[@]}") ;;
    consent-none|dry) extra=(--gate-cmd "$GATE_OK" "${extra[@]}") ;;
    defaultgate) extra=(--consent granted "${extra[@]}") ;;
    serial) extra=(--consent granted --serial "${extra[@]}") ;;
    gatefail) extra=(--consent granted --gate-cmd 'echo GATE-BAD; exit 1' "${extra[@]}") ;;
    gatenone) extra=(--consent granted --gate-cmd "$GATE_OK; echo \"$NONE_LINE\" >&2; exit 3" "${extra[@]}") ;;
    gate3) extra=(--consent granted --gate-cmd 'echo "degraded: rsdd-unavailable - lib/rsdd-exec.sh missing" >&2; exit 3' "${extra[@]}") ;;
    gate3late) extra=(--consent granted --gate-cmd "echo \"$NONE_LINE\" >&2; echo 'DEGRADED: something after it' >&2; exit 3" "${extra[@]}") ;;
    gateempty) extra=(--consent granted --gate-cmd 'echo "Impacted: EMPTY — suite-impact selected 1 suite(s) but none is inside --tier core; nothing ran, so this is not a pass" >&2; exit 1' "${extra[@]}") ;;
    gatedegraded) extra=(--consent granted --gate-cmd 'echo "Impacted: DEGRADED — suite-impact.sh exited 2; nothing ran" >&2; exit 2' "${extra[@]}") ;;
  esac
  case "$name" in dry) extra=(--consent granted --dry-run "${extra[@]}") ;; esac
  [ "$name" = sizefail ] && extra=(--size-check 'exit 1' "${extra[@]}")
  OUT="$(cd "$KH_WT" && PATH="$KH_BIN" HOME="$KH_CASE" XDG_STATE_HOME="$KH_CASE/xdg" KIT_RETRY_SLEEP=0 KIT_POLL_SLEEP=0 \
         KIT_MERGE_SLEEP=0 KIT_MERGE_GATE="$KH_CASE/merge-gate.sh" bash "$STAGE/kit-pr-pipeline.sh" "${extra[@]}" "$KH_WT" 7 feat/x 2>&1)"
  RC=$?
  CALLS="$(kh_calls)"
}
nth() { grep -nE -- "$1" <<<"$CALLS" | head -1 | cut -d: -f1; }   # first line number of a call, empty when absent
count() { grep -cE -- "$1" <<<"$CALLS"; }

# e2e_gate none|mixed RUN_ALL — the real kit-gate.sh runs RUN_ALL (a copy of tests/run-all.sh) with the real
# suite-impact.sh as its gate command, `run-all.sh --impacted HEAD`, in a tiny kit-shaped git repo: suite a reaches
# alpha.sh, suite c is the always-run suite, nobody reads the Go test path. `none` edits only the Go test path; `mixed`
# edits alpha.sh too. Sets OUT, RC and E2E_LOG (the gate log). Real git: nothing here goes through the PATH shims.
e2e_git() { GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@t GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@t git -c init.defaultBranch=main "$@"; }
e2e_gate() {
  local kind="$1" ra="$2" k r t s
  k="$(mktemp -d "$TMP/e2e.XXXXXX")" || return 2
  r="$k/kit"; t="$r/research-sdd/toolbelt/tests"
  mkdir -p "$t" "$r/research-sdd/install/tests" "$r/research-sdd/rsdd/internal/x" || return 2
  rsdd_stage_run_all "$t" "$ra" && cp "$HERE/suite-impact.sh" "$t/" || return 2
  printf '#!/usr/bin/env bash\necho alpha\n' > "$r/research-sdd/toolbelt/alpha.sh"
  for s in a c; do printf '#!/usr/bin/env bash\necho "== %s.test.sh =="\necho "== 1 passed · 0 failed =="\n' "$s" > "$t/$s.test.sh"; done
  printf 'SUT="$TB/alpha.sh"\n' >> "$t/a.test.sh"
  printf '# fixture: no extras\n' > "$t/suite-tiers.txt"; printf 'c fixture always-run suite\n' > "$t/impact-always.txt"
  printf '# fixture: no blind-spot suites\n' > "$t/impact-blindspot.txt"; printf '# fixture: no suite reads a Go test path\n' > "$t/impact-gotest.txt"
  printf 'package x\n' > "$r/research-sdd/rsdd/internal/x/x_test.go"
  e2e_git -C "$r" init -q && e2e_git -C "$r" add -A && e2e_git -C "$r" commit -q -m base || return 2
  printf '// edit\n' >> "$r/research-sdd/rsdd/internal/x/x_test.go"
  [ "$kind" != mixed ] || printf '# edit\n' >> "$r/research-sdd/toolbelt/alpha.sh"
  OUT="$(bash "$MAINT/kit-gate.sh" --state-dir "$k/st" --cmd 'bash research-sdd/toolbelt/tests/run-all.sh --impacted HEAD' "$r" lbl 2>&1)"; RC=$?
  E2E_LOG="$(cat "$k/st/gate-lbl.log" 2>/dev/null)"
}
if [ "${1:-}" = "--e2e" ]; then
  e2e_gate "${2:?none|mixed}" "${3:?run-all.sh path}" || { echo "FATAL: could not build the e2e kit" >&2; exit 2; }
  printf '%s\n--log--\n%s\n' "$OUT" "$E2E_LOG"
  exit "$RC"
fi

if [ "${1:-}" = "--scenario" ]; then
  STAGE="$(dirname "${3:?staged SUT path}")"
  run_pipeline "${2:?scenario}"
  printf '%s\n--calls--\n%s\n' "$OUT" "$CALLS"
  exit "$RC"
fi

echo "== kit-pr-pipeline.test.sh =="

# ---- happy path: the documented order, restack -> push -> RDD -> gate -> CI -> merge ----
run_pipeline happy
a=$(nth '^git fetch'); b=$(nth '^git merge -q --no-edit origin/main'); c=$(nth '^git push -q origin HEAD:feat/x')
d=$(nth '^gentle-ai review assess'); e=$(nth '^gentle-ai review start --cwd /x --consent granted'); f=$(nth '^gentle-ai review acknowledge-approved')
g=$(nth '^GATE-RAN'); h=$(nth '^gh pr checks 7'); i=$(nth '^merge-gate.sh --cwd .* --merge 7')
if [ "$RC" = 0 ] && [[ "$OUT" == *'kit-pr-pipeline: merged'* ]]; then ok "happy path ends merged, rc 0"
else no "happy rc=$RC out=[$OUT]"; fi
if [ -n "$a" ] && [ -n "$i" ] && [ "$a" -lt "$b" ] && [ "$b" -lt "$c" ] && [ "$c" -lt "$d" ] && [ "$d" -lt "$e" ] \
   && [ "$e" -lt "$f" ] && [ "$f" -lt "$g" ] && [ "$g" -lt "$h" ] && [ "$h" -lt "$i" ]; then
  ok "call order: fetch < restack < push < assess < granted START < acknowledge < gate < CI wait < merge-gate"
else no "call order wrong: [$a $b $c $d $e $f $g $h $i] calls=[$CALLS]"; fi
if grep -qE "^merge-gate.sh --cwd $KH_WT --base-ref origin/main --merge 7" <<<"$CALLS"; then ok "merge-gate is called with --cwd <worktree> --base-ref origin/main --merge <pr>"
else no "merge-gate args: calls=[$CALLS]"; fi
if [ -s "$KH_CASE/xdg/research-sdd/pipeline/rdd-7.json" ] && [ -e "$KH_CASE/xdg/research-sdd/pipeline/gate.lock" ]; then
  ok "state lives in \$XDG_STATE_HOME/research-sdd/pipeline (not in the repo)"
else no "state dir default: $(find "$KH_CASE" -name 'rdd-7.json' -o -name 'gate.lock' | tr '\n' ' ')"; fi

# ---- restack ----
run_pipeline conflict
if [ "$RC" = 11 ] && [[ "$OUT" == *'kit-pr-pipeline: restack-conflict'* ]] && grep -qxF 'git merge --abort' <<<"$CALLS" \
   && [ -z "$(nth '^git push')" ] && [ -z "$(nth '^gentle-ai')" ]; then
  ok "restack conflict -> rc 11, merge aborted, nothing pushed, no RDD"
else no "conflict rc=$RC out=[$OUT] calls=[$CALLS]"; fi

# ---- fetch / push + network blips ----
run_pipeline fetchfail
if [ "$RC" = 21 ] && [[ "$OUT" == *'kit-pr-pipeline: fetch-failed'* ]] && [ "$(count '^git fetch')" = 3 ] && [ -z "$(nth '^git push')" ]; then
  ok "fetch failing for good -> 3 bounded tries, rc 21 fetch-failed, nothing pushed"
else no "fetchfail rc=$RC fetches=$(count '^git fetch') out=[$OUT]"; fi
run_pipeline pushfail
if [ "$RC" = 12 ] && [[ "$OUT" == *'kit-pr-pipeline: push-failed'* ]] && [ "$(count '^git push')" = 3 ] && [ -z "$(nth '^gentle-ai')" ]; then
  ok "push failing for good -> 3 bounded tries, rc 12 push-failed, no RDD"
else no "pushfail rc=$RC pushes=$(count '^git push') out=[$OUT]"; fi
run_pipeline pushblip
if [ "$RC" = 0 ] && [ "$(count '^git push')" = 2 ]; then ok "a one-off push failure is retried and the pipeline proceeds"
else no "pushblip rc=$RC pushes=$(count '^git push') out=[$OUT]"; fi

# ---- RDD + consent ----
run_pipeline consent-none
if [ "$RC" = 15 ] && [[ "$OUT" == *'kit-pr-pipeline: consent-required'* ]] && [[ "$OUT" == *'consent-required'* ]] \
   && ! grep -q -- '--consent' <<<"$CALLS" && [ -z "$(nth '^GATE-RAN')" ] && [ -z "$(nth '^gh pr checks')" ]; then
  ok "no --consent granted -> rc 15 consent-required, no granted invocation, gate and CI never reached"
else no "consent-none rc=$RC out=[$OUT] calls=[$CALLS]"; fi
if [[ "$OUT" == *'gentle-ai review start --cwd /x --consent declined --target T1'* ]]; then ok "the consent envelope is relayed in full (declined choice visible)"
else no "envelope not relayed: out=[$OUT]"; fi

run_pipeline notdue
if [ "$RC" = 0 ] && [[ "$OUT" == *rdd-not-due* ]] && [ -z "$(nth '^gentle-ai review start')" ] && [ -n "$(nth '^GATE-RAN')" ]; then
  ok "rdd-not-due is informational: no review started, the pipeline continues to the gate and merges"
else no "notdue rc=$RC out=[$OUT]"; fi

run_pipeline rdd-stop
if [ "$RC" = 13 ] && [[ "$OUT" == *'kit-pr-pipeline: rdd-not-approved'* ]] && [[ "$OUT" == *'rdd-stop: lens_context_budget_exceeded'* ]] \
   && [ -z "$(nth '^GATE-RAN')" ]; then
  ok "a non-approval stop -> rc 13 rdd-not-approved, the reason code printed, gate not reached"
else no "rdd-stop rc=$RC out=[$OUT]"; fi
run_pipeline rdd-correction
if [ "$RC" = 13 ] && [[ "$OUT" == *'rdd-stop: non-capture-collect (review.capture-correction-plan)'* ]] && [[ "$OUT" != *correction_required* ]] \
   && [ -z "$(nth '^GATE-RAN')" ]; then
  ok "a correction-plan collect -> rc 13 non-capture-collect (nothing invented, no automatic recovery)"
else no "rdd-correction rc=$RC out=[$OUT]"; fi
run_pipeline rdd-err
if [ "$RC" = 14 ] && [[ "$OUT" == *'kit-pr-pipeline: rdd-start-error'* ]] && [ -z "$(nth '^GATE-RAN')" ]; then ok "RDD start failure -> rc 14 rdd-start-error"
else no "rdd-err rc=$RC out=[$OUT]"; fi
run_pipeline rdd-toolarge
if [ "$RC" = 26 ] && [[ "$OUT" == *'kit-pr-pipeline: rdd-too-large: #7: the native review refused the candidate for its size'* ]] \
   && [[ "$OUT" == *'kit-rdd-start: rdd-too-large: lens_context_budget_exceeded: '* ]] && [[ "$OUT" != *'kit-pr-pipeline: rdd-start-error'* ]] \
   && [ -z "$(nth '^gentle-ai review status --cwd /x --lineage')" ] && [ -z "$(nth '^GATE-RAN')" ]; then
  ok "a START refused for its size -> rc 26 rdd-too-large, the provider's code relayed, no drive, gate not reached (#2870)"
else no "rdd-toolarge rc=$RC out=[$OUT]"; fi

# ---- restack failures are told apart (conflict vs bad base ref vs dirty tree vs other merge error) ----
run_pipeline mergeerr
if [ "$RC" = 25 ] && [[ "$OUT" == *'kit-pr-pipeline: restack-error'* ]] && ! grep -qxF 'git merge --abort' <<<"$CALLS" && [ -z "$(nth '^git push')" ]; then
  ok "a merge that fails WITHOUT unmerged paths -> rc 25 restack-error (not reported as a conflict)"
else no "mergeerr rc=$RC out=[$OUT] calls=[$CALLS]"; fi
run_pipeline badbase
if [ "$RC" = 23 ] && [[ "$OUT" == *'kit-pr-pipeline: bad-base-ref'* ]] && [ -z "$(nth '^git merge -q')" ] && [ -z "$(nth '^git push')" ]; then
  ok "an unresolvable base ref (merge-base rc 128) -> rc 23 bad-base-ref, no merge attempted"
else no "badbase rc=$RC out=[$OUT] calls=[$CALLS]"; fi
run_pipeline dirty
if [ "$RC" = 24 ] && [[ "$OUT" == *'kit-pr-pipeline: dirty-tree'* ]] && [ -z "$(nth '^git fetch')" ] && [ -z "$(nth '^git push')" ]; then
  ok "uncommitted tracked changes -> rc 24 dirty-tree before any fetch, merge or push"
else no "dirty rc=$RC out=[$OUT] calls=[$CALLS]"; fi

# ---- gate + CI ----
run_pipeline gatefail
if [ "$RC" = 16 ] && [[ "$OUT" == *'kit-pr-pipeline: gate-failed'* ]] && [ -z "$(nth '^gh pr checks')" ] && [ -z "$(nth '^merge-gate.sh')" ]; then
  ok "a failing gate -> rc 16 gate-failed, stops before CI and merge"
else no "gatefail rc=$RC out=[$OUT]"; fi
# run-all's typed "the impacted selection reaches no toolbelt suite" is a pass of the local gate, said in one line
# (kit issue #2918); every other non-zero exit of the gate command, 3 included, still stops before CI.
run_pipeline gatenone
if [ "$RC" = 0 ] && [[ "$OUT" == *"kit-gate: impacted-none: gate rc=3 is run-all's typed answer, counted as a pass of the local toolbelt gate (0 suites ran): the diff reaches no suite of --tier core"* ]] \
   && [[ "$OUT" == *'kit-pr-pipeline: merged'* ]] && [ -n "$(nth '^GATE-RAN')" ] && [ "$(nth '^GATE-RAN')" -lt "$(nth '^gh pr checks 7')" ] && [ -n "$(nth '^merge-gate.sh')" ] \
   && grep -q '^gate verdict=impacted-none (rc 3 counted as a pass, 0 suites ran): the diff reaches no suite' "$KH_CASE/xdg/research-sdd/pipeline/gate-pr7.log"; then
  ok "a gate command answering Impacted: NONE (exit 3, the line last) passes the gate: one typed line, a verdict in the log, then CI and the merge"
else no "gatenone rc=$RC out=[$OUT] calls=[$CALLS]"; fi
for sc in gate3 gate3late gateempty gatedegraded; do
  run_pipeline "$sc"
  if [ "$RC" = 16 ] && [[ "$OUT" == *'kit-pr-pipeline: gate-failed'* ]] && [[ "$OUT" != *impacted-none* ]] && [ -z "$(nth '^gh pr checks')" ] && [ -z "$(nth '^merge-gate.sh')" ]; then
    case "$sc" in
      gate3) ok "a gate command exiting 3 without the Impacted: NONE line (a degraded tool) -> rc 16 gate-failed" ;;
      gate3late) ok "exit 3 with other output after the Impacted: NONE line -> rc 16 gate-failed (the line is not the command's answer)" ;;
      gateempty) ok "run-all's Impacted: EMPTY (exit 1) -> rc 16 gate-failed" ;;
      gatedegraded) ok "run-all's Impacted: DEGRADED (exit 2) -> rc 16 gate-failed" ;;
    esac
  else no "$sc rc=$RC out=[$OUT] calls=[$CALLS]"; fi
done
# ... and the words are the ones the real run-all.sh prints: the real runner and suite-impact.sh, as the gate command.
e2e_gate none "$HERE/run-all.sh"
if [ "$RC" = 0 ] && [[ "$OUT" == *"kit-gate: impacted-none: gate rc=3 is run-all's typed answer"*'go-test-only — every changed path (1) is a Go test-only path'* ]] \
   && grep -q '^gate verdict=impacted-none ' <<<"$E2E_LOG" && ! grep -qF '.test.sh ==' <<<"$E2E_LOG"; then
  ok "end to end: the real run-all.sh --impacted over a Go test-only diff is a passed gate (impacted-none), no suite ran"
else no "e2e none rc=$RC out=[$OUT] log=[$E2E_LOG]"; fi
e2e_gate mixed "$HERE/run-all.sh"
if [ "$RC" = 0 ] && [[ "$OUT" != *impacted-none* ]] && grep -qF '== a.test.sh ==' <<<"$E2E_LOG" && grep -qF '== c.test.sh ==' <<<"$E2E_LOG" \
   && grep -qx 'gate rc=0' <<<"$E2E_LOG" && ! grep -qF 'Impacted: NONE' <<<"$E2E_LOG"; then
  ok "end to end: a production edit next to the Go test path runs the selected suites and passes on their result, not as impacted-none"
else no "e2e mixed rc=$RC out=[$OUT] log=[$E2E_LOG]"; fi

run_pipeline cifail
if [ "$RC" = 17 ] && [[ "$OUT" == *'kit-pr-pipeline: ci-failed'* ]] && [ -z "$(nth '^merge-gate.sh')" ]; then ok "a failed CI check -> rc 17 ci-failed, merge-gate never called"
else no "cifail rc=$RC out=[$OUT]"; fi

# ---- merge ----
run_pipeline degraded-then-ok
if [ "$RC" = 0 ] && [ "$(count '^merge-gate.sh')" = 2 ]; then ok "merge-gate degraded once is retried, then the PR merges"
else no "degraded-then-ok rc=$RC mg=$(count '^merge-gate.sh') out=[$OUT]"; fi
run_pipeline degraded-forever
if [ "$RC" = 18 ] && [[ "$OUT" == *'kit-pr-pipeline: merge-degraded'* ]] && [ "$(count '^merge-gate.sh')" = 3 ]; then ok "merge-gate degraded every time -> 3 tries then rc 18 merge-degraded"
else no "degraded-forever rc=$RC mg=$(count '^merge-gate.sh') out=[$OUT]"; fi
run_pipeline review-due
if [ "$RC" = 19 ] && [[ "$OUT" == *'kit-pr-pipeline: not-merged'* ]] && [ "$(count '^merge-gate.sh')" = 1 ]; then ok "a merge-gate refusal that retrying cannot fix -> rc 19 not-merged after one try"
else no "review-due rc=$RC mg=$(count '^merge-gate.sh') out=[$OUT]"; fi

run_pipeline driveconsent
if [ "$RC" = 15 ] && [[ "$OUT" == *'gentle-ai review start --cwd /x --consent declined --target T1'* ]] && [[ "$OUT" == *'native review runs'* ]] \
   && [[ "$OUT" == *'Review this candidate?'* ]]; then
  ok "a consent envelope met by the driver is relayed in FULL (no truncation), rc 15"
else no "driveconsent rc=$RC out=[$OUT]"; fi

run_pipeline defaultgate
if [ "$RC" = 0 ] && grep -qxF 'RUNALL -j 4 --prove-teeth' <<<"$CALLS"; then ok "the default gate is run-all.sh -j 4 --prove-teeth"
else no "default gate: rc=$RC calls=[$CALLS]"; fi
run_pipeline serial
if [ "$RC" = 0 ] && grep -qxF 'RUNALL --prove-teeth' <<<"$CALLS"; then ok "--serial runs the CLAUDE.md section 5 reference gate: run-all.sh --prove-teeth (no -j)"
else no "serial gate: rc=$RC calls=[$CALLS]"; fi

# ---- degraded / dry-run / hooks / usage ----
run_pipeline nogh
if [ "$RC" = 3 ] && [[ "$OUT" == *'degraded: missing runtime dependency: gh'* ]] && [ -z "$CALLS" ]; then ok "missing gh -> rc 3 degraded, probed at startup before any call"
else no "nogh rc=$RC out=[$OUT] calls=[$CALLS]"; fi
run_pipeline noflock
if [ "$RC" = 3 ] && [[ "$OUT" == *'degraded: missing runtime dependency: flock'* ]]; then ok "missing flock -> rc 3 degraded"
else no "noflock rc=$RC out=[$OUT]"; fi

run_pipeline dry --dry-run
if [ "$RC" = 0 ] && [ -z "$CALLS" ] && [[ "$OUT" == *'plan:'* ]] && [ ! -e "$KH_CASE/xdg" ]; then ok "--dry-run prints the plan and mutates nothing (no git/gh/gentle-ai call, no state dir)"
else no "dry rc=$RC calls=[$CALLS] out=[$OUT]"; fi
plan_steps="$(grep -c '^kit-pr-pipeline: plan:' <<<"$OUT")"
if [ "$plan_steps" -ge 6 ]; then ok "the dry-run plan lists restack, push, RDD, gate, CI and merge"; else no "plan steps=$plan_steps out=[$OUT]"; fi

run_pipeline nogate --no-gate
if [ "$RC" = 0 ] && [ -z "$(nth '^GATE-RAN')" ] && [ -n "$(nth '^gh pr checks')" ]; then ok "--no-gate skips the gate (no flock, no gate command) and goes on to CI"
else no "nogate rc=$RC calls=[$CALLS]"; fi

run_pipeline sizecheck-ok --size-check 'echo SIZE-RAN >> "$SHIM_STATE/calls.log"'
if [ "$RC" = 0 ] && [ -n "$(nth '^SIZE-RAN')" ] && [ "$(nth '^SIZE-RAN')" -lt "$(nth '^gentle-ai review assess')" ]; then ok "--size-check runs before RDD"
else no "size-check order: rc=$RC calls=[$CALLS]"; fi
run_pipeline sizecheck-ok --size-check 'exit 1'
if [ "$RC" = 20 ] && [[ "$OUT" == *'kit-pr-pipeline: size-check-failed'* ]] && [ -z "$(nth '^gentle-ai')" ]; then ok "a failing --size-check -> rc 20, stops before RDD"
else no "size-check fail rc=$RC out=[$OUT]"; fi
run_pipeline happy
if [ -z "$(nth '^SIZE-RAN')" ] && [ "$RC" = 0 ]; then ok "without --size-check the hook point is a no-op"; else no "size hook not a no-op"; fi

run_pipeline usage-state-in-repo --state-dir @WT@/state
if [ "$RC" = 2 ] && [ -z "$CALLS" ]; then ok "a --state-dir inside the worktree is refused (rc 2): state never lives in the repo"
else no "state-in-repo rc=$RC out=[$OUT]"; fi
run_pipeline usage-state-link --state-dir @LINK@/state
if [ "$RC" = 2 ] && [ -z "$CALLS" ]; then ok "a --state-dir reached through a SYMLINK into the worktree is refused too (physical comparison)"
else no "state via symlink rc=$RC out=[$OUT]"; fi
OUT="$(cd "$KH_WT" && PATH="$KH_BIN" bash "$MAINT/kit-pr-pipeline.sh" 2>&1)"; RC=$?
if [ "$RC" = 2 ]; then ok "missing arguments -> rc 2 usage"; else no "usage rc=$RC"; fi

# ---- kit-gate.sh on its own ----
kh_init "$TMP"; kh_rule flock '*' 0; kh_rule git '*rev-parse --short HEAD' 0 head.txt
OUT="$(cd "$KH_WT" && PATH="$KH_BIN" bash "$MAINT/kit-gate.sh" --state-dir "$KH_CASE/st" --cmd 'echo GATE-RAN >> "$SHIM_STATE/calls.log"; echo "AGGREGATE RESULT: 3 passed"; exit 7' "$KH_WT" lbl 2>&1)"; RC=$?
CALLS="$(kh_calls)"
if [ "$RC" = 16 ] && [[ "$OUT" == *'AGGREGATE RESULT'* ]]; then ok "kit-gate: any failing gate exits 16 (never the gate's own rc, which could collide with 2/3) and prints the summary"; else no "kit-gate rc=$RC out=[$OUT]"; fi
if [ "$(nth '^GATE-RAN')" -ge 1 ] && grep -q 'gate rc=7' "$KH_CASE/st/gate-lbl.log" && grep -q '^head abc1234' "$KH_CASE/st/gate-lbl.log"; then
  ok "kit-gate: the gate runs; its log holds the head and 'gate rc=7'"
else no "kit-gate log/order: calls=[$CALLS] log=[$(cat "$KH_CASE/st/gate-lbl.log" 2>/dev/null)]"; fi
kh_init "$TMP"; kh_rule flock '*' 0; kh_rule git '*rev-parse --short HEAD' 0 head.txt
mkdir -p "$KH_WT/research-sdd/toolbelt/tests"
printf '#!/usr/bin/env bash\necho "RUNALL $*" >> "$SHIM_STATE/calls.log"\n' > "$KH_WT/research-sdd/toolbelt/tests/run-all.sh"
OUT="$(cd "$KH_WT" && PATH="$KH_BIN" bash "$MAINT/kit-gate.sh" --state-dir "$KH_CASE/st" --serial "$KH_WT" lbl 2>&1)"; RC=$?
CALLS="$(kh_calls)"
if [ "$RC" = 0 ] && grep -qxF 'RUNALL --prove-teeth' <<<"$CALLS"; then ok "kit-gate --serial runs run-all.sh --prove-teeth (the section 5 reference)"; else no "kit-gate --serial rc=$RC calls=[$CALLS]"; fi
OUT="$(cd "$KH_WT" && PATH="$KH_BIN" bash "$MAINT/kit-gate.sh" --state-dir "$KH_CASE/st" --serial --cmd true "$KH_WT" lbl 2>&1)"; RC=$?
if [ "$RC" = 2 ]; then ok "kit-gate: --serial together with --cmd is a usage error (rc 2)"; else no "serial+cmd rc=$RC"; fi
mkdir -p "$KH_WT/sub"; ln -s "$KH_WT/sub" "$KH_CASE/lnk"
OUT="$(cd "$KH_WT" && PATH="$KH_BIN" bash "$MAINT/kit-gate.sh" --state-dir "$KH_CASE/lnk/state" --cmd true "$KH_WT" lbl 2>&1)"; RC=$?
if [ "$RC" = 2 ] && [ ! -e "$KH_WT/sub/state" ]; then ok "kit-gate: a --state-dir reaching into the worktree through a symlink is refused (rc 2), nothing created"
else no "kit-gate state in repo rc=$RC out=[$OUT]"; fi
kh_init "$TMP"; kh_drop flock
OUT="$(cd "$KH_WT" && PATH="$KH_BIN" bash "$MAINT/kit-gate.sh" --state-dir "$KH_CASE/st" --cmd true "$KH_WT" lbl 2>&1)"; RC=$?
if [ "$RC" = 3 ] && [[ "$OUT" == *'degraded: missing runtime dependency: flock'* ]]; then ok "kit-gate without flock -> rc 3 degraded"; else no "kit-gate noflock rc=$RC out=[$OUT]"; fi

# ---- kit-gate.sh: a wait for gate.lock names who holds it (kit issue #2869) ----
# The holder is a real flock(1) on the lock held by a sleeping stub (recorded pid, killed by that pid), with an owner record
# next to the lock; start 0 in the record means "no start time", so only liveness is checked.
REALFLOCK="$(PATH=/usr/bin:/bin command -v flock || true)"
if [ -z "$REALFLOCK" ]; then echo "  SKIP  kit-gate lock-holder cases: no flock(1) on the minimal PATH"
else
  kh_init "$TMP"; kh_rule flock '*' 0; kh_rule git '*rev-parse --short HEAD' 0 head.txt
  mkdir -p "$KH_CASE/st"
  ( exec 9>"$KH_CASE/st/gate.lock"; "$REALFLOCK" -x 9; exec sleep 60 ) &
  HOLDER=$!
  for _ in $(seq 1 100); do "$REALFLOCK" -n -x "$KH_CASE/st/gate.lock" true 2>/dev/null || break; sleep 0.05; done
  printf '{"pid":%d,"start":0,"label":"holder","cmd":"stub run-all","since":%d}\n' "$HOLDER" "$(date +%s)" > "$KH_CASE/st/gate.lock.owner"
  OUT="$(cd "$KH_WT" && PATH="$KH_BIN" bash "$MAINT/kit-gate.sh" --state-dir "$KH_CASE/st" --lock-timeout 1 --cmd 'echo GATE-RAN >> "$SHIM_STATE/calls.log"' "$KH_WT" lbl 2>&1)"; RC=$?
  if [ "$RC" = 22 ] && [[ "$OUT" == *"kit-gate: waiting for $KH_CASE/st/gate.lock (waited 0s of 1s): held by pid $HOLDER, label holder, age "*", command: stub run-all"* ]] \
     && [[ "$OUT" == *"kit-gate: gate-lock-timeout: could not take $KH_CASE/st/gate.lock within 1s: held by pid $HOLDER, label holder, age "* ]] && [ -z "$(kh_calls | grep '^GATE-RAN')" ]; then
    ok "kit-gate: a wait for a held gate.lock names the holder (pid, label, age, command) and gate-lock-timeout (22) names it too; the gate does not run"
  else no "kit-gate lock holder rc=$RC out=[$OUT]"; fi
  kill "$HOLDER" 2>/dev/null; wait "$HOLDER" 2>/dev/null
  OUT="$(cd "$KH_WT" && PATH="$KH_BIN" bash "$MAINT/kit-gate.sh" --state-dir "$KH_CASE/st" --cmd true "$KH_WT" lbl 2>&1)"; RC=$?
  if [ "$RC" = 0 ] && [ ! -e "$KH_CASE/st/gate.lock.owner" ] && [[ "$OUT" != *waiting* ]]; then
    ok "kit-gate: a free lock says nothing while waiting, takes it over a stale record, and removes the owner record on release"
  else no "kit-gate stale record rc=$RC owner=[$(cat "$KH_CASE/st/gate.lock.owner" 2>/dev/null)] out=[$OUT]"; fi
fi

# ---- kit-wait-merge.sh on its own ----
kh_init "$TMP"; ln -s "$FIX/shim.sh" "$KH_CASE/merge-gate.sh"
kh_rule gh 'pr checks*' 8 pr-checks-pending.txt 2; kh_rule gh 'pr checks*' 0 pr-checks-pass.txt
kh_rule gh 'pr view*' 1 - 1; kh_rule gh 'pr view*' 0 pr-state-merged.txt; kh_rule merge-gate.sh '*' 0 merge-gate-merged.txt
OUT="$(cd "$KH_WT" && PATH="$KH_BIN" KIT_RETRY_SLEEP=0 KIT_POLL_SLEEP=0 KIT_MERGE_SLEEP=0 KIT_MERGE_GATE="$KH_CASE/merge-gate.sh" \
       bash "$MAINT/kit-wait-merge.sh" "$KH_WT" 7 2>&1)"; RC=$?
CALLS="$(kh_calls)"
if [ "$RC" = 0 ] && [ "$(count '^gh pr checks 7')" = 3 ] && [ "$(count '^gh pr view')" = 2 ]; then ok "kit-wait-merge polls pending checks, retries a gh blip on pr view, then merges"
else no "wait-merge rc=$RC checks=$(count '^gh pr checks 7') view=$(count '^gh pr view') out=[$OUT]"; fi

# The rsdd guard must never read green when rsdd is unreachable: with no usable $RSDD_BIN and no go, the suite
# prints a typed `SKIP <reason>` and ran nothing, or FAILs (rc 1) under RSDD_REQUIRE_GO=1.
if PATH=/usr/bin:/bin command -v go >/dev/null 2>&1; then echo "  SKIP  rsdd guard cases: go is on the minimal PATH"
else
  G="$(env -i PATH=/usr/bin:/bin HOME="$TMP" TMPDIR="$TMP" RSDD_BIN="$TMP/no-such-rsdd" bash "$SELF" --guard-only 2>&1)"; GRC=$?
  if [ "$GRC" = 0 ] && [[ "$G" == 'SKIP rsdd-unavailable: '*'RSDD_BIN is not an executable file'* ]] && [[ "$G" == *'== 0 passed · 0 failed =='* ]]; then
    ok "no usable RSDD_BIN and no go -> typed 'SKIP <reason>' naming RSDD_BIN, nothing run"
  else no "unusable RSDD_BIN guard: rc=$GRC out=[$G]"; fi
  G="$(env -i PATH=/usr/bin:/bin HOME="$TMP" TMPDIR="$TMP" RSDD_BIN="$TMP/no-such-rsdd" RSDD_REQUIRE_GO=1 bash "$SELF" --guard-only 2>&1)"; GRC=$?
  if [ "$GRC" = 1 ] && [[ "$G" == *'  FAIL  rsdd-unavailable: '* ]] && [[ "$G" == *'== 0 passed · 1 failed =='* ]]; then
    ok "RSDD_REQUIRE_GO=1 with no usable rsdd -> FAIL (rc 1), not green"
  else no "RSDD_REQUIRE_GO guard: rc=$GRC out=[$G]"; fi
fi


if [ "${1:-}" != "--prove-teeth" ]; then
  echo "== $pass passed · $fail failed =="
  [ "$fail" -eq 0 ] && exit 0 || exit 1
fi
[ "$fail" -eq 0 ] || { echo "== $pass passed · $fail failed (teeth skipped) =="; exit 1; }

echo "-- teeth: kit-pr-pipeline shim mutation controls --"
# The behaviour's mutation controls live in the Go tests (internal/maint/{prpipeline,gate,waitmerge}, internal/core/kit*,
# `make teeth`); the SUTs here are shims, so the controls below mutate the shim itself. A mutant of the pipeline shim
# must still find ../lib/rsdd-exec.sh: it lives in a throwaway kit skeleton next to $TMP/lib.
n=0
tooth() { # LABEL SED_EXPR GOOD_RC BAD_RC SCENARIO [tooth opts...]
  local label="$1" expr="$2" g="$3" b="$4" sc="$5"; shift 5
  local st="$TMP/stage.$((n += 1))"
  mkdir -p "$st" && cp "$MAINT"/* "$st"/ && rm -f "$st/kit-pr-pipeline.sh"
  if ! mutant_sed "$MAINT/kit-pr-pipeline.sh" "$st/kit-pr-pipeline.sh" "$expr"; then no "tooth $label: mutant refused"; return; fi
  chmod +x "$st"/*.sh
  if mutant_tooth "tooth $label" "$g" "$b" "$st/kit-pr-pipeline.sh" --orig "$MAINT/kit-pr-pipeline.sh" "$@" -- bash "$SELF" --scenario "$sc" @SUT@; then pass=$((pass+1)); else fail=$((fail+1)); fi
}
tooth "shim dispatches to the sibling command" 's/^rsdd_exec maint pr-pipeline /rsdd_exec maint gate /' 0 2 happy --bad-lacks 'kit-pr-pipeline: merged'
tooth "shim drops the caller's arguments" 's/^rsdd_exec maint pr-pipeline "\$@"$/rsdd_exec maint pr-pipeline/' 0 2 happy --bad-lacks 'kit-pr-pipeline: merged'
# The gate reads run-all's Impacted: NONE by its exit code and its words (kit issue #2918). Each mutant changes what
# the real run-all.sh says or how it leaves; the real gate must then fail it (16) instead of passing it.
e2e_tooth() { # LABEL SED_EXPR
  local st="$TMP/stage.$((n += 1))"
  mkdir -p "$st"
  if ! mutant_sed "$HERE/run-all.sh" "$st/run-all.sh" "$2"; then no "tooth $1: mutant refused"; return; fi
  if mutant_tooth "tooth $1" 0 16 "$st/run-all.sh" --orig "$HERE/run-all.sh" --good-has 'kit-gate: impacted-none: gate rc=3' \
       --bad-has '^Impacted: NONE' --bad-lacks 'impacted-none' -- bash "$SELF" --e2e none @SUT@; then pass=$((pass+1)); else fail=$((fail+1)); fi
}
e2e_tooth "run-all's NONE line loses its closing words" 's/; 0 suites ran: nothing passed and nothing failed" >&2$/; 0 suites ran" >\&2/'
e2e_tooth "run-all leaves NONE with another exit code" '/SENTINEL-IMPACTED-NONE/,/^      fi$/s/^        exit 3$/        exit 4/'
e2e_tooth "run-all writes something after the NONE line" '/SENTINEL-IMPACTED-NONE/,/^      fi$/s/^        exit 3$/        echo "run-all.sh: one more line" >\&2; exit 3/'
echo "== $pass passed · $fail failed =="
[ "$fail" -eq 0 ] && exit 0 || exit 1
