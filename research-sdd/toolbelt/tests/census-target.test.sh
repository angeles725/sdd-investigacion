#!/usr/bin/env bash
# census-target.test.sh — shim contract of census-target.sh (kit issue #2270, originally BOOTSTRAP step a2, METHODOLOGY §6).
#
# census-target.sh is a compatibility shim over `rsdd corpus census` (Go). The tool is a pure information tool: it walks
# every file under a target, groups them by extension, stars the types that meet the audit threshold (>= N files or
# >= M MB) and, with --state, cross-checks the starred types against the state file's '## Gap-backlog' and
# '## Dismissed file types'. Every rule of it (the extension grammar, the thresholds, the sort order, the walk, the
# unreadable-subtree warning, the whole claim grammar of the cross-check, the three input states and the usage errors)
# is covered by the Go tests in research-sdd/rsdd/internal/corpus/census: recorded results of the frozen pre-port script
# (testdata/replay, ~300 cases, each byte for byte on stdout, stderr and exit code, in the C and the C.UTF-8 locale),
# a live differential against that script (seeded random trees and state files included), golden cases, unit tables for
# every guard and the divergence tests. This suite checks only what the shim itself owns: it forwards arguments, the
# exit code, stdout and stderr unchanged, degrades through rsdd-exec (typed, exit 2) when rsdd cannot run, and, when the
# runner hands it a built binary (RSDD_BIN), reaches the real command end to end through one case of each family.
# Mutation controls under --prove-teeth.
#
# The mutation controls of the retired bash suite mutated the awk, grep and bash text of the old script body (the
# threshold comparison, the .git exclusion, the claim grammar, the comment / fence / heading stripping) and the test
# file's own skip accounting; that body is gone. Their Go replacements are named in the SKIP lines below, and
# TestMutationControlsMapToCases (Go) holds the guard-by-guard table.
#
# Usage: census-target.test.sh [--prove-teeth]   Exit: 0 all held · 1 regression · 2 harness error.
set -uo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"  # LINT-CD-PHYSICAL-OK: test driver locating its SUT; tests run from the kit checkout (kit issue #1024 round 5)
TOOLBELT="$(cd "$HERE/.." && pwd -P)"
SUT="$TOOLBELT/census-target.sh"

pass=0; fail=0
ok() { printf '  PASS  %s\n' "$1"; pass=$((pass+1)); }
no() { printf '  FAIL  %s\n' "$1"; fail=$((fail+1)); }

echo "== census-target.test.sh (SUT: $(basename "$SUT")) =="

[ -f "$SUT" ] && [ -x "$SUT" ] && [ -f "$TOOLBELT/lib/rsdd-exec.sh" ] || { echo "FATAL: absent-input: shim or lib/rsdd-exec.sh" >&2; exit 2; }
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT

# A stand-in rsdd: prints one argument per line, says something on both streams and exits with a chosen code.
STUB="$TMP/rsdd-stub"
cat > "$STUB" <<'EOF'
#!/usr/bin/env bash
for a in "$@"; do printf 'ARG[%s]\n' "$a"; done
echo "stub-stderr" >&2
exit "${STUB_RC:-7}"
EOF
chmod +x "$STUB"

# shim_run SHIM ARGS... -> runs SHIM against the stub rsdd; sets SOUT SERR SRC
shim_run() { SOUT="$(RSDD_BIN="$STUB" STUB_RC="${STUB_RC:-7}" bash "$1" "${@:2}" 2>"$TMP/serr")"; SRC=$?; SERR="$(cat "$TMP/serr")"; }

check_forward() {
  local shim="$1" tag="$2" want
  shim_run "$shim" 'a b' ''
  want=$'ARG[corpus]\nARG[census]\nARG[a b]\nARG[]'
  if [ "$SOUT" = "$want" ]; then ok "$tag arguments reach rsdd verbatim after 'corpus census' (spaces and an empty argument kept)"
  else no "$tag arguments (out=[$SOUT])"; fi
  if [ "$SRC" -eq 7 ]; then ok "$tag exit code of rsdd is the shim's exit code"; else no "$tag exit code (rc=$SRC)"; fi
  if [ "$SERR" = "stub-stderr" ]; then ok "$tag stderr of rsdd passes through"; else no "$tag stderr (err=[$SERR])"; fi
}

check_degrade() {
  local shim="$1" tag="$2" out rc
  out="$(RSDD_BIN="$TMP/does-not-exist" bash "$shim" "$TMP" 2>&1)"; rc=$?
  if [ "$rc" -eq 2 ] && grep -qF 'degraded: rsdd-unavailable' <<< "$out" && ! grep -q 'File-type census' <<< "$out"; then
    ok "$tag rsdd cannot run -> typed 'degraded: rsdd-unavailable', exit 2, no report (never a clean 0)"
  else no "$tag degrade (rc=$rc out=[$out])"; fi
}

check_forward "$SUT" "1"
check_degrade "$SUT" "2"

# 3. A shim whose lib/rsdd-exec.sh is missing says so and exits 2.
mkdir -p "$TMP/nolib"; cp "$SUT" "$TMP/nolib/census-target.sh"
out="$(bash "$TMP/nolib/census-target.sh" "$TMP" 2>&1)"; rc=$?
if [ "$rc" -eq 2 ] && grep -qF 'degraded: rsdd-unavailable' <<< "$out" && grep -qF 'rsdd-exec.sh missing beside' <<< "$out"; then
  ok "3 library missing -> 'rsdd-exec.sh missing beside <shim>', exit 2"
else no "3 missing lib (rc=$rc out=[$out])"; fi

# 4. The shim is the template and nothing else: no find, awk, sort, grep or sed logic left behind.
code="$(grep -v '^[[:space:]]*#' "$SUT")"
if grep -qF 'rsdd_exec corpus census "$@"' "$SUT" && ! grep -qE 'awk |find |sort |grep |sed |mktemp|printf "  %-16s' <<< "$code"; then
  ok "4 shim body is 'rsdd_exec corpus census \"\$@\"' with no find / awk / sort / grep logic left"
else no "4 shim body"; fi

# 5. End to end through the real binary (the runner builds one and exports RSDD_BIN; without it the shim would build
# bin/rsdd inside the tree, which the kit-tree hermeticity check forbids). One case of each family; the rest is Go.
e2e_run() { E2E_OUT="$(env -i PATH="$PATH" HOME="$TMP" RSDD_BIN="$RSDD_BIN" timeout 20 bash "$1" "${@:2}" 2>"$TMP/e2e.err")"; E2E_RC=$?; E2E_ERR="$(cat "$TMP/e2e.err")"; }
mkfiles() { local d="$1" ext="$2" n="$3" i; mkdir -p "$d"; for ((i = 1; i <= n; i++)); do printf 'x\n' > "$d/f$i.$ext"; done; }
# has_row OUT TYPE FLAG -> the histogram row of TYPE carries FLAG ('*' or '')
starred() { grep -E "^  $2 +[0-9]+ +[0-9.]+  \*$" <<< "$1" > /dev/null; }
unstarred() { grep -E "^  $2 +[0-9]+ +[0-9.]+  $" <<< "$1" > /dev/null; }

if [ -n "${RSDD_BIN:-}" ] && [ -x "$RSDD_BIN" ]; then
  e2e_run "$SUT"
  [ "$E2E_RC" = 2 ] && grep -q '^usage: census-target.sh <target-path>' <<< "$E2E_ERR" && [ -z "$E2E_OUT" ] \
    && ok "5a no argument -> usage on stderr, exit 2" || no "5a no arg (rc=$E2E_RC err=[$E2E_ERR])"
  e2e_run "$SUT" "$TMP/does-not-exist"; r1=$E2E_RC
  e2e_run "$SUT" "$TMP" x; r2=$E2E_RC
  e2e_run "$SUT" "$TMP" --bogus; r3=$E2E_RC
  [ "$r1" = 2 ] && [ "$r2" = 2 ] && [ "$r3" = 2 ] && ok "5b absent target / extra argument / unknown flag -> exit 2" || no "5b rc: $r1 $r2 $r3"
  mkdir -p "$TMP/empty"; e2e_run "$SUT" "$TMP/empty"
  [ "$E2E_RC" = 0 ] && grep -q '^== File-type census: ' <<< "$E2E_OUT" && grep -q 'Audit cross-check: not run' <<< "$E2E_OUT" \
    && ok "5c empty directory -> exit 0, the report headers and the 'not run' cross-check line" || no "5c empty dir (rc=$E2E_RC)"

  mkfiles "$TMP/c5" pdf 5; mkfiles "$TMP/c4" pdf 4; mkfiles "$TMP/c3" docx 3
  e2e_run "$SUT" "$TMP/c5"; o5="$E2E_OUT"; e2e_run "$SUT" "$TMP/c4"; o4="$E2E_OUT"; e2e_run "$SUT" "$TMP/c3" --threshold-count 3; o3="$E2E_OUT"
  if starred "$o5" pdf && unstarred "$o4" pdf && starred "$o3" docx; then ok "5d thresholds: 5 files star (default), 4 do not, --threshold-count 3 stars 3"
  else no "5d thresholds [$o5|$o4|$o3]"; fi
  mkdir -p "$TMP/fold"; for i in 1 2 3; do printf 'x\n' > "$TMP/fold/d$i.PDF"; done; for i in 4 5; do printf 'x\n' > "$TMP/fold/d$i.pdf"; done
  e2e_run "$SUT" "$TMP/fold"
  [ "$(grep -cE '^  pdf ' <<< "$E2E_OUT")" = 1 ] && starred "$E2E_OUT" pdf && ok "5e extensions fold case: .PDF + .pdf are one starred row" || no "5e case fold [$E2E_OUT]"
  mkdir -p "$TMP/git/.git/objects"; printf 'x\n' > "$TMP/git/.git/objects/abc123"; printf 'x\n' > "$TMP/git/real.txt"
  e2e_run "$SUT" "$TMP/git"
  ! grep -qF '(no ext)' <<< "$E2E_OUT" && grep -qE '^  txt ' <<< "$E2E_OUT" && ok "5f .git/ is excluded: its object adds no (no ext) row" || no "5f .git [$E2E_OUT]"
  mkdir -p "$TMP/mb"; dd if=/dev/zero of="$TMP/mb/a.iso" bs=1048576 count=1 2>/dev/null; dd if=/dev/zero of="$TMP/mb/b.bin" bs=1048575 count=1 2>/dev/null
  e2e_run "$SUT" "$TMP/mb"
  starred "$E2E_OUT" iso && unstarred "$E2E_OUT" bin && ok "5g size arm: exactly 1 MB stars one file, 1 MB - 1 B does not" || no "5g size arm [$E2E_OUT]"
  mkdir -p "$TMP/sp/a folder with spaces"; dd if=/dev/zero of="$TMP/sp/a folder with spaces/big report.iso" bs=1048576 count=1 2>/dev/null
  e2e_run "$SUT" "$TMP/sp"
  grep -qE '^  iso +1 +1\.0  \*$' <<< "$E2E_OUT" && ok "5h a path with spaces: one iso file at 1.0 MB, starred" || no "5h spaces [$E2E_OUT]"
  e2e_run "$SUT" "$TMP/c5" --threshold-count; r1=$E2E_RC
  e2e_run "$SUT" "$TMP/c5" --threshold-mb 1.5; r2=$E2E_RC
  [ "$r1" = 2 ] && [ "$r2" = 2 ] && ok "5i a threshold flag with no value / a non-integer MB is a usage error, exit 2 (the script hung / starred everything)" || no "5i rc: $r1 $r2"

  # The audit cross-check, one state file per verdict. The target has three starred types of different counts.
  xt="$TMP/xt"; mkfiles "$xt" aaa 7; for i in 1 2 3 4 5 6; do printf 'x\n' > "$xt/g$i.bbb"; done; for i in 1 2 3 4 5; do printf 'x\n' > "$xt/h$i.ccc"; done
  mkst() { printf '# state\n\n## Gap-backlog\n\n%s\n\n## Iteration history\n\nnotes\n\n## Dismissed file types\n\n%s\n' "$2" "$3" > "$1"; }
  mkst "$TMP/ok.md" '| high | G1 Read the .aaa files | x |' $'- .bbb — dismissed\n- .ccc — dismissed'
  mkst "$TMP/hole.md" '| high | G1 .aaa and .ccc | x |' '- .zzz — dismissed'
  mkst "$TMP/inh.md" '| high | G1 x | x |' '- none — census inherited from parent corpus bootstrap'
  printf '# state\n\n## Coverage\n\nx\n' > "$TMP/nosec.md"
  e2e_run "$SUT" "$xt" --state "$TMP/ok.md"; o1="$E2E_OUT"; r1=$E2E_RC
  e2e_run "$SUT" "$xt" --state "$TMP/hole.md"; o2="$E2E_OUT"; r2=$E2E_RC
  [ "$r1" = 0 ] && [ "$r2" = 0 ] && grep -q 'Audit cross-check: OK — all 3 starred type(s)' <<< "$o1" \
    && grep -q 'Audit cross-check: WARNING: 1 of 3 starred type(s) named in neither Gap-backlog nor Dismissed file types: \.bbb$' <<< "$o2" \
    && ok "5j --state: all named -> OK; the uncovered MIDDLE type is named and the exit stays 0 (WARN-only)" || no "5j verdicts [$o1|$o2]"
  e2e_run "$SUT" "$xt" --state "$TMP/inh.md"; o1="$E2E_OUT"
  e2e_run "$SUT" "$xt" --state "$TMP/nosec.md"; o2="$E2E_OUT"
  e2e_run "$SUT" "$xt" --state "$TMP/absent.md"; o3="$E2E_OUT"
  e2e_run "$SUT" "$xt" --state "$TMP"; o4="$E2E_OUT"
  e2e_run "$SUT" "$TMP/c4" --state "$TMP/ok.md"; o5="$E2E_OUT"
  grep -q 'Audit cross-check: INHERITED' <<< "$o1" && grep -q 'Audit cross-check: DEGRADED — state has neither' <<< "$o2" \
    && grep -q 'DEGRADED — state file absent' <<< "$o3" && grep -q 'DEGRADED — state file not readable' <<< "$o4" && grep -q 'Audit cross-check: NO-STARRED' <<< "$o5" \
    && ok "5k --state: INHERITED, DEGRADED (no sections / absent / a directory) and NO-STARRED are distinct typed states" || no "5k typed states [$o1|$o2|$o3|$o4|$o5]"
  e2e_run "$SUT" "$xt" --state ""; r1=$E2E_RC; e2e_run "$SUT" "$xt" --state; r2=$E2E_RC
  [ "$r1" = 2 ] && [ "$r2" = 2 ] && ok "5l --state '' and --state without a value -> exit 2" || no "5l rc: $r1 $r2"
  out="$(env -i PATH="$PATH" HOME="$TMP" RSDD_BIN="$RSDD_BIN" "$SUT" "$TMP/c5" 2>/dev/null)"; r=$?
  [ "$r" = 0 ] && grep -q 'File-type census' <<< "$out" && ok "5m runs when invoked directly (executable bit), not via bash" || no "5m direct invocation rc=$r"
else
  printf '  SKIP  5 end to end: RSDD_BIN not set to an executable (run it through run-all.sh, which builds the binary once)\n'
fi

# ---- Teeth (mutation proof) -------------------------------------------------
if [ "${1:-}" = "--prove-teeth" ]; then
  echo "-- teeth: mutation controls for census-target.sh (shim) --"
  # The retired controls mutated the awk, grep and bash text of the old script body, which is gone: each is a typed SKIP
  # naming the Go test that replaces it (research-sdd/rsdd/internal/corpus/census; the table is TestMutationControlsMapToCases).
  printf '  SKIP  teeth (old threshold comparison, MB arm, .git exclusion): TestRowsStarOnCountOrBytes, TestExcludedIsTheGitPathTest and the args-count-*, args-mb-*, size-* and walk-git-* cases of TestReplay\n'
  printf '  SKIP  teeth (old typed states of --state: absent, unreadable, no sections, no starred, not run, empty path): the xc-26/27/29/44/45/45b-h and args-state-* cases of TestReplay, the state-* goldens of TestGolden\n'
  printf '  SKIP  teeth (old claim grammar: spans, Dismissed heads, boundaries, case, compound types, INHERITED): TestParseList, TestTypeToken, TestSpanTypes, TestHeadClaims, TestProseClaimsBoundaries, TestInherited and the xc-* cases of TestReplay\n'
  printf '  SKIP  teeth (old comment / fence / setext / indented-ATX / thematic-break stripping, kit #2007): TestStripped, TestHeadings, TestSections and the xc-36*, xc-53*, xc-74*-81* cases of TestReplay\n'
  printf '  SKIP  teeth (old skip accounting of the root-only cases 16 and 18, and the three lib/mutant.sh refusals): the unreadable-* cases of TestReplay skip with t.Skip under root, which go test counts; the refusals are lib/mutant.sh own tests\n'
  # shellcheck source=lib/mutant.sh
  . "$HERE/lib/mutant.sh"
  # mk NAME SEDEXPR -> a mutant shim with the lib beside it in $TMP/mt/NAME; sets MS or returns 1
  mk() {
    local d="$TMP/mt/$1"
    mkdir -p "$d/lib" && cp "$TOOLBELT/lib/rsdd-exec.sh" "$d/lib/"   # stage-libs-ok: the shim sources only lib/rsdd-exec.sh; staging every lib would hide the missing-lib case
    if mutant_sed "$SUT" "$d/census-target.sh" "$2" 2>/dev/null; then MS="$d/census-target.sh"; return 0; fi
    no "teeth $1: could not build mutant (pattern not found / refused by lib/mutant.sh)"; return 1
  }
  # A: arguments no longer forwarded
  if mk A 's#^rsdd_exec corpus census "\$@"#rsdd_exec corpus census#'; then
    shim_run "$MS" x
    [[ "$SOUT" != *'ARG[x]'* ]] && ok "teeth A: arguments dropped -> forwarding check goes red" || no "teeth A: mutant still forwards — THEATER"
  fi
  # B: wrong subcommand
  if mk B 's#^rsdd_exec corpus census#rsdd_exec corpus censu#'; then
    shim_run "$MS" x
    [[ "$SOUT" != *'ARG[census]'* ]] && ok "teeth B: wrong command name -> forwarding check goes red" || no "teeth B: mutant still forwards — THEATER"
  fi
  # C: the degraded path swallowed (library guard exits 0)
  if mk C 's#exit 2; }   \# SENTINEL-RSDD-EXEC-GUARD#exit 0; }   \# SENTINEL-RSDD-EXEC-GUARD#'; then
    mkdir -p "$TMP/mt/C-nolib"; cp "$MS" "$TMP/mt/C-nolib/census-target.sh"
    out="$(bash "$TMP/mt/C-nolib/census-target.sh" x 2>&1)"; rc=$?
    [ "$rc" -ne 2 ] && ok "teeth C: missing-library guard exits 0 -> case 3 goes red" || no "teeth C: mutant still exits 2 — THEATER"
  fi
  # D: the exit code is laundered
  if mk D 's#^rsdd_exec corpus census "\$@"#( rsdd_exec corpus census "$@" ); exit 0#'; then
    shim_run "$MS" x
    [ "$SRC" -ne 7 ] && ok "teeth D: exit code laundered to 0 -> exit-code check goes red" || no "teeth D: mutant still forwards rc 7 — THEATER"
  fi
  # E: stderr is dropped
  if mk E 's#^rsdd_exec corpus census "\$@"#rsdd_exec corpus census "$@" 2>/dev/null#'; then
    shim_run "$MS" x
    [ "$SERR" != "stub-stderr" ] && ok "teeth E: stderr swallowed -> stderr check goes red" || no "teeth E: mutant still forwards stderr — THEATER"
  fi
  # F: end to end, a shim that runs another subcommand prints no census: the real-binary case (5d) goes red
  if [ -n "${RSDD_BIN:-}" ] && [ -x "$RSDD_BIN" ] && type e2e_run >/dev/null 2>&1; then
    mk F 's#^rsdd_exec corpus census "\$@"#rsdd_exec corpus catalog "$@"#' && {
      e2e_run "$MS" "$TMP/c5"
      grep -q 'File-type census' <<< "$E2E_OUT" && no "teeth F: mutant still prints the census — THEATER" || ok "teeth F: another subcommand -> the end-to-end cases (5d) go red"
    }
  fi
fi

echo "== $pass passed · $fail failed =="
[ "$fail" -eq 0 ]
