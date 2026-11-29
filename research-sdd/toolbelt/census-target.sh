#!/usr/bin/env bash
# Ported to Go: `rsdd corpus census`. Compatibility shim (removed in phase 8, kit issue #2270).
# census-target.sh — file-type histogram over ALL files in a research target (BOOTSTRAP mandatory step a2,
# METHODOLOGY §6). Run BEFORE building the coverage matrix: a matrix built from what you already noticed cannot
# surface what you never looked at. A type with >= N files or >= M MB aggregate is starred (*) and must be CLAIMED
# by a gap of the backlog or DISMISSED in RESEARCH-STATE '## Dismissed file types'.
# Usage:  census-target.sh <target-path> [--threshold-count N] [--threshold-mb M] [--state <RESEARCH-STATE.md>]
# --state cross-checks every starred type against '## Gap-backlog' and '## Dismissed file types' (kit #965): one typed
#         `Audit cross-check:` line, OK | WARNING | NO-STARRED | INHERITED | DEGRADED | not run. WARN-only.
# Exit:   0 = ok (information tool; the audit obligation is on the researcher) · 2 = bad args.
# The rules and the declared differences from the pre-port script are in rsdd/internal/corpus/census (package doc).
# RSDD-SELF-DIR (kit #1675): own directory from BASH_SOURCE with symlinks followed - never $0 or the caller's cwd.
_rsdd_s="${BASH_SOURCE[0]}"; _rsdd_n=0
while [ -L "$_rsdd_s" ] && [ "$_rsdd_n" -lt 40 ]; do _rsdd_n=$((_rsdd_n + 1)); _rsdd_t="$(readlink -- "$_rsdd_s")" || break; case "$_rsdd_t" in /*) _rsdd_s="$_rsdd_t" ;; *) _rsdd_s="$(dirname -- "$_rsdd_s")/$_rsdd_t" ;; esac; done
if [ -L "$_rsdd_s" ]; then echo "${0##*/}: degraded: self-dir symlink resolution incomplete (hop limit or readlink failure) at $_rsdd_s" >&2; fi
_RSDD_SELF="$(CDPATH='' cd -- "$(dirname -- "$_rsdd_s")" && pwd -P)"; unset _rsdd_s _rsdd_n _rsdd_t
. "$_RSDD_SELF/lib/rsdd-exec.sh" 2>/dev/null || { printf 'degraded: rsdd-unavailable — rsdd-exec.sh missing beside %s\n' "$0" >&2; exit 2; }   # SENTINEL-RSDD-EXEC-GUARD
rsdd_exec corpus census "$@"
