#!/usr/bin/env bash
# mutant.test.sh — suite for tests/lib/mutant.sh (kit issue #943, root class "teeth pass for the
# wrong reason"). The helper builds a mutant COPY of a SUT in a temp dir and REFUSES a mutant that
# is absent, empty, byte-identical to the original (the mutation never applied), not valid bash,
# or placed outside the temp root (it would land in the live tree — kit issue #1156).
#
# Usage: mutant.test.sh [--prove-teeth]   Exit: 0 all held · 1 regression · 2 setup · 3 partial run.
# MUTANT_T_SECTION (all | core | state | none; default all) is the teeth children's switch: a helper mutant must
# turn ONE named case red, so its child run executes only the section that case lives in (state = block S, which
# comes first and then ends the run; core = everything else). A run that is not `all` prints PARTIAL and exits 3
# whatever passed, so the variable leaking into a gate can never read as a pass.
set -uo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
LIB="${MUTANT_LIB:-$HERE/lib/mutant.sh}"
[ -f "$LIB" ] || { echo "FATAL: helper not found: $LIB" >&2; exit 2; }
# shellcheck source=lib/mutant.sh
. "$LIB"
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT
# An exported debug flag must not leak into any case (T15 sets it explicitly where it is under test).
unset MUTANT_TOOTH_DEBUG
SECTION="${MUTANT_T_SECTION:-all}"
case "$SECTION" in all | core | state | none) ;; *) echo "FATAL: MUTANT_T_SECTION must be all, core, state or none (got [$SECTION])" >&2; exit 2 ;; esac
if [ "$SECTION" != all ] && [ "${1:-}" = "--prove-teeth" ]; then echo "FATAL: --prove-teeth needs the whole suite (MUTANT_T_SECTION=$SECTION)" >&2; exit 2; fi
pass=0; fail=0
ok(){ printf '  PASS  %s\n' "$1"; pass=$((pass+1)); }
no(){ printf '  FAIL  %s\n' "$1"; fail=$((fail+1)); }
finish(){   # the one summary line; a run that is not the whole suite exits 3 whatever passed
  printf '== %d passed · %d failed ==\n' "$pass" "$fail"
  if [ "$SECTION" != all ]; then echo "PARTIAL: only the '$SECTION' cases ran (MUTANT_T_SECTION is the teeth children's switch)" >&2; exit 3; fi
  [ "$fail" -eq 0 ]; exit
}

# Originals live in $TMP/src and mutants in $TMP: with no git, "the tree ORIG lives in" is its own
# physical dir, and an OUT beside the SUT is exactly what the helper refuses.
mkdir -p "$TMP/src"
ORIG="$TMP/src/orig.sh"
printf '#!/usr/bin/env bash\nif true; then\n  echo hello\nfi\n' > "$ORIG"

# expect_rc <label> <want-rc> <want-stderr-substring> <cmd...> — runs cmd, checks the exact rc and
# that stderr names the specific refusal (a bare non-zero is not enough: "any failure" is the
# wrong-reason class this helper exists to stop).
expect_rc(){
  local label="$1" want="$2" needle="$3"; shift 3
  local err rc
  err="$("$@" 2>&1 >/dev/null)"; rc=$?
  if [ "$rc" -eq "$want" ] && [[ "$err" == *"$needle"* ]]; then ok "$label"
  else no "$label (rc=$rc want=$want; stderr=[$err])"; fi
}

# S — state: nothing the helper keeps between two calls may decide a verdict (kit issue #2938). The numbered
# cases below run the helper mostly inside $(...), a new process per call; a real suite builds hundreds of mutants in ONE shell.
# Every call below runs in this shell (insh), and each verdict must follow the CURRENT arguments, working
# directory, environment and filesystem, whatever an earlier call saw.
# insh <label> <want-rc> <exact-stderr> <cmd...> — no $(...) around cmd; stdout must be empty.
insh(){
  local _il="$1" _iw="$2" _ie="$3" _ir _ig; shift 3
  "$@" >"$TMP/insh.out" 2>"$TMP/insh.err"; _ir=$?
  _ig="$(<"$TMP/insh.err")"
  if [ "$_ir" -eq "$_iw" ] && [ "$_ig" = "$_ie" ] && [ ! -s "$TMP/insh.out" ]; then ok "$_il"
  else no "$_il (rc=$_ir want=$_iw; stderr=[$_ig] want=[$_ie]; stdout=[$(cat "$TMP/insh.out")])"; fi
}
m_live(){ printf "mutant: REFUSED — OUT '%s' is in the live tree (%s) — a mutant must be built in a temp copy, never beside the SUT" "$1" "$2"; }
m_root(){ printf "mutant: REFUSED — OUT '%s' is not under the temp root '%s'" "$1" "$2"; }
if [ "$SECTION" = core ] || [ "$SECTION" = none ]; then :   # ── state cases: not this run's section ──
elif command -v git >/dev/null 2>&1; then
  SUITE_CWD="$PWD"; SED='s/hello/x/'
  mkdir -p "$TMP/nogit-bin"; printf '#!/bin/sh\nexit 127\n' > "$TMP/nogit-bin/git"; chmod +x "$TMP/nogit-bin/git"   # 8b builds the same
  ST="$(cd "$TMP" && pwd -P)/state"; RA="$ST/repo a"; RB="$ST/repo-b"   # physical: the messages print physical roots
  mkdir -p "$RA/sub" "$RB" "$ST/out dir" "$ST/real-out" "$ST/late/src" "$ST/late/other" "$ST/anc/sub"
  git init -q "$RA" 2>/dev/null; git init -q "$RB" 2>/dev/null
  for d in "$RA" "$RA/sub" "$RB" "$ST/late/src"; do printf '#!/usr/bin/env bash\necho hello\n' > "$d/sut.sh"; done
  # Sa — two live trees, originals in A B B A (a space in a path): each OUT is judged against the tree ITS
  #       original lives in, never against the tree of an earlier call.
  insh "state: trees, original in A, OUT in A is refused" 8 "$(m_live "$RA/sub/m.sh" "$RA")" mutant_sed "$RA/sut.sh" "$RA/sub/m.sh" "$SED"
  insh "state: trees, original in B, OUT in A is accepted" 0 "" mutant_sed "$RB/sut.sh" "$RA/sub/m.sh" "$SED"; rm -f "$RA/sub/m.sh"
  insh "state: trees, original in B, OUT in B is refused" 8 "$(m_live "$RB/m.sh" "$RB")" mutant_sed "$RB/sut.sh" "$RB/m.sh" "$SED"
  insh "state: trees, original in A, OUT in B is accepted" 0 "" mutant_sed "$RA/sut.sh" "$RB/m.sh" "$SED"; rm -f "$RB/m.sh"
  #       Two trees with NO repository above them: the live tree is each original's own directory.
  mkdir -p "$ST/plain1" "$ST/plain2"; cp "$RA/sut.sh" "$ST/plain1/sut.sh"; cp "$RA/sut.sh" "$ST/plain2/sut.sh"
  insh "state: plain, OUT beside the original of the first plain tree is refused" 8 "$(m_live "$ST/plain1/m.sh" "$ST/plain1")" mutant_sed "$ST/plain1/sut.sh" "$ST/plain1/m.sh" "$SED"
  insh "state: plain, original in the second plain tree, OUT in the first is accepted" 0 "" mutant_sed "$ST/plain2/sut.sh" "$ST/plain1/m.sh" "$SED"
  # Sb — a suite that changes directory: a relative path means a different place after each cd.
  cd "$ST/out dir" || exit 2
  insh "state: cd, a relative OUT in a temp dir is accepted" 0 "" mutant_sed "$RA/sut.sh" m.sh "$SED"
  cd "$RA/sub" || exit 2
  insh "state: cd, the same relative OUT is refused once the cwd is in the live tree" 8 "$(m_live m.sh "$RA")" mutant_sed "$RA/sut.sh" m.sh "$SED"
  insh "state: cd, a relative original with OUT one level up is refused" 8 "$(m_live ../m.sh "$RA")" mutant_sed sut.sh ../m.sh "$SED"
  cd "$RB" || exit 2
  insh "state: cd, the same relative original now names B's file, so OUT in A is accepted" 0 "" mutant_sed sut.sh "../repo a/sub/m.sh" "$SED"; rm -f "$RA/sub/m.sh"
  insh "state: cd, a relative OUT beside B's original is refused" 8 "$(m_live ./m.sh "$RB")" mutant_sed sut.sh ./m.sh "$SED"
  cd "$ST/out dir" || exit 2
  insh "state: cd, back in the temp dir the relative OUT is accepted again" 0 "" mutant_sed "$RA/sut.sh" m.sh "$SED"
  #       A relative directory is resolved by `cd` on EVERY call, CDPATH included, as it always was: with
  #       CDPATH naming the repository, `cd sub` lands in its sub/, so the same relative OUT is refused.
  mkdir -p sub
  insh "state: cd, a relative OUT directory under the cwd is accepted" 0 "" mutant_sed "$RA/sut.sh" sub/m.sh "$SED"
  CDPATH="$RA" insh "state: cd, the same relative OUT is resolved by cd again once CDPATH is set" 8 "$(m_live sub/m.sh "$RA")" mutant_sed "$RA/sut.sh" sub/m.sh "$SED"
  cd "$SUITE_CWD" || exit 2
  # Sc — a directory symlink retargeted, and a real directory (or its ancestor) replaced by a symlink,
  #       between two calls with the SAME OUT string.
  ln -s "$ST/real-out" "$ST/lnk"
  insh "state: link, OUT through a directory link to a temp dir is accepted" 0 "" mutant_sed "$RA/sut.sh" "$ST/lnk/m.sh" "$SED"
  rm "$ST/lnk"; ln -s "$RA/sub" "$ST/lnk"
  insh "state: link, the same OUT is refused once the link leads into the live tree" 8 "$(m_live "$ST/lnk/m.sh" "$RA")" mutant_sed "$RA/sut.sh" "$ST/lnk/m.sh" "$SED"
  rm "$ST/lnk"; ln -s "$ST/real-out" "$ST/lnk"
  insh "state: link, accepted again once the link leads back to the temp dir" 0 "" mutant_sed "$RA/sut.sh" "$ST/lnk/m.sh" "$SED"
  insh "state: replaced, OUT in a real temp dir is accepted" 0 "" mutant_sed "$RA/sut.sh" "$ST/anc/sub/m.sh" "$SED"
  mv "$ST/anc" "$ST/anc.was"; ln -s "$RA" "$ST/anc"
  insh "state: replaced, refused once an ANCESTOR of OUT is a link into the live tree" 8 "$(m_live "$ST/anc/sub/m.sh" "$RA")" mutant_sed "$RA/sut.sh" "$ST/anc/sub/m.sh" "$SED"
  rm "$ST/anc"; mv "$ST/anc.was" "$ST/anc"; mv "$ST/anc/sub" "$ST/anc/sub.was"; ln -s "$RA/sub" "$ST/anc/sub"
  insh "state: replaced, refused once the directory of OUT itself is a link into the live tree" 8 "$(m_live "$ST/anc/sub/m.sh" "$RA")" mutant_sed "$RA/sut.sh" "$ST/anc/sub/m.sh" "$SED"
  rm "$ST/anc/sub"; mv "$ST/anc/sub.was" "$ST/anc/sub"
  insh "state: replaced, accepted again once the directory is real" 0 "" mutant_sed "$RA/sut.sh" "$ST/anc/sub/m.sh" "$SED"
  if [ ! -e "$RA/sub/m.sh" ]; then ok "state: link, no refused call wrote through a link into the live tree"
  else no "state: link, a mutant was written into the live tree through a link"; fi
  # Sd — the temp root given as a symlink (a symlinked TMPDIR), retargeted, and switched between calls.
  ln -s "$ST/real-out" "$ST/root-link"
  MUTANT_TMPROOT="$ST/root-link" insh "state: root, a symlinked temp root accepts OUT named by its real path" 0 "" mutant_sed "$RA/sut.sh" "$ST/real-out/m.sh" "$SED"
  MUTANT_TMPROOT="$ST/root-link" insh "state: root, a symlinked temp root accepts OUT named through the link" 0 "" mutant_sed "$RA/sut.sh" "$ST/root-link/m.sh" "$SED"
  MUTANT_TMPROOT='' TMPDIR="$ST/root-link" insh "state: root, a symlinked TMPDIR is the temp root when MUTANT_TMPROOT is empty" 0 "" mutant_sed "$RA/sut.sh" "$ST/real-out/m.sh" "$SED"
  MUTANT_TMPROOT='' TMPDIR="$ST/out dir" insh "state: root, another TMPDIR refuses that OUT" 8 "$(m_root "$ST/real-out/m.sh" "$ST/out dir")" mutant_sed "$RA/sut.sh" "$ST/real-out/m.sh" "$SED"
  rm "$ST/root-link"; ln -s "$ST/out dir" "$ST/root-link"
  MUTANT_TMPROOT="$ST/root-link" insh "state: root, the same OUT is refused once the temp-root link is retargeted" 8 "$(m_root "$ST/real-out/m.sh" "$ST/root-link")" mutant_sed "$RA/sut.sh" "$ST/real-out/m.sh" "$SED"
  MUTANT_TMPROOT="$ST/real-out" insh "state: root, accepted again under a temp root that holds it" 0 "" mutant_sed "$RA/sut.sh" "$ST/real-out/m.sh" "$SED"
  # Se — a repository that appears above the original, and disappears, between two calls.
  insh "state: late repo, with no repository OUT beside the original's directory is accepted" 0 "" mutant_sed "$ST/late/src/sut.sh" "$ST/late/other/m.sh" "$SED"
  git init -q "$ST/late" 2>/dev/null
  insh "state: late repo, refused once a repository exists above the original" 8 "$(m_live "$ST/late/other/m.sh" "$ST/late")" mutant_sed "$ST/late/src/sut.sh" "$ST/late/other/m.sh" "$SED"
  rm -rf "$ST/late/.git"
  insh "state: late repo, accepted again once the repository is gone" 0 "" mutant_sed "$ST/late/src/sut.sh" "$ST/late/other/m.sh" "$SED"
  #       The same `.git` name going from no repository to one: an empty directory that is then initialised,
  #       and a file that names nothing and then names a repository. Last, a bare repository appearing in the
  #       original's own directory hides the work tree above it again.
  mkdir "$ST/late/.git"
  insh "state: late repo, an empty .git directory is no repository" 0 "" mutant_sed "$ST/late/src/sut.sh" "$ST/late/other/m.sh" "$SED"
  git init -q "$ST/late" 2>/dev/null
  insh "state: late repo, refused once that .git directory is initialised" 8 "$(m_live "$ST/late/other/m.sh" "$ST/late")" mutant_sed "$ST/late/src/sut.sh" "$ST/late/other/m.sh" "$SED"
  rm -rf "$ST/late/.git"; printf 'gitdir: %s\n' "$ST/no-such-gitdir" > "$ST/late/.git"
  insh "state: late repo, a .git file naming no repository is none" 0 "" mutant_sed "$ST/late/src/sut.sh" "$ST/late/other/m.sh" "$SED"
  printf 'gitdir: %s\n' "$RB/.git" > "$ST/late/.git"
  insh "state: late repo, refused once that .git file names a repository" 8 "$(m_live "$ST/late/other/m.sh" "$ST/late")" mutant_sed "$ST/late/src/sut.sh" "$ST/late/other/m.sh" "$SED"
  git init -q --bare "$ST/late/src" 2>/dev/null
  insh "state: late repo, a bare repository in the original's directory hides the work tree above" 0 "" mutant_sed "$ST/late/src/sut.sh" "$ST/late/other/m.sh" "$SED"
  # Sf — the environment git reads changes between two calls: git stops working (the nogit-bin of 8b first
  #       on PATH), and GIT_CEILING_DIRECTORIES hides the repository. The live tree is then the original's own dir.
  insh "state: env, with git the parent of the original's directory is live tree" 8 "$(m_live "$RA/m.sh" "$RA")" mutant_sed "$RA/sub/sut.sh" "$RA/m.sh" "$SED"
  PATH="$TMP/nogit-bin:$PATH" insh "state: env, a failing git on PATH narrows the live tree to the original's directory" 0 "" mutant_sed "$RA/sub/sut.sh" "$RA/m.sh" "$SED"; rm -f "$RA/m.sh"
  insh "state: env, refused again once git works again" 8 "$(m_live "$RA/m.sh" "$RA")" mutant_sed "$RA/sub/sut.sh" "$RA/m.sh" "$SED"
  GIT_CEILING_DIRECTORIES="$RA" insh "state: env, GIT_CEILING_DIRECTORIES hiding the repository narrows the live tree" 0 "" mutant_sed "$RA/sub/sut.sh" "$RA/m.sh" "$SED"; rm -f "$RA/m.sh"
  insh "state: env, refused again once the ceiling is gone" 8 "$(m_live "$RA/m.sh" "$RA")" mutant_sed "$RA/sub/sut.sh" "$RA/m.sh" "$SED"
  GIT_CEILING_DIRECTORIES="$RA"   # a shell variable git does not see, then exported with the same value
  insh "state: env, an unexported GIT_CEILING_DIRECTORIES changes nothing" 8 "$(m_live "$RA/m.sh" "$RA")" mutant_sed "$RA/sub/sut.sh" "$RA/m.sh" "$SED"
  export GIT_CEILING_DIRECTORIES
  insh "state: env, exporting GIT_CEILING_DIRECTORIES with the same value narrows the live tree" 0 "" mutant_sed "$RA/sub/sut.sh" "$RA/m.sh" "$SED"; rm -f "$RA/m.sh"
  unset GIT_CEILING_DIRECTORIES
  #       HOME / XDG_CONFIG_HOME: git reads safe.directory from the user's config, and git's own test switch
  #       GIT_TEST_ASSUME_DIFFERENT_OWNER makes that setting decide whether the repository is used at all.
  mkdir -p "$ST/h-none" "$ST/h-safe/git"; printf '[safe]\n\tdirectory = *\n' > "$ST/h-safe/.gitconfig"; cp "$ST/h-safe/.gitconfig" "$ST/h-safe/git/config"
  own(){ GIT_TEST_ASSUME_DIFFERENT_OWNER=1 GIT_CONFIG_NOSYSTEM=1 HOME="$1" XDG_CONFIG_HOME="$2" "${@:3}"; }
  if own "$ST/h-none" "$ST/h-none" git -C "$RA" rev-parse --show-toplevel >/dev/null 2>&1; then
    ok "state: env, SKIP the HOME / XDG_CONFIG_HOME cases — this git ignores GIT_TEST_ASSUME_DIFFERENT_OWNER"
  else
    own "$ST/h-safe" "$ST/h-none" insh "state: env, a HOME whose config trusts the repository keeps it the live tree" 8 "$(m_live "$RA/m.sh" "$RA")" mutant_sed "$RA/sub/sut.sh" "$RA/m.sh" "$SED"
    own "$ST/h-none" "$ST/h-none" insh "state: env, another HOME that does not trust it narrows the live tree" 0 "" mutant_sed "$RA/sub/sut.sh" "$RA/m.sh" "$SED"; rm -f "$RA/m.sh"
    own "$ST/h-none" "$ST/h-safe" insh "state: env, an XDG_CONFIG_HOME whose config trusts it makes it the live tree again" 8 "$(m_live "$RA/m.sh" "$RA")" mutant_sed "$RA/sub/sut.sh" "$RA/m.sh" "$SED"
    own "$ST/h-none" "$ST/h-none" insh "state: env, another XDG_CONFIG_HOME that does not trust it narrows it again" 0 "" mutant_sed "$RA/sub/sut.sh" "$RA/m.sh" "$SED"; rm -f "$RA/m.sh"
  fi
  # Sg — path forms: a doubled slash before the file name, and a missing directory named as dirname prints it.
  insh "state: form, a doubled slash before the file name changes nothing" 0 "" mutant_sed "$RA//sut.sh" "$ST/out dir//m.sh" "$SED"
  insh "state: form, OUT in a missing directory names that directory" 8 "mutant: REFUSED — OUT directory '$ST/nodir' does not exist" mutant_sed "$RA/sut.sh" "$ST/nodir//x.sh" "$SED"
  insh "state: form, a trailing slash on OUT is a mutant that was not produced" 2 "mutant: REFUSED — mutant '$ST/out dir/m.sh/' was not produced" mutant_verify "$RA/sut.sh" "$ST/out dir/m.sh/"
  cd "$ST/out dir" || exit 2   # mutant_verify never writes: a helper that loses the "/" must not create this file
  MUTANT_TMPROOT="$ST" insh "state: form, OUT directly under / is outside the temp root" 8 "$(m_root /mutant-2938-never.sh "$ST")" mutant_verify "$RA/sut.sh" /mutant-2938-never.sh
  cd "$SUITE_CWD" || exit 2
  printf '*.mut-ok\n' > "$RB/.gitignore"
  insh "state: form, a file NAME git ignores is exempt from the live-tree refusal" 0 "" mutant_sed "$RB/sut.sh" "$RB/x.mut-ok" "$SED"
  insh "state: form, another name in that directory is still refused" 8 "$(m_live "$RB/x.sh" "$RB")" mutant_sed "$RB/sut.sh" "$RB/x.sh" "$SED"
  # Sh — a refusal reported by mutant_chain / mutant_built is ONE FAIL line on stdout and nothing on stderr,
  #       captured ($(...)) or not; a placement refusal never deletes the file it refused.
  want="  FAIL  st: mutant refused by lib/mutant.sh (rc=8) :: $(m_live "$RA/sub/c.sh" "$RA")"
  msg="$(mutant_chain st "$RA/sut.sh" "$RA/sub/c.sh" "$SED" 2>"$TMP/st.err")"; rc=$?
  mutant_chain st "$RA/sut.sh" "$RA/sub/c.sh" "$SED" >"$TMP/st.out" 2>"$TMP/st2.err"; rc2=$?
  if [ "$rc" -eq 8 ] && [ "$rc2" -eq 8 ] && [ "$msg" = "$want" ] && [ "$(cat "$TMP/st.out")" = "$want" ] && [ ! -s "$TMP/st.err" ] && [ ! -s "$TMP/st2.err" ]; then
    ok "state: chain, a refused placement is one FAIL line on stdout and nothing on stderr"
  else no "state: chain, a refused placement (rc=$rc/$rc2 msg=[$msg] out=[$(cat "$TMP/st.out")] err=[$(cat "$TMP/st.err" "$TMP/st2.err")])"; fi
  printf '#!/usr/bin/env bash\necho changed\n' > "$RA/sub/c.sh"
  mutant_built st "$RA/sut.sh" "$RA/sub/c.sh" >"$TMP/st.out" 2>"$TMP/st.err"; rc=$?
  if [ "$rc" -eq 8 ] && [ "$(cat "$TMP/st.out")" = "$want" ] && [ ! -s "$TMP/st.err" ] && [ -f "$RA/sub/c.sh" ]; then
    ok "state: built, a refused placement is one FAIL line on stdout, nothing on stderr, file kept"
  else no "state: built, a refused placement (rc=$rc out=[$(cat "$TMP/st.out")] err=[$(cat "$TMP/st.err")])"; fi
  rm -f "$RA/sub/c.sh"
  # Si — the helper leaves the calling shell as it found it: cwd, OLDPWD, options, traps.
  shell_state(){ printf '%s|%s|' "$PWD" "${OLDPWD-}"; set +o; shopt; trap -p; }
  cd "$ST/out dir" || exit 2; cd "$ST/real-out" || exit 2
  st_before="$(shell_state)"
  mutant_sed "$RA/sut.sh" "$ST/real-out/s1.sh" "$SED" >/dev/null 2>&1; mutant_sed "$RA/sut.sh" "$RA/sub/s2.sh" "$SED" >/dev/null 2>&1
  mutant_chain st "$RA/sut.sh" s3.sh "$SED" >/dev/null 2>&1; mutant_built st "$RA/sut.sh" "$ST/real-out/s1.sh" >/dev/null 2>&1
  mutant_verify "$RB/sut.sh" "../out dir/m.sh" >/dev/null 2>&1
  st_after="$(shell_state)"
  cd "$SUITE_CWD" || exit 2
  if [ "$st_before" = "$st_after" ]; then ok "state: shell, cwd, OLDPWD, options and traps are untouched by the helper"
  else no "state: shell, the helper changed the calling shell (before=[$st_before] after=[$st_after])"; fi
  # Sj — more original directories in one shell than the helper keeps (16): each keeps its own verdict. A
  #       child shell under `set -u`, so a slip in the helper's bookkeeping is a failed case, not an abort.
  # shellcheck disable=SC2016  # the child shell expands these, not this one
  many="$(MUTANT_SYNTAX=none "$BASH" -c 'set -u; . "$1"; st="$2/many"; n=0; d=()
    for i in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18; do d+=("$st/s$i" "$st/o$i"); done; mkdir -p "${d[@]}"
    for i in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18; do
      printf "hello\n" > "$st/s$i/sut"; printf "x\n" > "$st/s$i/m"; printf "x\n" > "$st/o$i/m"
      mutant_verify "$st/s$i/sut" "$st/o$i/m" && n=$((n+1))
    done
    for i in 1 17 18; do
      mutant_verify "$st/s$i/sut" "$st/s$i/m" 2>/dev/null; n="$n,$?"; mutant_verify "$st/s$i/sut" "$st/o$i/m"; n="$n,$?"
    done; echo "$n"' _ "$LIB" "$ST" 2>&1)"
  if [ "$many" = "18,8,0,8,0,8,0" ]; then ok "state: many, eighteen original directories in one shell keep their own verdicts"
  else no "state: many, eighteen directories in one shell (got [$many])"; fi
  # Sk — cost (the point of #2938), counted with a git wrapper first on PATH. One shell, three originals in
  #       three directories (sed, chain, built), two mutants each, then four more verdicts on one of them: git is
  #       asked ONCE per original directory, also through the $(...) inside mutant_chain / mutant_built, plus one
  #       check-ignore for the OUT in the live tree = 4. Under MUTANT_NO_MEMO=1 every placement check asks: 16.
  mkdir -p "$TMP/gitlog-bin"; printf '#!/bin/sh\necho x >> "$MUTANT_T_GITLOG"\nexec "%s" "$@"\n' "$(command -v git)" > "$TMP/gitlog-bin/git"; chmod +x "$TMP/gitlog-bin/git"
  printf '#!/usr/bin/env bash\necho changed\n' > "$ST/real-out/built.sh"
  # shellcheck disable=SC2016  # the child shell expands these, not this one
  cost_run(){  # cost_run <MUTANT_NO_MEMO value> -> "<verdicts> <git invocations>"
    : > "$TMP/gitlog"
    MUTANT_T_GITLOG="$TMP/gitlog" MUTANT_NO_MEMO="$1" PATH="$TMP/gitlog-bin:$PATH" "$BASH" -c 'set -u; . "$1"; a="$2"; b="$3"; p="$4"; o="$5"; r=""
      for i in 1 2; do
        mutant_sed "$p/sut.sh" "$o/k$i.sh" s/hello/x/ 2>/dev/null; r="$r$?"
        mutant_chain k "$a/sut.sh" "$o/k$i.sh" s/hello/x/ >/dev/null 2>&1; r="$r$?"
        mutant_built k "$b/sut.sh" "$o/built.sh" >/dev/null 2>&1; r="$r$?"
      done
      mutant_sed "$a/sut.sh" "$a/sub/n.sh" s/hello/x/ 2>/dev/null; r="$r,$?"
      MUTANT_TMPROOT="$a" mutant_sed "$a/sut.sh" "$o/n.sh" s/hello/x/ 2>/dev/null; r="$r,$?"
      mutant_sed "$a/sut.sh" "$o/missing/n.sh" s/hello/x/ 2>/dev/null; r="$r,$?"
      cd "$o" && mutant_sed "$a/sut.sh" n.sh s/hello/x/ 2>/dev/null; echo "$r,$?"' _ "$LIB" "$RA" "$RB" "$ST/plain1" "$ST/real-out" 2>&1 | tr '\n' ' '
    wc -l < "$TMP/gitlog" | tr -d ' \n'
  }
  c_on="$(cost_run '')"; c_off="$(cost_run 1)"
  if [ "$c_on" = "000000,8,8,8,0 4" ]; then ok "state: cost, one git lookup per original directory in one shell (sed, chain, built)"
  else no "state: cost, git lookups with answers remembered (got [$c_on], want [000000,8,8,8,0 4])"; fi
  if [ "$c_off" = "000000,8,8,8,0 16" ]; then ok "state: cost, MUTANT_NO_MEMO=1 asks git at every placement check and gives the same verdicts"
  else no "state: cost, MUTANT_NO_MEMO=1 (got [$c_off], want [000000,8,8,8,0 16])"; fi
  state_done=1
else
  ok "state: SKIP — no git on PATH (the cases build two git work trees)"; state_done=1
fi
# The block above is ONE compound command: a fatal expansion error inside it would drop the rest silently.
if [ "$SECTION" != core ] && [ "$SECTION" != none ] && [ "${state_done:-}" != 1 ]; then no "state: the state cases stopped before their end"; fi
[ "$SECTION" = all ] || [ "$SECTION" = core ] || finish   # a state-only (or empty) run ends here

# 1 — happy path: applied mutation returns 0, differs from the original, original untouched.
out="$TMP/m1.sh"
mutant_sed "$ORIG" "$out" 's/hello/goodbye/' 2>/dev/null; rc=$?
if [ "$rc" -eq 0 ] && grep -q goodbye "$out" && grep -q hello "$ORIG" && ! cmp -s "$ORIG" "$out"; then
  ok "happy path: mutant built, differs from SUT, SUT unchanged"
else no "happy path failed (rc=$rc)"; fi

# 2 — no-match: the sed script matches nothing, so the mutant is byte-identical.
out="$TMP/m2.sh"
expect_rc "no-match: byte-identical mutant is refused (rc 4, says identical)" 4 "identical" \
  mutant_sed "$ORIG" "$out" 's/NO_SUCH_ANCHOR/x/'
if [ ! -e "$out" ]; then ok "no-match: refused mutant file is not left behind"
else no "no-match: refused mutant file still exists"; fi

# 3 — empty mutant.
out="$TMP/m3.sh"
expect_rc "empty: a mutant that deletes everything is refused (rc 3, says empty)" 3 "empty" \
  mutant_sed "$ORIG" "$out" 'd'
if [ ! -e "$out" ]; then ok "empty: refused mutant file is not left behind"
else no "empty: refused mutant file still exists"; fi

# 4 — syntax: a delete that leaves a dangling `if` is refused by default, allowed when opted out.
out="$TMP/m4.sh"
expect_rc "syntax: mutant that is not valid bash is refused (rc 5, says bash -n)" 5 "bash -n" \
  mutant_sed "$ORIG" "$out" '/^fi$/d'
out="$TMP/m4b.sh"
MUTANT_SYNTAX=none mutant_sed "$ORIG" "$out" '/^fi$/d' 2>/dev/null; rc=$?
if [ "$rc" -eq 0 ]; then ok "syntax opt-out: MUTANT_SYNTAX=none skips the bash -n check"
else no "syntax opt-out: rc=$rc"; fi

# 5 — absent / empty original are distinct from an empty mutant.
out="$TMP/m5.sh"
expect_rc "absent original: refused (rc 2, says not a readable file)" 2 "not a readable file" \
  mutant_sed "$TMP/does-not-exist.sh" "$out" 's/a/b/'
: > "$TMP/src/empty-orig.sh"
expect_rc "empty original: refused (rc 3, says original is empty)" 3 "original is empty" \
  mutant_sed "$TMP/src/empty-orig.sh" "$out" 's/a/b/'

# 5b — mutant_verify has its OWN rc-2 paths (absent original; mutant never produced), distinct from
#      mutant_sed's: each names its specific refusal.
expect_rc "verify: absent original is refused (rc 2, says not a readable file)" 2 "not a readable file" \
  mutant_verify "$TMP/does-not-exist.sh" "$TMP/m5b.sh"
expect_rc "verify: mutant that was never produced is refused (rc 2, says was not produced)" 2 "was not produced" \
  mutant_verify "$ORIG" "$TMP/m5b-never-built.sh"

# 6 — sed itself fails (unterminated s command).
out="$TMP/m6.sh"
expect_rc "sed failure: refused (rc 6, says sed failed)" 6 "sed failed" \
  mutant_sed "$ORIG" "$out" 's/a'

# 7 — never overwrite the original.
expect_rc "self-overwrite: OUT equal to the original path is refused (rc 7)" 7 "same path" \
  mutant_sed "$ORIG" "$ORIG" 's/hello/x/'
if grep -q hello "$ORIG"; then ok "self-overwrite: original bytes intact"
else no "self-overwrite: original was modified"; fi

# 8 — placement (kit issue #1156). The "live tree" here is ALWAYS a fake under $TMP — never $HERE:
# a probe written into the real toolbelt/tests would itself be the #1156 pattern.
# 8a — OUT inside the tree ORIG lives in (a git work tree) is refused BEFORE anything is written,
#      even though that tree sits UNDER the temp root (the old check only tested the temp root).
if command -v git >/dev/null 2>&1; then
  live="$TMP/live-repo"; mkdir -p "$live/sub" && git init -q "$live" 2>/dev/null
  printf '#!/usr/bin/env bash\necho hello\n' > "$live/sut.sh"
  for rel in LIVE.MUTANT.sh sub/NESTED.MUTANT.sh; do
    expect_rc "placement: OUT at live-repo/$rel is refused (rc 8, says live tree)" 8 "live tree" \
      mutant_sed "$live/sut.sh" "$live/$rel" 's/hello/x/'
    if [ ! -e "$live/$rel" ]; then ok "placement: nothing written at live-repo/$rel"
    else no "placement: refused mutant was written at live-repo/$rel"; fi
  done
else
  ok "placement: SKIP git cases — no git on PATH (the non-git fallback below still runs)"
fi
# 8b — no git: the tree ORIG lives in is its own physical dir; OUT beside the SUT is refused.
plain="$TMP/plain-tree"; mkdir -p "$plain" "$TMP/nogit-bin"; printf '#!/bin/sh\nexit 127\n' > "$TMP/nogit-bin/git"; chmod +x "$TMP/nogit-bin/git"; printf 'echo hello\n' > "$plain/sut.sh"
expect_rc "placement (no git): OUT beside the SUT is refused (rc 8, says live tree)" 8 "live tree" \
  env PATH="$TMP/nogit-bin:$PATH" "$BASH" -c ". '$LIB'; mutant_sed '$plain/sut.sh' '$plain/x.MUTANT.sh' 's/hello/x/'"
# 8c — OUT outside MUTANT_TMPROOT is refused with its own message (second, independent condition).
mkdir -p "$TMP/root-c" "$TMP/elsewhere"
expect_rc "placement: OUT outside MUTANT_TMPROOT is refused (rc 8, says temp root)" 8 "temp root" \
  env MUTANT_TMPROOT="$TMP/root-c" "$BASH" -c ". '$LIB'; mutant_sed '$ORIG' '$TMP/elsewhere/x.sh' 's/hello/x/'"
# 8d — the kit itself under the temp root (the case that broke the first version): with
#      MUTANT_TMPROOT holding a fake repo, a legitimate sibling OUT is accepted and an OUT inside the
#      repo is still refused as live tree.
if command -v git >/dev/null 2>&1; then
  mkdir -p "$TMP/root-d/out"; git init -q "$TMP/root-d/repo" 2>/dev/null
  printf '#!/usr/bin/env bash\necho hello\n' > "$TMP/root-d/repo/sut.sh"
  MUTANT_TMPROOT="$TMP/root-d" mutant_sed "$TMP/root-d/repo/sut.sh" "$TMP/root-d/out/ok.sh" 's/hello/x/' 2>/dev/null; rc=$?
  if [ "$rc" -eq 0 ]; then ok "placement: kit under the temp root — sibling OUT dir is accepted"
  else no "placement: kit under the temp root — sibling OUT was refused (rc=$rc)"; fi
  expect_rc "placement: kit under the temp root — OUT inside the repo is refused (rc 8, live tree)" 8 "live tree" \
    env MUTANT_TMPROOT="$TMP/root-d" "$BASH" -c ". '$LIB'; mutant_sed '$TMP/root-d/repo/sut.sh' '$TMP/root-d/repo/y.sh' 's/hello/x/'"
fi
# 8e — a symlink at OUT would be written THROUGH to its target (not just a link back to ORIG,
#      which -ef catches): refused with its own code, target untouched, dangling links too.
mkdir -p "$TMP/linkdir"; printf 'VICTIM\n' > "$TMP/victim.txt"
ln -s "$TMP/victim.txt" "$TMP/linkdir/out.sh"
expect_rc "placement: OUT that is a symlink to another file is refused (rc 9, says symlink)" 9 "symlink" \
  mutant_sed "$ORIG" "$TMP/linkdir/out.sh" 's/hello/x/'
if [ "$(cat "$TMP/victim.txt")" = "VICTIM" ]; then ok "placement: symlink target was not written through"
else no "placement: symlink target was overwritten"; fi
ln -s "$TMP/never-created.txt" "$TMP/linkdir/dangling.sh"
expect_rc "placement: OUT that is a dangling symlink is refused (rc 9)" 9 "symlink" \
  mutant_sed "$ORIG" "$TMP/linkdir/dangling.sh" 's/hello/x/'
if [ ! -e "$TMP/never-created.txt" ]; then ok "placement: dangling symlink target was not created"
else no "placement: dangling symlink target was created"; fi

# 8f — TMPDIR inside a git repo (e.g. <repo>/.tmp, git-ignored): a legitimate temp OUT lies under
#      the repo's top level. A git-IGNORED OUT is accepted (it can neither be committed nor is it
#      the tracked tree); an un-ignored path in the same repo is still refused.
if command -v git >/dev/null 2>&1; then
  rep="$TMP/repo-f"; mkdir -p "$rep/.tmp/out" "$rep/other" && git init -q "$rep" 2>/dev/null
  printf '.tmp/\n' > "$rep/.gitignore"
  printf '#!/usr/bin/env bash\necho hello\n' > "$rep/sut.sh"; git -C "$rep" add sut.sh .gitignore 2>/dev/null
  MUTANT_TMPROOT="$rep/.tmp" mutant_sed "$rep/sut.sh" "$rep/.tmp/out/ok.sh" 's/hello/x/' 2>/dev/null; rc=$?
  if [ "$rc" -eq 0 ]; then ok "placement: TMPDIR inside a repo — git-ignored OUT is accepted"
  else no "placement: TMPDIR inside a repo — git-ignored OUT was refused (rc=$rc)"; fi
  expect_rc "placement: TMPDIR inside a repo — un-ignored OUT in the same repo is still refused (rc 8, live tree)" 8 "live tree" \
    env MUTANT_TMPROOT="$rep" "$BASH" -c ". '$LIB'; mutant_sed '$rep/sut.sh' '$rep/other/y.sh' 's/hello/x/'"
fi

# 8g — inherited GIT_DIR / GIT_WORK_TREE must not redirect the live-tree lookup to another repo
#      (with GIT_DIR pointing elsewhere the old lookup resolved the wrong "live tree" and wrote into
#      the real one, rc 0).
if command -v git >/dev/null 2>&1; then
  git init -q "$TMP/decoy-repo" 2>/dev/null
  expect_rc "placement: inherited GIT_DIR/GIT_WORK_TREE are ignored (rc 8, live tree)" 8 "live tree" \
    env GIT_DIR="$TMP/decoy-repo/.git" GIT_WORK_TREE="$TMP/decoy-repo" MUTANT_TMPROOT="$TMP/root-d" \
    "$BASH" -c ". '$LIB'; mutant_sed '$TMP/root-d/repo/sut.sh' '$TMP/root-d/repo/z.sh' 's/hello/x/'"
fi

# 8h — OUT whose parent directory does not exist: refused, but NOT mislabelled as "live tree".
nd_err="$(mutant_sed "$ORIG" "$TMP/no-such-dir/x.sh" 's/hello/x/' 2>&1 >/dev/null)"; nd_rc=$?
if [ "$nd_rc" -eq 8 ] && [[ "$nd_err" == *"does not exist"* ]] && [[ "$nd_err" != *"live tree"* ]]; then
  ok "placement: OUT in a missing directory is refused as missing (rc 8), not as live tree"
else no "placement: OUT in a missing directory (rc=$nd_rc; stderr=[$nd_err])"; fi

# 9 — mutant_verify on an externally built mutant (non-sed construction).
ext="$TMP/ext.sh"; cp "$ORIG" "$ext"
expect_rc "verify: externally built identical copy is refused (rc 4)" 4 "identical" \
  mutant_verify "$ORIG" "$ext"
printf '#!/usr/bin/env bash\necho changed\n' > "$ext"
mutant_verify "$ORIG" "$ext" 2>/dev/null; rc=$?
if [ "$rc" -eq 0 ]; then ok "verify: externally built differing mutant is accepted"
else no "verify: rc=$rc"; fi

# 9b — mutant_verify enforces placement too (an externally built mutant dropped in the live tree).
if command -v git >/dev/null 2>&1; then
  printf '#!/usr/bin/env bash\necho changed\n' > "$live/EXT.MUTANT.sh"
  expect_rc "verify: externally built mutant inside the live tree is refused (rc 8, says live tree)" 8 "live tree" \
    mutant_verify "$live/sut.sh" "$live/EXT.MUTANT.sh"
  rm -f "$live/EXT.MUTANT.sh"
fi
ln -s "$TMP/victim.txt" "$TMP/linkdir/ext-link.sh"
expect_rc "verify: OUT that is a symlink is refused (rc 9)" 9 "symlink" \
  mutant_verify "$ORIG" "$TMP/linkdir/ext-link.sh"

# 10 — list edges: the anchor on the FIRST line, LAST line (no trailing newline) and a
# single-line original all register as applied mutations.
printf 'first\nmiddle\nlast' > "$TMP/src/edge.sh"
for pair in 's/^first$/FIRST/' 's/^last$/LAST/' 's/^middle$/MIDDLE/'; do
  MUTANT_SYNTAX=none mutant_sed "$TMP/src/edge.sh" "$TMP/edge.out" "$pair" 2>/dev/null; rc=$?
  if [ "$rc" -eq 0 ]; then ok "edge: $pair applies"; else no "edge: $pair refused (rc=$rc)"; fi
done
printf 'solo\n' > "$TMP/src/solo.sh"
MUTANT_SYNTAX=none mutant_sed "$TMP/src/solo.sh" "$TMP/solo.out" 's/solo/duo/' 2>/dev/null; rc=$?
if [ "$rc" -eq 0 ]; then ok "edge: single-line original mutates"
else no "edge: single-line original refused (rc=$rc)"; fi

# --- mutant_chain / mutant_tooth / mutant_built (kit issue #1299): the shared per-stage mutant builder,
# the exact-verdict tooth runner and the external-mutant checker that replace the per-suite mk_sed /
# mk_verify / tooth copies. Each PRINTS its own `  FAIL  ` line (mutant_tooth also its `  PASS  ` line)
# in the suite format and returns non-zero on failure, so the caller counts: nothing here touches the
# caller's pass/fail counters. mutant_chain returns 10 for a dead stage, else mutant_sed/verify's rc.
printf '#!/usr/bin/env bash\nA=1\nB=2\nC=3\n' > "$TMP/src/chain.sh"
CH="$TMP/src/chain.sh"

# C1 — every stage applies: rc 0, silent, mutant carries BOTH edits.
out="$TMP/c1.sh"; msg="$(mutant_chain c1 "$CH" "$out" 's/A=1/A=9/' 's/B=2/B=8/' 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && [ -z "$msg" ] && grep -q 'A=9' "$out" && grep -q 'B=8' "$out"; then
  ok "chain: two live stages build one mutant, silently (rc 0)"
else no "chain: two live stages (rc=$rc msg=[$msg])"; fi

# C2 — a LAST stage that matches nothing is a defect even though the first stage changes the bytes.
out="$TMP/c2.sh"; msg="$(mutant_chain c2 "$CH" "$out" 's/A=1/A=9/' 's/NO_SUCH/x/' 2>&1)"; rc=$?
if [ "$rc" -eq 10 ] && [[ "$msg" == *"  FAIL  c2"* ]] && [[ "$msg" == *"stage 2"* ]] && [[ "$msg" == *"NO_SUCH"* ]] && [ ! -e "$out" ]; then
  ok "chain: dead last stage fails, names the stage, builds nothing"
else no "chain: dead last stage (rc=$rc msg=[$msg])"; fi

# C3 — a dead FIRST stage is caught too (list edge: first position).
out="$TMP/c3.sh"; msg="$(mutant_chain c3 "$CH" "$out" 's/NO_SUCH/x/' 's/B=2/B=8/' 2>&1)"; rc=$?
if [ "$rc" -eq 10 ] && [[ "$msg" == *"stage 1"* ]] && [[ "$msg" == *"NO_SUCH"* ]]; then ok "chain: dead first stage fails (rc 10, names stage 1)"
else no "chain: dead first stage (rc=$rc msg=[$msg])"; fi

# C4 — a single dead stage (single-element list).
out="$TMP/c4.sh"; msg="$(mutant_chain c4 "$CH" "$out" 's/NO_SUCH/x/' 2>&1)"; rc=$?
if [ "$rc" -eq 10 ] && [[ "$msg" == *"stage 1"* ]] && [[ "$msg" == *"NO_SUCH"* ]]; then ok "chain: single dead stage fails (rc 10)"
else no "chain: single dead stage (rc=$rc msg=[$msg])"; fi

# C5 — a chain whose stages all apply but break bash is refused with the helper's rc named.
out="$TMP/c5.sh"; msg="$(mutant_chain c5 "$ORIG" "$out" '/^fi$/d' 2>&1)"; rc=$?
if [ "$rc" -eq 5 ] && [[ "$msg" == *"  FAIL  c5"* ]] && [[ "$msg" == *"rc=5"* ]]; then
  ok "chain: syntax-broken mutant is refused and the rc is named"
else no "chain: syntax-broken (rc=$rc msg=[$msg])"; fi

# C6 — MUTANT_SYNTAX=none is honoured through the chain (non-bash targets).
printf 'x: 1\ny: 2\n' > "$TMP/src/data.yml"
out="$TMP/c6.yml"; msg="$(MUTANT_SYNTAX=none mutant_chain c6 "$TMP/src/data.yml" "$out" 's/x: 1/x: 2/' 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && grep -q 'x: 2' "$out"; then ok "chain: MUTANT_SYNTAX=none builds a non-bash mutant"
else no "chain: MUTANT_SYNTAX=none (rc=$rc msg=[$msg])"; fi

# C7 — a chain with no stage at all is a FAIL (rc 1), not a vacuous identical-copy refusal.
msg="$(mutant_chain c7 "$CH" "$TMP/c7.sh" 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] && [[ "$msg" == *"no sed stage"* ]]; then ok "chain: zero stages fails (rc 1)"
else no "chain: zero stages (rc=$rc msg=[$msg])"; fi

# --- mutant_tooth LABEL GOOD_RC BAD_RC MUTANT [opts] -- ARGV...
printf '#!/usr/bin/env bash\nif [ "${1:-}" = fail ]; then echo "found BADTHING"; exit 1; fi\necho "all clear"; exit 0\n' > "$TMP/src/sut.sh"
SUT1="$TMP/src/sut.sh"
# shellcheck disable=SC2034  # SUT is read by the sourced mutant_tooth (default original without --orig)
SUT="$SUT1"
mutant_sed "$SUT1" "$TMP/mut-inv.sh" 's/exit 0/exit 1/' 2>/dev/null          # good rc 0  → bad rc 1
mutant_sed "$SUT1" "$TMP/mut-crash.sh" 's/echo "all clear"; exit 0/exit 2/' 2>/dev/null   # crashes with rc 2
mutant_sed "$SUT1" "$TMP/mut-same.sh" 's/all clear/all quiet/' 2>/dev/null   # rc stays 0

# T1 — exact GOOD rc on the original and exact BAD rc on the mutant → PASS line, rc 0.
msg="$(mutant_tooth t1 0 1 "$TMP/mut-inv.sh" -- bash @SUT@ 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && [[ "$msg" == "  PASS  t1"* ]]; then ok "tooth: exact good/bad rc passes with a PASS line"
else no "tooth: exact rc (rc=$rc msg=[$msg])"; fi

# T2 — a mutant that merely CRASHES (rc 2) when BAD_RC is 1 is theater, not teeth.
msg="$(mutant_tooth t2 0 1 "$TMP/mut-crash.sh" -- bash @SUT@ 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] && [[ "$msg" == "  FAIL  t2"* ]] && [[ "$msg" == *"THEATER"* ]] && [[ "$msg" == *"mutant rc=2 (want 1)"* ]]; then
  ok "tooth: crashing mutant (rc 2) is THEATER, names the rc"
else no "tooth: crash (rc=$rc msg=[$msg])"; fi

# T3 — a wrong GOOD rc on the original fails even when the mutant matches.
msg="$(mutant_tooth t3 1 1 "$TMP/mut-inv.sh" --bad-has 'all clear' -- bash @SUT@ 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] && [[ "$msg" == *"original rc=0 (want 1)"* ]]; then ok "tooth: wrong original rc fails and says so"
else no "tooth: original rc (rc=$rc msg=[$msg])"; fi

# T4 — a mutant that does not change the verdict is theater.
msg="$(mutant_tooth t4 0 1 "$TMP/mut-same.sh" -- bash @SUT@ 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] && [[ "$msg" == *"mutant rc=0 (want 1)"* ]]; then ok "tooth: verdict-preserving mutant fails"
else no "tooth: unchanged verdict (rc=$rc msg=[$msg])"; fi

# T5 — output predicates: each of the four passes when true and fails when false.
tp(){ # tp <label> <want-rc> <mutant> <opts...>
  local label="$1" want="$2" mut="$3"; shift 3
  local m r; m="$(mutant_tooth "$label" 0 0 "$mut" "$@" -- bash @SUT@ 2>&1)"; r=$?
  if [ "$r" -eq "$want" ]; then ok "tooth opt: $label"; else no "tooth opt: $label (rc=$r want=$want msg=[$m])"; fi
}
tp good-has-true  0 "$TMP/mut-same.sh" --good-has 'all clear' --bad-has 'all quiet'
tp good-has-false 1 "$TMP/mut-same.sh" --good-has 'NEVERSEEN' --bad-has 'all quiet'
tp good-lacks-true  0 "$TMP/mut-same.sh" --good-lacks 'BADTHING' --bad-has 'all quiet'
tp good-lacks-false 1 "$TMP/mut-same.sh" --good-lacks 'all clear' --bad-has 'all quiet'
tp bad-has-true  0 "$TMP/mut-same.sh" --bad-has 'all quiet'
tp bad-has-false 1 "$TMP/mut-same.sh" --bad-has 'all clear'
tp bad-lacks-true  0 "$TMP/mut-same.sh" --bad-lacks 'all clear'
tp bad-lacks-false 1 "$TMP/mut-same.sh" --bad-lacks 'all quiet'

# T6 — @SUT@ is replaced inside an argv word, ARGV carries extra args, and --orig overrides the original.
msg="$(mutant_tooth t6 1 1 "$TMP/mut-same.sh" --orig "$SUT1" --good-has BADTHING --bad-has BADTHING -- bash @SUT@ fail 2>&1)"; rc=$?
if [ "$rc" -eq 0 ]; then ok "tooth: ARGV extra args reach both runs"; else no "tooth: argv (rc=$rc msg=[$msg])"; fi
printf '#!/usr/bin/env bash\necho "$0"\n' > "$TMP/src/echo0.sh"
mutant_sed "$TMP/src/echo0.sh" "$TMP/mut-echo0.sh" 's/echo/echo -n/' 2>/dev/null
msg="$(mutant_tooth t6b 0 0 "$TMP/mut-echo0.sh" --orig "$TMP/src/echo0.sh" --good-has 'src/echo0.sh' --bad-has 'mut-echo0.sh' -- bash @SUT@ 2>&1)"; rc=$?
if [ "$rc" -eq 0 ]; then ok "tooth: @SUT@ is the original for the good run and the mutant for the bad run"
else no "tooth: @SUT@ substitution (rc=$rc msg=[$msg])"; fi

# T7 — misuse is a FAIL, never a silent pass: unknown option, and a missing '--'.
msg="$(mutant_tooth t7 0 1 "$TMP/mut-inv.sh" --bogus x -- bash @SUT@ 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] && [[ "$msg" == "  FAIL  t7"* ]] && [[ "$msg" == *"bogus"* ]]; then ok "tooth: unknown option fails"
else no "tooth: unknown option (rc=$rc msg=[$msg])"; fi
msg="$(mutant_tooth t7b 0 1 "$TMP/mut-inv.sh" 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] && [[ "$msg" == "  FAIL  t7b"* ]] && [[ "$msg" == *'missing the "--"'* ]] && [ "$(wc -l <<<"$msg")" -eq 1 ]; then ok "tooth: missing '--' fails and says so"
else no "tooth: missing -- (rc=$rc msg=[$msg])"; fi
msg="$(mutant_tooth t7c 0 1 "$TMP/mut-inv.sh" -- 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] && [[ "$msg" == "  FAIL  t7c"* ]] && [[ "$msg" == *"no ARGV"* ]] && [[ "$msg" != *THEATER* ]]; then
  ok "tooth: empty ARGV after '--' fails and says so"
else no "tooth: empty ARGV (rc=$rc msg=[$msg])"; fi

# T8 — an absent mutant file (builder failed and the caller ignored it) is a FAIL, not teeth.
msg="$(mutant_tooth t8 0 1 "$TMP/does-not-exist.sh" -- bash @SUT@ 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] && [[ "$msg" == "  FAIL  t8"* ]] && [[ "$msg" == *"mutant file absent"* ]] && [[ "$msg" != *THEATER* ]]; then ok "tooth: absent mutant file fails"
else no "tooth: absent mutant (rc=$rc msg=[$msg])"; fi

# T9 — neither --orig nor $SUT: the original is unknown, which is a FAIL (never a pass on nothing).
msg="$(unset SUT; mutant_tooth t9 0 1 "$TMP/mut-inv.sh" -- bash @SUT@ 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] && [[ "$msg" == "  FAIL  t9"* ]] && [[ "$msg" == *"no original"* ]] && [[ "$msg" != *THEATER* ]]; then ok "tooth: no --orig and no \$SUT fails"
else no "tooth: no original (rc=$rc msg=[$msg])"; fi

# T10 — MUTANT_TOOTH_ICASE makes every pattern case-insensitive; the default is case-sensitive.
tp icase-default 1 "$TMP/mut-same.sh" --good-has 'ALL CLEAR'
msg="$(MUTANT_TOOTH_ICASE=1 mutant_tooth t10 0 0 "$TMP/mut-same.sh" --good-has 'ALL CLEAR' --bad-has 'ALL QUIET' -- bash @SUT@ 2>&1)"; rc=$?
if [ "$rc" -eq 0 ]; then ok "tooth: MUTANT_TOOTH_ICASE=1 makes --good-has/--bad-has case-insensitive"
else no "tooth: icase has (rc=$rc msg=[$msg])"; fi
msg="$(MUTANT_TOOTH_ICASE=1 mutant_tooth t10b 0 0 "$TMP/mut-same.sh" --bad-lacks 'ALL QUIET' -- bash @SUT@ 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] && [[ "$msg" == *"mutant output still matches"* ]]; then
  ok "tooth: MUTANT_TOOTH_ICASE=1 makes --bad-lacks case-insensitive"
else no "tooth: icase lacks (rc=$rc msg=[$msg])"; fi

# T11 — mutant_built: silent rc 0 for a real mutant; a refused one prints a FAIL naming the rc.
msg="$(mutant_built b1 "$ORIG" "$ext" 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && [ -z "$msg" ]; then ok "built: externally built differing mutant is accepted silently"
else no "built: accepted (rc=$rc msg=[$msg])"; fi
cp "$ORIG" "$TMP/b2.sh"
msg="$(mutant_built b2 "$ORIG" "$TMP/b2.sh" 2>&1)"; rc=$?
if [ "$rc" -eq 4 ] && [[ "$msg" == "  FAIL  b2"* ]] && [[ "$msg" == *"rc=4"* ]]; then ok "built: identical copy fails with the helper's rc named"
else no "built: identical (rc=$rc msg=[$msg])"; fi

# T12 — GOOD_RC == BAD_RC with no bad-side pattern cannot discriminate: refused loudly (rc 1, says so,
# not a PASS line), even when only good-side patterns are supplied; a bad-side pattern lifts the refusal.
msg="$(mutant_tooth t12 0 0 "$TMP/mut-same.sh" -- bash @SUT@ 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] && [[ "$msg" == "  FAIL  t12"* ]] && [[ "$msg" == *"cannot discriminate"* ]] && [[ "$msg" != *PASS* ]]; then
  ok "tooth: equal rcs with no pattern are refused (non-discriminating)"
else no "tooth: non-discriminating (rc=$rc msg=[$msg])"; fi
msg="$(mutant_tooth t12b 0 0 "$TMP/mut-same.sh" --good-has 'all clear' --good-lacks NOPE -- bash @SUT@ 2>&1)"; rc=$?
if [ "$rc" -eq 1 ] && [[ "$msg" == *"cannot discriminate"* ]]; then ok "tooth: good-side patterns alone do not lift the refusal"
else no "tooth: good-only patterns (rc=$rc msg=[$msg])"; fi
msg="$(mutant_tooth t12c 0 0 "$TMP/mut-same.sh" --bad-lacks 'all clear' -- bash @SUT@ 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && [[ "$msg" == "  PASS  t12c"* ]]; then ok "tooth: equal rcs with --bad-lacks discriminate and pass"
else no "tooth: bad-lacks lifts refusal (rc=$rc msg=[$msg])"; fi

# T13 — rc 6 contract beyond the code: a sed that fails leaves NO mutant file behind (a caller that
# ignores the rc must find nothing to run), even when OUT pre-existed with stale bytes.
out="$TMP/m13.sh"; printf 'stale\n' > "$out"
mutant_sed "$ORIG" "$out" 's/a' >/dev/null 2>&1; rc=$?
if [ "$rc" -eq 6 ] && [ ! -e "$out" ]; then ok "sed failure (rc 6): the stale/partial mutant file is removed"
else no "sed failure (rc 6): the stale/partial mutant file is removed (rc=$rc exists=$([ -e "$out" ] && echo y || echo n))"; fi

# T14 — rc 2 for an UNREADABLE original (exists, non-empty, but not readable) — distinct from absent.
# Skipped as root, where chmod 000 does not make a file unreadable.
unr="$TMP/src/unreadable.sh"; printf 'echo hi\n' > "$unr"; chmod 000 "$unr"
UNR_TESTABLE=0; [ ! -r "$unr" ] && UNR_TESTABLE=1
if [ "$UNR_TESTABLE" -eq 1 ]; then
  expect_rc "unreadable original: mutant_sed refuses (rc 2, says not a readable file)" 2 "not a readable file" \
    mutant_sed "$unr" "$TMP/m14.sh" 's/hi/x/'
  expect_rc "unreadable original: mutant_verify refuses (rc 2, says not a readable file)" 2 "not a readable file" \
    mutant_verify "$unr" "$ext"
else ok "unreadable original: SKIP — running as a user for whom chmod 000 is still readable"; fi
chmod 600 "$unr"

# T15 — MUTANT_TOOTH_DEBUG (opt-in): unset => stderr is empty and stdout unchanged; set => detail on
# STDERR only (stdout stays byte-identical, so a caller capturing stdout is unaffected).
# Explicitly clear the flag so an exported MUTANT_TOOTH_DEBUG (the obvious way to debug a tooth) cannot leak in.
dbg_off_out="$(MUTANT_TOOTH_DEBUG='' mutant_tooth d1 0 1 "$TMP/mut-inv.sh" -- bash @SUT@ 2>"$TMP/d1.err")"; rc=$?
dbg_on_out="$(MUTANT_TOOTH_DEBUG=1 mutant_tooth d1 0 1 "$TMP/mut-inv.sh" -- bash @SUT@ 2>"$TMP/d1on.err")"
if [ "$rc" -eq 0 ] && [ ! -s "$TMP/d1.err" ]; then ok "tooth debug: unset prints nothing on stderr"
else no "tooth debug: unset prints nothing on stderr (rc=$rc err=[$(cat "$TMP/d1.err")])"; fi
if [ "$dbg_off_out" = "$dbg_on_out" ] && [ -n "$dbg_on_out" ]; then ok "tooth debug: stdout is byte-identical with the flag set"
else no "tooth debug: stdout is byte-identical with the flag set (off=[$dbg_off_out] on=[$dbg_on_out])"; fi
if grep -q 'MUTANT_TOOTH_DEBUG' "$TMP/d1on.err" && grep -q 'original rc=0' "$TMP/d1on.err" \
   && grep -q 'mutant rc=1' "$TMP/d1on.err" && grep -q 'all clear' "$TMP/d1on.err" && grep -q 'mut-inv.sh' "$TMP/d1on.err"; then
  ok "tooth debug: set prints mutant path, both rcs and run output to stderr"
else no "tooth debug: set prints mutant path, both rcs and run output to stderr (err=[$(cat "$TMP/d1on.err")])"; fi

# T16 — mutant_cleanup_register (#1576): ONE registry cleaned by a single EXIT trap that is installed
# once and CHAINS whatever EXIT trap was already there, so a suite never re-installs (and so never
# replaces) a trap. Each case runs in a child bash because the contract IS the child's exit behaviour.
cat > "$TMP/child-cleanup.sh" <<'CHILD'
set -u
case "$CH_MODE" in
  chain)  trap 'echo pre >> "$CH_MARK"' EXIT
          . "$CH_LIB"
          mutant_cleanup_register "$CH_D1"; mutant_cleanup_register "$CH_D2"; mutant_cleanup_register "$CH_D1"
          trap -p EXIT > "$CH_TRAP"
          exit 7 ;;
  plain)  . "$CH_LIB"; mutant_cleanup_register "$CH_D1"; exit 0 ;;
  heal)   trap 'echo pre >> "$CH_MARK"' EXIT
          . "$CH_LIB"
          mutant_cleanup_register "$CH_D1"
          trap 'echo other >> "$CH_MARK"' EXIT   # a suite that re-installs its own trap
          mutant_cleanup_register "$CH_D2"
          exit 0 ;;
  status) trap 'rc=$?; echo "saw=$rc" >> "$CH_MARK"; exit $rc' EXIT
          . "$CH_LIB"
          mutant_cleanup_register "$CH_D1"
          exit 3 ;;
  refuse) . "$CH_LIB"
          mutant_cleanup_register '' 2> "$CH_ERR1"; echo "empty=$?" >> "$CH_RC"
          mutant_cleanup_register "rel-dir" 2> "$CH_ERR2"; echo "rel=$?" >> "$CH_RC"
          exit 0 ;;
  slash)  rm() { printf '%s\n' "$*" >> "$CH_RMLOG"; }   # never let a regression delete a real path
          . "$CH_LIB"
          mutant_cleanup_register / 2> /dev/null; echo "slash=$?" >> "$CH_RC"
          exit 0 ;;
esac
CHILD
cc_run(){ env CH_LIB="$LIB" CH_MODE="$1" CH_D1="$TMP/cc d1" CH_D2="$TMP/cc-d2" CH_MARK="$TMP/cc.mark" \
  CH_TRAP="$TMP/cc.trap" CH_RC="$TMP/cc.rc" CH_ERR1="$TMP/cc.err1" CH_ERR2="$TMP/cc.err2" CH_RMLOG="$TMP/cc.rmlog" \
  bash "$TMP/child-cleanup.sh"; }
cc_reset(){ rm -rf "$TMP/cc d1" "$TMP/cc-d2"; mkdir -p "$TMP/cc d1/sub" "$TMP/cc-d2"; : > "$TMP/cc.mark"; : > "$TMP/cc.rc"; }

cc_reset; cc_run chain; rc=$?
if [ "$rc" -eq 7 ] && [ ! -e "$TMP/cc d1" ] && [ ! -e "$TMP/cc-d2" ]; then ok "cleanup: registered paths (space in a name, a duplicate) are removed at exit and the exit status survives"
else no "cleanup: registered paths removed at exit (rc=$rc d1=$([ -e "$TMP/cc d1" ] && echo kept || echo gone) d2=$([ -e "$TMP/cc-d2" ] && echo kept || echo gone))"; fi
if grep -qx pre "$TMP/cc.mark"; then ok "cleanup: a pre-existing EXIT trap is chained, not replaced"
else no "cleanup: a pre-existing EXIT trap is chained (marker=[$(cat "$TMP/cc.mark")])"; fi
n="$(grep -o '_mutant_cleanup_run' "$TMP/cc.trap" | wc -l)"
if [ "$n" -eq 1 ]; then ok "cleanup: three registrations install the trap exactly once"
else no "cleanup: trap installed once (runner appears $n times in [$(cat "$TMP/cc.trap")])"; fi
cc_reset; cc_run plain; rc=$?
if [ "$rc" -eq 0 ] && [ ! -e "$TMP/cc d1" ]; then ok "cleanup: works with no pre-existing EXIT trap"
else no "cleanup: no pre-existing trap (rc=$rc)"; fi
cc_reset; cc_run heal; rc=$?
if [ "$rc" -eq 0 ] && [ ! -e "$TMP/cc d1" ] && [ ! -e "$TMP/cc-d2" ] && grep -qx other "$TMP/cc.mark"; then
  ok "cleanup: a trap re-installed by the suite is re-chained on the next registration (nothing leaks)"
else no "cleanup: re-chain after the suite replaced the trap (rc=$rc d1=$([ -e "$TMP/cc d1" ] && echo kept || echo gone) marker=[$(cat "$TMP/cc.mark")])"; fi
cc_reset; cc_run status; rc=$?
if [ "$rc" -eq 3 ] && grep -qx 'saw=3' "$TMP/cc.mark" && [ ! -e "$TMP/cc d1" ]; then
  ok "cleanup: a chained trap that reads \$? sees the real exit status and the script still exits with it"
else no "cleanup: exit status seen by a chained trap (rc=$rc marker=[$(cat "$TMP/cc.mark")] d1=$([ -e "$TMP/cc d1" ] && echo kept || echo gone))"; fi
mkdir -p "$TMP/cwd/rel-dir"; : > "$TMP/cc.rc"
(cd "$TMP/cwd" && cc_run refuse)
if grep -qx 'empty=2' "$TMP/cc.rc" && grep -qx 'rel=2' "$TMP/cc.rc" && grep -q 'REFUSED' "$TMP/cc.err1" && grep -q 'REFUSED' "$TMP/cc.err2"; then
  ok "cleanup: empty and relative paths are refused (rc 2, says REFUSED)"
else no "cleanup: empty/relative refusal (rc=[$(tr '\n' ' ' < "$TMP/cc.rc")] e1=[$(cat "$TMP/cc.err1")] e2=[$(cat "$TMP/cc.err2")])"; fi
if [ -d "$TMP/cwd/rel-dir" ]; then ok "cleanup: a refused relative path is never registered, so it is never deleted"
else no "cleanup: a refused relative path was registered and deleted at exit"; fi
: > "$TMP/cc.rc"; : > "$TMP/cc.rmlog"
cc_run slash
if grep -qx 'slash=2' "$TMP/cc.rc" && ! grep -qx -- '-rf -- /' "$TMP/cc.rmlog"; then ok "cleanup: / is refused and never handed to rm"
else no "cleanup: / refusal (rc=[$(cat "$TMP/cc.rc")] rm-log=[$(cat "$TMP/cc.rmlog")])"; fi

# T17 — mutant_py_replace (#1576): the shared Python-mutant builder. rc 2 = setup failure (original or
# anchor absent, empty anchor), rc 3 = refused (helper refusal, identical, not valid Python); the
# refused mutant file is gone and the reason is on stderr.
PYORIG="$TMP/src/orig.py"
printf 'def f():\n    return 1\n\ndef g():\n    return 1\n' > "$PYORIG"
out="$TMP/pm1.py"
mutant_py_replace pm1 "$PYORIG" 'return 1' 'return 2' "$out" 2>/dev/null; rc=$?
if [ "$rc" -eq 0 ] && [ "$(grep -c 'return 2' "$out")" -eq 1 ] && [ "$(grep -c 'return 1' "$out")" -eq 1 ] && [ "$(grep -c 'return 1' "$PYORIG")" -eq 2 ]; then
  ok "py_replace: only the FIRST anchor is replaced, the original is untouched, rc 0"
else no "py_replace: first-anchor replacement (rc=$rc)"; fi
out="$TMP/pm2.py"
expect_rc "py_replace: absent anchor is rc 2 (says anchor not found)" 2 "anchor not found" \
  mutant_py_replace pm2 "$PYORIG" 'NO_SUCH_ANCHOR' 'x' "$out"
if [ ! -e "$out" ]; then ok "py_replace: an absent anchor leaves no mutant behind"; else no "py_replace: absent anchor left a mutant"; fi
expect_rc "py_replace: empty anchor is rc 2 (says empty anchor)" 2 "empty anchor" \
  mutant_py_replace pm2b "$PYORIG" '' 'x' "$TMP/pm2b.py"
expect_rc "py_replace: absent original is rc 2 (says not a readable file)" 2 "not a readable file" \
  mutant_py_replace pm2c "$TMP/does-not-exist.py" 'a' 'b' "$TMP/pm2c.py"
out="$TMP/pm3.py"
expect_rc "py_replace: a mutant that is not valid Python is rc 3 (says not valid Python)" 3 "not valid Python" \
  mutant_py_replace pm3 "$PYORIG" '    return 1' '  return (' "$out"
if [ ! -e "$out" ]; then ok "py_replace: an invalid-Python mutant is removed"; else no "py_replace: invalid-Python mutant still exists"; fi
out="$TMP/pm4.py"
# The original has NO trailing newline, so the rewritten mutant would differ from it by that newline
# alone: only the explicit OLD == NEW check can see that the mutation is a no-op.
printf 'a = 1' > "$TMP/src/nonl.py"
expect_rc "py_replace: OLD == NEW is rc 3 (says OLD and NEW are identical)" 3 "OLD and NEW are identical" \
  mutant_py_replace pm4 "$TMP/src/nonl.py" 'a = 1' 'a = 1' "$out"
ln -sf "$TMP/pm5-target.py" "$TMP/pm5.py"
expect_rc "py_replace: a symlink OUT is rc 3 (helper refusal)" 3 "symlink" \
  mutant_py_replace pm5 "$PYORIG" 'return 1' 'return 2' "$TMP/pm5.py"
if [ ! -e "$TMP/pm5-target.py" ]; then ok "py_replace: no write went through the symlink"; else no "py_replace: wrote through the symlink"; fi
expect_rc "py_replace: OUT equal to ORIG is rc 3 (says same path)" 3 "same path" \
  mutant_py_replace pm6 "$PYORIG" 'return 1' 'return 2' "$PYORIG"
if [ "$(grep -c 'return 1' "$PYORIG")" -eq 2 ]; then ok "py_replace: the original survives an OUT == ORIG request"; else no "py_replace: the original was modified"; fi
# Refusals belong on STDERR: a caller capturing stdout must see nothing.
ln -sf "$TMP/pm8-target.py" "$TMP/pm8.py"
so1="$(mutant_py_replace pm8 "$PYORIG" 'return 1' 'return 2' "$TMP/pm8.py" 2>/dev/null)"
so2="$(mutant_py_replace pm9 "$PYORIG" 'return 1' 'return 2' "$TMP/src/pm9-live.py" 2>/dev/null)"
so3="$(mutant_py_replace pm10 "$PYORIG" 'return 1' 'return 1' "$TMP/pm10.py" 2>/dev/null)"
if [ -z "$so1$so2$so3" ]; then ok "py_replace: symlink, live-tree and identical refusals print nothing on stdout"
else no "py_replace: refusal leaked to stdout (symlink=[$so1] live=[$so2] identical=[$so3])"; fi
printf 'x = 1\ny = """a\nb"""\n' > "$TMP/src/ml.py"
mutant_py_replace pm7 "$TMP/src/ml.py" $'a\nb' $'c\nd\ne' "$TMP/pm7.py" 2>/dev/null; rc=$?
if [ "$rc" -eq 0 ] && grep -qx 'e"""' "$TMP/pm7.py"; then ok "py_replace: a multi-line anchor and replacement work"
else no "py_replace: multi-line anchor (rc=$rc)"; fi

# T18 — count-once wrappers (#1576): a failure is counted EXACTLY once, in the caller's variable, by
# the helper, so a call site cannot forget (or double) the `else fail=$((fail+1))` branch.
cnt=0
mutant_chain_or_count cnt co1 "$ORIG" "$TMP/co1.sh" 's/hello/bye/' >/dev/null 2>&1; rc=$?
if [ "$rc" -eq 0 ] && [ "$cnt" -eq 0 ]; then ok "count-once: a built mutant is not counted"
else no "count-once: success counted (rc=$rc cnt=$cnt)"; fi
cnt=0
mutant_chain_or_count cnt co2 "$ORIG" "$TMP/co2.sh" 's/NO_SUCH_ANCHOR/x/' > "$TMP/co2.out" 2>&1; rc=$?
if [ "$rc" -eq 10 ] && [ "$cnt" -eq 1 ] && grep -q '^  FAIL  co2' "$TMP/co2.out"; then ok "count-once: a dead stage is counted once, keeps rc 10 and prints the FAIL line"
else no "count-once: dead stage (rc=$rc cnt=$cnt out=[$(cat "$TMP/co2.out")])"; fi
cnt=0
mutant_chain_or_count cnt co3 "$ORIG" "$TMP/co3.sh" 's/hello/hello/' >/dev/null 2>&1; rc=$?
if [ "$rc" -ne 0 ] && [ "$cnt" -eq 1 ]; then ok "count-once: a chain build refused by the helper is counted once"
else no "count-once: refused chain (rc=$rc cnt=$cnt)"; fi
cnt=0
mutant_built_or_count cnt co4 "$ORIG" "$TMP/co4-never-built.sh" >/dev/null 2>&1; rc=$?
if [ "$rc" -eq 2 ] && [ "$cnt" -eq 1 ]; then ok "count-once: a refused mutant_built (not produced, rc 2) is counted once"
else no "count-once: refused built (rc=$rc cnt=$cnt)"; fi
unset cnt_unset
mutant_or_count cnt_unset false >/dev/null 2>&1
if [ "${cnt_unset:-}" = 1 ]; then ok "count-once: an unset counter starts at 0"; else no "count-once: unset counter (got [${cnt_unset:-}])"; fi
co_in_fn(){ local lc=5; mutant_or_count lc false >/dev/null 2>&1; echo "$lc"; }
lc_got="$(co_in_fn)"
if [ "$lc_got" = 6 ]; then ok "count-once: a function-local counter of the caller is the one incremented"; else no "count-once: local counter (got [$lc_got])"; fi
cnt=3; mutant_or_count 'bad;name' true > "$TMP/co5.out" 2>&1; rc=$?
if [ "$rc" -eq 2 ] && grep -q 'bad counter' "$TMP/co5.out" && [ "$cnt" -eq 3 ]; then ok "count-once: an invalid counter name is refused loudly (rc 2)"
else no "count-once: invalid counter name (rc=$rc out=[$(cat "$TMP/co5.out")])"; fi
# The helper's own locals must not shadow the caller's counter: counters named like plain locals work.
for nm in rc c counter; do
  ( eval "$nm=0"; mutant_or_count "$nm" false >/dev/null 2>&1; mutant_chain_or_count "$nm" w "$ORIG" "$TMP/co7.sh" 's/NO_SUCH_ANCHOR/x/' >/dev/null 2>&1
    echo "got=${!nm}" ) > "$TMP/co7.out" 2>&1
  if grep -qx 'got=2' "$TMP/co7.out"; then ok "count-once: a counter named '$nm' increments the caller's variable (direct and via a wrapper)"
  else no "count-once: counter named $nm shadowed (out=[$(cat "$TMP/co7.out")])"; fi
done
( _moc_rc=0; mutant_or_count _moc_rc false; echo "rc=$?" ) > "$TMP/co8.out" 2>&1
if grep -qx 'rc=2' "$TMP/co8.out" && grep -q 'bad counter' "$TMP/co8.out"; then ok "count-once: a counter in the helper's reserved _moc_ namespace is refused (rc 2)"
else no "count-once: reserved counter name (out=[$(cat "$TMP/co8.out")])"; fi
# In a subshell: a regression that evaluates the value would abort the whole suite under `set -u`.
( cnt='x'; mutant_or_count cnt false; echo "rc=$?" ) > "$TMP/co6.out" 2>&1
if grep -qx 'rc=2' "$TMP/co6.out" && grep -q 'not a number' "$TMP/co6.out"; then ok "count-once: a non-numeric counter value is refused, not evaluated (rc 2)"
else no "count-once: non-numeric counter (out=[$(cat "$TMP/co6.out")])"; fi

# T19 -- shared suite bootstrap and crash classifier (#1576): mutant_bootstrap replaces the copied
# `for _fn in ...; declare -F` probe loops; mutant_crash_re / mutant_is_crash replace copied CRASH regex
# literals where the classes compose byte-identically. MIGRATED: the verify-registry teeth block
# (bash py), the install suite's --verify teeth _CRASH (bash py cmd), and the mutant.sh bootstraps of
# verify-retro, adapter-core, adapter-helpers, analysis-manifest, discriminator-parity, gh-visibility,
# templates and mutant-syntax-export-lint (the VM suites that also migrated were retired by #2443); batch 1 (56 suites) moved every other
# mutant.sh-only probe loop; blocked-rows, research-sdd-archive, research-sdd-status-clean-warn and the
# block-plan `type mutant_sed` probe (it sources the lib through $MUTLIB, so mutant_bootstrap applies unchanged)
# complete the migration. NOT MIGRATED: none. Measured on the merged tree with BOTH enumerators: `rg -l
# 'lib/mutant.sh (did not define|lacks|missing)' research-sdd` lists only scan-vendor-leak.test.sh, a false
# positive (its header comment says "lib/mutant.sh missing / not loadable"; it has no probe), and the sweep for
# `typeset -f mutant_` / `declare -F mutant_` / `declare -F "$_mf"` outside lib/mutant.sh finds 0 hits. Crash literals
# that differ in meaning stay local: decompile-net/decompile-native CRASH_RE (ImportError without
# ModuleNotFoundError), research-sdd-status-followups CRASH and verify-skill-drift-hook _CRASH (no
# `integer expression expected`); decompile-native probes suite-local functions, not mutant.sh ones.
# Each class is a named, explicit piece so variants that differ in meaning stay different.
mutant_bootstrap mutant_chain mutant_tooth >/dev/null 2>&1; rc=$?
if [ "$rc" -eq 0 ]; then ok "bootstrap: every named helper defined -> rc 0"; else no "bootstrap: defined helpers (rc=$rc)"; fi
mb_err="$(mutant_bootstrap mutant_chain mutant_no_such_helper_zz mutant_tooth 2>&1 >/dev/null)"; rc=$?
if [ "$rc" -eq 2 ] && [[ "$mb_err" == "FATAL: lib/mutant.sh ("*"mutant.sh) did not define mutant_no_such_helper_zz" ]]; then ok "bootstrap: a missing helper is rc 2 and named in the FATAL line, with the library path"
else no "bootstrap: missing helper (rc=$rc err=[$mb_err])"; fi
mb_err="$(mutant_bootstrap 2>&1 >/dev/null)"; rc=$?
if [ "$rc" -eq 2 ] && [[ "$mb_err" == *REFUSED* ]]; then ok "bootstrap: no helper names is refused (a probe that checks nothing proves nothing)"
else no "bootstrap: empty probe list (rc=$rc err=[$mb_err])"; fi
mb_err="$(mutant_bootstrap mutant_chain mutant_zz_last 2>&1 >/dev/null)"; rc=$?
if [ "$rc" -eq 2 ] && [[ "$mb_err" == *mutant_zz_last* ]]; then ok "bootstrap: a missing helper in LAST position is caught"
else no "bootstrap: last position (rc=$rc err=[$mb_err])"; fi
mb_err="$(mutant_bootstrap mutant_zz_only 2>&1 >/dev/null)"; rc=$?
if [ "$rc" -eq 2 ] && [[ "$mb_err" == *mutant_zz_only* ]]; then ok "bootstrap: a single missing helper is caught"
else no "bootstrap: single element (rc=$rc err=[$mb_err])"; fi
CRASH_BASH='integer expression expected|syntax error|unbound variable'
cr_got="$(mutant_crash_re)"; rc=$?
if [ "$rc" -eq 0 ] && [ "$cr_got" = "$CRASH_BASH|Traceback|ImportError|ModuleNotFoundError" ]; then ok "crash_re: no classes = the canonical bash + python set"
else no "crash_re: default (rc=$rc got=[$cr_got])"; fi
cr_got="$(mutant_crash_re bash)"
if [ "$cr_got" = "$CRASH_BASH" ]; then ok "crash_re: class bash"; else no "crash_re: class bash (got=[$cr_got])"; fi
cr_got="$(mutant_crash_re tb)"
if [ "$cr_got" = "Traceback" ]; then ok "crash_re: class tb"; else no "crash_re: class tb (got=[$cr_got])"; fi
cr_got="$(mutant_crash_re imp)"
if [ "$cr_got" = "ImportError|ModuleNotFoundError" ]; then ok "crash_re: class imp"; else no "crash_re: class imp (got=[$cr_got])"; fi
cr_got="$(mutant_crash_re py)"
if [ "$cr_got" = "Traceback|ImportError|ModuleNotFoundError" ]; then ok "crash_re: class py"; else no "crash_re: class py (got=[$cr_got])"; fi
mutant_is_crash 'Traceback (most recent call last):' tb; rc=$?
if [ "$rc" -eq 0 ]; then ok "crashtb: class tb matches Traceback"; else no "crashtb: Traceback (rc=$rc)"; fi
mutant_is_crash 'ImportError: x' tb; rc=$?
if [ "$rc" -eq 1 ]; then ok "crashtb: class tb does NOT match ImportError (no widening)"; else no "crashtb: ImportError (rc=$rc)"; fi
mutant_is_crash 'ImportError: x' py; rc=$?; mutant_is_crash 'ModuleNotFoundError: x' py; rc2=$?; mutant_is_crash 'Traceback' py; rc3=$?
if [ "$rc" -eq 0 ] && [ "$rc2" -eq 0 ] && [ "$rc3" -eq 0 ]; then ok "crashpy: class py matches Traceback, ImportError and ModuleNotFoundError"; else no "crashpy: members (rc=$rc/$rc2/$rc3)"; fi
if [ "$(mutant_crash_re py)" = "$(mutant_crash_re tb imp)" ]; then ok "crashpy: py is exactly tb then imp (one source of truth)"; else no "crashpy: py != tb|imp"; fi
mutant_is_crash 'all fine' py; rc=$?
if [ "$rc" -eq 1 ]; then ok "crashpy: clean output is not a crash"; else no "crashpy: clean (rc=$rc)"; fi
cr_got="$(mutant_crash_re cmd)"
if [ "$cr_got" = "command not found" ]; then ok "crash_re: class cmd"; else no "crash_re: class cmd (got=[$cr_got])"; fi
cr_got="$(mutant_crash_re awk)"
if [ "$cr_got" = "awk: " ]; then ok "crash_re: class awk keeps its trailing space"; else no "crash_re: class awk (got=[$cr_got])"; fi
cr_got="$(mutant_crash_re bash cmd tb awk)"
if [ "$cr_got" = "$CRASH_BASH|command not found|Traceback|awk: " ]; then ok "crash_re: classes compose in the order given (the variant the verify-corrections suites carry)"
else no "crash_re: composition order (got=[$cr_got])"; fi
cr_got="$(mutant_crash_re bash nosuchclass 2>"$TMP/cr.err")"; rc=$?
if [ "$rc" -eq 2 ] && [ -z "$cr_got" ] && grep -q 'unknown class \[nosuchclass\]' "$TMP/cr.err"; then ok "crash_re: an unknown class is rc 2 with NO output (an empty regex would match everything)"
else no "crash_re: unknown class (rc=$rc got=[$cr_got] err=[$(cat "$TMP/cr.err")])"; fi
cr_got="$(mutant_crash_re nosuchclass bash 2>/dev/null)"; rc=$?
if [ "$rc" -eq 2 ] && [ -z "$cr_got" ]; then ok "crash_re: an unknown class in FIRST position is refused too"
else no "crash_re: unknown class first (rc=$rc got=[$cr_got])"; fi
mutant_is_crash 'line 4: x: unbound variable'; rc=$?
if [ "$rc" -eq 0 ]; then ok "is_crash: a bash crash signature is a crash"; else no "is_crash: bash signature (rc=$rc)"; fi
mutant_is_crash 'ModuleNotFoundError: No module named x'; rc=$?
if [ "$rc" -eq 0 ]; then ok "is_crash: a python signature is a crash (default classes)"; else no "is_crash: python signature (rc=$rc)"; fi
mutant_is_crash 'all good, 3 findings'; rc=$?
if [ "$rc" -eq 1 ]; then ok "is_crash: clean output is rc 1"; else no "is_crash: clean output (rc=$rc)"; fi
mutant_is_crash 'foo: command not found'; rc=$?
if [ "$rc" -eq 1 ]; then ok "is_crash: command-not-found is NOT a crash unless the cmd class is named"; else no "is_crash: cmd class not default (rc=$rc)"; fi
mutant_is_crash 'foo: command not found' bash cmd; rc=$?
if [ "$rc" -eq 0 ]; then ok "is_crash: command-not-found IS a crash when the cmd class is named"; else no "is_crash: cmd class (rc=$rc)"; fi
mutant_is_crash 'awk: cmd. line:1: fatal' bash awk; rc=$?
if [ "$rc" -eq 0 ]; then ok "is_crash: awk diagnostic is a crash when the awk class is named"; else no "is_crash: awk class (rc=$rc)"; fi
mutant_is_crash 'unbound variable' bash nosuchclass 2>/dev/null; rc=$?
if [ "$rc" -eq 2 ]; then ok "is_crash: an unknown class is rc 2, never a quiet 'not a crash'"; else no "is_crash: unknown class (rc=$rc)"; fi

# T19 - python-SUT tooth kit (#2053 WU1): mutant_py_crash_strict / mutant_py_stage / mutant_py_stage_control / mutant_py_tooth.
# A fake SUT tree whose "suite" scripts implement the --teeth-child contract; the verdict depends on the mutated module's text,
# so the cases are deterministic. self-good bites on BAD, self-blunt never bites, self-crash bites WITH a traceback, self-keyerr
# bites with a legitimate exception name in its FAIL text.
PYT="$TMP/pyt"; mkdir -p "$PYT/tests" "$PYT/lib"
printf 'x = 1\n' > "$PYT/lib/fake.py"; printf 'y = 2\n' > "$PYT/top.py"
cat > "$PYT/tests/self-good.sh" <<'SH'
#!/usr/bin/env bash
[ "${1:-}" = --teeth-child ] || exit 9
[ -f "${2:-}" ] || exit 2
echo "TEETH-CHILD: SUT=$2"
if grep -q BAD "$2"; then echo "  FAIL  F-1: broke"; echo "== 0 passed · 1 failed =="; exit 1; fi
echo "== 1 passed · 0 failed =="
SH
printf '#!/usr/bin/env bash\necho "TEETH-CHILD: SUT=$2"; echo "== 1 passed · 0 failed =="\n' > "$PYT/tests/self-blunt.sh"
printf '#!/usr/bin/env bash\nbash "$(dirname "$0")/self-good.sh" "$@"; rc=$?; grep -q BAD "$2" && echo "Traceback (most recent call last):"; exit $rc\n' > "$PYT/tests/self-crash.sh"
sed "s/F-1: broke/F-1: KeyError: x/" "$PYT/tests/self-good.sh" > "$PYT/tests/self-keyerr.sh"
# str(e) forms: a suite that prints `nok(label, str(e))` drops the class, so a NameError reads "name 'x' is not defined".
sed "s/F-1: broke/F-1: name 'x' is not defined/" "$PYT/tests/self-good.sh" > "$PYT/tests/self-nameerr.sh"
# control fixtures: a clean child with no banner, and a clean child that prints a Traceback while reporting 0 failed.
printf '#!/usr/bin/env bash\necho "== 1 passed · 0 failed =="\n' > "$PYT/tests/self-nobanner.sh"
printf '#!/usr/bin/env bash\necho "TEETH-CHILD: SUT=$2"; echo "Traceback (most recent call last):"; echo "== 1 passed · 0 failed =="\n' > "$PYT/tests/self-cleancrash.sh"
pyt(){  # pyt <self-script> <label> <old> <new> <bad-has> [crash-re] -> helper output + RC=<rc>
  local self="$1" label="$2"; shift 2
  mkdir -p "$TMP/pymut-$label"
  mutant_py_tooth "$label" "$PYT/tests" "$PYT/tests/$self" "$TMP/pymut-$label" lib/fake.py "$@" 2>&1; echo "RC=$?"
}
res="$(pyt self-good.sh t1 'x = 1' 'x = BAD' 'FAIL  F-1: broke')"
if grep -qx 'RC=0' <<<"$res" && grep -q 'PASS  t1 \[original rc=0 → mutant rc=1\]' <<<"$res"; then ok "py tooth: a mutant that makes the named case fail is a PASS (original 0 → mutant 1)"
else no "py tooth happy path (got [$res])"; fi
res="$(pyt self-blunt.sh t2 'x = 1' 'x = BAD' 'FAIL  F-1: broke')"
if grep -qx 'RC=1' <<<"$res" && grep -q 'THEATER' <<<"$res"; then ok "py tooth: a suite that never bites is THEATER, not a pass"
else no "py tooth non-biting suite (got [$res])"; fi
res="$(pyt self-good.sh t3 'x = 99' 'x = BAD' 'FAIL  F-1: broke')"
if grep -qx 'RC=1' <<<"$res" && grep -q 'FAIL  t3: mutant build failed' <<<"$res" && grep -q 'anchor not found' <<<"$res"; then ok "py tooth: a dead mutation anchor is a FAIL naming the build, no tooth run"
else no "py tooth dead anchor (got [$res])"; fi
res="$(pyt self-good.sh t4 'x = 1' 'x = (' 'FAIL  F-1: broke')"
if grep -qx 'RC=1' <<<"$res" && grep -q 'mutant build failed' <<<"$res"; then ok "py tooth: a mutant that is not valid Python is refused at build"
else no "py tooth invalid python (got [$res])"; fi
res="$(pyt self-crash.sh t5 'x = 1' 'x = BAD' 'FAIL  F-1: broke')"
if grep -qx 'RC=1' <<<"$res" && grep -q 'mutant output still matches' <<<"$res"; then ok "py tooth: a mutant that crashes (Traceback) is THEATER even though the named case failed"
else no "py tooth strict crash filter (got [$res])"; fi
res="$(pyt self-keyerr.sh t6 'x = 1' 'x = BAD' 'FAIL  F-1: KeyError: x')"
if grep -qx 'RC=1' <<<"$res"; then ok "py tooth: a legitimate exception name in the FAIL text trips the strict default"
else no "py tooth strict default vs KeyError (got [$res])"; fi
res="$(pyt self-keyerr.sh t7 'x = 1' 'x = BAD' 'FAIL  F-1: KeyError: x' 'Traceback')"
if grep -qx 'RC=0' <<<"$res"; then ok "py tooth: a narrower per-tooth CRASH_RE lets that legitimate text through"
else no "py tooth CRASH_RE override (got [$res])"; fi
res="$(pyt self-nameerr.sh t10 'x = 1' 'x = BAD' 'FAIL  F-1')"
if grep -qx 'RC=1' <<<"$res" && grep -q 'mutant output still matches' <<<"$res"; then ok "py tooth: a NameError mutant whose suite prints only str(e) (\"is not defined\") is REFUSED even with a label-only BAD_HAS"
else no "py tooth str(e) NameError (got [$res])"; fi
res="$(pyt self-good.sh t8 'x = 1' 'x = BAD' '')"
if grep -qx 'RC=1' <<<"$res" && grep -q 'needs a BAD_HAS' <<<"$res"; then ok "py tooth: an empty BAD_HAS is refused (a tooth with no named label proves nothing)"
else no "py tooth empty BAD_HAS (got [$res])"; fi
res="$(pyt self-good.sh t9 'x = 1' 'x = BAD' 'FAIL  F-9: never printed')"
if grep -qx 'RC=1' <<<"$res" && grep -q 'mutant output lacks' <<<"$res"; then ok "py tooth: the NAMED label must appear - a different failure is not a bite"
else no "py tooth wrong label (got [$res])"; fi
# the mutant file is staged: the live module and the staged top-level module are untouched / present
if grep -qx 'x = 1' "$PYT/lib/fake.py" && [ -f "$TMP/pymut-t1/t1/top.py" ] && grep -q 'x = BAD' "$TMP/pymut-t1/t1/lib/fake.py"; then ok "py stage: the live module is untouched, top-level modules are staged, the mutant lands in the staged lib/"
else no "py stage layout"; fi
mkdir -p "$TMP/pynolib/tests"
mutant_py_stage "$TMP/pynolib/tests" "$TMP/pynolib-out" 2>/dev/null; rc=$?
if [ "$rc" -eq 1 ]; then ok "py stage: a tree with no lib/*.py is rc 1, never an empty staged tree"; else no "py stage no lib (rc=$rc)"; fi
mkdir -p "$TMP/pymut-ctl"
res="$(mutant_py_stage_control ctl "$PYT/tests" "$PYT/tests/self-good.sh" "$TMP/pymut-ctl" lib/fake.py 2>&1)"; rc=$?
if [ "$rc" -eq 0 ] && grep -q 'PASS  ctl' <<<"$res"; then ok "py control: the unmutated staged tree passes (rc 0, banner, 0 failed)"; else no "py control happy (rc=$rc $res)"; fi
printf 'x = BAD\n' > "$PYT/lib/fake.py"   # the live module now makes the suites fail: the control must refuse it
mkdir -p "$TMP/pymut-ctl3"
res3="$(mutant_py_stage_control ctl "$PYT/tests" "$PYT/tests/self-good.sh" "$TMP/pymut-ctl3" lib/fake.py 2>&1)"; rc3=$?
printf 'x = 1\n' > "$PYT/lib/fake.py"
if [ "$rc3" -eq 1 ] && grep -q 'FAIL  ctl' <<<"$res3"; then ok "py control: a staged tree whose unmutated child fails is a FAIL (staging gap / broken SUT)"; else no "py control failing child (rc=$rc3 $res3)"; fi
mkdir -p "$TMP/pymut-ctl4" "$TMP/pymut-ctl5"
res4="$(mutant_py_stage_control ctl "$PYT/tests" "$PYT/tests/self-nobanner.sh" "$TMP/pymut-ctl4" lib/fake.py 2>&1)"; rc4=$?
if [ "$rc4" -eq 1 ] && grep -q 'FAIL  ctl' <<<"$res4"; then ok "py control: a clean child that prints no TEETH-CHILD banner fails the control (the SUT was not argument-selected)"; else no "py control no banner (rc=$rc4 $res4)"; fi
res5="$(mutant_py_stage_control ctl "$PYT/tests" "$PYT/tests/self-cleancrash.sh" "$TMP/pymut-ctl5" lib/fake.py 2>&1)"; rc5=$?
if [ "$rc5" -eq 1 ] && grep -q 'FAIL  ctl' <<<"$res5"; then ok "py control: a clean child that prints a Traceback while reporting 0 failed fails the control"; else no "py control clean crash (rc=$rc5 $res5)"; fi
res="$(bash -c '. "$1"; mutant_py_crash_strict' _ "$LIB")"
mmiss=""; for c in "name 'x' is not defined" "No module named 'x'" "cannot import name 'y'" "object has no attribute 'z'" "'NoneType' object is not callable" "takes 1 positional argument" "unexpected keyword argument 'k'" "invalid syntax"; do grep -qE "$res" <<<"$c" || mmiss="$mmiss [$c]"; done
if [ -z "$mmiss" ]; then ok "py crash_strict: matches the str(e) message forms (class dropped by nok(label, str(e)))"; else no "py crash_strict message forms miss:$mmiss"; fi
miss=""; for c in Traceback ImportError ModuleNotFoundError SyntaxError IndentationError NameError AttributeError TypeError KeyError UnboundLocalError; do grep -qE "$res" <<<"$c" || miss="$miss $c"; done
if [ -z "$miss" ]; then ok "py crash_strict: matches every named exception class"; else no "py crash_strict misses:$miss"; fi
resnt="$(bash -c '. "$1"; mutant_py_crash_strict --no-tb' _ "$LIB")"
ntmiss=""; for c in ImportError ModuleNotFoundError SyntaxError IndentationError NameError AttributeError TypeError KeyError UnboundLocalError "name 'x' is not defined" "No module named 'x'" "cannot import name 'y'" "object has no attribute 'z'" "'NoneType' object is not callable" "takes 1 positional argument" "unexpected keyword argument 'k'" "invalid syntax" "referenced before assignment" "unsupported operand" "not supported between" "list index out of range" "missing 2 required"; do grep -qE "$resnt" <<<"$c" || ntmiss="$ntmiss [$c]"; done
if [ -z "$ntmiss" ] && ! grep -qE "$resnt" <<<"Traceback (most recent call last):"; then ok "py crash_strict --no-tb: drops only the bare Traceback token, keeps every class and message form"; else no "py crash_strict --no-tb (miss:$ntmiss)"; fi

# The section switch itself (whole-suite runs only): a partial run is never a pass, a bad value never a run.
if [ "$SECTION" = all ]; then
  sw_err="$(MUTANT_T_SECTION=none bash "$HERE/mutant.test.sh" 2>&1 >/dev/null)"; sw_rc=$?
  MUTANT_T_SECTION=bogus bash "$HERE/mutant.test.sh" >/dev/null 2>&1; sw_rc2=$?
  MUTANT_T_SECTION=state bash "$HERE/mutant.test.sh" --prove-teeth >/dev/null 2>&1; sw_rc3=$?
  if [ "$sw_rc" -eq 3 ] && [[ "$sw_err" == *PARTIAL* ]] && [ "$sw_rc2" -eq 2 ] && [ "$sw_rc3" -eq 2 ]; then
    ok "section switch: a partial run exits 3 and says PARTIAL; an unknown section or --prove-teeth with one exits 2"
  else no "section switch (partial rc=$sw_rc err=[$sw_err]; unknown rc=$sw_rc2; with --prove-teeth rc=$sw_rc3)"; fi
fi

# --- teeth: mutate the HELPER (built with the helper) and require the specific case to go red ---
if [ "${1:-}" = "--prove-teeth" ]; then
  SELFTEST="$HERE/mutant.test.sh"
  # teeth_case <name> <sed-script> <expected FAIL substring>
  teeth_case(){
    local name="$1" script="$2" needle="$3" m="$TMP/helper-$1.sh" res sec=core
    if ! mutant_sed "$LIB" "$m" "$script" 2>"$TMP/helper-$name.err"; then
      no "teeth $name: could not build a valid helper mutant ($(cat "$TMP/helper-$name.err"))"; return
    fi
    case "$needle" in "state: "*) sec=state ;; esac   # the child runs only the section the named case lives in
    res="$(MUTANT_T_SECTION="$sec" MUTANT_LIB="$m" bash "$SELFTEST" 2>&1)"
    if grep -qF "  FAIL  $needle" <<<"$res"; then
      ok "teeth $name: mutated helper turns the named case red"
    else no "teeth $name: mutated helper did NOT fail case [$needle] — check is THEATER"; fi
  }
  echo "-- teeth: helper mutants (each must fail the specific case, not just any case) --"
  teeth_case identical '/SENTINEL-IDENTICAL-CHECK/,+3s/return 4/:/' \
    "no-match: byte-identical mutant is refused"
  teeth_case empty '/SENTINEL-EMPTY-CHECK/,+3s/return 3/:/' \
    "empty: a mutant that deletes everything is refused"
  teeth_case syntax '/SENTINEL-SYNTAX-CHECK/,+6s/return 5/:/' \
    "syntax: mutant that is not valid bash is refused"
  teeth_case livetree '/SENTINEL-LIVE-TREE-CHECK/,+5s/_mutant_under "\$real_out" "\$live"/false/' \
    "placement: OUT at live-repo/LIVE.MUTANT.sh is refused"
  teeth_case ignoreexempt '/SENTINEL-LIVE-TREE-CHECK/,+5s/&& ! _mutant_git "\$live" check-ignore -q -- "\$real_out\/\$_MUTANT_R" 2>\/dev\/null;/\&\& true;/' \
    "placement: TMPDIR inside a repo — git-ignored OUT was refused"
  teeth_case ignoreall '/SENTINEL-LIVE-TREE-CHECK/,+5s/&& ! _mutant_git "\$live" check-ignore -q -- "\$real_out\/\$_MUTANT_R" 2>\/dev\/null;/\&\& false;/' \
    "placement: TMPDIR inside a repo — un-ignored OUT in the same repo is still refused"
  teeth_case gitenv 's/env -u GIT_DIR -u GIT_WORK_TREE -u GIT_COMMON_DIR git/git/' \
    "placement: inherited GIT_DIR/GIT_WORK_TREE are ignored"
  teeth_case tmproot '/SENTINEL-TMPROOT-CHECK/,+1s/! _mutant_under "\$real_out" "\$real_root"/false/' \
    "placement: OUT outside MUTANT_TMPROOT is refused"
  teeth_case symlink '/SENTINEL-SYMLINK-CHECK/,+3s/return 9/:/' \
    "placement: OUT that is a symlink to another file is refused"
  teeth_case missingdir 's/_mutant_refuse "OUT directory .* does not exist"; return 8/:/' \
    "placement: OUT in a missing directory"
  teeth_case sedorig '/SENTINEL-SED-ORIG-CHECK/,+3s/return 2/:/' \
    "absent original: refused (rc 2, says not a readable file)"
  teeth_case verifyorig '/SENTINEL-VERIFY-ORIG-CHECK/,+3s/return 2/:/' \
    "verify: absent original is refused (rc 2, says not a readable file)"
  teeth_case notproduced '/SENTINEL-NOT-PRODUCED-CHECK/,+3s/return 2/:/' \
    "verify: mutant that was never produced is refused (rc 2, says was not produced)"
  teeth_case sedfail '/SENTINEL-SED-FAIL-CHECK/,+3s/return 6/:/' \
    "sed failure: refused (rc 6, says sed failed)"
  teeth_case selfoverwrite '/SENTINEL-SELF-CHECK/,+3s/return 7/:/' \
    "self-overwrite: OUT equal to the original path is refused"
  # answers remembered between calls (#2938): each mutant makes the helper trust something it must re-check,
  # or stops it remembering at all
  if command -v git >/dev/null 2>&1; then
  teeth_case memolivekey 's/\[ "\${_MUTANT_LR_K\[i\]}" = "\$odir" \] || continue/:/' \
    "state: plain, original in the second plain tree, OUT in the first is accepted"
  teeth_case memolivesig '/SENTINEL-LIVE-ROOT-REUSE/,+1s/if \[ "\${_MUTANT_LR_S\[i\]}" = "\$sig" \]; then/if true; then/' \
    "state: late repo, refused once a repository exists above the original"
  teeth_case memosigdotgit '/SENTINEL-SIG-DOTGIT/,+1s/if \[ -e "\$g" \] || \[ -L "\$g" \]; then/if false; then/' \
    "state: late repo, refused once a repository exists above the original"
  teeth_case memosigdir '/SENTINEL-SIG-DOTGIT/,+4{/HEAD/d}' \
    "state: late repo, refused once that .git directory is initialised"
  teeth_case memosigfile '/SENTINEL-SIG-DOTGIT/,+3s/s="\${s}f=\$x"/s="${s}f"/' \
    "state: late repo, refused once that .git file names a repository"
  teeth_case memosigbare 's/then s="\$s\$a:bare;"; fi$/then :; fi/' \
    "state: late repo, a bare repository in the original's directory hides the work tree above"
  teeth_case memosigpath '/SENTINEL-SIG-ENV/,+1s/for n in PATH HOME/for n in HOME/' \
    "state: env, a failing git on PATH narrows the live tree"
  teeth_case memosiggit '/SENTINEL-SIG-ENV/,+1s/ "\${!GIT_@}"; do/; do/' \
    "state: env, GIT_CEILING_DIRECTORIES hiding the repository narrows the live tree"
  teeth_case memosigexport '/SENTINEL-SIG-ENV/,+2s/eval "x=\\\${\$n@a}"/x=""/' \
    "state: env, exporting GIT_CEILING_DIRECTORIES with the same value narrows the live tree"
  if own "$ST/h-none" "$ST/h-none" git -C "$RA" rev-parse --show-toplevel >/dev/null 2>&1; then
    ok "teeth memosighome/memosigxdg: SKIP — this git ignores GIT_TEST_ASSUME_DIFFERENT_OWNER (same check as the cases)"
  else
    teeth_case memosighome '/SENTINEL-SIG-ENV/,+1s/for n in PATH HOME XDG/for n in PATH XDG/' \
      "state: env, another HOME that does not trust it narrows the live tree"
    teeth_case memosigxdg '/SENTINEL-SIG-ENV/,+1s/ XDG_CONFIG_HOME "/ "/' \
      "state: env, an XDG_CONFIG_HOME whose config trusts it makes it the live tree again"
  fi
  teeth_case memophysef '/SENTINEL-PHYSDIR-REUSE/,+1s/if \[ "\$d" -ef "\$v" \] && /if /' \
    "state: link, the same OUT is refused once the link leads into the live tree"
  teeth_case memophyslink '/SENTINEL-PHYSDIR-REUSE/,+1s/ && _mutant_no_link "\$v"; then/; then/' \
    "state: replaced, refused once the directory of OUT itself is a link into the live tree"
  teeth_case memophyswalk '/^_mutant_no_link/,/^}/s/\[ ! -L "\$pre" \] || return 1/[ ! -L "$1" ] || return 1/' \
    "state: replaced, refused once an ANCESTOR of OUT is a link into the live tree"
  teeth_case memorelative '/SENTINEL-PHYSDIR-ABSOLUTE-ONLY/,+1s/ || \[ "\${d#\/}" = "\$d" \]; then/; then/' \
    "state: cd, the same relative OUT is resolved by cd again once CDPATH is set"
  teeth_case memoprimeloud '/SENTINEL-CHAIN-PRIME/,+1s/_mutant_prime "\$orig" "\$out"/_mutant_check_out "$orig" "$out"/' \
    "state: chain, a refused placement"
  teeth_case memoprimechain '/SENTINEL-CHAIN-PRIME/,+1s/_mutant_prime "\$orig" "\$out"/:/' \
    "state: cost, git lookups with answers remembered"
  teeth_case memoprimebuilt '/SENTINEL-BUILT-PRIME/,+1s/_mutant_prime "\$orig" "\$out"/:/' \
    "state: cost, git lookups with answers remembered"
  teeth_case memonever '/SENTINEL-LIVE-ROOT-REUSE/,+1s/if \[ "\${_MUTANT_LR_S\[i\]}" = "\$sig" \]; then/if false; then/' \
    "state: cost, git lookups with answers remembered"
  teeth_case memoknob '/SENTINEL-MEMO-OFF/,+1s/_MUTANT_MEMO=""/:/' \
    "state: cost, MUTANT_NO_MEMO=1"
  teeth_case memooffpath '/SENTINEL-PHYSDIR-ABSOLUTE-ONLY/,+2s/_MUTANT_R="\$(cd -P -- "\$d" 2>\/dev\/null && pwd -P)"; return$/_MUTANT_R="$d"; return 0/' \
    "state: cost, MUTANT_NO_MEMO=1"
  teeth_case memofull '/SENTINEL-LIVE-ROOT-FULL/,+1s/ _MUTANT_LR_V=("\$_MUTANT_R"); fi/ fi/' \
    "state: many, eighteen directories in one shell"
  teeth_case formdirname '/^_mutant_dirname_v/,/^}/{/^  case /{n;s/^  while .*$/  :/}}' \
    "state: form, OUT in a missing directory names that directory"
  teeth_case formtrailing '/^_mutant_dirname_v/,/^}/{/^  local p=/{n;s/^  while .*$/  :/}}' \
    "state: form, a trailing slash on OUT is a mutant that was not produced"
  teeth_case formroot 's/_MUTANT_R="\${p:-\/}"; _mutant_strip_nl_v/_MUTANT_R="$p"; _mutant_strip_nl_v/' \
    "state: form, OUT directly under / is outside the temp root"
  teeth_case formbasename '/^_mutant_basename_v/,/^}/s/p="\${p##\*\/}"/p=x/' \
    "state: form, a file NAME git ignores is exempt from the live-tree refusal"
  else
    ok "teeth memo*/form*: SKIP — no git on PATH (same check as the state cases)"
  fi
  if [ "$UNR_TESTABLE" -eq 1 ]; then
    teeth_case unreadable '/^mutant_sed/,/^}/s/ || \[ ! -r "\$orig" \]//' \
      "unreadable original: mutant_sed refuses"
    teeth_case unreadablever '/^mutant_verify/,/^}/s/ || \[ ! -r "\$orig" \]//' \
      "unreadable original: mutant_verify refuses"
  else
    ok "teeth unreadable/unreadablever: SKIP — chmod 000 is still readable here (same check as T14)"
  fi
  teeth_case debugon 's/if \[ -n "\${MUTANT_TOOTH_DEBUG:-}" \]; then/if true; then/' \
    "tooth debug: unset prints nothing on stderr"
  teeth_case debugstdout '/^_mutant_debug()/s/ >&2//' \
    "tooth debug: stdout is byte-identical"
  teeth_case debugquiet '/^_mutant_debug()/s/printf .*$/:; }/' \
    "tooth debug: set prints mutant path, both rcs and run output to stderr"
  # mutant_chain / mutant_built / mutant_tooth (#1299)
  teeth_case chaindead '/SENTINEL-CHAIN-DEAD-STAGE/,+1s/cmp -s - "\$orig"/false/' \
    "chain: dead last stage"
  teeth_case chaindeadrc 's/return 10/return 1/' \
    "chain: dead first stage"
  teeth_case chainnostage '/given no sed stage/s/return 1/:/' \
    "chain: zero stages"
  teeth_case chainrc '/^mutant_chain/,/^}/s/return "\$rc"/return 1/' \
    "chain: syntax-broken"
  teeth_case builtsilent '/^mutant_built/,/^}/s/-ne 0/-eq 0/' \
    "built: accepted"
  teeth_case toothbadrc '/SENTINEL-TOOTH-BADRC/,+1s/\[ "\$mrc_a" = "\$brc" \] ||/:/' \
    "tooth: crash"
  teeth_case toothgoodrc 's/^  \[ "\$grc_a" = "\$grc" \] || why=.*$/  :/' \
    "tooth: original rc"
  teeth_case toothghas '/SENTINEL-TOOTH-PATTERNS/,+3s/\[ -n "\$ghas" \]/false/' \
    "tooth opt: good-has-false"
  teeth_case toothglack '/SENTINEL-TOOTH-PATTERNS/,+3s/\[ -n "\$glack" \]/false/' \
    "tooth opt: good-lacks-false"
  teeth_case toothbhas '/SENTINEL-TOOTH-BADRC/,+3s/\[ -n "\$bhas" \]/false/' \
    "tooth opt: bad-has-false"
  teeth_case toothblack '/SENTINEL-TOOTH-BADRC/,+3s/\[ -n "\$black" \]/false/' \
    "tooth opt: bad-lacks-false"
  teeth_case toothicase 's/gi="-i"/gi=""/' \
    "tooth: icase has"
  teeth_case toothnondisc '/SENTINEL-TOOTH-NONDISCRIMINATING/,+3s/return 1/:/' \
    "tooth: non-discriminating"
  teeth_case toothoption '/bad option/s/return 1 ;;/: ;;/' \
    "tooth: unknown option"
  teeth_case toothnodash '/missing the "--"/s/return 1 ;;/: ;;/' \
    "tooth: missing --"
  teeth_case toothnoargv '/has no ARGV/s/return 1;/:;/' \
    "tooth: empty ARGV"
  teeth_case toothnoorig '/has no original/s/return 1;/:;/' \
    "tooth: no original"
  teeth_case toothabsent '/mutant file absent/s/return 1;/:;/' \
    "tooth: absent mutant"
  teeth_case toothdefault 's/orig="\${SUT:-}"/orig=""/' \
    "tooth: exact rc"
  teeth_case toothsubst 's/@SUT@\/"\$orig"/@SUT@\/"$mut"/' \
    "tooth: @SUT@ substitution"
  # mutant_cleanup_register / mutant_py_replace / mutant_or_count (#1576). Needles are the FAIL-side
  # text of the case, which differs from its PASS-side text.
  teeth_case cleanuprm '/^_mutant_cleanup_run/,/^}/s/rm -rf -- "\$p"/:/' \
    "cleanup: registered paths removed at exit"
  teeth_case cleanupchain 's/\${cmd:+; \$cmd}//' \
    "cleanup: a pre-existing EXIT trap is chained"
  teeth_case cleanuponce 's/\*_mutant_cleanup_run\*) ;;/*_NEVER_MATCHES_*) ;;/' \
    "cleanup: trap installed once"
  teeth_case cleanupheal 's/^  prev="\$(trap -p EXIT)"$/  prev="$(trap -p EXIT)"; [ "${#_MUTANT_CLEANUP_PATHS[@]}" -le 1 ] || prev=_mutant_cleanup_run/' \
    "cleanup: re-chain after the suite replaced the trap"
  teeth_case cleanuprel 's/if \[ "\${p#\/}" = "\$p" \] || /if /' \
    "cleanup: empty/relative refusal"
  teeth_case cleanupslash 's/ || \[ "\$p" = \/ \]; then/; then/' \
    "cleanup: / refusal"
  teeth_case cleanupstatus 's/(exit \\"\\\$__mrc\\")/:/' \
    "cleanup: exit status seen by a chained trap"
  teeth_case countshadowrc 's/_moc_rc/rc/g' \
    "count-once: counter named rc shadowed"
  teeth_case countshadowname 's/_moc_name/counter/g' \
    "count-once: counter named counter shadowed"
  teeth_case countreserved 's/ || \[\[ "\$_moc_name" == _moc_\* \]\]//' \
    "count-once: reserved counter name"
  teeth_case pyrefusestdout '/^mutant_py_replace/,/^}/s/_mutant_check_out "\$orig" "\$out" || return 3/_mutant_check_out "$orig" "$out" 2>\&1 || return 3/' \
    "py_replace: refusal leaked to stdout"
  teeth_case pyanchor '/anchor not found/s/return 2/:/' \
    "py_replace: absent anchor is rc 2"
  teeth_case pyempty '/empty anchor/s/return 2/:/' \
    "py_replace: empty anchor is rc 2"
  teeth_case pyorig '/^mutant_py_replace/,/^}/s/if \[ ! -f "\$orig" \] || \[ ! -r "\$orig" \]; then/if false; then/' \
    "py_replace: absent original is rc 2"
  teeth_case pyidentical '/OLD and NEW are identical/s/return 3/:/' \
    "py_replace: OLD == NEW is rc 3"
  teeth_case pycompile '/SENTINEL-PY-COMPILE/,+2s/return 3/:/' \
    "py_replace: a mutant that is not valid Python is rc 3"
  teeth_case pyrm '/SENTINEL-PY-COMPILE/,+2s/rm -f -- "\$out"; //' \
    "py_replace: invalid-Python mutant still exists"
  teeth_case pysymlink '/^mutant_py_replace/,/^}/s/^  _mutant_check_out .*$/  :/' \
    "py_replace: wrote through the symlink"
  teeth_case pyself '/^mutant_py_replace/,/^}/s/if \[ "\$orig" -ef "\$out" \]; then/if false; then/' \
    "py_replace: OUT equal to ORIG is rc 3"
  teeth_case countonce '/SENTINEL-COUNT-ONCE/,+1s/+ 1/+ 2/' \
    "count-once: dead stage"
  teeth_case countalways 's/if \[ "\$_moc_rc" -ne 0 \]; then printf -v/if true; then printf -v/' \
    "count-once: success counted"
  teeth_case countrc '/^mutant_or_count/,/^}/s/return "\$_moc_rc"/return 0/' \
    "count-once: dead stage"
  teeth_case countname 's|\^\[A-Za-z_\]\[A-Za-z0-9_\]\*\$|^.*$|' \
    "count-once: invalid counter name"
  teeth_case countnum 's|=~ \^\[0-9\]+\$ \]\]|=~ ^.*$ ]]|' \
    "count-once: non-numeric counter"
  teeth_case countchain 's/mutant_or_count "\${1:-}" mutant_chain "\${@:2}"/mutant_chain "${@:2}"/' \
    "count-once: dead stage"
  teeth_case countbuilt 's/mutant_or_count "\${1:-}" mutant_built "\${@:2}"/mutant_built "${@:2}"/' \
    "count-once: refused built"
  # shared bootstrap probe + crash classifier (#1576)
  teeth_case bootprobe '/^mutant_bootstrap/,/^}/s/declare -F "\$_mb_fn" >\/dev\/null 2>&1 ||/true ||/' \
    "bootstrap: missing helper"
  teeth_case bootrc '/^mutant_bootstrap/,/^}/s/"\$_mb_fn" >&2; return 2;/"$_mb_fn" >\&2; return 0;/' \
    "bootstrap: missing helper"
  teeth_case bootnone '/^mutant_bootstrap/,/^}/s/if \[ "\$#" -eq 0 \]; then/if false; then/' \
    "bootstrap: empty probe list"
  teeth_case bootname 's/did not define %s\\n/is absent %s\\n/' \
    "bootstrap: missing helper"
  teeth_case crashdefault 's/\[ "\$#" -gt 0 \] || set -- bash py/[ "$#" -gt 0 ] || set -- bash/' \
    "crash_re: default"
  teeth_case crashbash "s/syntax error|unbound variable' ;;/unbound variable' ;;/" \
    "crash_re: class bash"
  teeth_case crashimp "s/imp)  printf '%s' 'ImportError|ModuleNotFoundError'/imp)  printf '%s' 'ImportError'/" \
    "crash_re: class imp"
  teeth_case crashcmd "s/'command not found' ;;/'command not found ' ;;/" \
    "crash_re: class cmd"
  teeth_case crashawk "s/'awk: ' ;;/'awk:' ;;/" \
    "crash_re: class awk"
  teeth_case crashorder 's/_mc_re="\${_mc_re:+\$_mc_re|}\$_mc_part"/_mc_re="${_mc_part}${_mc_re:+|$_mc_re}"/' \
    "crash_re: composition order"
  teeth_case crashunknown '/^mutant_crash_re/,/^}/s/return 2; }$/continue; }/' \
    "crash_re: unknown class"
  teeth_case crashrc2 '/^mutant_is_crash/,/^}/s/ || return 2$/ || :/' \
    "is_crash: unknown class"
  teeth_case crashgrep 's/grep -qE -- "\$_mi_re" <<<"\$_mi_text"/grep -qE -- "$_mi_re" <<<""/' \
    "is_crash: bash signature"
  # python-SUT tooth kit (#2053 WU1)
  teeth_case pycrash "s/|KeyError|/|/" \
    "py crash_strict misses"
  teeth_case pymsg "s/|is not defined|/|/" \
    "py tooth str(e) NameError"
  teeth_case pybanner '/SENTINEL-PY-CONTROL/,+1s/ && grep -qF "TEETH-CHILD: SUT=\$mut\/clean\/\$rel" <<<"\$out"//' \
    "py control no banner"
  teeth_case pycleancrash '/SENTINEL-PY-CONTROL/,+2s/ *&& ! grep -qE "\$(mutant_py_crash_strict)" <<<"\$out"; then/; then/' \
    "py control clean crash"
  teeth_case pystage '/SENTINEL-PY-STAGE-LIB/,+1s/2>\/dev\/null || return 1/2>\/dev\/null || true/' \
    "py stage no lib"
  teeth_case pytop 's/^  cp "\$here\/\.\.\/"\*\.py "\$dest\/" 2>\/dev\/null || true.*/  :/' \
    "py stage layout"
  teeth_case pycontrol '/SENTINEL-PY-CONTROL/{n;N;s/.*/  if true; then/}' \
    "py control failing child"
  teeth_case pyreplace '/SENTINEL-PY-REPLACE/,+1s/^  if ! err=\(.*\); then$/  err=\1; if false; then/' \
    "py tooth dead anchor"
  teeth_case pybadhas 's/\[ -n "\$bad" \] ||/true ||/' \
    "py tooth empty BAD_HAS"
  teeth_case pynotb 's/\[ "\${1:-}" = "--no-tb" \] \&\& _tb=""/:/' \
    "py crash_strict --no-tb"
  teeth_case pycrashdef "s/crash=\"\\\$(mutant_py_crash_strict)\"/crash='NEVER_MATCHES_xyz'/" \
    "py tooth strict crash filter"
  teeth_case pyrc 's/mutant_tooth "\$label" 0 1 "\$mut\/\$label\/\$rel"/mutant_tooth "$label" 0 0 "$mut\/$label\/$rel"/' \
    "py tooth happy path"
  teeth_case pylabel 's/--bad-has "\$bad" --bad-lacks/--bad-lacks/' \
    "py tooth wrong label"
fi

finish
