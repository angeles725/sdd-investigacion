#!/usr/bin/env bash
# ci-go-test-coverage.test.sh — every Go test of research-sdd/rsdd runs in at least one CI job of a PR, and the whole
# module runs ONCE (kit issue #2932).
#
# Why: rsdd-go.yml ran the whole module twice per PR, `make race` in the `rsdd-go` job and the plain `make test` in
# `rsdd-go-test`. The plain job now runs only the RESIDUE of the race run:
#   1. the packages holding a test file whose build constraint names `race` or `cgo` (`make race` sets -race and
#      CGO_ENABLED=1, `make test` neither, so such a file is compiled out of one of the two, and a test reading a
#      constant it defines may skip there). `make norace` runs them (NORACE_PKGS) without -race, under the test cap;
#   2. the panic-boundary mutation control of rsdd-go.test.sh.
# A job shrunk too far stays green, so this suite pins the whole chain:
#   workflow  rsdd-go runs `make race TESTFLAGS=-count=1` unconditionally (never a cached verdict); rsdd-go-test runs
#             rsdd-go.test.sh --prove-teeth with RSDD_BRIDGE_PART=residue on pull_request and push; the unsharded
#             nightly rsdd-go-bridge job keeps both halves (the plain whole-module run that is left); the three job
#             ids carry no `name:` (they are the check names).
#   Makefile  `race` tests ./... under -race; `norace` tests NORACE_PKGS capped, without -race or cgo.
#   residue   NORACE_PKGS == the packages of every _test.go file whose build constraint names race or cgo.
#   bridge    RSDD_BRIDGE_PART=residue plans `make norace` and keeps the control; unset plans the whole module. The
#             dispatch is OBSERVED: the suite runs with a fake `go` and a fake `make` first on PATH and the make argv is read.
#
# Enumerator coverage (CLAUDE.md section 7). Recognised: `//go:build` and `// +build` lines before the package clause
# whose expression has the word race or cgo, in every .go file outside testdata/, vendor/, `_*` and `.*` entries.
# A NON-test file under such a constraint is a finding: tests of the packages importing it can become race-conditional
# and this check does not follow imports. NOT seen: a test that detects the race detector or cgo at run time
# (debug.ReadBuildInfo, the environment), and a test that fails only under the 1 GiB cap of `make test`; the nightly
# plain whole-module run is what still covers those. Out of scope, identical in both runs: OS/arch constraints, `nodiff`.
#
# Usage: ci-go-test-coverage.test.sh [--prove-teeth]
# Exit : 0 held · 1 finding · 2 harness error (absent workflow, module or bridge; ruby, make or timeout missing)
set -uo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
TOOLBELT="$(cd "$HERE/.." && pwd)"  # LINT-CD-PHYSICAL-OK: test driver locating its SUT; tests run from the kit checkout, never through a rendered/symlinked toolbelt (kit issue #1024 round 5)
REPO="$(cd "$TOOLBELT/../.." && pwd)"  # LINT-CD-PHYSICAL-OK: test driver locating its SUT; tests run from the kit checkout, never through a rendered/symlinked toolbelt (kit issue #1024 round 5)

pass=0; fail=0
ok(){ printf '  PASS  %s\n' "$1"; pass=$((pass+1)); }
no(){ printf '  FAIL  %s\n' "$1"; fail=$((fail+1)); }

WORKFLOW="$REPO/.github/workflows/rsdd-go.yml"
MOD="$REPO/research-sdd/rsdd"
BRIDGE="$HERE/rsdd-go.test.sh"
for f in "$WORKFLOW" "$MOD/Makefile" "$BRIDGE"; do
  [ -f "$f" ] || { printf 'FATAL: absent-input: %s\n' "$f" >&2; exit 2; }
done
for t in ruby make timeout; do
  command -v "$t" >/dev/null 2>&1 || { printf 'FATAL: degraded: %s not found\n' "$t" >&2; exit 2; }
done
SCRATCH="$(mktemp -d)" || exit 2
trap 'rm -rf "$SCRATCH"' EXIT

echo "== ci-go-test-coverage.test.sh =="

# check_workflow FILE -> one finding per line; rc 0 clean, 1 findings.
WF_RB='
d = (YAML.load_file(ARGV[0]) rescue nil)
jobs = d.is_a?(Hash) ? d["jobs"] : nil
(puts "workflow: unparseable YAML or no jobs"; exit 1) unless jobs.is_a?(Hash)
bad = []
ids = %w[rsdd-go rsdd-go-bridge rsdd-go-test]
bad << "workflow: job ids are [#{jobs.keys.sort.join(" ")}], want [#{ids.join(" ")}] (they are the check names)" unless jobs.keys.sort == ids
job = ->(id) { jobs[id].is_a?(Hash) ? jobs[id] : {} }
ids.each { |id| bad << "#{id}: has a name: (the check name must stay the job id)" if job.(id).key?("name") }
off = ->(h) { h["continue-on-error"].to_s == "true" }
runs = ->(j) { (j["steps"] || []).select { |s| s.is_a?(Hash) && s["run"].is_a?(String) && !s.key?("if") && !off.(s) }.map { |s| s["run"].strip } }
race, res, br = job.("rsdd-go"), job.("rsdd-go-test"), job.("rsdd-go-bridge")
bad << "rsdd-go: no enabled step runs exactly `make race TESTFLAGS=-count=1` (the one whole-module run)" unless runs.(race).include?("make race TESTFLAGS=-count=1")
bad << "rsdd-go: the job is conditional or continue-on-error (the whole module would not always run)" if race.key?("if") || off.(race)
bad << "rsdd-go: run steps do not default to research-sdd/rsdd" unless race.dig("defaults", "run", "working-directory") == "research-sdd/rsdd"
env = res["env"].is_a?(Hash) ? res["env"] : {}
bad << "rsdd-go-test: RSDD_BRIDGE_PART is #{env["RSDD_BRIDGE_PART"].inspect}, want \"residue\" (the whole module must run once, under -race)" unless env["RSDD_BRIDGE_PART"] == "residue"
bad << "rsdd-go-test: RSDD_REQUIRE_GO is not \"1\" (a missing toolchain would SKIP)" unless env["RSDD_REQUIRE_GO"].to_s == "1"
bad << "rsdd-go-test: no enabled step runs `bash research-sdd/toolbelt/tests/rsdd-go.test.sh --prove-teeth` (without --prove-teeth the panic-boundary control does not run)" unless runs.(res).include?("bash research-sdd/toolbelt/tests/rsdd-go.test.sh --prove-teeth")
bad << "rsdd-go-test: if: is #{res["if"].inspect}, want pull_request or push" unless res["if"].to_s.strip == "github.event_name == \x27pull_request\x27 || github.event_name == \x27push\x27"
bad << "rsdd-go-test: continue-on-error" if off.(res)
benv = br["env"].is_a?(Hash) ? br["env"] : {}
bad << "rsdd-go-bridge: RSDD_BRIDGE_PART is #{benv["RSDD_BRIDGE_PART"].inspect}; the unsharded nightly job must keep both halves (the plain whole-module run)" unless benv["RSDD_BRIDGE_PART"] == "${{ matrix.shard != 0 && \x27teeth\x27 || \x27\x27 }}"
puts bad
exit(bad.empty? ? 0 : 1)
'
check_workflow() { ruby -ryaml -e "$WF_RB" "$1"; }

# mk_n MODDIR MAKEFILE TARGET -> `make -n` of the target, with no caller-exported knob in the way.
mk_n() {
  env -u NORACE_PKGS -u TESTFLAGS -u TEST_TIMEOUT -u TEST_MEM_KB -u RACE_TIMEOUT -u RACE_MEM_KB -u MAKEFLAGS -u MFLAGS \
    make -n -f "$2" -C "$1" "$3" 2>&1
}

# check_makefile MODDIR MAKEFILE -> findings; rc 0 clean, 1 findings.
check_makefile() {
  local r n bad=0
  r="$(mk_n "$1" "$2" race)" || { echo "Makefile: make -n race failed: $(grep -F -m 1 "***" <<<"$r")"; return 1; }
  n="$(mk_n "$1" "$2" norace)" || { echo "Makefile: make -n norace failed: $(grep -F -m 1 "***" <<<"$n")"; return 1; }
  grep -Eq -e 'go test -timeout [^ ]+ +-race \./\.\.\.$' <<<"$r" || { echo "Makefile: race does not run \`go test ... -race ./...\` (the whole module)"; bad=1; }
  grep -q 'capexec' <<<"$n" && grep -q 'ulimit -v 1048576' <<<"$n" || { echo "Makefile: norace is not under the make test memory cap"; bad=1; }
  if grep -q -e '-race' -e 'CGO_ENABLED=1' -e '\./\.\.\.' <<<"$n"; then echo "Makefile: norace runs with -race, with cgo, or over ./..."; bad=1; fi
  grep -q '^export CGO_ENABLED := 0$' "$2" || { echo "Makefile: CGO_ENABLED is no longer 0 by default (norace would build with cgo)"; bad=1; }
  return "$bad"
}

# norace_list MODDIR MAKEFILE -> the packages `make norace` tests, one per line, sorted.
norace_list() {
  local out
  out="$(mk_n "$1" "$2" norace)" || { grep -F -m 1 "***" <<<"$out" >&2; return 1; }
  sed -n 's/.* go test -timeout [^ ]* *//p' <<<"$out" | tr ' ' '\n' | sed '/^$/d' | LC_ALL=C sort
}

# race_constrained MODDIR -> `test <file>` / `nontest <file>` per .go file whose build constraint names race or cgo,
# then `N <files scanned>`.
race_constrained() {
  ( cd "$1" 2>/dev/null || exit 3
    find . \( -type d \( -name testdata -o -name vendor -o -name '_*' -o -name '.?*' \) -prune \) \
        -o -type f -name '*.go' ! -name '_*' ! -name '.*' -print0 \
      | LC_ALL=C sort -z | xargs -0 -r awk '
          FNR == 1 { n++; over = 0 }
          over { next }
          /^package[ \t]/ { over = 1; next }
          /^\/\/go:build[ \t]/ || /^\/\/ \+build[ \t]/ {
            l = $0; gsub(/[^A-Za-z0-9_.]/, " ", l); l = " " l " "
            if (l ~ / (race|cgo) /) { print (FILENAME ~ /_test\.go$/ ? "test" : "nontest"), FILENAME; over = 1 }
          }
          END { print "N", n + 0 }' \
      | awk '$1 == "N" { s += $2; next } { print } END { print "N", s + 0 }' )
}

# check_residue MODDIR [MAKEFILE] -> findings; rc 0 clean (prints what it scanned), 1 findings, 2 could not look.
check_residue() {
  local mod="$1" mk="${2:-$1/Makefile}" scan n want have p bad=0
  [ -d "$mod" ] || { echo "absent-input: no module directory $mod"; return 2; }
  scan="$(race_constrained "$mod")" || { echo "degraded: cannot scan $mod"; return 2; }
  n="$(awk '$1 == "N" { print $2 }' <<<"$scan")"
  [ "${n:-0}" -gt 0 ] || { echo "empty-input: no .go file under $mod (the enumerator saw nothing)"; return 2; }
  have="$(norace_list "$mod" "$mk" 2>/dev/null)" || { echo "degraded: cannot read the norace package list of $mk"; return 2; }
  want="$(awk '$1 == "test" { p = $2; sub(/\/[^\/]*$/, "", p); print p }' <<<"$scan" | LC_ALL=C sort -u)"
  while read -r p; do
    [ -n "$p" ] && { echo "nontest $p: a race/cgo build constraint on a non-test file; tests of its importers may differ under -race and this check does not follow imports"; bad=1; }
  done < <(awk '$1 == "nontest" { print $2 }' <<<"$scan")
  while read -r p; do
    [ -n "$p" ] || continue
    grep -qxF -e "$p" <<<"$have" || { echo "unlisted $p: a test file there has a race/cgo build constraint, so the -race run does not cover the package; add it to NORACE_PKGS (research-sdd/rsdd/Makefile)"; bad=1; }
  done <<<"$want"
  while read -r p; do
    [ -n "$p" ] || continue
    grep -qxF -e "$p" <<<"$want" || { echo "stale $p: in NORACE_PKGS, but no test file there has a race/cgo build constraint"; bad=1; }
  done <<<"$have"
  [ "$bad" -eq 0 ] && echo "$n .go files scanned; residue packages: ${want//$'\n'/ }"
  return "$bad"
}

# check_bridge BRIDGE -> findings; rc 0 clean, 1 findings. The plan the bridge prints, and the control's gate.
check_bridge() {
  local b="$1" p bad=0
  p="$(bash "$b" --part-plan residue 1 2>&1)"
  [ "$p" = "test=1 teeth=0 target=norace" ] || { echo "bridge: --part-plan residue 1 prints [$p], want [test=1 teeth=0 target=norace]"; bad=1; }
  p="$(bash "$b" --part-plan '' 1 2>&1)"
  [ "$p" = "test=1 teeth=1" ] || { echo "bridge: --part-plan '' 1 prints [$p], want [test=1 teeth=1] (the unpartitioned nightly run tests the whole module)"; bad=1; }
  p="$(grep -cF 'if [ "$RUN_TEST" -eq 1 ] && MUTANT_SYNTAX=none mutant_chain_or_count fail "panic-boundary mutation"' "$b")"
  [ "$p" = 1 ] || { echo "bridge: the panic-boundary control is not gated on RUN_TEST alone ($p matching lines), so the residue part may not run it"; bad=1; }
  return "$bad"
}

# check_dispatch BRIDGE PART... -> findings; rc 0 clean, 1 findings, 2 could not look. PART is `residue` or `unset`.
# Runs the bridge with a fake `go` (a new enough version, nothing else) and a fake `make` (records its argv, prints one
# `ok` package) first on PATH: the first make call is the suite's own Go test run. No real Go command can start.
check_dispatch() {
  local b="$1" d part val want first bad=0 pids=()
  shift
  d="$(mktemp -d "$SCRATCH/disp.XXXXXX")" || return 2
  mkdir "$d/bin"
  printf '#!/bin/sh\n[ "$1" = version ] && echo "go version go9.99.0 linux/amd64"\nexit 0\n' > "$d/bin/go"
  printf '#!/bin/sh\nprintf "%%s\\n" "$*" >> "$FAKE_MAKE_LOG"\nprintf "ok  \\texample.test/m/a\\t0.004s\\n"\n' > "$d/bin/make"
  chmod +x "$d/bin/go" "$d/bin/make"
  if [ "$(PATH="$d/bin:$PATH" command -v make)" != "$d/bin/make" ] || [ "$(PATH="$d/bin:$PATH" command -v go)" != "$d/bin/go" ]; then
    echo "dispatch: the fake go and make are not first on PATH; refusing to start a real Go run"; return 2
  fi
  for part in "$@"; do
    val="$part"; [ "$part" = unset ] && val=""
    : > "$d/$part.log"
    env -u RSDD_TEETH_SHARD -u RSDD_TEETH_BASE -u RSDD_GO_SELFTEST_NESTED -u RSDD_GO_NEST_DEPTH \
      PATH="$d/bin:$PATH" FAKE_MAKE_LOG="$d/$part.log" RSDD_GO_MOD="$MOD" RSDD_REQUIRE_GO="" RSDD_BRIDGE_PART="$val" \
      timeout 300 bash "$b" > "$d/$part.out" 2>&1 &
    pids+=("$!")
  done
  for part in "${pids[@]}"; do wait "$part"; done
  for part in "$@"; do
    want="test"; [ "$part" = residue ] && want=norace
    first="$(sed -n 1p "$d/$part.log")"
    [ "$first" = "-s -C $MOD $want TESTFLAGS=-count=1" ] || { echo "dispatch: RSDD_BRIDGE_PART=$part ran [make $first] first, want [make -s -C $MOD $want TESTFLAGS=-count=1]"; bad=1; }
    if [ "$part" = residue ] && grep -qxF -e "-s -C $MOD test TESTFLAGS=-count=1" "$d/$part.log"; then
      echo "dispatch: RSDD_BRIDGE_PART=residue also ran the whole-module make test"; bad=1
    fi
  done
  return "$bad"
}

# judge LABEL WANT_RC CMD... -> PASS when CMD returns WANT_RC; its output is shown on a FAIL.
judge() {
  local label="$1" want="$2" out rc; shift 2
  out="$("$@" 2>&1)"; rc=$?
  if [ "$rc" -eq "$want" ]; then ok "$label"; else no "$label (rc=$rc, want $want): ${out//$'\n'/ | }"; fi
}

judge "workflow: the whole module runs once under -race and rsdd-go-test runs the residue part" 0 check_workflow "$WORKFLOW"
judge "Makefile: race tests ./... under -race; norace is capped, without -race or cgo" 0 check_makefile "$MOD" "$MOD/Makefile"
live="$(check_residue "$MOD")"; rc=$?
if [ "$rc" -eq 0 ]; then ok "residue: NORACE_PKGS equals the packages with a race/cgo build constraint ($live)"
else no "residue (rc=$rc): ${live//$'\n'/ | }"; fi
judge "bridge: the residue part plans make norace, unset plans the whole module, the control is gated on RUN_TEST" 0 check_bridge "$BRIDGE"
judge "dispatch: RSDD_BRIDGE_PART=residue runs make norace and never the whole module; unset still runs make test" 0 check_dispatch "$BRIDGE" residue unset

# Enumerator on a scratch module: the constrained file in the FIRST (a), MIDDLE (m) and LAST (z) package, both
# constraint syntaxes, race and cgo; and everything that must NOT count.
FX="$SCRATCH/fx"; mkdir -p "$FX"/a "$FX"/b/testdata "$FX"/m "$FX"/z "$FX"/_skip
gof() { local f="$FX/$1"; shift; printf '%s\n' "$@" > "$f"; }
gof go.mod 'module fx'
gof a/a_test.go '//go:build !race' '' 'package a'
gof b/b_test.go 'package b'
gof b/words_test.go '//go:build tracer && embrace' '' 'package b'
gof b/late_test.go 'package b' '//go:build race'
gof b/testdata/t_test.go '//go:build !race' '' 'package t'
gof _skip/s_test.go '//go:build race' '' 'package s'
gof m/m_test.go '// Copyright' '' '//go:build linux && !race' '' 'package m'
gof z/z_test.go '// +build !cgo' '' 'package z'
fxmk() { sed "s|^NORACE_PKGS := .*|NORACE_PKGS := $1|" "$MOD/Makefile" > "$FX/Makefile"; }
fxmk './a ./m ./z'
judge "enumerator: //go:build and +build, race and cgo, in the first, middle and last package are the residue; testdata, _dirs, look-alike words and a line after the package clause are not" 0 check_residue "$FX" "$FX/Makefile"
for drop in a m z; do
  fxmk "$(sed "s| \./$drop||" <<<" ./a ./m ./z")"
  out="$(check_residue "$FX" "$FX/Makefile")"; rc=$?
  if [ "$rc" -eq 1 ] && grep -q "^unlisted \./$drop: " <<<"$out" && [ "$(grep -c '' <<<"$out")" = 1 ]; then
    ok "enumerator: a constrained test file in ./$drop that NORACE_PKGS does not list is the one finding"
  else no "enumerator: unlisted ./$drop not reported alone (rc=$rc): ${out//$'\n'/ | }"; fi
done
fxmk './a ./b ./m ./z'
out="$(check_residue "$FX" "$FX/Makefile")"; rc=$?
if [ "$rc" -eq 1 ] && [ "$out" = "stale ./b: in NORACE_PKGS, but no test file there has a race/cgo build constraint" ]; then
  ok "enumerator: a listed package with no constrained test file is stale"
else no "enumerator: stale ./b not reported alone (rc=$rc): ${out//$'\n'/ | }"; fi
fxmk './a ./m ./z'; gof m/m.go '//go:build race' '' 'package m'
out="$(check_residue "$FX" "$FX/Makefile")"; rc=$?
if [ "$rc" -eq 1 ] && grep -q '^nontest \./m/m\.go: ' <<<"$out"; then ok "enumerator: a race constraint on a non-test file is a finding (imports are not followed)"
else no "enumerator: non-test constrained file not reported (rc=$rc): ${out//$'\n'/ | }"; fi
mkdir "$SCRATCH/empty"; cp "$FX/Makefile" "$SCRATCH/empty/Makefile"
out="$(check_residue "$SCRATCH/absent" "$FX/Makefile")"; rc=$?
out2="$(check_residue "$SCRATCH/empty")"; rc2=$?
if [ "$rc" -eq 2 ] && [ "$rc2" -eq 2 ] && grep -q '^absent-input: ' <<<"$out" && grep -q '^empty-input: ' <<<"$out2"; then
  ok "enumerator: an absent module and a module with no .go file are typed (absent-input, empty-input), never a clean zero"
else no "enumerator: absent/empty not typed (rc=$rc/$rc2): $out / $out2"; fi

# ---- Teeth: mutate a COPY of each link of the chain; the matching check must report a finding (rc 1) ----
if [ "${1:-}" = "--prove-teeth" ]; then
  # shellcheck source=lib/mutant.sh
  . "$HERE/lib/mutant.sh"
  mutant_bootstrap mutant_chain || exit 2
  echo "-- teeth: a mutated copy of the workflow, the Makefile or the bridge must turn its check red --"
  mkdir "$SCRATCH/mut"
  # mut LABEL SYNTAX ORIG SED CHECK...: CHECK runs with the word @M@ replaced by the mutant's path.
  mut() {
    local label="$1" syn="$2" orig="$3" expr="$4" m="$SCRATCH/mut/${3##*/}" w out rc a=()
    shift 4
    if ! MUTANT_SYNTAX="$syn" mutant_chain "teeth $label: mutant build" "$orig" "$m" "$expr"; then fail=$((fail+1)); return; fi
    for w in "$@"; do a+=("${w//@M@/"$m"}"); done
    out="$("${a[@]}" 2>&1)"; rc=$?
    if [ "$rc" -eq 1 ]; then ok "teeth $label: detected [${out%%$'\n'*}]"
    else no "teeth $label: the check returned $rc on the mutant, want 1 (theater): ${out//$'\n'/ | }"; fi
    rm -f "$m"
  }
  mut "A rsdd-go-test back on the whole module" none "$WORKFLOW" 's/RSDD_BRIDGE_PART: residue/RSDD_BRIDGE_PART: test/' check_workflow @M@
  mut "B race run may read a cached verdict" none "$WORKFLOW" 's/run: make race TESTFLAGS=-count=1/run: make race/' check_workflow @M@
  mut "C residue job without --prove-teeth" none "$WORKFLOW" '/^  rsdd-go-test:/,$s/rsdd-go\.test\.sh --prove-teeth$/rsdd-go.test.sh/' check_workflow @M@
  mut "D race job made conditional" none "$WORKFLOW" '/^  rsdd-go:$/a\    if: false' check_workflow @M@
  mut "E NORACE_PKGS loses the constrained package" none "$MOD/Makefile" 's|^NORACE_PKGS := .*|NORACE_PKGS := ./internal/cli|' check_residue "$MOD" @M@
  mut "F norace run under -race" none "$MOD/Makefile" '/^norace:/,/^$/s/ go test / go test -race /' check_makefile "$MOD" @M@
  mut "G race run narrowed to one package" none "$MOD/Makefile" 's|-race \./\.\.\.|-race ./internal/cli|' check_makefile "$MOD" @M@
  mut "H bridge ignores the planned target" bash "$BRIDGE" 's/make -s -C "\$MOD" "\$TEST_TARGET" /make -s -C "$MOD" test /' check_dispatch @M@ residue
  mut "I control gated on the whole-module target" bash "$BRIDGE" 's/^if \[ "\$RUN_TEST" -eq 1 \] && MUTANT_SYNTAX=none/if [ "$TEST_TARGET" = test ] \&\& MUTANT_SYNTAX=none/' check_bridge @M@
  mut "J residue part plans the whole module" bash "$BRIDGE" 's/TEST_TARGET=norace ;;/TEST_TARGET=test ;;/' check_bridge @M@
fi

printf '== %d passed · %d failed ==\n' "$pass" "$fail"
[ "$fail" -eq 0 ] || exit 1
