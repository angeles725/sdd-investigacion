# install-port-plan — port `research-sdd/install/` to Go (epic #2270, T8)

Written 2026-11-29 from `origin/main` 9370e947, worktree `port-install`, branch `feat/rsdd-install-port`.
Earlier plan of record: `odd/tasks/install-trio-go.md` (slices S0–S9, 2026-11-06). This plan keeps its Go layout
and its failure-mode list, and re-cuts the slices into port units that each end in a shim commit.
Line numbers cite the scripts at sha256 `3efa258b…` (adapters.sh), `5580b842…` (research-sdd-install.sh),
`e43657b3…` (install.sh); the first two are byte-identical to the frozen copies on main.

## 1. Inventory — what the three scripts do

### 1.1 `install/adapters.sh` (351 lines, sourced, never executed)

| Symbol | Lines | What it does | Effects |
|---|---|---|---|
| `RESEARCH_SDD_HARNESSES` | 23 | registration order `claude pi gentle-shell` | none |
| 12 `_RSDD_*` associative arrays | 27–135 | the adapter table: config root rel, prompt file name, prompt strategy, slash support, manual-sweep doc, prompt template rel, extension support + source, skill source, agents source, model-profiles support, default profile | none |
| `rsdd_field <h> <field> [home]` | 139–186 | the one accessor (19 fields). pi only, and only when `<home>` equals `$HOME`: `GENTLE_PI_AGENT_HOME`, then `PI_CODING_AGENT_DIR` replaces the config root; a value that is not an absolute path other than `/` is `rc 2` plus one stderr line PER CALL | reads env |
| `rsdd_render_prompt_template` | 192–204 | the slash-command template body (9 lines, embeds the absolute skill path) | none |
| `rsdd_valid_profile <p> <kit>` | 211–224 | `claude`, or `^[a-z0-9_-]+$` and `<kit>/profiles/<p>.slots.md` exists | stat |
| `rsdd_list_profiles <kit>` | 228–239 | `claude` + every `profiles/*.slots.md` basename (glob order) | readdir |
| `rsdd_resolve_profile <h> [flag]` | 248–257 | `flag` > `$RESEARCH_SDD_PROFILE` > table default; prints `<profile>:<source>` | reads env |
| `rsdd_render_section <h> [home] [kit] [checkout]` | 273–351 | the launcher block between the two markers: skill path, `Kit path:` (tilde form under home), optional `Kit checkout:` + rule, the manual-sweep block (two wordings: extension hooks or none) | none |

### 1.2 `install/research-sdd-install.sh` (1729 lines)

| Function | Lines | What it does | Effects |
|---|---|---|---|
| header + `usage` | 1–149 | help text between `# HELP-START` / `# HELP-END`, self-dir idiom, `KIT` = physical parent, sources adapters.sh | none |
| `emit_section` | 152 | prefixes a block with `  | ` | none |
| `_rsdd_write_back` | 156–165 | writes a temp file back: through a symlink (`cat >`), else `mv -f` | write, rename |
| `_rsdd_append_section` | 172–180 | one blank-line separator, none for an empty file | write temp |
| `_rsdd_splice_file` | 193–233 | THE marked-section splice: plan line, `mkdir -p`, `mktemp`, awk removes the first well-formed pair, orphan start is kept + warned, append, write back | mkdir, temp in `$TMPDIR`, write to the prompt file |
| `_surface__markdown_sections` | 241–247 | renders the section and splices it with the HTML markers | as above |
| `_rsdd_realpath_m` | 254–257 | `python3 os.path.realpath` (rc 2 without python3) | process |
| `_rsdd_unrecorded_files` | 268–283 | regular files of the render dir the bundle record does not name or whose hash changed | find, hash |
| `_rsdd_guard_unrecorded` | 288–331 | refuses a re-install over unrecorded files; `--backup-unrecorded` moves them to `research-sdd/backups/unrecorded-<profile>-<UTC>/` | mkdir, mv, `date -u` |
| `_rsdd_clean_profile_dir` | 348–378 | three containment checks, then `rm -rf` of the resolved render dir | **rm -rf** |
| `_rsdd_link_missing_entries` | 385–397 | symlinks kit entries into the render dir | ln -s |
| `_rsdd_complete_profile_render` | 410–427 | top level + `skills/*` + `skills/research-sdd/*` completed into a full kit view | mkdir, ln -s |
| `_rsdd_sha256_file` / `_rsdd_sha256_stdin` / `_rsdd_have_sha256` | 432–446, 647–665 | sha256sum, shasum, python3 chain | processes |
| `_rsdd_marker_field` | 449–453 | one `field=value` line of a marker (all matching lines) | read |
| `_rsdd_write_marker` | 460–467 | `profile=` + `sha256=` marker, temp in `$TMPDIR` then `mv` | write |
| `_rsdd_marker_matches_deployed` | 476–482 | marker hash equals the deployed file's hash | read |
| `_rsdd_dry_skill_plan` | 498–535 | the INSTALL plan line, nine states, the blocked-profile-switch WARN | read |
| `_rsdd_deploy_skill` | 551–633 | copy with the divergence rule (up-to-date, managed overwrite, `--force-skill` backup, kept hand-edit, blocked switch), marker update, orphan render dir cleanup | cp, mkdir, backup file, marker, rm -rf (guarded) |
| `_rsdd_section_text` | 669–676 | first well-formed launcher block of a file | read |
| `_rsdd_member_hash` | 680–701 | sha256 of a member, `MISSING`, or rc 1 (unreadable) | read |
| `_rsdd_manifest` | 707–730 | members + regular files of the render dir, sorted byte-wise, `<sha>\t<rel>` | find, read |
| `_rsdd_agent_names` | 735–747 | `*.md` of the kit's agent dir, sorted; rc 1 when it should exist and does not | readdir (kit) |
| `_rsdd_print_tier_snippet` | 761–783 | the `model_profiles` snippet (printed, never written) | none |
| `_rsdd_profile_file_state` | 791–822 | state of one `subagents.json` for one agent (python3, else jq) | read, process |
| `_rsdd_verify_tier_profiles` | 829–860 | informational `verify tier-profile` lines; reads `$PWD/.pi/subagents.json` | read |
| `_rsdd_install_members` | 863–882 | member rels one install deploys | none |
| `_rsdd_apply_kept` | 885–889 | replaces a kept member's sha with the source sha | none |
| `_rsdd_write_bundle_state` | 898–918 | writes `.installed-bundle-state` (temp beside it, then `mv`) | write |
| `_rsdd_verify_kit` | 922–957 | the one kit-staleness line: `git rev-parse` / `rev-list`, never fetch; `$RESEARCH_SDD_KIT_DIR` | git (read-only) |
| `_rsdd_verify_one` | 961–1120 | one typed line per harness: absent, degraded (7 reasons), match, drift (+ annotation of a kit file written into the render dir, + `kept-hand-edit=`) | read only |
| `_rsdd_u_contained`, `_rsdd_u_report`, `_rsdd_u_remove`, `_rsdd_u_state`, `_rsdd_u_file`, `_rsdd_u_artifact`, `_rsdd_u_recsha` | 1131–1197 | uninstall primitives: containment (python3 realpath), typed line + counters, proven removal | rm -f |
| `_rsdd_u_launcher` | 1200–1258 | removes the launcher block only when its hash equals the record; removes the prompt file when nothing else is left | rewrite or rm of the prompt file |
| `_rsdd_u_profiles` | 1261–1312 | removes a render dir that holds exactly the recorded files and kit-view links | rm -rf (guarded) |
| `uninstall_one` | 1315–1388 | one harness: skill, template, extension, agents, launcher, profiles, record, `rmdir` of three installer dirs, summary | rm, rmdir |
| `install_one` | 1391–1620 | one harness: render leg (calls `toolbelt/render-profile.sh`, scratch dir in dry-run), skill deploy, launcher splice, template, agents + snippet, extension (the block is duplicated: defect 1), bundle record | everything above |
| `main` | 1622–1727 | flag loop, harness validation, mode-conflict matrix, uninstall loop, verify loop, profile resolution, install loop | none of its own |

### 1.3 `install/install.sh` (548 lines)

| Function | Lines | What it does | Effects |
|---|---|---|---|
| `have`, `apt_have`, `sudo_n` | 48–54 | probes; `sudo -n` never prompts (rc 100 = password needed) | `dpkg -s`, `sudo -n` |
| `emit_*` | 59–63 | the five status prefixes (`FAILED` goes to stderr) | none |
| `check_debian` | 69–75 | apt-get present or exit 1 | none |
| `apt_install` | 81–95 | probe, dry plan, `sudo -n apt-get install -y -q` | **sudo, apt, network** |
| `splice_marker` | 103–152 | `# research-sdd:start/end` block into `~/.bashrc`; an orphan start is refused (rc 3) — the opposite policy of the installer splice | temp in `$TMPDIR`, `mv` over `.bashrc` (severs a symlink, mode 0600: defect 3) |
| `node_ok`, `install_nodejs` | 157–203 | Node >= 20 via the NodeSource keyring | **curl, sudo gpg, sudo tee /etc/apt, apt** |
| `install_pipx` | 208–231 | apt, else `pip --user` + `ensurepath` | **sudo, apt, pip** |
| `build_bashrc_block` | 236–246 | `RESEARCH_SDD_KIT`, `RESEARCH_HOME`, PATH line | none |
| `call_install_tool` | 251–263 | runs `toolbelt/install-tool.sh <recipe>` (a Go shim today), maps 0/3/other | process |
| `phase_binary|pcap|firmware|vm|pdf|net|dotnet|latex` | 268–383 | the heavy tiers: apt package lists, install-tool recipes, NOTICE lines; `phase_pdf` builds a venv under `~/.local/share/research-sdd-tools/venv`; `phase_dotnet` downloads the Microsoft apt channel `.deb` | **sudo, apt, curl, pip, dpkg** |
| `parse_args` | 388–412 | flags; `--help` prints lines 3–17 | none |
| `main` | 417–541 | baseline packages, Node, pipx, `.bashrc` block, runs `research-sdd-install.sh --harness … --home …`, agents notice, tiers, `detect-tools.sh --quiet` + cache-file counts, summary | all of the above |

### 1.4 `install/pi/research-sdd-hooks.ts` (494 lines) — stays TypeScript (go-port.md section 3)

It calls kit scripts by path and prints the installer command in two messages (:173, :225). It changes only when
the command names change (phase 8), never in this port.

## 2. What is already Go on main

| Piece | Where | State |
|---|---|---|
| Characterization of the installer and adapters (S0a, S0a2) | `internal/install/deploy` (`*_test.go`, tag `unix && !nodiff`), frozen scripts in `testdata/legacy/install/`, 182 golden files | tests only; no production Go (`doc.go` says so) |
| Adapter table, the part skill-drift reads | `internal/verify/skilldrift.go` (`skillHarnesses`, `configRoot`, `resolveProfile`) | a private copy, checked against adapters.sh by a test |
| `install-tool.sh` | `internal/install/tool` | ported, shim merged |
| `detect-tools.sh` | `internal/install/detect_*.go` | ported, shim merged |
| Kit staleness (a different wording, with a budget) | `internal/verify/skilldrifthook.go` `measureKit` | ported for the hook |
| `render-profile.sh`, `hook-kit-resolve` | branches, not on main (`internal/install/renderprofile`, `internal/install/kitresolve`) | not redone here |

Not on main and not started: `core/harness`, `core/bundle`, every mode of `research-sdd-install.sh`, `install.sh`.

## 3. What remains

1. The adapter table and its accessor as a core package (`core/harness`).
2. The bundle engine: section text, member hash, manifest, record, verify, tier profiles, kit staleness (`core/bundle`).
3. `research-sdd-install.sh --verify` (read-only).
4. `--uninstall` (removals, proven by hash and containment).
5. Install mode: splice, artifact deploy state machine, record; then the render leg (needs `renderprofile`).
6. `adapters.sh` consumers: 8 shell suites source or copy it, `skilldrift.go` checks that it exists.
7. `install.sh` (`rsdd install setup`), then the bootstrap of go-port.md 4.8.

## 4. Effects and how the suites isolate them

| Effect | Script | Isolation today |
|---|---|---|
| Files under the harness config roots (`~/.claude`, `~/.pi/agent`, `~/.gentle-shell/agent`): skill, prompt template, extension, agents, `research-sdd/.installed-*-state`, `research-sdd/profile/<name>/` (files + symlinks into the kit), `research-sdd/backups/` | installer | every case passes `--home "$TMP/…"`; the Go harness also sets `HOME` to the scratch home and refuses to run otherwise (`world.runArgs`) |
| Splice into the SHARED prompt file (`CLAUDE.md`, `AGENTS.md`), written through a symlink | installer | scratch home |
| `rm -rf` of a render dir, `rm -f` / `rmdir` on uninstall | installer | scratch home; three containment checks in the script |
| Temp files in `$TMPDIR` (`mktemp`, `mktemp -d`) | installer, install.sh | `research-sdd-install.test.sh` exports `TMPDIR=$TMP/sut-tmpdir` and counts leftovers; the Go harness gives each world its own `tmp/` and snapshots it |
| pi agent-home override (`GENTLE_PI_AGENT_HOME`, `PI_CODING_AGENT_DIR`) | adapters | only honoured when `--home` equals `$HOME`; the suites unset or set them per case. The session exports `PI_*`: every ad-hoc run unsets them |
| `git` read-only calls on the kit checkout | installer `--verify` | `RESEARCH_SDD_KIT_DIR` points at a throwaway clone; the Go harness sets `GIT_CEILING_DIRECTORIES` and no global config |
| `python3`, `jq`, `sha256sum` children | installer | a private PATH of symlinks (`_nosha_path`, `world.bin`) to prove the degraded states |
| `.bashrc` block | install.sh | `install.test.sh` sources the script and calls `splice_marker` on scratch files; `--dry-run --home <scratch>` |
| `sudo`, `apt-get`, `curl`, `gpg`, `dpkg`, `pip`, `npm` | install.sh | never run: the suite sources the script and overrides `sudo_n` / `have`; the Go harness puts recording fakes (exit 97) on the private PATH and fails a scenario that calls one |
| `settings.json` hooks | none of the three | the installer registers no hook: claude hooks are wired by `templates/` + `core/hookwiring` (already Go); pi gets the extension FILE, which the harness loads itself |
| Network | install.sh only (NodeSource key, Microsoft `.deb`, apt, pip) | never in tests |

The 400+ case shell suite `install/tests/research-sdd-install.test.sh` (3,440 lines) drives the installer black-box
on scratch homes and builds its mutants in a temp COPY of `install/` whose other kit entries are symlinks to the live
kit (so `$KIT/toolbelt/lib/rsdd-exec.sh` resolves from a mutant too). `kit-checkout-resolution.test.sh` and the
skill-drift and pi-hooks suites copy or source the two scripts.

## 5. Port units (each one a chain: data, core helpers, Go code, Go tests, one shim commit last)

Every commit passes `go build ./...`, `go vet ./...`, pinned staticcheck and gofmt. Data and test commits never mix
with code that starts a process or with a shell edit. No unit raises a ceiling in `modularity-debt.txt`.

| Unit | Ports | Go packages | Shim commit | Needs first |
|---|---|---|---|---|
| **U1 verify** (this run) | `--verify`: `_rsdd_verify_one`, `_rsdd_verify_tier_profiles`, `_rsdd_profile_file_state`, `_rsdd_verify_kit`, the read side of section/member/manifest/record, `rsdd_field`, the flag loop and the mode-conflict matrix, `usage` | `core/harness` (table + paths), `core/bundle` (verify engine), `install/deploy` (options, help, command `rsdd install harness`) | the `--verify` branch of the script runs `rsdd install harness --verify`; the four verify-only functions leave the script; the suite's verify mutants move to Go | — |
| U1b skill-drift on the shared table | `skilldrift.go` drops its private table and `skilldrifthook.go` calls `bundle.Verify` in process (removes the Go -> bash -> Go hop) | `internal/verify` | none (Go only) | U1; needs `internal/verify/**` in the edit surface |
| U2 uninstall | `uninstall_one`, `_rsdd_u_*`, containment | `install/deploy` (uninstall*.go), `core/bundle` (record lookups) | the `--uninstall` branch runs `rsdd install harness --uninstall` | U1 |
| U3 install, kit-source leg | `install_one` for profile `claude`: splice, artifact state machine, markers, bundle record, tier snippet, dry-run plan (goldens `plan-claude.txt`) | `core/harness` (launcher + template renderers, profile resolve/valid/list), `install/deploy` (splice, artifact, plan, record write) | none yet: the script still owns the loop | U1 |
| U4 install, render leg + full shim | unrecorded guard, clean, complete render, `--backup-unrecorded`; in-process render | `install/deploy` (render.go behind a Renderer interface) | `research-sdd-install.sh` becomes the standard 3-line shim; the shell suite becomes a thin shim check; goldens `plan-pi.txt`, `plan-gentle-shell.txt` reused | U2, U3, the `renderprofile` branch merged |
| U5 retire `adapters.sh` | the 8 suites that source or copy it move to `rsdd` calls or Go tests; `skilldrift.go:329` existence check dropped | — | `adapters.sh` deleted | U1b, U4 |
| U6 setup | `install.sh`: tiers as data, apt, Node, pipx, `.bashrc` splice (reuses the deploy splice with ONE orphan policy), in-process detect | `install/setup` | `install.sh` keeps only the bootstrap: fetch or build `rsdd`, then `rsdd install setup "$@"` | U4, the release workflow (go-port.md 4.8) |

Order that keeps every commit green: U1 → (U1b ∥ U2 ∥ U3) → U4 → U5 → U6. U2 and U3 touch disjoint files in
`install/deploy` except `command.go` (one dispatch line each) and the script itself, so their shim commits are
serial.

Declared defect fixes wait for their unit and are flipped on purpose there (install-trio-go.md, "Legacy defects"
1–10); U1 fixes none of them.

## 6. Unit 1 in detail

File set (new unless marked):

- `internal/core/harness/{doc,table,paths}.go` + tests; a legacy differential against the frozen `adapters.sh`.
- `internal/core/bundle/{doc,section,member,manifest,record,verify,drift,annotate,tierprofile,tierjson,kitstale,api}.go` + tests.
- `internal/install/deploy/{options,command,help}.go`, `help.txt`; `internal/install/commands.go` (one line).
- `internal/install/deploy/testdata/replay/verify.json`, `testdata/cmdgolden/*` (the section-3 golden cases; the
  existing `testdata/golden/` holds the S0a goldens in another layout).
- `install/research-sdd-install.sh` (verify branch), `install/tests/research-sdd-install.test.sh`,
  `toolbelt/tool-registry.d/research-sdd-install.md`.

Chain: (a) recorded data; (b) `core/harness`; (c) `core/bundle` in three commits (manifest + record; verify + drift;
tier profiles + kit staleness, the one that starts `git`); (d) the command and its registration; (e) tests in three
commits; (f) the shim commit.

Estimated size: about 1,100 lines of Go, about 1,100 lines of tests, the script loses about 330 lines.

## 7. Unit 1 as delivered (16 local commits on `feat/rsdd-install-port`, base 9370e947)

- The chain differs from section 6 in one way: the first two `core/bundle` commits carry their unit tests. Their
  helpers are unexported and have no caller until `Verify` lands, so a code-only commit fails pinned staticcheck
  (U1000). The commits that start a process (`kitstale.go`, the command) and the shim are code-only.
- The script keeps its flag loop and conflict checks and passes rsdd the expanded harness list, the home and its own
  kit root; four verify-only functions are gone (the script went from 1729 to 1454 lines).
- Shell suites edited: `install/tests/research-sdd-install.test.sh`, `install/tests/kit-checkout-resolution.test.sh`,
  `toolbelt/tests/pi-tier-agents.test.sh` (the last one was not in section 6: it mutated the tier-profile body).
  The guard-to-test table is `rsdd/internal/core/bundle/guards_test.go`.
- Found while porting, for the later units:
  - `--verify` no longer reads a kit copy's `adapters.sh` (the table is compiled in). Suites that edit a copy's
    `adapters.sh` and then verify see the compiled table. U5 removes the file; until then
    `TestLiveAdaptersIsTheFrozenOne` keeps the live file and the table together.
  - `skilldrifthook.go` runs `research-sdd-install.sh --verify` under a 10 s bound and does not hand the child
    `RSDD_BIN`: the hook now goes Go -> bash -> `lib/rsdd-exec.sh` freshness check -> Go. U1b (call `bundle.Verify`
    in process) removes the hop and should go next.
  - The `--help` text still names the retired "no sha256 tool" degraded reason; changing it means re-recording the
    help golden and the `@USAGE@` placeholder, so it waits for the unit that owns the help text (U4).
  - origin/main moved three commits during the run (it touches `research-sdd-install.test.sh` and
    `tool-registry.md`); `git merge-tree` reports a clean merge. The branch was not rebased.

### 7.1 U1b as delivered (run of 2026-11-29, 6 local commits on top of the 16 of U1)

| Commit | What | Lines |
|---|---|---|
| `c90fce36` | `testdata/skilldrift/hook-*.txt`: the hook's context on 23 worlds, recorded from the old chain (shim + real rsdd binary), root as `@ROOT@` | data |
| `79fd0e26` | `skilldrifthook.go` hands the install half to `skilldrifthookverify.go` (finding filter, `driftBlock`, the run of a command) and `skilldrifthookinproc.go` (the in-process run, `scriptKitRoot`); `skilldrifthook.go` 480 -> 374, its `modularity-debt.txt` line lowered | +248 -121 |
| `2e3f3988` | tests: 22 worlds on the kit's default script (a stub that records when it runs), the bound, the panic, `RESEARCH_SDD_INSTALL_VERIFY_CMD` still run, `scriptKitRoot` | +373 |
| `c2068f40` | registry row in `tool-registry.d/verify-skill-drift.md` | +1 |
| `282992b0`, `793c5724` | tests from the mutation survivors: the text helpers at their edges, the failure cap at exit 2, the kit-dir depth | +104, +~60 |

- Design: with no `RESEARCH_SDD_INSTALL_VERIFY_CMD`, the hook calls `bundle.Verify` in process when the kit's own
  `install/research-sdd-install.sh` is an executable regular file (kit root = the script followed through its
  symlinks, then the parent of its physical dir, as the script derives `$KIT`); anything else (the override, a
  directory, a missing file) answers as before. A `bundle.Verify` that outlives the bound is the same `timed out`
  line (the engine runs in a goroutine; its output so far is kept); a panic in it re-panics in the hook's own
  goroutine so the #2610 error envelope answers. The old chain's HOME quirks are kept: unset -> `exited 1 with no
  typed line`, empty -> `exited 2`.
- Not done (deferred, outside this run's scope): `skilldrift.go` still carries its private adapter table and the
  `adapters.sh` existence check. Moving it to `core/harness` means rewriting `skilldrift_src_test.go`, which mutates
  the private table to test the skill-source column; U5 owns the existence check.
- Evidence: the 23 recorded worlds, the 56 existing hook scenarios of the differential (stubs), 14 hand mutants (13
  killed, 1 equivalent: stderr is joined but no typed line is ever written there), hook wall time 140 -> 69 ms median.

### 7.2 U2 as delivered (run of 2026-11-29)

| Commit | What |
|---|---|
| `94803c2d` | `testdata/replay/uninstall.json`: exit code, stdout, stderr of every run and the digest of the tree left, per case, recorded from the frozen script (the message says 141 worlds, the file holds 142 at that commit: counts do not belong in messages) |
| `e8438d70` | `core/bundle/store.go`: `Store` (member hash, launcher block, agent names, file hash), `RecordSha`, `MarkerValue` |
| `78595758` | `deploy`: `remover.go` (typed lines, proofs, containment), `launcher.go`, `profiles.go`, `walk.go`, `realpath.go`, `fsops.go`, `cleanprofile.go`, `uninstall.go`; `--yes` in `options.go`; `command.go` runs the mode; the cmdgolden cases move with it |
| `3d2622dd`, `0923ddca`, `9cfa5bdb`, `2bbba7b2` | tests: store; the world and runners; the cases + replay + tagged differential; unit tests + guard-to-test table |
| `1b19b93a` | the shim: the script's `--uninstall` branch execs `rsdd install harness --uninstall`; its functions leave; the suite's UN14/UN18a/UN19 and teeth move; registry |
| `45fd0ccc`, `2e8707f3` | after the shim, from the gremlins survivors: realpath loop detection like python's, one mktemp attempt; five more worlds and unit edges |

- The script went from 1454 to about 1180 lines; the flag loop, the mode-conflict matrix and the harness validation
  stay in it (UM9 stays a shell tooth; UM8 no longer bites on the script alone: rsdd refuses an empty `--home` too).
- Found while porting, for the later units:
  - `deploy.cleanProfileDir` (the render-dir clean) and `rewrite` (temp file in `$TMPDIR`, mode 0600, `mv -f`) are the
    install's too: U3 should reuse them and flip defect 3 in ONE place; U4 deletes the script's `_rsdd_clean_profile_dir`.
  - `realpath.go` is the sixth copy of posixpath.realpath in the module (adapter, adapter/helpers, corroborate/capa,
    corroborate/pcap, niagara/palette); `core/adapter` and the others are outside this unit's edit surface. One
    exported core helper should replace them all.
  - The help text still names the retired degraded states of `--verify` and `--uninstall`; with the `@USAGE@`
    placeholder of the replay it waits for U4.
  - `_rsdd_write_back` through a symlink is install-only now (uninstall never writes through a link).
  - A `mv` across filesystems (TMPDIR on another device) is implemented (copy bytes and mode) and unit-tested with a
    seam, not differential-tested.
