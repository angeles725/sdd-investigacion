#!/usr/bin/env bash
# run-all.test.sh — RED-FIRST harness for run-all.sh, the central toolbelt test runner.
#
# The runner is itself a script under test: it auto-discovers sibling suites, streams+captures
# their output, tracks suite outcome by EXIT CODE (via PIPESTATUS, not tee's code, not the parsed
# count), sums case totals off the `== N passed · N failed ==` line (literal U+00B7 middle dot),
# forwards --prove-teeth to *.test.sh only, and exits 0 iff no suite failed AND
# at least one suite passed (a fully-skipped run — suites_ok == 0 — exits 1).
#
# ISOLATION: the runner discovers suites in ITS OWN dir, so we NEVER invoke the real ../run-all.sh
# in the real tests/ dir. Per case we mktemp a workdir, cp the SUT into it, drop tiny FIXTURE suites
# beside it, and run that copy. --prove-teeth neuters the runner's PIPESTATUS capture and asserts a
# failing fixture then FALSE-PASSES, proving the exit-code teeth are real (not theater).
#
# Usage: run-all.test.sh [--prove-teeth]   Exit: 0 all held · 1 regression · 2 SUT missing.
set -uo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
SUT="$HERE/run-all.sh"   # the runner lives NEXT TO this test, not one dir up
[ -f "$SUT" ] || { echo "FATAL: SUT not found: $SUT" >&2; exit 2; }
# shellcheck source=lib/mutant.sh
. "$HERE/lib/mutant.sh"
# shellcheck source=lib/stage-run-all.sh
. "$HERE/lib/stage-run-all.sh"
TMP="$(mktemp -d)"
# Every copy of run-all.sh run below scans the default rsdd root (kit issue #2164). Point it at a private, ABSENT
# dir for the whole suite so no case reads the real /tmp/rsdd (live sessions write there; it may be 0700 and
# owned by someone else). Cases that exercise the check set their own root.
export RUN_ALL_DEFAULT_RSDD_ROOT="$TMP/default-rsdd-private"
# run-all builds rsdd once and exports RSDD_BIN (kit issue #2422): an ambient RSDD_BIN / RSDD_REQUIRE_GO (CI sets the
# latter) must never change what a fixture case sees. The rsdd cases below set both explicitly when they need them.
unset RSDD_BIN RSDD_REQUIRE_GO
# Files a case chmods to 000: registered here so the EXIT trap restores them even when the case dies
# before its own restore line (a leftover 000 file would otherwise break cleanup and later runs).
LOCKED_FILES=()
_cleanup(){ local f; for f in "${LOCKED_FILES[@]}"; do chmod 644 "$f" 2>/dev/null || true; done; rm -rf "$TMP"; }
trap _cleanup EXIT
MID='·'   # literal U+00B7 MIDDLE DOT — the summary-line separator (NOT an ascii period)
pass=0; fail=0
ok(){ printf '  PASS  %s\n' "$1"; pass=$((pass+1)); }
no(){ printf '  FAIL  %s\n' "$1"; fail=$((fail+1)); }

# --- fixture builders -----------------------------------------------------
# A minimal shell suite: prints a header + a valid summary line, then exits with $4.
mkfix_sh(){ # file passed failed exitcode
  local f="$1" p="$2" fl="$3" ec="$4"
  { printf '#!/usr/bin/env bash\n'
    printf 'echo "== %s =="\n' "$(basename "$f")"
    printf 'echo "== %s passed %s %s failed =="\n' "$p" "$MID" "$fl"
    printf 'exit %s\n' "$ec"
  } > "$f"
}
# A harness-error suite: emits NO summary line and exits 2 (script-under-test missing).
mkfix_harness(){ # file
  { printf '#!/usr/bin/env bash\n'
    printf 'echo "FATAL: SUT not found" >&2\n'
    printf 'exit 2\n'
  } > "$1"
}
# newdir <case-name> — kit issue #1144 review, hardened: builds a REPO-SHAPED tree at
# $TMP/<case-name>/research-sdd/toolbelt/tests (SUT copied there), with NO research-sdd/install
# directory at all by default. MUST be nested two levels like the real repo — a shallow
# $TMP/<case-name>/run-all.sh placement (the pre-#1144-review shape) makes the SUT's own
# SCRIPT_DIR/../../install/tests resolution climb OUT of $TMP entirely (to $TMP's own parent,
# i.e. the shared /tmp namespace), which is unstable: whether /tmp/install/tests exists depends
# on what else is running on the host, not on anything this suite controls. Nesting properly
# keeps every case's install-tests resolution fully inside its own isolated $TMP. Returns the
# toolbelt/tests path (where the SUT lives).
newdir(){ # case-name
  local root="$TMP/$1/research-sdd/toolbelt/tests"
  mkdir -p "$root"
  rsdd_stage_run_all "$root" "$SUT" || return 2
  # Kit issue #1144 review finding #2 made an ABSENT install-tests corpus a hard gate failure
  # (nonzero exit), which is correct for the REAL repo but would otherwise force every OTHER
  # case in this file — none of which care about the install corpus — to also stand up an
  # install/tests sibling just to avoid an unrelated ABSENT-INPUT failure. So newdir() creates
  # an EMPTY install/tests sibling by default (the non-failing "= 0" state, §7); only cases 30-32
  # below deliberately deviate from that default to exercise present/empty/absent explicitly.
  mkdir -p "$(install_dir_for "$root")"
  # Suite tiers (kit issue #2203): an ABSENT suite-tiers.txt is a typed DEGRADED + exit 1, so every fixture
  # tree gets a comment-only manifest (= no extras) unless a case writes its own via tier_man().
  printf '# fixture: no extras\n' > "$root/suite-tiers.txt"
  printf '%s' "$root"
}
# install_dir_for <toolbelt-tests-path> — the research-sdd/install/tests sibling of a newdir()
# result, mirroring the SUT's own SCRIPT_DIR/../../install/tests resolution.
install_dir_for(){ printf '%s' "${1%/toolbelt/tests}/install/tests"; }
# mut_workdir <name> — same nested-repo-shape + empty-install-sibling guarantee as newdir(), for
# the --prove-teeth blocks below that build their OWN mutant run-all.sh (sed/cp) directly into a
# fresh workdir instead of going through newdir(). It stages the REAL run-all.sh with its libs (the
# callers then overwrite $w/run-all.sh with their mutant).
mut_workdir(){ # name
  local root="$TMP/$1/research-sdd/toolbelt/tests"
  mkdir -p "$root"
  mkdir -p "$(install_dir_for "$root")"
  printf '# fixture: no extras\n' > "$root/suite-tiers.txt"   # see newdir(): an absent manifest is DEGRADED (kit issue #2203)
  rsdd_stage_run_all "$root" || return 2
  printf '%s' "$root"
}
# A suite WITH teeth: handles --prove-teeth AND emits a "-- teeth:" banner.
mkfix_teeth(){ # file
  local f="$1"
  { printf '#!/usr/bin/env bash\n'
    printf 'if [ "${1:-}" = "--prove-teeth" ]; then\n'
    printf '  echo "-- teeth: fixture mutation control --"\n'
    printf '  echo "  PASS  teeth-fixture: mutant verified --"\n'
    printf 'fi\n'
    printf 'echo "== 2 passed %s 0 failed =="\n' "$MID"
    printf 'exit 0\n'
  } > "$f"
}
# A suite that handles --prove-teeth but emits NO "-- teeth:" banner (no-banner category).
mkfix_teeth_nobanner(){ # file
  local f="$1"
  { printf '#!/usr/bin/env bash\n'
    printf '# PROVE_TEETH handled — but no banner line emitted\n'
    printf 'if [ "${1:-}" = "--prove-teeth" ]; then\n'
    printf '  echo "  PASS  prove-teeth: handled (no banner)"\n'
    printf 'fi\n'
    printf 'echo "== 2 passed %s 0 failed =="\n' "$MID"
    printf 'exit 0\n'
  } > "$f"
}
# A suite-level skip fixture: emits SKIP: on stdout, prints a 0/0 summary, exits 0.
mkfix_skip(){ # file label
  local f="$1" label="$2"
  { printf '#!/usr/bin/env bash\n'
    printf 'echo "SKIP: %s tests (missing: some-tool)"\n' "$label"
    printf 'echo "== 0 passed %s 0 failed =="\n' "$MID"
    printf 'exit 0\n'
  } > "$f"
}
zero_case_oracle(){ # runner workdir
  local runner="$1" w="$2"
  mkfix_sh "$w/pass.test.sh" 2 0 0
  mkfix_sh "$w/zero.test.sh" 0 0 0
  ORACLE_OUT="$(bash "$runner" 2>&1)"; ORACLE_RC=$?
  [ "$ORACLE_RC" -eq 1 ] \
    && grep -qF 'zero.test.sh (zero test cases, exit 0)' <<<"$ORACLE_OUT" \
    && grep -qF 'Suites passed: 1' <<<"$ORACLE_OUT" \
    && grep -qF 'Suites failed: 1' <<<"$ORACLE_OUT"
}

echo "== run-all.test.sh (SUT: run-all.sh) =="

# 1 — all fixtures exit 0 → runner exits 0 and aggregates the summed case counts.
w="$(newdir c1)"
mkfix_sh "$w/a.test.sh" 3 0 0
mkfix_sh "$w/b.test.sh" 2 0 0
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] \
   && grep -qF 'Suites passed: 2' <<<"$out" \
   && grep -qF 'Test cases passed: 5' <<<"$out"; then
  ok "all-green: runner exit 0, suites 2, cases 5 summed"
else no "all-green failed: rc=$rc :: $(grep -E 'Suites passed|Test cases passed' <<<"$out" | tr '\n' ' ')"; fi

# 2 — one fixture exits 1 → runner exits 1 and NAMES that fixture as failed (exit-code teeth).
w="$(newdir c2)"
mkfix_sh "$w/good.test.sh" 2 0 0
mkfix_sh "$w/bad.test.sh"  1 1 1
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] && grep -qF 'bad.test.sh (exit 1)' <<<"$out"; then
  ok "one-fail: runner exit 1 and names bad.test.sh (exit 1)"
else no "one-fail failed: rc=$rc :: $(grep -iE 'failed suites|bad.test' <<<"$out" | tr '\n' ' ')"; fi

# 3 — one fixture exits 2 with NO summary → runner exits 1 and labels it a HARNESS ERROR distinctly.
w="$(newdir c3)"
mkfix_sh "$w/fine.test.sh" 1 0 0
mkfix_harness "$w/broken.test.sh"
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] && grep -qF 'broken.test.sh (HARNESS ERROR, exit 2)' <<<"$out"; then
  ok "harness: exit-2 no-summary fixture → runner exit 1, labeled HARNESS ERROR distinctly"
else no "harness failed: rc=$rc :: $(grep -iE 'harness|broken' <<<"$out" | tr '\n' ' ')"; fi

# 4 — empty dir (only run-all.sh) → runner exits non-zero with a diagnostic, never runs `bash '*.test.sh'`.
w="$(newdir c4)"   # no fixtures copied in
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -ne 0 ] \
   && grep -qF 'no test suites' <<<"$out" \
   && ! grep -qiE 'no such file|\*\.test\.sh: ' <<<"$out"; then
  ok "empty: no fixtures → runner exit $rc with diagnostic, glob did not expand literally"
else no "empty failed: rc=$rc :: $(tr '\n' ' ' <<<"$out")"; fi

# 5 — --prove-teeth forwarding: reaches the *.test.sh suite as $1, NEVER reaches the .mjs suite.
w="$(newdir c5)"
{ printf '#!/usr/bin/env bash\n'
  printf 'h="$(cd "$(dirname "$0")" && pwd)"\n'
  printf 'printf "%%s" "${1:-NONE}" > "$h/arg-sh.txt"\n'
  printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
  printf 'exit 0\n'
} > "$w/rec.test.sh"
if command -v node >/dev/null 2>&1; then
  { printf "import { writeFileSync } from 'node:fs';\n"
    printf "import { fileURLToPath } from 'node:url';\n"
    printf "import { dirname, join } from 'node:path';\n"
    printf "const here = dirname(fileURLToPath(import.meta.url));\n"
    printf "writeFileSync(join(here, 'arg-mjs.txt'), process.argv.slice(2).join(','));\n"
    printf "console.log('== 1 passed %s 0 failed ==');\n" "$MID"
    printf "process.exit(0);\n"
  } > "$w/rec.test.mjs"
fi
bash "$w/run-all.sh" --prove-teeth >/dev/null 2>&1
argsh="$(cat "$w/arg-sh.txt" 2>/dev/null || true)"
if [ "$argsh" = "--prove-teeth" ]; then ok "forwarding: *.test.sh suite received --prove-teeth as \$1"
else no "forwarding to .sh broken: arg-sh=[$argsh] (want --prove-teeth)"; fi
if command -v node >/dev/null 2>&1; then
  argmjs="$(cat "$w/arg-mjs.txt" 2>/dev/null || true)"
  if [ -z "$argmjs" ]; then ok "forwarding: .mjs suite received NO extra arg (argv extras empty)"
  else no "forwarding leaked to .mjs: argv-extras=[$argmjs] (want empty)"; fi
else
  ok "forwarding: node absent — skipped .mjs half (node is a CI dep, normally exercised)"
fi

# 6 — case-total parsing: two fixtures with known counts → aggregate totals equal the sums
#     (proves the middle-dot regex actually matched, not a silent 0/0 fallthrough).
w="$(newdir c6)"
mkfix_sh "$w/p.test.sh" 5 0 0   # 5 passed, 0 failed, exit 0
mkfix_sh "$w/q.test.sh" 3 2 1   # 3 passed, 2 failed, exit 1
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?
if grep -qF 'Test cases passed: 8' <<<"$out" \
   && grep -qF 'Test cases failed: 2' <<<"$out"; then
  ok "totals: middle-dot summaries parsed → cases passed=8, failed=2 (not 0/0)"
else no "totals failed: rc=$rc :: $(grep -E 'Test cases (passed|failed)' <<<"$out" | tr '\n' ' ')"; fi

# 7 — unknown flag rejected: bogus flag → exit 2, message on STDERR, STDOUT empty (no partial run).
#     Teeth: if the guard regressed to silently accepting unknown flags, this must FAIL.
w="$(newdir c7)"
mkfix_sh "$w/a.test.sh" 1 0 0   # a fixture exists, so a regressed guard would run it and pollute stdout
sout="$(bash "$w/run-all.sh" --bogus 2>"$w/err.txt")"; rc=$?
serr="$(cat "$w/err.txt" 2>/dev/null || true)"
if [ "$rc" -eq 2 ] && grep -qF 'unknown flag' <<<"$serr" && [ -z "$sout" ]; then
  ok "unknown-flag: --bogus → exit 2, 'unknown flag' on stderr, stdout empty (no partial run)"
else no "unknown-flag guard failed: rc=$rc · stdout=[$sout] · stderr=$(tr '\n' ' ' <<<"$serr")"; fi

# 8 — empty-string arg is accepted as no-flag (boundary): discovers + runs fixtures, exit 0.
w="$(newdir c8)"
mkfix_sh "$w/a.test.sh" 2 0 0
out="$(bash "$w/run-all.sh" "" 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && grep -qF 'Test cases passed: 2' <<<"$out"; then
  ok "empty-arg: \"\" behaves as no-flag → discovers + runs fixtures, exit 0"
else no "empty-arg regressed: rc=$rc :: $(grep -E 'Test cases passed|unknown flag' <<<"$out" | tr '\n' ' ')"; fi

# 9 — an unknown token in ANY position is refused (exit 2, "unknown flag") and no suite runs: a typo
#     after a valid flag (`-j 2 --prove-teath`) must not silently drop teeth and report green.
w="$(newdir c9)"
{ printf '#!/usr/bin/env bash\n'
  printf ': > "%s"\n' "$TMP/c9-ran.txt"
  printf 'echo "== 3 passed %s 0 failed =="\n' "$MID"
} > "$w/rec.test.sh"
_c9bad=""
for _a in "garbage" "--prove-teeth garbage" "--prove-teeth --prove-teath" "-j 2 --prove-teath" "--prove-teeth -j 2 garbage" "-j 2 --prove-teeth garbage"; do
  rm -f "$TMP/c9-ran.txt"
  # shellcheck disable=SC2086
  out="$(bash "$w/run-all.sh" $_a 2>&1)"; rc=$?
  if [ "$rc" -ne 2 ] || ! grep -qF 'unknown flag:' <<<"$out" || [ -e "$TMP/c9-ran.txt" ]; then _c9bad="$_c9bad [$_a rc=$rc]"; fi
done
if [ -z "$_c9bad" ]; then ok "unknown-flag: an unknown token in first/middle/last position exits 2 and runs nothing"
else no "unknown-flag regressed:$_c9bad"; fi

# 10 — skip-reporting: a suite that emits SKIP: and exits 0 must appear in the
#      "Suites skipped" section, not counted as passed or failed. A passing suite
#      running alongside it keeps the overall exit code 0.
w="$(newdir c10)"
mkfix_sh   "$w/pass.test.sh" 3 0 0
mkfix_skip "$w/skip.test.sh" "skip"
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] \
   && grep -qF 'Suites skipped: 1' <<<"$out" \
   && grep -qF 'skip.test.sh' <<<"$out" \
   && grep -qF 'Suites passed: 1' <<<"$out"; then
  ok "skip-report: one skip + one pass → exit 0, Suites skipped=1 named, Suites passed=1"
else no "skip-report failed: rc=$rc :: $(grep -iE 'Suites (passed|skipped|failed)|skip\.test' <<<"$out" | tr '\n' ' ')"; fi

# 11 — all-skip: when every suite signals SKIP and none pass, the run must not
#      exit 0 (a fully-skipped run must not read as "all green").
w="$(newdir c11)"
mkfix_skip "$w/s1.test.sh" "s1"
mkfix_skip "$w/s2.test.sh" "s2"
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -ne 0 ] \
   && grep -qF 'Suites skipped: 2' <<<"$out" \
   && grep -qF 'Suites passed: 0' <<<"$out"; then
  ok "all-skip: all suites skip → exit 1 (no coverage), Suites skipped=2"
else no "all-skip failed: rc=$rc :: $(grep -iE 'Suites (passed|skipped|failed)' <<<"$out" | tr '\n' ' ')"; fi

# 12 — pcap-format: corroborate-pcap.test.sh and pcap-flows.test.sh must emit SKIP:
#       (canonical whole-suite format recognized by run-all.sh) when tshark, capinfos,
#       or bwrap are absent. RED before normalizing those two suites; GREEN after.
#       Approach: build a minimal clean-bin PATH (no pcap tools), stub out the SUTs so
#       the harness check passes, then run the real suites through a copy of run-all.sh.
_c12root="$TMP/c12pfix"; mkdir -p "$_c12root/tests"
cp "$SUT" "$_c12root/tests/run-all.sh"
printf '# fixture: no extras\n' > "$_c12root/tests/suite-tiers.txt"   # kit issue #2203
cp "$HERE/corroborate-pcap.test.sh" "$_c12root/tests/"
cp "$HERE/pcap-flows.test.sh" "$_c12root/tests/"
cp -R "$HERE/lib" "$_c12root/tests/lib"   # both suites now source "$HERE/lib/mutant.sh" (#2485); without it they exit 2, not SKIP
printf '#!/usr/bin/env bash\nexit 0\n' > "$_c12root/corroborate-pcap.sh"; chmod +x "$_c12root/corroborate-pcap.sh"
printf '#!/usr/bin/env bash\nexit 0\n' > "$_c12root/pcap-flows.sh";      chmod +x "$_c12root/pcap-flows.sh"
touch "$_c12root/analysis_manifest.py"
_c12bin="$TMP/c12bin"; mkdir -p "$_c12bin"
for _c in bash dirname sort mktemp tee grep rm basename; do
  _p="$(command -v "$_c" 2>/dev/null)"
  [ -n "$_p" ] && ln -s "$_p" "$_c12bin/$_c" 2>/dev/null || true
done
out="$(PATH="$_c12bin" bash "$_c12root/tests/run-all.sh" 2>&1)"
if grep -qF 'Suites skipped: 2' <<<"$out" \
   && grep -qF 'Suites passed: 0' <<<"$out"; then
  ok "pcap-format: pcap suites classified as SKIPPED when tshark/capinfos/bwrap absent"
else
  no "pcap-format: expected skipped=2/passed=0; got: $(grep -E 'Suites (passed|skipped)' <<<"$out" | tr '\n' ' ')"
fi

# 13 — per-test-skip-agg: per-test "  SKIP  " lines (tool-env T5, capa T14, etc.) must be
#       counted and reported as "Test cases skipped: N" in the aggregate summary.
#       RED before adding total_skipped to run-all.sh; GREEN after.
w="$(newdir c13)"
{ printf '#!/usr/bin/env bash\n'
  printf 'echo "  SKIP  T5: unzip absent"\n'
  printf 'echo "  SKIP  T12: too fast"\n'
  printf 'echo "== 3 passed %s 0 failed =="\n' "$MID"
  printf 'exit 0\n'
} > "$w/partial-skip.test.sh"
out="$(bash "$w/run-all.sh" 2>&1)"
if grep -qF 'Test cases skipped: 2' <<<"$out"; then
  ok "per-test-skip-agg: 2 per-test SKIP lines → 'Test cases skipped: 2' in aggregate"
else
  no "per-test-skip-agg: 'Test cases skipped: 2' absent; got: $(grep 'Test cases skipped' <<<"$out" || echo '<absent>')"
fi

# 14 — malformed-summary: fixture emits a slash-separated line (not middle-dot); runner names it
#       and fails. Message must contain "malformed" (distinct from "no summary line").
w="$(newdir c14)"
mkfix_sh "$w/ok.test.sh" 2 0 0
{ printf '#!/usr/bin/env bash\n'
  printf 'echo "== 3 passed / 2 failed =="\n'
  printf 'exit 0\n'
} > "$w/malformed.test.sh"
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -ne 0 ] && grep -qF 'malformed.test.sh' <<<"$out" && grep -qiF 'malformed' <<<"$out"; then
  ok "malformed-summary: runner names the suite and fails with 'malformed' in message"
else no "malformed-summary failed: rc=$rc :: $(grep -iE 'malformed|failed suite' <<<"$out" | tr '\n' ' ')"; fi

# 15 — no-summary-line: fixture emits output but no summary-like line; runner names it distinctly
#       and fails. Message must contain "no summary" and must NOT contain "malformed".
w="$(newdir c15)"
mkfix_sh "$w/ok.test.sh" 2 0 0
{ printf '#!/usr/bin/env bash\n'
  printf 'echo "some output but no summary"\n'
  printf 'exit 0\n'
} > "$w/nosummary.test.sh"
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -ne 0 ] && grep -qF 'nosummary.test.sh' <<<"$out" && grep -qF 'no summary' <<<"$out" \
   && ! grep -qF 'malformed' <<<"$out"; then
  ok "no-summary-line: runner names suite, fails with 'no summary' (distinct from malformed)"
else no "no-summary-line failed: rc=$rc :: $(grep -iE 'nosummary|no summary|malformed' <<<"$out" | tr '\n' ' ')"; fi

# 16 — no-output: fixture exits 0 with absolutely no output; runner names it distinctly and fails.
#       Message must contain "no output" and must NOT contain "no summary".
w="$(newdir c16)"
mkfix_sh "$w/ok.test.sh" 2 0 0
{ printf '#!/usr/bin/env bash\n'
  printf 'exit 0\n'
} > "$w/noout.test.sh"
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -ne 0 ] && grep -qF 'noout.test.sh' <<<"$out" && grep -qF 'no output' <<<"$out" \
   && ! grep -qF 'no summary' <<<"$out"; then
  ok "no-output: runner names suite, fails with 'no output' (distinct from no-summary-line)"
else no "no-output failed: rc=$rc :: $(grep -iE 'noout|no output|no summary' <<<"$out" | tr '\n' ' ')"; fi

# 17 — skip-no-summary: a SKIP suite with no canonical summary is classified as skipped,
#       NOT as unparsed. The new guard must not fire on the skip route.
w="$(newdir c17)"
mkfix_sh "$w/ok.test.sh" 2 0 0
{ printf '#!/usr/bin/env bash\n'
  printf 'echo "SKIP: test-tool absent"\n'
  printf 'exit 0\n'
} > "$w/skipnosummary.test.sh"
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] \
   && grep -qF 'Suites skipped: 1' <<<"$out" \
   && grep -qF 'skipnosummary.test.sh' <<<"$out" \
   && ! grep -qF 'no summary' <<<"$out" \
   && ! grep -qF 'no output' <<<"$out"; then
  ok "skip-no-summary: skip suite without canonical summary is skipped, not unparsed (guard does not misfire)"
else no "skip-no-summary failed: rc=$rc :: $(grep -iE 'Suites (passed|skipped)|no summary|no output' <<<"$out" | tr '\n' ' ')"; fi

# 18 — zero-case: a non-skip suite that reports a valid 0/0 summary must be named as
#       failed and must not increment suites_ok. A normal passing peer remains passing.
w="$(newdir c18)"
if zero_case_oracle "$w/run-all.sh" "$w"; then
  ok "zero-case: valid 0/0 non-skip suite is named, fails run, and does not increment suites_ok"
else no "zero-case failed: rc=$ORACLE_RC :: $(grep -iE 'Suites (passed|failed)|zero\.test' <<<"$ORACLE_OUT" | tr '\n' ' ')"; fi

# 19 — prove-teeth banner: the no-teeth suite is listed; the clause and node-n/a line appear.
w="$(newdir c19)"
mkfix_sh    "$w/nt.test.sh" 3 0 0  # no teeth — mkfix_sh never handles --prove-teeth
mkfix_teeth "$w/wt.test.sh"        # has teeth banner
out="$(bash "$w/run-all.sh" --prove-teeth 2>&1)"
if grep -qF "Suites without teeth: 1 — [nt]" <<<"$out" \
   && grep -qF '(vocabulary check:' <<<"$out" \
   && grep -qF 'Suites n/a for teeth (node):' <<<"$out"; then
  ok "prove-teeth-banner: no-teeth suite listed, clause present, node-n/a line present"
else no "prove-teeth-banner failed: $(grep -iE 'Suites without|vocabulary|n.a for' <<<"$out" | tr '\n' '|')"; fi

# 20 — require-teeth: exits 1 when there are no-teeth suites.
w="$(newdir c20)"
mkfix_sh    "$w/nt.test.sh" 3 0 0
mkfix_teeth "$w/wt.test.sh"
out="$(bash "$w/run-all.sh" --require-teeth 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] && grep -qF 'Suites without teeth: 1' <<<"$out"; then
  ok "--require-teeth: exits 1 when no-teeth suites exist"
else no "--require-teeth-fail: rc=$rc :: $(grep 'Suites without' <<<"$out" | tr '\n' ' ')"; fi

# 21 — require-teeth: exits 0 when all suites have teeth (no-teeth list is empty).
w="$(newdir c21)"
mkfix_teeth "$w/wt1.test.sh"; printf '. "$HERE/lib/mutant.sh"\n' >> "$w/wt1.test.sh"
mkfix_teeth "$w/wt2.test.sh"; printf '. "$HERE/lib/mutant.sh"\n' >> "$w/wt2.test.sh"
out="$(bash "$w/run-all.sh" --require-teeth 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && grep -qF 'Suites without teeth: 0 — []' <<<"$out"; then
  ok "--require-teeth: exits 0 when all suites have teeth"
else no "--require-teeth-ok: rc=$rc :: $(grep 'Suites without' <<<"$out" | tr '\n' ' ')"; fi

# 22 — with-teeth-but-no-banner: a suite that handles --prove-teeth but emits no banner
#       must appear in the "Suites with teeth but no banner" line, not in "without teeth".
w="$(newdir c22)"
mkfix_sh          "$w/nt.test.sh"  3 0 0  # truly no teeth
mkfix_teeth       "$w/wt.test.sh"          # has teeth banner
mkfix_teeth_nobanner "$w/nb.test.sh"       # handles flag, no banner
out="$(bash "$w/run-all.sh" --prove-teeth 2>&1)"
if grep -qF 'Suites without teeth: 1 — [nt]' <<<"$out" \
   && grep -qF 'Suites with teeth but no banner: 1' <<<"$out" \
   && grep -qF 'nb' <<<"$(grep 'but no banner' <<<"$out")"; then
  ok "with-teeth-no-banner: no-banner suite in its own category, not counted as no-teeth"
else no "with-teeth-no-banner failed: $(grep -iE 'Suites without|but no banner' <<<"$out" | tr '\n' '|')"; fi

# 23 — hermeticity (kit issue #1032, hardened per #1118 review): a suite that leaks a stray
#      NEW top-level file into the CALLER's cwd (not $SCRIPT_DIR — suites run via `bash
#      "$suite"` with no cd, so an unguarded redirection lands wherever run-all.sh itself was
#      invoked from) is detected, named "(new)", and fails the run. Neither a clean suite
#      running BEFORE the leak (clean.test.sh, sorts first) NOR one running AFTER it
#      (z-clean.test.sh, sorts last — this is what actually exercises baseline rollforward,
#      since a suite running before a leak can never be blamed by construction) is blamed, and
#      the violation count is EXACTLY 1 (not re-counted against every later suite). Runs from a
#      dedicated empty cwd so the leak (and its cleanup) stay contained.
w="$(newdir c23)"
mkfix_sh "$w/clean.test.sh" 2 0 0
{ printf '#!/usr/bin/env bash\n'
  printf 'echo oops > stray-c23.txt\n'
  printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
  printf 'exit 0\n'
} > "$w/leaky.test.sh"
mkfix_sh "$w/z-clean.test.sh" 1 0 0
_c23cwd="$TMP/c23-cwd"; mkdir -p "$_c23cwd"
out="$(cd "$_c23cwd" && bash "$w/run-all.sh" 2>&1)"; rc=$?
_c23_hv="$(grep -F 'leaked:' <<<"$out")"
_c23_hv_count="$(grep -cF 'leaked:' <<<"$out" 2>/dev/null || echo 0)"
if [ "$rc" -ne 0 ] \
   && grep -qF 'Hermeticity violations (new/modified/removed top-level entries in caller cwd): 1' <<<"$out" \
   && [ "$_c23_hv_count" -eq 1 ] \
   && grep -qF 'leaky.test.sh leaked: stray-c23.txt (new)' <<<"$_c23_hv" \
   && ! grep -qF 'clean.test.sh leaked:' <<<"$_c23_hv" \
   && ! grep -qF 'z-clean.test.sh leaked:' <<<"$_c23_hv"; then
  ok "hermeticity: leaky.test.sh's new stray top-level cwd file is detected, named, run fails; neither clean.test.sh nor z-clean.test.sh (sorts after) is blamed; exactly 1 violation"
else no "hermeticity failed: rc=$rc :: $(tr '\n' '|' <<<"$_c23_hv")"; fi
rm -f "$_c23cwd/stray-c23.txt" 2>/dev/null || true

# 24 — hermeticity-clean: an all-clean batch reports zero violations and does not fail on
#      their account (the guard must not misfire on suites that behave).
w="$(newdir c24)"
mkfix_sh "$w/a.test.sh" 2 0 0
mkfix_sh "$w/b.test.sh" 1 0 0
_c24cwd="$TMP/c24-cwd"; mkdir -p "$_c24cwd"
out="$(cd "$_c24cwd" && bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && grep -qF 'Hermeticity violations (new/modified/removed top-level entries in caller cwd): 0' <<<"$out"; then
  ok "hermeticity-clean: all-clean batch → 0 violations, run still exits 0"
else no "hermeticity-clean failed: rc=$rc :: $(grep -i 'hermeticity' <<<"$out" | tr '\n' '|')"; fi

# 25 — hermeticity-modify (kit issue #1118 review finding #2): the guard also catches an
#      OVERWRITE of a pre-existing top-level entry, and a SECOND leak onto a name that a prior
#      suite already leaked (the exact #1032 state: two leaks onto the same stray name `git`,
#      not just the first). Both are name+size+mtime changes, reported "(modified)".
w="$(newdir c25)"
{ printf '#!/usr/bin/env bash\n'
  printf 'echo overwritten-by-modifier > preexisting.txt\n'
  printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
  printf 'exit 0\n'
} > "$w/modifier.test.sh"
{ printf '#!/usr/bin/env bash\n'
  printf 'echo second-leak-same-name > stray-c25.txt\n'
  printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
  printf 'exit 0\n'
} > "$w/a-first-leak.test.sh"
{ printf '#!/usr/bin/env bash\n'
  printf 'sleep 1.1; echo re-leaked-different-size > stray-c25.txt\n'
  printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
  printf 'exit 0\n'
} > "$w/z-second-leak.test.sh"
_c25cwd="$TMP/c25-cwd"; mkdir -p "$_c25cwd"
printf 'original content' > "$_c25cwd/preexisting.txt"
out="$(cd "$_c25cwd" && bash "$w/run-all.sh" 2>&1)"; rc=$?
_c25_hv="$(grep -F 'leaked:' <<<"$out")"
rm -f "$_c25cwd/preexisting.txt" "$_c25cwd/stray-c25.txt" 2>/dev/null || true
if [ "$rc" -ne 0 ] \
   && grep -qF 'modifier.test.sh leaked: preexisting.txt (modified)' <<<"$_c25_hv" \
   && grep -qF 'a-first-leak.test.sh leaked: stray-c25.txt (new)' <<<"$_c25_hv" \
   && grep -qF 'z-second-leak.test.sh leaked: stray-c25.txt (modified)' <<<"$_c25_hv"; then
  ok "hermeticity-modify: overwrite of a pre-existing entry AND a second leak onto an already-leaked name are both caught, attributed to the right suite"
else no "hermeticity-modify failed: rc=$rc :: $(tr '\n' '|' <<<"$_c25_hv")"; fi

# 26 — hermeticity-removed: a suite that DELETES a pre-existing top-level entry is caught too.
w="$(newdir c26)"
{ printf '#!/usr/bin/env bash\n'
  printf 'rm -f will-be-deleted.txt\n'
  printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
  printf 'exit 0\n'
} > "$w/deleter.test.sh"
_c26cwd="$TMP/c26-cwd"; mkdir -p "$_c26cwd"
printf 'gone soon' > "$_c26cwd/will-be-deleted.txt"
out="$(cd "$_c26cwd" && bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -ne 0 ] && grep -qF 'deleter.test.sh leaked: will-be-deleted.txt (removed)' <<<"$out"; then
  ok "hermeticity-removed: deletion of a pre-existing top-level entry is caught and attributed"
else no "hermeticity-removed failed: rc=$rc :: $(grep -F 'leaked:' <<<"$out" | tr '\n' '|')"; fi

# 27 — hermeticity-degraded (kit issue #1118 review finding #3, §7 three-state doctrine): an
#      unreadable caller cwd must report a typed DEGRADED state, not a confident "0 violations"
#      (an unreadable cwd cannot be verified clean — that is absent-input, not empty-input).
#      Root cannot be locked out of its own files, so this case SKIPs under root (CI images).
#      Enters the dir WHILE readable (so cd/pwd resolve), then chmod's it 000 from inside — an
#      already-open cwd's OWN readdir/find calls still hit EACCES against the revoked bits,
#      while `pwd`'s getcwd() does not need to re-read the leaf, so the invocation still lands
#      with $(pwd) == the now-locked directory, exactly reproducing an unreadable caller cwd.
w="$(newdir c27)"
mkfix_sh "$w/a.test.sh" 1 0 0
if [ "$(id -u)" -eq 0 ]; then
  printf '  SKIP  %s (root ignores directory permission bits)\n' "hermeticity-degraded"
else
  _c27cwd="$TMP/c27-cwd"; mkdir -p "$_c27cwd"
  out="$(cd "$_c27cwd" && chmod 000 "$_c27cwd" && bash "$w/run-all.sh" 2>&1)"; rc=$?
  chmod 755 "$_c27cwd" 2>/dev/null || true
  rm -rf "$_c27cwd" 2>/dev/null || true
  # kit issue #1121 (#1118 review finding #1): the AGGREGATE's own "Hermeticity: DEGRADED — ..."
  # line must name THIS guard specifically (an unreadable directory), not a scanner failure — the
  # two guards are distinct causes and the aggregate used to print one hardcoded reason string
  # regardless of which fired. Isolate the aggregate line itself (^Hermeticity: DEGRADED) rather
  # than grepping the whole output, which also contains the (always-correct) per-branch stderr
  # WARNING line and would pass even against the pre-fix aggregate.
  _c27agg_line="$(grep -E '^Hermeticity: DEGRADED' <<<"$out")"
  if [ "$rc" -ne 0 ] && grep -qF 'Hermeticity: DEGRADED' <<<"$out" && ! grep -qF 'Hermeticity violations' <<<"$out" \
     && grep -qF 'readable/traversable directory' <<<"$_c27agg_line" && ! grep -qF 'cwd scanner' <<<"$_c27agg_line"; then
    ok "hermeticity-degraded: unreadable caller cwd reports DEGRADED with the unreadable-directory reason (not a confident 0, not the scanner's reason)"
  else no "hermeticity-degraded failed: rc=$rc :: $(grep -iF 'hermeticity' <<<"$out" | tr '\n' '|')"; fi
fi

# 28 — hermeticity-git-status (kit issue #1118 round-2 review, HIGH/blocking): a suite that runs
#      `git status` against a PRE-EXISTING git repo already in the caller's cwd (i.e. baseline,
#      not something the suite itself created) must report ZERO violations, even though that
#      call opportunistically refreshes the index (lock+rename), which bumps `.git/`'s own
#      mtime. Directories are tracked by NAME ONLY (existence), never mtime, precisely so this
#      legitimate, read-adjacent operation is not misread as a leak. This is the exact scenario
#      that failed a full-aggregate run from a non-worktree checkout root in the round-2 review
#      (the reviewer's clone root, with `.git` already present, not created by the run).
w="$(newdir c28)"
{ printf '#!/usr/bin/env bash\n'
  printf 'git status --porcelain >/dev/null\n'
  printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
  printf 'exit 0\n'
} > "$w/gitstatus.test.sh"
_c28cwd="$TMP/c28-cwd"; mkdir -p "$_c28cwd"
( cd "$_c28cwd" \
  && git init -q . \
  && git config user.email t@example.com \
  && git config user.name tester \
  && printf x > f.txt \
  && git add -A && git commit -qm init \
  && touch f.txt )   # touch f.txt: force a stat mismatch so status has something to refresh
out="$(cd "$_c28cwd" && bash "$w/run-all.sh" 2>&1)"; rc=$?
rm -rf "$_c28cwd" 2>/dev/null || true
if [ "$rc" -eq 0 ] \
   && grep -qF 'Hermeticity violations (new/modified/removed top-level entries in caller cwd): 0' <<<"$out"; then
  ok "hermeticity-git-status: git status against a pre-existing repo in cwd does not trip the guard (directories tracked by name only)"
else no "hermeticity-git-status failed: rc=$rc :: $(grep -iF 'hermeticity' <<<"$out" | tr '\n' '|')"; fi

# 29 — hermeticity-scanner-degraded (kit issue #1118 round-2 review, MEDIUM, §7 "could it run at
#      all"): a `find` that rejects `-printf` (as BSD/macOS find does — the flag is a GNU
#      extension) must make the guard report DEGRADED, not silently scan as if the cwd were
#      empty. Shadows PATH with a stub `find` that errors on `-printf` and delegates everything
#      else to the real binary, so suite discovery (glob-based, not find) is unaffected.
_c29realfind="$(command -v find)"
if [ -z "$_c29realfind" ]; then
  ok "hermeticity-scanner-degraded: SKIP — no real 'find' on PATH to build the stub from"
else
  w="$(newdir c29)"
  mkfix_sh "$w/a.test.sh" 1 0 0
  { printf '#!/usr/bin/env bash\n'
    printf 'for _a in "$@"; do\n'
    printf '  if [ "$_a" = "-printf" ]; then echo "find: unknown primary or operator" >&2; exit 1; fi\n'
    printf 'done\n'
    printf 'exec %s "$@"\n' "$_c29realfind"
  } > "$TMP/c29-bin-find"
  _c29bin="$TMP/c29-bin"; mkdir -p "$_c29bin"
  mv "$TMP/c29-bin-find" "$_c29bin/find"; chmod +x "$_c29bin/find"
  _c29cwd="$TMP/c29-cwd"; mkdir -p "$_c29cwd"
  out="$(cd "$_c29cwd" && PATH="$_c29bin:$PATH" bash "$w/run-all.sh" 2>&1)"; rc=$?
  rm -rf "$_c29cwd" "$_c29bin" 2>/dev/null || true
  # kit issue #1121 (#1118 review finding #1): the AGGREGATE's own "Hermeticity: DEGRADED — ..."
  # line must name THIS guard specifically (the scanner), not the unreadable-directory guard's
  # reason. Isolate the aggregate line itself, same rationale as case 27 above.
  _c29agg_line="$(grep -E '^Hermeticity: DEGRADED' <<<"$out")"
  if [ "$rc" -ne 0 ] && grep -qF 'Hermeticity: DEGRADED' <<<"$out" && ! grep -qF 'Hermeticity violations' <<<"$out" \
     && grep -qF 'cwd scanner' <<<"$_c29agg_line" && ! grep -qF 'readable/traversable directory' <<<"$_c29agg_line"; then
    ok "hermeticity-scanner-degraded: a find that rejects -printf makes the guard DEGRADED with the scanner-failure reason (not a confident 0, not the unreadable-directory reason)"
  else no "hermeticity-scanner-degraded failed: rc=$rc :: $(grep -iF 'hermeticity' <<<"$out" | tr '\n' '|')"; fi
fi

# 30/31/32 — install-tests corpus present / empty / absent (kit issue #1126/#1144 review: no case
# pinned any of these three §7 states before this — the absent path only ran as a side effect of
# every OTHER case's SCRIPT_DIR/../../install/tests happening to resolve outside $TMP).

# 30 — present: install/tests exists with 1 real suite -> discovered, run, and counted.
w="$(newdir c30)"
mkfix_sh "$w/a.test.sh" 1 0 0
_c30_install="$(install_dir_for "$w")"
mkdir -p "$_c30_install"
mkfix_sh "$_c30_install/b.test.sh" 1 0 0
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] \
   && grep -qE 'Corpus: install tests \([^)]*\) = 1 suite\(s\)' <<<"$out" \
   && grep -qF 'Suites run:    2' <<<"$out" \
   && grep -qF 'Suites passed: 2' <<<"$out"; then
  ok "install-present: install/tests suite is discovered, run, and counted (corpus=1, suites run=2)"
else no "install-present failed: rc=$rc :: $(grep -E 'Corpus:|Suites run|Suites passed' <<<"$out" | tr '\n' '|')"; fi

# 31 — empty: install/tests exists but has 0 *.test.sh/*.test.mjs files -> "= 0", distinct from
# ABSENT-INPUT, and does NOT fail the run by itself (the toolbelt suite alone still passes it).
w="$(newdir c31)"
mkfix_sh "$w/a.test.sh" 1 0 0
_c31_install="$(install_dir_for "$w")"
mkdir -p "$_c31_install"
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] \
   && grep -qE 'Corpus: install tests \([^)]*\) = 0 suite\(s\)' <<<"$out" \
   && ! grep -qF 'ABSENT-INPUT' <<<"$out" \
   && grep -qF 'Suites run:    1' <<<"$out"; then
  ok "install-empty: install/tests exists with 0 suites -> corpus reports '= 0' (distinct from absent), run still succeeds"
else no "install-empty failed: rc=$rc :: $(grep -E 'Corpus:|Suites run|ABSENT' <<<"$out" | tr '\n' '|')"; fi

# 32 — absent: research-sdd/install/tests does not exist at all -> ABSENT-INPUT reported AND the
# run exits non-zero even though the only discovered (toolbelt) suite passed (kit issue #1144:
# a moved/renamed install corpus must fail the gate loudly, not silently pass on the toolbelt
# corpus alone — the opposite of case 31's legitimately-empty directory).
w="$(newdir c32)"
mkfix_sh "$w/a.test.sh" 1 0 0
# newdir() creates an empty install/tests sibling by default (see its own comment) — remove the
# whole research-sdd/install parent here so this case genuinely exercises ABSENT, not empty.
rm -rf "$(dirname "$(install_dir_for "$w")")"
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -ne 0 ] \
   && grep -qF 'Corpus: install tests — ABSENT-INPUT' <<<"$out" \
   && grep -qF 'Suites passed: 1' <<<"$out"; then
  ok "install-absent: research-sdd/install/tests missing -> ABSENT-INPUT reported, run exits non-zero despite the toolbelt suite passing"
else no "install-absent failed: rc=$rc :: $(grep -E 'Corpus:|ABSENT|Suites passed' <<<"$out" | tr '\n' '|')"; fi

# 33 — hermeticity-scanner-stderr-noise (kit issue #1142 review NIT, #1118 review NIT): a find
#      that SUCCEEDS (rc=0) but also prints a harmless warning to stderr must not have that
#      warning line misread as a phantom top-level cwd entry. Stubs find to print one stderr
#      line then delegate to the real find with all args unchanged, so the -printf TSV scan
#      itself still succeeds normally — only the extra stderr noise is new.
#      kit issue #1142 review round 3 (finding #5): the warning text used to be a CONSTANT
#      string, identical on every invocation — the baseline scan and every per-suite scan would
#      then capture the SAME text either way (stdout-only or the old buggy stdout+stderr
#      capture), so this case could not actually tell the two implementations apart; it would
#      have passed unchanged even with the pre-fix 2>&1 capture. The warning now includes a
#      changing value (a nanosecond timestamp, same technique Mutation 12 below already uses) so
#      a capture that merges stderr in would see a DIFFERENT line on every scan and misread it as
#      a new/modified top-level entry — only the stdout-only fix stays clean regardless.
_c33realfind="$(command -v find)"
if [ -z "$_c33realfind" ]; then
  ok "hermeticity-scanner-stderr-noise: SKIP — no real 'find' on PATH to build the stub from"
else
  w="$(newdir c33)"
  mkfix_sh "$w/a.test.sh" 1 0 0
  { printf '#!/usr/bin/env bash\n'
    printf 'echo "find: harmless warning $(date +%%s%%N) not an error" >&2\n'
    printf 'exec %s "$@"\n' "$_c33realfind"
  } > "$TMP/c33-bin-find"
  _c33bin="$TMP/c33-bin"; mkdir -p "$_c33bin"
  mv "$TMP/c33-bin-find" "$_c33bin/find"; chmod +x "$_c33bin/find"
  _c33cwd="$TMP/c33-cwd"; mkdir -p "$_c33cwd"
  out="$(cd "$_c33cwd" && PATH="$_c33bin:$PATH" bash "$w/run-all.sh" 2>&1)"; rc=$?
  rm -rf "$_c33cwd" "$_c33bin" 2>/dev/null || true
  if [ "$rc" -eq 0 ] && grep -qF 'Hermeticity violations (new/modified/removed top-level entries in caller cwd): 0' <<<"$out"; then
    ok "hermeticity-scanner-stderr-noise: a find stderr warning on an otherwise-successful scan is not misread as a phantom entry"
  else no "hermeticity-scanner-stderr-noise failed: rc=$rc :: $(grep -iF 'hermeticity' <<<"$out" | tr '\n' '|')"; fi
fi

# 34 — teeth-helper lint (kit issue #943): under --prove-teeth the aggregate names the suites that
#      HAVE teeth (banner or flag handling) but do not source tests/lib/mutant.sh, so hand-rolled
#      mutants cannot hide. A suite that mentions the helper, and a suite without teeth at all,
#      are NOT in that list; the line is informational and never changes the exit code.
w="$(newdir c34)"
mkfix_sh    "$w/nt.test.sh" 3 0 0            # no teeth at all -> own category, not this one
mkfix_teeth "$w/hand.test.sh"                # teeth, hand-rolled mutants
mkfix_teeth_nobanner "$w/handnb.test.sh"     # teeth without banner, hand-rolled
mkfix_teeth "$w/helped.test.sh"
printf '. "$HERE/lib/mutant.sh"\n' >> "$w/helped.test.sh"
out="$(bash "$w/run-all.sh" --prove-teeth 2>&1)"; rc=$?
_c34line="$(grep -F 'not using lib/mutant.sh' <<<"$out")"
if [ "$rc" -eq 0 ] && [ "$_c34line" = 'Suites with teeth not using lib/mutant.sh: 2 — [hand, handnb]' ]; then
  ok "teeth-helper lint: hand-rolled teeth suites named; helper users and no-teeth suites excluded; exit code unchanged"
else no "teeth-helper lint failed: rc=$rc :: line=[$_c34line]"; fi
# 34b — plain run (no --prove-teeth) prints no such line (teeth are not evaluated).
out="$(bash "$w/run-all.sh" 2>&1)"
if ! grep -qF 'not using lib/mutant.sh' <<<"$out"; then ok "teeth-helper lint: absent from a plain run"
else no "teeth-helper lint: line present without --prove-teeth"; fi
# 34c — all teeth suites use the helper -> explicit zero, not a missing line (absent != zero).
w="$(newdir c34c)"
mkfix_teeth "$w/helped.test.sh"
printf '. "$HERE/lib/mutant.sh"\n' >> "$w/helped.test.sh"
out="$(bash "$w/run-all.sh" --prove-teeth 2>&1)"
if grep -qF 'Suites with teeth not using lib/mutant.sh: 0 — []' <<<"$out"; then ok "teeth-helper lint: explicit zero when every teeth suite uses the helper"
else no "teeth-helper lint zero-state failed: $(grep -F 'lib/mutant.sh' <<<"$out" | tr '\n' '|')"; fi

# 34d — lint precision (kit issue #1299 item 5): a COMMENT that merely mentions the helper must not
#       satisfy the lint; only a real `.`/`source` line does. Indented and `source` forms count;
#       a comment that happens to contain `; . lib/mutant.sh` does not.
w="$(newdir c34d)"
mkfix_teeth "$w/cmt-only.test.sh"
printf '# shellcheck source=lib/mutant.sh\n# . "$HERE/lib/mutant.sh"\n# a; . "$HERE/lib/mutant.sh"\n' >> "$w/cmt-only.test.sh"
mkfix_teeth "$w/src-dot.test.sh";    printf '  . "$HERE/lib/mutant.sh"\n'      >> "$w/src-dot.test.sh"
mkfix_teeth "$w/src-word.test.sh";   printf 'source "$HERE/lib/mutant.sh"\n'   >> "$w/src-word.test.sh"
mkfix_teeth "$w/src-guard.test.sh";  printf '. "$HERE/lib/mutant.sh" || exit 2\n' >> "$w/src-guard.test.sh"
out="$(bash "$w/run-all.sh" --prove-teeth 2>&1)"
_c34dline="$(grep -F 'not using lib/mutant.sh' <<<"$out")"
if [ "$_c34dline" = 'Suites with teeth not using lib/mutant.sh: 1 — [cmt-only]' ]; then
  ok "teeth-helper lint precision: a comment mentioning the helper is NOT use; indented/source/guarded source lines are"
else no "teeth-helper lint precision failed: line=[$_c34dline]"; fi

# 34e — a LARGE suite that really sources the helper is not listed. Regression found by the full gate:
#       `grep -v | grep -q` under pipefail returns 141 (SIGPIPE to the producer) once the file exceeds
#       the pipe buffer, so every big helper-using suite was mislabelled as a non-user.
w="$(newdir c34e)"
mkfix_teeth "$w/big-helped.test.sh"
printf '. "$HERE/lib/mutant.sh"\n' >> "$w/big-helped.test.sh"
head -c 300000 /dev/zero | tr '\0' 'x' | fold -w 79 | sed 's/^/: filler /' >> "$w/big-helped.test.sh"
out="$(bash "$w/run-all.sh" --prove-teeth 2>&1)"
if grep -qF 'Suites with teeth not using lib/mutant.sh: 0 — []' <<<"$out"; then
  ok "teeth-helper lint: a large suite that sources the helper is not misreported (no SIGPIPE under pipefail)"
else no "teeth-helper lint large-suite failed: $(grep -F 'lib/mutant.sh' <<<"$out" | tr '\n' '|')"; fi

# 34f — lint recognition (kit issue #1299 review): one level of VAR=...lib/mutant.sh indirection
#       (mutant.test.sh uses LIB="${MUTANT_LIB:-$HERE/lib/mutant.sh}" + `. "$LIB"`), and the
#       `then . x` / `; . x` / `&& . x` prefixes, are USE. Not use: a source of a variable never
#       assigned the helper path, a variable assigned only in a comment, and a source line that
#       is just the body of a heredoc.
w="$(newdir c34f)"
mkfix_teeth "$w/via-var.test.sh";  printf 'LIB="${MUTANT_LIB:-$HERE/lib/mutant.sh}"\n. "$LIB"\n' >> "$w/via-var.test.sh"
mkfix_teeth "$w/via-brace.test.sh"; printf 'H=$HERE/lib/mutant.sh\nsource ${H}\n' >> "$w/via-brace.test.sh"
mkfix_teeth "$w/via-then.test.sh"; printf 'if true; then . "$HERE/lib/mutant.sh"; fi\n' >> "$w/via-then.test.sh"
mkfix_teeth "$w/via-and.test.sh";  printf '[ -f x ] && . "$HERE/lib/mutant.sh"\n' >> "$w/via-and.test.sh"
mkfix_teeth "$w/other-var.test.sh"; printf 'LIB=/usr/lib/other.sh\n. "$LIB"\n' >> "$w/other-var.test.sh"
mkfix_teeth "$w/cmt-var.test.sh";  printf '# LIB=$HERE/lib/mutant.sh\n. "$LIB"\n' >> "$w/cmt-var.test.sh"
mkfix_teeth "$w/heredoc.test.sh";  printf 'cat <<EOF\n. "$HERE/lib/mutant.sh"\nEOF\n' >> "$w/heredoc.test.sh"
out="$(bash "$w/run-all.sh" --prove-teeth 2>&1)"
_c34fline="$(grep -F 'not using lib/mutant.sh' <<<"$out")"
if [ "$_c34fline" = 'Suites with teeth not using lib/mutant.sh: 3 — [cmt-var, heredoc, other-var]' ]; then
  ok "teeth-helper lint recognition: VAR indirection and then/;/&& prefixes count; foreign var, comment-only assignment and heredoc body do not"
else no "teeth-helper lint recognition failed: line=[$_c34fline]"; fi

# 34g — lint recognition (kit issue #1647): a `<<` is a heredoc opener only in a command context.
#       An awk regex literal (ci-path-filter-coverage.test.sh), a quoted string and a `<<<` herestring
#       must not open a heredoc that hides the real source line after them. A real heredoc body still
#       hides its lines. A Python-bodied suite that builds mutants via `bash -c '. "$1/lib/mutant.sh" && ...'`
#       is helper use; a Python string that merely contains a source line (no `bash -c`) is not.
w="$(newdir c34g)"
mkfix_teeth "$w/awk-regex.test.sh"
printf '%s\n' "awk '/<<-?[[:space:]]*[\"\\047]?[A-Za-z_][A-Za-z0-9_]*[\"\\047]?/ { print }' f" '. "$HERE/lib/mutant.sh"' >> "$w/awk-regex.test.sh"
mkfix_teeth "$w/quoted.test.sh"
printf '%s\n' "printf '%s\\n' 'cat <<EOF'" '. "$HERE/lib/mutant.sh"' >> "$w/quoted.test.sh"
mkfix_teeth "$w/dq-quoted.test.sh"
printf '%s\n' 'echo "x <<EOF"' '. "$HERE/lib/mutant.sh"' >> "$w/dq-quoted.test.sh"
mkfix_teeth "$w/real-heredoc.test.sh"
printf '%s\n' "cat <<-'EOF'" '	. "$HERE/lib/mutant.sh"' '	EOF' >> "$w/real-heredoc.test.sh"
mkfix_teeth "$w/py-bash-c.test.sh"
printf '%s\n' "subprocess.run([\"bash\", \"-c\", '. \"\$1/lib/mutant.sh\" && mutant_chain t \"\$2\"', \"_\", d])" >> "$w/py-bash-c.test.sh"
# A real opener after an earlier quoted string stays an opener (quote STATE, not parity): a balanced
# "..." and an apostrophe inside "..." both precede a real <<'EOF' whose body must stay hidden.
mkfix_teeth "$w/bal-heredoc.test.sh"
printf '%s\n' "echo \"a\"; cat <<'EOF'" '. "$HERE/lib/mutant.sh"' 'EOF' >> "$w/bal-heredoc.test.sh"
mkfix_teeth "$w/apos-heredoc.test.sh"
printf '%s\n' "echo \"it's\"; cat <<'EOF'" '. "$HERE/lib/mutant.sh"' 'EOF' >> "$w/apos-heredoc.test.sh"
mkfix_teeth "$w/py-heredoc.test.sh"
printf '%s\n' "python3 - <<'PY'" "subprocess.run([\"bash\", \"-c\", '. \"\$1/lib/mutant.sh\" && mutant_chain t', \"_\"])" 'PY' >> "$w/py-heredoc.test.sh"
mkfix_teeth "$w/py-cmt.test.sh"
printf '%s\n' "python3 - <<'PY'" "# bash -c '. \"\$1/lib/mutant.sh\"'" 'PY' >> "$w/py-cmt.test.sh"
mkfix_teeth "$w/py-nobash.test.sh"
printf '%s\n' "x = '. \"\$1/lib/mutant.sh\" && mutant_chain t'" >> "$w/py-nobash.test.sh"
out="$(bash "$w/run-all.sh" --prove-teeth 2>&1)"
_c34gline="$(grep -F 'not using lib/mutant.sh' <<<"$out")"
if [ "$_c34gline" = 'Suites with teeth not using lib/mutant.sh: 5 — [apos-heredoc, bal-heredoc, py-cmt, py-nobash, real-heredoc]' ]; then
  ok "teeth-helper lint (#1647): awk-regex/quoted << open no heredoc; real heredoc still hides; bash -c python form counts, bare python string does not"
else no "teeth-helper lint #1647 failed: line=[$_c34gline]"; fi

# 35 — kit-tree hermeticity (kit issue #1156): the cwd guard cannot see a suite that writes INTO
#      the repo tree (the install suite wrote research-sdd-install.MUTANT*.sh next to its SUT).
#      The runner also snapshots research-sdd/ (resolved from its own location, never the cwd)
#      around each suite: a new, modified or removed file is a violation, attributed to the suite
#      that was running, and fails the run even though the suite itself passed.
w="$(newdir c35)"; _c35kit="${w%/toolbelt/tests}"
mkdir -p "$_c35kit/install"; printf 'original\n' > "$_c35kit/install/keep.sh"; printf 'doomed\n' > "$_c35kit/install/doomed.sh"
{ printf '#!/usr/bin/env bash\n'
  printf 'k="$(cd "$(dirname "$0")/../.." && pwd)"\n'
  printf 'printf x > "$k/install/leak.MUTANT.sh"\n'
  printf 'printf changed-content > "$k/install/keep.sh"\n'
  printf 'rm -f "$k/install/doomed.sh"\n'
  printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
} > "$w/a-leaky.test.sh"
mkfix_sh "$w/b-clean.test.sh" 1 0 0
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] \
   && grep -qF 'Kit-tree hermeticity violations (new/modified/removed files under research-sdd/): 3' <<<"$out" \
   && grep -qF 'a-leaky.test.sh leaked: install/leak.MUTANT.sh (new)' <<<"$out" \
   && grep -qF 'a-leaky.test.sh leaked: install/keep.sh (modified)' <<<"$out" \
   && grep -qF 'a-leaky.test.sh leaked: install/doomed.sh (removed)' <<<"$out" \
   && ! grep -qF 'b-clean.test.sh leaked' <<<"$out"; then
  ok "kit-tree hermeticity: new/modified/removed files under research-sdd/ named per suite, clean suite not blamed, run fails"
else no "kit-tree hermeticity failed: rc=$rc :: $(grep -iE 'kit-tree|leaked' <<<"$out" | tr '\n' '|')"; fi

# 35b — a clean batch reports an explicit zero (absent != zero) and exits 0.
w="$(newdir c35b)"; mkfix_sh "$w/a.test.sh" 1 0 0
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && grep -qF 'Kit-tree hermeticity violations (new/modified/removed files under research-sdd/): 0' <<<"$out"; then
  ok "kit-tree hermeticity: clean batch reports 0 violations, run exits 0"
else no "kit-tree hermeticity clean failed: rc=$rc :: $(grep -iF 'kit-tree' <<<"$out" | tr '\n' '|')"; fi

# 35d — noise that must NOT count (measured on the real tree): rewriting a file with IDENTICAL
#       bytes (new mtime) and python bytecode under __pycache__ are not violations; a same-length
#       change in content IS (hash, not size/mtime).
w="$(newdir c35d)"; _c35dkit="${w%/toolbelt/tests}"
mkdir -p "$_c35dkit/install"; printf 'same\n' > "$_c35dkit/install/fixture.bog"; printf 'aaaa\n' > "$_c35dkit/install/flip.sh"
{ printf '#!/usr/bin/env bash\n'
  printf 'k="$(cd "$(dirname "$0")/../.." && pwd)"\n'
  printf 'printf "same\\n" > "$k/install/fixture.bog"\n'
  printf 'mkdir -p "$k/install/__pycache__" && printf x > "$k/install/__pycache__/m.cpython-314.pyc"\n'
  printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
} > "$w/a-noise.test.sh"
{ printf '#!/usr/bin/env bash\n'
  printf 'k="$(cd "$(dirname "$0")/../.." && pwd)"\n'
  printf 'printf "bbbb\\n" > "$k/install/flip.sh"\n'
  printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
} > "$w/b-flip.test.sh"
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] \
   && grep -qF 'files under research-sdd/): 1' <<<"$out" \
   && grep -qF 'b-flip.test.sh leaked: install/flip.sh (modified)' <<<"$out" \
   && ! grep -qF 'a-noise.test.sh leaked' <<<"$out"; then
  ok "kit-tree hermeticity: identical-bytes rewrite and __pycache__ are ignored; a same-size content change is caught"
else no "kit-tree hermeticity noise failed: rc=$rc :: $(grep -iE 'kit-tree|leaked' <<<"$out" | tr '\n' '|')"; fi

# 35e — symlinks (kit issue #1299 item 7): the guard used `-type f`, so a symlink a suite created,
#       retargeted or removed under research-sdd/ was invisible. Links are tracked by path + target
#       (never followed), dangling ones included; an untouched link is not blamed.
w="$(newdir c35e)"; _c35ekit="${w%/toolbelt/tests}"
mkdir -p "$_c35ekit/install"; printf 'k\n' > "$_c35ekit/install/keep.sh"
ln -s keep.sh "$_c35ekit/install/stable.lnk"; ln -s keep.sh "$_c35ekit/install/retarget.lnk"; ln -s keep.sh "$_c35ekit/install/doomed.lnk"
{ printf '#!/usr/bin/env bash\n'
  printf 'k="$(cd "$(dirname "$0")/../.." && pwd)"\n'
  printf 'ln -s nowhere-dangling "$k/install/new.lnk"\n'
  printf 'ln -sfn elsewhere.sh "$k/install/retarget.lnk"\n'
  printf 'rm -f "$k/install/doomed.lnk"\n'
  printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
} > "$w/a-linky.test.sh"
mkfix_sh "$w/b-clean.test.sh" 1 0 0
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] \
   && grep -qF 'files under research-sdd/): 3' <<<"$out" \
   && grep -qF 'a-linky.test.sh leaked: install/new.lnk (new)' <<<"$out" \
   && grep -qF 'a-linky.test.sh leaked: install/retarget.lnk (modified)' <<<"$out" \
   && grep -qF 'a-linky.test.sh leaked: install/doomed.lnk (removed)' <<<"$out" \
   && ! grep -qF 'stable.lnk' <<<"$out" && ! grep -qF 'b-clean.test.sh leaked' <<<"$out"; then
  ok "kit-tree hermeticity: a new, retargeted (dangling too) and removed symlink under research-sdd/ is named; an untouched link is not"
else no "kit-tree symlink case failed: rc=$rc :: $(grep -iE 'kit-tree|leaked|lnk' <<<"$out" | tr '\n' '|')"; fi

# 35c — DEGRADED, never a confident 0: a scanner that fails ONLY on the kit-tree scan (the cwd scan
#       still works) must fail the run and say so with the kit-tree reason.
_c35realfind="$(command -v find)"
if [ -z "$_c35realfind" ]; then
  ok "kit-tree hermeticity degraded: SKIP — no real 'find' on PATH to build the stub from"
else
  w="$(newdir c35c)"; mkfix_sh "$w/a.test.sh" 1 0 0
  _c35bin="$TMP/c35c-bin"; mkdir -p "$_c35bin"
  { printf '#!/usr/bin/env bash\n'
    printf 'case "$*" in *sha1sum*) echo "find: simulated failure" >&2; exit 1;; esac\n'
    printf 'exec %s "$@"\n' "$_c35realfind"
  } > "$_c35bin/find"; chmod +x "$_c35bin/find"
  _c35cwd="$TMP/c35c-cwd"; mkdir -p "$_c35cwd"
  out="$(cd "$_c35cwd" && PATH="$_c35bin:$PATH" bash "$w/run-all.sh" 2>&1)"; rc=$?
  if [ "$rc" -eq 1 ] && grep -qF 'Kit-tree hermeticity: DEGRADED' <<<"$out"; then
    ok "kit-tree hermeticity degraded: a failing kit-tree scan is DEGRADED and fails the run (not a confident 0)"
  else no "kit-tree hermeticity degraded failed: rc=$rc :: $(grep -iE 'hermeticity' <<<"$out" | tr '\n' '|')"; fi
fi

# 36 — teeth-helper gate (kit issue #1299 item 4): under --require-teeth a hand-rolled teeth suite must
#      use lib/mutant.sh or carry a waiver in teeth-helper-waivers.txt next to the runner.
#      36a unwaived -> exit 1 and named; 36b waived -> exit 0, waived count + names on their own line.
w="$(newdir c36a)"
mkfix_teeth "$w/hand.test.sh"
mkfix_teeth "$w/helped.test.sh"; printf '. "$HERE/lib/mutant.sh"\n' >> "$w/helped.test.sh"
out="$(bash "$w/run-all.sh" --require-teeth 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] \
   && grep -qxF 'Suites with teeth not using lib/mutant.sh and not waived: 1 — [hand]' <<<"$out" \
   && grep -qxF 'Waived teeth-helper suites (teeth-helper-waivers.txt): 0 — []' <<<"$out"; then
  ok "teeth-helper gate: an unwaived hand-rolled teeth suite fails --require-teeth and is named"
else no "teeth-helper gate (unwaived) failed: rc=$rc :: $(grep -iE 'waive|lib/mutant' <<<"$out" | tr '\n' '|')"; fi
# 36a2 — the same fixture under plain --prove-teeth stays report-only (exit 0, no gate lines).
out="$(bash "$w/run-all.sh" --prove-teeth 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && ! grep -qF 'not waived' <<<"$out"; then ok "teeth-helper gate: --prove-teeth alone stays report-only"
else no "teeth-helper gate leaked into --prove-teeth: rc=$rc :: $(grep -iE 'waive' <<<"$out" | tr '\n' '|')"; fi
w="$(newdir c36b)"
mkfix_teeth "$w/hand.test.sh"; mkfix_teeth "$w/hand2.test.sh"
printf '# comment\n\nhand fixture is hand-rolled\n  hand2   second reason with spaces\n' > "$w/teeth-helper-waivers.txt"
out="$(bash "$w/run-all.sh" --require-teeth 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] \
   && grep -qxF 'Suites with teeth not using lib/mutant.sh and not waived: 0 — []' <<<"$out" \
   && grep -qxF 'Waived teeth-helper suites (teeth-helper-waivers.txt): 2 — [hand, hand2]' <<<"$out" \
   && grep -qF 'Stale teeth-helper waivers (suite uses the helper, has no teeth, or does not exist): 0 — []' <<<"$out"; then
  ok "teeth-helper gate: waived suites pass, are printed with count and names, comments/blank lines ignored"
else no "teeth-helper gate (waived) failed: rc=$rc :: $(grep -iE 'waive|lib/mutant' <<<"$out" | tr '\n' '|')"; fi

# 36c — STALE waivers fail loudly: a waived suite that now uses the helper, one with no teeth at
#       all, and one that no longer exists. Each is named; the run exits 1.
w="$(newdir c36c)"
mkfix_teeth "$w/helped.test.sh"; printf '. "$HERE/lib/mutant.sh"\n' >> "$w/helped.test.sh"
mkfix_sh "$w/noteeth.test.sh" 1 0 0
mkfix_teeth "$w/hand.test.sh"
printf 'helped now migrated\nnoteeth never had teeth\ngone deleted suite\nhand still waived\n' > "$w/teeth-helper-waivers.txt"
out="$(bash "$w/run-all.sh" --require-teeth 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] \
   && grep -qF 'Stale teeth-helper waivers (suite uses the helper, has no teeth, or does not exist): 3 — [gone, helped, noteeth]' <<<"$out"; then
  ok "teeth-helper gate: stale waivers (now helper user / no teeth / nonexistent suite) are named and fail the run"
else no "teeth-helper gate (stale) failed: rc=$rc :: $(grep -iE 'stale|waive' <<<"$out" | tr '\n' '|')"; fi

# 36d — a waiver line with no reason (and a bad suite name, and a duplicate) is invalid and fails.
w="$(newdir c36d)"
mkfix_teeth "$w/hand.test.sh"
printf 'hand\nbad/name reason\nhand first\nhand second\n' > "$w/teeth-helper-waivers.txt"
out="$(bash "$w/run-all.sh" --require-teeth 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] \
   && grep -qF 'Invalid teeth-helper waiver lines: 3 — [line 1: '"'hand'"' has no reason, line 2: bad suite name, line 4: '"'hand'"' waived twice]' <<<"$out"; then
  ok "teeth-helper gate: reason-less, badly named and duplicate waiver lines are reported and fail the run"
else no "teeth-helper gate (invalid) failed: rc=$rc :: $(grep -iE 'invalid|waive' <<<"$out" | tr '\n' '|')"; fi

# 36e — absent waiver file is absent-input, not a silent pass: said so; passes only when nothing needs a waiver.
w="$(newdir c36e)"
mkfix_teeth "$w/helped.test.sh"; printf '. "$HERE/lib/mutant.sh"\n' >> "$w/helped.test.sh"
out="$(bash "$w/run-all.sh" --require-teeth 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && grep -qF 'Teeth-helper waivers: ABSENT-INPUT' <<<"$out" \
   && grep -qxF 'Suites with teeth not using lib/mutant.sh and not waived: 0 — []' <<<"$out"; then
  ok "teeth-helper gate: an absent waiver file is reported as ABSENT-INPUT and passes only because nothing needs a waiver"
else no "teeth-helper gate (absent) failed: rc=$rc :: $(grep -iE 'waive' <<<"$out" | tr '\n' '|')"; fi
# 36f — a waiver path that is not a readable file (a directory) fails the run.
w="$(newdir c36f)"
mkfix_teeth "$w/helped.test.sh"; printf '. "$HERE/lib/mutant.sh"\n' >> "$w/helped.test.sh"
mkdir "$w/teeth-helper-waivers.txt"
out="$(bash "$w/run-all.sh" --require-teeth 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] && grep -qF 'Teeth-helper waivers: UNREADABLE' <<<"$out"; then
  ok "teeth-helper gate: an unreadable waiver path is reported as UNREADABLE and fails the run"
else no "teeth-helper gate (unreadable) failed: rc=$rc :: $(grep -iE 'waive' <<<"$out" | tr '\n' '|')"; fi
# 36g — a suite basename present in BOTH corpora makes a waiver ambiguous (one line would silently
#       cover both files): the gate reports it as an invalid entry and fails, never a quiet waiver.
w="$(newdir c36g)"
mkfix_teeth "$w/hand.test.sh"
mkdir -p "$(install_dir_for "$w")"; mkfix_teeth "$(install_dir_for "$w")/hand.test.sh"
printf 'hand covers one of them\n' > "$w/teeth-helper-waivers.txt"
out="$(bash "$w/run-all.sh" --require-teeth 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] && grep -qF "Invalid teeth-helper waiver lines: 1 — ['hand' is ambiguous" <<<"$out"; then
  ok "teeth-helper gate: a basename shared by both corpora is reported as ambiguous and fails the run"
else no "teeth-helper gate (basename collision) failed: rc=$rc :: $(grep -iE 'invalid|waive' <<<"$out" | tr '\n' '|')"; fi
# 36h — an UNWAIVED collision is reported on its own line, is not an Invalid waiver line, and still
#       fails via the 'not waived' count.
w="$(newdir c36h)"
mkfix_teeth "$w/hand.test.sh"
mkdir -p "$(install_dir_for "$w")"; mkfix_teeth "$(install_dir_for "$w")/hand.test.sh"
out="$(bash "$w/run-all.sh" --require-teeth 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] && grep -qxF 'Ambiguous teeth-helper suite names (both corpora): 1 — [hand]' <<<"$out" \
   && grep -qxF 'Invalid teeth-helper waiver lines: 0 — []' <<<"$out" \
   && grep -qF 'and not waived: 2 — [hand, hand]' <<<"$out"; then
  ok "teeth-helper gate: an unwaived shared basename is listed as ambiguous (not as an invalid waiver) and fails via 'not waived'"
else no "teeth-helper gate (unwaived collision) failed: rc=$rc :: $(grep -iE 'ambiguous|invalid|waive' <<<"$out" | tr '\n' '|')"; fi

# 37 — kit-tree guard gaps (kit issue #1299 item 7).
# 37a — dotfiles: a leak onto a dotfile/dot-directory under research-sdd/ is tracked like any file
#       (probe: `find` lists them; there is no shell glob in the scan to skip them).
w="$(newdir c37a)"; _c37akit="${w%/toolbelt/tests}"
mkdir -p "$_c37akit/install"; printf 'k\n' > "$_c37akit/.hidden-keep"
{ printf '#!/usr/bin/env bash\n'
  printf 'k="$(cd "$(dirname "$0")/../.." && pwd)"\n'
  printf 'printf x > "$k/.hidden-new"; mkdir -p "$k/.hdir" && printf x > "$k/.hdir/f"; rm -f "$k/.hidden-keep"\n'
  printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
} > "$w/a-dotty.test.sh"
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] \
   && grep -qF 'a-dotty.test.sh leaked: .hidden-new (new)' <<<"$out" \
   && grep -qF 'a-dotty.test.sh leaked: .hdir/f (new)' <<<"$out" \
   && grep -qF 'a-dotty.test.sh leaked: .hidden-keep (removed)' <<<"$out"; then
  ok "kit-tree hermeticity: dotfiles and dot-directories under research-sdd/ are tracked"
else no "kit-tree dotfile case failed: rc=$rc :: $(grep -iE 'kit-tree|leaked' <<<"$out" | tr '\n' '|')"; fi

# 37b — a chmod-000 file left under research-sdd/ makes the scan fail; the DEGRADED reason must NAME
#       the unreadable entry (a leftover/suite fault), not blame the scanner. Root ignores mode bits: SKIP.
if [ "$(id -u)" -eq 0 ]; then
  printf '  SKIP  %s (root ignores permission bits)\n' "kit-tree unreadable entry"
else
  # before any suite runs
  w="$(newdir c37b)"; _c37bkit="${w%/toolbelt/tests}"
  mkdir -p "$_c37bkit/install"; printf 's\n' > "$_c37bkit/install/locked.sh"
  LOCKED_FILES+=("$_c37bkit/install/locked.sh"); chmod 000 "$_c37bkit/install/locked.sh"
  mkfix_sh "$w/a.test.sh" 1 0 0
  out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?
  chmod 644 "$_c37bkit/install/locked.sh"
  _c37line="$(grep -E '^Kit-tree hermeticity: DEGRADED' <<<"$out")"
  if [ "$rc" -eq 1 ] && grep -qF 'unreadable entry under research-sdd/ before any suite ran: install/locked.sh' <<<"$_c37line" \
     && ! grep -qF "scanner ('find'" <<<"$_c37line"; then
    ok "kit-tree unreadable entry: a pre-existing chmod-000 file is named in the DEGRADED reason, not blamed on the scanner"
  else no "kit-tree unreadable (pre-existing) failed: rc=$rc :: $_c37line"; fi
  # created by a suite mid-run
  w="$(newdir c37c)"; _c37ckit="${w%/toolbelt/tests}"
  mkdir -p "$_c37ckit/install"; LOCKED_FILES+=("$_c37ckit/install/leftover.sh")
  { printf '#!/usr/bin/env bash\n'
    printf 'k="$(cd "$(dirname "$0")/../.." && pwd)"\n'
    printf 'printf s > "$k/install/leftover.sh"; chmod 000 "$k/install/leftover.sh"\n'
    printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
  } > "$w/a-locker.test.sh"
  mkfix_sh "$w/b-clean.test.sh" 1 0 0
  out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?
  chmod 644 "$_c37ckit/install/leftover.sh"
  _c37line="$(grep -E '^Kit-tree hermeticity: DEGRADED' <<<"$out")"
  if [ "$rc" -eq 1 ] && grep -qF 'unreadable entry under research-sdd/ after a-locker.test.sh: install/leftover.sh' <<<"$_c37line"; then
    ok "kit-tree unreadable entry: a chmod-000 file created by a suite is named with the suite, not blamed on the scanner"
  else no "kit-tree unreadable (mid-run) failed: rc=$rc :: $_c37line"; fi
fi

# --- Opt-in parallel mode (kit issue #1463): `-j N` ---------------------------------------------
# GNU parallel is needed for the batch cases; without it they SKIP (never a silent pass), and the
# flag-refusal and DEGRADED cases still run because they do not need it.
have_gnu_parallel=0
_pv="$(parallel --version 2>/dev/null)"   # captured, not piped into grep -m1 (SIGPIPE under pipefail)
case "$_pv" in *"GNU parallel"*) have_gnu_parallel=1 ;; esac
skip_j(){ printf '  SKIP  %s (GNU parallel not installed)\n' "$1"; }
# agg_norm — the aggregate block minus the lines that legitimately differ between serial and -j
# (the corpus path, the Parallel line); everything else must be byte-identical.
agg_norm(){ sed -n '/^AGGREGATE RESULT$/,$p' <<<"$1" | grep -v -e '^Corpus: toolbelt' -e '^Parallel:'; }

# mkbin_without <dir> <name>... — a PATH directory holding a symlink to EVERY executable found on the
# current PATH except the named ones (derived, not a hand-kept allowlist: a tool the runner later
# starts needing can never turn the case into a wrong-reason failure). Prints <dir>.
mkbin_without(){
  local d="$1"; shift; mkdir -p "$d"
  local pd f n x skip
  local IFS=:
  for pd in $PATH; do
    [ -d "$pd" ] || continue
    for f in "$pd"/*; do
      [ -x "$f" ] && [ -f "$f" ] || continue
      n="${f##*/}"; skip=0
      for x in "$@"; do [ "$n" = "$x" ] && skip=1; done
      [ "$skip" -eq 1 ] || [ -e "$d/$n" ] || ln -s "$f" "$d/$n"
    done
  done
  printf '%s' "$d"
}

# mkfix_leaky <file> — a suite that writes install/leak.MUTANT.sh in its kit tree and then sleeps 1s, so its
# -j run window brackets the write. Every attribution case builds its OWN copy (no cross-case fixture reuse).
mkfix_leaky(){
  { printf '#!/usr/bin/env bash\n'
    printf 'k="$(cd "$(dirname "$0")/../.." && pwd)"\n'
    printf 'printf x > "$k/install/leak.MUTANT.sh"\n'
    printf 'sleep 1\n'
    printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
  } > "$1"
}
# mkfix_late <file> — a suite that writes install/leak.MUTANT.sh about half a second into a wall-clock second and
# exits at once: with whole-second run windows the mtime then lies PAST the floored window end, so only the
# widened (1 s) tolerance can match it. Uses the absolute path of the real date (a PATH shim may fake %N).
mkfix_late(){
  { printf '#!/usr/bin/env bash\n'
    printf 'k="$(cd "$(dirname "$0")/../.." && pwd)"\n'
    printf 'n=$((10#$(%s +%%N))); d=$(( (1500000000 - n) %% 1000000000 ))\n' "$(command -v date)"
    printf 'sleep "0.$(printf "%%09d" "$d")"\n'
    printf 'printf x > "$k/install/leak.MUTANT.sh"\n'
    printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
  } > "$1"
}

# mkfix_slow <file> — a passing fixture that sleeps 1s; fails loudly when the edit did not apply, so a
# changed mkfix_sh shape cannot silently leave a fast fixture behind.
mkfix_slow(){
  mkfix_sh "$1" 1 0 0; sed -i 's/^exit 0$/sleep 1; exit 0/' "$1"
  grep -q '^sleep 1; exit 0$' "$1" || { echo "mkfix_slow: sed edit did not apply to $1" >&2; return 1; }
}

# j1 — refusals: bare -j, -j 0, -j 100%, non-numeric, above the cap are exit 2 with a named reason.
w="$(newdir j1)"; mkfix_sh "$w/a.test.sh" 1 0 0
_j1bad=""
for _a in "-j" "-j 0" "-j 100%" "-j abc" "-j 7" "-j 100" "--jobs" "-j -3"; do
  # shellcheck disable=SC2086
  out="$(bash "$w/run-all.sh" $_a 2>&1)"; rc=$?
  if [ "$rc" -ne 2 ] || ! grep -qF 'invalid -j value' <<<"$out"; then _j1bad="$_j1bad [$_a rc=$rc]"; fi
done
if [ -z "$_j1bad" ]; then ok "-j refusals: bare/0/100%/non-numeric/over-cap are exit 2 with 'invalid -j value'"
else no "-j refusals failed:$_j1bad"; fi

# j2 — -j parity: same fixtures, serial vs -j 3: identical aggregate (modulo the Parallel line),
#      same exit code, and the Parallel line is present only under -j.
if [ "$have_gnu_parallel" -eq 1 ]; then
  w="$(newdir j2)"
  mkfix_sh "$w/a.test.sh" 3 0 0; mkfix_sh "$w/b.test.sh" 1 1 1; mkfix_sh "$w/c.test.sh" 2 0 0
  mkfix_skip "$w/d.test.sh" dskip; mkfix_harness "$w/e.test.sh"
  sout="$(bash "$w/run-all.sh" 2>&1)"; src=$?
  pout="$(bash "$w/run-all.sh" -j 3 2>&1)"; prc=$?
  if [ "$src" -eq "$prc" ] && [ "$prc" -eq 1 ] \
     && [ "$(agg_norm "$sout")" = "$(agg_norm "$pout")" ] \
     && [ -n "$(agg_norm "$pout")" ] \
     && grep -qF 'Suites run:    5' <<<"$pout" \
     && grep -qF 'b.test.sh (exit 1)' <<<"$pout" \
     && grep -qF 'e.test.sh (HARNESS ERROR, exit 2)' <<<"$pout" \
     && grep -qF 'Parallel: -j 3' <<<"$pout" \
     && ! grep -qF 'Parallel:' <<<"$sout"; then
    ok "-j parity: aggregate identical to serial (rc $prc), 5 suites counted, failures named, Parallel line only under -j"
  else no "-j parity failed: src=$src prc=$prc :: $(diff <(agg_norm "$sout") <(agg_norm "$pout") | head -6 | tr '\n' '|')"; fi
else skip_j "-j parity"; fi

# j3 — replay order: suite banners appear in the serial (sorted) order even though they ran concurrently.
if [ "$have_gnu_parallel" -eq 1 ]; then
  w="$(newdir j3)"
  for n in a b c d; do mkfix_sh "$w/$n.test.sh" 1 0 0; done
  sed -i 's/^exit 0$/sleep 1; exit 0/' "$w/a.test.sh"   # a finishes last; replay must still list it first
  out="$(bash "$w/run-all.sh" -j 4 2>&1)"; rc=$?
  _order="$(grep '^>>> running:' <<<"$out" | tr '\n' ' ')"
  if [ "$rc" -eq 0 ] && [ "$_order" = ">>> running: a.test.sh >>> running: b.test.sh >>> running: c.test.sh >>> running: d.test.sh " ]; then
    ok "-j replay order: banners follow the sorted serial order"
  else no "-j replay order failed: rc=$rc order=[$_order]"; fi
else skip_j "-j replay order"; fi

# j4 — --prove-teeth is forwarded under -j, in either flag order.
if [ "$have_gnu_parallel" -eq 1 ]; then
  w="$(newdir j4)"
  { printf '#!/usr/bin/env bash\n'
    printf 'printf "%%s" "${1:-none}" > "%s/arg.txt"\n' "$w"
    printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
  } > "$w/rec.test.sh"
  bash "$w/run-all.sh" -j 2 --prove-teeth >/dev/null 2>&1; _a1="$(cat "$w/arg.txt")"
  rm -f "$w/arg.txt"
  bash "$w/run-all.sh" --prove-teeth -j2 >/dev/null 2>&1; _a2="$(cat "$w/arg.txt")"
  if [ "$_a1" = "--prove-teeth" ] && [ "$_a2" = "--prove-teeth" ]; then ok "-j forwards --prove-teeth to *.test.sh in both flag orders"
  else no "-j teeth forwarding failed: [$_a1] [$_a2]"; fi
else skip_j "-j teeth forwarding"; fi

# j5 — DEGRADED, never silent: -j without usable GNU parallel prints a typed line carrying the
#      CONCRETE reason (kit issue #1491 item 2) and still runs serially. Three distinct causes:
#      not on PATH, on PATH but not GNU, on PATH but `--version` fails.
w="$(newdir j5)"; mkfix_sh "$w/a.test.sh" 2 0 0; mkfix_sh "$w/b.test.sh" 1 0 0
_j5bin="$TMP/j5-bin"; mkdir -p "$_j5bin"
{ printf '#!/bin/sh\n'; printf 'echo "not the real thing"\n'; } > "$_j5bin/parallel"; chmod +x "$_j5bin/parallel"
_j5nobin="$(mkbin_without "$TMP/j5-nobin" parallel)"
_j5brk="$TMP/j5-brk"; mkdir -p "$_j5brk"
{ printf '#!/bin/sh\n'; printf 'exit 3\n'; } > "$_j5brk/parallel"; chmod +x "$_j5brk/parallel"
_j5bad=""
out="$(PATH="$_j5bin:$PATH" bash "$w/run-all.sh" -j 4 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] \
   && grep -qF 'DEGRADED — '"'parallel' on PATH ($_j5bin/parallel) is not GNU parallel" <<<"$out" \
   && grep -qF 'Parallel: DEGRADED' <<<"$out" \
   && ! grep -qF 'not on PATH' <<<"$out" \
   && grep -qF 'Suites passed: 2' <<<"$out" \
   && grep -qF 'Test cases passed: 3' <<<"$out"; then
  ok "-j degraded: non-GNU parallel -> DEGRADED names 'is not GNU parallel' (stderr + aggregate), serial run still counts every suite"
else no "-j degraded (non-GNU) failed: rc=$rc :: $(grep -iE 'degraded|Suites' <<<"$out" | tr '\n' '|')"; fi
out="$(PATH="$_j5brk:$PATH" bash "$w/run-all.sh" -j 4 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && grep -qF "but 'parallel --version' failed" <<<"$out" && grep -qF 'Suites passed: 2' <<<"$out"; then
  ok "-j degraded: parallel whose --version fails -> DEGRADED names the failing --version"
else no "-j degraded (--version fails) failed: rc=$rc :: $(grep -iE 'degraded' <<<"$out" | tr '\n' '|')"; fi
out="$(PATH="$_j5nobin" "$_j5nobin/bash" "$w/run-all.sh" -j 4 2>&1)"; rc=$?
if [ ! -x "$_j5nobin/bash" ] || [ -e "$_j5nobin/parallel" ]; then
  no "-j degraded (absent): control invalid — stripped PATH lacks bash or still has parallel"
elif [ "$rc" -eq 0 ] && grep -qF "DEGRADED — 'parallel' is not on PATH" <<<"$out" && grep -qF 'Parallel: DEGRADED' <<<"$out"; then
  ok "-j degraded: no parallel on PATH -> DEGRADED names 'not on PATH'"
else no "-j degraded (absent) failed: rc=$rc :: $(grep -iE 'degraded' <<<"$out" | tr '\n' '|')"; fi

# j6 — a leaking suite under -j is NAMED (kit issue #1491 item 1): the batch snapshot catches the
#      leak, then an automatic serial re-run attributes it to the suite whose run re-touches the
#      path. The clean suite is never blamed, and the run still fails.
if [ "$have_gnu_parallel" -eq 1 ]; then
  w="$(newdir j6)"; _j6kit="${w%/toolbelt/tests}"; mkdir -p "$_j6kit/install"
  { printf '#!/usr/bin/env bash\n'
    printf 'k="$(cd "$(dirname "$0")/../.." && pwd)"\n'
    printf 'printf x > "$k/install/leak.MUTANT.sh"\n'
    printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
  } > "$w/a-leaky.test.sh"
  mkfix_sh "$w/b-clean.test.sh" 1 0 0
  _j6cwd="$TMP/j6-cwd"; mkdir -p "$_j6cwd"
  out="$(cd "$_j6cwd" && bash "$w/run-all.sh" -j 2 2>&1)"; rc=$?
  if [ "$rc" -eq 1 ] \
     && grep -qF 'Kit-tree hermeticity violations (new/modified/removed files under research-sdd/): 1' <<<"$out" \
     && grep -qF 'a-leaky.test.sh leaked: install/leak.MUTANT.sh (new)' <<<"$out" \
     && ! grep -qF 'b-clean.test.sh leaked' <<<"$out" \
     && ! grep -qF -- '-j batch (offender unattributed' <<<"$out"; then
    ok "-j leak: a suite writing into research-sdd/ is named (serial attribution re-run), run fails"
  else no "-j leak failed: rc=$rc :: $(grep -iE 'kit-tree|leaked|batch' <<<"$out" | tr '\n' '|')"; fi
  # j9 — same for the caller-cwd guard.
  w="$(newdir j9)"
  { printf '#!/usr/bin/env bash\n'
    printf 'printf x > "%s/j9-leak.txt"\n' "$TMP/j9-cwd"
    printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
  } > "$w/a-cwdleak.test.sh"
  mkfix_sh "$w/b-clean.test.sh" 1 0 0
  _j9cwd="$TMP/j9-cwd"; mkdir -p "$_j9cwd"
  out="$(cd "$_j9cwd" && bash "$w/run-all.sh" -j 2 2>&1)"; rc=$?
  if [ "$rc" -eq 1 ] && grep -qF 'a-cwdleak.test.sh leaked: j9-leak.txt (new)' <<<"$out" && ! grep -qF 'b-clean.test.sh leaked' <<<"$out"; then
    ok "-j cwd leak: a suite dropping a file in the caller cwd is named, run fails"
  else no "-j cwd leak failed: rc=$rc :: $(grep -iE 'hermeticity|leaked' <<<"$out" | tr '\n' '|')"; fi
  # j10 — an unattributable leak (a removal; nothing to re-touch) still fails under the typed batch label.
  w="$(newdir j10)"; _j10kit="${w%/toolbelt/tests}"; mkdir -p "$_j10kit/install"; printf x > "$_j10kit/install/victim.sh"
  { printf '#!/usr/bin/env bash\n'
    printf 'k="$(cd "$(dirname "$0")/../.." && pwd)"\n'
    printf 'rm -f "$k/install/victim.sh"\n'
    printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
  } > "$w/a-rm.test.sh"
  _j10cwd="$TMP/j10-cwd"; mkdir -p "$_j10cwd"
  out="$(cd "$_j10cwd" && bash "$w/run-all.sh" -j 2 2>&1)"; rc=$?
  if [ "$rc" -eq 1 ] && grep -qF -- '-j batch (offender unattributed' <<<"$out" && grep -qF 'install/victim.sh (removed)' <<<"$out"; then
    ok "-j leak: an unattributable (removed) path keeps the typed batch label and still fails the run"
  else no "-j unattributable leak failed: rc=$rc :: $(grep -iE 'kit-tree|leaked' <<<"$out" | tr '\n' '|')"; fi
  # j11 — serial path unchanged: the same leaky fixture run WITHOUT -j names the suite directly,
  #       prints no Parallel line and never starts an attribution re-run.
  w="$(newdir j11)"; _j11kit="${w%/toolbelt/tests}"; mkdir -p "$_j11kit/install"
  { printf '#!/usr/bin/env bash\n'
    printf 'k="$(cd "$(dirname "$0")/../.." && pwd)"\n'
    printf 'printf x > "$k/install/leak.MUTANT.sh"\n'
    printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
  } > "$w/a-leaky.test.sh"
  _j11cwd="$TMP/j11-cwd"; mkdir -p "$_j11cwd"
  out="$(cd "$_j11cwd" && bash "$w/run-all.sh" 2>&1)"; rc=$?
  if [ "$rc" -eq 1 ] && grep -qF 'a-leaky.test.sh leaked: install/leak.MUTANT.sh (new)' <<<"$out" \
     && ! grep -qF 'attribution re-run' <<<"$out" && ! grep -qF 'Parallel:' <<<"$out"; then
    ok "serial path unchanged: leak named directly, no Parallel line, no attribution re-run"
  else no "serial path unchanged failed: rc=$rc :: $(grep -iE 'leaked|attribution|Parallel' <<<"$out" | tr '\n' '|')"; fi
  # j12 — bound (kit issue #1491 review R4/R3-002): only the suites whose run window held the leak's
  #       mtime are re-run — never the whole corpus.
  w="$(newdir j12)"; _j12kit="${w%/toolbelt/tests}"; mkdir -p "$_j12kit/install"
  mkfix_leaky "$w/a-leaky.test.sh"
  mkfix_slow "$w/b-slow.test.sh" || no "-j attribution bound: fixture build failed"
  for n in c1 c2 c3 c4; do mkfix_sh "$w/$n.test.sh" 1 0 0; done
  _j12cwd="$TMP/j12-cwd"; mkdir -p "$_j12cwd"; _j12err="$TMP/j12.err"
  out="$(cd "$_j12cwd" && bash "$w/run-all.sh" -j 2 2>"$_j12err")"; rc=$?
  _j12n="$(grep -c 'attribution re-run:' "$_j12err")"
  if [ "$rc" -eq 1 ] && [ "$_j12n" -le 2 ] && [ "$_j12n" -ge 1 ] \
     && ! grep -qE 'attribution re-run: c[0-9]' "$_j12err" \
     && grep -qF 'a-leaky.test.sh leaked: install/leak.MUTANT.sh (new)' <<<"$out" \
     && grep -qE '^Attribution: re-ran [12] candidate suite\(s\) of 6' <<<"$out"; then
    ok "-j attribution is bounded: $_j12n candidate suite(s) of 6 re-run, the Attribution line states the bound"
  else _j12diag="$(cat "$_j12err"; printf '%s\n' "$out")"
    no "-j attribution bound failed: rc=$rc n=$_j12n :: $(grep -E 'attribution|Attribution|leaked' <<<"$_j12diag" | tr '\n' '|')"; fi
  # j13 — a missing stat is a typed DEGRADED attribution, not a silent batch label.
  w="$(newdir j13)"; _j13kit="${w%/toolbelt/tests}"; mkdir -p "$_j13kit/install"
  mkfix_leaky "$w/a-leaky.test.sh"
  mkfix_sh "$w/b-clean.test.sh" 1 0 0
  _j13bin="$(mkbin_without "$TMP/j13-bin" stat)"; _j13cwd="$TMP/j13-cwd"; mkdir -p "$_j13cwd"
  out="$(cd "$_j13cwd" && PATH="$_j13bin" "$_j13bin/bash" "$w/run-all.sh" -j 2 2>&1)"; rc=$?
  if [ -e "$_j13bin/stat" ] || [ ! -e "$_j13bin/parallel" ]; then no "-j stat-less: control invalid (stat present or parallel missing in the stripped PATH)"
  elif [ "$rc" -eq 1 ] && grep -qE '^Attribution: DEGRADED \(neither' <<<"$out" && grep -qF -- '-j batch (offender unattributed' <<<"$out"; then
    ok "-j stat-less: attribution is a typed DEGRADED line and the leak keeps the batch label (run fails)"
  else no "-j stat-less failed: rc=$rc :: $(grep -iE 'attribution|leaked|degraded' <<<"$out" | tr '\n' '|')"; fi
  # j14 — a suite that REWRITES the leaked path with different bytes but restores its mtime is still
  #       named (the signature is mtime AND content hash).
  w="$(newdir j14)"; _j14kit="${w%/toolbelt/tests}"; mkdir -p "$_j14kit/install"
  { printf '#!/usr/bin/env bash\n'
    printf 'k="$(cd "$(dirname "$0")/../.." && pwd)"; f="$k/install/leak.MUTANT.sh"\n'
    printf 'm="$(stat -c %%y "$f" 2>/dev/null)"\n'
    printf 'printf "%%s" "$RANDOM$RANDOM$(date +%%N)" > "$f"\n'
    printf '[ -n "$m" ] && touch -d "$m" "$f"\n'
    printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
  } > "$w/a-restore.test.sh"
  mkfix_sh "$w/b-clean.test.sh" 1 0 0
  _j14cwd="$TMP/j14-cwd"; mkdir -p "$_j14cwd"
  out="$(cd "$_j14cwd" && bash "$w/run-all.sh" -j 2 2>&1)"; rc=$?
  if [ "$rc" -eq 1 ] && grep -qF 'a-restore.test.sh leaked: install/leak.MUTANT.sh (new)' <<<"$out"; then
    ok "-j attribution: a suite that rewrites the path and restores its mtime is named via the content hash"
  else no "-j restored-mtime failed: rc=$rc :: $(grep -iE 'attribution|leaked' <<<"$out" | tr '\n' '|')"; fi
  # j15 — an invalid RUN_ALL_ATTRIBUTION_TIMEOUT (not a positive integer) must not make `timeout` fail
  #       every re-run silently: it is a typed Attribution line and the default is used (kit issue #1536).
  w="$(newdir j15)"; _j15kit="${w%/toolbelt/tests}"; mkdir -p "$_j15kit/install"
  mkfix_leaky "$w/a-leaky.test.sh"
  mkfix_sh "$w/b-clean.test.sh" 1 0 0
  _j15cwd="$TMP/j15-cwd"; mkdir -p "$_j15cwd"
  out="$(cd "$_j15cwd" && RUN_ALL_ATTRIBUTION_TIMEOUT=abc bash "$w/run-all.sh" -j 2 2>&1)"; rc=$?
  if [ "$rc" -eq 1 ] && grep -qF "Attribution: RUN_ALL_ATTRIBUTION_TIMEOUT='abc' is not a positive integer; using 600" <<<"$out" \
     && grep -qF 'a-leaky.test.sh leaked: install/leak.MUTANT.sh (new)' <<<"$out"; then
    ok "-j attribution: an invalid RUN_ALL_ATTRIBUTION_TIMEOUT is a typed line, the default applies and the offender is still named"
  else no "-j invalid timeout failed: rc=$rc :: $(grep -iE 'attribution|leaked' <<<"$out" | tr '\n' '|')"; fi
  # j16 — a `date` without %N (BSD/macOS prints a literal N) must not kill the run windows: the worker
  #       falls back to whole seconds and the match tolerance widens to a second.
  w="$(newdir j16)"; _j16kit="${w%/toolbelt/tests}"; mkdir -p "$_j16kit/install"
  mkfix_leaky "$w/a-leaky.test.sh"
  mkfix_sh "$w/b-clean.test.sh" 1 0 0
  _j16cwd="$TMP/j16-cwd"; mkdir -p "$_j16cwd"; _j16bin="$TMP/j16-bin"; mkdir -p "$_j16bin"
  { printf '#!/bin/sh\n'
    printf 'case "$*" in *%%N*) echo "$(%s +%%s).N"; exit 0 ;; esac\n' "$(command -v date)"
    printf 'exec %s "$@"\n' "$(command -v date)"
  } > "$_j16bin/date"; chmod +x "$_j16bin/date"
  out="$(cd "$_j16cwd" && PATH="$_j16bin:$PATH" bash "$w/run-all.sh" -j 2 2>&1)"; rc=$?
  if [ "$rc" -eq 1 ] && grep -qF 'a-leaky.test.sh leaked: install/leak.MUTANT.sh (new)' <<<"$out" \
     && ! grep -qF 'no suite run window' <<<"$out"; then
    ok "-j attribution: a date without %N falls back to whole-second windows and the offender is still named"
  else no "-j no-%N date failed: rc=$rc :: $(grep -iE 'attribution|leaked' <<<"$out" | tr '\n' '|')"; fi
  # j17 — the 1 s window widening has teeth: a write ~0.5 s into the LAST second of a whole-second window
  #       (date without %N) lies past the floored end and is matched only by the coarse tolerance.
  w="$(newdir j17)"; _j17kit="${w%/toolbelt/tests}"; mkdir -p "$_j17kit/install"
  mkfix_late "$w/a-late.test.sh"; mkfix_sh "$w/b-clean.test.sh" 1 0 0
  _j17cwd="$TMP/j17-cwd"; mkdir -p "$_j17cwd"
  out="$(cd "$_j17cwd" && PATH="$_j16bin:$PATH" bash "$w/run-all.sh" -j 2 2>&1)"; rc=$?
  if [ "$rc" -eq 1 ] && grep -qF 'a-late.test.sh leaked: install/leak.MUTANT.sh (new)' <<<"$out"; then
    ok "-j attribution: a late write in a whole-second window is matched by the widened tolerance"
  else no "-j late write failed: rc=$rc :: $(grep -iE 'attribution|leaked' <<<"$out" | tr '\n' '|')"; fi
else skip_j "-j leak attribution (j6/j9/j10/j11/j12/j13/j14/j15/j16/j17)"; fi

# j8 — progress: under -j every suite emits a stderr "started" and "done ... rc=N" line while it runs,
#      so a hung suite (started, never done) is nameable; the aggregate block is unaffected.
if [ "$have_gnu_parallel" -eq 1 ]; then
  w="$(newdir j8)"; mkfix_sh "$w/a.test.sh" 1 0 0; mkfix_sh "$w/b.test.sh" 1 1 1
  errf="$TMP/j8.err"; bash "$w/run-all.sh" -j 2 >/dev/null 2>"$errf"; rc=$?
  if [ "$rc" -eq 1 ] \
     && grep -qF 'run-all.sh: -j started: a.test.sh' "$errf" && grep -qF 'run-all.sh: -j done: a.test.sh rc=0' "$errf" \
     && grep -qF 'run-all.sh: -j started: b.test.sh' "$errf" && grep -qF 'run-all.sh: -j done: b.test.sh rc=1' "$errf"; then
    ok "-j progress: per-suite started/done(rc) lines on stderr"
  else no "-j progress failed: rc=$rc :: $(tr '\n' '|' < "$errf" | cut -c1-300)"; fi
else skip_j "-j progress"; fi

# j7 — no silent zero: a suite whose worker dies before recording its exit code is named as failed
#      and the result-count mismatch is reported (never read as "nothing failed").
if [ "$have_gnu_parallel" -eq 1 ]; then
  w="$(newdir j7)"
  { printf '#!/usr/bin/env bash\n'
    printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
    printf 'kill -9 "$PPID"\n'
  } > "$w/dies.test.sh"
  mkfix_sh "$w/fine.test.sh" 1 0 0
  out="$(bash "$w/run-all.sh" -j 2 2>&1)"; rc=$?
  if [ "$rc" -eq 1 ] \
     && grep -qF 'recorded 1 result(s) for 2 suite(s)' <<<"$out" \
     && grep -qF 'dies.test.sh (exit 127)' <<<"$out" \
     && grep -qF 'Suites run:    2' <<<"$out"; then
    ok "-j no-silent-zero: a worker that never recorded a result is a named failure plus a count-mismatch line"
  else no "-j no-silent-zero failed: rc=$rc :: $(grep -iE 'recorded|dies|Suites' <<<"$out" | tr '\n' '|')"; fi
else skip_j "-j no-silent-zero"; fi

# --- Per-run TMPDIR root (kit issue #1277 slice 3) ---------------------------------------------
# run-all creates ONE temp root per run (under the caller's TMPDIR), exports TMPDIR to a per-suite
# subdir, removes the root on EXIT, and reports entries a suite left in its subdir:
# `TMPDIR leftovers: N — [suite: count]` (N = total entries; report-only, exit 1 only under
# --require-clean-tmp). 38* run serial, 38j* the same under -j.
# tmpfix_leak <file> <n> [dot] — a suite that leaves <n> entries in its TMPDIR (dot-names when 'dot').
tmpfix_leak(){
  { printf '#!/usr/bin/env bash\n'
    printf 'echo "TMPDIR_SEEN=$TMPDIR"\n'
    if [ "${3:-}" = dot ]; then printf 'for i in $(seq 1 %s); do : > "$TMPDIR/.left$i"; done\n' "$2"
    else printf 'for i in $(seq 1 %s); do mktemp "$TMPDIR/left.XXXXXX" >/dev/null; done\n' "$2"; fi
    printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
  } > "$1"
}
tmpfix_clean(){ # file — uses its TMPDIR and cleans up after itself
  { printf '#!/usr/bin/env bash\n'
    printf 'echo "TMPDIR_SEEN=$TMPDIR"\n'
    printf 'd="$(mktemp -d)"; [ -n "$d" ] && [ -d "$d" ] || exit 3\n'
    printf ': > "$d/x"; rm -rf "$d"\n'
    printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
  } > "$1"
}
# 38a — each suite sees its OWN TMPDIR under the caller's TMPDIR; clean suites report 0 and the whole
#       root is gone afterwards (nothing of ours left in the caller's TMPDIR).
w="$(newdir c38a)"; _c38root="$TMP/c38a-calltmp"; mkdir -p "$_c38root"
tmpfix_clean "$w/a.test.sh"; tmpfix_clean "$w/b.test.sh"
out="$(TMPDIR="$_c38root" bash "$w/run-all.sh" 2>&1)"; rc=$?
_seen_a="$(grep -m1 'TMPDIR_SEEN=' <<<"$out")"; _seen_n="$(grep -c 'TMPDIR_SEEN=' <<<"$out")"
_seen_u="$(grep 'TMPDIR_SEEN=' <<<"$out" | sort -u | wc -l)"
if [ "$rc" -eq 0 ] && [ "$_seen_n" -eq 2 ] && [ "$_seen_u" -eq 2 ] \
   && grep -q "TMPDIR_SEEN=$_c38root/" <<<"$out" \
   && grep -qF 'TMPDIR leftovers: 0 — []' <<<"$out" \
   && [ -z "$(ls -A "$_c38root")" ]; then
  ok "tmpdir-root: each suite gets its own TMPDIR under the caller's, clean suites report 0, the root is removed on exit"
else no "tmpdir-root failed: rc=$rc seen=[$_seen_a] uniq=$_seen_u left=[$(ls -A "$_c38root" | tr '\n' ' ')] :: $(grep -F 'TMPDIR leftovers' <<<"$out")"; fi
# 38b — a leaking suite is named with its entry count (dotfiles included); the clean one is not;
#       report-only (exit 0); the root is still removed.
w="$(newdir c38b)"; _c38root="$TMP/c38b-calltmp"; mkdir -p "$_c38root"
tmpfix_leak "$w/a-leaky.test.sh" 2; tmpfix_leak "$w/b-dot.test.sh" 1 dot; tmpfix_clean "$w/c-clean.test.sh"
out="$(TMPDIR="$_c38root" bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] \
   && grep -qF 'TMPDIR leftovers: 3 — [a-leaky.test.sh: 2, b-dot.test.sh: 1]' <<<"$out" \
   && [ -z "$(ls -A "$_c38root")" ]; then
  ok "tmpdir-leftovers: a leaking suite is named with its entry count (dotfiles counted); report-only; root still removed"
else no "tmpdir-leftovers failed: rc=$rc left=[$(ls -A "$_c38root" | tr '\n' ' ')] :: $(grep -F 'TMPDIR leftovers' <<<"$out")"; fi
# 38c — --require-clean-tmp: a leak fails the run (exit 1), a clean run still passes, usage names it.
out="$(TMPDIR="$_c38root" bash "$w/run-all.sh" --require-clean-tmp 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] && grep -qF 'TMPDIR leftovers: 3 — ' <<<"$out"; then
  ok "tmpdir-leftovers: --require-clean-tmp turns a leak into exit 1"
else no "tmpdir --require-clean-tmp (leak) failed: rc=$rc :: $(grep -F 'TMPDIR leftovers' <<<"$out")"; fi
w="$(newdir c38c)"; tmpfix_clean "$w/a.test.sh"
out="$(TMPDIR="$_c38root" bash "$w/run-all.sh" --require-clean-tmp 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && grep -qF 'TMPDIR leftovers: 0 — []' <<<"$out"; then
  ok "tmpdir-leftovers: --require-clean-tmp on a clean run exits 0"
else no "tmpdir --require-clean-tmp (clean) failed: rc=$rc"; fi
out="$(bash "$w/run-all.sh" --bogus-flag 2>&1)"; rc=$?
if [ "$rc" -eq 2 ] && grep -qF -- '--require-clean-tmp' <<<"$out"; then
  ok "tmpdir-leftovers: the usage text documents --require-clean-tmp"
else no "usage text failed: rc=$rc :: $out"; fi
# 38d — an unremovable leftover (chmod 000 dir inside the suite's TMPDIR) is still counted and the root
#       is still cleaned. Root ignores mode bits: SKIP.
if [ "$(id -u)" -eq 0 ]; then
  printf '  SKIP  %s (root ignores permission bits)\n' "tmpdir-unreadable-leftover"
else
  w="$(newdir c38d)"; _c38root="$TMP/c38d-calltmp"; mkdir -p "$_c38root"
  { printf '#!/usr/bin/env bash\n'
    printf 'mkdir "$TMPDIR/locked"; : > "$TMPDIR/locked/f"; chmod 000 "$TMPDIR/locked"\n'
    printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
  } > "$w/a-locker.test.sh"
  out="$(TMPDIR="$_c38root" bash "$w/run-all.sh" 2>&1)"; rc=$?
  if [ "$rc" -eq 0 ] && grep -qF 'TMPDIR leftovers: 1 — [a-locker.test.sh: 1]' <<<"$out" && [ -z "$(ls -A "$_c38root")" ]; then
    ok "tmpdir-unreadable-leftover: a chmod-000 leftover is counted against the suite and the root is still removed"
  else no "tmpdir unreadable leftover failed: rc=$rc left=[$(ls -A "$_c38root" | tr '\n' ' ')] :: $(grep -F 'TMPDIR leftovers' <<<"$out")"; fi
  chmod -R u+rwX "$_c38root" 2>/dev/null || true
fi
# 38j — the same under -j: per-suite attribution comes for free (separate subdirs); the root and
#       PAR_DIR are both removed; the aggregate line matches serial.
if [ "$have_gnu_parallel" -eq 1 ]; then
  w="$(newdir c38j)"; _c38root="$TMP/c38j-calltmp"; mkdir -p "$_c38root"
  tmpfix_leak "$w/a-leaky.test.sh" 2; tmpfix_clean "$w/b-clean.test.sh"
  out="$(TMPDIR="$_c38root" bash "$w/run-all.sh" -j 2 2>&1)"; rc=$?
  _sout="$(TMPDIR="$_c38root" bash "$w/run-all.sh" 2>&1)"
  if [ "$rc" -eq 0 ] \
     && grep -qF 'TMPDIR leftovers: 2 — [a-leaky.test.sh: 2]' <<<"$out" \
     && [ "$(grep -F 'TMPDIR leftovers' <<<"$out")" = "$(grep -F 'TMPDIR leftovers' <<<"$_sout")" ] \
     && [ -z "$(ls -A "$_c38root")" ]; then
    ok "-j tmpdir: the leaking suite is named under -j, matches the serial line, root and PAR_DIR removed"
  else no "-j tmpdir failed: rc=$rc left=[$(ls -A "$_c38root" | tr '\n' ' ')] :: $(grep -F 'TMPDIR leftovers' <<<"$out")"; fi
  out="$(TMPDIR="$_c38root" bash "$w/run-all.sh" -j 2 --require-clean-tmp 2>&1)"; rc=$?
  if [ "$rc" -eq 1 ]; then ok "-j tmpdir: --require-clean-tmp fails the run under -j too"
  else no "-j tmpdir --require-clean-tmp failed: rc=$rc"; fi
else skip_j "-j tmpdir"; fi

# --- Default rsdd root (kit issue #2164) -------------------------------------------------------
# The VM/Docker tools fall back to the host root /tmp/rsdd (no TMPDIR covers it). run-all snapshots
# its entry names around every suite and folds NEW entries into the `TMPDIR leftovers` line as
# `suite: n (in <root>)`. RUN_ALL_DEFAULT_RSDD_ROOT points the fixtures at a private root so no case
# ever touches the real /tmp/rsdd. 38r* run serial, 38rj the same under -j.
# rsddfix_leak <file> <n> — a suite that creates <n> entries in the (possibly absent) default root.
rsddfix_leak(){
  { printf '#!/usr/bin/env bash\n'
    printf 'mkdir -p "$RUN_ALL_DEFAULT_RSDD_ROOT"\n'
    printf 'for i in $(seq 1 %s); do mktemp "$RUN_ALL_DEFAULT_RSDD_ROOT/rsdd-run.XXXXXX" >/dev/null; done\n' "$2"
    printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
  } > "$1"
}
# 38r — a suite writing to the default root is NAMED with its count; a clean neighbour is not;
#       entries that PRE-EXISTED are not blamed; a later suite is not re-blamed (roll-forward);
#       report-only (rc 0) and --require-clean-tmp turns it into exit 1.
w="$(newdir c38r)"; _c38root="$TMP/c38r-calltmp"; mkdir -p "$_c38root"; _c38rr="$TMP/c38r-rsdd"
mkdir -p "$_c38rr"; : > "$_c38rr/pre-existing"
rsddfix_leak "$w/a-rsdd.test.sh" 2; tmpfix_clean "$w/b-clean.test.sh"
out="$(TMPDIR="$_c38root" RUN_ALL_DEFAULT_RSDD_ROOT="$_c38rr" bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && grep -qF "TMPDIR leftovers: 2 — [a-rsdd.test.sh: 2 (in $_c38rr)]" <<<"$out" \
   && [ -z "$(ls -A "$_c38root")" ]; then
  ok "rsdd-default-root: a suite writing to the default root is named with its new-entry count (pre-existing entry and clean neighbour not blamed); report-only"
else no "rsdd-default-root failed: rc=$rc :: $(grep -F 'TMPDIR leftovers' <<<"$out")"; fi
rm -rf "$_c38rr"; mkdir -p "$_c38rr"
out="$(TMPDIR="$_c38root" RUN_ALL_DEFAULT_RSDD_ROOT="$_c38rr" bash "$w/run-all.sh" --require-clean-tmp 2>&1)"; rc=$?
if [ "$rc" -eq 1 ]; then ok "rsdd-default-root: --require-clean-tmp turns a default-root leak into exit 1"
else no "rsdd-default-root --require-clean-tmp failed: rc=$rc :: $(grep -F 'TMPDIR leftovers' <<<"$out")"; fi
# 38r2 — the root ABSENT before the run (a fresh runner) and created by the suite is still caught.
w="$(newdir c38r2)"; _c38rr="$TMP/c38r2-absent-rsdd"; rm -rf "$_c38rr"
rsddfix_leak "$w/a-rsdd.test.sh" 1
out="$(TMPDIR="$_c38root" RUN_ALL_DEFAULT_RSDD_ROOT="$_c38rr" bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && grep -qF "TMPDIR leftovers: 1 — [a-rsdd.test.sh: 1 (in $_c38rr)]" <<<"$out"; then
  ok "rsdd-default-root-absent: a root absent before the run and created by a suite is caught (absent baseline = empty)"
else no "rsdd-default-root-absent failed: rc=$rc :: $(grep -F 'TMPDIR leftovers' <<<"$out")"; fi
# 38r3 — a clean run with an untouched (absent) root stays `0 — []`.
w="$(newdir c38r3)"; tmpfix_clean "$w/a.test.sh"; rm -rf "$_c38rr"
out="$(TMPDIR="$_c38root" RUN_ALL_DEFAULT_RSDD_ROOT="$_c38rr" bash "$w/run-all.sh" --require-clean-tmp 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && grep -qF 'TMPDIR leftovers: 0 — []' <<<"$out"; then ok "rsdd-default-root-clean: a run that never touches the root reports 0 and passes --require-clean-tmp"
else no "rsdd-default-root-clean failed: rc=$rc :: $(grep -F 'TMPDIR leftovers' <<<"$out")"; fi
# 38r5 — a suite that REMOVES an entry it did not create (names-only diff) is named too: `removed n`.
w="$(newdir c38r5)"; _c38rr="$TMP/c38r5-rsdd"; rm -rf "$_c38rr"; mkdir -p "$_c38rr"; : > "$_c38rr/theirs"
{ printf '#!/usr/bin/env bash\nrm -f "$RUN_ALL_DEFAULT_RSDD_ROOT/theirs"\necho "== 1 passed %s 0 failed =="\n' "$MID"; } > "$w/a-rm.test.sh"
out="$(TMPDIR="$_c38root" RUN_ALL_DEFAULT_RSDD_ROOT="$_c38rr" bash "$w/run-all.sh" --require-clean-tmp 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] && grep -qF "TMPDIR leftovers: 1 — [a-rm.test.sh: removed 1 (in $_c38rr)]" <<<"$out"; then
  ok "rsdd-default-root-removed: a suite deleting a pre-existing entry is named (removed n) and fails --require-clean-tmp"
else no "rsdd-default-root-removed failed: rc=$rc :: $(grep -F 'TMPDIR leftovers' <<<"$out")"; fi
# 38r4 — a root that EXISTS but cannot be scanned is a typed scan failure, never a confident 0.
if [ "$(id -u)" -eq 0 ]; then
  printf '  SKIP  %s (root ignores permission bits)\n' "rsdd-default-root-unreadable"
else
  w="$(newdir c38r4)"; tmpfix_clean "$w/a.test.sh"; _c38rr="$TMP/c38r4-rsdd"; mkdir -p "$_c38rr"; chmod 000 "$_c38rr"
  out="$(TMPDIR="$_c38root" RUN_ALL_DEFAULT_RSDD_ROOT="$_c38rr" bash "$w/run-all.sh" --require-clean-tmp 2>&1)"; rc=$?
  chmod 755 "$_c38rr"
  if [ "$rc" -eq 1 ] && grep -qF 'TMPDIR scan: DEGRADED' <<<"$out" && grep -qF 'default rsdd root' <<<"$out"; then
    ok "rsdd-default-root-unreadable: an unscannable root is a typed DEGRADED scan failure (exit 1 under --require-clean-tmp), not a 0"
  else no "rsdd-default-root-unreadable failed: rc=$rc :: $(grep -F 'TMPDIR' <<<"$out")"; fi
fi
# 38rj — under -j the batch is checked once and carries the batch label (no per-suite attribution).
if [ "$have_gnu_parallel" -eq 1 ]; then
  w="$(newdir c38rj)"; _c38rr="$TMP/c38rj-rsdd"; mkdir -p "$_c38rr"
  rsddfix_leak "$w/a-rsdd.test.sh" 2; tmpfix_clean "$w/b-clean.test.sh"
  out="$(TMPDIR="$_c38root" RUN_ALL_DEFAULT_RSDD_ROOT="$_c38rr" bash "$w/run-all.sh" -j 2 2>&1)"; rc=$?
  _c38rj_line="$(grep -F 'TMPDIR leftovers: 2 — ' <<<"$out")"
  if [ "$rc" -eq 0 ] && grep -qF -- "-j batch (default rsdd root: per-suite attribution not attempted)" <<<"$_c38rj_line" \
     && ! grep -qF 'offender unattributed' <<<"$_c38rj_line" && grep -qF "(in $_c38rr)" <<<"$_c38rj_line"; then
    ok "-j rsdd-default-root: a leak into the default root is counted once for the batch under -j"
  else no "-j rsdd-default-root failed: rc=$rc :: $(grep -F 'TMPDIR leftovers' <<<"$out")"; fi
else skip_j "-j rsdd-default-root"; fi
# 38f — a suite that removes its OWN TMPDIR (absent != error) is 0 leftovers for that suite: no DEGRADED,
#       the other suites' counts survive, --require-clean-tmp passes when nothing is left. A leak next to
#       it is still named. Serial and -j.
w="$(newdir c38f)"; _c38root="$TMP/c38f-calltmp"; mkdir -p "$_c38root"
{ printf '#!/usr/bin/env bash\n'; printf 'rm -rf "$TMPDIR"\n'; printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"; } > "$w/a-rmtmp.test.sh"
out="$(TMPDIR="$_c38root" bash "$w/run-all.sh" --require-clean-tmp 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && grep -qF 'TMPDIR leftovers: 0 — []' <<<"$out" && ! grep -qF 'DEGRADED' <<<"$out"; then
  ok "tmpdir-removed: a suite that removes its own TMPDIR is 0 leftovers, not DEGRADED; --require-clean-tmp passes"
else no "tmpdir removed failed: rc=$rc :: $(grep -E 'TMPDIR|DEGRADED' <<<"$out" | tr '\n' '|')"; fi
tmpfix_leak "$w/b-leaky.test.sh" 2
out="$(TMPDIR="$_c38root" bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && grep -qF 'TMPDIR leftovers: 2 — [b-leaky.test.sh: 2]' <<<"$out" && ! grep -qF 'DEGRADED' <<<"$out"; then
  ok "tmpdir-removed: the removed-TMPDIR suite does not wipe a neighbour's leftover count"
else no "tmpdir removed (neighbour) failed: rc=$rc :: $(grep -E 'TMPDIR|DEGRADED' <<<"$out" | tr '\n' '|')"; fi
if [ "$have_gnu_parallel" -eq 1 ]; then
  out="$(TMPDIR="$_c38root" bash "$w/run-all.sh" -j 2 2>&1)"; rc=$?
  if [ "$rc" -eq 0 ] && grep -qF 'TMPDIR leftovers: 2 — [b-leaky.test.sh: 2]' <<<"$out" && ! grep -qF 'DEGRADED' <<<"$out"; then
    ok "-j tmpdir-removed: same under -j"
  else no "-j tmpdir removed failed: rc=$rc :: $(grep -E 'TMPDIR|DEGRADED' <<<"$out" | tr '\n' '|')"; fi
else skip_j "-j tmpdir-removed"; fi
# 38g — creating ONE suite's subdir fails (root succeeded): that suite is reported in the DEGRADED scan
#       line, NOT as 0 leftovers, and --require-clean-tmp exits 1; the other suite's count survives.
#       The shim fails only `mkdir` of a path ending in /2 (the second suite's subdir). Serial and -j.
w="$(newdir c38g)"; _c38root="$TMP/c38g-calltmp"; mkdir -p "$_c38root"
tmpfix_clean "$w/a-first.test.sh"; tmpfix_clean "$w/b-second.test.sh"
_c38gbin="$TMP/c38g-bin"; mkdir -p "$_c38gbin"
{ printf '#!/bin/sh\n'; printf 'case "$*" in */2) exit 1 ;; esac\n'; printf 'exec %s "$@"\n' "$(command -v mkdir)"; } > "$_c38gbin/mkdir"; chmod +x "$_c38gbin/mkdir"
out="$(PATH="$_c38gbin:$PATH" TMPDIR="$_c38root" bash "$w/run-all.sh" 2>&1)"; rc=$?
PATH="$_c38gbin:$PATH" TMPDIR="$_c38root" bash "$w/run-all.sh" --require-clean-tmp >/dev/null 2>&1; rc2=$?
_c38gl="$(grep -F 'TMPDIR scan: DEGRADED' <<<"$out")"
if [ "$rc" -eq 0 ] && [ "$rc2" -eq 1 ] && grep -qF 'TMPDIR leftovers: 0 — []' <<<"$out" \
   && [[ "$_c38gl" == *'created for [b-second.test.sh]'* ]]; then
  ok "tmpdir-create-failed: a suite whose TMPDIR subdir could not be created is DEGRADED by name, not a confident 0; --require-clean-tmp fails"
else no "tmpdir create-failed failed: rc=$rc rc2=$rc2 :: $(grep -E 'TMPDIR' <<<"$out" | tr '\n' '|')"; fi
if [ "$have_gnu_parallel" -eq 1 ]; then
  out="$(PATH="$_c38gbin:$PATH" TMPDIR="$_c38root" bash "$w/run-all.sh" -j 2 2>&1)"; rc=$?
  PATH="$_c38gbin:$PATH" TMPDIR="$_c38root" bash "$w/run-all.sh" -j 2 --require-clean-tmp >/dev/null 2>&1; rc2=$?
  _c38gl="$(grep -F 'TMPDIR scan: DEGRADED' <<<"$out")"
  if [ "$rc" -eq 0 ] && [ "$rc2" -eq 1 ] && [[ "$_c38gl" == *'created for [b-second.test.sh]'* ]]; then
    ok "-j tmpdir-create-failed: the worker's creation failure is recorded and named under -j"
  else no "-j tmpdir create-failed failed: rc=$rc rc2=$rc2 :: $(grep -E 'TMPDIR' <<<"$out" | tr '\n' '|')"; fi
else skip_j "-j tmpdir-create-failed"; fi
# 38h — an inherited PAR_DIR (generic env name) must NEVER be removed by a serial run: the cleanup
#       only removes a dir this run created.
w="$(newdir c38h)"; mkfix_sh "$w/a.test.sh" 1 0 0
_c38hsent="$TMP/c38h-sentinel"; mkdir -p "$_c38hsent"; : > "$_c38hsent/keep"
out="$(PAR_DIR="$_c38hsent" bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && [ -f "$_c38hsent/keep" ]; then
  ok "tmpdir-par-dir-env: an inherited PAR_DIR survives a serial run (only run-created dirs are removed)"
else no "inherited PAR_DIR was removed or run failed: rc=$rc"; fi
# 38i — a NODE suite gets the per-suite TMPDIR too and its leftover is counted (the node branch is a
#       separate command line from the bash one). SKIP (typed) when node is absent.
if command -v node >/dev/null 2>&1; then
  w="$(newdir c38i)"; _c38root="$TMP/c38i-calltmp"; mkdir -p "$_c38root"
  { printf "import fs from 'node:fs';\n"
    printf "console.log('TMPDIR_SEEN=' + process.env.TMPDIR);\n"
    printf "fs.writeFileSync(process.env.TMPDIR + '/leftover', 'x');\n"
    printf "console.log('== 1 passed %s 0 failed ==');\n" "$MID"
  } > "$w/n.test.mjs"
  out="$(TMPDIR="$_c38root" bash "$w/run-all.sh" 2>&1)"; rc=$?
  if [ "$rc" -eq 0 ] && grep -q "TMPDIR_SEEN=$_c38root/" <<<"$out" && grep -qF 'TMPDIR leftovers: 1 — [n.test.mjs: 1]' <<<"$out"; then
    ok "tmpdir-node: a node suite runs in its own TMPDIR and its leftover is counted"
  else no "tmpdir node failed: rc=$rc :: $(grep -E 'TMPDIR' <<<"$out" | tr '\n' '|')"; fi
else printf '  SKIP  %s (node not installed)\n' "tmpdir-node"; fi
# 38e — DEGRADED, never a confident 0: when the per-run root cannot be created (a `mktemp -d` that
#       fails; plain `mktemp` still works) the runner says so, still runs the suites, and
#       --require-clean-tmp fails the run.
w="$(newdir c38e)"; mkfix_sh "$w/a.test.sh" 1 0 0
_c38ebin="$TMP/c38e-bin"; mkdir -p "$_c38ebin"
{ printf '#!/bin/sh\n'
  printf 'for a in "$@"; do [ "$a" = "-d" ] && exit 1; done\n'
  printf 'exec %s "$@"\n' "$(command -v mktemp)"
} > "$_c38ebin/mktemp"; chmod +x "$_c38ebin/mktemp"
out="$(PATH="$_c38ebin:$PATH" bash "$w/run-all.sh" 2>&1)"; rc=$?
PATH="$_c38ebin:$PATH" bash "$w/run-all.sh" --require-clean-tmp >/dev/null 2>&1; rc2=$?
if [ "$rc" -eq 0 ] && grep -qF 'TMPDIR leftovers: DEGRADED — ' <<<"$out" && grep -qF 'Suites run:    1' <<<"$out" && [ "$rc2" -eq 1 ]; then
  ok "tmpdir-degraded: an uncreatable per-run root is DEGRADED (not a confident 0); --require-clean-tmp fails it"
else no "tmpdir degraded failed: rc=$rc rc2=$rc2 :: $(grep -F 'TMPDIR leftovers' <<<"$out")"; fi

# 38k — the DEGRADED scan line names ONLY the clauses that apply (kit issue #1645): creation failures alone
#       must not print 'could not scan the TMPDIR of []', scan failures alone must not print the
#       creation clause.
w="$(newdir c38k)"; _c38root="$TMP/c38k-calltmp"; mkdir -p "$_c38root"
tmpfix_clean "$w/a-first.test.sh"; tmpfix_clean "$w/b-second.test.sh"
out="$(PATH="$_c38gbin:$PATH" TMPDIR="$_c38root" bash "$w/run-all.sh" 2>&1)"; rc=$?
_c38kl="$(grep -F 'TMPDIR scan: DEGRADED' <<<"$out")"
if [[ "$_c38kl" == *'created for [b-second.test.sh]'* ]] && [[ "$_c38kl" != *'could not scan'* ]]; then
  ok "tmpdir-degraded-clauses: a creation failure alone prints only the creation clause"
else no "tmpdir degraded clauses (create only) failed: [$_c38kl]"; fi
if [ "$(id -u)" -eq 0 ]; then
  printf '  SKIP  %s (root ignores permission bits)\n' "tmpdir-degraded-clauses (scan only)"
else
  w="$(newdir c38k2)"; _c38root="$TMP/c38k2-calltmp"; mkdir -p "$_c38root"
  { printf '#!/usr/bin/env bash\n'; printf 'chmod 000 "$TMPDIR"\n'; printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"; } > "$w/a-shut.test.sh"
  out="$(TMPDIR="$_c38root" bash "$w/run-all.sh" 2>&1)"; rc=$?
  _c38kl="$(grep -F 'TMPDIR scan: DEGRADED' <<<"$out")"
  if [[ "$_c38kl" == *'scan the TMPDIR of [a-shut.test.sh]'* ]] && [[ "$_c38kl" != *'could not be created'* ]]; then
    ok "tmpdir-degraded-clauses: a scan failure alone prints only the scan clause"
  else no "tmpdir degraded clauses (scan only) failed: rc=$rc [$_c38kl]"; fi
  chmod -R u+rwX "$_c38root" 2>/dev/null || true
fi
# 38l — a leftover whose NAME contains a newline is ONE entry (kit issue #1645): `find | wc -l` counted two.
w="$(newdir c38l)"; _c38root="$TMP/c38l-calltmp"; mkdir -p "$_c38root"
{ printf '#!/usr/bin/env bash\n'; printf 'touch "$TMPDIR/a\nb"\n'; printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"; } > "$w/x.test.sh"
out="$(TMPDIR="$_c38root" bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && grep -qF 'TMPDIR leftovers: 1 — [x.test.sh: 1]' <<<"$out"; then
  ok "tmpdir-newline-name: a leftover with a newline in its name counts as one entry"
else no "tmpdir newline name failed: rc=$rc :: $(grep -F 'TMPDIR leftovers' <<<"$out")"; fi
# 38m — --keep-tmp (kit issue #1645): the per-run root is NOT removed on exit and its path is printed as
#       `TMPDIR kept: <path>` so the debugging leftovers survive; without the flag nothing is kept.
w="$(newdir c38m)"; _c38root="$TMP/c38m-calltmp"; mkdir -p "$_c38root"
tmpfix_leak "$w/a-leaky.test.sh" 2
out="$(TMPDIR="$_c38root" bash "$w/run-all.sh" --keep-tmp 2>&1)"; rc=$?
_c38mp="$(sed -n 's/^TMPDIR kept: //p' <<<"$out")"
# S: the root is also named on stderr as soon as it exists, so an interrupted run still names it.
_c38early="$(sed -n 's/^run-all.sh: --keep-tmp: per-run TMPDIR root kept at //p' <<<"$out")"
if [ -n "$_c38mp" ] && [ "$_c38early" = "$_c38mp" ]; then ok "tmpdir-keep: the kept root is named on stderr at creation time too"
else no "tmpdir --keep-tmp early line failed: early=[$_c38early] kept=[$_c38mp]"; fi
if [ "$rc" -eq 0 ] && [ -n "$_c38mp" ] && [ -d "$_c38mp" ] && [ -n "$(ls -A "$_c38mp/1" 2>/dev/null)" ] \
   && [[ "$_c38mp" == "$_c38root"/* ]]; then
  ok "tmpdir-keep: --keep-tmp keeps the root, prints its path, and the suite's leftovers are inside"
else no "tmpdir --keep-tmp failed: rc=$rc kept=[$_c38mp] :: $(grep -F 'TMPDIR' <<<"$out" | tr '\n' '|')"; fi
rm -rf "$_c38root"; mkdir -p "$_c38root"
out="$(TMPDIR="$_c38root" bash "$w/run-all.sh" 2>&1)"
if ! grep -qF 'TMPDIR kept' <<<"$out" && [ -z "$(ls -A "$_c38root")" ]; then
  ok "tmpdir-keep: without --keep-tmp no 'TMPDIR kept' line and the root is removed"
else no "tmpdir default cleanup changed: [$(ls -A "$_c38root" | tr '\n' ' ')]"; fi
# The uncreatable-root run executes the suites on the CALLER's TMPDIR, so point it at a throwaway one:
# the leaking fixture would otherwise leave its entries in the test's own TMPDIR.
out="$(PATH="$_c38ebin:$PATH" TMPDIR="$_c38root" bash "$w/run-all.sh" --keep-tmp 2>&1)"; rc=$?
if grep -qF 'TMPDIR kept: none' <<<"$out"; then
  ok "tmpdir-keep: --keep-tmp with an uncreatable root says nothing was kept (typed, not silent)"
else no "tmpdir --keep-tmp (no root) failed: rc=$rc :: $(grep -F 'TMPDIR' <<<"$out" | tr '\n' '|')"; fi
out="$(bash "$w/run-all.sh" --bogus-flag 2>&1)"
if grep -qF -- '--keep-tmp' <<<"$out"; then ok "tmpdir-keep: the usage text documents --keep-tmp"
else no "usage text lacks --keep-tmp :: $out"; fi

# NEGATIVE CONTROL — neuter the runner's PIPESTATUS capture; a failing fixture must then FALSE-PASS
# (runner exits 0). If it does, our exit-code assertions (cases 2/3/6) have real teeth.
if [ "${1:-}" = "--prove-teeth" ]; then
  echo "-- teeth: neuter run-all.sh's PIPESTATUS capture (rc=0); a failing fixture must FALSE-PASS --"
  w="$(mut_workdir teeth)"
  # Force every suite's captured exit code to 0, regardless of what the suite actually returned.
  sed 's#rc=${PIPESTATUS\[0\]}#rc=0#g' "$SUT" > "$w/run-all.sh"
  mkfix_sh "$w/ok.test.sh"  1 0 0
  mkfix_sh "$w/bad.test.sh" 0 1 1
  bash "$w/run-all.sh" >/dev/null 2>&1; mrc=$?
  if [ "$mrc" -eq 0 ]; then ok "teeth: PIPESTATUS-neutered mutant reports green despite a failing fixture → exit-code teeth real"
  else no "teeth: mutant still failed (rc=$mrc) — PIPESTATUS mutation not exercised (THEATER)"; fi
  # Mutation 2: neuter the unparsed-summary guard → malformed/no-summary fixtures must FALSE-PASS.
  echo "-- teeth: neuter unparsed guard (elif false); malformed+no-summary must FALSE-PASS --"
  w="$(mut_workdir teeth-unparsed)"
  sed 's/elif \[\[ -z "\$parsed_line" \]\]; then/elif false; then/' "$SUT" > "$w/run-all.sh"
  { printf '#!/usr/bin/env bash\n'
    printf 'echo "== 3 passed / 2 failed =="\n'
    printf 'exit 0\n'
  } > "$w/malformed.test.sh"
  { printf '#!/usr/bin/env bash\n'
    printf 'echo "some output but no summary"\n'
    printf 'exit 0\n'
  } > "$w/nosummary.test.sh"
  bash "$w/run-all.sh" >/dev/null 2>&1; mrc=$?
  if [ "$mrc" -eq 0 ]; then
    ok "teeth-unparsed: neutered guard lets malformed+no-summary FALSE-PASS → guard has real teeth"
  else
    no "teeth-unparsed: mutant still failed (rc=$mrc) — guard mutation not exercised (THEATER)"
  fi
  # Mutation 3: neuter total_skipped counter → C13 per-test-skip aggregation teeth.
  echo "-- teeth: zero-out total_skipped counter; per-test skip count must not show 1 --"
  w="$(mut_workdir teeth-skip)"
  sed 's/total_skipped=\$((total_skipped + 1))/: # neutered/' "$SUT" > "$w/run-all.sh"
  { printf '#!/usr/bin/env bash\n'
    printf 'echo "  SKIP  T5: skip me"\n'
    printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
    printf 'exit 0\n'
  } > "$w/skip.test.sh"
  sout="$(bash "$w/run-all.sh" 2>&1)"
  if ! grep -qF 'Test cases skipped: 1' <<<"$sout"; then
    ok "teeth-skip: neutered counter does not report 1 skipped → per-test-skip teeth real"
  else
    no "teeth-skip: neutered counter still shows 1 skipped — aggregation teeth absent (THEATER)"
  fi
  # Mutation 4: neuter the zero-case branch and execute the same oracle as C18.
  echo "-- teeth: neuter zero-case guard; the C18 behavioral oracle must go RED --"
  w="$(mut_workdir teeth-zero)"
  zero_anchor='  elif [[ -n "$parsed_line" && "$rc" -eq 0 && "$s_passed" -eq 0 && "$s_failed" -eq 0 ]]; then'
  zero_anchor_count="$(grep -Fxc -- "$zero_anchor" "$SUT")"
  sed 's#  elif \[\[ -n "$parsed_line" && "$rc" -eq 0 && "$s_passed" -eq 0 && "$s_failed" -eq 0 \]\]; then#  elif { : > "$SCRIPT_DIR/zero-mutant-executed"; false; }; then#' "$SUT" > "$w/run-all.sh"
  if [ "$zero_anchor_count" -ne 1 ]; then
    no "teeth-zero: mutation anchor cardinality=$zero_anchor_count (want exactly 1)"
  elif cmp -s "$SUT" "$w/run-all.sh"; then
    no "teeth-zero: mutation was a byte-identical no-op"
  elif zero_case_oracle "$w/run-all.sh" "$w"; then
    no "teeth-zero: neutered guard still satisfies zero-case oracle (THEATER)"
  elif [ ! -f "$w/zero-mutant-executed" ]; then
    no "teeth-zero: mutant predicate was not executed"
  else
    ok "teeth-zero: anchor=1, bytes changed, mutant executed, same zero-case oracle went RED"
  fi
  # Mutation 5: neuter --require-teeth exit-1 via SENTINEL; a no-teeth fixture must
  #             then exit 0 under --require-teeth, proving the exit path has real teeth.
  echo "-- teeth: neuter SENTINEL-REQUIRE-TEETH-EXIT; require-teeth must no longer exit 1 --"
  w="$(mut_workdir teeth-require)"
  sentinel5='  # SENTINEL-REQUIRE-TEETH-EXIT'
  sentinel5_count="$(grep -Fc "$sentinel5" "$SUT")"
  sed '/SENTINEL-REQUIRE-TEETH-EXIT/{n;s/if \[\[ -n "\$REQUIRE_TEETH" \]\]/if false/}' "$SUT" > "$w/run-all.sh"
  if [ "$sentinel5_count" -ne 1 ]; then
    no "teeth-require: SENTINEL-REQUIRE-TEETH-EXIT not found exactly once (count=$sentinel5_count)"
  elif cmp -s "$SUT" "$w/run-all.sh"; then
    no "teeth-require: require-teeth mutation was a byte-identical no-op"
  else
    mkfix_sh    "$w/nt.test.sh" 3 0 0
    mkfix_teeth "$w/wt.test.sh"; printf '. "$HERE/lib/mutant.sh"\n' >> "$w/wt.test.sh"   # helper user: only the no-teeth gate may bite
    bash "$w/run-all.sh" --require-teeth >/dev/null 2>&1; mrc=$?
    if [ "$mrc" -eq 0 ]; then
      ok "teeth-require: neutered exit guard exits 0 despite no-teeth suite → exit path has real teeth"
    else
      no "teeth-require: mutant still exited $mrc — require-teeth exit mutation not exercised (THEATER)"
    fi
  fi
  # Mutation 6: silence SENTINEL-NO-TEETH-BANNER; the "Suites without teeth:" line must
  #             disappear, proving the banner output path has real teeth.
  echo "-- teeth: silence SENTINEL-NO-TEETH-BANNER; 'Suites without teeth:' must vanish --"
  w="$(mut_workdir teeth-banner)"
  sentinel6='  # SENTINEL-NO-TEETH-BANNER'
  sentinel6_count="$(grep -Fc "$sentinel6" "$SUT")"
  sed '/SENTINEL-NO-TEETH-BANNER/{n;s/echo "Suites without teeth:/: # silenced # echo "Suites without teeth:/}' "$SUT" > "$w/run-all.sh"
  if [ "$sentinel6_count" -ne 1 ]; then
    no "teeth-banner: SENTINEL-NO-TEETH-BANNER not found exactly once (count=$sentinel6_count)"
  elif cmp -s "$SUT" "$w/run-all.sh"; then
    no "teeth-banner: banner silence mutation was a byte-identical no-op"
  else
    mkfix_sh    "$w/nt.test.sh" 3 0 0
    mkfix_teeth "$w/wt.test.sh"
    mout="$(bash "$w/run-all.sh" --prove-teeth 2>&1)"
    if ! grep -qF 'Suites without teeth:' <<<"$mout"; then
      ok "teeth-banner: silenced banner absent from output → banner output has real teeth"
    else
      no "teeth-banner: banner still present after silencing → banner output teeth absent (THEATER)"
    fi
  fi
  # Mutation 7 (kit issue #1032): neuter SENTINEL-HERMETICITY-CHECK's detection condition;
  # a suite that leaks a stray top-level cwd file must then FALSE-PASS (runner exits 0, 0
  # violations), proving the hermeticity guard has real teeth. RDD suggestion (#1118 review):
  # confirm the leaky fixture actually CREATED its stray file before trusting a FALSE-PASS as
  # evidence of the mutation — a fixture that silently failed to leak would also read as a
  # false-pass, but for the wrong reason.
  echo "-- teeth: neuter SENTINEL-HERMETICITY-CHECK; a leaked stray file must FALSE-PASS --"
  w="$(mut_workdir teeth-hermeticity)"
  sentinel7='  # SENTINEL-HERMETICITY-CHECK'
  sentinel7_count="$(grep -Fc "$sentinel7" "$SUT")"
  sed '/SENTINEL-HERMETICITY-CHECK/{n;s/if \[\[ "\$HERMETICITY_DEGRADED" -eq 0 \]\]; then/if false; then/}' "$SUT" > "$w/run-all.sh"
  if [ "$sentinel7_count" -ne 1 ]; then
    no "teeth-hermeticity: SENTINEL-HERMETICITY-CHECK not found exactly once (count=$sentinel7_count)"
  elif cmp -s "$SUT" "$w/run-all.sh"; then
    no "teeth-hermeticity: detection-condition mutation was a byte-identical no-op"
  else
    mkfix_sh "$w/clean.test.sh" 2 0 0
    { printf '#!/usr/bin/env bash\n'
      printf 'echo oops > stray-teeth.txt\n'
      printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
      printf 'exit 0\n'
    } > "$w/leaky.test.sh"
    _teeth_hv_cwd="$TMP/teeth-hermeticity-cwd"; mkdir -p "$_teeth_hv_cwd"
    mout="$(cd "$_teeth_hv_cwd" && bash "$w/run-all.sh" 2>&1)"; mrc=$?
    _teeth_hv_leaked="$([ -e "$_teeth_hv_cwd/stray-teeth.txt" ] && echo yes || echo no)"
    rm -f "$_teeth_hv_cwd/stray-teeth.txt" 2>/dev/null || true
    if [ "$_teeth_hv_leaked" != yes ]; then
      no "teeth-hermeticity: fixture never created stray-teeth.txt — FALSE-PASS would prove nothing"
    elif [ "$mrc" -eq 0 ] && grep -qF 'Hermeticity violations (new/modified/removed top-level entries in caller cwd): 0' <<<"$mout"; then
      ok "teeth-hermeticity: fixture confirmed to have leaked, neutered detection condition FALSE-PASSES it → hermeticity guard has real teeth"
    else
      no "teeth-hermeticity: mutant still caught the confirmed leak (rc=$mrc) — detection-condition mutation not exercised (THEATER)"
    fi
  fi

  # Mutation 8 (kit issue #1118 review, MEDIUM finding #1): neuter
  # SENTINEL-HERMETICITY-ROLLFORWARD — without it, a suite running AFTER a leak is re-blamed
  # for the SAME stray entry (still "new"/"modified" against the stale baseline), inflating the
  # violation count. z-clean.test.sh (sorts after leaky.test.sh, does nothing itself) must then
  # be wrongly named, and the count must exceed 1 — the exact defect case 23 exists to catch.
  echo "-- teeth: neuter SENTINEL-HERMETICITY-ROLLFORWARD; a later clean suite must be re-blamed --"
  w="$(mut_workdir teeth-hermeticity-rollforward)"
  sentinel8='    # SENTINEL-HERMETICITY-ROLLFORWARD'
  sentinel8_count="$(grep -Fc "$sentinel8" "$SUT")"
  sed '/SENTINEL-HERMETICITY-ROLLFORWARD/{n;s/.*/    : # neutered reset/;n;s/.*/    : # neutered repopulate/}' "$SUT" > "$w/run-all.sh"
  if [ "$sentinel8_count" -ne 1 ]; then
    no "teeth-hermeticity-rollforward: SENTINEL-HERMETICITY-ROLLFORWARD not found exactly once (count=$sentinel8_count)"
  elif cmp -s "$SUT" "$w/run-all.sh"; then
    no "teeth-hermeticity-rollforward: rollforward-removal mutation was a byte-identical no-op"
  else
    mkfix_sh "$w/clean.test.sh" 2 0 0
    { printf '#!/usr/bin/env bash\n'
      printf 'echo oops > stray-rf.txt\n'
      printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
      printf 'exit 0\n'
    } > "$w/leaky.test.sh"
    mkfix_sh "$w/z-clean.test.sh" 1 0 0
    _teeth_rf_cwd="$TMP/teeth-hermeticity-rollforward-cwd"; mkdir -p "$_teeth_rf_cwd"
    mout="$(cd "$_teeth_rf_cwd" && bash "$w/run-all.sh" 2>&1)"; mrc=$?
    _teeth_rf_leaked="$([ -e "$_teeth_rf_cwd/stray-rf.txt" ] && echo yes || echo no)"
    rm -f "$_teeth_rf_cwd/stray-rf.txt" 2>/dev/null || true
    if [ "$_teeth_rf_leaked" != yes ]; then
      no "teeth-hermeticity-rollforward: fixture never created stray-rf.txt — mutant check would prove nothing"
    elif [ "$mrc" -ne 0 ] && grep -qF 'z-clean.test.sh leaked:' <<<"$mout"; then
      ok "teeth-hermeticity-rollforward: neutered rollforward re-blames the later clean suite → attribution guard has real teeth"
    else
      no "teeth-hermeticity-rollforward: mutant did not misattribute z-clean.test.sh (rc=$mrc) — mutation not exercised (THEATER)"
    fi
  fi

  # Mutation 9 (kit issue #1121, #1118 review follow-up): track directories by mtime too
  # (instead of name-only). Case 28's own scenario (git status refreshing .git's mtime via a
  # legitimate lock+rename) must then be misread as a modification, proving case 28 has teeth.
  echo "-- teeth: track directories by mtime (SENTINEL-DIR-NAME-ONLY-TRACKING); case 28's git-status scenario must FALSE-FLAG --"
  # kit issue #1142 review round-2 gate (this session): was a flat "$TMP/name"; mkdir -p "$w"
  # workdir, predating #1144's newdir()/mut_workdir() hardening. A flat (non-nested) workdir makes
  # this mutant's SCRIPT_DIR/../../install/tests climb land OUTSIDE $TMP (in the shared /tmp
  # namespace), which is unstable per newdir()'s own doc comment above. mut_workdir() gives this
  # mutant the same isolated nested-repo-shape + empty-install-sibling guarantee as every other
  # --prove-teeth block in this file.
  w="$(mut_workdir teeth-dir-mtime)"
  sentinel9='      # SENTINEL-DIR-NAME-ONLY-TRACKING'
  sentinel9_count="$(grep -Fc "$sentinel9" "$SUT")"
  sed '/SENTINEL-DIR-NAME-ONLY-TRACKING/{n;s#_target\["\$_name"\]="d"#_target["$_name"]="d:$_mtime"#}' "$SUT" > "$w/run-all.sh"
  if [ "$sentinel9_count" -ne 1 ]; then
    no "teeth-dir-mtime: SENTINEL-DIR-NAME-ONLY-TRACKING not found exactly once (count=$sentinel9_count)"
  elif cmp -s "$SUT" "$w/run-all.sh"; then
    no "teeth-dir-mtime: mtime-tracking mutation was a byte-identical no-op"
  else
    mkfix_sh "$w/a.test.sh" 1 0 0
    { printf '#!/usr/bin/env bash\n'
      printf 'git status --porcelain >/dev/null\n'
      printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
      printf 'exit 0\n'
    } > "$w/gitstatus.test.sh"
    _teeth_dm_cwd="$TMP/teeth-dir-mtime-cwd"; mkdir -p "$_teeth_dm_cwd"
    ( cd "$_teeth_dm_cwd" \
      && git init -q . \
      && git config user.email t@example.com \
      && git config user.name tester \
      && printf x > f.txt \
      && git add -A && git commit -qm init \
      && touch f.txt )
    mout="$(cd "$_teeth_dm_cwd" && bash "$w/run-all.sh" 2>&1)"; mrc=$?
    rm -rf "$_teeth_dm_cwd" 2>/dev/null || true
    if [ "$mrc" -ne 0 ] && grep -qF 'leaked: .git' <<<"$mout"; then
      ok "teeth-dir-mtime: mtime-tracked mutant false-flags .git's legitimate mtime bump → case 28's name-only design has real teeth"
    else
      no "teeth-dir-mtime: mutant did not false-flag .git (rc=$mrc) — mutation not exercised (THEATER) :: out=[$(grep -iF 'hermeticity' <<<"$mout" | tr '\n' '|')]"
    fi
  fi

  # Mutation 10 (kit issue #1121, #1118 review follow-up): neuter the scanner's exit-status
  # check (SENTINEL-SCANNER-RC-CHECK) so a failed scan is treated as a successful empty scan.
  # Case 29's scenario (find rejecting -printf) must then FALSE-PASS as a confident "0
  # violations" instead of a typed DEGRADED state, proving case 29 has teeth.
  echo "-- teeth: neuter SENTINEL-SCANNER-RC-CHECK; case 29's find-rejects--printf scenario must FALSE-PASS --"
  # kit issue #1142 review round-2 gate (this session): a flat "$TMP/name"; mkdir -p "$w" workdir
  # (pre-#1144 shape) made SCRIPT_DIR/../../install/tests climb OUTSIDE $TMP, so the mutant's exit
  # code depended on whatever happened to sit at the shared-/tmp climb target on the host — with
  # that target ABSENT, #1144's own ABSENT-INPUT gate forced rc=1 regardless of this mutation's
  # actual effect, false-FAILING this case's `$mrc -eq 0` assertion for an unrelated reason
  # (verified: full-gate run FAILed here; reproduced standalone; root-caused to this exact
  # flat-vs-nested workdir gap). mut_workdir() gives this mutant an isolated empty install/tests
  # sibling (case 31's non-failing "= 0" state) so rc reflects only the scanner-rc mutation.
  w="$(mut_workdir teeth-scanner-rc)"
  sentinel10='  # SENTINEL-SCANNER-RC-CHECK'
  sentinel10_count="$(grep -Fc "$sentinel10" "$SUT")"
  sed '/SENTINEL-SCANNER-RC-CHECK/{n;n;s/\[\[ \$_rc -eq 0 \]\] || return 1/: # neutered rc check/}' "$SUT" > "$w/run-all.sh"
  if [ "$sentinel10_count" -ne 1 ]; then
    no "teeth-scanner-rc: SENTINEL-SCANNER-RC-CHECK not found exactly once (count=$sentinel10_count)"
  elif cmp -s "$SUT" "$w/run-all.sh"; then
    no "teeth-scanner-rc: rc-check-removal mutation was a byte-identical no-op"
  else
    _teeth_src_realfind="$(command -v find)"
    if [ -z "$_teeth_src_realfind" ]; then
      no "teeth-scanner-rc: no real 'find' on PATH to build the stub from"
    else
      mkfix_sh "$w/a.test.sh" 1 0 0
      # The stub rejects -printf, which only the CALLER-CWD scan uses; the kit-tree scan (kit issue
      # #1156) runs `find -type f -exec sha1sum` and never passes -printf, so it is unaffected and
      # this tooth isolates the cwd scanner's rc check — independent of any path (TMPDIR) naming.
      { printf '#!/usr/bin/env bash\n'
        printf 'for _a in "$@"; do\n'
        printf '  if [ "$_a" = "-printf" ]; then echo "find: unknown primary or operator" >&2; exit 1; fi\n'
        printf 'done\n'
        printf 'exec %s "$@"\n' "$_teeth_src_realfind"
      } > "$TMP/teeth-scanner-rc-bin-find"
      _teeth_src_bin="$TMP/teeth-scanner-rc-bin"; mkdir -p "$_teeth_src_bin"
      mv "$TMP/teeth-scanner-rc-bin-find" "$_teeth_src_bin/find"; chmod +x "$_teeth_src_bin/find"
      _teeth_src_cwd="$TMP/teeth-scanner-rc-cwd"; mkdir -p "$_teeth_src_cwd"
      mout="$(cd "$_teeth_src_cwd" && PATH="$_teeth_src_bin:$PATH" bash "$w/run-all.sh" 2>&1)"; mrc=$?
      rm -rf "$_teeth_src_cwd" "$_teeth_src_bin" 2>/dev/null || true
      if [ "$mrc" -eq 0 ] \
         && grep -qF 'Hermeticity violations (new/modified/removed top-level entries in caller cwd): 0' <<<"$mout" \
         && ! grep -qF 'Hermeticity: DEGRADED' <<<"$mout"; then
        ok "teeth-scanner-rc: neutered rc check FALSE-PASSES a failed scan as a confident 0 → case 29's DEGRADED design has real teeth"
      else
        no "teeth-scanner-rc: mutant still reported DEGRADED (rc=$mrc) — mutation not exercised (THEATER) :: out=[$(grep -iF 'hermeticity' <<<"$mout" | tr '\n' '|')]"
      fi
    fi
  fi

  # Mutation 11 (kit issue #1144 review, BLOCKING finding #1): drop the install-tests arrays from
  # SENTINEL-CORPUS-MERGE's merge loop. Case 30's install-present fixture must then FALSE-PASS on
  # the suite-count assertion — the corpus line still reports "= 1" (that count comes from array
  # size, computed before the merge loop runs) but the install suite is no longer actually
  # EXECUTED, so "Suites run:" drops from 2 to 1 — proving the merge loop itself is load-bearing,
  # separately from discovery.
  echo "-- teeth: neuter SENTINEL-CORPUS-MERGE (drop install suites from the merge loop); case 30 must FALSE-PASS on suite count --"
  w="$(mut_workdir teeth-corpus-merge)"
  sentinel11='# SENTINEL-CORPUS-MERGE'
  sentinel11_count="$(grep -Fc "$sentinel11" "$SUT")"
  sed '/SENTINEL-CORPUS-MERGE/{n;s/.*/for f in "${sh_suites[@]}" "${mjs_suites[@]}"; do/}' "$SUT" > "$w/run-all.sh"
  if [ "$sentinel11_count" -ne 1 ]; then
    no "teeth-corpus-merge: SENTINEL-CORPUS-MERGE not found exactly once (count=$sentinel11_count)"
  elif cmp -s "$SUT" "$w/run-all.sh"; then
    no "teeth-corpus-merge: merge-loop mutation was a byte-identical no-op"
  else
    _tcm_root="$(newdir teeth-corpus-merge-fixtures)"
    cp "$w/run-all.sh" "$_tcm_root/run-all.sh"
    mkfix_sh "$_tcm_root/a.test.sh" 1 0 0
    _tcm_install="$(install_dir_for "$_tcm_root")"
    mkdir -p "$_tcm_install"
    mkfix_sh "$_tcm_install/b.test.sh" 1 0 0
    mout="$(bash "$_tcm_root/run-all.sh" 2>&1)"; mrc=$?
    if grep -qE 'Corpus: install tests \([^)]*\) = 1 suite\(s\)' <<<"$mout" && grep -qF 'Suites run:    1' <<<"$mout"; then
      ok "teeth-corpus-merge: merge-loop-neutered mutant still declares '= 1' but only runs 1 suite → case 30's suite-count assertion has real teeth"
    else
      no "teeth-corpus-merge: mutant did not desync corpus-declared count from suites-run count (rc=$mrc) — mutation not exercised (THEATER) :: out=[$(grep -E 'Corpus:|Suites run' <<<"$mout" | tr '\n' '|')]"
    fi
  fi

  # Mutation 12 (kit issue #1142 review NIT): revert SENTINEL-SCANNER-STDOUT-ONLY's find capture
  # to merge stderr into stdout (2>&1) again. Case 33's stderr-warning-on-success scenario must
  # then misread the warning line as a phantom top-level entry, proving the stdout-only fix has
  # real teeth. Uses the sed r+d idiom (append replacement file, then delete the matched line)
  # to avoid embedding the printf format string's own backslash-tab/newline escapes in a sed -e
  # script, which would collide with sed's own escaping.
  echo "-- teeth: revert SENTINEL-SCANNER-STDOUT-ONLY to 2>&1; case 33's stderr-noise scenario must misread it as a phantom entry --"
  # kit issue #1142 review round-2 gate (this session): same flat-workdir gap as Mutations 9/10
  # above (predates #1144's mut_workdir() hardening) — fixed the same way for isolation, even
  # though this case's own assertion (a grep on $mout, no $mrc check) happened not to be visibly
  # broken by it.
  w="$(mut_workdir teeth-scanner-stdout-only)"
  sentinel12='  # SENTINEL-SCANNER-STDOUT-ONLY'
  sentinel12_count="$(grep -Fc "$sentinel12" "$SUT")"
  repl12="$TMP/teeth-scanner-stdout-only-repl.txt"
  cat <<'REPL12' > "$repl12"
  _out="$(find "$CALLER_CWD" -mindepth 1 -maxdepth 1 -printf '%f\t%y\t%s\t%T@\n' 2>&1)"
REPL12
  sed "/SENTINEL-SCANNER-STDOUT-ONLY/r $repl12" "$SUT" > "$w/run-all.sh"
  sed -i '/SENTINEL-SCANNER-STDOUT-ONLY/{n;n;d}' "$w/run-all.sh"
  if [ "$sentinel12_count" -ne 1 ]; then
    no "teeth-scanner-stdout-only: SENTINEL-SCANNER-STDOUT-ONLY not found exactly once (count=$sentinel12_count)"
  elif cmp -s "$SUT" "$w/run-all.sh"; then
    no "teeth-scanner-stdout-only: 2>&1-revert mutation was a byte-identical no-op"
  else
    _t12realfind="$(command -v find)"
    if [ -z "$_t12realfind" ]; then
      no "teeth-scanner-stdout-only: no real 'find' on PATH to build the stub from"
    else
      mkfix_sh "$w/a.test.sh" 1 0 0
      # The warning includes a changing value (nanosecond timestamp) each invocation: a CONSTANT
      # stderr message would land identically in the baseline scan AND every per-suite scan, so
      # the guard's diff-based check would never see it as new/modified (no violation, THEATER).
      { printf '#!/usr/bin/env bash\n'
        printf 'echo "find: harmless warning $(date +%%s%%N) not an error" >&2\n'
        printf 'exec %s "$@"\n' "$_t12realfind"
      } > "$TMP/teeth-scanner-stdout-only-bin-find"
      _t12bin="$TMP/teeth-scanner-stdout-only-bin"; mkdir -p "$_t12bin"
      mv "$TMP/teeth-scanner-stdout-only-bin-find" "$_t12bin/find"; chmod +x "$_t12bin/find"
      _t12cwd="$TMP/teeth-scanner-stdout-only-cwd"; mkdir -p "$_t12cwd"
      mout="$(cd "$_t12cwd" && PATH="$_t12bin:$PATH" bash "$w/run-all.sh" 2>&1)"; mrc=$?
      rm -rf "$_t12cwd" "$_t12bin" 2>/dev/null || true
      if ! grep -qF 'Hermeticity violations (new/modified/removed top-level entries in caller cwd): 0' <<<"$mout"; then
        ok "teeth-scanner-stdout-only: 2>&1-reverted mutant misreads the stderr warning as a phantom entry → case 33 has real teeth"
      else
        no "teeth-scanner-stdout-only: mutant still reported 0 violations (rc=$mrc) — mutation not exercised (THEATER) :: out=[$(grep -iF 'hermeticity' <<<"$mout" | tr '\n' '|')]"
      fi
    fi
  fi
  # Mutation (kit issue #943): neuter the helper-usage test in SENTINEL-HELPER-USE-TEST; a
  # hand-rolled teeth suite must then vanish from the "not using lib/mutant.sh" line. The mutant
  # is built through the shared helper, which refuses an empty / identical / syntax-broken one.
  echo "-- teeth: neuter SENTINEL-HELPER-USE-TEST; hand-rolled teeth suite must vanish from the list --"
  w="$(mut_workdir teeth-helper-lint)"
  if ! mutant_sed "$SUT" "$w/run-all.sh" '/SENTINEL-HELPER-USE-TEST/,+2s/&& ! awk/\&\& false \&\& ! awk/' 2>"$w/mutant.err"; then
    no "teeth-helper-lint: could not build a valid mutant: $(cat "$w/mutant.err")"
  else
    mkfix_teeth "$w/hand.test.sh"
    mout="$(bash "$w/run-all.sh" --prove-teeth 2>&1)"
    if grep -qF 'Suites with teeth not using lib/mutant.sh: 0 — []' <<<"$mout"; then
      ok "teeth-helper-lint: neutered lint reports 0 for a hand-rolled teeth suite → lint has real teeth"
    else
      no "teeth-helper-lint: mutant still named the hand-rolled suite — lint mutation not exercised (THEATER) :: $(grep -F 'lib/mutant.sh' <<<"$mout" | tr '\n' '|')"
    fi
  fi
  # Mutation (kit issue #1299 review): drop the variable resolution; a `. "$LIB"` suite must then
  # be listed as a non-user (case 34f).
  echo "-- teeth: drop VAR indirection in SENTINEL-HELPER-USE-TEST; a source of \$LIB must be listed (case 34f) --"
  w="$(mut_workdir teeth-helper-var)"
  if ! mutant_sed "$SUT" "$w/run-all.sh" 's/isvar\[v\] = 1/isvar[v] = 1; delete isvar[v]/' 2>"$w/mutant.err"; then
    no "teeth-helper-var: could not build a valid mutant: $(cat "$w/mutant.err")"
  else
    mkfix_teeth "$w/via-var.test.sh"
    printf 'LIB="${MUTANT_LIB:-$HERE/lib/mutant.sh}"\n. "$LIB"\n' >> "$w/via-var.test.sh"
    mout="$(bash "$w/run-all.sh" --prove-teeth 2>&1)"
    if grep -qF 'Suites with teeth not using lib/mutant.sh: 1 — [via-var]' <<<"$mout"; then
      ok "teeth-helper-var: without VAR resolution the \$LIB source is not recognised → indirection has real teeth"
    else
      no "teeth-helper-var: mutant still recognised the \$LIB source — mutation not exercised (THEATER) :: $(grep -F 'lib/mutant.sh' <<<"$mout" | tr '\n' '|')"
    fi
  fi
  # Mutations (kit issue #1647), all on the heredoc-opener / python-form rules of
  # SENTINEL-HELPER-USE-TEST, judged by three of case 34g's fixtures.
  _mk34g(){ # dir
    mkfix_teeth "$1/awk-regex.test.sh"
    printf '%s\n' "awk '/<<-?[[:space:]]*[\"\\047]?[A-Za-z_][A-Za-z0-9_]*[\"\\047]?/ { print }' f" '. "$HERE/lib/mutant.sh"' >> "$1/awk-regex.test.sh"
    mkfix_teeth "$1/apos-heredoc.test.sh"
    printf '%s\n' "echo \"it's\"; cat <<'EOF'" '. "$HERE/lib/mutant.sh"' 'EOF' >> "$1/apos-heredoc.test.sh"
    mkfix_teeth "$1/quoted.test.sh"
    printf '%s\n' "printf '%s\\n' 'cat <<EOF'" '. "$HERE/lib/mutant.sh"' >> "$1/quoted.test.sh"
    mkfix_teeth "$1/py-bash-c.test.sh"
    printf '%s\n' "subprocess.run([\"bash\", \"-c\", '. \"\$1/lib/mutant.sh\" && mutant_chain t \"\$2\"', \"_\", d])" >> "$1/py-bash-c.test.sh"
  }
  _t34g(){ # label expected-line mutant-exprs...
    local lbl="$1" want="$2"; shift 2
    local wd; wd="$(mut_workdir "$lbl")"
    if ! mutant_chain "$lbl" "$SUT" "$wd/run-all.sh" "$@" >"$wd/mutant.err" 2>&1; then
      no "$lbl: could not build a valid mutant: $(cat "$wd/mutant.err")"; return
    fi
    _mk34g "$wd"
    local mo ml; mo="$(bash "$wd/run-all.sh" --prove-teeth 2>&1)"; ml="$(grep -F 'not using lib/mutant.sh' <<<"$mo")"
    if [ "$ml" = "$want" ]; then ok "$lbl: mutant lists exactly the expected suites → rule has real teeth"
    else no "$lbl: mutant line=[$ml] want=[$want] — mutation not exercised (THEATER)"; fi
  }
  echo "-- teeth: drop the quote/slash guard on '<<' openers; a '<<' inside quotes must open a heredoc (case 34g) --"
  _t34g teeth-helper-heredoc-guard 'Suites with teeth not using lib/mutant.sh: 2 — [apos-heredoc, quoted]' \
    's/if (qs == "" && substr(\$0, RSTART - 1, 1) != "\/") {/if (1) {/'
  echo "-- teeth: revert the opener regex AND drop the guard; the awk-regex '<<' must open a heredoc (case 34g) --"
  _t34g teeth-helper-heredoc-regex 'Suites with teeth not using lib/mutant.sh: 3 — [apos-heredoc, awk-regex, quoted]' \
    's/if (qs == "" && substr(\$0, RSTART - 1, 1) != "\/") {/if (1) {/' \
    's|<<-?\[ \\t\]\*\[\\\\"\\047\]?\[A-Za-z_\]|<<-?[^A-Za-z_]*[A-Za-z_]|'
  echo "-- teeth: revert quote STATE to raw apostrophe parity; an apostrophe inside \"...\" must not hide a real opener (case 34g) --"
  _t34g teeth-helper-heredoc-parity 'Suites with teeth not using lib/mutant.sh: 0 — []' \
    's|if (qs == "" \&\&|if (((pre = substr($0, 1, RSTART - 1)) "x") \&\& gsub(/\\047/, "", pre) % 2 == 0 \&\&|'
  echo "-- teeth: drop the bash -c python rule; a python-bodied helper user must be listed (case 34g) --"
  _t34g teeth-helper-pybashc 'Suites with teeth not using lib/mutant.sh: 2 — [apos-heredoc, py-bash-c]' \
    '/Python-bodied suites (kit issue #1647)/,+2d'
  # Mutation (kit issue #1299 item 5): drop the comment filter; a suite that only MENTIONS the
  # helper in a comment must then be counted as a helper user (vanish from the list).
  echo "-- teeth: drop the comment filter; a comment-only mention must vanish from the list (case 34d) --"
  w="$(mut_workdir teeth-helper-comment)"
  if ! mutant_sed "$SUT" "$w/run-all.sh" '/^      \/\^\[\[:space:\]\]\*#\/ { next }$/d' 2>"$w/mutant.err"; then
    no "teeth-helper-comment: could not build a valid mutant: $(cat "$w/mutant.err")"
  else
    mkfix_teeth "$w/cmt-only.test.sh"
    printf '# a; . "$HERE/lib/mutant.sh"\n' >> "$w/cmt-only.test.sh"
    mout="$(bash "$w/run-all.sh" --prove-teeth 2>&1)"
    if grep -qF 'Suites with teeth not using lib/mutant.sh: 0 — []' <<<"$mout"; then
      ok "teeth-helper-comment: without the comment filter a comment-only mention passes the lint → filter has real teeth"
    else
      no "teeth-helper-comment: mutant still named the comment-only suite — mutation not exercised (THEATER) :: $(grep -F 'lib/mutant.sh' <<<"$mout" | tr '\n' '|')"
    fi
  fi
  # Mutation (kit issue #1156): neuter the change test in SENTINEL-KIT-TREE-CHECK; a suite that
  # writes a stray file under research-sdd/ must then FALSE-PASS. The leak is confirmed to have
  # happened (the fixture records it OUTSIDE the tree) so a silent no-leak fixture cannot read as a bite.
  echo "-- teeth: neuter SENTINEL-KIT-TREE-CHECK; a file written under research-sdd/ must FALSE-PASS --"
  w="$(mut_workdir teeth-kit-tree)"; _ktk="${w%/toolbelt/tests}"
  if ! mutant_sed "$SUT" "$w/run-all.sh" '/SENTINEL-KIT-TREE-CHECK/,+16s/elif \[\[ "\$_kit_tree_cur" != "\$_kit_tree_prev" \]\]; then/elif false; then/' 2>"$w/mutant.err"; then
    no "teeth-kit-tree: could not build a valid mutant: $(cat "$w/mutant.err")"
  else
    { printf '#!/usr/bin/env bash\n'
      printf 'k="$(cd "$(dirname "$0")/../.." && pwd)"\n'
      printf 'printf x > "$k/install/stray-kit-tree.sh" && : > "%s"\n' "$TMP/teeth-kit-tree.leaked"
      printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
    } > "$w/leaky.test.sh"
    mkdir -p "$_ktk/install"
    mout="$(bash "$w/run-all.sh" 2>&1)"; mrc=$?
    if [ ! -e "$TMP/teeth-kit-tree.leaked" ]; then
      no "teeth-kit-tree: fixture never leaked — FALSE-PASS would prove nothing"
    elif [ "$mrc" -eq 0 ] && grep -qF 'violations (new/modified/removed files under research-sdd/): 0' <<<"$mout"; then
      ok "teeth-kit-tree: neutered guard FALSE-PASSES a confirmed leak under research-sdd/ → kit-tree guard has real teeth"
    else
      no "teeth-kit-tree: mutant still caught the leak (rc=$mrc) — mutation not exercised (THEATER)"
    fi
  fi
  # Mutation (kit issue #1299 item 7): make the symlink listing see nothing; a symlink created under
  # research-sdd/ must then FALSE-PASS. The leak is confirmed to have happened.
  echo "-- teeth: blind SENTINEL-KIT-TREE-SYMLINKS; a symlink created under research-sdd/ must FALSE-PASS --"
  w="$(mut_workdir teeth-kit-tree-symlink)"; _ktl="${w%/toolbelt/tests}"
  if ! mutant_sed "$SUT" "$w/run-all.sh" "/SENTINEL-KIT-TREE-SYMLINKS/,+2s/-type l /-type l -name __never__ /" 2>"$w/mutant.err"; then
    no "teeth-kit-tree-symlink: could not build a valid mutant: $(cat "$w/mutant.err")"
  else
    { printf '#!/usr/bin/env bash\n'
      printf 'k="$(cd "$(dirname "$0")/../.." && pwd)"\n'
      printf 'ln -s nowhere "$k/install/stray.lnk" && : > "%s"\n' "$TMP/teeth-kit-tree-symlink.leaked"
      printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
    } > "$w/linky.test.sh"
    mkdir -p "$_ktl/install"
    mout="$(bash "$w/run-all.sh" 2>&1)"; mrc=$?
    if [ ! -e "$TMP/teeth-kit-tree-symlink.leaked" ]; then
      no "teeth-kit-tree-symlink: fixture never leaked — FALSE-PASS would prove nothing"
    elif [ "$mrc" -eq 0 ] && grep -qF 'violations (new/modified/removed files under research-sdd/): 0' <<<"$mout"; then
      ok "teeth-kit-tree-symlink: symlink-blind guard FALSE-PASSES a confirmed symlink leak → symlink tracking has real teeth"
    else
      no "teeth-kit-tree-symlink: mutant still caught the symlink (rc=$mrc) — mutation not exercised (THEATER)"
    fi
  fi
fi

# --- Mutation controls for the teeth-helper gate and the unreadable-entry reason (kit issue #1299) ---
if [ "${1:-}" = "--prove-teeth" ]; then
  # Each of the four gate conditions in SENTINEL-TEETH-HELPER-EXIT is neutered in turn; the fixture
  # that the condition exists to catch must then FALSE-PASS (exit 0 under --require-teeth).
  _gate_mut(){ # name  sed-condition-fragment  fixture-label  setup-function
    local name="$1" frag="$2" label="$3" setup="$4" mw mout mrc
    echo "-- teeth: neuter the $label condition in SENTINEL-TEETH-HELPER-EXIT; that fixture must FALSE-PASS --"
    mw="$(mut_workdir "teeth-helper-gate-$name")"
    if ! mutant_sed "$SUT" "$mw/run-all.sh" "/SENTINEL-TEETH-HELPER-EXIT/,/; }; then\$/s/$frag/false/" 2>"$mw/mutant.err"; then
      no "teeth-helper-gate-$name: could not build a valid mutant: $(cat "$mw/mutant.err")"
      return
    fi
    "$setup" "$mw"
    bash "$mw/run-all.sh" --require-teeth >/dev/null 2>&1; mrc=$?
    if [ "$mrc" -eq 0 ]; then ok "teeth-helper-gate-$name: neutered $label condition exits 0 on the offending fixture → condition has real teeth"
    else no "teeth-helper-gate-$name: mutant still exited $mrc — mutation not exercised (THEATER)"; fi
  }
  _setup_unwaived(){ mkfix_teeth "$1/hand.test.sh"; }
  _setup_stale(){ mkfix_teeth "$1/helped.test.sh"; printf '. "$HERE/lib/mutant.sh"\n' >> "$1/helped.test.sh"
    printf 'helped stale\n' > "$1/teeth-helper-waivers.txt"; }
  _setup_invalid(){ mkfix_teeth "$1/helped.test.sh"; printf '. "$HERE/lib/mutant.sh"\n' >> "$1/helped.test.sh"
    printf 'noreason\n' > "$1/teeth-helper-waivers.txt"; }
  _gate_mut unwaived '\[\[ \${#_unwaived\[@\]} -gt 0 \]\]' unwaived _setup_unwaived
  _gate_mut stale '\[\[ \${#_stale\[@\]} -gt 0 \]\]' stale _setup_stale
  _setup_unreadable(){ mkfix_teeth "$1/helped.test.sh"; printf '. "$HERE/lib/mutant.sh"\n' >> "$1/helped.test.sh"
    mkdir "$1/teeth-helper-waivers.txt"; }
  _gate_mut invalid '\[\[ \${#_wv_invalid\[@\]} -gt 0 \]\]' invalid _setup_invalid
  _gate_mut unreadable '\[\[ "\$_wv_state" == "unreadable" \]\]' unreadable _setup_unreadable
  # Mutation: nothing counts as waived; the waived fixture (36b) must then FAIL --require-teeth.
  echo "-- teeth: stop matching waivers; a fully waived fixture must then FAIL --"
  w="$(mut_workdir teeth-helper-waive-match)"
  if ! mutant_sed "$SUT" "$w/run-all.sh" 's/if \[\[ "\${_wv_reason\[\$_n\]+set}" == "set" \]\]; then _waived/if false; then _waived/' 2>"$w/mutant.err"; then
    no "teeth-helper-waive-match: could not build a valid mutant: $(cat "$w/mutant.err")"
  else
    mkfix_teeth "$w/hand.test.sh"; printf 'hand reason\n' > "$w/teeth-helper-waivers.txt"
    bash "$w/run-all.sh" --require-teeth >/dev/null 2>&1; mrc=$?
    if [ "$mrc" -eq 1 ]; then ok "teeth-helper-waive-match: matching-less mutant fails a waived fixture → waiver matching has real teeth"
    else no "teeth-helper-waive-match: mutant still exited $mrc — mutation not exercised (THEATER)"; fi
  fi
  # Mutation: blind the cross-corpus basename-collision check; the shared-name fixture (36g) must then FALSE-PASS.
  echo "-- teeth: blind the basename-collision check; case 36g's fixture must FALSE-PASS --"
  w="$(mut_workdir teeth-helper-collision)"
  if ! mutant_sed "$SUT" "$w/run-all.sh" 's/^\(      if \)\[\[ "\${_wv_reason\[\$_n\]+set}" == "set" \]\]; then  # SENTINEL-TEETH-AMBIGUOUS$/\1false; then/' 2>"$w/mutant.err"; then
    no "teeth-helper-collision: could not build a valid mutant: $(cat "$w/mutant.err")"
  else
    mkfix_teeth "$w/hand.test.sh"
    mkdir -p "$(install_dir_for "$w")"
    mkfix_teeth "$(install_dir_for "$w")/hand.test.sh"; printf 'hand reason\n' > "$w/teeth-helper-waivers.txt"
    if [ -f "$w/hand.test.sh" ] && [ -f "$(install_dir_for "$w")/hand.test.sh" ]; then _fixok=1; else _fixok=0; fi
    bash "$w/run-all.sh" --require-teeth >/dev/null 2>&1; mrc=$?
    if [ "$_fixok" -ne 1 ]; then no "teeth-helper-collision: fixture does not hold two hand.test.sh — a kill would prove nothing"
    elif [ "$mrc" -eq 0 ]; then ok "teeth-helper-collision: collision-blind mutant exits 0 on a shared basename → ambiguity check has real teeth"
    else no "teeth-helper-collision: mutant still exited $mrc — mutation not exercised (THEATER)"; fi
  fi
  # Mutation: blind the unreadable-entry finder; the DEGRADED reason must then fall back to blaming the scanner.
  if [ "$(id -u)" -ne 0 ]; then
    echo "-- teeth: blind SENTINEL-KIT-TREE-UNREADABLE; the reason must revert to blaming the scanner --"
    w="$(mut_workdir teeth-kit-tree-unreadable)"; _tku="${w%/toolbelt/tests}"
    if ! mutant_sed "$SUT" "$w/run-all.sh" '/SENTINEL-KIT-TREE-UNREADABLE/,+4s/-not -readable/-name __never__/' 2>"$w/mutant.err"; then
      no "teeth-kit-tree-unreadable: could not build a valid mutant: $(cat "$w/mutant.err")"
    else
      mkdir -p "$_tku/install"; printf 's\n' > "$_tku/install/locked.sh"
      LOCKED_FILES+=("$_tku/install/locked.sh"); chmod 000 "$_tku/install/locked.sh"
      mkfix_sh "$w/a.test.sh" 1 0 0
      mout="$(bash "$w/run-all.sh" 2>&1)"
      chmod 644 "$_tku/install/locked.sh"
      _tkuline="$(grep -E '^Kit-tree hermeticity: DEGRADED' <<<"$mout")"
      if grep -qF "scanner ('find'" <<<"$_tkuline" && ! grep -qF 'install/locked.sh' <<<"$_tkuline"; then
        ok "teeth-kit-tree-unreadable: finder-blind mutant blames the scanner again → unreadable-entry reason has real teeth"
      else no "teeth-kit-tree-unreadable: mutant still named the entry — mutation not exercised (THEATER)"; fi
    fi
  fi
fi

# --- Mutation controls for -j (kit issue #1463) -------------------------------------------------
if [ "${1:-}" = "--prove-teeth" ] && [ "$have_gnu_parallel" -eq 1 ]; then
  # Mutation: drop the post-batch kit-tree check; a leak under -j must then FALSE-PASS.
  echo "-- teeth: drop the -j batch kit-tree check; a leak under -j must FALSE-PASS --"
  w="$(mut_workdir teeth-j-leak)"; _tjk="${w%/toolbelt/tests}"; mkdir -p "$_tjk/install"
  if ! mutant_sed "$SUT" "$w/run-all.sh" 's/^  _check_kit_tree_hermeticity "\$PARALLEL_LABEL"$/  :/' 2>"$w/mutant.err"; then
    no "teeth-j-leak: could not build a valid mutant: $(cat "$w/mutant.err")"
  else
    { printf '#!/usr/bin/env bash\n'
      printf 'k="$(cd "$(dirname "$0")/../.." && pwd)"\n'
      printf 'printf x > "$k/install/leak.MUTANT.sh" && : > "%s"\n' "$TMP/teeth-j-leak.leaked"
      printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
    } > "$w/leaky.test.sh"
    mout="$(bash "$w/run-all.sh" -j 2 2>&1)"; mrc=$?
    if [ ! -e "$TMP/teeth-j-leak.leaked" ]; then no "teeth-j-leak: fixture never leaked — FALSE-PASS would prove nothing"
    elif [ "$mrc" -eq 0 ]; then ok "teeth-j-leak: batch-check-less mutant FALSE-PASSES a confirmed leak → the -j batch check has real teeth"
    else no "teeth-j-leak: mutant still caught the leak (rc=$mrc) — mutation not exercised (THEATER)"; fi
  fi
  # Mutation: ignore the recorded exit code under -j; a failing fixture must then FALSE-PASS.
  echo "-- teeth: ignore the recorded exit code under -j; a failing fixture must FALSE-PASS --"
  w="$(mut_workdir teeth-j-rc)"
  if ! mutant_sed "$SUT" "$w/run-all.sh" 's/^      rc="\$(cat "\$PAR_DIR\/\$suite_idx.rc")"$/      rc=0/' 2>"$w/mutant.err"; then
    no "teeth-j-rc: could not build a valid mutant: $(cat "$w/mutant.err")"
  else
    mkfix_sh "$w/ok.test.sh" 1 0 0; mkfix_sh "$w/bad.test.sh" 0 1 1
    bash "$w/run-all.sh" -j 2 >/dev/null 2>&1; mrc=$?
    if [ "$mrc" -eq 0 ]; then ok "teeth-j-rc: rc-ignoring mutant reports green despite a failing fixture → the -j exit-code replay has real teeth"
    else no "teeth-j-rc: mutant still failed (rc=$mrc) — mutation not exercised (THEATER)"; fi
  fi
  # Mutation: drop the upper cap; -j 7 must then be accepted (not exit 2).
  echo "-- teeth: drop the -j cap; -j 7 must be ACCEPTED --"
  w="$(mut_workdir teeth-j-cap)"
  if ! mutant_sed "$SUT" "$w/run-all.sh" 's/\[\[ "\$((10#\$1))" -gt "\$MAX_JOBS" \]\]/false/' 2>"$w/mutant.err"; then
    no "teeth-j-cap: could not build a valid mutant: $(cat "$w/mutant.err")"
  else
    mkfix_sh "$w/ok.test.sh" 1 0 0
    bash "$w/run-all.sh" -j 7 >/dev/null 2>&1; mrc=$?
    if [ "$mrc" -ne 2 ]; then ok "teeth-j-cap: cap-less mutant accepts -j 7 → the cap has real teeth"
    else no "teeth-j-cap: mutant still refused -j 7 — mutation not exercised (THEATER)"; fi
  fi
  # Mutation: let unknown tokens through; a typo after a valid flag must then be silently accepted.
  echo "-- teeth: drop the unknown-flag refusal; '-j 2 --prove-teath' must be ACCEPTED --"
  w="$(mut_workdir teeth-unknown-flag)"
  if ! mutant_sed "$SUT" "$w/run-all.sh" '/unknown flag: \$_a; \$USAGE/{N;s/.*/      :/}' 2>"$w/mutant.err"; then
    no "teeth-unknown-flag: could not build a valid mutant: $(cat "$w/mutant.err")"
  else
    mkfix_sh "$w/ok.test.sh" 1 0 0
    bash "$w/run-all.sh" -j 2 --prove-teath >/dev/null 2>&1; mrc=$?
    if [ "$mrc" -eq 0 ]; then ok "teeth-unknown-flag: refusal-less mutant accepts a trailing typo → the refusal has real teeth"
    else no "teeth-unknown-flag: mutant still refused (rc=$mrc) — mutation not exercised (THEATER)"; fi
  fi
  # Mutation: break the COUNT LOGIC (not the message): the unmutated runner must print the
  # mismatch line for a worker that dies; the mutant must not.
  echo "-- teeth: break the -j result-count comparison; the mismatch line must disappear --"
  w="$(mut_workdir teeth-j-count)"
  { printf '#!/usr/bin/env bash\n'
    printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
    printf 'kill -9 "$PPID"\n'
  } > "$w/dies.test.sh"
  cp "$SUT" "$w/run-all.good.sh"
  gout="$(bash "$w/run-all.good.sh" -j 2 2>&1)"
  if ! grep -qF 'recorded 0 result(s) for 1 suite(s)' <<<"$gout"; then
    no "teeth-j-count: UNMUTATED runner did not print the mismatch line — control invalid"
  elif ! mutant_sed "$SUT" "$w/run-all.sh" 's/\[\[ "\$_par_results" -ne "\${#_par_run\[@\]}" \]\]/false/' 2>"$w/mutant.err"; then
    no "teeth-j-count: could not build a valid mutant: $(cat "$w/mutant.err")"
  else
    mout="$(bash "$w/run-all.sh" -j 2 2>&1)"
    if ! grep -qF 'recorded 0 result(s) for 1 suite(s)' <<<"$mout"; then ok "teeth-j-count: count-logic mutant loses the mismatch line the real runner prints → the check has real teeth"
    else no "teeth-j-count: mutant still reports the mismatch — mutation not exercised (THEATER)"; fi
  fi
  # Mutation (kit issue #1491 item 1): neuter the serial attribution call. The real runner names the
  # leaking suite; the mutant must fall back to the batch label.
  echo "-- teeth: neuter the -j serial attribution re-run; the suite name must disappear --"
  w="$(mut_workdir teeth-j-attr)"; _tjkit="${w%/toolbelt/tests}"; mkdir -p "$_tjkit/install"
  { printf '#!/usr/bin/env bash\n'
    printf 'k="$(cd "$(dirname "$0")/../.." && pwd)"\n'
    printf 'printf x > "$k/install/leak.MUTANT.sh"\n'
    printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
  } > "$w/a-leaky.test.sh"
  mkfix_sh "$w/b-clean.test.sh" 1 0 0
  cp "$SUT" "$w/run-all.good.sh"
  gout="$(bash "$w/run-all.good.sh" -j 2 2>&1)"
  rm -f "$_tjkit/install/leak.MUTANT.sh"
  if ! grep -qF 'a-leaky.test.sh leaked: install/leak.MUTANT.sh (new)' <<<"$gout"; then
    no "teeth-j-attr: UNMUTATED runner did not name the suite — control invalid"
  elif ! mutant_sed "$SUT" "$w/run-all.sh" 's/^  _attribute_batch_leaks "\$_hv_before" "\$_kv_before"$/  true/' 2>"$w/mutant.err"; then
    no "teeth-j-attr: could not build a valid mutant: $(cat "$w/mutant.err")"
  else
    mout="$(bash "$w/run-all.sh" -j 2 2>&1)"
    rm -f "$_tjkit/install/leak.MUTANT.sh"
    if ! grep -qF 'a-leaky.test.sh leaked:' <<<"$mout" && grep -qF -- '-j batch (offender unattributed' <<<"$mout"; then
      ok "teeth-j-attr: attribution-neutered mutant reports only the batch label → the attribution has real teeth"
    else no "teeth-j-attr: mutant still names the suite — mutation not exercised (THEATER)"; fi
  fi
  # Mutation (review R4/R3-002): widen the candidate filter to every suite; the bound must disappear.
  echo "-- teeth: drop the attribution window filter; every suite must then be re-run --"
  w="$(mut_workdir teeth-j-bound)"; _tbkit="${w%/toolbelt/tests}"; mkdir -p "$_tbkit/install"
  mkfix_leaky "$w/a-leaky.test.sh"
  mkfix_slow "$w/b-slow.test.sh" || no "teeth-j-bound: fixture build failed"
  for n in c1 c2 c3 c4; do mkfix_sh "$w/$n.test.sh" 1 0 0; done
  if ! mutant_sed "$SUT" "$w/run-all.sh" "s/BEGIN { exit !(m + 0 >= s - t \&\& m + 0 <= e + t) }/BEGIN { exit 0 }/" 2>"$w/mutant.err"; then
    no "teeth-j-bound: could not build a valid mutant: $(cat "$w/mutant.err")"
  else
    mout="$(cd "$TMP" && bash "$w/run-all.sh" -j 2 2>&1)"
    rm -f "$_tbkit/install/leak.MUTANT.sh"
    if grep -qE 'attribution re-run: c[0-9]' <<<"$mout"; then
      ok "teeth-j-bound: filter-less mutant re-runs clean suites → the bound has real teeth"
    else no "teeth-j-bound: mutant did not widen the re-run — mutation not exercised (THEATER)"; fi
  fi
  # Mutation (review R3-001): signature = mtime only; the restore-mtime suite must go unnamed.
  echo "-- teeth: drop the content hash from the attribution signature; the mtime-restoring suite must go unnamed --"
  w="$(mut_workdir teeth-j-sig)"; _tskit="${w%/toolbelt/tests}"; mkdir -p "$_tskit/install"
  { printf '#!/usr/bin/env bash\n'
    printf 'k="$(cd "$(dirname "$0")/../.." && pwd)"; f="$k/install/leak.MUTANT.sh"\n'
    printf 'm="$(stat -c %%y "$f" 2>/dev/null)"\n'
    printf 'printf "%%s" "$RANDOM$RANDOM$(date +%%N)" > "$f"\n'
    printf '[ -n "$m" ] && touch -d "$m" "$f"\n'
    printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
  } > "$w/a-restore.test.sh"
  mkfix_sh "$w/b-clean.test.sh" 1 0 0
  if ! mutant_sed "$SUT" "$w/run-all.sh" 's/^  \[\[ -f "\$1" \]\] && _h="\$(sha1sum.*$/  :/' 2>"$w/mutant.err"; then
    no "teeth-j-sig: could not build a valid mutant: $(cat "$w/mutant.err")"
  else
    mout="$(cd "$TMP" && bash "$w/run-all.sh" -j 2 2>&1)"
    rm -f "$_tskit/install/leak.MUTANT.sh"
    if ! grep -qF 'a-restore.test.sh leaked:' <<<"$mout"; then ok "teeth-j-sig: hash-less mutant fails to name the mtime-restoring suite → the content hash has real teeth"
    else no "teeth-j-sig: mutant still names the suite — mutation not exercised (THEATER)"; fi
  fi
  # Mutation (item 2): make the non-GNU cause say 'not on PATH'; the non-GNU case must then lose its reason.
  echo "-- teeth: misname the non-GNU DEGRADED cause; the exact reason must disappear --"
  w="$(mut_workdir teeth-j-reason)"
  mkfix_sh "$w/a.test.sh" 1 0 0
  _trbin="$TMP/teeth-reason-bin"; mkdir -p "$_trbin"
  { printf '#!/bin/sh\n'; printf 'echo "not the real thing"\n'; } > "$_trbin/parallel"; chmod +x "$_trbin/parallel"
  if ! mutant_sed "$SUT" "$w/run-all.sh" 's/is not GNU parallel"/is not on PATH"/' 2>"$w/mutant.err"; then
    no "teeth-j-reason: could not build a valid mutant: $(cat "$w/mutant.err")"
  else
    mout="$(PATH="$_trbin:$PATH" bash "$w/run-all.sh" -j 2 2>&1)"
    if ! grep -qF 'is not GNU parallel' <<<"$mout"; then ok "teeth-j-reason: misnamed-cause mutant loses 'is not GNU parallel' → the reason assertion has real teeth"
    else no "teeth-j-reason: mutant still says 'is not GNU parallel' — mutation not exercised (THEATER)"; fi
  fi
fi

# --- Teeth for the per-run TMPDIR root (kit issue #1277 slice 3) -------------------------------
# Each mutant is built through lib/mutant.sh (refuses empty / identical / syntax-broken ones) and run
# on the fixture of the matching 38* case; the assertion is the SPECIFIC symptom, not "it differed".
if [ "${1:-}" = "--prove-teeth" ]; then
  # tmpd_mut <name> <sed-expr> — builds the mutant run-all.sh in a fresh workdir ($w), 0 on success.
  tmpd_mut(){ w="$(mut_workdir "$1")"
    if ! mutant_sed "$SUT" "$w/run-all.sh" "$2" 2>"$w/mutant.err"; then no "$1: could not build a valid mutant: $(cat "$w/mutant.err")"; return 1; fi; }
  tmpd_run(){ _tr="$TMP/$1-calltmp"; mkdir -p "$_tr"; shift; mout="$(TMPDIR="$_tr" bash "$w/run-all.sh" "$@" 2>&1)"; _trc=$?; }

  echo "-- teeth: stop exporting the per-suite TMPDIR; every suite must see the SAME TMPDIR (case 38a) --"
  if tmpd_mut teeth-tmpd-export 's/TMPDIR="\$_st" bash/bash/'; then
    tmpfix_clean "$w/a.test.sh"; tmpfix_clean "$w/b.test.sh"
    tmpd_run teeth-tmpd-export
    if [ "$(grep 'TMPDIR_SEEN=' <<<"$mout" | sort -u | wc -l)" -eq 1 ]; then
      ok "teeth-tmpd-export: without the export both suites share one TMPDIR → the per-suite subdir has real teeth"
    else no "teeth-tmpd-export: mutant still isolates the suites — mutation not exercised (THEATER)"; fi
  fi
  echo "-- teeth: skip recording leftovers; the leaking suite must vanish from the line (case 38b) --"
  if tmpd_mut teeth-tmpd-record 's/^  \[\[ -n "\$_o" \]\] || return 0$/  return 0/'; then
    tmpfix_leak "$w/a-leaky.test.sh" 2
    tmpd_run teeth-tmpd-record
    if grep -qF 'TMPDIR leftovers: 0 — []' <<<"$mout"; then
      ok "teeth-tmpd-record: recording-less mutant reports 0 for a leaking suite → the leftover check has real teeth"
    else no "teeth-tmpd-record: mutant still reports the leak — mutation not exercised (THEATER) :: $(grep -F 'TMPDIR leftovers' <<<"$mout")"; fi
  fi
  echo "-- teeth: ignore --require-clean-tmp in the exit decision; a leak must then exit 0 (case 38c) --"
  if tmpd_mut teeth-tmpd-exit '/SENTINEL-REQUIRE-CLEAN-TMP-EXIT/,+2s/\[\[ -n "\$REQUIRE_CLEAN_TMP" \]\]/false/'; then
    tmpfix_leak "$w/a-leaky.test.sh" 2
    tmpd_run teeth-tmpd-exit --require-clean-tmp
    if [ "$_trc" -eq 0 ]; then ok "teeth-tmpd-exit: gate-less mutant exits 0 on a leak → --require-clean-tmp has real teeth"
    else no "teeth-tmpd-exit: mutant still fails the run (rc=$_trc) — mutation not exercised (THEATER)"; fi
  fi
  echo "-- teeth: do not remove the root on exit; the caller's TMPDIR must keep our leftovers (case 38a) --"
  if tmpd_mut teeth-tmpd-cleanup 's/^    rm -rf "\$RUN_TMP_ROOT"$/    :/'; then
    tmpfix_clean "$w/a.test.sh"
    tmpd_run teeth-tmpd-cleanup
    if [ -n "$(ls -A "$_tr")" ]; then ok "teeth-tmpd-cleanup: cleanup-less mutant leaves the root behind → the EXIT removal has real teeth"
    else no "teeth-tmpd-cleanup: mutant still removed the root — mutation not exercised (THEATER)"; fi
    rm -rf "$_tr"
  fi
  if [ "$have_gnu_parallel" -eq 1 ]; then
    echo "-- teeth: drop the -j worker's TMPDIR export; the leak must go unattributed under -j (case 38j) --"
    if tmpd_mut teeth-tmpd-jexport 's/export TMPDIR="\$RUN_TMP_ROOT\/\$idx"/:/'; then
      tmpfix_leak "$w/a-leaky.test.sh" 2
      tmpd_run teeth-tmpd-jexport -j 2
      if grep -qF 'TMPDIR leftovers: 0 — []' <<<"$mout"; then ok "teeth-tmpd-jexport: export-less -j worker reports 0 for a leaking suite → the worker export has real teeth"
      else no "teeth-tmpd-jexport: mutant still reports the leak — mutation not exercised (THEATER)"; fi
    fi
  else skip_j "teeth-tmpd-jexport"; fi
  echo "-- teeth: treat a missing per-suite TMPDIR as a scan error; a suite that removes its TMPDIR must go DEGRADED (case 38f) --"
  if tmpd_mut teeth-tmpd-absent '/SENTINEL-TMPDIR-ABSENT/{n;d}'; then
    { printf '#!/usr/bin/env bash\n'; printf 'rm -rf "$TMPDIR"\n'; printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"; } > "$w/a-rmtmp.test.sh"
    tmpd_run teeth-tmpd-absent --require-clean-tmp
    if [ "$_trc" -eq 1 ] && grep -qF 'DEGRADED' <<<"$mout"; then ok "teeth-tmpd-absent: absent-as-error mutant goes DEGRADED → the absent-vs-error split has real teeth"
    else no "teeth-tmpd-absent: mutant still treats absent as clean — mutation not exercised (THEATER)"; fi
  fi
  echo "-- teeth: drop the creation-failure record; a suite without a TMPDIR subdir must then read as a clean 0 (case 38g) --"
  if tmpd_mut teeth-tmpd-create '/SENTINEL-TMPDIR-CREATE-FAILED/{n;s/.*/    :/}'; then
    tmpfix_clean "$w/a-first.test.sh"; tmpfix_clean "$w/b-second.test.sh"
    _tcbin="$TMP/teeth-tmpd-create-bin"; mkdir -p "$_tcbin"
    { printf '#!/bin/sh\n'; printf 'case "$*" in */2) exit 1 ;; esac\n'; printf 'exec %s "$@"\n' "$(command -v mkdir)"; } > "$_tcbin/mkdir"; chmod +x "$_tcbin/mkdir"
    mout="$(PATH="$_tcbin:$PATH" bash "$w/run-all.sh" --require-clean-tmp 2>&1)"; _trc=$?
    if [ "$_trc" -eq 0 ] && ! grep -qF 'TMPDIR scan: DEGRADED' <<<"$mout"; then ok "teeth-tmpd-create: record-less mutant reads the uncreated subdir as clean → the creation-failure record has real teeth"
    else no "teeth-tmpd-create: mutant still reports DEGRADED (rc=$_trc) — mutation not exercised (THEATER)"; fi
  fi
  echo "-- teeth: drop the PAR_DIR initialisation; an inherited PAR_DIR must then be removed by a serial run (case 38h) --"
  if tmpd_mut teeth-tmpd-pardir '/SENTINEL-PAR-DIR-INIT/,+2{/^PAR_DIR=""$/d;/^_par_dir_created=""$/s/.*/_par_dir_created=1/}'; then
    mkfix_sh "$w/a.test.sh" 1 0 0
    _tpsent="$TMP/teeth-tmpd-pardir-sentinel"; mkdir -p "$_tpsent"; : > "$_tpsent/keep"
    PAR_DIR="$_tpsent" bash "$w/run-all.sh" >/dev/null 2>&1
    if [ ! -e "$_tpsent/keep" ]; then ok "teeth-tmpd-pardir: init-less mutant deletes the inherited PAR_DIR → the init and the created-flag have real teeth"
    else no "teeth-tmpd-pardir: mutant left the sentinel alone — mutation not exercised (THEATER)"; fi
  fi
  if command -v node >/dev/null 2>&1; then
    echo "-- teeth: stop exporting TMPDIR to node suites; the node suite must see the caller's TMPDIR (case 38i) --"
    if tmpd_mut teeth-tmpd-node 's/TMPDIR="\$_st" node/node/'; then
      { printf "console.log('TMPDIR_SEEN=' + process.env.TMPDIR);\n"; printf "console.log('== 1 passed %s 0 failed ==');\n" "$MID"; } > "$w/n.test.mjs"
      tmpd_run teeth-tmpd-node
      # Positive: the export-less node suite sees EXACTLY the caller's TMPDIR (the run's own root path),
      # not a negated GNU-mktemp-shaped pattern that could never match elsewhere (kit issue #1645).
      if grep -qE "^TMPDIR_SEEN=${_tr}\$" <<<"$mout"; then ok "teeth-tmpd-node: export-less node branch sees the caller's TMPDIR → the node export has real teeth"
      else no "teeth-tmpd-node: mutant still isolates the node suite — mutation not exercised (THEATER)"; fi
    fi
  fi
  echo "-- teeth: --keep-tmp ignored in the cleanup; the kept path must then not exist (case 38m) --"
  if tmpd_mut teeth-tmpd-keep 's/^  if \[\[ -n "\$RUN_TMP_ROOT" && -z "\$KEEP_TMP" \]\]; then$/  if [[ -n "$RUN_TMP_ROOT" ]]; then/'; then
    tmpfix_leak "$w/a-leaky.test.sh" 2
    tmpd_run teeth-tmpd-keep --keep-tmp
    _tkp="$(sed -n 's/^TMPDIR kept: //p' <<<"$mout")"
    if [ -n "$_tkp" ] && [ ! -e "$_tkp" ]; then ok "teeth-tmpd-keep: keep-less mutant removes the root it names → the --keep-tmp guard has real teeth"
    else no "teeth-tmpd-keep: mutant still kept the root — mutation not exercised (THEATER)"; fi
    rm -rf "$_tr"
  fi
  echo "-- teeth: drop the early --keep-tmp stderr line; it must then vanish (case 38m) --"
  if tmpd_mut teeth-tmpd-early '/SENTINEL-KEEP-TMP-EARLY/{n;d}'; then
    tmpfix_clean "$w/a.test.sh"
    tmpd_run teeth-tmpd-early --keep-tmp
    rm -rf "$_tr"
    if ! grep -qF 'run-all.sh: --keep-tmp: per-run TMPDIR root kept at' <<<"$mout"; then ok "teeth-tmpd-early: line-less mutant never names the root early → the early line has real teeth"
    else no "teeth-tmpd-early: mutant still prints the early line — mutation not exercised (THEATER)"; fi
  fi
  echo "-- teeth: count leftovers by lines again; a newline-named entry must then count twice (case 38l) --"
  if tmpd_mut teeth-tmpd-count "s/-exec printf '\.%\.0s' {} +/-print/;s/^  _n=\${#_o}\$/  _n=\"\$(printf '%s\\\\n' \"\$_o\" | wc -l)\"/"; then
    { printf '#!/usr/bin/env bash\n'; printf 'touch "$TMPDIR/a\nb"\n'; printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"; } > "$w/x.test.sh"
    tmpd_run teeth-tmpd-count
    if grep -qF 'TMPDIR leftovers: 2 — [x.test.sh: 2]' <<<"$mout"; then ok "teeth-tmpd-count: line-counting mutant counts the newline name twice → the one-entry-per-name count has real teeth"
    else no "teeth-tmpd-count: mutant still counts one — mutation not exercised (THEATER) :: $(grep -F 'TMPDIR leftovers' <<<"$mout")"; fi
  fi
  echo "-- teeth: print the scan clause unconditionally; a creation failure alone must then show 'could not scan ... []' (case 38k) --"
  if tmpd_mut teeth-tmpd-clauses 's/^    if \[\[ \${#tmp_scan_failed\[@\]} -gt 0 \]\]; then _ts_names=/    if true; then _ts_names=/'; then
    tmpfix_clean "$w/a-first.test.sh"; tmpfix_clean "$w/b-second.test.sh"
    _tcbin="$TMP/teeth-tmpd-clauses-bin"; mkdir -p "$_tcbin"
    { printf '#!/bin/sh\n'; printf 'case "$*" in */2) exit 1 ;; esac\n'; printf 'exec %s "$@"\n' "$(command -v mkdir)"; } > "$_tcbin/mkdir"; chmod +x "$_tcbin/mkdir"
    mout="$(PATH="$_tcbin:$PATH" bash "$w/run-all.sh" 2>&1)"
    if grep -qF 'could not scan the TMPDIR of []' <<<"$mout"; then ok "teeth-tmpd-clauses: unconditional-clause mutant prints the empty scan clause → the only-applicable-clauses guard has real teeth"
    else no "teeth-tmpd-clauses: mutant still omits the empty clause — mutation not exercised (THEATER)"; fi
  fi
  if [ "$have_gnu_parallel" -eq 1 ]; then
    echo "-- teeth: drop the -j worker's .tmpfail marker; a creation failure under -j must then read as clean (case 38g) --"
    if tmpd_mut teeth-tmpd-tmpfail 's/else : > "\$PAR_DIR\/\$idx\.tmpfail"; fi/else :; fi/'; then
      tmpfix_clean "$w/a-first.test.sh"; tmpfix_clean "$w/b-second.test.sh"
      _tcbin="$TMP/teeth-tmpd-tmpfail-bin"; mkdir -p "$_tcbin"
      { printf '#!/bin/sh\n'; printf 'case "$*" in */2) exit 1 ;; esac\n'; printf 'exec %s "$@"\n' "$(command -v mkdir)"; } > "$_tcbin/mkdir"; chmod +x "$_tcbin/mkdir"
      mout="$(PATH="$_tcbin:$PATH" bash "$w/run-all.sh" -j 2 2>&1)"
      if ! grep -qF 'TMPDIR scan: DEGRADED' <<<"$mout"; then ok "teeth-tmpd-tmpfail: marker-less -j worker hides the creation failure → the .tmpfail marker has real teeth"
      else no "teeth-tmpd-tmpfail: mutant still reports DEGRADED — mutation not exercised (THEATER)"; fi
    fi
    echo "-- teeth: accept any RUN_ALL_ATTRIBUTION_TIMEOUT; the typed invalid-value line must then vanish (case j15) --"
    w="$(mut_workdir teeth-j-timeout)"; mkdir -p "${w%/toolbelt/tests}/install"
    mkfix_leaky "$w/a-leaky.test.sh"; mkfix_sh "$w/b-clean.test.sh" 1 0 0
    if ! mutant_sed "$SUT" "$w/run-all.sh" 's/\^\[1-9\]\[0-9\]\*\$/./' 2>"$w/mutant.err"; then
      no "teeth-j-timeout: could not build a valid mutant: $(cat "$w/mutant.err")"
    else
      mout="$(cd "$TMP" && RUN_ALL_ATTRIBUTION_TIMEOUT=abc bash "$w/run-all.sh" -j 2 2>&1)"
      if ! grep -qF 'is not a positive integer' <<<"$mout"; then ok "teeth-j-timeout: validation-less mutant loses the typed line → the timeout validation has real teeth"
      else no "teeth-j-timeout: mutant still validates — mutation not exercised (THEATER)"; fi
    fi
    echo "-- teeth: drop the whole-second window fallback; a %N-less date must then DEGRADE the attribution (case j16) --"
    w="$(mut_workdir teeth-j-datefb)"; mkdir -p "${w%/toolbelt/tests}/install"
    mkfix_leaky "$w/a-leaky.test.sh"; mkfix_sh "$w/b-clean.test.sh" 1 0 0
    if ! mutant_sed "$SUT" "$w/run-all.sh" 's/\*\[!0-9\.\]\*) _v="\$(date +%s 2>\/dev\/null)" ;;/*[!0-9.]*) ;;/' 2>"$w/mutant.err"; then
      no "teeth-j-datefb: could not build a valid mutant: $(cat "$w/mutant.err")"
    else
      mout="$(cd "$TMP" && PATH="$_j16bin:$PATH" bash "$w/run-all.sh" -j 2 2>&1)"
      if grep -qF 'no suite run window' <<<"$mout" || grep -qF "no suite window matches" <<<"$mout"; then ok "teeth-j-datefb: fallback-less mutant loses the run windows → the whole-second fallback has real teeth"
      else no "teeth-j-datefb: mutant still attributes — mutation not exercised (THEATER)"; fi
    fi
    echo "-- teeth: never widen the whole-second window tolerance; the late write must then go unmatched (case j17) --"
    w="$(mut_workdir teeth-j-widen)"; mkdir -p "${w%/toolbelt/tests}/install"
    mkfix_late "$w/a-late.test.sh"; mkfix_sh "$w/b-clean.test.sh" 1 0 0
    if ! mutant_sed "$SUT" "$w/run-all.sh" 's/_wt="\$_tol"; \[\[ "\$_ws\$_we" == \*\.\* \]\] || _wt="\$ATTR_TOL_COARSE"/_wt="$_tol"/' 2>"$w/mutant.err"; then
      no "teeth-j-widen: could not build a valid mutant: $(cat "$w/mutant.err")"
    else
      mout="$(cd "$TMP" && PATH="$_j16bin:$PATH" bash "$w/run-all.sh" -j 2 2>&1)"
      rm -f "${w%/toolbelt/tests}/install/leak.MUTANT.sh"
      if ! grep -qF 'a-late.test.sh leaked:' <<<"$mout"; then ok "teeth-j-widen: widening-less mutant misses the late write → the 1 s tolerance has real teeth"
      else no "teeth-j-widen: mutant still names the suite — mutation not exercised (THEATER)"; fi
    fi
  else skip_j "teeth-tmpd-tmpfail / teeth-j-timeout / teeth-j-datefb / teeth-j-widen"; fi
  echo "-- teeth: swallow the DEGRADED reason when the root cannot be created (case 38e) --"
  if tmpd_mut teeth-tmpd-degraded 's/^  TMPDIR_DEGRADED_REASON="the per-run TMPDIR root.*$/  :/'; then
    mkfix_sh "$w/a.test.sh" 1 0 0
    _tdbin="$TMP/teeth-tmpd-degraded-bin"; mkdir -p "$_tdbin"
    { printf '#!/bin/sh\n'; printf 'for a in "$@"; do [ "$a" = "-d" ] && exit 1; done\n'; printf 'exec %s "$@"\n' "$(command -v mktemp)"; } > "$_tdbin/mktemp"; chmod +x "$_tdbin/mktemp"
    mout="$(PATH="$_tdbin:$PATH" bash "$w/run-all.sh" 2>&1)"
    if grep -qF 'TMPDIR leftovers: 0 — []' <<<"$mout" && ! grep -qF 'TMPDIR leftovers: DEGRADED' <<<"$mout"; then
      ok "teeth-tmpd-degraded: reason-less mutant reads an uncreatable root as a confident 0 → the DEGRADED state has real teeth"
    else no "teeth-tmpd-degraded: mutant still reports DEGRADED — mutation not exercised (THEATER)"; fi
  fi
fi

# 38 — --lane passthrough (kit issue #1821 item 2): `--lane <name>` / `--lane=<name>` exports RSDD_TEST_LANE to every
#      suite (validated through tests/lib/test-lane.sh, fail closed); no flag leaves the caller's ambient value untouched.
mklane_fix(){ # workdir — a suite that records the RSDD_TEST_LANE it saw ("<unset>" when absent) and prints a valid summary
  mkdir -p "$1/lib"; cp "$HERE/lib/test-lane.sh" "$1/lib/test-lane.sh"
  { printf '#!/usr/bin/env bash\n'
    printf 'printf "%%s\\n" "${RSDD_TEST_LANE-<unset>}" >> "%s"\n' "$TMP/lane-seen.txt"
    printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
  } > "$1/lane.test.sh"
}
w="$(newdir c38)"; mklane_fix "$w"
_c38bad=""
for _la in "--lane slow:slow" "--lane=all:all" "--lane fast:fast" "--prove-teeth --lane slow:slow" "-j 2 --lane all:all"; do
  rm -f "$TMP/lane-seen.txt"; _largs="${_la%:*}"; _want="${_la##*:}"
  # shellcheck disable=SC2086
  out="$(env -u RSDD_TEST_LANE bash "$w/run-all.sh" $_largs 2>&1)"; rc=$?
  _seen="$(cat "$TMP/lane-seen.txt" 2>/dev/null)"
  # -j without GNU parallel falls back to a typed DEGRADED serial run, which must carry the lane too.
  if [ "$rc" -ne 0 ] || [ "$_seen" != "$_want" ] || ! grep -qF "Lane: $_want" <<<"$out"; then _c38bad="$_c38bad [$_largs rc=$rc seen=$_seen]"; fi
done
rm -f "$TMP/lane-seen.txt"; env RSDD_TEST_LANE=slow bash "$w/run-all.sh" >/dev/null 2>&1
[ "$(cat "$TMP/lane-seen.txt" 2>/dev/null)" = slow ] || _c38bad="$_c38bad [ambient slow not preserved]"
rm -f "$TMP/lane-seen.txt"; env -u RSDD_TEST_LANE bash "$w/run-all.sh" >/dev/null 2>&1
[ "$(cat "$TMP/lane-seen.txt" 2>/dev/null)" = "<unset>" ] || _c38bad="$_c38bad [no flag must not invent a lane]"
if [ -z "$_c38bad" ]; then ok "lane: --lane <name> / --lane=<name> exports RSDD_TEST_LANE to suites (serial, teeth, -j); no flag leaves the ambient value alone"
else no "lane passthrough regressed:$_c38bad"; fi
# Invalid or missing value, and an absent lib, are refused with exit 2 before any suite runs.
_c38bad=""
for _la in "--lane garbage" "--lane=" "--lane" "--lane=SLOW" "--prove-teeth --lane"; do
  rm -f "$TMP/lane-seen.txt"
  # shellcheck disable=SC2086
  out="$(bash "$w/run-all.sh" $_la 2>&1)"; rc=$?
  if [ "$rc" -ne 2 ] || ! grep -qF 'invalid --lane value' <<<"$out" || [ -e "$TMP/lane-seen.txt" ]; then _c38bad="$_c38bad [$_la rc=$rc]"; fi
done
# Isolation (kit issue #1862): build a complete isolated toolbelt copy under $TMP (lib included), then remove the lib
# THERE; the real lib is never moved or hidden. The $TMP path guard is defensive only (lexical; newdir always builds under
# $TMP); the REAL check is the sha1 of the real lib before/after. Unique dir: c38b is case 38b's leaky-suite directory.
w2="$(newdir c38-lane-absent-lib)"; mkfix_sh "$w2/a.test.sh" 1 0 0
_real_lane_lib="$HERE/lib/test-lane.sh"
_real_lane_sha="$(sha1sum "$_real_lane_lib" | awk '{print $1}')"
mkdir -p "$w2/lib"; cp "$_real_lane_lib" "$w2/lib/test-lane.sh"
case "$w2/lib/test-lane.sh" in "$TMP"/*) rm -f "$w2/lib/test-lane.sh" ;; *) _c38bad="$_c38bad [isolated lib path outside \$TMP]" ;; esac
out="$(bash "$w2/run-all.sh" --lane slow 2>&1)"; rc=$?
[ "$(sha1sum "$_real_lane_lib" | awk '{print $1}')" = "$_real_lane_sha" ] || _c38bad="$_c38bad [real lib modified]"
if [ "$rc" -ne 2 ] || ! grep -qF 'is absent' <<<"$out"; then _c38bad="$_c38bad [absent lib rc=$rc]"; fi
# run nothing: the refusal precedes every suite, so no aggregate block and no suite banner may appear
if grep -qF 'AGGREGATE RESULT' <<<"$out" || grep -qF 'a.test.sh' <<<"$out"; then _c38bad="$_c38bad [absent lib: a suite ran]"; fi
if [ -z "$_c38bad" ]; then ok "lane: garbage / empty / missing value and an absent lib exit 2 and run nothing (fail closed)"
else no "lane refusal regressed:$_c38bad"; fi

if [ "${1:-}" = "--prove-teeth" ]; then
  echo "-- teeth: drop the RSDD_TEST_LANE export; suites must then NOT see the lane --"
  w="$(mut_workdir teeth-lane-export)"; mklane_fix "$w"
  if ! mutant_sed "$SUT" "$w/run-all.sh" '/SENTINEL-LANE-EXPORT/d' 2>"$w/mutant.err"; then
    no "teeth-lane-export: could not build a valid mutant: $(cat "$w/mutant.err")"
  else
    rm -f "$TMP/lane-seen.txt"; env -u RSDD_TEST_LANE bash "$w/run-all.sh" --lane slow >/dev/null 2>&1
    if [ "$(cat "$TMP/lane-seen.txt" 2>/dev/null)" = "<unset>" ]; then ok "teeth-lane-export: export-less mutant hides the lane from suites -> the passthrough has real teeth"
    else no "teeth-lane-export: mutant still delivered the lane — mutation not exercised (THEATER)"; fi
  fi
  echo "-- teeth: skip lane validation; '--lane garbage' must then be ACCEPTED --"
  w="$(mut_workdir teeth-lane-validate)"; mklane_fix "$w"
  if ! mutant_sed "$SUT" "$w/run-all.sh" 's/if ! RSDD_TEST_LANE="\$v" rsdd_lane >\/dev\/null; then/if false; then/' 2>"$w/mutant.err"; then
    no "teeth-lane-validate: could not build a valid mutant: $(cat "$w/mutant.err")"
  else
    bash "$w/run-all.sh" --lane garbage >/dev/null 2>&1; mrc=$?
    if [ "$mrc" -eq 0 ]; then ok "teeth-lane-validate: validation-less mutant accepts a garbage lane -> the fail-closed check has real teeth"
    else no "teeth-lane-validate: mutant still refused (rc=$mrc) — mutation not exercised (THEATER)"; fi
  fi
fi

# --- Teeth for the default rsdd root check (kit issue #2164) -----------------------------------
if [ "${1:-}" = "--prove-teeth" ]; then
  # rsm_mut <name> <sed-expr> — mutant run-all.sh in a fresh workdir ($w); rsm_run <name> [args] runs it
  # against a private default root ($_rsr, prepared by the caller) and sets mout/_trc.
  rsm_mut(){ w="$(mut_workdir "$1")"
    if ! mutant_sed "$SUT" "$w/run-all.sh" "$2" 2>"$w/mutant.err"; then no "$1: could not build a valid mutant: $(cat "$w/mutant.err")"; return 1; fi; }
  rsm_run(){ _tr="$TMP/$1-calltmp"; mkdir -p "$_tr"; shift; mout="$(TMPDIR="$_tr" RUN_ALL_DEFAULT_RSDD_ROOT="$_rsr" bash "$w/run-all.sh" "$@" 2>&1)"; _trc=$?; }

  echo "-- teeth: never fold default-root entries into the leftovers; a leaking suite must vanish (case 38r) --"
  if rsm_mut teeth-rsdd-count 's/^  if \[\[ "\$_n" -gt 0 \]\]; then$/  if false; then/'; then
    _rsr="$TMP/teeth-rsdd-count-rsdd"; rm -rf "$_rsr"; rsddfix_leak "$w/a-rsdd.test.sh" 2
    rsm_run teeth-rsdd-count
    if grep -qF 'TMPDIR leftovers: 0 — []' <<<"$mout"; then ok "teeth-rsdd-count: count-less mutant reports 0 for a suite leaking into the default root → the check has real teeth"
    else no "teeth-rsdd-count: mutant still reports the leak — mutation not exercised (THEATER) :: $(grep -F 'TMPDIR leftovers' <<<"$mout")"; fi
  fi
  echo "-- teeth: do not report removals; a suite deleting a pre-existing entry must then read clean (case 38r5) --"
  if rsm_mut teeth-rsdd-removed 's/^  if \[\[ "\$_r" -gt 0 \]\]; then$/  if false; then/'; then
    _rsr="$TMP/teeth-rsdd-removed-rsdd"; rm -rf "$_rsr"; mkdir -p "$_rsr"; : > "$_rsr/theirs"
    { printf '#!/usr/bin/env bash\nrm -f "$RUN_ALL_DEFAULT_RSDD_ROOT/theirs"\necho "== 1 passed %s 0 failed =="\n' "$MID"; } > "$w/a-rm.test.sh"
    rsm_run teeth-rsdd-removed --require-clean-tmp
    if [ "$_trc" -eq 0 ] && grep -qF 'TMPDIR leftovers: 0 — []' <<<"$mout"; then ok "teeth-rsdd-removed: removal-blind mutant reads clean → the removed-entry report has real teeth"
    else no "teeth-rsdd-removed: mutant still reports the removal (rc=$_trc) — mutation not exercised (THEATER)"; fi
  fi
  echo "-- teeth: skip the per-suite check; the leak must vanish (case 38r wiring) --"
  if rsm_mut teeth-rsdd-wire '/^    _check_rsdd_default_root "\$base"$/d'; then
    _rsr="$TMP/teeth-rsdd-wire-rsdd"; rm -rf "$_rsr"; rsddfix_leak "$w/a-rsdd.test.sh" 2
    rsm_run teeth-rsdd-wire
    if grep -qF 'TMPDIR leftovers: 0 — []' <<<"$mout"; then ok "teeth-rsdd-wire: a runner that never calls the check reports 0 → the per-suite wiring has real teeth"
    else no "teeth-rsdd-wire: mutant still reports the leak — mutation not exercised (THEATER)"; fi
  fi
  echo "-- teeth: no baseline snapshot; a pre-existing entry must then be blamed on the first suite (case 38r) --"
  if rsm_mut teeth-rsdd-baseline 's/^_rsdd_snapshot$/:/'; then
    _rsr="$TMP/teeth-rsdd-baseline-rsdd"; rm -rf "$_rsr"; mkdir -p "$_rsr"; : > "$_rsr/pre-existing"; rsddfix_leak "$w/a-rsdd.test.sh" 2
    rsm_run teeth-rsdd-baseline
    if grep -qF 'a-rsdd.test.sh: 3 (in' <<<"$mout"; then ok "teeth-rsdd-baseline: baseline-less mutant blames a pre-existing entry on the suite → the snapshot has real teeth"
    else no "teeth-rsdd-baseline: mutant still counts only the new entries — mutation not exercised (THEATER) :: $(grep -F 'TMPDIR leftovers' <<<"$mout")"; fi
  fi
  echo "-- teeth: no roll-forward; a clean suite after a leaking one must then be named too (case 38r) --"
  if rsm_mut teeth-rsdd-roll '/^  _rsdd_prev=(); for _k in "\${!_rsdd_cur\[@\]}"; do _rsdd_prev\["\$_k"\]=1; done$/d'; then
    _rsr="$TMP/teeth-rsdd-roll-rsdd"; rm -rf "$_rsr"; rsddfix_leak "$w/a-rsdd.test.sh" 2; tmpfix_clean "$w/b-clean.test.sh"
    rsm_run teeth-rsdd-roll
    if grep -qF 'b-clean.test.sh: 2 (in' <<<"$mout"; then ok "teeth-rsdd-roll: roll-forward-less mutant re-blames the next suite → the roll-forward has real teeth"
    else no "teeth-rsdd-roll: mutant still blames only the leaker — mutation not exercised (THEATER) :: $(grep -F 'TMPDIR leftovers' <<<"$mout")"; fi
  fi
  if [ "$(id -u)" -ne 0 ]; then
    echo "-- teeth: swallow the scan failure; an unreadable root must then read as a confident clean run (case 38r4) --"
    if rsm_mut teeth-rsdd-scanfail 's/_rsdd_base_failed=1; tmp_scan_failed+=(.*); fi$/_rsdd_base_failed=1; fi/'; then
      _rsr="$TMP/teeth-rsdd-scanfail-rsdd"; rm -rf "$_rsr"; mkdir -p "$_rsr"; chmod 000 "$_rsr"; tmpfix_clean "$w/a.test.sh"
      rsm_run teeth-rsdd-scanfail --require-clean-tmp; chmod 755 "$_rsr"
      if [ "$_trc" -eq 0 ] && ! grep -qF 'DEGRADED' <<<"$mout"; then ok "teeth-rsdd-scanfail: failure-swallowing mutant passes an unscannable root → the typed DEGRADED has real teeth"
      else no "teeth-rsdd-scanfail: mutant still reports the failure (rc=$_trc) — mutation not exercised (THEATER)"; fi
    fi
  fi
  if [ "$have_gnu_parallel" -eq 1 ]; then
    echo "-- teeth: skip the batch check under -j; the leak must vanish (case 38rj) --"
    if rsm_mut teeth-rsdd-jwire '/^  _check_rsdd_default_root "-j batch (default rsdd root/d'; then
      _rsr="$TMP/teeth-rsdd-jwire-rsdd"; rm -rf "$_rsr"; rsddfix_leak "$w/a-rsdd.test.sh" 2; tmpfix_clean "$w/b-clean.test.sh"
      rsm_run teeth-rsdd-jwire -j 2
      if grep -qF 'TMPDIR leftovers: 0 — []' <<<"$mout"; then ok "teeth-rsdd-jwire: batch-check-less mutant misses a -j leak → the -j wiring has real teeth"
      else no "teeth-rsdd-jwire: mutant still reports the leak — mutation not exercised (THEATER)"; fi
    fi
  fi
fi

# 39 — suite tiers (kit issue #2203): `--tier core|extras|all` (default core) selects suites by the strictly parsed
#      suite-tiers.txt manifest ("<repo-relative suite> extras <reason>"). Every refusal is typed and exits non-zero BEFORE any
#      suite runs; an absent manifest is DEGRADED (run everything, exit 1) — a renamed suite must never silently drop out.
# tier_man <tooldir> [LINE...] — overwrite the fixture manifest; each LINE is written verbatim (one per line)
tier_man(){ local d="$1"; shift; if [ $# -eq 0 ]; then : > "$d/suite-tiers.txt"; else printf '%s\n' "$@" > "$d/suite-tiers.txt"; fi; }
TR='research-sdd/toolbelt/tests'
IR='research-sdd/install/tests'
# tier_tree <name> — 3 toolbelt suites a/b/c + 1 install suite i, manifest: b is extras. Prints the tests dir.
tier_tree(){
  local w; w="$(newdir "$1")"
  mkfix_sh "$w/a.test.sh" 1 0 0; mkfix_sh "$w/b.test.sh" 1 0 0; mkfix_sh "$w/c.test.sh" 1 0 0
  mkfix_sh "$(install_dir_for "$w")/i.test.sh" 1 0 0
  tier_man "$w" "# one extras suite" "$TR/b.test.sh extras category E VM/dynamic sandbox (#2203)"
  printf '%s' "$w"
}
ran_of(){ local s o=""; for s in a b c i; do grep -qF "== $s.test.sh ==" <<<"$1" && o="$o$s"; done; printf '%s' "$o"; }  # which fixture suites streamed their banner

w="$(tier_tree c39a)"
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && [ "$(ran_of "$out")" = "aci" ] && grep -qxF 'Tier: core — 3 of 4 suites (excluded: 1)' <<<"$out"; then
  ok "tier: the default is core — the extras suite is excluded, the Tier line says so"
else no "tier default wrong: rc=$rc ran=$(ran_of "$out") tier=[$(grep -E '^Tier' <<<"$out" | tr '\n' '|')]"; fi

out="$(bash "$w/run-all.sh" --tier extras 2>&1)"; rc=$?; ex_ran="$(ran_of "$out")"; ex_ok=""; grep -qxF 'Tier: extras — 1 of 4 suites (excluded: 3)' <<<"$out" && ex_ok=1
out="$(bash "$w/run-all.sh" --tier=all 2>&1)"; rc2=$?
if [ "$rc" -eq 0 ] && [ "$ex_ran" = "b" ] && [ -n "$ex_ok" ] && [ "$rc2" -eq 0 ] && [ "$(ran_of "$out")" = "abci" ] \
   && grep -qxF 'Tier: all — 4 of 4 suites (excluded: 0)' <<<"$out"; then
  ok "tier: --tier extras runs only the manifest suites, --tier=all runs everything"
else no "tier extras/all wrong: rc=$rc ran=$ex_ran ok=$ex_ok rc2=$rc2 ran2=$(ran_of "$out")"; fi

# invalid --tier value: exit 2 before any suite runs (no aggregate, no banner)
bad=""
for a in "--tier bogus" "--tier CORE" "--tier=" "--tier" "--tier=core,extras"; do
  # shellcheck disable=SC2086
  out="$(bash "$w/run-all.sh" $a 2>&1)"; rc=$?
  { [ "$rc" -eq 2 ] && [ -z "$(ran_of "$out")" ] && ! grep -qF 'AGGREGATE' <<<"$out" && grep -qF 'invalid --tier value' <<<"$out"; } || bad="$bad [$a rc=$rc]"
done
[ -z "$bad" ] && ok "tier: an invalid or missing --tier value exits 2 before any suite runs" || no "tier arg validation:$bad"

# --list-suites honours the tier; core + extras == all
core_l="$(bash "$w/run-all.sh" --list-suites 2>/dev/null)"; ext_l="$(bash "$w/run-all.sh" --list-suites --tier extras 2>/dev/null)"; all_l="$(bash "$w/run-all.sh" --tier all --list-suites 2>/dev/null)"
if [ "$(wc -l <<<"$core_l")" -eq 3 ] && [ "$ext_l" = "$TR/b.test.sh" ] && [ "$(wc -l <<<"$all_l")" -eq 4 ] \
   && ! grep -qF "$TR/b.test.sh" <<<"$core_l" && [ "$(printf '%s\n%s\n' "$core_l" "$ext_l" | LC_ALL=C sort)" = "$all_l" ]; then
  ok "tier: --list-suites lists the tier's suites (core excludes extras, core+extras == all)"
else no "tier list wrong: core=[$(tr '\n' ' ' <<<"$core_l")] extras=[$ext_l] all=$(wc -l <<<"$all_l")"; fi

# invalid manifests are typed errors and exit 1 before any suite runs; every line must be judged (none silently skipped)
bad=""
while IFS='|' read -r label l1 l2 l3; do
  w="$(tier_tree "c39inv-$label")"; tier_man "$w" "$l1" "$l2" "$l3"
  out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?
  { [ "$rc" -eq 1 ] && [ -z "$(ran_of "$out")" ] && grep -qF 'Tier: INVALID' <<<"$out"; } || bad="$bad [$label rc=$rc ran=$(ran_of "$out")]"
done <<EOF2
noreason|$TR/a.test.sh extras why|$TR/b.test.sh extras|$TR/c.test.sh extras why
badtier|$TR/a.test.sh core why|$TR/b.test.sh extras why|# c
badtier-last|# x|$TR/b.test.sh extras why|$TR/c.test.sh slow why
dup|$TR/a.test.sh extras why|$TR/b.test.sh extras why|$TR/a.test.sh extras again
unknown-first|$TR/gone.test.sh extras renamed away|$TR/b.test.sh extras why|# c
unknown-middle|$TR/a.test.sh extras why|$TR/gone.test.sh extras renamed away|$TR/c.test.sh extras why
unknown-last|$TR/a.test.sh extras why|$TR/b.test.sh extras why|$TR/gone.test.sh extras renamed away
onlyword|$TR/a.test.sh|# b|# c
EOF2
[ -z "$bad" ] && ok "tier: a no-reason / unknown-tier / duplicate / unknown-suite line (first, middle or last) is a typed INVALID and exits 1 before any suite runs" || no "tier manifest validation:$bad"

# an ABSENT manifest: typed DEGRADED, EVERY suite runs, exit 1 (anti-silent-zero)
w="$(tier_tree c39abs)"; rm -f "$w/suite-tiers.txt"
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?; lout="$(bash "$w/run-all.sh" --list-suites 2>/dev/null)"; lrc=$?
if [ "$rc" -eq 1 ] && [ "$(ran_of "$out")" = "abci" ] && grep -qF 'Tier: DEGRADED — suite-tiers.txt absent' <<<"$out" && [ "$lrc" -eq 1 ] && [ "$(wc -l <<<"$lout")" -eq 4 ]; then
  ok "tier: an absent suite-tiers.txt is DEGRADED — all suites run (and list), the run exits 1"
else no "tier absent manifest wrong: rc=$rc ran=$(ran_of "$out") lrc=$lrc"; fi

# a tier that selects 0 suites is never a pass
w="$(tier_tree c39zero)"; tier_man "$w" "$TR/a.test.sh extras r" "$TR/b.test.sh extras r" "$TR/c.test.sh extras r" "$IR/i.test.sh extras r"
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?; lout="$(bash "$w/run-all.sh" --list-suites 2>&1)"; lrc=$?
w2="$(tier_tree c39zero2)"; tier_man "$w2"
out2="$(bash "$w2/run-all.sh" --tier extras 2>&1)"; rc2=$?
if [ "$rc" -eq 1 ] && [ -z "$(ran_of "$out")" ] && grep -qF 'Tier: EMPTY' <<<"$out" && [ "$lrc" -eq 1 ] \
   && [ "$rc2" -eq 1 ] && [ -z "$(ran_of "$out2")" ] && grep -qF 'Tier: EMPTY' <<<"$out2"; then
  ok "tier: a tier selecting 0 suites (all-extras core, comment-only manifest extras) exits 1 and runs nothing"
else no "tier zero wrong: rc=$rc ran=$(ran_of "$out") lrc=$lrc rc2=$rc2 out2=[$(grep -E 'Tier' <<<"$out2")]"; fi

# --require-teeth: implies --tier all; an explicit core|extras is refused (exit 2) because the stale-waiver check judges the whole corpus
w="$(tier_tree c39rt)"
bad=""
for a in "--require-teeth --tier core" "--tier extras --require-teeth" "--require-teeth --tier=core"; do
  # shellcheck disable=SC2086
  out="$(bash "$w/run-all.sh" $a 2>&1)"; rc=$?
  { [ "$rc" -eq 2 ] && [ -z "$(ran_of "$out")" ] && grep -qF 'cannot be combined with --tier' <<<"$out"; } || bad="$bad [$a rc=$rc]"
done
out="$(bash "$w/run-all.sh" --require-teeth 2>&1)"
grep -qxF 'Tier: all — 4 of 4 suites (excluded: 0)' <<<"$out" || bad="$bad [--require-teeth alone did not imply all: $(grep '^Tier' <<<"$out")]"
out="$(bash "$w/run-all.sh" --require-teeth --tier all 2>&1)"; rc=$?
{ [ "$rc" -ne 2 ] && grep -qxF 'Tier: all — 4 of 4 suites (excluded: 0)' <<<"$out"; } || bad="$bad [--require-teeth --tier all refused rc=$rc]"
[ -z "$bad" ] && ok "tier: --require-teeth implies --tier all; an explicit core|extras with it exits 2 before any suite runs" || no "tier+require-teeth:$bad"

# list edges (§7): the single extras entry in FIRST, MIDDLE and LAST position of the suite list, a manifest whose
# last line has no trailing newline, and a single-entry manifest
bad=""
for pos in a:first b:middle i:last; do
  s="${pos%%:*}"; w="$(tier_tree "c39edge-$s")"
  if [ "$s" = i ]; then _rel="$IR/i.test.sh"; else _rel="$TR/$s.test.sh"; fi
  printf '%s extras edge %s' "$_rel" "${pos##*:}" > "$w/suite-tiers.txt"    # NO trailing newline, single entry
  out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?
  want="$(printf '%s' abci | tr -d "$s")"
  { [ "$rc" -eq 0 ] && [ "$(ran_of "$out")" = "$want" ] && grep -qxF 'Tier: core — 3 of 4 suites (excluded: 1)' <<<"$out"; } || bad="$bad [$s rc=$rc ran=$(ran_of "$out")]"
  out="$(bash "$w/run-all.sh" --tier extras 2>&1)"; [ "$(ran_of "$out")" = "$s" ] || bad="$bad [$s extras ran=$(ran_of "$out")]"
done
w="$(tier_tree c39edge-multi)"
printf '%s\n' "$TR/c.test.sh extras r" "# between" "" "$IR/i.test.sh extras r" > "$w/suite-tiers.txt"; printf '%s extras r' "$TR/a.test.sh" >> "$w/suite-tiers.txt"
out="$(bash "$w/run-all.sh" 2>&1)"; [ "$(ran_of "$out")" = "b" ] || bad="$bad [multi (unsorted, blank, comment, last line unterminated) ran=$(ran_of "$out")]"
[ -z "$bad" ] && ok "tier edges: an extras entry first / middle / last, a single-entry manifest, an unterminated last line and unsorted order are all honoured" || no "tier edges:$bad"

# 39b — `dedicated` tier word (kit issue #2488): a suite that runs in its own CI job is in NEITHER core nor extras, only in all.
w="$(tier_tree c39ded)"; tier_man "$w" "$TR/b.test.sh dedicated runs in its own CI job" "$TR/c.test.sh extras category E VM/dynamic sandbox"
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?; core_ran="$(ran_of "$out")"; core_ok=""; grep -qxF 'Tier: core — 2 of 4 suites (excluded: 2)' <<<"$out" && core_ok=1
out="$(bash "$w/run-all.sh" --tier extras 2>&1)"; rc2=$?; ex_ran="$(ran_of "$out")"
out="$(bash "$w/run-all.sh" --tier all 2>&1)"; rc3=$?; all_ran="$(ran_of "$out")"
cl="$(bash "$w/run-all.sh" --list-suites 2>/dev/null)"; el="$(bash "$w/run-all.sh" --list-suites --tier extras 2>/dev/null)"; al="$(bash "$w/run-all.sh" --list-suites --tier all 2>/dev/null)"
if [ "$rc" -eq 0 ] && [ "$core_ran" = "ai" ] && [ -n "$core_ok" ] && [ "$rc2" -eq 0 ] && [ "$ex_ran" = "c" ] && [ "$rc3" -eq 0 ] && [ "$all_ran" = "abci" ] \
   && ! grep -qF "$TR/b.test.sh" <<<"$cl$el" && grep -qF "$TR/b.test.sh" <<<"$al" && [ "$(wc -l <<<"$al")" -eq 4 ]; then
  ok "tier: a dedicated suite is in neither core nor extras (run or list) and only runs under --tier all"
else no "tier dedicated wrong: rc=$rc core=$core_ran ok=$core_ok extras=$ex_ran all=$all_ran list=[$(tr '\n' ' ' <<<"$cl")|$el]"; fi
w="$(tier_tree c39ded2)"; tier_man "$w" "$TR/a.test.sh dedicated r" "$TR/b.test.sh dedicated r" "$TR/c.test.sh dedicated r" "$IR/i.test.sh dedicated r"
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?; out2="$(bash "$w/run-all.sh" --tier extras 2>&1)"; rc2=$?
if [ "$rc" -eq 1 ] && [ -z "$(ran_of "$out")" ] && grep -qF 'Tier: EMPTY' <<<"$out" && [ "$rc2" -eq 1 ] && [ -z "$(ran_of "$out2")" ] && grep -qF 'Tier: EMPTY' <<<"$out2"; then
  ok "tier: all-dedicated leaves core and extras empty — typed EMPTY, exit 1, nothing ran"
else no "tier dedicated empty wrong: rc=$rc rc2=$rc2"; fi
w="$(tier_tree c39ded3)"; tier_man "$w" "$TR/b.test.sh dedicated" "$TR/c.test.sh dedicated r" "$TR/gone.test.sh dedicated r"
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] && [ -z "$(ran_of "$out")" ] && grep -qF 'Tier: INVALID' <<<"$out"; then
  ok "tier: a dedicated line without a reason, or naming no suite, is a typed INVALID before any suite runs"
else no "tier dedicated invalid wrong: rc=$rc ran=$(ran_of "$out")"; fi

# 40 — run-all.sh --impacted <ref> (kit issue #2201 part 1b): run only the suites suite-impact.sh selects (worktree mode, so
#      uncommitted writer changes count), intersected with the --tier selection; an escalation runs the whole tier selection;
#      every state suite-impact cannot answer is a typed `Impacted: DEGRADED` + exit 2 BEFORE any suite runs (never a silent
#      partial set); --shard / --require-teeth are refused (exit 2). Each case runs against a tiny git repo built in $TMP.
IMP_SUT="$HERE/suite-impact.sh"
IMPT='research-sdd/toolbelt/tests'
imp_root(){ printf '%s' "${1%/research-sdd/toolbelt/tests}"; }
imp_git(){ GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null GIT_CONFIG_NOSYSTEM=1 GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@t GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@t git -c init.defaultBranch=main "$@"; }
# imp_tree <name> — suites a b c (toolbelt) + i (install); b is EXTRAS, c is the always-run suite; alpha.sh is reached by a only,
# beta.sh by b only, iota.sh by i only. Committed as a git repo at the fixture root. Prints the tests dir.
imp_tree(){
  local w r; w="$(newdir "$1")"; r="$(imp_root "$w")"
  mkfix_sh "$w/a.test.sh" 1 0 0; mkfix_sh "$w/b.test.sh" 1 0 0; mkfix_sh "$w/c.test.sh" 1 0 0
  mkfix_sh "$(install_dir_for "$w")/i.test.sh" 1 0 0
  printf 'SUT="$TB/alpha.sh"\n' >> "$w/a.test.sh"; printf 'SUT="$TB/beta.sh"\n' >> "$w/b.test.sh"
  printf 'SUT="$TB/iota.sh"\n' >> "$(install_dir_for "$w")/i.test.sh"
  printf '#!/usr/bin/env bash\necho alpha\n' > "$r/research-sdd/toolbelt/alpha.sh"
  printf '#!/usr/bin/env bash\necho beta\n' > "$r/research-sdd/toolbelt/beta.sh"
  printf '#!/usr/bin/env bash\necho iota\n' > "$r/research-sdd/toolbelt/iota.sh"
  tier_man "$w" "# one extras suite" "$IMPT/b.test.sh extras fixture extras"
  printf 'c fixture always-run suite\n' > "$w/impact-always.txt"; printf '# fixture: no blind-spot suites\n' > "$w/impact-blindspot.txt"
  cp "$IMP_SUT" "$w/suite-impact.sh"
  imp_git -C "$r" init -q && imp_git -C "$r" add -A && imp_git -C "$r" commit -q -m base || return 1
  printf '%s' "$w"
}
imp_edit(){ printf '# edit\n' >> "$(imp_root "$1")/research-sdd/toolbelt/$2"; }   # imp_edit <tests-dir> <production file>
imp_sha(){ imp_git -C "$(imp_root "$1")" rev-parse --short HEAD; }

# select: an edit to alpha.sh selects a (reaches it) + c (always-run); b is extras and i is unreached
w="$(imp_tree c40sel)"; sha="$(imp_sha "$w")"; imp_edit "$w" alpha.sh
out="$(bash "$w/run-all.sh" --impacted HEAD 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && [ "$(ran_of "$out")" = "ac" ] && grep -qxF "Impacted: 2 of 3 suites (base HEAD, merge-base $sha)" <<<"$out" \
   && grep -qxF 'Impacted escalated: no' <<<"$out" && grep -qxF 'Impacted skipped: 1 (selected 2 + skipped 1 = 3 suites in the tier)' <<<"$out" \
   && ! grep -qF 'Impacted outside tier' <<<"$out" && ! grep -qF "escalated: FULL" <<<"$out"; then
  ok "impacted: an uncommitted edit selects the suites that reach it plus the always-run set; the aggregate declares K of T, escalation and the skipped count"
else no "impacted select wrong: rc=$rc ran=$(ran_of "$out") lines=[$(grep -E '^Impacted' <<<"$out" | tr '\n' '|')]"; fi
out="$(bash "$w/run-all.sh" 2>&1)"
grep -qF 'Impacted' <<<"$out" && no "impacted: a run WITHOUT --impacted must print no Impacted line" || ok "impacted: absent unless asked (default aggregate unchanged)"

# committed change, both flag spellings, and --prove-teeth is accepted alongside
w="$(imp_tree c40com)"; imp_edit "$w" alpha.sh; imp_git -C "$(imp_root "$w")" commit -qam edit
out="$(bash "$w/run-all.sh" --impacted=HEAD~1 2>&1)"; rc=$?; out2="$(bash "$w/run-all.sh" --impacted HEAD~1 --prove-teeth 2>&1)"; rc2=$?
if [ "$rc" -eq 0 ] && [ "$(ran_of "$out")" = "ac" ] && [ "$rc2" -ne 2 ] && [ "$(ran_of "$out2")" = "ac" ]; then
  ok "impacted: a committed change against an older base selects the same suites (--impacted=REF and --impacted REF, with --prove-teeth)"
else no "impacted committed wrong: rc=$rc ran=$(ran_of "$out") rc2=$rc2 ran2=$(ran_of "$out2")"; fi

# escalation: a harness file (suite-tiers.txt) changed -> the whole tier selection runs, the reason is named
w="$(imp_tree c40esc)"; sha="$(imp_sha "$w")"; printf '# edit\n' >> "$w/suite-tiers.txt"
out="$(bash "$w/run-all.sh" --impacted HEAD 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && [ "$(ran_of "$out")" = "aci" ] && grep -qE "^Impacted escalated: FULL — .*suite-tiers\.txt" <<<"$out" \
   && grep -qxF "Impacted: 3 of 3 suites (base HEAD, merge-base $sha)" <<<"$out" && ! grep -qF "Impacted outside tier" <<<"$out" && [ "$(grep -c "^Impacted.*escalated\|^Impacted: FULL" <<<"$out")" -eq 1 ] \
   && ! grep -qxF "Impacted escalated: no" <<<"$out"; then
  ok "impacted: an escalation (FULL) runs the whole tier selection and names the reason"
else no "impacted escalation wrong: rc=$rc ran=$(ran_of "$out") lines=[$(grep -E '^Impacted' <<<"$out" | tr '\n' '|')]"; fi

# an impacted extras suite stays out of --tier core but is NAMED; --tier all runs it; --tier extras keeps only it
w="$(imp_tree c40ext)"; imp_edit "$w" beta.sh
out="$(bash "$w/run-all.sh" --impacted HEAD 2>&1)"; rc=$?; oall="$(bash "$w/run-all.sh" --impacted HEAD --tier all 2>&1)"; oext="$(bash "$w/run-all.sh" --impacted HEAD --tier extras 2>&1)"
if [ "$rc" -eq 0 ] && [ "$(ran_of "$out")" = "c" ] && grep -qxF "Impacted outside tier: $IMPT/b.test.sh" <<<"$out" \
   && [ "$(ran_of "$oall")" = "bc" ] && ! grep -qF 'Impacted outside tier' <<<"$oall" \
   && [ "$(ran_of "$oext")" = "b" ] && grep -qxF "Impacted outside tier: $IMPT/c.test.sh" <<<"$oext"; then
  ok "impacted: an impacted suite outside the tier is named (not run); --tier all runs both; --tier extras keeps only the extras one"
else no "impacted outside-tier wrong: rc=$rc ran=$(ran_of "$out") all=$(ran_of "$oall") ext=$(ran_of "$oext") lines=[$(grep -E '^Impacted' <<<"$out" | tr '\n' '|')]"; fi

# nothing left after the tier intersection is never a pass
w="$(imp_tree c40empty)"; imp_edit "$w" alpha.sh
out="$(bash "$w/run-all.sh" --impacted HEAD --tier extras 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] && [ -z "$(ran_of "$out")" ] && grep -qF 'Impacted: EMPTY' <<<"$out" && ! grep -qF AGGREGATE <<<"$out"; then
  ok "impacted: an impacted selection that is empty inside the tier exits 1 with Impacted: EMPTY and runs nothing"
else no "impacted empty wrong: rc=$rc ran=$(ran_of "$out") out=[$(grep -E 'Impacted' <<<"$out" | tr '\n' '|')]"; fi

# list edges: first (install suite i), single (no change -> always-run c alone) and middle (a) selections
w="$(imp_tree c40edge)"; r="$(imp_root "$w")"; bad=""
out="$(bash "$w/run-all.sh" --impacted HEAD 2>&1)"; rc=$?
{ [ "$rc" -eq 0 ] && [ "$(ran_of "$out")" = "c" ] && grep -qF 'Impacted: 1 of 3 suites' <<<"$out"; } || bad="$bad [single/no-change rc=$rc ran=$(ran_of "$out")]"
imp_edit "$w" iota.sh
out="$(bash "$w/run-all.sh" --impacted HEAD 2>&1)"; [ "$(ran_of "$out")" = "ci" ] || bad="$bad [first(i) ran=$(ran_of "$out")]"
l="$(bash "$w/run-all.sh" --impacted HEAD --list-suites 2>/dev/null)"; [ "$l" = "$(printf '%s\n%s' "research-sdd/install/tests/i.test.sh" "$IMPT/c.test.sh")" ] || bad="$bad [first list=[$l]]"
imp_git -C "$r" checkout -q -- . ; imp_edit "$w" alpha.sh
l="$(bash "$w/run-all.sh" --impacted HEAD --list-suites 2>/dev/null)"; [ "$l" = "$(printf '%s\n%s' "$IMPT/a.test.sh" "$IMPT/c.test.sh")" ] || bad="$bad [middle list=[$l]]"
[ -z "$bad" ] && ok "impacted edges: a first-position, a middle and a single (always-run only) selection each run and list exactly their suites" || no "impacted edges:$bad"

# Impacted: NONE (kit issue #2918): a diff of only Go test-only paths that no suite of the tier reads is a typed answer
# with its own exit code (3): not a pass, not EMPTY (1), not DEGRADED (2). imp_go commits a Go test file and the
# impact-gotest.txt that switches suite-impact's rule on (its lines = the suites reading every Go test path).
imp_go(){ # <tests-dir> [impact-gotest.txt line...]
  local t="$1" r; r="$(imp_root "$1")"; shift
  mkdir -p "$r/research-sdd/rsdd/internal/x" && printf 'package x\n' > "$r/research-sdd/rsdd/internal/x/x_test.go" || return 1
  { printf '# fixture\n'; [ "$#" -eq 0 ] || printf '%s\n' "$@"; } > "$t/impact-gotest.txt"
  imp_git -C "$r" add -A && imp_git -C "$r" commit -q -m go-test-path
}
imp_goedit(){ printf '// edit\n' >> "$(imp_root "$1")/research-sdd/rsdd/internal/x/x_test.go"; }
NONE_LINE='Impacted: NONE — the diff reaches no suite of --tier core (base HEAD, merge-base '
w="$(imp_tree c40none)"; imp_go "$w"; sha="$(imp_sha "$w")"; imp_goedit "$w"
out="$(bash "$w/run-all.sh" --impacted HEAD 2>&1)"; rc=$?; l="$(bash "$w/run-all.sh" --impacted HEAD --list-suites 2>/dev/null)"; lrc=$?
if [ "$rc" -eq 3 ] && [ -z "$(ran_of "$out")" ] && grep -qF "$NONE_LINE$sha): go-test-only — every changed path (1) is a Go test-only path" <<<"$out" \
   && grep -qF 'selected outside the tier: none; 0 suites ran: nothing passed and nothing failed' <<<"$out" \
   && ! grep -qF AGGREGATE <<<"$out" && ! grep -qF 'Impacted: EMPTY' <<<"$out" && ! grep -qF 'Impacted: DEGRADED' <<<"$out" && [ "$lrc" -eq 3 ] && [ -z "$l" ]; then
  ok "impacted: a Go test-only diff nobody reads is Impacted: NONE, exit 3, nothing runs (--list-suites: empty list, exit 3)"
else no "impacted none wrong: rc=$rc ran=$(ran_of "$out") lrc=$lrc l=[$l] out=[$(grep -E 'Impacted' <<<"$out" | tr '\n' '|')]"; fi
# The kit gate (rsdd/internal/core/kitgate) counts this answer as a pass only when the line is the LAST thing the gate
# command wrote and ends with these words: with the flags the pipeline's callers pass, nothing follows it and stdout is empty.
so="$(bash "$w/run-all.sh" --impacted HEAD --prove-teeth -j 6 2>"$TMP/c40none.err")"; rc=$?; last="$(tail -n 1 "$TMP/c40none.err")"   # stderr outside the fixture tree: a new file there is a changed path
if [ "$rc" -eq 3 ] && [ -z "$so" ] && [[ "$last" == "$NONE_LINE$sha): go-test-only — "*"; 0 suites ran: nothing passed and nothing failed" ]] && [ "$(tail -n 1 <<<"$out")" = "$last" ]; then
  ok "impacted: the NONE line is the last line written (stdout empty), also under --prove-teeth -j 6: the form the kit gate reads"
else no "impacted none last-line wrong: rc=$rc stdout=[$so] last=[$last]"; fi
w="$(imp_tree c40noneout)"; imp_go "$w" 'b fixture extras reader of every Go test path'; imp_goedit "$w"
out="$(bash "$w/run-all.sh" --impacted HEAD 2>&1)"; rc=$?; oall="$(bash "$w/run-all.sh" --impacted HEAD --tier all 2>&1)"; rcall=$?
if [ "$rc" -eq 3 ] && [ -z "$(ran_of "$out")" ] && grep -qF "selected outside the tier: $IMPT/b.test.sh; 0 suites ran" <<<"$out" \
   && [ "$rcall" -eq 0 ] && [ "$(ran_of "$oall")" = "b" ] && grep -qF 'Impacted: 1 of 4 suites' <<<"$oall" && ! grep -qF 'Impacted: NONE' <<<"$oall"; then
  ok "impacted: a reader outside the tier is named by NONE (exit 3); --tier all runs exactly it, without the always-run set"
else no "impacted none outside-tier wrong: rc=$rc ran=$(ran_of "$out") rcall=$rcall ranall=$(ran_of "$oall") out=[$(grep -E 'Impacted' <<<"$out$oall" | tr '\n' '|')]"; fi
w="$(imp_tree c40nonein)"; imp_go "$w" 'a fixture core reader of every Go test path'; imp_goedit "$w"
out="$(bash "$w/run-all.sh" --impacted HEAD 2>&1)"; rc=$?
wm="$(imp_tree c40nonemix)"; imp_go "$wm"; imp_goedit "$wm"; imp_edit "$wm" alpha.sh; omix="$(bash "$wm/run-all.sh" --impacted HEAD 2>&1)"; rcmix=$?
if [ "$rc" -eq 0 ] && [ "$(ran_of "$out")" = "a" ] && grep -qF 'Impacted: 1 of 3 suites' <<<"$out" \
   && [ "$rcmix" -eq 0 ] && [ "$(ran_of "$omix")" = "ac" ] && ! grep -qF 'Impacted: NONE' <<<"$out$omix"; then
  ok "impacted: a reader inside the tier runs alone; a production edit next to the Go test path selects what the production edit selects"
else no "impacted go-test reader/mixed wrong: rc=$rc ran=$(ran_of "$out") rcmix=$rcmix ranmix=$(ran_of "$omix")"; fi

# --list-suites honours --impacted (stdout is a pure list; the outside-tier note goes to stderr); escalation lists the whole tier
w="$(imp_tree c40list)"; imp_edit "$w" beta.sh
l="$(bash "$w/run-all.sh" --impacted HEAD --list-suites 2>"$TMP/c40list.err")"; rc=$?
lesc="$(imp_tree c40list2)"; printf '# edit\n' >> "$lesc/suite-tiers.txt"; le="$(bash "$lesc/run-all.sh" --impacted HEAD --list-suites 2>/dev/null)"
if [ "$rc" -eq 0 ] && [ "$l" = "$IMPT/c.test.sh" ] && grep -qxF "Impacted outside tier: $IMPT/b.test.sh" "$TMP/c40list.err" \
   && [ "$(wc -l <<<"$le")" -eq 3 ]; then
  ok "impacted: --list-suites lists the impacted selection (stdout only the list), or the whole tier on escalation"
else no "impacted list wrong: rc=$rc l=[$l] err=[$(cat "$TMP/c40list.err")] esc=$(wc -l <<<"$le")"; fi

# --keep-tmp keeps the selection list next to the per-suite TMPDIRs
w="$(imp_tree c40keep)"; imp_edit "$w" alpha.sh
out="$(bash "$w/run-all.sh" --impacted HEAD --keep-tmp 2>&1)"; kept="$(sed -n 's/^TMPDIR kept: //p' <<<"$out")"
if [ -n "$kept" ] && [ -f "$kept/impacted.txt" ] && [ "$(cat "$kept/impacted.txt")" = "$(printf '%s\n%s' "$IMPT/a.test.sh" "$IMPT/c.test.sh")" ]; then
  ok "impacted: --keep-tmp keeps the selected suite list as impacted.txt in the kept TMPDIR root"
else no "impacted keep-tmp wrong: kept=[$kept] file=[$(cat "$kept/impacted.txt" 2>&1)]"; fi
[ -n "$kept" ] && rm -rf "$kept"

# degraded: every state suite-impact cannot answer exits 2 BEFORE any suite runs, typed, never a partial set
bad=""
imp_deg(){ # label tests-dir args... — expects rc 2, nothing ran, a typed DEGRADED line, no aggregate
  local lbl="$1" t="$2" o r; shift 2
  o="$(GIT_CEILING_DIRECTORIES="$TMP" bash "$t/run-all.sh" "$@" 2>&1)"; r=$?
  { [ "$r" -eq 2 ] && [ -z "$(ran_of "$o")" ] && grep -qF 'Impacted: DEGRADED' <<<"$o" && ! grep -qF AGGREGATE <<<"$o"; } || bad="$bad [$lbl rc=$r ran=$(ran_of "$o") out=$(head -c 160 <<<"$o" | tr '\n' '|')]"
}
w="$(imp_tree c40d1)"; rm -f "$w/suite-impact.sh";                         imp_deg absent "$w" --impacted HEAD
w="$(imp_tree c40d2)";                                                     imp_deg badref "$w" --impacted no-such-ref-xyz
w="$(imp_tree c40d3)"; rm -rf "$(imp_root "$w")/.git";                     imp_deg norepo "$w" --impacted HEAD
w="$(imp_tree c40d4)"; printf 'c\n' > "$w/impact-always.txt";                imp_deg badmanifest "$w" --impacted HEAD
w="$(imp_tree c40d5)"; : > "$w/impact-always.txt"; imp_git -C "$(imp_root "$w")" commit -qam empty-always; imp_deg emptyalways "$w" --impacted HEAD
# stub suite-impact: malformed / partial / contradictory output is also degraded
stub(){ # tests-dir report-line... — replace suite-impact.sh with a script that prints the given lines and exits 0
  local t="$1"; shift; { printf '#!/usr/bin/env bash\n'; printf 'printf "%%s\\n" '; printf "'%s' " "$@"; printf '\n'; } > "$t/suite-impact.sh"
}
w="$(imp_tree c40s1)"; stub "$w" 'Impacted: 1 of 4 suites' 'Escalated: no' 'Selected:' "$IMPT/ghost.test.sh";                 imp_deg unknown-suite "$w" --impacted HEAD
w="$(imp_tree c40s2)"; stub "$w" 'Impacted: 3 of 4 suites' 'Escalated: no' 'Selected:' "$IMPT/a.test.sh";                     imp_deg count-mismatch "$w" --impacted HEAD
w="$(imp_tree c40s3)"; stub "$w" 'Impacted: 1 of 4 suites' 'Escalated: no' "$IMPT/a.test.sh";                                  imp_deg no-selected "$w" --impacted HEAD
w="$(imp_tree c40s4)"; stub "$w" 'Impacted: 0 of 4 suites' 'Escalated: no' 'Selected:';                                        imp_deg empty-selected "$w" --impacted HEAD
w="$(imp_tree c40s5)"; stub "$w" 'Impacted: 1 of 4 suites' "$IMPT/a.test.sh" 'Selected:' "$IMPT/a.test.sh";                    imp_deg no-escalation-verdict "$w" --impacted HEAD
w="$(imp_tree c40s6)"; printf '#!/usr/bin/env bash\necho boom >&2\nexit 1\n' > "$w/suite-impact.sh";                               imp_deg exit1 "$w" --impacted HEAD
w="$(imp_tree c40s7)"; stub "$w" 'Impacted: 1 of 9 suites' 'Escalated: no' 'Selected:' "$IMPT/a.test.sh";                           imp_deg suite-count-mismatch "$w" --impacted HEAD
w="$(imp_tree c40s8)"; stub "$w" 'Impacted: 0 of 4 suites' 'Reach: go-test-only — stub' 'Escalated to FULL: stub' 'Selected:';        imp_deg zero-with-reach-but-escalated "$w" --impacted HEAD
w="$(imp_tree c40s9)"; stub "$w" 'Impacted: 0 of 4 suites' 'Reach: something-else — stub' 'Escalated: no' 'Selected:';               imp_deg zero-with-unknown-reach "$w" --impacted HEAD
[ -z "$bad" ] && ok "impacted: absent script / bad ref / no repo / bad manifest / malformed, contradictory or suite-count-mismatching output exit 2 with a typed DEGRADED and run nothing" || no "impacted degraded:$bad"

# an escalation verdict runs the whole tier unchanged: the (here deliberately partial) Selected list is not intersected
w="$(imp_tree c40f1)"; stub "$w" 'Impacted: 1 of 4 suites' 'Escalated to FULL: stub reason' 'Selected:' "$IMPT/a.test.sh"
out="$(bash "$w/run-all.sh" --impacted HEAD 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && [ "$(ran_of "$out")" = "aci" ] && grep -qxF 'Impacted escalated: FULL — stub reason' <<<"$out" && grep -qxF 'Impacted: 3 of 3 suites (base HEAD, merge-base '"$(imp_sha "$w")"')' <<<"$out" \
   && ! grep -qF 'Impacted outside tier' <<<"$out"; then
  ok "impacted: on an escalation verdict the whole tier selection runs unchanged (no intersection with the Selected list)"
else no "impacted escalation-unchanged wrong: rc=$rc ran=$(ran_of "$out") lines=[$(grep -E '^Impacted' <<<"$out" | tr '\n' '|')]"; fi

# the printed sha is the merge-base suite-impact --worktree diffs against, NOT the ref's tip (the ref has diverged from HEAD)
w="$(imp_tree c40mb)"; r="$(imp_root "$w")"; mb="$(imp_sha "$w")"
imp_git -C "$r" checkout -q -b other && printf '# other\n' >> "$r/research-sdd/toolbelt/beta.sh" && imp_git -C "$r" commit -qam other && imp_git -C "$r" checkout -q main
imp_edit "$w" alpha.sh; tip="$(imp_git -C "$r" rev-parse --short other)"
out="$(bash "$w/run-all.sh" --impacted other 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && [ "$mb" != "$tip" ] && grep -qxF "Impacted: 2 of 3 suites (base other, merge-base $mb)" <<<"$out"; then
  ok "impacted: the aggregate prints the merge-base of <ref> and HEAD, not the ref's tip"
else no "impacted merge-base wrong: rc=$rc mb=$mb tip=$tip lines=[$(grep -E '^Impacted' <<<"$out" | tr '\n' '|')]"; fi

# refusals: --shard and --require-teeth are refused (exit 2); a missing, empty or flag-looking ref is a usage error
w="$(imp_tree c40ref)"; bad=""
for a in "--impacted HEAD --shard 1/2" "--shard 1/2 --impacted HEAD" "--impacted HEAD --require-teeth" "--require-teeth --impacted=HEAD"; do
  out="$(bash "$w/run-all.sh" $a 2>&1)"; rc=$?
  { [ "$rc" -eq 2 ] && [ -z "$(ran_of "$out")" ] && grep -qF 'cannot be combined with' <<<"$out" && ! grep -qF AGGREGATE <<<"$out"; } || bad="$bad [$a rc=$rc]"
done
for a in "--impacted" "--impacted=" "--impacted --prove-teeth" "--impacted -j"; do
  out="$(bash "$w/run-all.sh" $a 2>&1)"; rc=$?
  { [ "$rc" -eq 2 ] && [ -z "$(ran_of "$out")" ] && grep -qF -- '--impacted' <<<"$out"; } || bad="$bad [$a rc=$rc]"
done
[ -z "$bad" ] && ok "impacted: --shard and --require-teeth with it, and a missing/empty/flag-looking ref, exit 2 before any suite runs" || no "impacted refusals:$bad"

# 41 — duration-balanced shard assignment (kit issue #2488): `--shard I/N` weights suites by suite-durations.txt and assigns
#      them longest-first to the least-loaded shard. Disjoint + complete for every N, deterministic, a typed INVALID (exit 1,
#      nothing ran) for a bad manifest line, a typed DEGRADED note + the round-robin assignment when the manifest is absent.
# dur_tree <name> — toolbelt suites t1..t8 + install suite i1, a comment-only tier manifest; prints the tests dir.
dur_tree(){
  local w k; w="$(newdir "$1")"
  for k in 1 2 3 4 5 6 7 8; do mkfix_sh "$w/t$k.test.sh" 1 0 0; done
  mkfix_sh "$(install_dir_for "$w")/i1.test.sh" 1 0 0
  printf '%s' "$w"
}
# dur_man <tooldir> [LINE...] — overwrite suite-durations.txt with the given lines (verbatim)
dur_man(){ local d="$1"; shift; if [ $# -eq 0 ]; then : > "$d/suite-durations.txt"; else printf '%s\n' "$@" > "$d/suite-durations.txt"; fi; }
# dur_set <tooldir> I/N — the suites (sorted, comma-joined) that shard I of N ran
dur_set(){ bash "$1/run-all.sh" --shard "$2" 2>&1 | grep -oE '^== [a-z0-9]+\.test\.sh ==' | cut -d' ' -f2 | LC_ALL=C sort | paste -sd, -; }
# standard weights: t1=100 i1=50 t2=40 t3=30 t4=20 t5=10 t6=10 t7=5, t8 unlisted (6 s default)
dur_std(){ dur_man "$1" "# fixture" "$TR/t1.test.sh 100" "$IR/i1.test.sh 50" "$TR/t2.test.sh 40" "$TR/t3.test.sh 30" "$TR/t4.test.sh 20" "$TR/t5.test.sh 10" "$TR/t6.test.sh 10" "$TR/t7.test.sh 5"; }

w="$(dur_tree c41exact)"; dur_std "$w"
s1="$(dur_set "$w" 1/2)"; s2="$(dur_set "$w" 2/2)"; out="$(bash "$w/run-all.sh" --shard 1/2 2>&1)"
if [ "$s1" = "t1.test.sh,t4.test.sh,t5.test.sh,t8.test.sh" ] && [ "$s2" = "i1.test.sh,t2.test.sh,t3.test.sh,t6.test.sh,t7.test.sh" ] \
   && grep -qxF 'Shard: balance — duration-weighted, predicted 136 s for this shard (all 2 shards: min 135 s, max 136 s)' <<<"$out" \
   && grep -qF 'Shard: durations — 1 of 9 selected suite(s) not in suite-durations.txt, weighted 6 s each: t8.test.sh' <<<"$out"; then
  ok "shard durations: longest-first onto the least-loaded shard gives the predicted sets and balance line, and the unlisted suite is named at the default weight"
else no "shard durations exact wrong: s1=[$s1] s2=[$s2] bal=[$(grep -E '^Shard: (balance|durations)' <<<"$out" | tr '\n' '|')]"; fi

# disjoint + complete for every N = 1..6 (9 suites): every suite runs on exactly one shard, no shard is empty; and deterministic
bad=""
w="$(dur_tree c41cover)"; dur_std "$w"
for N in 1 2 3 4 5 6; do
  all=""; for ((I = 1; I <= N; I++)); do part="$(dur_set "$w" "$I/$N")"; [ -n "$part" ] || bad="$bad [N=$N I=$I empty]"; all="$all$part,"; done
  cnt="$(tr ',' '\n' <<<"$all" | grep -c .)"; uniq_cnt="$(tr ',' '\n' <<<"$all" | grep . | LC_ALL=C sort -u | wc -l)"
  { [ "$cnt" -eq 9 ] && [ "$uniq_cnt" -eq 9 ]; } || bad="$bad [N=$N ran $cnt suite(s), $uniq_cnt distinct]"
done
a="$(dur_set "$w" 2/3)"; b="$(dur_set "$w" 2/3)"; [ "$a" = "$b" ] || bad="$bad [2/3 not deterministic]"
[ -z "$bad" ] && ok "shard durations: N=1..6 are a disjoint, complete, non-empty cover of the 9 suites and a repeated shard run picks the same suites" || no "shard durations cover:$bad"

# list edges: the single heavy suite in FIRST (i1), MIDDLE (t4) and LAST (t8) position of the sorted list ends up alone on its shard
bad=""
for heavy in i1:"$IR/i1.test.sh" t4:"$TR/t4.test.sh" t8:"$TR/t8.test.sh"; do
  name="${heavy%%:*}"; w="$(dur_tree "c41edge-$name")"; lines=("# edge")
  for r in "$IR/i1.test.sh" "$TR/t1.test.sh" "$TR/t2.test.sh" "$TR/t3.test.sh" "$TR/t4.test.sh" "$TR/t5.test.sh" "$TR/t6.test.sh" "$TR/t7.test.sh" "$TR/t8.test.sh"; do
    if [ "$r" = "${heavy#*:}" ]; then lines+=("$r 1000"); else lines+=("$r 1"); fi
  done
  dur_man "$w" "${lines[@]}"
  s1="$(dur_set "$w" 1/2)"; s2="$(dur_set "$w" 2/2)"
  { [ "$s1" = "$name.test.sh" ] && [ "$(tr ',' '\n' <<<"$s2" | grep -c .)" -eq 8 ]; } || bad="$bad [$name: s1=[$s1] s2=[$s2]]"
done
[ -z "$bad" ] && ok "shard durations edges: a heavy suite first / middle / last in the sorted list is alone on its shard, the other 8 share the other" || no "shard durations edges:$bad"

# an absent / comment-only manifest: typed DEGRADED note on stderr and in the aggregate, round-robin by name, exit 0
bad=""
for kind in absent empty; do
  w="$(dur_tree "c41deg-$kind")"; if [ "$kind" = absent ]; then rm -f "$w/suite-durations.txt"; else dur_man "$w" "# nothing measured"; fi
  out="$(bash "$w/run-all.sh" --shard 1/2 2>&1)"; rc=$?; s1="$(dur_set "$w" 1/2)"; s2="$(dur_set "$w" 2/2)"
  { [ "$rc" -eq 0 ] && grep -qF 'Shard: DEGRADED — suite-durations.txt' <<<"$out" && ! grep -qF 'Shard: balance' <<<"$out" \
    && [ "$s1" = "i1.test.sh,t2.test.sh,t4.test.sh,t6.test.sh,t8.test.sh" ] && [ "$s2" = "t1.test.sh,t3.test.sh,t5.test.sh,t7.test.sh" ]; } || bad="$bad [$kind rc=$rc s1=[$s1] s2=[$s2]]"
done
[ -z "$bad" ] && ok "shard durations fallback: an absent or empty suite-durations.txt is a typed Shard: DEGRADED note with the round-robin assignment, exit 0" || no "shard durations fallback:$bad"

# invalid manifests: typed INVALID, exit 1, nothing ran — the bad line first, middle and last; a plain (unsharded) run ignores the manifest
bad=""
while IFS='|' read -r label l1 l2 l3; do
  w="$(dur_tree "c41inv-$label")"; dur_man "$w" "$l1" "$l2" "$l3"
  out="$(bash "$w/run-all.sh" --shard 1/2 2>&1)"; rc=$?
  { [ "$rc" -eq 1 ] && ! grep -qE '^== [a-z0-9]+\.test\.sh ==' <<<"$out" && grep -qF 'Shard: INVALID' <<<"$out"; } || bad="$bad [$label rc=$rc]"
done <<EOF2
noseconds-first|$TR/t1.test.sh|$TR/t2.test.sh 5|$TR/t3.test.sh 5
zero-middle|$TR/t1.test.sh 5|$TR/t2.test.sh 0|$TR/t3.test.sh 5
word-last|$TR/t1.test.sh 5|$TR/t2.test.sh 5|$TR/t3.test.sh fast
negative-first|$TR/t1.test.sh -3|$TR/t2.test.sh 5|# c
float-middle|# a|$TR/t2.test.sh 1.5|# c
extra-last|$TR/t1.test.sh 5|$TR/t2.test.sh 5|$TR/t3.test.sh 5 seconds
dup-last|$TR/t1.test.sh 5|$TR/t2.test.sh 5|$TR/t1.test.sh 7
EOF2
# stale entries (a path naming no discovered suite) are NOT invalid: ignored, named on ONE aggregate line, exit and assignment unaffected
sbad=""
for pos in first middle last; do
  w="$(dur_tree "c41stale-$pos")"; dur_std "$w"; cp "$w/suite-durations.txt" "$w/std.txt"
  case "$pos" in
    first)  { echo "$TR/gone1.test.sh 9"; echo "$TR/gone2.test.sh 7"; cat "$w/std.txt"; } > "$w/suite-durations.txt" ;;
    middle) { head -n 3 "$w/std.txt"; echo "$TR/gone1.test.sh 9"; echo "$TR/gone2.test.sh 7"; tail -n +4 "$w/std.txt"; } > "$w/suite-durations.txt" ;;
    last)   { cat "$w/std.txt"; echo "$TR/gone1.test.sh 9"; echo "$TR/gone2.test.sh 7"; } > "$w/suite-durations.txt" ;;
  esac
  out="$(bash "$w/run-all.sh" --shard 1/2 2>&1)"; rc=$?; s1="$(dur_set "$w" 1/2)"; s2="$(dur_set "$w" 2/2)"
  { [ "$rc" -eq 0 ] && [ "$s1" = "t1.test.sh,t4.test.sh,t5.test.sh,t8.test.sh" ] && [ "$s2" = "i1.test.sh,t2.test.sh,t3.test.sh,t6.test.sh,t7.test.sh" ] \
    && grep -qxF "Shard: stale duration entries 2 — [$TR/gone1.test.sh, $TR/gone2.test.sh]" <<<"$out" && ! grep -qF 'Shard: INVALID' <<<"$out"; } || sbad="$sbad [$pos rc=$rc s1=[$s1] line=[$(grep -E '^Shard: stale' <<<"$out")]]"
done
[ -z "$sbad" ] && ok "shard durations stale: entries naming no discovered suite (first / middle / last) are ignored and named on one aggregate line — exit 0, assignment unchanged, no INVALID" || no "shard durations stale:$sbad"

w="$(dur_tree c41plain)"; dur_man "$w" "$TR/t1.test.sh nope"
out="$(bash "$w/run-all.sh" 2>&1)"; rc=$?; lout="$(bash "$w/run-all.sh" --list-suites 2>&1)"; lrc=$?
{ [ "$rc" -eq 0 ] && [ "$lrc" -eq 0 ] && ! grep -qF 'Shard:' <<<"$out$lout"; } || bad="$bad [plain run read the manifest rc=$rc lrc=$lrc]"
[ -z "$bad" ] && ok "shard durations validation: a no-seconds / zero / non-numeric / negative / fractional / extra-text / duplicate / unknown-path line (first, middle or last) is a typed INVALID with exit 1 and nothing run; unsharded runs ignore the manifest" || no "shard durations validation:$bad"

if [ "${1:-}" = "--prove-teeth" ]; then
  # tier_scn <kind> <fixture-tests-dir> — builds the scenario for one invariant, runs the runner in the dir, prints
  # "held" when the invariant holds, "broken <why>" otherwise. The same scenario is judged against the REAL runner
  # (must be held) and against one mutant (must be broken): a scenario the real runner already fails cannot discriminate.
  tier_scn(){
    local k="$1" t="$2" out rc ran
    case "$k" in
      default)   out="$(bash "$t/run-all.sh" 2>&1)"; rc=$?; ran="$(ran_of "$out")"
                 [ "$rc" -eq 0 ] && [ "$ran" = aci ] && echo held || echo "broken rc=$rc ran=$ran" ;;
      extras)    out="$(bash "$t/run-all.sh" --tier extras 2>&1)"; rc=$?; ran="$(ran_of "$out")"
                 [ "$rc" -eq 0 ] && [ "$ran" = b ] && echo held || echo "broken rc=$rc ran=$ran" ;;
      badvalue)  out="$(bash "$t/run-all.sh" --tier bogus 2>&1)"; rc=$?
                 [ "$rc" -eq 2 ] && [ -z "$(ran_of "$out")" ] && echo held || echo "broken rc=$rc" ;;
      noreason)  tier_man "$t" "$TR/a.test.sh extras why" "$TR/b.test.sh extras" "$TR/c.test.sh extras why"
                 out="$(bash "$t/run-all.sh" 2>&1)"; rc=$?
                 [ "$rc" -eq 1 ] && [ -z "$(ran_of "$out")" ] && echo held || echo "broken rc=$rc ran=$(ran_of "$out")" ;;
      badword)   tier_man "$t" "$TR/a.test.sh core why" "$TR/b.test.sh extras why"
                 out="$(bash "$t/run-all.sh" 2>&1)"; rc=$?
                 [ "$rc" -eq 1 ] && [ -z "$(ran_of "$out")" ] && echo held || echo "broken rc=$rc ran=$(ran_of "$out")" ;;
      dup)       tier_man "$t" "$TR/a.test.sh extras why" "$TR/b.test.sh extras why" "$TR/a.test.sh extras again"
                 out="$(bash "$t/run-all.sh" 2>&1)"; rc=$?
                 [ "$rc" -eq 1 ] && [ -z "$(ran_of "$out")" ] && echo held || echo "broken rc=$rc ran=$(ran_of "$out")" ;;
      unknown)   tier_man "$t" "$TR/gone.test.sh extras renamed away" "$TR/b.test.sh extras why"
                 out="$(bash "$t/run-all.sh" 2>&1)"; rc=$?
                 [ "$rc" -eq 1 ] && [ -z "$(ran_of "$out")" ] && echo held || echo "broken rc=$rc ran=$(ran_of "$out")" ;;
      absent)    rm -f "$t/suite-tiers.txt"; out="$(bash "$t/run-all.sh" 2>&1)"; rc=$?
                 [ "$rc" -eq 1 ] && [ "$(ran_of "$out")" = abci ] && echo held || echo "broken rc=$rc ran=$(ran_of "$out")" ;;
      listabsent) rm -f "$t/suite-tiers.txt"; bash "$t/run-all.sh" --list-suites >/dev/null 2>&1; rc=$?
                 [ "$rc" -eq 1 ] && echo held || echo "broken rc=$rc" ;;
      empty)     tier_man "$t"; out="$(bash "$t/run-all.sh" --tier extras 2>&1)"; rc=$?
                 [ "$rc" -eq 1 ] && grep -qF 'Tier: EMPTY' <<<"$out" && echo held || echo "broken rc=$rc" ;;
      rtrefuse)  out="$(bash "$t/run-all.sh" --require-teeth --tier core 2>&1)"; rc=$?
                 [ "$rc" -eq 2 ] && [ -z "$(ran_of "$out")" ] && echo held || echo "broken rc=$rc ran=$(ran_of "$out")" ;;
      rtimplies) out="$(bash "$t/run-all.sh" --require-teeth 2>&1)"
                 grep -qxF 'Tier: all — 4 of 4 suites (excluded: 0)' <<<"$out" && echo held || echo "broken: $(grep '^Tier' <<<"$out")" ;;
      unterm)    printf '%s extras edge' "$TR/a.test.sh" > "$t/suite-tiers.txt"; out="$(bash "$t/run-all.sh" 2>&1)"; rc=$?
                 [ "$rc" -eq 0 ] && [ "$(ran_of "$out")" = bci ] && echo held || echo "broken rc=$rc ran=$(ran_of "$out")" ;;
      *)         echo "broken: unknown scenario $k" ;;
    esac
  }
  # tier_tooth <label> <scenario> <sed-expr> — the real runner must hold the scenario; the mutant must break it
  tier_tooth(){
    local lbl="$1" scn="$2" expr="$3" w tg tm g m
    w="$(mut_workdir "teeth-tier-$lbl")"
    tg="$(tier_tree "teeth-tier-$lbl-good")"; g="$(tier_scn "$scn" "$tg")"
    if [ "$g" != held ]; then no "teeth-tier-$lbl: the real runner does not hold scenario '$scn' ($g) — the tooth cannot discriminate"; return; fi
    if ! mutant_sed "$SUT" "$w/run-all.sh" "$expr" 2>"$w/err"; then no "teeth-tier-$lbl: no mutant: $(cat "$w/err")"; return; fi
    tm="$(tier_tree "teeth-tier-$lbl-mut")"; cp "$w/run-all.sh" "$tm/run-all.sh"; m="$(tier_scn "$scn" "$tm")"
    case "$m" in
      broken*) ok "teeth-tier-$lbl: the mutant breaks scenario '$scn' ($m) -> the tier case has real teeth" ;;
      *)       no "teeth-tier-$lbl: the mutant still holds scenario '$scn' (THEATER)" ;;
    esac
  }
  echo "-- teeth: suite tiers (kit issue #2203) — each branch removed in turn; its scenario must then break --"
  tier_tooth filter default 's/^elif \[\[ "\$TIER" != "all" \]\]; then$/elif false; then/'
  tier_tooth extras-select extras 's/\[\[ "\$TIER" == "extras" \&\& "\${_tier_word\[\${suite_rel\[\$f\]}\]}" == "extras" \]\] \&\& _tier_sel+=("\$f")/:/'
  tier_tooth value badvalue 's/^    core|extras|all) TIER=/    *) TIER=/'
  tier_tooth invalid-exit noreason 's/^if \[\[ \${#_tier_invalid\[@\]} -gt 0 \]\]; then$/if false; then/'
  tier_tooth noreason-check noreason 's/^    elif \[\[ -z "\$_tl_why" \]\]; then$/    elif false; then/'
  tier_tooth tierword badword 's/^    elif \[\[ "\$_tl_word" != "extras" \&\& "\$_tl_word" != "dedicated" \]\]; then$/    elif false; then/'
  tier_tooth duplicate dup 's/^    elif \[\[ "\${_extras_reason\[\$_tl_path\]+set}" == "set" \]\]; then$/    elif false; then/'
  tier_tooth unknown-suite unknown 's/^    elif \[\[ "\${_rel_known\[\$_tl_path\]+set}" != "set" \]\]; then$/    elif false; then/'
  tier_tooth degraded-exit absent 's/ \&\& \[\[ -z "\$TIER_DEGRADED" \]\]; then$/; then/'
  tier_tooth degraded-list listabsent 's/\[\[ "\$INSTALL_TESTS_DEGRADED" -eq 0 \&\& -z "\$TIER_DEGRADED" \]\] || exit 1/[[ "$INSTALL_TESTS_DEGRADED" -eq 0 ]] || exit 1/'
  # empty-tier proves the `Tier: EMPTY` message/guard only: exit 1 also comes from suites_ok==0, so rc alone proves nothing here.
  tier_tooth empty-tier empty '/^if \[\[ \${#all_suites\[@\]} -eq 0 \]\]; then$/{N;/Tier: EMPTY/s/-eq 0/-eq 99/}'
  tier_tooth rt-refuse rtrefuse 's/^  if \[\[ -n "\$TIER_EXPLICIT" \&\& "\$TIER" != "all" \]\]; then$/  if false; then/'
  tier_tooth rt-implies rtimplies 's/^  TIER="all"$/  :/'
  tier_tooth unterminated unterm 's/while IFS= read -r _tl || \[\[ -n "\$_tl" \]\]; do/while IFS= read -r _tl; do/'

  # duration-balanced shards (kit issue #2488): each guard/step removed in turn; the scenario that needs it must then break.
  # dur_scn <kind> <fixture-tests-dir> — prints "held" or "broken <why>"; judged against the real runner (held) and one mutant (broken).
  dur_scn(){
    local k="$1" t="$2" out rc s1 all N I
    dur_std "$t"
    case "$k" in
      exact)    s1="$(dur_set "$t" 1/2)"
                [ "$s1" = "t1.test.sh,t4.test.sh,t5.test.sh,t8.test.sh" ] && echo held || echo "broken s1=[$s1]" ;;
      cover)    all=""; for I in 1 2 3; do all="$all$(dur_set "$t" "$I/3"),"; done
                [ "$(tr ',' '\n' <<<"$all" | grep -c .)" -eq 9 ] && [ "$(tr ',' '\n' <<<"$all" | grep . | LC_ALL=C sort -u | wc -l)" -eq 9 ] && echo held || echo "broken all=[$all]" ;;
      noseconds) dur_man "$t" "$TR/t1.test.sh" "$TR/t2.test.sh 5"; out="$(bash "$t/run-all.sh" --shard 1/2 2>&1)"; rc=$?
                [ "$rc" -eq 1 ] && grep -qF "has no seconds" <<<"$out" && ! grep -qE '^== [a-z0-9]+\.test\.sh ==' <<<"$out" && echo held || echo "broken rc=$rc" ;;
      zero)     dur_man "$t" "$TR/t1.test.sh 0" "$TR/t2.test.sh 5"; out="$(bash "$t/run-all.sh" --shard 1/2 2>&1)"; rc=$?
                [ "$rc" -eq 1 ] && ! grep -qE '^== [a-z0-9]+\.test\.sh ==' <<<"$out" && echo held || echo "broken rc=$rc" ;;
      dup)      dur_man "$t" "$TR/t1.test.sh 5" "$TR/t1.test.sh 7"; out="$(bash "$t/run-all.sh" --shard 1/2 2>&1)"; rc=$?
                [ "$rc" -eq 1 ] && ! grep -qE '^== [a-z0-9]+\.test\.sh ==' <<<"$out" && echo held || echo "broken rc=$rc" ;;
      unknown)  { echo "$TR/gone.test.sh 5"; cat "$t/suite-durations.txt"; } > "$t/sd.tmp"; cp "$t/sd.tmp" "$t/suite-durations.txt"; out="$(bash "$t/run-all.sh" --shard 1/2 2>&1)"; rc=$?
                [ "$rc" -eq 0 ] && grep -qxF "Shard: stale duration entries 1 — [$TR/gone.test.sh]" <<<"$out" && echo held || echo "broken rc=$rc" ;;
      extra)    dur_man "$t" "$TR/t1.test.sh 5 sec"; out="$(bash "$t/run-all.sh" --shard 1/2 2>&1)"; rc=$?
                [ "$rc" -eq 1 ] && ! grep -qE '^== [a-z0-9]+\.test\.sh ==' <<<"$out" && echo held || echo "broken rc=$rc" ;;
      degraded) rm -f "$t/suite-durations.txt"; out="$(bash "$t/run-all.sh" --shard 1/2 2>&1)"
                grep -qF 'Shard: DEGRADED — suite-durations.txt absent; assigning round-robin' <<<"$out" && echo held || echo "broken: no typed note" ;;
      unlisted) out="$(bash "$t/run-all.sh" --shard 1/2 2>&1)"
                grep -qF 'not in suite-durations.txt, weighted 6 s each: t8.test.sh' <<<"$out" && echo held || echo "broken: no unlisted note" ;;
      *)        echo "broken: unknown scenario $k" ;;
    esac
  }
  dur_tooth(){ # <label> <scenario> <sed-expr>
    local lbl="$1" scn="$2" expr="$3" w tg tm g m
    w="$(mut_workdir "teeth-shard-$lbl")"
    tg="$(dur_tree "teeth-shard-$lbl-good")"; g="$(dur_scn "$scn" "$tg")"
    if [ "$g" != held ]; then no "teeth-shard-$lbl: the real runner does not hold scenario '$scn' ($g) — the tooth cannot discriminate"; return; fi
    if ! mutant_sed "$SUT" "$w/run-all.sh" "$expr" 2>"$w/err"; then no "teeth-shard-$lbl: no mutant: $(cat "$w/err")"; return; fi
    tm="$(dur_tree "teeth-shard-$lbl-mut")"; cp "$w/run-all.sh" "$tm/run-all.sh"; m="$(dur_scn "$scn" "$tm")"
    case "$m" in
      broken*) ok "teeth-shard-$lbl: the mutant breaks scenario '$scn' ($m) -> the shard-balance case has real teeth" ;;
      *)       no "teeth-shard-$lbl: the mutant still holds scenario '$scn' (THEATER)" ;;
    esac
  }
  echo "-- teeth: duration-balanced shards (kit issue #2488) — each step removed in turn; its scenario must then break --"
  dur_tooth least-loaded exact 's/^        if (( _sd_load\[_sk\] < _sd_load\[_sd_best\] )); then _sd_best=\$_sk; fi$/        :/'
  dur_tooth longest-first exact 's/LC_ALL=C sort -k1,1nr -k2,2)/LC_ALL=C sort -k1,1n -k2,2)/'
  dur_tooth weight-used exact 's/_sd_lines+=("\${_sw\[\$_sr\]} \$_sr")/_sd_lines+=("1 $_sr")/'
  dur_tooth pick-shard cover 's/if (( _sd_best == SHARD_I - 1 )); then/if (( _sd_best == SHARD_I )); then/'
  dur_tooth invalid-exit noseconds 's/^  if \[\[ \${#_sd_invalid\[@\]} -gt 0 \]\]; then$/  if false; then/'
  dur_tooth seconds-check noseconds 's/^      if \[\[ -z "\$_sd_sec" \]\]; then$/      if false; then/'
  dur_tooth positive-int zero 's/^      elif \[\[ ! "\$_sd_sec" =~ \^\[1-9\]\[0-9\]{0,5}\$ \]\]; then$/      elif false; then/'
  dur_tooth dup-check dup 's/^      elif \[\[ "\${_sw\[\$_sd_path\]+set}" == "set" \]\]; then$/      elif false; then/'
  dur_tooth stale-ignored unknown 's/_sd_stale+=("\$_sd_path")/_sd_invalid+=("line \$_sd_n: stale")/'
  dur_tooth extra-check extra 's/^      elif \[\[ -n "\$_sd_extra" \]\]; then$/      elif false; then/'
  dur_tooth degraded-note degraded 's/Shard: DEGRADED — \$SHARD_DEGRADED; assigning round-robin/Shard: degraded — $SHARD_DEGRADED; assigning round-robin/'
  dur_tooth unlisted-note unlisted 's/not in suite-durations.txt, weighted/not in the manifest, weighted/'

  # --impacted (kit issue #2201 part 1b): each guard removed in turn; the scenario that needs it must then break. As for
  # the tier teeth, the SAME scenario is judged against the real runner (must hold) and against one mutant (must break).
  imp_scn(){ # <kind> <fixture-tests-dir> — prints "held" or "broken <why>"
    local k="$1" t="$2" out rc ran
    case "$k" in
      select)  imp_edit "$t" alpha.sh; out="$(bash "$t/run-all.sh" --impacted HEAD 2>&1)"; rc=$?; ran="$(ran_of "$out")"
               [ "$rc" -eq 0 ] && [ "$ran" = ac ] && grep -qxF "Impacted escalated: no" <<<"$out" && grep -qxF "Impacted skipped: 1 (selected 2 + skipped 1 = 3 suites in the tier)" <<<"$out" && echo held || echo "broken rc=$rc ran=$ran" ;;
      outside) imp_edit "$t" beta.sh; out="$(bash "$t/run-all.sh" --impacted HEAD 2>&1)"; rc=$?; ran="$(ran_of "$out")"
               [ "$rc" -eq 0 ] && [ "$ran" = c ] && grep -qxF "Impacted escalated: no" <<<"$out" && grep -qxF "Impacted outside tier: $IMPT/b.test.sh" <<<"$out" && echo held || echo "broken rc=$rc ran=$ran" ;;
      esc)     printf '# edit\n' >> "$t/suite-tiers.txt"; out="$(bash "$t/run-all.sh" --impacted HEAD 2>&1)"; rc=$?; ran="$(ran_of "$out")"
               [ "$rc" -eq 0 ] && [ "$ran" = aci ] && grep -qE '^Impacted escalated: FULL — .*suite-tiers\.txt' <<<"$out" && echo held || echo "broken rc=$rc ran=$ran" ;;
      rcstub)  stub "$t" 'Impacted: 1 of 4 suites' 'Escalated: no' 'Selected:' "$IMPT/a.test.sh"; echo 'exit 3' >> "$t/suite-impact.sh"
               out="$(bash "$t/run-all.sh" --impacted HEAD 2>&1)"; rc=$?; ran="$(ran_of "$out")"
               [ "$rc" -eq 2 ] && [ -z "$ran" ] && echo held || echo "broken rc=$rc ran=$ran" ;;
      count)   stub "$t" 'Impacted: 3 of 4 suites' 'Escalated: no' 'Selected:' "$IMPT/a.test.sh"
               out="$(bash "$t/run-all.sh" --impacted HEAD 2>&1)"; rc=$?; ran="$(ran_of "$out")"
               [ "$rc" -eq 2 ] && [ -z "$ran" ] && echo held || echo "broken rc=$rc ran=$ran" ;;
      unknown) stub "$t" 'Impacted: 2 of 4 suites' 'Escalated: no' 'Selected:' "$IMPT/a.test.sh" "$IMPT/ghost.test.sh"
               out="$(bash "$t/run-all.sh" --impacted HEAD 2>&1)"; rc=$?; ran="$(ran_of "$out")"
               [ "$rc" -eq 2 ] && [ -z "$ran" ] && echo held || echo "broken rc=$rc ran=$ran" ;;
      verdict) stub "$t" 'Impacted: 1 of 4 suites' 'Selected:' "$IMPT/a.test.sh"
               out="$(bash "$t/run-all.sh" --impacted HEAD 2>&1)"; rc=$?; ran="$(ran_of "$out")"
               [ "$rc" -eq 2 ] && [ -z "$ran" ] && echo held || echo "broken rc=$rc ran=$ran" ;;
      empty)   imp_edit "$t" alpha.sh; out="$(bash "$t/run-all.sh" --impacted HEAD --tier extras 2>&1)"; rc=$?
               [ "$rc" -eq 1 ] && grep -qF 'Impacted: EMPTY' <<<"$out" && echo held || echo "broken rc=$rc" ;;
      shard)   out="$(bash "$t/run-all.sh" --impacted HEAD --shard 1/2 2>&1)"; rc=$?
               [ "$rc" -eq 2 ] && [ -z "$(ran_of "$out")" ] && grep -qF -- '--impacted cannot be combined with --shard' <<<"$out" && echo held || echo "broken rc=$rc" ;;
      rtrefuse) out="$(bash "$t/run-all.sh" --impacted HEAD --require-teeth 2>&1)"; rc=$?
               [ "$rc" -eq 2 ] && [ -z "$(ran_of "$out")" ] && grep -qF -- '--impacted cannot be combined with --require-teeth' <<<"$out" && echo held || echo "broken rc=$rc" ;;
      refval)  out="$(bash "$t/run-all.sh" --impacted --prove-teeth 2>&1)"; rc=$?
               [ "$rc" -eq 2 ] && [ -z "$(ran_of "$out")" ] && grep -qF 'invalid --impacted value' <<<"$out" && echo held || echo "broken rc=$rc" ;;
      escfull) stub "$t" 'Impacted: 1 of 4 suites' 'Escalated to FULL: stub reason' 'Selected:' "$IMPT/a.test.sh"
               out="$(bash "$t/run-all.sh" --impacted HEAD 2>&1)"; rc=$?; ran="$(ran_of "$out")"
               [ "$rc" -eq 0 ] && [ "$ran" = aci ] && echo held || echo "broken rc=$rc ran=$ran" ;;
      mcheck)  stub "$t" 'Impacted: 1 of 9 suites' 'Escalated: no' 'Selected:' "$IMPT/a.test.sh"
               out="$(bash "$t/run-all.sh" --impacted HEAD 2>&1)"; rc=$?; ran="$(ran_of "$out")"
               [ "$rc" -eq 2 ] && [ -z "$ran" ] && echo held || echo "broken rc=$rc ran=$ran" ;;
      mbase)   local r mb; r="$(imp_root "$t")"; mb="$(imp_sha "$t")"
               imp_git -C "$r" checkout -q -b other && printf '# other\n' >> "$r/research-sdd/toolbelt/beta.sh" && imp_git -C "$r" commit -qam other && imp_git -C "$r" checkout -q main
               imp_edit "$t" alpha.sh; out="$(bash "$t/run-all.sh" --impacted other 2>&1)"; rc=$?
               [ "$rc" -eq 0 ] && grep -qxF "Impacted: 2 of 3 suites (base other, merge-base $mb)" <<<"$out" && echo held || echo "broken rc=$rc line=$(grep '^Impacted: ' <<<"$out")" ;;
      keep)    imp_edit "$t" alpha.sh; out="$(bash "$t/run-all.sh" --impacted HEAD --keep-tmp 2>&1)"; local kept; kept="$(sed -n 's/^TMPDIR kept: //p' <<<"$out")"
               if [ -n "$kept" ] && [ -f "$kept/impacted.txt" ]; then echo held; else echo "broken kept=[$kept]"; fi; [ -z "$kept" ] || rm -rf "$kept" ;;
      none)    imp_go "$t" && imp_goedit "$t"; out="$(bash "$t/run-all.sh" --impacted HEAD 2>&1)"; rc=$?
               [ "$rc" -eq 3 ] && [ -z "$(ran_of "$out")" ] && grep -qF "$NONE_LINE" <<<"$out" && ! grep -qF AGGREGATE <<<"$out" \
                 && [[ "$(tail -n 1 <<<"$out")" == "$NONE_LINE"*"; 0 suites ran: nothing passed and nothing failed" ]] && echo held || echo "broken rc=$rc ran=$(ran_of "$out") last=$(tail -n 1 <<<"$out" | cut -c1-60)" ;;
      noneesc) stub "$t" 'Impacted: 0 of 4 suites' 'Reach: go-test-only — stub' 'Escalated to FULL: stub' 'Selected:'
               out="$(bash "$t/run-all.sh" --impacted HEAD 2>&1)"; rc=$?; ran="$(ran_of "$out")"
               [ "$rc" -eq 2 ] && [ -z "$ran" ] && grep -qF 'Impacted: DEGRADED' <<<"$out" && echo held || echo "broken rc=$rc ran=$ran" ;;
      zero)    stub "$t" 'Impacted: 0 of 4 suites' 'Escalated: no' 'Selected:'
               out="$(bash "$t/run-all.sh" --impacted HEAD 2>&1)"; rc=$?; ran="$(ran_of "$out")"
               [ "$rc" -eq 2 ] && [ -z "$ran" ] && grep -qF 'Impacted: DEGRADED' <<<"$out" && echo held || echo "broken rc=$rc ran=$ran" ;;
      *)       echo "broken: unknown scenario $k" ;;
    esac
  }
  imp_tooth(){ # <label> <scenario> <sed-expr>
    local lbl="$1" scn="$2" expr="$3" w tg tm g m
    w="$(mut_workdir "teeth-imp-$lbl")"
    tg="$(imp_tree "teeth-imp-$lbl-good")"; g="$(imp_scn "$scn" "$tg")"
    if [ "$g" != held ]; then no "teeth-imp-$lbl: the real runner does not hold scenario '$scn' ($g) — the tooth cannot discriminate"; return; fi
    if ! mutant_sed "$SUT" "$w/run-all.sh" "$expr" 2>"$w/err"; then no "teeth-imp-$lbl: no mutant: $(cat "$w/err")"; return; fi
    tm="$(imp_tree "teeth-imp-$lbl-mut")"; cp "$w/run-all.sh" "$tm/run-all.sh"; imp_git -C "$(imp_root "$tm")" commit -qam "mutant runner" || { no "teeth-imp-$lbl: could not commit the mutant into its fixture"; return; }; m="$(imp_scn "$scn" "$tm")"
    case "$m" in
      broken*) ok "teeth-imp-$lbl: the mutant breaks scenario '$scn' ($m) -> the impacted case has real teeth" ;;
      *)       no "teeth-imp-$lbl: the mutant still holds scenario '$scn' (THEATER)" ;;
    esac
  }
  echo "-- teeth: run-all.sh --impacted (kit issue #2201 part 1b) — each guard removed in turn; its scenario must then break --"
  imp_tooth intersect select 's/^    all_suites=("\${_imp_new\[@\]}")$/    :/'
  imp_tooth worktree select 's/--base "\$IMPACTED_REF" --worktree --format/--base "$IMPACTED_REF" --format/'
  imp_tooth skipped-count select 's/echo "Impacted skipped: \$((tier_selected - total_suites))/echo "Impacted skipped: 0/'
  imp_tooth outside-tier outside 's/^    elif \[\[ "\${_imp_tier\[\$_imp_l\]+set}" == set \]\]; then _imp_pick\["\$_imp_l"\]=1$/    elif true; then _imp_pick["$_imp_l"]=1/'
  imp_tooth escalation esc 's/_imp_verdict="\${_imp_l#Escalated to FULL: }"/_imp_verdict="no"/'
  imp_tooth exit-code rcstub 's/^  \[\[ "\$_imp_rc" -eq 0 \]\] || _imp_degraded/  : || _imp_degraded/'
  imp_tooth count-check count 's/^  \[\[ "\$_imp_n" -eq "\${#_imp_sel\[@\]}" \&\& ( "\$_imp_n" -gt 0 || -n "\$_imp_reach" ) \]\] ||/  true ||/'
  imp_tooth zero-check zero 's/( "\$_imp_n" -gt 0 || -n "\$_imp_reach" ) \]\] ||/( "$_imp_n" -ge 0 ) ]] ||/'
  imp_tooth none-state none 's/^      if \[\[ -n "\$_imp_reach" \]\]; then$/      if false; then/'
  imp_tooth none-exit none 's/^        exit 3$/        exit 0/'
  imp_tooth none-last none '/SENTINEL-IMPACTED-NONE/,/^      fi$/s/^        exit 3$/        echo "run-all.sh: one more line" >\&2; exit 3/'
  imp_tooth none-closing-words none 's/; 0 suites ran: nothing passed and nothing failed" >&2$/; 0 suites ran" >\&2/'
  imp_tooth none-reach-parse none 's/_imp_reach="\${_imp_l#Reach: }"/_imp_reach=""/'
  imp_tooth none-not-escalated noneesc 's/^  \[\[ "\$_imp_verdict" == "no" \]\] || _imp_reach=""$/  :/'
  imp_tooth unknown-suite unknown 's/^  \[\[ \${#_imp_unknown\[@\]} -eq 0 \]\] ||/  true ||/'
  imp_tooth verdict-check verdict 's/^  \[\[ -n "\$_imp_verdict" \]\] ||/  true ||/'
  imp_tooth empty-exit empty 's/^    if \[\[ \${#_imp_new\[@\]} -eq 0 \]\]; then$/    if [[ ${#_imp_new[@]} -eq 99 ]]; then/'
  imp_tooth refuse-shard shard 's/^if \[\[ -n "\$IMPACTED_REF" \&\& -n "\$SHARD_N" \]\]; then$/if false; then/'
  imp_tooth refuse-teeth rtrefuse 's/^if \[\[ -n "\$IMPACTED_REF" \&\& -n "\$REQUIRE_TEETH" \]\]; then$/if false; then/'
  imp_tooth ref-validate refval 's/^  if \[\[ -z "\$1" || "\$1" == -\* \]\]; then$/  if false; then/'
  imp_tooth keep-list keep 's/^  if \[\[ -n "\$IMPACTED_REF" \&\& -n "\$KEEP_TMP" \]\]; then$/  if false; then/'
  imp_tooth escalation-unchanged escfull 's/^  if \[\[ "\$IMPACTED_ESC" != "no" \]\]; then$/  if false; then/'
  imp_tooth suite-count mcheck 's/^  \[\[ "\$_imp_m" -eq "\$discovered_suites" \]\] ||/  true ||/'
  imp_tooth merge-base mbase 's/\$(git -C "\$SCRIPT_DIR" merge-base "\$IMPACTED_REF" HEAD 2>\/dev\/null)/$(git -C "$SCRIPT_DIR" rev-parse "$IMPACTED_REF" 2>\/dev\/null)/'
fi

# --- run-all builds rsdd ONCE and exports RSDD_BIN (kit issue #2422) ---------------------------------------
# A fake `go` on PATH (writes an executable stub to the -o target, logs its invocations) keeps these cases fast and
# hermetic: no real build ever runs here. Each tree carries a stub Go module at research-sdd/rsdd.
RB_LOG="$TMP/rb-suite.log"; FAKE_GO_LOG="$TMP/rb-go.log"; RB_FG="$TMP/rb-fakego"; RB_PATH=""; RB_ENVX=()
mkdir -p "$RB_FG"
{ printf '#!/usr/bin/env bash\n'
  printf 'echo "go $*" >> "$FAKE_GO_LOG"\n'
  printf 'case "${1:-}" in\n'
  printf '  run) echo fakehash; exit 0 ;;\n'
  printf '  build) out=""; while [ "$#" -gt 0 ]; do [ "$1" = -o ] && out="$2"; shift; done\n'
  printf '    [ -z "${FAKE_GO_FAIL:-}" ] || { echo "fake go: boom" >&2; exit 1; }\n'
  printf '    printf "#!/bin/sh\\necho stub\\n" > "$out" && chmod 755 "$out"; exit 0 ;;\n'
  printf 'esac\n'
} > "$RB_FG/go"
chmod 755 "$RB_FG/go"
RB_PATH="$RB_FG:$PATH"
# rb_suite <file> — records RSDD_BIN as <path>|<x if executable>|<in if under the run's temp root> and passes.
rb_suite(){
  { printf '#!/usr/bin/env bash\n'
    printf 'p="${RSDD_BIN-UNSET}"; x=n; [ -x "$p" ] && x=x; u=out; case "$p" in "$RUN_TMP_ROOT"/*) u=in ;; esac\n'
    printf 'echo "$p|$x|$u" >> "$RB_LOG"\n'
    printf 'echo "$0" >> "${RB_RAN:-/dev/null}"\n'
    printf ': "$TB/alpha.sh"\n'
    printf 'echo "== 1 passed %s 0 failed =="\n' "$MID"
  } > "$1"
}
# rb_tree <name> — a repo-shaped tree: two suites, a stub Go module + Makefile under research-sdd/rsdd, a git repo
# (the --cache cases need suite-impact.sh). Prints the tests dir.
rb_tree(){
  local w root; w="$(newdir "$1")"; root="${w%/research-sdd/toolbelt/tests}"
  [ -z "${2:-}" ] || cp -- "$2" "$w/run-all.sh"   # a mutant runner for the teeth cases
  mkdir -p "$root/research-sdd/rsdd/cmd/rsdd" "$root/research-sdd/rsdd/cmd/rsdd-srchash" "$root/research-sdd/rsdd/internal" "$root/research-sdd/toolbelt"
  printf 'module example.test/rsdd\n' > "$root/research-sdd/rsdd/go.mod"
  printf 'package main\n' > "$root/research-sdd/rsdd/cmd/rsdd/main.go"
  printf 'package main\n' > "$root/research-sdd/rsdd/cmd/rsdd-srchash/main.go"
  printf 'package x\n' > "$root/research-sdd/rsdd/internal/x.go"
  printf 'SOURCE_HASH_SYM := example.test/rsdd/internal/commands.sourceHash\n' > "$root/research-sdd/rsdd/Makefile"
  printf '#!/usr/bin/env bash\necho alpha\n' > "$root/research-sdd/toolbelt/alpha.sh"
  rb_suite "$w/a.test.sh"; rb_suite "$w/b.test.sh"
  cp "$HERE/suite-impact.sh" "$w/suite-impact.sh"
  printf '# fixture: no blind-spot suites\n' > "$w/impact-blindspot.txt"
  printf 'b fixture always-run suite\n' > "$w/impact-always.txt"
  printf '%s' "$w"
}
rb_git(){ GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null GIT_CONFIG_NOSYSTEM=1 GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@t GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@t git -c init.defaultBranch=main "$@"; }
# rb_run <tests-dir> [run-all args...] — sets OUT, RC. RB_PATH / RB_ENVX are the caller's knobs.
rb_run(){
  local t="$1"; shift
  : > "$RB_LOG"; : > "$FAKE_GO_LOG"
  OUT="$(env PATH="$RB_PATH" RB_LOG="$RB_LOG" FAKE_GO_LOG="$FAKE_GO_LOG" "${RB_ENVX[@]}" bash "$t/run-all.sh" "$@" 2>&1)"; RC=$?
}
rb_builds(){ local n; n="$(grep -c '^go build' "$FAKE_GO_LOG")"; printf '%s' "${n:-0}"; }
# rb_once <label> <tests-dir> <expected-suites> [run-all args...] — the full "built once, same exported path" check.
rb_once(){
  local lbl="$1" t="$2" n="$3" lines uniq bad rl; shift 3
  rb_run "$t" "$@"
  lines="$(wc -l < "$RB_LOG")"; uniq="$(cut -d'|' -f1 "$RB_LOG" | sort -u | wc -l)"
  bad="$(grep -vc '|x|in$' "$RB_LOG")"; rl="$(grep -c '^rsdd: built' <<<"$OUT")"
  if [ "$RC" -eq 0 ] && [ "$lines" -eq "$n" ] && [ "$uniq" -eq 1 ] && [ "${bad:-0}" -eq 0 ] && [ "$(rb_builds)" -eq 1 ] && [ "$rl" -eq 1 ] \
     && [ ! -e "${t%/toolbelt/tests}/bin" ]; then
    ok "rsdd-bin $lbl: one go build, one executable RSDD_BIN under the run's temp root, the same path for all $n suite(s), one 'rsdd: built' line"
  else
    no "rsdd-bin $lbl: rc=$RC suites-logged=$lines distinct-paths=$uniq not-exec-or-outside-root=${bad:-0} builds=$(rb_builds) built-lines=$rl :: $(head -3 "$RB_LOG" | tr '\n' ' ')"
  fi
}
w="$(rb_tree rb-serial)"; rb_once serial "$w" 2
if [ "$have_gnu_parallel" -eq 1 ]; then w="$(rb_tree rb-j)"; rb_once "-j 2" "$w" 2 -j 2; else skip_j "rsdd-bin -j 2"; fi
w="$(rb_tree rb-shard)"; rb_once "--shard 1/2" "$w" 1 --shard 1/2

# (b) a caller-set RSDD_BIN is used as-is, with no build
w="$(rb_tree rb-caller)"; mkdir -p "$TMP/rb-caller"; printf '#!/bin/sh\necho mine\n' > "$TMP/rb-caller/rsdd"; chmod 755 "$TMP/rb-caller/rsdd"
RB_ENVX=(RSDD_BIN="$TMP/rb-caller/rsdd"); rb_run "$w"; RB_ENVX=()
if [ "$RC" -eq 0 ] && [ "$(rb_builds)" -eq 0 ] && [ "$(sort -u "$RB_LOG" | wc -l)" -eq 1 ] && grep -qxF "$TMP/rb-caller/rsdd|x|out" "$RB_LOG" \
   && grep -qF 'rsdd: RSDD_BIN set by the caller' <<<"$OUT"; then
  ok "rsdd-bin caller: a caller-set RSDD_BIN reaches every suite unchanged and no go build ran"
else no "rsdd-bin caller: rc=$RC builds=$(rb_builds) :: $(head -2 "$RB_LOG" | tr '\n' ' ') :: $(grep '^rsdd:' <<<"$OUT")"; fi

# (c) a failing build / absent go: typed DEGRADED, the run completes, RSDD_BIN stays unset; RSDD_REQUIRE_GO=1 fails it
w="$(rb_tree rb-fail)"; RB_ENVX=(FAKE_GO_FAIL=1); rb_run "$w"; RB_ENVX=()
if [ "$RC" -eq 0 ] && grep -qF 'rsdd: DEGRADED — ' <<<"$OUT" && [ "$(wc -l < "$RB_LOG")" -eq 2 ] && ! grep -qv '^UNSET|' "$RB_LOG"; then
  ok "rsdd-bin failed build: 'rsdd: DEGRADED — ...' printed, both suites still ran with RSDD_BIN unset, rc 0 without RSDD_REQUIRE_GO"
else no "rsdd-bin failed build: rc=$RC :: $(grep '^rsdd:' <<<"$OUT") :: $(head -2 "$RB_LOG" | tr '\n' ' ')"; fi
RB_ENVX=(FAKE_GO_FAIL=1 RSDD_REQUIRE_GO=1); rb_run "$w"; RB_ENVX=()
if [ "$RC" -eq 1 ] && grep -qF 'rsdd: DEGRADED — ' <<<"$OUT" && [ "$(wc -l < "$RB_LOG")" -eq 2 ]; then
  ok "rsdd-bin failed build + RSDD_REQUIRE_GO=1: the run exits 1 (never a silent pass) after running the suites"
else no "rsdd-bin failed build + RSDD_REQUIRE_GO=1: rc=$RC :: $(grep '^rsdd:' <<<"$OUT")"; fi
RB_PATH="$(mkbin_without "$TMP/rb-nogo" go)"; w="$(rb_tree rb-nogo)"; rb_run "$w"
if [ "$RC" -eq 0 ] && grep -qF 'rsdd: DEGRADED — go not found' <<<"$OUT" && [ "$(wc -l < "$RB_LOG")" -eq 2 ]; then
  ok "rsdd-bin go absent: 'rsdd: DEGRADED — go not found...' and the suites still run"
else no "rsdd-bin go absent: rc=$RC :: $(grep '^rsdd:' <<<"$OUT")"; fi
RB_ENVX=(RSDD_REQUIRE_GO=1); rb_run "$w"; RB_ENVX=()
if [ "$RC" -eq 1 ] && grep -qF 'rsdd: DEGRADED — go not found' <<<"$OUT"; then ok "rsdd-bin go absent + RSDD_REQUIRE_GO=1: exits 1"
else no "rsdd-bin go absent + RSDD_REQUIRE_GO=1: rc=$RC"; fi
RB_PATH="$RB_FG:$PATH"
w="$(rb_tree rb-reqok)"; RB_ENVX=(RSDD_REQUIRE_GO=1); rb_run "$w"; RB_ENVX=()
if [ "$RC" -eq 0 ] && grep -qF 'rsdd: built' <<<"$OUT"; then ok "rsdd-bin RSDD_REQUIRE_GO=1 with a working build: rc 0"
else no "rsdd-bin RSDD_REQUIRE_GO=1 with a working build: rc=$RC"; fi

# (d) --cache: the key must not carry the RSDD_BIN path, and must follow the module sources
rb_cache_tree(){ # name -> tests dir, a git repo with the rb_tree layout
  local w root; w="$(rb_tree "$1" "${2:-}")"; root="${w%/research-sdd/toolbelt/tests}"
  rm -f "$w/b.test.sh"; printf '# fixture: no always-run suites\n' > "$w/impact-always.txt"; mkdir -p "$root/research-sdd/install/tests"
  rb_git -C "$root" init -q && rb_git -C "$root" add -A && rb_git -C "$root" commit -q -m base || return 1
  printf '%s' "$w"
}
rb_ran(){ local n; n="$(grep -c . "$RB_RAN" 2>/dev/null)"; printf '%s' "${n:-0}"; }
RB_RAN="$TMP/rb-ran.log"; mkdir -p "$TMP/rb-xdg"
cache_scn(){ # <scenario> <tests-dir>: prints held | broken...
  local t="$2" r1 r2 xd="$TMP/rb-xdg-$$-$RANDOM"; mkdir -p "$xd"; mkdir -p "$TMP/rb-bin2"
  printf '#!/bin/sh\necho mine\n' > "$TMP/rb-bin2/one"; cp "$TMP/rb-bin2/one" "$TMP/rb-bin2/two"; chmod 755 "$TMP/rb-bin2/one" "$TMP/rb-bin2/two"
  case "$1" in
    extbin) : > "$RB_RAN"; RB_ENVX=(XDG_CACHE_HOME="$xd" RB_RAN="$RB_RAN" RSDD_BIN="$TMP/rb-bin2/one"); rb_run "$t" --cache; r1="$(rb_ran)"
            : > "$RB_RAN"; RB_ENVX=(XDG_CACHE_HOME="$xd" RB_RAN="$RB_RAN" RSDD_BIN="$TMP/rb-bin2/two"); rb_run "$t" --cache; r2="$(rb_ran)"; RB_ENVX=()
            [ "$r1" -eq 1 ] && [ "$r2" -eq 0 ] && echo held || echo "broken first=$r1 second=$r2 (the second run must reuse the cached PASS)" ;;
    tmpbin) : > "$RB_RAN"; RB_ENVX=(XDG_CACHE_HOME="$xd" RB_RAN="$RB_RAN"); rb_run "$t" --cache; r1="$(rb_ran)"
            : > "$RB_RAN"; rb_run "$t" --cache; r2="$(rb_ran)"; RB_ENVX=()
            [ "$r1" -eq 1 ] && [ "$r2" -eq 0 ] && echo held || echo "broken first=$r1 second=$r2" ;;
    src)    : > "$RB_RAN"; RB_ENVX=(XDG_CACHE_HOME="$xd" RB_RAN="$RB_RAN"); rb_run "$t" --cache; r1="$(rb_ran)"
            printf 'package x\nvar Changed = 1\n' > "${t%/toolbelt/tests}/rsdd/internal/x.go"
            : > "$RB_RAN"; rb_run "$t" --cache; r2="$(rb_ran)"; RB_ENVX=()
            [ "$r1" -eq 1 ] && [ "$r2" -eq 1 ] && echo held || echo "broken first=$r1 second=$r2 (a must run again after the module source changed)" ;;
  esac
}
for scn in extbin tmpbin src; do
  w="$(rb_cache_tree "rb-cache-$scn")" || { no "rsdd-bin cache $scn: could not build the fixture repo"; continue; }
  v="$(cache_scn "$scn" "$w")"
  case "$scn" in
    extbin) lbl="two caller-set RSDD_BIN paths with the same bytes share one cache key" ;;
    tmpbin) lbl="the per-run built RSDD_BIN temp path does not change the cache key between runs" ;;
    src)    lbl="a change under research-sdd/rsdd changes the cache key" ;;
  esac
  if [ "$v" = held ]; then ok "rsdd-bin cache: $lbl"; else no "rsdd-bin cache: $lbl :: $v"; fi
done

# (e) --list-suites performs no build
w="$(rb_tree rb-list)"; rb_run "$w" --list-suites
if [ "$RC" -eq 0 ] && [ "$(rb_builds)" -eq 0 ] && [ ! -s "$FAKE_GO_LOG" ] && ! grep -q '^rsdd:' <<<"$OUT"; then ok "rsdd-bin --list-suites: no go invocation and no rsdd line"
else no "rsdd-bin --list-suites: rc=$RC go-log=$(cat "$FAKE_GO_LOG")"; fi
# a refused flag combination exits before any build
w="$(rb_tree rb-refuse)"; rb_run "$w" --shard 1/2 --impacted HEAD
if [ "$RC" -eq 2 ] && [ ! -s "$FAKE_GO_LOG" ]; then ok "rsdd-bin refused flags: exit 2 before any go invocation"
else no "rsdd-bin refused flags: rc=$RC go-log=$(cat "$FAKE_GO_LOG")"; fi

# --- Teeth for run-all's single rsdd build (kit issue #2422) -----------------------------------------
if [ "${1:-}" = "--prove-teeth" ]; then
  # rb_scn <scenario> <tree-name> [mutant-runner]: prints held | broken...
  rb_scn(){
    local scn="$1" nm="$2" mutf="${3:-}" t lines uniq bad
    case "$scn" in
      serial)  t="$(rb_tree "$nm" "$mutf")"; rb_run "$t"
               lines="$(wc -l < "$RB_LOG")"; uniq="$(cut -d'|' -f1 "$RB_LOG" | sort -u | wc -l)"; bad="$(grep -vc '|x|in$' "$RB_LOG")"
               [ "$RC" -eq 0 ] && [ "$lines" -eq 2 ] && [ "$uniq" -eq 1 ] && [ "${bad:-0}" -eq 0 ] && [ "$(rb_builds)" -eq 1 ] && echo held || echo "broken rc=$RC rows=$(head -1 "$RB_LOG")" ;;
      failreq) t="$(rb_tree "$nm" "$mutf")"; RB_ENVX=(FAKE_GO_FAIL=1 RSDD_REQUIRE_GO=1); rb_run "$t"; RB_ENVX=()
               [ "$RC" -eq 1 ] && echo held || echo "broken rc=$RC (RSDD_REQUIRE_GO=1 with a failed build must exit 1)" ;;
      caller)  t="$(rb_tree "$nm" "$mutf")"; RB_ENVX=(RSDD_BIN="$TMP/rb-caller/rsdd"); rb_run "$t"; RB_ENVX=()
               [ "$RC" -eq 0 ] && [ "$(rb_builds)" -eq 0 ] && grep -qxF "$TMP/rb-caller/rsdd|x|out" "$RB_LOG" && echo held || echo "broken builds=$(rb_builds) rows=$(head -1 "$RB_LOG")" ;;
      extbin|src) t="$(rb_cache_tree "$nm" "$mutf")" || { echo "broken: fixture repo"; return; }; cache_scn "$scn" "$t" ;;
    esac
  }
  rb_tooth(){ # <label> <scenario> <sed-expr>
    local lbl="$1" scn="$2" expr="$3" g m mf="$TMP/rb-mut-$1.sh"
    g="$(rb_scn "$scn" "teeth-rb-$lbl-good")"
    if [ "$g" != held ]; then no "teeth-rb-$lbl: the real runner does not hold scenario '$scn' ($g) — the tooth cannot discriminate"; return; fi
    if ! mutant_sed "$SUT" "$mf" "$expr" 2>"$TMP/rb-mut-$lbl.err"; then no "teeth-rb-$lbl: no mutant: $(cat "$TMP/rb-mut-$lbl.err")"; return; fi
    m="$(rb_scn "$scn" "teeth-rb-$lbl-mut" "$mf")"
    case "$m" in
      broken*) ok "teeth-rb-$lbl: the mutant breaks scenario '$scn' ($m) -> the case has real teeth" ;;
      *)       no "teeth-rb-$lbl: the mutant still holds scenario '$scn' (THEATER)" ;;
    esac
  }
  echo "-- teeth: run-all's single rsdd build and RSDD_BIN export (kit issue #2422) — each guard removed in turn; its scenario must then break --"
  rb_tooth build serial '/SENTINEL-RSDD-BIN-BUILD/s/go build -ldflags/go version -ldflags/'
  rb_tooth export serial '/SENTINEL-RSDD-BIN-EXPORT/s/export RSDD_BIN=/RSDD_BIN=/'
  rb_tooth caller caller '/SENTINEL-RSDD-BIN-CALLER/s/if \[\[ -n "\${RSDD_BIN:-}" \]\]/if false/'
  rb_tooth require failreq '/SENTINEL-RSDD-BIN-REQUIRE/,+3s/^  if \[\[ -n "\$RSDD_FAIL" \]\]; then$/  if false; then/'
  rb_tooth cache-env extbin '/RSDD_\* \&\& "\$v" != RSDD_BIN/s/ \&\& "\$v" != RSDD_BIN//'
  rb_tooth cache-src src '/SENTINEL-RSDD-BIN-CACHE-SRC/s/research-sdd\/rsdd\/\*)/research-sdd\/rsdd-never\/*)/'
fi

echo "== $pass passed $MID $fail failed =="
[ "$fail" -eq 0 ] || exit 1
