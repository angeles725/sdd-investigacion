#!/usr/bin/env bash
# kit-flake-hunt.test.sh — shim suite for maint/kit-flake-hunt.sh (kit issue #2209).
#
# The SUT is a compatibility shim over the Go command `rsdd maint flake-hunt` (kit issue #2212, Go port of the maint
# batch). The behaviour (classification, timeouts, load workers, the output-directory guard, the issue filing and every
# typed degraded state) is pinned in Go by research-sdd/rsdd/internal/maint/flakehunt: a differential test against the
# frozen legacy script (stdout, stderr, exit code and every file written, over ~200 scenarios), goldens for the mutation
# run, and units; the old mutation controls of the bash body moved there. This suite checks only what the shim adds, end
# to end through the real binary: the dispatch and the caller's arguments, the checkout it hunts by default, a signal
# reaching the binary (the shim `exec`s), and the exact invocation of .github/workflows/flake-hunt.yml.
#
# Every behaviour is a SCENARIO function that takes the SUT path and prints `SCEN-OK` or `SCEN-BAD: <why>`. The suite
# runs each scenario against the real SUT; --prove-teeth re-runs the same scenarios (`--scenario NAME SUT`) against
# single-edit mutants of the SHIM (lib/mutant.sh refuses a mutant that is empty, identical, not valid bash or written
# into the live tree). Fake suites live in a per-scenario temp dir; the `gh` binary is always a stub, so nothing here
# can create a real issue.
#
# Usage: kit-flake-hunt.test.sh [--prove-teeth]      Exit: 0 all held · 1 regression · 2 harness error.
set -uo pipefail

HERE="$(cd -P -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)"
SELF="$HERE/$(basename -- "${BASH_SOURCE[0]}")"
SUT_DEFAULT="$HERE/../maint/kit-flake-hunt.sh"

# The SUT is a compatibility shim over the Go binary: $RSDD_BIN wins; otherwise one binary is built into a temp dir
# (never into the tree). The scenarios re-run by --scenario inherit the exported RSDD_BIN and never build.
BIN_DIR=""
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
  BIN_DIR="$(mktemp -d)" || { echo "FATAL: cannot create a temp dir" >&2; exit 2; }
  RSDD_BIN="$BIN_DIR/rsdd"
  ( cd "$HERE/../../rsdd" && CGO_ENABLED=0 GOTOOLCHAIN=local GOFLAGS='' GOWORK=off go build -o "$RSDD_BIN" ./cmd/rsdd ) >"$BIN_DIR/build.log" 2>&1 \
    || { echo "FATAL: cannot build rsdd" >&2; tail -n 20 "$BIN_DIR/build.log" >&2; rm -rf "$BIN_DIR"; exit 2; }
fi
export RSDD_BIN

# --- fixtures ---------------------------------------------------------------------------------
# mkfake <repo> <name> <body>: a fake suite under <repo>/s/.
mkfake() { mkdir -p "$1/s"; printf '#!/usr/bin/env bash\n%s\n' "$3" >"$1/s/$2"; }
mkstandard() { # stable, flaky (odd runs), broken, skip
  mkfake "$1" stable.test.sh "printf '== s ==\n  PASS  a\n== 1 passed · 0 failed ==\n'; exit 0"
  mkfake "$1" flaky.test.sh "if [ \$((FLAKE_HUNT_RUN % 2)) -eq 1 ]; then echo '  FAIL  odd run broke'; exit 1; fi; echo '  PASS  ok'; echo '== 1 passed · 0 failed =='"
  mkfake "$1" broken.test.sh "echo '  FAIL  always'; exit 1"
  mkfake "$1" skip.test.sh "echo 'SKIP: tool absent'; exit 0"
}
# load_count <out-dir>: busy-loop workers tagged with that output directory.
# proc_running <exact-args>: true when a process with exactly these args exists (captured first, so no pipe to grep -q).
proc_running() { local t; t="$(ps -eo args=)"; grep -qxF -- "$1" <<<"$t"; }
load_count() { local n; n="$(ps -eo args= | grep -cE "^bash -c .*kit-flake-hunt-load:$1\$")"; printf '%s' "${n:-0}"; }
mkgh() { # stub gh in <dir>/gbin; behaviour driven by files in <dir>
  mkdir -p "$1/gbin"
  cat >"$1/gbin/gh" <<EOF
#!/usr/bin/env bash
printf '%s|' "\$@" >>"$1/gh.log"; echo >>"$1/gh.log"; pwd >>"$1/gh.cwd"
printf '%s\n' "\${GH_TOKEN-unset}" >>"$1/gh.tok"
case "\$1 \$2" in
  "issue list") [ -f "$1/gh-existing" ] && cat "$1/gh-existing"; exit 0 ;;
  "issue create") echo "https://example.invalid/issues/1"; exit 0 ;;
esac
exit 0
EOF
  chmod +x "$1/gbin/gh"
}
setup() { W="$(mktemp -d)"; trap 'rm -rf "$W"' EXIT; R="$W/repo"; mkdir -p "$R"; }
# run_hunt <sut> <args...> -> OUTPUT (stdout+stderr), RC
run_hunt() { local sut="$1"; shift; SEQ=$((SEQ+1)); LASTOUT="$W/out$SEQ"; OUTPUT="$(bash "$sut" --repo "$R" --out "$LASTOUT" "$@" 2>&1)"; RC=$?; }
bad() { echo "SCEN-BAD: $1"; return 1; }
SEQ=0

# --- scenarios --------------------------------------------------------------------------------
# classify: the shim passes the caller's arguments and the Go exit code and report back untouched.
sc_classify() ( setup; sut="$1"; mkstandard "$R"
  run_hunt "$sut" --runs 4 --load 0 --suite s/stable.test.sh --suite s/flaky.test.sh --suite s/broken.test.sh --suite s/skip.test.sh
  [ "$RC" -eq 1 ] || bad "exit $RC, want 1 (a flaky suite) out=[$OUTPUT]" || exit 1
  grep -qxF 'flaky: s/flaky.test.sh failed 2/4 — FAIL  odd run broke' <<<"$OUTPUT" || bad "no exact flaky line: [$OUTPUT]" || exit 1
  grep -qxF 'broken: s/broken.test.sh failed 4/4 — FAIL  always' <<<"$OUTPUT" || bad "no exact broken line: [$OUTPUT]" || exit 1
  grep -qxF 'Flake hunt: runs=4 suites=4 load=0 flaky=1 broken=1 stable=1 skipped=1' <<<"$OUTPUT" || bad "totals: [$OUTPUT]" || exit 1
  t="$LASTOUT/results.tsv"; [ "$(wc -l <"$t")" -eq 16 ] || bad "results.tsv has $(wc -l <"$t") rows, want 16" || exit 1
  echo SCEN-OK )

# usage: -h is help on stderr with exit 0, a bad flag is a usage error with exit 2 (the shim must not swallow either).
sc_usage() ( setup; sut="$1"
  OUTPUT="$(bash "$sut" -h 2>&1 >/dev/null)"; RC=$?
  { [ "$RC" -eq 0 ] && grep -q '^usage: kit-flake-hunt.sh \[--repo DIR\]' <<<"$OUTPUT"; } || bad "-h: rc=$RC [$OUTPUT]" || exit 1
  OUTPUT="$(bash "$sut" --bogus 2>&1)"; RC=$?
  { [ "$RC" -eq 2 ] && grep -q 'unknown argument: --bogus' <<<"$OUTPUT"; } || bad "--bogus: rc=$RC [$OUTPUT]" || exit 1
  echo SCEN-OK )

# default_repo: without --repo the shim hunts the checkout it lives in (the Go command cannot see the shim's directory).
sc_default_repo() ( setup; sut="$1"
  K="$W/kit"; T="$K/research-sdd/toolbelt"; mkdir -p "$T/maint" "$T/tests"
  cp "$sut" "$T/maint/kit-flake-hunt.sh"; ln -s "$HERE/../lib" "$T/lib"
  printf '#!/usr/bin/env bash\nprintf "s/where.test.sh\\n"\n' >"$T/tests/run-all.sh"
  mkfake "$K" where.test.sh "pwd >\"$W/where\"; echo '== 1 passed · 0 failed =='"
  # No kit may resolve from the host (a mutant of the shim that drops its own checkout would otherwise hunt a REAL kit):
  # the launcher files live under HOME, and the two agent-home variables name more of them.
  OUTPUT="$(cd "$W" && env -u RESEARCH_SDD_KIT -u GENTLE_PI_AGENT_HOME -u PI_CODING_AGENT_DIR "HOME=$W/nohome" bash "$T/maint/kit-flake-hunt.sh" --out "$W/o" --runs 1 --load 0 2>&1)"; RC=$?
  [ "$RC" -eq 0 ] || bad "exit $RC, want 0 out=[$OUTPUT]" || exit 1
  grep -qxF 'Flake hunt: runs=1 suites=1 load=0 flaky=0 broken=0 stable=1 skipped=0' <<<"$OUTPUT" || bad "totals: [$OUTPUT]" || exit 1
  [ "$(cat "$W/where" 2>/dev/null)" = "$(cd -P "$K" && pwd -P)" ] || bad "the suite ran in [$(cat "$W/where" 2>/dev/null)], want the shim's own checkout [$K]" || exit 1
  # an explicit --repo still wins over the shim's own checkout
  mkfake "$R" where.test.sh "pwd >\"$W/where2\"; echo '== 1 passed · 0 failed =='"
  OUTPUT="$(cd "$W" && bash "$T/maint/kit-flake-hunt.sh" --repo "$R" --out "$W/o2" --runs 1 --load 0 --suite s/where.test.sh 2>&1)"; RC=$?
  [ "$RC" -eq 0 ] && [ "$(cat "$W/where2" 2>/dev/null)" = "$(cd -P "$R" && pwd -P)" ] || bad "--repo did not win: rc=$RC [$(cat "$W/where2" 2>/dev/null)] [$OUTPUT]" || exit 1
  echo SCEN-OK )

# interrupt: the shim `exec`s the binary, so a TERM sent to the shim's pid reaches it; it stops the load and the suite.
sc_interrupt() ( setup; sut="$1"
  mkfake "$R" hang.test.sh "exec sleep 9.137"
  bash "$sut" --repo "$R" --out "$W/outI" --runs 1 --load 2 --load-timeout 6 --suite-timeout 8 --suite s/hang.test.sh >"$W/int.out" 2>&1 &
  tp=$!
  for _ in $(seq 1 100); do
    [ "$(load_count "$W/outI")" -ge 2 ] && proc_running 'sleep 9.137' && break; sleep 0.1
  done
  [ "$(load_count "$W/outI")" -ge 2 ] || { kill "$tp" 2>/dev/null; bad "load never started"; exit 1; }
  t0=$SECONDS; kill -TERM "$tp"; wait "$tp"; rc=$?; took=$((SECONDS - t0))
  for _ in $(seq 1 30); do
    [ "$(load_count "$W/outI")" -eq 0 ] && ! proc_running 'sleep 9.137' && break; sleep 0.1
  done
  n="$(load_count "$W/outI")"; [ "$n" -eq 0 ] || bad "$n load worker(s) survived an interrupted tool" || exit 1
  ! proc_running 'sleep 9.137' || bad "the running suite survived an interrupted tool" || exit 1
  [ "$rc" -eq 143 ] || bad "interrupted tool exited $rc, want 143" || exit 1
  [ "$took" -le 3 ] || bad "interrupted tool took ${took}s to exit (it waited for its children instead of stopping them)" || exit 1
  echo SCEN-OK )

# workflow: the exact invocation of .github/workflows/flake-hunt.yml (--suites, --out, --evidence-url, --file-issues=apply
# with a CI token): it files an issue through gh, and the suites under test never see the token.
sc_workflow() ( setup; sut="$1"; mkstandard "$R"; mkgh "$W"
  url='https://example.invalid/o/r/actions/runs/42'
  mkfake "$R" tok.test.sh "echo \"gh=\${GH_TOKEN-unset} gt=\${GITHUB_TOKEN-unset}\" >>$W/suite.tok; echo '  FAIL x'; exit 1"
  printf 's/stable.test.sh\ns/tok.test.sh\n' >"$W/suites.txt"
  OUTPUT="$(cd "$R" && GH_TOKEN=secret-gh GITHUB_TOKEN=secret-gt PATH="$W/gbin:$PATH" bash "$sut" --repo "$R" --runs 2 --prove-teeth --load 0 \
    --suites "$W/suites.txt" --out "$W/flake/1" --evidence-url "$url" --file-issues=apply 2>&1)"; RC=$?
  [ "$RC" -eq 1 ] || bad "exit $RC, want 1 (a broken suite) out=[$OUTPUT]" || exit 1
  grep -q '^issue|create|--title|flake: tok.test.sh failed 2/2 under CPU load|--label|type:bug|--body-file|' "$W/gh.log" || bad "create not run as specified: $(cat "$W/gh.log" 2>&1)" || exit 1
  grep -qxF "evidence: $url" "$W/flake/1/issue-tok.test.sh.md" || bad "the issue body lacks the evidence line" || exit 1
  [ "$(sort -u "$W/suite.tok")" = "gh=unset gt=unset" ] || bad "a suite saw a token: $(sort -u "$W/suite.tok")" || exit 1
  grep -qx 'secret-gh' "$W/gh.tok" || bad "gh did not receive GH_TOKEN: $(cat "$W/gh.tok" 2>&1)" || exit 1
  [ "$(sort -u "$W/gh.cwd")" = "$(cd -P "$R" && pwd -P)" ] || bad "gh ran in [$(sort -u "$W/gh.cwd")], want the repo" || exit 1
  echo SCEN-OK )

SCENARIOS=(classify usage default_repo interrupt workflow)
SCEN_DESC=(
  "the shim passes the caller's arguments and returns the Go report, results.tsv and exit code"
  "-h is help (exit 0) and a bad flag a usage error (exit 2), both through the shim"
  "without --repo the shim hunts the checkout it lives in; an explicit --repo wins"
  "a TERM to the shim reaches the binary: no load worker and no running suite survive, exit 143"
  "the workflow's invocation (--suites --out --evidence-url --file-issues=apply with a CI token) files the issue; suites never see the token"
)

if [ "${1:-}" = "--scenario" ]; then
  [ "$#" -eq 3 ] || { echo "usage: --scenario NAME SUT" >&2; exit 2; }
  "sc_$2" "$3"; exit $?
fi

# --- main -------------------------------------------------------------------------------------
[ -f "$SUT_DEFAULT" ] || { echo "FATAL: SUT not found: $SUT_DEFAULT" >&2; exit 2; }
pass=0; fail=0
ok() { printf '  PASS  %s\n' "$1"; pass=$((pass+1)); }
no() { printf '  FAIL  %s\n' "$1"; fail=$((fail+1)); }
echo "== kit-flake-hunt.test.sh =="

[ -x "$SUT_DEFAULT" ] && ok "script exists and is executable" || no "script missing or not executable: $SUT_DEFAULT"
if grep -qE '^rsdd_exec maint flake-hunt ' "$SUT_DEFAULT" && [ "$(grep -cvE '^[[:space:]]*(#|$)' "$SUT_DEFAULT")" -le 12 ]; then ok "the script is a shim over rsdd maint flake-hunt (no hunting logic left in bash)"
else no "the script is not a thin shim over 'rsdd maint flake-hunt'"; fi
for i in "${!SCENARIOS[@]}"; do
  res="$("sc_${SCENARIOS[$i]}" "$SUT_DEFAULT" 2>&1)"
  if [ "$(tail -n 1 <<<"$res")" = "SCEN-SKIP" ]; then printf '  SKIP  %s (prerequisite missing)\n' "${SCEN_DESC[$i]}"
  elif [ "$(tail -n 1 <<<"$res")" = "SCEN-OK" ]; then ok "${SCEN_DESC[$i]}"; else no "${SCEN_DESC[$i]} :: $(grep -m1 '^SCEN-BAD' <<<"$res" || echo "${res:0:300}")"; fi
done

if [ "${1:-}" = "--prove-teeth" ]; then
  echo "-- teeth: each single-edit mutant of the SHIM must turn its scenario red (SCEN-BAD), not crash --"
  # shellcheck source=lib/mutant.sh
  . "$HERE/lib/mutant.sh"
  mutant_bootstrap mutant_chain_or_count mutant_tooth mutant_crash_re mutant_cleanup_register || exit 2
  MT="$(mktemp -d)"; mutant_cleanup_register "$MT" || exit 2
  [ -z "$BIN_DIR" ] || mutant_cleanup_register "$BIN_DIR" || exit 2
  CRASH="$(mutant_crash_re bash cmd)" || exit 2
  # a mutant of the shim must still find ../lib/rsdd-exec.sh: it lives in a throwaway kit skeleton
  KC="$MT/kit"; mkdir -p "$KC/maint" && ln -s "$HERE/../lib" "$KC/lib"
  # teeth <label> <scenario> <sed-expr>: the original must print SCEN-OK (rc 0), the mutant SCEN-BAD (rc 1).
  teeth() {
    local m="$KC/maint/$1.sh"
    if mutant_chain_or_count fail "teeth: $1" "$SUT_DEFAULT" "$m" "$3"; then
      if mutant_tooth "teeth: $1" 0 1 "$m" --orig "$SUT_DEFAULT" --good-has 'SCEN-OK' --bad-has 'SCEN-BAD' --bad-lacks "$CRASH" -- bash "$SELF" --scenario "$2" @SUT@; then
        pass=$((pass+1)); else fail=$((fail+1)); fi
    fi
  }
  teeth shim-dispatches-elsewhere usage 's/^rsdd_exec maint flake-hunt /rsdd_exec maint gate /'
  teeth shim-drops-the-callers-arguments classify 's/ "\$@"$//'
  teeth shim-drops-its-own-checkout default_repo 's/ --repo "\$_RSDD_SELF\/\.\.\/\.\.\/\.\."//'
  teeth shim-checkout-overrides-the-caller default_repo 's/^rsdd_exec maint flake-hunt --repo \("[^"]*"\) "\$@"$/rsdd_exec maint flake-hunt "$@" --repo \1/'
  teeth shim-forks-instead-of-exec interrupt 's/^rsdd_exec maint flake-hunt \(.*\)$/rsdd_exec maint flake-hunt \1 \&\nwait/'
fi

echo "== $pass passed · $fail failed =="
[ "$fail" -eq 0 ]
