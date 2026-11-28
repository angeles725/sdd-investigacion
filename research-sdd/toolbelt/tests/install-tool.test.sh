#!/usr/bin/env bash
# install-tool.test.sh — regression/characterization harness for install-tool.sh.
#
# WHY THIS SHAPE. install-tool.sh had NO test suite. This harness pins its
# observable contract (exit codes + the CALLS argv log + INSTALLED-TOOLS.md
# status) so a future edit that breaks idempotency, the install/fail split, or
# --check/--list is caught. Every case here is GREEN against the current script
# — it characterizes correct behavior; the teeth (below) are what stop it from
# being characterization theater.
#
# SHIM (kit issue #2270). install-tool.sh is now an rsdd_exec shim over `rsdd install tool`; the logic lives in
# rsdd/internal/install/tool, where the frozen script (testdata/legacy) is the oracle of a differential test over
# 335 stubbed scenarios and a bash-free replay. This suite stays the black-box check THROUGH the shim: each box gets
# a copy of the shim, of lib/rsdd-exec.sh and $RSDD_BIN (set by run-all.sh, else built into the suite temp dir), so
# the cases below also prove the wiring (--prog, "$@", the exit codes, the ledger beside the script). The mutants
# that edited the script body moved to Go tests; the list is at the head of the teeth block.
#
# HERMETIC SANDBOX. Each case runs the SUT under a FULLY CONTROLLED PATH that
# contains ONLY "$box/bin" — never the host PATH. That box holds (a) argv-logging
# stubs for the external managers a case exercises (dotnet/brew/apt-get/sudo, …),
# and (b) symlinks to the REAL coreutils install-tool.sh actually invokes on the
# covered paths (dirname for HERE=, date for ts()/log(), sed+sort for --list).
# A tool is PRESENT only because its stub is dropped in the box; a tool a case
# wants ABSENT is guaranteed absent because nothing of that name exists in the
# controlled PATH — determinism comes from the box, NOT from what the host does
# or doesn't have installed. GOTCHA baked in: `PATH=x cmd` makes bash resolve
# `cmd` itself via the assigned PATH, so we invoke bash by ABSOLUTE path
# ($BASH_BIN) — otherwise `bash` would not be found in the hermetic PATH and the
# SUT would never run. HOME is redirected to "$box/home" so the
# `$HOME/.dotnet/tools/ilspycmd` presence check stays controlled too. A real
# installer is NEVER executed.
#
# PHANTOM-BUG NOTE (read before "fixing" the ilspycmd guard; it was line 106 of the script, now ported verbatim as
# internal/install/tool/pkg.go ilspycmd and pinned by the replay scenarios ilspycmd-on-path and
# ilspycmd-in-dotnet-tools). An earlier review believed
# the ilspycmd recipe reinstalled a present tool, reading the guard
#     have ilspycmd || have "$HOME/.dotnet/tools/ilspycmd" && { log …already; exit 0; }
# as  have X || ( have Y && { … } )  — i.e. assuming && binds tighter than ||.
# In bash, && and || have EQUAL precedence and are LEFT-associative, so it
# actually parses  ( have X || have Y ) && { log …already; exit 0; } , which is
# exactly the intended idempotent guard: if EITHER check is present, log
# `already` and exit 0; only when BOTH are absent does it fall through to
# `dotnet tool install`. The line is CORRECT and is left UNCHANGED. Case 1
# proves it stays idempotent; the teeth mutation reconstructs the buggy grouped
# form the review imagined and proves that form WOULD reinstall — so the
# idempotency assertion genuinely depends on the real (A||B)&&C grouping.
#
# Out of scope for this suite (deliberately not covered): blutter and pycdc (git-clone + cmake/venv heavy builds),
# apktool, uncompyle6 and the *) generic fallthrough. The Go differential (internal/install/tool, scenario_*_test.go)
# covers all of them against the frozen script, with stubs for every package manager and downloader.
#
# Usage: install-tool.test.sh                (run the suite)
#        install-tool.test.sh --prove-teeth  (run suite + the mutation teeth proof)
# Exit: 0 = every assertion held · 1 = a regression · 2 = harness error (SUT or a
#       required tool missing).

set -uo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
SUT="$HERE/../install-tool.sh"
[ -f "$SUT" ] || { echo "FATAL: script under test not found: $SUT" >&2; exit 2; }
LIB_EXEC="$HERE/../lib/rsdd-exec.sh"
[ -f "$LIB_EXEC" ] || { echo "FATAL: lib/rsdd-exec.sh not found: $LIB_EXEC" >&2; exit 2; }

# --- resolve the real binaries ONCE, in the UNRESTRICTED env, before we restrict.
#     bash by absolute path (so the hermetic PATH can't hide it); coreutils that the
#     covered dispatch paths actually invoke.  type -P skips functions/aliases.
BASH_BIN="$(type -P bash)"; [ -n "$BASH_BIN" ] || { echo "FATAL: bash not found on PATH" >&2; exit 2; }
CORE_UTILS=(dirname date grep sed sort mktemp mkdir mv rm cp)   # dirname:HERE=  date:ts()/log()  sed,sort:--list  mktemp/mkdir/mv/rm/cp:java recipes; cp:stub_download materialise
CORE_PATHS=()
for u in "${CORE_UTILS[@]}"; do
  p="$(type -P "$u")"; [ -n "$p" ] || { echo "FATAL: required coreutil '$u' not on PATH" >&2; exit 2; }
  CORE_PATHS+=("$p")
done

ROOT="$(mktemp -d)"; trap 'rm -rf "$ROOT"' EXIT
pass=0; fail=0

# $RSDD_BIN wins; otherwise one binary is built into the suite temp dir (never into the tree). A suite that cannot get
# rsdd says so with a typed SKIP, or FAILS under RSDD_REQUIRE_GO=1 (the shard job sets it).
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
  RSDD_BIN="$ROOT/rsdd"
  ( cd "$HERE/../../rsdd" && CGO_ENABLED=0 GOTOOLCHAIN=local GOFLAGS='' GOWORK=off go build -o "$RSDD_BIN" ./cmd/rsdd ) >"$ROOT/build.log" 2>&1 \
    || { echo "FATAL: cannot build rsdd" >&2; tail -n 20 "$ROOT/build.log" >&2; exit 2; }
fi
export RSDD_BIN

# Shared fixture for java recipe download stubs — a small placeholder file.
# sha256sum is always STUBBED per-case, so the actual content is irrelevant.
FIXTURE_JAR="$ROOT/fixture.jar"
printf 'RSDD_TEST_FIXTURE_JAR\n' > "$FIXTURE_JAR"
ok() { printf '  PASS  %-46s %s\n' "$1" "${2:-}"; pass=$((pass+1)); }
no() { printf '  FAIL  %-46s %s\n' "$1" "${2:-}"; fail=$((fail+1)); }

# --- sandbox + stub helpers ------------------------------------------------
# mkbox <name> : fresh isolated case dir. bin/ gets the real-coreutil symlinks so
#   the shim can start hermetically; home/ is the redirected HOME; a copy of the SUT (the shim) and of
#   lib/rsdd-exec.sh lives inside so INSTALLED-TOOLS.md is written into tmp. Echoes dir.
mkbox() {
  local box="$ROOT/$1" i
  mkdir -p "$box/bin" "$box/home" "$box/lib"
  cp "$SUT" "$box/install-tool.sh"
  cp "$LIB_EXEC" "$box/lib/rsdd-exec.sh"   # the shim sources it beside itself; RSDD_BIN (exported above) is the binary
  : > "$box/calls.log"
  for i in "${!CORE_UTILS[@]}"; do ln -s "${CORE_PATHS[$i]}" "$box/bin/${CORE_UTILS[$i]}"; done
  printf '%s' "$box"
}

# stub <box> <name> <exit> : PATH-front executable named <name> that appends its
#   argv to the box CALLS log and exits <exit>. Doubles as a presence stub for
#   `have <name>` (which uses `command -v`, so the stub records nothing unless a
#   recipe actually executes it).
stub() {
  local box="$1" name="$2" code="$3"
  {
    # Absolute-bash shebang: the hermetic PATH has no `env`, so `#!/usr/bin/env bash`
    # would fail to exec the stub (and silently look like an install failure).
    printf '#!%s\n' "$BASH_BIN"
    printf 'echo "%s $*" >> "%s/calls.log"\n' "$name" "$box"
    printf 'exit %s\n' "$code"
  } > "$box/bin/$name"
  chmod +x "$box/bin/$name"
}

# stub_download <box> <name> <exit> [fixture]: like stub(), but if <fixture> is given
#   the stub also copies <fixture> to the path found after -o or -O in its argv.
#   This lets curl/wget fakes materialise a downloaded file without hitting the network.
#   When fixture is omitted no file is written — use that to simulate a failed download.
stub_download() {
  local box="$1" name="$2" code="$3" fixture="${4:-}"
  {
    printf '#!%s\n' "$BASH_BIN"
    printf 'echo "%s $*" >> "%s/calls.log"\n' "$name" "$box"
    if [ -n "$fixture" ]; then
      printf 'fixture=%s\n' "$(printf '%q' "$fixture")"
      printf 'prev=""\n'
      printf 'for arg; do\n'
      printf '  if [ "$prev" = "-o" ] || [ "$prev" = "-O" ]; then cp "$fixture" "$arg"; break; fi\n'
      printf '  prev="$arg"\n'
      printf 'done\n'
    fi
    printf 'exit %s\n' "$code"
  } > "$box/bin/$name"
  chmod +x "$box/bin/$name"
}

# stub_checksummer <box> <exit>: sha256sum stub that drains stdin before exiting.
# sha256sum is invoked as  echo "PIN  FILE" | sha256sum -c --status -
# Without draining, the stub may exit before echo writes, giving echo SIGPIPE (exit 141).
# With set -o pipefail in install-tool.sh the pipeline exits 141, making the idempotency
# check appear to fail even when the file is present (§7 false-negative).  Draining stdin
# ensures the write side completes cleanly before the reader exits.  — fix #941
stub_checksummer() {
  local box="$1" code="$2"
  {
    printf '#!%s\n' "$BASH_BIN"
    printf 'echo "sha256sum $*" >> "%s/calls.log"\n' "$box"
    # Drain ONLY when the real sha256sum would read stdin (no file operand, or '-'); a file-operand
    # call with an inherited, never-closed stdin would otherwise block forever.
    printf '_rd=1; for _a in "$@"; do case "$_a" in -) _rd=1; break ;; -*) ;; *) _rd=0 ;; esac; done\n'
    printf '[ "$_rd" = 1 ] && while IFS= read -r _sha_drain_l; do :; done\n'  # prevent SIGPIPE — #941
    printf 'exit %s\n' "$code"
  } > "$box/bin/sha256sum"
  chmod +x "$box/bin/sha256sum"
}

# run <box> <args...> : invoke the SUT copy with a HERMETIC PATH ("$box/bin" ONLY)
#   and HOME redirected into the box. bash is called by ABSOLUTE path so the empty
#   host PATH cannot hide the interpreter. Captures combined output in OUT, exit in RC.
run() {
  local box="$1"; shift
  # RESEARCH_SDD_TOOL_HOME is explicitly forced to the sandbox path so any exported
  # value in the caller's environment cannot escape the hermetic box (defect 3 guard).
  OUT="$(PATH="$box/bin" HOME="$box/home" RESEARCH_SDD_TOOL_HOME="$box/home/.local/share/research-sdd-tools" "$BASH_BIN" "$box/install-tool.sh" "$@" 2>&1)"; RC=$?
}

calls()     { cat "$1/calls.log" 2>/dev/null; }
logstatus() { grep -o 'already\|installed\|failed\|needs-approval\|incompatible' "$1/INSTALLED-TOOLS.md" 2>/dev/null | tail -1; }

# assert_present <box> <label> <want_exit> <want_status> : a "was-already-present"
#   outcome — expected exit, NO installer invoked (CALLS has no `install`), status recorded.
assert_present() {
  local box="$1" label="$2" wexit="$3" wstatus="$4"
  if [ "$RC" = "$wexit" ] && ! grep -q 'install' "$box/calls.log" && [ "$(logstatus "$box")" = "$wstatus" ]; then
    ok "$label" "(exit $RC · no install · $wstatus)"
  else
    no "$label" "exit=$RC(want $wexit) calls=[$(calls "$box")] status=$(logstatus "$box")(want $wstatus)"
  fi
}

# assert_installed <box> <label> <want_exit> <want_status> <needle> : an install was
#   attempted — CALLS contains <needle>, with the expected exit and status.
assert_installed() {
  local box="$1" label="$2" wexit="$3" wstatus="$4" needle="$5"
  if [ "$RC" = "$wexit" ] && grep -q "$needle" "$box/calls.log" && [ "$(logstatus "$box")" = "$wstatus" ]; then
    ok "$label" "(exit $RC · $needle · $wstatus)"
  else
    no "$label" "exit=$RC(want $wexit) calls=[$(calls "$box")] status=$(logstatus "$box")(want $wstatus)"
  fi
}

# assert_exit <label> <want_exit> : bare exit-code assertion (invalid-input / --check).
assert_exit() {
  local label="$1" wexit="$2"
  if [ "$RC" = "$wexit" ]; then ok "$label" "(exit $RC)"; else no "$label" "exit=$RC(want $wexit)"; fi
}

echo "== install-tool.test.sh (SUT: $(basename "$SUT")) =="

# ---------------------------------------------------------------------------
# 1 — IDEMPOTENCY (flagship). ilspycmd already on PATH → have ilspycmd TRUE →
#     the (A||B)&&C guard logs `already` and exits 0; `dotnet tool install` is
#     NEVER run. This is the exact case the phantom review thought reinstalled.
box="$(mkbox c1-ilspycmd-present)"
stub "$box" ilspycmd 0
stub "$box" dotnet 0
run "$box" ilspycmd
assert_present "$box" "1 idempotency: ilspycmd on PATH" 0 already

# 2 — IDEMPOTENCY via the SECOND check. ilspycmd NOT on PATH, but
#     $HOME/.dotnet/tools/ilspycmd exists → have Y TRUE → still `already`, no install.
#     dotnet is stubbed so a regression that fell through would RECORD a reinstall.
box="$(mkbox c2-ilspycmd-dotnet-tools)"
mkdir -p "$box/home/.dotnet/tools"
printf '#!%s\nexit 0\n' "$BASH_BIN" > "$box/home/.dotnet/tools/ilspycmd"   # only `have`-probed, never exec'd
chmod +x "$box/home/.dotnet/tools/ilspycmd"
stub "$box" dotnet 0
run "$box" ilspycmd
assert_present "$box" "2 idempotency: \$HOME/.dotnet/tools path" 0 already

# 3 — INSTALL success. ilspycmd absent everywhere (hermetic PATH guarantees it),
#     `dotnet` stub exits 0 → both guard checks FALSE → `dotnet tool install` runs, `installed`.
box="$(mkbox c3-install-ok)"
stub "$box" dotnet 0
run "$box" ilspycmd
assert_installed "$box" "3 install: dotnet ok → installed" 0 installed "tool install"

# 4 — INSTALL failure. Same, but `dotnet` stub exits non-zero → exit 4, `failed`.
box="$(mkbox c4-install-fail)"
stub "$box" dotnet 1
run "$box" ilspycmd
assert_installed "$box" "4 install: dotnet fails → exit 4" 4 failed "tool install"

# 5 — brew_install SUCCESS path (install-tool.sh:50). brew present, yara ABSENT,
#     `brew` stub exits 0 for install → `brew install yara` runs, exit 0, `installed`.
#     This is the common real-world outcome that cases 8/9 do not exercise.
box="$(mkbox c5-brew-install-ok)"
stub "$box" brew 0
run "$box" yara
assert_installed "$box" "5 brew_install: yara absent → installed" 0 installed "brew install yara"

# 6 — --check probe. present cmd → 0 ; absent cmd → 1 (no install path at all).
box="$(mkbox c6-check)"
stub "$box" some_present_cmd 0
run "$box" --check some_present_cmd
assert_exit "6a --check <present> → 0" 0
run "$box" --check zzz_absent_tool_9f3k
assert_exit "6b --check <absent> → 1" 1

# 7 — --list. exit 0 and the known recipe names are present (ilspycmd + yara).
box="$(mkbox c7-list)"
run "$box" --list
if [ "$RC" = 0 ] && grep -qx 'ilspycmd' <<<"$OUT" && grep -qx 'yara' <<<"$OUT" && grep -qx 'frida' <<<"$OUT"; then
  ok "7 --list → 0, names ilspycmd + yara + frida" "(exit $RC)"
else
  no "7 --list → 0, names ilspycmd + yara + frida" "exit=$RC out=[$OUT]"
fi

# 7c/7d (the --list extraction rule pinned on a synthetic tail, and "no GNU-only grep -P") are gone: --list is the
#      compiled-in catalog, not a sed over the script's own source, and the shim has no grep. Their replacements are
#      Go tests: TestCatalogIsTheScriptsRecipeArms, TestListIsSortedUniqueAndIncludesTheOptionArms and the recorded
#      `list` scenarios of internal/install/tool.

# 7b — every tool with a wrapper/evidence contract in this toolbelt has a --list recipe.
#      These were installed by hand once and left with no recipe, so a fresh machine
#      could detect them MISSING but had no way to self-install. --list is the catalog a
#      contextless session reads; a recipe absent here is invisible to that session.
#      NB: the --list regex only captures single-name `recipe)` labels, so an alias form
#      (`kaitai|ksc)`) silently drops from the catalog — these must stay canonical-single.
box="$(mkbox c7b-newtools)"
run "$box" --list
missing=""
for r in kaitai capa floss unblob krak2 bwrap diec hexedit bvi; do
  grep -qx "$r" <<<"$OUT" || missing="$missing $r"
done
if [ "$RC" = 0 ] && [ -z "$missing" ]; then
  ok "7b --list carries every wrapped tool's recipe" "(9/9)"
else
  no "7b --list carries every wrapped tool's recipe" "exit=$RC missing:$missing"
fi

# 8 — IDEMPOTENCY on a brew recipe. brew present + yara present → brew_install
#     short-circuits on `have yara` → `already`, exit 0, NO `brew install`.
box="$(mkbox c8-yara-present)"
stub "$box" brew 0
stub "$box" yara 0
run "$box" yara
assert_present "$box" "8 idempotency: yara present (brew)" 0 already

# 9 — NEEDS-APPROVAL. jadx with brew install failing → falls to sudo_n apt-get;
#     `sudo -n true` FAILS → sudo_n returns 100 → the recipe records needs-approval
#     and exits 3 (empirically pinned). apt-get is stubbed but never reached.
box="$(mkbox c9-jadx-approval)"
stub "$box" brew 1
stub "$box" sudo 1
stub "$box" apt-get 0
run "$box" jadx
if [ "$RC" = 3 ] && [ "$(logstatus "$box")" = needs-approval ]; then
  ok "9 needs-approval: jadx sudo -n fails → 3" "(exit $RC · needs-approval)"
else
  no "9 needs-approval: jadx sudo -n fails → 3" "exit=$RC status=$(logstatus "$box")"
fi

# 10 — INVALID INPUT. Exit codes empirically pinned against the real script.
#      (a) no args → falls past the option case, hits RECIPE="${1:?…}" → exit 1.
#      (b) --check with no cmd → have "${1:?cmd}" with $1 unset → exit 1.
box="$(mkbox c10-invalid)"
run "$box"
assert_exit "10a no args → 1 (\${1:?})" 1
run "$box" --check
assert_exit "10b --check no cmd → 1 (\${1:?})" 1

# 11 — frida recipe INSTALL success (analogous to yara/case 5). frida + frida-trace
#      absent (hermetic PATH guarantees it), `pipx` stub present and `pipx install
#      frida-tools` exits 0 → recipe records `installed`, exit 0. python3/pip is
#      never reached because `have pipx` short-circuits the pipx-bootstrap.
box="$(mkbox c11-frida-install-ok)"
stub "$box" pipx 0
run "$box" frida
assert_installed "$box" "11 frida: pipx install → installed" 0 installed "install frida-tools"

# 12 — frida recipe INSTALL failure. `pipx` present but `pipx install` exits non-zero →
#      the if-guard's else runs → `failed`, exit 4.
box="$(mkbox c12-frida-install-fail)"
stub "$box" pipx 1
run "$box" frida
assert_installed "$box" "12 frida: pipx install fails → exit 4" 4 failed "install frida-tools"

# 13 — frida recipe IDEMPOTENCY. Both CLIs present → the `have frida && have frida-trace`
#      guard logs `already` and exits 0; `pipx` is stubbed but NEVER invoked (no install).
box="$(mkbox c13-frida-present)"
stub "$box" frida 0
stub "$box" frida-trace 0
stub "$box" pipx 0
run "$box" frida
assert_present "$box" "13 frida idempotency: both CLIs present" 0 already

# 14 — --help → exit 0, usage printed, NO ledger write.
#      The SUT currently has no --help handler; the flag falls through as a
#      recipe name, reaches the *) branch, and brew install --help exits 0,
#      writing a bogus "installed" row. These cases are RED until the guard lands.
box="$(mkbox c14-help)"
stub "$box" brew 0   # sentinel: if the flag leaks to *), brew exits 0 and log() fires
run "$box" --help
_no_ledger=$([ ! -f "$box/INSTALLED-TOOLS.md" ] && echo yes || echo no)
_has_usage=$(<<<"$OUT" grep -qi 'install-tool' && echo yes || echo no)
if [ "$RC" = 0 ] && [ "$_no_ledger" = yes ] && [ "$_has_usage" = yes ]; then
  ok "14 --help → exit 0, usage, no ledger" "(exit $RC)"
else
  no "14 --help → exit 0, usage, no ledger" "exit=$RC no_ledger=$_no_ledger has_usage=$_has_usage"
fi

# 15 — -h → exit 0, usage printed, NO ledger write (same guard, short alias).
box="$(mkbox c15-h)"
stub "$box" brew 0
run "$box" -h
_no_ledger=$([ ! -f "$box/INSTALLED-TOOLS.md" ] && echo yes || echo no)
_has_usage=$(<<<"$OUT" grep -qi 'install-tool' && echo yes || echo no)
if [ "$RC" = 0 ] && [ "$_no_ledger" = yes ] && [ "$_has_usage" = yes ]; then
  ok "15 -h → exit 0, usage, no ledger" "(exit $RC)"
else
  no "15 -h → exit 0, usage, no ledger" "exit=$RC no_ledger=$_no_ledger has_usage=$_has_usage"
fi

# 16 — unknown leading-dash flag → exit 2, NO ledger write.
#      brew stubbed exit 0: reaching *) would let brew install --foo succeed and
#      write a bogus "installed" row — that is the regression this case guards.
box="$(mkbox c16-unknown-flag)"
stub "$box" brew 0
run "$box" --foo
_no_ledger=$([ ! -f "$box/INSTALLED-TOOLS.md" ] && echo yes || echo no)
if [ "$RC" = 2 ] && [ "$_no_ledger" = yes ]; then
  ok "16 unknown flag → exit 2, no ledger" "(exit $RC)"
else
  no "16 unknown flag → exit 2, no ledger" "exit=$RC no_ledger=$_no_ledger out=[$OUT]"
fi

# ---------------------------------------------------------------------------
# Java download recipes (vineflower, cfr, procyon) — cases 17-25.
#
# HARNESS EXTENSION: stub_download (defined above) creates a curl/wget stub that
# writes a fixture file to the -o/-O destination so the recipe's filesystem ops run
# for real without hitting the network. sha256sum is STUBBED per-case (exit 0 =
# hash matches; exit 1 = mismatch). mktemp/mkdir/mv/rm are real coreutils (CORE_UTILS).

# 17 — vineflower: fresh install → curl downloads, sha256 ok → installed, DEST created.
box="$(mkbox c17-vf-fresh)"
stub_download "$box" curl 0 "$FIXTURE_JAR"
stub "$box" wget 1
stub_checksummer "$box" 0
DEST_VF="$box/home/.local/share/research-sdd-tools/java/vineflower.jar"
run "$box" vineflower
if [ "$RC" = 0 ] && grep -q "curl" "$box/calls.log" && [ "$(logstatus "$box")" = installed ] && [ -f "$DEST_VF" ] && [ -s "$DEST_VF" ] && cmp -s "$DEST_VF" "$FIXTURE_JAR"; then
  ok "17 vineflower: fresh install → downloaded, installed" "(exit $RC · curl · installed · DEST non-empty · matches fixture)"
else
  no "17 vineflower: fresh install" "exit=$RC curl=$(grep -c curl "$box/calls.log" 2>/dev/null || echo 0) status=$(logstatus "$box") dest=$([ -f "$DEST_VF" ] && echo yes || echo no) nonempty=$([ -s "$DEST_VF" ] && echo yes || echo no) match=$(cmp -s "$DEST_VF" "$FIXTURE_JAR" && echo yes || echo no)"
fi

# 18 — vineflower: sha256 mismatch → abort, no DEST, exit non-zero.
box="$(mkbox c18-vf-mismatch)"
stub_download "$box" curl 0 "$FIXTURE_JAR"
stub "$box" wget 1
stub_checksummer "$box" 1   # always fails = mismatch
DEST_VF="$box/home/.local/share/research-sdd-tools/java/vineflower.jar"
run "$box" vineflower
if [ "$RC" -ne 0 ] && [ ! -f "$DEST_VF" ]; then
  ok "18 vineflower: sha256 mismatch → exit non-zero, no DEST" "(exit $RC)"
else
  no "18 vineflower: sha256 mismatch" "exit=$RC dest=$([ -f "$DEST_VF" ] && echo yes || echo no)"
fi

# 19 — vineflower: idempotency → DEST present, hash ok → already, no download.
box="$(mkbox c19-vf-idem)"
stub_checksummer "$box" 0
stub_download "$box" curl 0 "$FIXTURE_JAR"
stub "$box" wget 1
DEST_VF="$box/home/.local/share/research-sdd-tools/java/vineflower.jar"
mkdir -p "$(dirname "$DEST_VF")"; cp "$FIXTURE_JAR" "$DEST_VF"
run "$box" vineflower
if [ "$RC" = 0 ] && ! grep -q "curl" "$box/calls.log" && [ "$(logstatus "$box")" = already ]; then
  ok "19 vineflower: idempotency → already, no download" "(exit $RC · no curl · already)"
else
  no "19 vineflower: idempotency" "exit=$RC curl=$(grep -c curl "$box/calls.log" 2>/dev/null || echo 0) status=$(logstatus "$box")"
fi

# 20 — vineflower: download failure → curl + wget both fail → exit non-zero, no DEST.
box="$(mkbox c20-vf-dl-fail)"
stub "$box" curl 1
stub "$box" wget 1
stub_checksummer "$box" 0
DEST_VF="$box/home/.local/share/research-sdd-tools/java/vineflower.jar"
run "$box" vineflower
if [ "$RC" -ne 0 ] && [ ! -f "$DEST_VF" ]; then
  ok "20 vineflower: download fail → exit non-zero, no DEST" "(exit $RC)"
else
  no "20 vineflower: download fail" "exit=$RC dest=$([ -f "$DEST_VF" ] && echo yes || echo no)"
fi

# 21 — cfr: fresh install.
box="$(mkbox c21-cfr-fresh)"
stub_download "$box" curl 0 "$FIXTURE_JAR"
stub "$box" wget 1
stub_checksummer "$box" 0
DEST_CFR="$box/home/.local/share/research-sdd-tools/java/cfr.jar"
run "$box" cfr
if [ "$RC" = 0 ] && grep -q "curl" "$box/calls.log" && [ "$(logstatus "$box")" = installed ] && [ -f "$DEST_CFR" ] && [ -s "$DEST_CFR" ] && cmp -s "$DEST_CFR" "$FIXTURE_JAR"; then
  ok "21 cfr: fresh install → installed" "(exit $RC · curl · installed · DEST non-empty · matches fixture)"
else
  no "21 cfr: fresh install" "exit=$RC curl=$(grep -c curl "$box/calls.log" 2>/dev/null || echo 0) status=$(logstatus "$box") dest=$([ -f "$DEST_CFR" ] && echo yes || echo no) nonempty=$([ -s "$DEST_CFR" ] && echo yes || echo no) match=$(cmp -s "$DEST_CFR" "$FIXTURE_JAR" && echo yes || echo no)"
fi

# 22 — cfr: idempotency.
box="$(mkbox c22-cfr-idem)"
stub_checksummer "$box" 0
stub_download "$box" curl 0 "$FIXTURE_JAR"
stub "$box" wget 1
DEST_CFR="$box/home/.local/share/research-sdd-tools/java/cfr.jar"
mkdir -p "$(dirname "$DEST_CFR")"; cp "$FIXTURE_JAR" "$DEST_CFR"
run "$box" cfr
if [ "$RC" = 0 ] && ! grep -q "curl" "$box/calls.log" && [ "$(logstatus "$box")" = already ]; then
  ok "22 cfr: idempotency → already, no download" "(exit $RC · no curl · already)"
else
  no "22 cfr: idempotency" "exit=$RC curl=$(grep -c curl "$box/calls.log" 2>/dev/null || echo 0) status=$(logstatus "$box")"
fi

# 23 — procyon: fresh install.
box="$(mkbox c23-procyon-fresh)"
stub_download "$box" curl 0 "$FIXTURE_JAR"
stub "$box" wget 1
stub_checksummer "$box" 0
DEST_PROCYON="$box/home/.local/share/research-sdd-tools/java/procyon.jar"
run "$box" procyon
if [ "$RC" = 0 ] && grep -q "curl" "$box/calls.log" && [ "$(logstatus "$box")" = installed ] && [ -f "$DEST_PROCYON" ] && [ -s "$DEST_PROCYON" ] && cmp -s "$DEST_PROCYON" "$FIXTURE_JAR"; then
  ok "23 procyon: fresh install → installed" "(exit $RC · curl · installed · DEST non-empty · matches fixture)"
else
  no "23 procyon: fresh install" "exit=$RC curl=$(grep -c curl "$box/calls.log" 2>/dev/null || echo 0) status=$(logstatus "$box") dest=$([ -f "$DEST_PROCYON" ] && echo yes || echo no) nonempty=$([ -s "$DEST_PROCYON" ] && echo yes || echo no) match=$(cmp -s "$DEST_PROCYON" "$FIXTURE_JAR" && echo yes || echo no)"
fi

# 24 — procyon: idempotency.
box="$(mkbox c24-procyon-idem)"
stub_checksummer "$box" 0
stub_download "$box" curl 0 "$FIXTURE_JAR"
stub "$box" wget 1
DEST_PROCYON="$box/home/.local/share/research-sdd-tools/java/procyon.jar"
mkdir -p "$(dirname "$DEST_PROCYON")"; cp "$FIXTURE_JAR" "$DEST_PROCYON"
run "$box" procyon
if [ "$RC" = 0 ] && ! grep -q "curl" "$box/calls.log" && [ "$(logstatus "$box")" = already ]; then
  ok "24 procyon: idempotency → already, no download" "(exit $RC · no curl · already)"
else
  no "24 procyon: idempotency" "exit=$RC curl=$(grep -c curl "$box/calls.log" 2>/dev/null || echo 0) status=$(logstatus "$box")"
fi

# 25 — --list includes vineflower, cfr, procyon.
box="$(mkbox c25-list-java)"
run "$box" --list
if [ "$RC" = 0 ] && grep -qx 'vineflower' <<<"$OUT" && grep -qx 'cfr' <<<"$OUT" && grep -qx 'procyon' <<<"$OUT"; then
  ok "25 --list → includes vineflower, cfr, procyon" "(exit $RC)"
else
  no "25 --list → includes vineflower, cfr, procyon" "exit=$RC out=[$OUT]"
fi

# ---------------------------------------------------------------------------
# Shim contract (cases 26-28) — what only the shell entry point can break.

# 26 — a box without lib/rsdd-exec.sh: the typed degraded line and exit 2, never a silent pass.
box="$(mkbox c26-no-lib)"
mv "$box/lib" "$box/lib-gone"
stub "$box" brew 0
run "$box" yara
if [ "$RC" = 2 ] && grep -q 'degraded: rsdd-unavailable' <<<"$OUT" && [ ! -f "$box/INSTALLED-TOOLS.md" ] && ! grep -q 'install' "$box/calls.log"; then
  ok "26 shim without lib/rsdd-exec.sh → degraded, exit 2, nothing installed" "(exit $RC)"
else
  no "26 shim without lib/rsdd-exec.sh" "exit=$RC out=[$OUT] calls=[$(calls "$box")]"
fi

# 27 — exit 3 is needs-approval, NOT the rsdd degraded exit: callers (install.sh maps 3 to "needs") must not see a
#      DEGRADED line next to it.
box="$(mkbox c27-exit3-plain)"
stub "$box" brew 1
stub "$box" sudo 1
run "$box" jadx
if [ "$RC" = 3 ] && ! grep -q 'DEGRADED' <<<"$OUT" && [ "$(logstatus "$box")" = needs-approval ]; then
  ok "27 needs-approval is a plain exit 3 (no DEGRADED line)" "(exit $RC)"
else
  no "27 needs-approval is a plain exit 3" "exit=$RC out=[$OUT] status=$(logstatus "$box")"
fi

# 28 — the shim hands Go its own path: messages name it as $0 did, and the ledger sits beside the script copy.
box="$(mkbox c28-prog)"
run "$box" --log mytool "by hand" tgt installed
if [ "$RC" = 0 ] && [ "$(logstatus "$box")" = installed ] && grep -q '| mytool | `by hand` | installed |' "$box/INSTALLED-TOOLS.md"; then
  ok "28 --log writes INSTALLED-TOOLS.md beside the script" "(exit $RC)"
else
  no "28 --log writes INSTALLED-TOOLS.md beside the script" "exit=$RC out=[$OUT] ledger=$([ -f "$box/INSTALLED-TOOLS.md" ] && echo yes || echo no)"
fi
run "$box" --log mytool
if [ "$RC" = 1 ] && grep -q "$box/install-tool.sh: line 54: 2: how" <<<"$OUT"; then
  ok "28b a parameter error names the script as started (\$0), with the frozen line number" "(exit $RC)"
else
  no "28b a parameter error names the script as started" "exit=$RC out=[$OUT]"
fi

# ---------------------------------------------------------------------------
# TEETH (negative control). The script body is gone, so the eight mutants that edited it moved to Go tests
# (internal/install/tool, each pinned by the recorded replay of the frozen script and mutation-checked by hand):
#   grouped ilspycmd guard (case 1)      -> replay ilspycmd-on-path, ilspycmd-in-dotnet-tools
#   removed -*) flag guard (14-16)       -> replay flag-* scenarios + golden unknown-flag
#   skipped sha256 gate (18)             -> replay <jar>-sha-mismatch (no DEST, ledger failed)
#   --list indent narrowed (7/7b)        -> replay list, TestCatalogIsTheScriptsRecipeArms
#   curl without -o (17)                 -> replay <jar>-fresh (argv [-o], DEST holds the download)
#   move before verify (18)              -> replay <jar>-sha-mismatch (files: no DEST)
#   alias-form kaitai|ksc (7b)           -> TestCatalogIsTheScriptsRecipeArms
#   procyon idempotency bypass (24)      -> replay procyon-already-pinned (no curl)
# What a shim can still lose is its wiring: the two mutants below edit the shim, and the black-box cases must notice.
if [ "${1:-}" = "--prove-teeth" ]; then
  # Mutants are copies of the SUT built through lib/mutant.sh (refuses empty / byte-identical /
  # not-valid-bash / live-tree / symlink OUT). $ROOT is a mktemp dir, so every box is under TMPDIR.
  # shellcheck source=lib/mutant.sh
  . "$HERE/lib/mutant.sh"
  mutant_bootstrap mutant_built || exit 2
  # _it_mutant LABEL BOX OLD NEW -- write the SUT into BOX/install-tool.sh with the (unique) OLD replaced
  # by NEW (NEW may be empty = deletion). rc 1 = anchor absent or the helper refused the mutant; the
  # failure is already counted ONCE here, so the caller must skip its tooth (no second count).
  _it_mutant() {
    local label="$1" box="$2" old="$3" new="$4" c
    c="$(cat "$SUT")"
    if [[ "$c" != *"$old"* ]]; then
      no "teeth: build $label mutant" "anchor not found — SUT drifted?"; return 1
    fi
    # First-match replacement is only exact when the anchor is unique: a second copy would stay unmutated
    # while the mutant still differs from the original. Refuse an ambiguous anchor loudly.
    local rest="${c#*"$old"}"
    if [[ "$rest" == *"$old"* ]]; then
      no "teeth: build $label mutant" "anchor occurs more than once — first-match mutant would be partial"; return 1
    fi
    printf '%s\n' "${c/"$old"/"$new"}" > "$box/install-tool.sh"
    local why
    if ! why="$(mutant_built "teeth: build $label mutant" "$SUT" "$box/install-tool.sh" 2>&1)"; then
      no "teeth: build $label mutant" "refused by lib/mutant.sh: ${why##*$'\n'}"; return 1
    fi
  }
  echo "-- teeth: shim without --prog; the ledger must stop landing beside the script (cases 3, 5, 28 bite) --"
  box="$(mkbox teeth-shim-no-prog)"
  if _it_mutant no-prog "$box" 'rsdd_exec install tool --prog "$0" "$@"' 'rsdd_exec install tool "$@"'; then
    stub "$box" dotnet 0
    run "$box" ilspycmd
    if [ -z "$(logstatus "$box")" ] && [ ! -f "$box/INSTALLED-TOOLS.md" ]; then
      ok "teeth: shim without --prog writes no ledger beside the script" "(cases 3/5/28 have teeth)"
    else
      no "teeth: shim without --prog still wrote the ledger beside the script — the ledger cases are THEATER" "status=$(logstatus "$box")"
    fi
  fi
  echo "-- teeth: shim that drops its arguments; every recipe case must notice --"
  box="$(mkbox teeth-shim-no-args)"
  if _it_mutant no-args "$box" 'rsdd_exec install tool --prog "$0" "$@"' 'rsdd_exec install tool --prog "$0"'; then
    stub "$box" dotnet 0
    run "$box" ilspycmd
    if [ "$RC" = 1 ] && ! grep -q 'tool install' "$box/calls.log"; then
      ok "teeth: shim without \"\$@\" runs no recipe" "(case 3 has teeth)"
    else
      no "teeth: shim without \"\$@\" still installed — the install cases are THEATER" "exit=$RC calls=[$(calls "$box")]"
    fi
  fi
fi

echo "== $pass passed · $fail failed =="
[ "$fail" -eq 0 ] || exit 1
