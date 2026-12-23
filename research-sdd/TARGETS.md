# Research-SDD — Targets Registry

This file is the **master registry of the 13 active research targets** of the Research-SDD loop
(numbered up to 16; **#6 cadesimu, #11 openness-labs and #12 openness-tools were de-registered** — see the
"De-registered — not block corpora" section at the end).
Each target is a system under reverse engineering / documentation. The loop uses this table to:

1. Decide whether it **continues** an existing corpus or **bootstraps** a new one (Maturity column).
2. Pick the correct **toolbelt wrapper** based on the predominant artifact.
3. Reference the existing corpus language as a historical fact (it does NOT change generation).

> Language policy: the loop writes blocks in **English by default**. **Exception (user-approved, per
> target):** a target with an established corpus in another language MAY be kept in that language for
> continuity when the user approves it — marked in the "Corpus language" column as **APPROVED override**.
> Currently approved: **logosoft → Spanish**, **hilton-bms → Spanish** (kit #1328, 2026-10-05). The column otherwise records the existing corpus language
> as a fact only; just an APPROVED override actually changes the generation language.

Evidence convention:

- `[CERT]` — verified by running commands (`profile-target.sh`, `find`, `file`, `ls`, `head`).
- `[INFER]` — deduced without confirming the real artifact (binary not present or `file` not run on it).

Maturity:

- **mature** — large corpus of `.md` blocks + active loop hook. The loop **continues**.
- **intermediate** — substantial corpus or tooling, but missing hook and/or git; partial analysis.
- **incipient** — almost empty of `.md` blocks; the loop **bootstraps** the structure (index, git, hook).

Path portability:

- Write target paths as `$RESEARCH_HOME/<rest>`, never under one developer's home: this file is shared, and an absolute
  home path cannot resolve on another clone.
- A target missing on this host is not broken; its corpus lives on another machine. Do not repoint its path to a
  directory without that corpus: `toolbelt/verify-registry.sh` reports it as absent.

Master-table row format:

- A master-table row is **ONE scannable line per target** (name · path · maturity · artifact · language).
  Run-by-run narrative — per-block/per-run/per-retro history, deferred-scout lists, cross-vibra notes —
  belongs in that target's detail `###` section below, **NOT** in the master row. SKILL.md renders this
  table as the first-run target-picker, so an oversized cell makes it unusable. (`verify-registry.sh`
  WARNs, propose-never-apply, when a master cell exceeds `RSDD_ROW_MAXLEN`, default 200 chars.)

- Non-corpus targets (no `RESEARCH-STATE.md` by design — tooling, doc, production app) carry the flag
  **`nc`** in their maturity parenthetical after a slash, e.g. `(6 md / nc / git no / remote no / hook no)`.
  For these rows the `N md` count means **root-level `.md` files only**
  (`find <target> -maxdepth 1 -type f -name '*.md'` — naturally excludes `.venv/`, `node_modules/`,
  `.git/`, and `.atl/` without a hardcoded exclusion list). `verify-registry.sh` recognizes the `nc`
  flag and verifies the count without emitting a false "corpus layout not resolvable" WARN. A target
  WITHOUT the `nc` flag that also has no `RESEARCH-STATE.md` still receives the WARN — that is the
  error, not a non-corpus exemption.

- The `hook` flag records whether a research loop hook is **registered and active**: the hook file exists
  AND is referenced by a settings file that Claude Code loads for this project. Two valid registration
  paths: (a) project-level `<target>/.claude/settings.json` or `settings.local.json` containing the hook
  command; (b) user-level `~/.claude/settings.json` referencing the hook by absolute path. Purpose still
  matters: a script with no relation to the research loop (e.g. a dev-server launcher) does not count
  even if registered.
  - `hook yes` — file present and referenced by a loaded settings file; the hook will fire.
  - `hook file yes / unregistered` — file present but not referenced by any loaded settings file; cannot fire.
  - `hook no` — no research loop hook file under the target.
  - `hook deferred` — hook intentionally not installed yet (e.g. runtime does not honour project hooks).

**Maturity cell field schema** — the parenthetical after the maturity level (`(field1 / field2 / …)`) is a
`/`-separated sequence of typed fields. `verify-registry.sh` validates each token against the patterns
below and WARNs on any token that does not match (WARN-only, propose-never-apply). An **absent** field is
legal and is not a violation; only a **malformed** or **unknown** token triggers a WARN.

| Field | Canonical form | Tolerated variants | Notes |
|---|---|---|---|
| Block count | `N md` | `N block` · `N block @YYYY-MM-DD` · `N blocks` · `N blocks @YYYY-MM-DD` · `N blocks @YYYY-MM-DD, ACTIVE` | Dominant form is `N md`. `@date` records the last-counted date; the `, ACTIVE` suffix marks an in-progress focus. A date, when present, MUST be strict ISO `@YYYY-MM-DD`; the checker rejects other date shapes. |
| Run count | `N runs` | `N run` | Count of loop runs that produced blocks. |
| Focus count | `N focuses` | `N focus` | Used for niagara-research; tracks documented focus areas. Singular accepted for consistency with `N run`. |
| Retro count | `N retros` | `N retro` · `N retros + M corpus §18 + K client retros` | **Optional** — absent means the field is not yet tracked. A declared count is reconciled by `verify-registry.sh` against non-excluded `<target>/retros/*.md` files (maxdepth 4, same as `sweep-retros.sh` — finds depth-2 target-level retros AND depth-3 nested retros such as `<target>/research/retros/`). Excluded retros (`<!-- kit-retro: exclude -->`) do not count. `nc` rows are not retro-reconciled. |
| Gap count | `N-of-M gaps` | `N-of-M gap` | Used for targets with a known gap list (e.g. nave-panccadia). |
| nc flag | `nc` | — | Marks a non-corpus target (no RESEARCH-STATE.md by design). |

**Block-file counting (corpus targets)** — `N md` counts **root-level block files only**:
`find <target> -maxdepth 1 -type f -name '*.md'` whose basename matches the kit's **naive** block-file
discriminator `<prefix>-(block|bloque)<N>[-suffix].md` (a non-empty `<prefix>-` is required; the trailing
`-suffix` is optional). This number-required pattern is the FALLBACK counter, not the last word: where a
target ships a self-consistent local `CATALOG.md` (see below), that CATALOG's total is the authoritative
`N md` and may legitimately EXCEED this pattern by counting non-numbered blocks it misses (e.g. a
consolidado range like `1-3`, or a non-numbered `…bloque-test-infrastructure.md`). Subdirectories such as `notes/` — holding drafts, fragments, and `RETRACTED-*` /
`*-draft` work-in-progress — are **NOT** counted; only root-level committed blocks are. A sub-lettered
part (`bloque40-A.md`) counts as its **own FILE**: `N md` counts FILES, whereas the `N blocks` variant
counts logical block NUMBERS, which can be fewer (e.g. `bloque40-A/B/C/D` = 4 files but 1 logical block).
The count comes from this kit-side read-only disk discriminator (`verify-registry.sh`), EXCEPT that a
target's local `CATALOG.md` header total is adopted when it is **self-consistent** — i.e. the header
equals the CATALOG's own block-row count. A self-consistent generator legitimately counts blocks the
naive discriminator's pattern may miss (e.g. non-numbered entries), so its total is trusted. A header
that DISAGREES with its own rows is **stale** and is NOT adopted: the disk discriminator is used and a
WARN asks the operator to regenerate the CATALOG (a §8 target-side task).
| git | `git yes` · `git no` | — | Whether a git repo is initialized under the target. |
| remote | `remote yes` · `remote no` | — | Whether a remote is configured. |
| hook | `hook yes` · `hook no` · `hook file yes` · `hook deferred` | `hook yes ×N` · `hook yes; <narrative>` · `hook no; <narrative>` | Research loop hook status. Any token starting with `hook ` is accepted. |
| unregistered | `unregistered` | — | Hook file present but not referenced by any loaded settings file. |

**Delimiter constraint (hard).** No field value may contain a bare `/`. The parenthetical is tokenized
by splitting on `/` (`verify-registry.sh` treats every `/` as a field separator), so a slash inside a
value — a GitHub repo slug (`owner/name`) or an `N/M` ratio (`15/15`) — is split mid-value into spurious
tokens that match no pattern and raise NOPARSE WARNs.

**Out-of-parenthetical placement.** Content that needs a `/` — per-focus completion ratios, remote repo
slugs, PRIVATE/visibility flags — MUST live OUTSIDE the parenthetical, in the cell narrative (after the
`·` separators) or the `§detail` block. Precedent: row #17 (hilton-bms) carries `· **multi-focus**
(4, one ACTIVE)` as narrative with a clean parenthetical; row #28 (sullair) carries
``remote `owner/name` PRIVATE`` as narrative. This also preserves the "one scannable line ≤200 chars" rule.

Sensitivity:

- **`live-install`** — the target is a REAL running installation/station (real credentials, keyring,
  config), not a distributable/decompilable artifact. Mark it in its profile. Triggers the SECRETS
  DISCIPLINE hard rule (PROMPT-LOOP): cite secret STRUCTURE, never secret VALUES; zero secrets exfiltrated.

> Calibration note: the "Predominant artifact type" field describes the **object of research**,
> not the noise from `.venv`/`node_modules`. Several `PE32 → decompile-net.sh?` detections from the profiler
> are **false positives** (`pip`/`distlib` launchers inside `.venv`, or packaged runtime). They are flagged below.

---

## Master table

| # | Target | Path | Maturity (.md blocks / git / remote / hook) | Predominant artifact type | Toolbelt tools | Corpus language |
|---|--------|------|-----------------------------------|--------------------------------|---------------------------|-------------------|
| 1 | niagara-research | `$RESEARCH_HOME/niagara-research` | **mature** (1299 md @2026-10-11 / 20 focuses / git yes / remote yes / hook no) `[CERT]` | Decompiled Java Niagara N4 (`.class`) `[CERT]` | `decompile-java.sh` + CodeGraph | Spanish (technical EN) `[CERT]` |
| 2 | module-navigator | `$RESEARCH_HOME/niagara-research/module-navigator` | **intermediate** (3 md @2026-10-24 / nc / git yes / remote yes / hook no; mature tooling) `[CERT]` | Go `mnav` CLI (niagara-go port; no Python left) over 956 already-decompiled Niagara submodules `[CERT]` | Direct reading + CodeGraph; `decompile-java.sh` (underlying source) | Spanish (technical EN) `[CERT]` |
| 3 | niagara-help | `$RESEARCH_HOME/niagara-research/niagara-help` | **intermediate** (9 md @2026-10-24 / nc / git yes / remote yes / hook no) `[CERT]` | Tridium docs (HTML/bajadoc/txt) + `.java` sources, 4 Niagara versions; Go `nh` CLI `[CERT]` | `fetch-doc.sh` + `decompile-java.sh` | English (Tridium docs) `[CERT]` |
| 4 | kidcad-research | `$RESEARCH_HOME/kidcad-research` | **mature** (79 md / git yes / remote yes / hook no) `[CERT]` | Mixed: PDF datasheets + KiCad binaries (ELF/PE) + internal Go source `[CERT]` | `fetch-doc.sh` + `decompile-native.sh` + Go reading | Spanish (technical EN) `[CERT]` |
| 5 | api-openness | `$RESEARCH_HOME/investigacion/api-openness` | **mature** (16 md / git no / remote no / hook yes) `[CERT]` | Siemens .NET API (`Siemens.Engineering`) + official PDFs `[CERT]` | `fetch-doc.sh` + `decompile-net.sh` `[INFER]` | English `[CERT]` |
| 7 | hifref | `$RESEARCH_HOME/investigacion/hifref` | **intermediate** (9 md / git yes / remote yes / hook yes) `[CERT]` | BACnet/Modbus/SNMP field research: HTML + `.ps1` scripts + CSV; no binaries `[CERT]` | `fetch-doc.sh` + reading scripts | Spanish `[INFER]` |
| 8 | logosoft | `$RESEARCH_HOME/investigacion/logosoft` | **mature** (77 md / git yes / remote yes / hook yes ×2) `[CERT]` | LOGO! Soft Comfort: Java (`.class`) + native `.bin` dump + PDF manual `[CERT]` | `decompile-java.sh` + `scan-firmware.sh` + `fetch-doc.sh` | **Spanish — APPROVED override** (generate in Spanish; corpus continuity) `[CERT]` |
| 9 | TRANE | `$RESEARCH_HOME/investigacion/TRANE` | **intermediate** (5 md / git yes / remote yes / hook yes; RE started) `[CERT]` | `.scfx` package (81 MB, `data`) + decompiled .NET (TGE/TTUFramework `.cs`) + signature `[CERT]` | `decompile-net.sh` + `scan-firmware.sh` + `decompile-native.sh` (Ghidra) | Mixed English/Spanish `[CERT]` |
| 10 | API-FACTURAS | `$RESEARCH_HOME/ALSER/Proyectos/Automatizacion/API-FACTURAS` | **incipient** as research (2 md / nc / git no / remote no / hook no) `[CERT]` | Production Python app (32 `.py`) + packaged CONTPAQi SDK (JARs + native DLLs) `[CERT]` | Direct reading; `decompile-java.sh`/`decompile-native.sh` over CONTPAQi SDK `[INFER]` | Spanish `[CERT]` |
| 13 | three.js | `$RESEARCH_HOME/prototipos/three.js/threejs-hvac-prototipos/research` | **mature** (80 md @2026-09-25 / 10 runs / 5 retros / git yes / remote yes / hook file yes / unregistered) `[CERT]` · settings.json references the hook but no session launches from research/ (#1134) | Three.js library research over local HTML prototypes (voxel/realistic HVAC files, primary `[CERT]`) + official web docs (context7 `/mrdoob/three.js`, threejs.org) + live browser probes `[CERT-hw]` | fetch-doc.sh + direct reading + context7 MCP + tools/*.mjs (Puppeteer probes, dynamic §12) | English `[CERT]` |
| 14 | pruebas-dashboards | `$RESEARCH_HOME/prototipos/pruebas-dashboards` | **mature** (48 md / 7 runs / 4 retros + 1 corpus §18 + 3 client retros / git yes / remote yes / hook deferred) `[CERT]` — `anti-ai-ui` skill delivered — detail §14 | **Design-research corpus** on anti-AI-feel dashboard design — **no binaries**; web sources + book extracts + context7 library docs (full source list → detail §14) `[CERT]` | `webfetch` + context7 + manual extraction into `corpus/sources/` | English `[CERT]` |
| 15 | gateway-ug67 | `$RESEARCH_HOME/investigacion/gateway-ug67` | **mature** (34 md / git yes / remote yes / hook file yes / unregistered) `[CERT]` · **`live-install`** (physical device) — device + capacity focuses COMPLETE; focus narrative → detail §15 | **Live hardware**: Milesight UG67 Outdoor LoRaWAN Gateway (US915, fw 60.0.0.47, Quagga vtysh CLI) — serial console COM4 + web GUI (chrome-devtools) + official PDFs `[CERT-hw]`/`[CERT-doc]` | serial driver (`SerialPort` via WSL interop) + chrome-devtools MCP + `fetch-doc.sh` + `extract-pdf.sh`; dynamic/hardware phase §12 | English `[CERT]` |
| 16 | computadoras | `$RESEARCH_HOME/investigacion/computadoras` | **intermediate** (48 md @2026-08-21 / git yes / remote no / hook no) `[CERT]` · **`live-install`** (mini-PC + dead source PC, READ-ONLY) — single-focus activation-recovery; narrative → detail §16 | **Live-install investigation**: Trane Tracer Summit V17 SP18 (Summit.exe) on Win11 mini-PC; local MSI/EXE + old install copy on Windows C drive (WSL mnt); full source list → detail §16 `[CERT]` | Direct reading + `lessmsi`/`msiinfo` + ssh probe (read-only) + web (Trane/forum); `decompile-native.sh`/`scan-firmware.sh` if needed | English `[CERT]` |
| 17 | hilton-bms | `$RESEARCH_HOME/tunnel/clientes/cancun/HotelHilton` | **mature** (233 blocks @2026-10-01 / 5 runs / 11 retros / git yes / remote yes / hook file yes / unregistered) `[CERT]` · **`live-install`** · **multi-focus** (4, one ACTIVE) — narrative → detail §17 | Alerton Compass 1.6.5 BMS job (offline copy) + live Windows host over Cloudflare Tunnel `[CERT]` | `mdb-tools` + own BACnet client (`tools/bacnet_discover.ps1`) + `pwsh` lint + read-only SSH/BACnet probes (§12) | Spanish — **APPROVED override** (kit #1328, 2026-10-05; corpus Spanish from `compass-discover` B8 on) `[CERT]` |
| 18 | nave-panccadia | `$RESEARCH_HOME/investigacion/nave-panccadia` | **intermediate** (47 blocks @2026-08-21 / 4 runs / git yes / remote yes / hook file yes / unregistered) `[CERT]` — STOP 39-of-39 gaps; B40-B43 post-STOP; §19 v9 DELIVERED; narrative → §18 | Architectural CAD: one AutoCAD 2007 (`AC1021`) DWG of an industrial bakery plant, converted read-only to DXF (9,939 modelspace entities / 28 layers / 531 blocks) `[CERT]` | `dwg2dxf` (LibreDWG) + `ezdxf` + `matplotlib` + own `tools/` (9 probes incl. `cad-view.py`, the visual oracle) | English `[CERT]` |
| 19 | EduVolt-Designer | `$RESEARCH_HOME/investigacion/EduVolt-Designer` | **intermediate** (8 md / git yes / remote yes / hook yes; static investigable EXHAUSTED) `[CERT]` | Flutter Windows desktop app: Dart AOT native snapshot (`app.so`) + native PE DLLs; no x64 Dart decompiler available `[CERT]` | `decompile-native.sh` (Ghidra; blutter blocked) + `strings`/`readelf` static | Spanish (product) / English (corpus) `[CERT]` |
| 20 | impresora-samsung-m2070 | `$RESEARCH_HOME/investigacion/impresora-samsung-m2070` | **intermediate** (13 md / git yes / remote yes / hook yes; static STOP MET + dynamic phase done) `[CERT]` · **`live-install`** (USB printer) — naming gap → detail §20 | Samsung M2070 MFP USB protocol: Windows driver (GPD/INF/JS) + Linux ULD ELF (`rastertospl`, `libsane-smfp.so`) + live USB hardware (QPDL print, PJL/SSIP probes) `[CERT]` | `decompile-native.sh` (Ghidra headless) + direct reading; dynamic: `tools/pjl-live-query.py` (pyusb, §12) | English `[CERT]` |
| 21 | appsheet-tomapp | `$RESEARCH_HOME/investigacion/appsheet-tomapp` | **mature** (41 md @2026-12-23 / 26 runs / 3 retros / git yes / remote yes / hook no) `[CERT]` — detail §21 | Hosted no-code SaaS app: exported documentation PDF + backing workbook `[CERT-doc]` | `extract-pdf.sh` + web documentation | English `[CERT]` |
| 22 | sdd-investigacion | `$RESEARCH_HOME/investigacion/sdd-investigacion` | **intermediate** (27 blocks / 1 run / 6 retros / git yes / remote yes / hook no) `[CERT]` · **SELF-REFERENTIAL** · corpus one MAJOR version stale → detail §22 | gentle-ai (Go ecosystem configurator) + its SDD layer in Claude Code / OpenCode: skill/prompt/contract markdown + `state.json` + CLI surface `[CERT]` | local `tools/gen-catalog.py` (corpus-specialized fork) + direct reading + `gh api` upstream | English `[CERT]` |
| 23 | tradingview-mcp | `$RESEARCH_HOME/TRADINGVIEW` | **intermediate** (52 blocks @2026-08-21 / 1 run / 6 retros / git yes / remote yes / hook yes) `[CERT]` — nested corpus under `corpus/`; narrative → §23 | Node.js MCP/CLI source over TradingView Desktop CDP; nested documentation corpus `[CERT]` | Direct reading + offline Node tests | English `[CERT]` |
| 24 | web-hmi10cf | `$RESEARCH_HOME/Honeywell/WEB-HMI10-CF` | **intermediate** (9 md @2026-08-12 / 1 run / git yes / remote no / hook file yes) `[CERT]` · **`live-install`** — detail §24 | Honeywell/CentraLine **WEB-HMI10/CF** 10.1" HTML5 web panel (i.MX8M Mini Cortex-A53, Linux, Chromium kiosk) — 4 official PDFs; artifact detail → §24 `[CERT-doc]`/`[CERT-hw]` | `fetch-doc.sh` + `extract-pdf.sh`; live probes (§12) pending reachability | English `[CERT]` |
| 25 | forense | `$RESEARCH_HOME/investigacion/forense` | **intermediate** (6 md / 1 run / 1 retro / git yes / remote no / hook file yes) `[CERT]` — STOP 6/6; DESIGN/APPLIED; companion to #17 | Defensive data-protection design (own work product only; strict defensive scope) — crypto containers, signatures, timestamping, tamper-evident logs, Cloudflare access alerts `[CERT-web]`/`[CERT-doc]` | `fetch-doc.sh` + WebFetch/WebSearch | English `[CERT]` |
| 26 | COB-IM2 | `$RESEARCH_HOME/investigacion/COB-IM2` | **intermediate** (51 blocks @2026-09-22 / 2 runs / 1 retro / git yes / remote yes / hook yes) `[CERT]` → §26 | HVAC DWG 9-sheet | ezdxf+tools | English |
| 27 | hotelpalace-tunnel | `$RESEARCH_HOME/tunnel/clientes/cancun/HotelPalace` | **incipient** (4 blocks @2026-10-01 / 1 run / git yes / remote no / hook no) `[CERT]` · **`live-install`** · nested corpus under `corpus/` · document-mode (§20) — companion to #17 — detail §27 | Cloudflare Tunnel install bundle (`palace-pc`, remote-managed) for the hotel PC (`10.2.40.11`): PowerShell/.bat installers, OpenSSH-over-tunnel access; runbook of failure modes | Direct reading of bundle scripts | Spanish (operational runbook for MX site tech) `[CERT]` |
| 28 | sullair | `$RESEARCH_HOME/investigacion/sullair` | **intermediate** (23 md @2026-09-22 / 11-of-13 gaps / git yes / remote yes / hook yes) `[CERT]` · nested corpus under `corpus/`; remote `angeles725/investigacion-sullair` PRIVATE — detail §28 | Sullair Supervisor air-compressor controllers comms — RS-485 + Modbus protocol RE; 1 PRIMARY PDF + secondary consultant report + AI-artifact HTML, no binary `[CERT-doc]` — detail §28 | `extract-pdf.sh` + `fetch-doc.sh` + web scout | English (corpus) `[CERT]` |
| 29 | cloudflare-tunnels | `$RESEARCH_HOME/investigacion/cloudflare` | **mature** (34 md @2026-08-28 / 24 runs / 4 retros / git yes / remote yes / hook yes) `[CERT]` · **multi-focus** (3, all COMPLETE) · remote `angeles725/research-cloudflare` PRIVATE — detail §29 | Cloudflare Tunnel technology (`cloudflared` v2026.8.2, Go daemon) — local binary + official docs + open-source Go repo; NOT a client install (no site secrets) `[CERT]` | `fetch-doc.sh` + direct Go reading + CodeGraph + local `cloudflared --help` (read-only) | English `[CERT]` |
| 30 | panccadia-3d-viewer | `$RESEARCH_HOME/panccadia-3d-viewer` | **intermediate** (38 md @2026-09-22 / 8 retros / git yes / remote no / hook file yes / unregistered) `[CERT]` — detail §30 | Standalone HTML viewer: Three.js nave 3D (landing) + DashboardPan 2D dashboard portado 1:1 `[CERT]` | none (HTML/JS; Playwright headless verify) | Spanish UI · technical EN docs `[CERT]` |
| 31 | ford-bms-panel | `$RESEARCH_HOME/tunnel/clientes/ford` | **incipient** (3 blocks @2026-09-10 / 1 run / 1 retro / git yes / remote no / hook yes) `[CERT]` · companion to #30 — detail §31 | Standalone HTML BMS panel on Cloudflare Pages: update-notice mechanism (`__BUILD__` + `version.json` + `_headers` no-cache); per-deploy version-bump flow `[CERT]` | none (HTML/JSON reading; Playwright headless verify) | Spanish (runbook operativo) · technical EN markers `[CERT]` |
| 32 | pancaddia-leon-tunnel | `$RESEARCH_HOME/tunnel/clientes/Leon-Guanajuato/Pancaddia` | **incipient** (19 blocks @2026-09-25 / 4 runs / 22 retros / git yes / hook yes) `[CERT]` — detail §32b | Sistema JACE-9000 Pancaddia León (mini-PC + tunel `nave-panccadia` + Niagara 4.15.3 + Supabase): incidente pipeline / oBIX degradado + soluciones + feature `jace-comp-alarms` (B10-B15) + cuota Realtime/fix poller (B16-B19) `[CERT-live]` | SSH/PowerShell a mini-PC + curl edge + Supabase SQL + Cloudflare API (todo read-only en sesión) | Spanish (runbook operativo) · technical EN markers `[CERT]` |
| 32 | api-paneles | `$RESEARCH_HOME/investigacion/api-paneles` | **active** (10 md / 3 retros / 2 runs / git yes / remote no / hook yes) `[CERT]` — detail §32 | Web-portal API capture: Playwright headful daemon + SolisCloud internal API (v3) + FlexOM CPS; Node.js `.mjs` scripts + captured JSON responses + dashboard Cloudflare Pages `[CERT]` | direct reading | Spanish (runbook operativo) · technical EN markers `[CERT]` |
| 33 | mini-pc | `$RESEARCH_HOME/investigacion/mini-pc` | **active** (15 md @2026-09-22 / 2 retros / 2 runs / git yes / remote yes / hook yes) `[CERT-live]` · remote `angeles725/investigacion-mini-pc` PRIVATE — detail §33 | Aprovisionamiento mini-PC Windows: kit USB offline + OpenSSH hardened + BIOS Dell (`cctk`) + tunel CF remote-managed (Access SSO + CA short-lived); verificado en `DESKTOP-N3FMUUB` `[CERT-live]` | direct reading + interop WSL/Windows + SSH probes (read-only) + Cloudflare API | Spanish (runbook operativo) · technical EN markers `[CERT-live]` |
| 34 | fluke-177x-datos | `$RESEARCH_HOME/investigacion/fluke-177x-datos` | **incipient** (30 blocks @2026-09-22 / git yes / remote no / hook file yes / unregistered) `[CERT-live]` — detail §34 | Fluke 1777+1775 PQ analyzers data-extraction research: REST API (protocol 5.0.0, only GET /device open) + VNC 5900 + Energy Analyze Plus + Fluke Connect; scanned NO Modbus/BACnet/OPC-UA `[CERT-live]` | `fetch-doc.sh` + WebSearch/WebFetch | Spanish (recomendacion) · technical EN markers |
| 35 | hisense | `$RESEARCH_HOME/prototipos/clientes/hisense` | **incipient** (3 blocks @2026-09-15 / 1 run / git yes / remote no / hook yes) `[CERT-hw]` · companion to #30/#31 — detail §35 | Standalone 3D HVAC dashboard (669 KB `index.html`) migrated Workers→Vercel, domain `hisense.angeles-group.org`: CLI deploy + DNS cutover (del Workers domain, add A→76.76.21.21) `[CERT-hw]` | Vercel CLI + Cloudflare API (DNS) + `curl` verify | English (corpus) · Spanish UI subject `[CERT-hw]` |
| 36 | blender-llm | `$RESEARCH_HOME/investigacion/blender-llm` | **incipient** (85 blocks @2026-09-22 / 3 runs / 16 retros / git yes / remote yes / hook yes) `[CERT-hw]` — detail §36 | Blender MCP + LLM ecosystem: ahujasid MCP server + alternatives, security/telemetry, LLM powerups, HVAC workflow; Windows↔WSL2 bridge (mirrored networking localhost:9876) `[CERT-hw]` | direct reading + WebSearch/WebFetch (ecosystem) | English `[CERT-hw]` |
| 37 | niagara5-research | `$RESEARCH_HOME/niagara5-research` | 140 blocks (B1..B140), 15 retros; licence/security lane B133-B140 2026-10-04 on live bench `pruebas-01` (TPK steered via `--patch-module`, `cacerts.sig` re-signed); PAUSED with a next-session queue | Decompiled Java Niagara N5 5.0.0.28 beta (Java 25, class major 69; 247 single-jar modules) `[CERT]` | `tools/n5-decompile.sh` (target-local) + `decompile-java.sh` | English `[CERT]` |
| 38 | tunnel-estandar | `$RESEARCH_HOME/tunnel/clientes/_ESTANDAR-TUNELES` | **incipient** (9 blocks @2026-10-06 / 1 run / 1 retro / git yes / remote no / hook file yes) · nested `corpus/` · document-mode (§20) · companion to #27/#29/#32 — detail §38 | Fleet standard for creating client Cloudflare Tunnels + Access; MANUAL-PERSONA (ES) + MANUAL-IA (EN) | direct reading of client bundles + #29 corpus | Spanish (runbook operativo) · technical EN markers |
| 40 | isma-aac20 | `$RESEARCH_HOME/investigacion/imsa` | **incipient** (10 blocks @2026-11-12 / 2 retros / git yes / remote no / hook file yes) · nested `corpus/` · document-mode (§20) · #40 (not #39: #39 ompi row sits in a user stash) — detail §40 | Live iSMA-B-AAC20 Sedona controller (SOX/DASP UDP 1876) + vendor PDFs + Sedona Java SOX client (`aac20-sox/`) | direct reading + live SOX probes via `aac20-sox/tool/run.sh` | English |
| 41 | integradora | `/home/cristian/Escuela/IMEC91N/Integradora` | **incipient** (document-mode @2026-11-21 / git yes / remote no) `[CERT-live]` — detail §41 | School integrative project: Arduino DS18B20+relay On-Off, Web Serial scope, step-test transfer function, Scilab 2026.1 GUI + Xcos diagrams `[CERT-live]` | direct reading + Scilab CLI/GUI from WSL | Spanish (user request 2026-11-21) · technical EN markers |
| 42 | trading | `/home/cristian/investigacion/trading` | **incipient** (bootstrap @2026-12-08 / git yes / remote no / hook yes) `[CERT]` — nested corpus under `corpus/`; detail §42 | Market-data research: OHLC JSON (OANDA/Yahoo), Python backtests, Pine indicators `[CERT]` | direct reading + Python backtests (venv) | Spanish (user works only in Spanish, 2026-12-08) · technical EN markers |
| 43 | alser-erp-architecture | `$RESEARCH_HOME/investigacion/alser-erp-architecture` | **mature** (51 md @2026-12-23 / git yes / remote yes / hook no) `[CERT]` — detail §43 | Design corpus (ADRs, standards), no binaries `[CERT]` | direct reading + `fetch-doc.sh` | English `[CERT]` |

---

## Per-target detail

### 41 — integradora `[CERT-live]`

Document-mode (§20) corpus, nested `corpus/`, prefix `integradora-`. Subject: an IMEC91N school integrative project
built in one session (2026-11-20/21): Arduino Uno R3 + DS18B20 + relay On-Off, a Web Serial oscilloscope page, a
step-test transfer function PDF, and a Scilab 2026.1 program + Xcos diagrams for recognizing control methods. The
reusable half (driving Windows Scilab from WSL, window capture, Scilab 2026 pitfalls) is proposed to the kit via retro.
**Startup:** re-enter in document mode when the Xcos layout polish (diagrams 2-4) is finished.

### 42 — trading `[CERT]`

Applied research over market data for a retail trader (US indices, gold, forex). Angle: find entry rules with the
highest hit rate the data supports and positive expectancy after costs; operating timeframe 4H with Daily/Weekly/Monthly
context. Evidence = local OHLC exports under `guia/datos/` and reproducible scripts under `guia/herramientas/analisis/`.
Hard rule: every rule must pass both halves of the data; everything tried is recorded, failures included.

### 43 — alser-erp-architecture `[CERT]`

Design corpus, not reverse engineering (same approach as pruebas-dashboards #14, applied to software architecture):
blocks are ADRs, standards and domain dispositions, so a high `[INFER]`/`[CERT]` ratio is expected. The stop criterion is
the target's own `GOAL.md`; the corpus is in maintenance mode. Findings stay in the target's private corpus.

### 1 — niagara-research `[CERT]`
Mental model of Niagara N4 (Tridium) reconstructed by decompilation. Very mature corpus: 290 cataloged blocks (`CATALOG.md`), auto-generated `INDEX.md` of ~400 KB, active hook `niagara-research-protocol.sh`. The source artifact is Niagara Java classes (saw `com/tridium/workbench/.../LinkMarkCommand.class`).
**Startup:** continue. Stable loop with its own hook.

### 2 — module-navigator `[CERT]`
Not a corpus of blocks but **Python tooling** (175 CLI commands + dashboard, ~1,354 MB of indexes) that navigates the **decompiled code of 926 Niagara JARs / 51,167 classes** (per `README.md`). Mostly `.py`/`.pyc`; only 9 `.md` (very large ROADMAP/GAPS). Has `.atl` but **no git or hook**.
**Correction (2026-10-24):** the maintained checkout is now `$RESEARCH_HOME/niagara-research/module-navigator` (git, remote `angeles725/module-navigator`); the Honeywell path holds a pre-migration copy (April 2026). Its CLI is the Go `mnav` (niagara-go port, `~/.local/bin/mnav` wrapper sets `MODULE_NAVIGATOR_DIR`): 21 subcommands plus `reindex`, no web dashboard, over 956 submodules / 67,720 class entries (README, index rebuilt 2026-10-16). The Python CLI (`tools/module_nav.py`, `module_nav_lib`, `build_*.py`) was removed; the other commands were retired (niagara-go `docs/retired-commands.md`).
**Startup:** continue as a support tool for niagara-research; the JARs were already decompiled with `decompile-java.sh`. Do not re-decompile.

### 3 — niagara-help `[CERT]`
Massive dump of Tridium documentation: 13,031 HTML, 11,343 `bajadoc`, 10,471 `.txt`, plus 2,603 `.java` sources (devguide/source). Has git but **no hook** and only 4 `.md` of analysis. The value is in the raw docs corpus, still barely synthesized.
**Correction (2026-10-24):** the maintained checkout is now `$RESEARCH_HOME/niagara-research/niagara-help` (remote `angeles725/niagara-help`); the Honeywell path holds an April-2026 copy. The counts above are the 4.14.0.162 tree; four Niagara versions are now registered (`versions/registry.json`, default 4.15.6.20). Its CLI is the Go `nh` (niagara-go port, `~/.local/bin/nh` wrapper sets `NIAGARA_HELP_DIR`); `tools/niagara_help.py` is only an exec shim for it.
**Startup:** intermediate — the raw corpus exists; the `.md` block layer is missing. Use `fetch-doc.sh` to extract/normalize and `decompile-java.sh` over the example sources.

### 4 — kidcad-research `[CERT]`
Mental model of KiCad v10. Mature corpus (79 blocks, `CATALOG.md`/`INDEX.md`), git present, empty `.claude` (**no hook**). Confirmed mixed artifacts: PDF datasheets/standards (`Prototip/datasheets/...`, `docs/*.pdf`), 14 native KiCad binaries (ELF/PE) and own Go source in `internal/`.
**Startup:** continue. Consider adding a hook to align it with niagara/logosoft.

### 5 — api-openness `[CERT]`
Reference for the **Siemens TIA Portal Openness V17** API (`Siemens.Engineering`, .NET interface). Very mature corpus: 43 numbered blocks at the root (`00_INDEX.md` … `42_*`), 208 `.md` total, active hook `research-reminder.sh`. **No git.** Source: official Siemens PDFs in `_fuentes/` + `Siemens.Engineering.xml` (IntelliSense).
**Startup:** continue. `decompile-net.sh` applies if you want to go beyond the XML to the .NET assembly `[INFER]` — the `.dll` binary was not inspected here.

### 7 — hifref `[CERT]`
Field research on **HiRef** equipment (chillers) via BACnet/Modbus/SNMP. Intermediate state: 9 blocks (`hifref-bloque1.md` … `hifref-bloque9.md`), git yes, remote yes (`https://github.com/angeles725/research-hifref.git`), hook yes (`research-protocol.sh`). Content: HTML captures, PowerShell polling scripts and `hiref_nrg381_bacnet_points.csv`, `sources/web-snapshots/`, `docs/`. No binaries to decompile.
**Startup:** continue. Corpus and loop infra present; use `fetch-doc.sh` for additional NRG381 datasheets as needed.

### 8 — logosoft `[CERT]`
Research on **Siemens LOGO! Soft Comfort V8.4** + real PLC. Very mature: 77 blocks (gen-catalog.py authoritative) + native binaries annex, git, **two hooks** (`logosoft-protocol-reminder.sh`, `logosoft-research-protocol.sh`), `RESEARCH-LOOP.md`/`RUNBOOK-OPERACION.md`. Confirmed artifacts: Java classes (`plc-client/rpc/*.class`, LogoWatch/LogoBackup/LogoCtl), native dump `plc-mram-backup-*.bin`, manual `LOGO8-system-manual-*.pdf`.
**Startup:** continue. It is one of the most complete loops (end-to-end cycle validated against a PLC).

### 9 — TRANE `[CERT]`
Reverse engineering of **Trane Symbio 700 / Tracer (TGE)**. RE started, git + remote + hook present, 5 `.md` blocks (`trane-mental-model-block1..5.md` at root). The central artifact is `Symbio700-...scfx` (81 MB, `file` → `data`, package/firmware). There is already **decompiled .NET** in `scfx-re/results/decompiled/` (`Functions.cs`, `TTUFramework.cs`, `TraneSig.cs`, `tge/` modules), certificates (`cert.pem/der`), `signature.bin` and Ghidra workflow notes (`phase2-ghidra-workflow.md`).
**Startup:** intermediate → consolidate. `scan-firmware.sh` over `.scfx`/`signature.bin`, `decompile-net.sh` over the .NET TGE, `decompile-native.sh` (Ghidra) per the phase 2 notes.

### 10 — API-FACTURAS `[CERT]`
**Not a classic research target**: it is a production app (CONTPAQi billing, Python + Streamlit, 32 `.py` at the root, `api.py`/`app.py`). The 240 `.md` and the hundreds of binaries from the profiler come from `web/node_modules` and from `CONTPAQi/` (packaged runtime/SDK: JARs `rt/lib/*.jar` + native DLLs). Only 2 real project `.md` (`README.md`, `AUDITORIA_2026-06-03.md`). No git or hook.
**Startup:** bootstrap if you want to treat it as research of the **CONTPAQi SDK**; then `decompile-java.sh`/`decompile-native.sh` over `CONTPAQi/`. As a production app, outside the block pattern.

### 13 — three.js `[CERT]`
Mental model of the **Three.js library** (r160 primary, r128 legacy) as used by the HVAC prototyping
pipeline (voxel-art first pass → realistic PBR second pass). Mature corpus built 2026-07-04 across
5 runs: 32 blocks (`threejs-block1..32.md`), 32/32 gaps closed, CATALOG/INDEX/RESEARCH-STATE, git,
SessionStart hook (`research-protocol.sh`), 40+ preserved sources in `sources/web-snapshots/`
(29 external showcase/forum targets analyzed), team deliverable `WORKFLOW.md` (5 adoption
sections). First purely docs/web target of the kit AND first web-target DYNAMIC phase (§12,
Puppeteer GL-hook probes, tools/probe.mjs). 4 retros in `retros/` (2026-07-04, runs 1-5).
**Startup:** continue. Reopen per §8 for new URL batches or follow-ups; the corpus dir doubles as
the subject dir (prototypes + corpus in one repo — commits are explicitly scoped, `.gitignore`
covers `.atl/`/`.claude/`/Zone.Identifier).

### 14 — pruebas-dashboards `[CERT]`
Anti-AI-feel **dashboard design research** corpus, NOT reverse-engineering. The subject under
study is the design knowledge domain itself: Tufte, Few, Cairo, FT Visual Vocabulary,
Okabe-Ito, Paul Tol, IBM Carbon, Observable, Mantine, Phosphor, etc. The user asked for sources
"Foro, normas, libros, libros de diseño, reglas" — that is exactly the kind of triangulation this
target is built to capture with citations. Artifacts: web-snapshots (pandoc/`webfetch` → markdown),
book extracts (paratext preserved under `corpus/sources/extracted/`), context7 docs snapshotted
under `corpus/sources/web-snapshots/`. Bootstrap 2026-07-05: created corpus/ subdir
(`INDEX.md` / `RESEARCH-STATE.md` / `sources/SOURCES.md` / `tools/gen-catalog.py` — the
`tools/gen-catalog.py` copy is now LEGACY/vestigial: eje #2 stopped seeding it, and
research-sdd-archive.sh regenerates CATALOG.md via the kit generator), git
initialized, target row registered in `$KIT/TARGETS.md`. **Hook note** — OpenCode support was
dropped on 2026-09-23 (#954). The kit sweeps fire only in Claude sessions opened in the kit checkout
(not from this target); from any target, run the scripts manually: `toolbelt/sweep-retros.sh`,
`toolbelt/verify-kit-clean.sh`, etc.
User pre-clarification (2026-07-05): **do NOT read or annotate the user's own dashboards** — the
user explicitly described them as "AI-generic looking" and asked for a *research corpus* of
alternatives, not a review of existing work. The deliverable is a cited knowledge base the user
will then use to BUILD the protos under `prototypes/` (which is gitignored — never enters corpus
history).
**Startup:** maintenance. Four runs (2026-07-05/06 · 07-07 · 07-12) produced **31 blocks** (B1-B31):
7 editorial/web vibras + 6 industrial/HMI vibras + 4 vibra additions (B25-B28) + cross-vibra
discipline blocks + the external design-skill layer (B29 survey / B30 mechanisms / B31 skill
design + applied outcome). Sources triangulate web-snapshots + **13 OCR'd book extracts** (Tufte,
Few, Bertin, Müller-Brockmann, Cairo, Norman, Hollifield...) under `sources/extracted/` + 33
commit-pinned skill snapshots + 6 `[CERT-hw]` probe files (`sources/probes/anti-ai-ui-applied/`).
**State: OPEN — pipeline investigable exhausted 37/40, G41-G47 scouts owed (2026-07-12; previously sweep-#2 36/39 G40 investigable, sweep-#1 investigable end 35/38 and FULL STOP 32/32; G36-G38 carried deferred-pending).** G31 delivered the `anti-ai-ui` skill at
`~/.claude/skills/anti-ai-ui/` (7 files, SHA-identity `b349d1c26116ead6`): trap-brief validation
(divergence gate fired · lint exit 0 · screenshot QA) + Judgment Day TERMINAL APPROVED (round 2,
11 fixed units). Retros: 3 on disk; the iteration-27 close retro (§18) is still owed (+1). The
earlier run-A premature-STOP class stays fixed by the `research-state.v1` envelope + verify-state
STALE-gate. Fifth run (2026-07-12, §8 scoped vibra extension): **B32 Spaceflight Touch-FUI**
(vibra 18, iteration 28) — the corpus's first SOURCE-PUBLISHED-hex vibra (palette machine-
extracted from SpaceX's own `iss-sim.spacex.com` CSS, preserved RAW under
`corpus/sources/web-snapshots/raw/`; Lato SOURCE-SHIPPED; Territory + F-35 cited layers; HARD
role-semantics inversion vs B28). Sixth run (2026-07-12, §8 6-gap exploration sweep): **B33
Maritime ECDIS** (vibra 19, iteration 29) — the corpus's first STANDARD-PUBLISHED CIE-xyY
palette with THREE mandated illumination states (IHO S-52 Ed 6.1.1 + PresLib e4.0.0 Appendix A
preserved as official PDFs under `corpus/sources/docs/ecdis/`; oversized 296-pp Part I +
564-pp Addendum registered fetched-and-hashed with the page-anchored extract at
`corpus/sources/extracted/ecdis-s52-extract.md`; derived sRGB rendering labeled per B33-1).
Sweep registered G33-G38: G33 closed; iteration 30 (same sweep run) closed G34 → **B34
ATC Radar Scope** (vibra 20) — the corpus's first OWNERSHIP-LIFECYCLE colour grammar, from
the SOURCE-PUBLISHED EEC Report 292 Master Colour Table (RGB% + 0-255; preserved with
DOT/FAA/AR-99/52 under `corpus/sources/docs/atc/`; oversized 188-pp ITWP HMI V4
fetched-and-hashed with the page-anchored extract at
`corpus/sources/extracted/atc-radar-scope-extract.md`; hex = corpus re-encodings, Trinitron
caveat B34-13; WCAG-vs-FAA-doctrine convergence: assumed WHITE 8.09:1 inside the 7-8:1
datablock band). Iteration 31 (same sweep run) closed G35 → **B35 Medical Patient
Monitoring** (vibra 21) — the corpus's first PARAMETER-IDENTITY colour grammar, from the
Philips IntelliVue IFU default `Color` tables (MX400-800 2018 + MP5 2008, decade-zero-drift;
BOTH PDFs OVERSIZED — 534 pp + 362 pp — fetched-and-hashed, NOT in repo; page-anchored
extract preserved at `corpus/sources/extracted/medical-intellivue-extract.md` as the sole
evidence carrier); colour NAMES only in the source → hex CORPUS-ASSIGNED + WCAG-computed
(B35-5); **critical source correction: the IFUs cite IEC 60601-2-49, never 60601-1-8**
(B35-3 FABRICATED-CITE guard); three-tier alarm grammar verbatim (banner colour = priority ·
***/**/* + !!!/!! glyphs · lamp modulation 1.0 s/0.25 s). G36-G38 remain deferred
scout-PARTIAL (not closed). Seventh run (2026-07-12, §8 sweep #2 regional expansion):
iteration 32 registered AND closed G39 → **B36 Swiss Rail Operations Board** (vibra 22) —
the corpus's first NUMBER-FORMAT honesty channel: the SBB Generalanzeiger six-column
grammar + DELAY-STATE numeric grammar (precision graded by magnitude + explicit unknown
state, verbatim from sbb.ch) + worded disruption vocabulary + HIM-CUS icon role system +
blue/white figure-ground (2014 LED statement), certified from 13 snapshots preserved
under `corpus/sources/web-snapshots/sbb/` + the image-only eGuide PDF under
`corpus/sources/docs/sbb/` (full sha256); palette = SOURCE-PUBLISHED digital.sbb.ch web
hex verbatim with **TWO declared proxies as scout conditions** (board blue `#2d327d` =
published WEB Blue, physical value unpublished → B36-3; SBB Web proprietary →
Helvetica-class proxy grounded in the eGuide Helvetica statement → B36-4);
Müller-Brockmann 1978-80 lineage joins B12 as the Swiss school's live-operations branch.
Sweep #2 pipeline registered: G40 MoTeC (scout COMPLETE, CERTIFIABLE-NOW — NEXT-eligible)
· G41-G47 pending-scout (UK AF/ONS · DataV · Source Han · jlreq · 和色 · 中国传统色 ·
DSFR) · G48 DB-fold-into-B36 note · G49-G50 conditional (DADS · ShakeMap/PAGER).
Iteration 33 (same run) closed G40 → **B37 Motorsport Telemetry Analysis** (vibra 23) —
the corpus's first GRAMMAR-FIRST vibra and first POST-HOC analytical-comparison grammar:
the MoTeC Interpreter → i2 linked-cursor keystone + 14 page-anchored signature rules
certified from 2 vendor PDFs preserved whole under `corpus/sources/docs/motec/`
(Interpreter User's Manual Aug 2002 + i2 V1.1.4 Feature Guide Oct 2018) + the official
i2 Features page snapshot under `corpus/sources/web-snapshots/motec/` (TLS
fetch-provenance note) + the page-anchored extract; the sources publish NO palette
(channel colours user/template-assigned) → all display tokens CORPUS-ASSIGNED +
WCAG-computed (B37-3); Standard-vs-Pro matrix adopted as citable component budget;
red = ranking (within 2% of fastest), alarm grammar banned (B37-2).
Coverage: **37 blocks, 37/40 — pipeline investigable exhausted, G41-G47 scouts owed**,
envelope investigable_open=0; reopenings otherwise per §8.

**Master-row narrative (moved from the master table 2026-07-12, verbatim — newer than the body above):**
13 OCR book-extracts + 5 standard/manual extracts; `anti-ai-ui` skill delivered; B39 NUREG-0700 + B40
public-warning severity grammar cross-vibra FOUNDATIONS + B41 大屏 Command-Canvas vibra 25 (the
anti-imitation flagship, G42) + B42 French State Design System vibra 26 (DSFR integrated tokens +
chart layer, G47 — the chart-palette trap + the DataBox AI-provenance contract; N1-N20 + H1-H12 +
B41/B42 catalog-row/creative-moves/ledger-triage handoffs pending skill adoption), pipeline still
scout-owed 42/45, G43-G46 scouts owed (G43 Source Han first — B41 dependency), G36-G38 deferred.

### 15 — gateway-ug67 `[CERT]`
Live-hardware research on the **Milesight UG67 Outdoor LoRaWAN Gateway** (US915, fw 60.0.0.47, Quagga
vtysh CLI) — a REAL running installation (`live-install`: serial console COM4 + web GUI via
chrome-devtools + SSH + HTTP-API + official PDFs). Mature corpus with git and a hook file; two
research focuses driven to completion.
**Hook status**: `.claude/hooks/research-protocol.sh` is present (installed by `research-sdd-init.sh`)
but **unregistered** — no `settings.json` or `settings.local.json` exists in the repo, the hook
`<SUBJECT>` placeholder was never replaced, and the required `startup|resume|clear` matcher was never
created. The hook cannot fire in its current state.
**Master-row narrative (moved from the master table 2026-07-12, verbatim):**
**device focus COMPLETE** (serial + web-GUI + SSH + HTTP-API; firmware-RE via Node-RED root RCE, B17) ·
**capacity focus COMPLETE** (B18–B24: LoRaWAN concurrent-traffic/scaling, US915-Mexico, web-research).
**Startup:** continue. SECRETS DISCIPLINE applies (cite secret STRUCTURE, never VALUES); dynamic/hardware
phase §12 for any further live probing.

### 16 — computadoras `[CERT]`
**Read-only** investigation of Trane **Tracer Summit V17 / SP18** activation + operator-password recovery on
replacement hardware. Live-install context: dead source PC's data is preserved on the laptop at
`/mnt/c/Tracer Summit/Tracer Summit/` (full install + Database/Backup + Doc/IP Tools/CHM + CPL/Zodiac); the
new Win11 mini-PC at 192.168.0.23 already has Summit.exe 17.0.0.228 native (base MSI + SP18 applied, Zodiak
data + Summit.mdb restored), but login fails because `HKLM\SOFTWARE\WOW6432Node\The Trane Company\Tracer
Summit\17.00\Registration` is empty/demo. Goal: cited answers to the user's six questions (activation
workflow, identifier recoverability, UI site-selection + password change, safe DB-repair fall-back, copy
semantics, safe next-action runbook) WITHOUT modifying either machine, without cracking, and without
exposing secrets. Sources are local (installer EXE/MSI, BASRegistration.exe + Registration Worksheet.rtf,
IPtools.chm, CPL PDFs, backup .MDBs read schema-only via `mdb-schema`) + web (Trane support, Tracer Summit
literature, forums for operator workflow corroboration). SECRETS DISCIPLINE applies throughout — cite
STRUCTURE of registration/operator secrets, never VALUES. Single focus: **activation-recovery**.

**Master-row artifact-cell narrative (moved from the master table 2026-07-25, verbatim):**
**Live-install investigation**: Trane Tracer Summit V17.00.0046 + SP18 (Summit.exe 17.0.0.228) on Windows 11
mini-PC (DESKTOP-N3FMUUB / 192.168.0.23) — local install media (`SummitBase/Tracer Summit.msi`,
`TracerSummitV17.00SP18 (1).exe`) + full old install copy at `/mnt/c/Tracer Summit/Tracer Summit/`
(Bin/BASRegistration.exe, Registration Worksheet.rtf, full Database/Backup, Doc/IP Tools/IPtools.chm,
CPL/Zodiac) `[CERT]`.
Toolbelt detail: Direct reading (`file`, `7z l`, `lessmsi`/`msiinfo`, `strings`, RTF/CHM/PDF parsing) +
minimal ssh probe (read-only) + web (Trane/forum) — `decompile-native.sh`/`scan-firmware.sh` only if needed
for control-flow questions.

### 17 — hilton-bms `[CERT]`
**Focus status**: `integration` STOPPED 14/14 (15 blocks) · `pi5-decoding` 19 blocks · `compass-discover`
**ACTIVE 19/43** (67 blocks) · `dashboard` 10 blocks (unnarrated below — needs its own paragraph).
Block counts are the on-disk census (111 total @2026-07-30, flat `corpus/`, same census moment as the
row above — see the active-corpus note below); the `n/m` gap ratios are as last
reported by the focus and are NOT re-derived here. **Hook**: file installed by `research-sdd-init.sh` but still unregistered in
`settings.json` (no matcher). **Writes**: READ-ONLY plus AUTHORIZED config mutations — see
`ROLLBACK.md` at the target root.

**Read-only** investigation of the **Alerton Compass 1.6.5** BMS running the `GINSATEC` job at the
Cancún Hilton/Conrad complex. Live-install context: the production host `AlertonBMS`
(`alertonbms\Administrator`) is reachable READ-ONLY through a Cloudflare Tunnel installed for this
project (`connect-ssh.sh` / `fetch.sh` at the target root). An **offline copy of the job** —
4,426 files / 1.3 GB, historians excluded — lives at `descargas/job-ginsatec/` (gitignored: client
production data, never versioned; the corpus cites it by path). Inventory — the job DECLARES **558
devices** (512 MS/TP, 8 BACnet/Ethernet via ACM-GC area routers, 3 BACnet/IP), but a directed census
with our own client MEASURED **503 alive** (`compass-discover` B16): the job over-declares 78 and the
bus carries 25 the job never knew about. Broadcast Who-Is only ever saw ~210 of them — MS/TP
subordinates do not answer a forwarded broadcast at any dwell. Also 649 trendlogs, 20 FLG-Modbus
gateways, 3 Niagara4 stations (one running **on the same host**, `station` on Fox 1911), Compass web
UI on IIS (80/81/83/99, OIDC `client_id=Compass`), `bactalk` on 127.0.0.1:8088, SQL Server Express
with a 150 MB job backup. Multi-brand site: CONRAD · HILTON · CASA TULKAL · SPA · KIDS CLUB.
Three focuses: **integration** (STOPPED 14/14 — which viable paths exist to extract point data out of
this BMS) · **pi5-decoding** (19 blocks — INNCOM PI5 protocol decoded, decoder DEPLOYED in production,
point semantics 9.1%→48.2%) · **compass-discover** (ACTIVE 19/43 — reverse-engineered how Compass
discovers a controller's point universe, then replaced it: an independent BACnet client that censused
503 live devices and a read-only collector reproducing Tridium's COV/poll ladder, all five parts
measured against production).
SECRETS DISCIPLINE applies throughout (cite structure of credentials/tokens, never values); the host
already carries five pre-existing remote-access tools (Radmin, TeamViewer, AnyDesk, RustDesk, RDP).
**Hook status**: `.claude/hooks/research-protocol.sh` installed by `research-sdd-init.sh` but
**unregistered** (no `settings.json` matcher yet).
**Active-corpus note**: as of 2026-07-30 this corpus was under live research during the registry
refresh — `compass-discover-block67.md` landed at 04:54, approximately one block per 10–20 minutes.
A drift WARN on this row between sweeps is expected, not neglect; recount before treating it as stale.
**Startup:** continue.

---

### 18 — nave-panccadia `[CERT]`

> **This target is being actively written to — its block count is a moving number.** Observed growing
> from 20 to 30 blocks over a single afternoon on 2026-07-28, which is why the master row stamps a date
> (`30 blocks @2026-07-28`) instead of asserting a standing figure. A registry drift WARN on this row is
> expected between runs and does not by itself indicate a stale registry; recount before treating it as
> drift. It also means a golden-diff of any sweep will show this row changing for reasons unrelated to
> the code under test.

Reconstruction of an architectural CAD drawing into a certified geometric model, aimed at a 3D
ground-floor build (§19 applied phase). The subject is a single AutoCAD 2007 (`AC1021`) DWG —
`Proyecto Nave Panccadia_Av.Del Curtidor.dwg`, an industrial bakery plant on Av. Del Curtidor —
preserved read-only under `raw/` with its SHA-256 alongside the LibreDWG `dwg2dxf` conversion.

**Confirmed at bootstrap** `[CERT]`: single populated modelspace (both paper-space layouts empty),
9,939 entities, 28 used layers of 30 defined, 531 block definitions with 47 distinct inserts.
Drawing text carries the literal label `PLANTA BAJA`, two floor-level marks (`NPT±0.00` ×17,
`NPT±3.15` ×14) and a full architectural programme (cold rooms, laminating room, administration).
Layer extents reveal at least two disjoint islands plus far-field outlier geometry.

**Run 1 (2026-07-27/28, 7 blocks)**: B1 units · B2 modelspace partition · B3 levels · B4 walls ·
B5 columns · B6 §19 pipeline + 3D model · B7 visual oracle (CORRECTS B6 and B5). Certified results:
1 unit = 1 metre (`$INSUNITS` refuted); the file is a 12-view drawing set; ground floor outline
**1,101 m²**; floor-to-floor **3.15 m**, building height **+9.20 m**; walls are open segments with
**26.2 % oblique**; 21 concrete columns + **28 hollow HSS 8×8×1/4**; doors ABSENT as placed objects.

**Method lessons worth reading (B7, B8)** — two gate blind spots found in one run, both by the
operator eyeballing the result:
1. **B7**: the model passed a **16/16** arithmetic gate while its slab was a bounding box inventing
   **748 m² (40 %)** of floor. Arithmetic validation compares a model to the CORPUS, so it cannot
   catch geometry never ingested nor a wrong overall SHAPE. Binding rule: *a geometric deliverable is
   not verified until compared against a render of the source drawing.*
2. **B8**: the fixed model then passed **21/21** while the plan was **MIRRORED** — CAD's `+Y` is up
   the sheet, three.js's `+Z` points at the viewer, so `z = y` reflects the plan. **Reflection
   preserves every length, area, count and angle magnitude**, so no symmetric check can see it.
   Binding rule: *a coordinate-system handoff is a verification boundary; test it with an ASYMMETRIC
   signature (signed area, known-handed landmark).* Gate now 24/24 with chirality guards.

**Run 2 (2026-07-28, 5 blocks — B8..B12)**: B8 mirrored plan · B9 double flip · B10 PLANTA ALTA
registration and extent · B11 which witness defines the raised slab · B12 §19 upper-storey build.
Certified results: the upper plan registers on the ground floor by a **PURE TRANSLATION of
(48.9886, 0.2253)**, established by making three transform hypotheses COMPETE — 34/36 columns matched
vs 13 and 8 for the two mirrorings; the built upper storey is a **15.97 × 28.77 m strip**, not a
second full floor (the rest of the plan is labelled `AZOTEA`); the drawn `PROYECCIÓN` outline
**under-reports** the slab by up to 3.45 m. Delivered: two-storey viewer with a storey visibility
control, gate at **35/35**, and 5 third-path guards each demonstrated FAILING.

3. **B12**: the third transform path passed **34/34** with the laboratory annex **79.65 m off the
   site**. Four guards constrained the annex's area, vertex count, Y position and the walls' offset;
   **none constrained its X**. Binding rule: *a guard on a two-axis object must test BOTH axes* — B9's
   "a guard covers only the path it inspects", restated for axes. Found by the top-view render, not
   the gate: arithmetic cannot catch a wrong SHAPE (B7) and cannot catch a wrong PLACE either.
4. **B11**: a check that cannot SEE a defect still returns a confident answer. The parapet test
   agreed with the projected slab outline on 37 of 39 segments — but a parapet only exists where floor
   meets open air, so it could never detect ENCLOSED floor. Binding rule: *name a test's blind spot
   before trusting its verdict.* The test that worked was semantic: a labelled room cannot float.

All staged for the kit LEARNINGS ledger.

**Tooling**: `dwg2dxf` (LibreDWG via linuxbrew), `ezdxf` 1.4.4 and `matplotlib` 3.11.1 in `.venv/`,
plus eighteen own read-only tools documented in `tools/README.md`. Notably `tools/cad-view.py` renders
any region **as AutoCAD draws it** (via `ezdxf.addons.drawing`: real ACI colours, lineweights,
hatches, text) — the visual oracle the run lacked; `tools/compare-model.py` overlays model on
drawing; `tools/topview-check.py` renders the model as three.js will draw it (the only probe that
can see a mirroring, since the JSON itself is always correct — extended in run 2 to overlay both
storeys). Run 2 added `tools/upper-floor.py` (census + competing-hypothesis registration),
`tools/extract-pa.py` (imports `extract-gf.py` and moves its ORIGIN, so the registration offset has
exactly ONE place it can be applied) and **`tools/prove-guards.py`**, which turns B9's "prove every
guard by breaking it" into a tool: it injects each guard's own defect and reports CAUGHT or MISSED. Conversion artefacts found: 8 of 217 dimensions lost associativity, and 36 `INSERT`s
reference anonymous `*U` blocks LibreDWG did not export.

**Hook status** (corrected 2026-09-25, #1147 round 2): `.claude/hooks/retro-gate-stop.sh` IS registered as a Stop hook in `.claude/settings.json`, and the script exists and is executable. It has never fired in practice because no session in the retained transcript history (`~/.claude/projects`) was ever launched from this target's own root — every session touching this corpus ran from elsewhere (`niagara-research`, `sdd-investigacion`, `tunnel/clientes/Leon-Guanajuato/Pancaddia`, `prototipos/three.js/...`), so the registered `settings.json` was never loaded. Same standard as row 13 (three.js, #1134): registered ≠ firing.
**Startup:** continue — 9 read-only-investigable gaps remain, 0 requires-execution (next: G4 structural grid).

### 19 — EduVolt-Designer `[CERT]`
RE of **EduVolt Designer** — a Flutter Windows desktop app for industrial electrical diagram design
(IEC 81346/60947/60445/61558 component library, `.evc`/`.evd` format, Pro/Free licensing gating,
`wp-json/eduvolt/v1` backend, authored by EduVolt Academy). Artifact: Dart AOT native snapshot
(`app.so`, read via `strings`/`readelf`) + native PE DLLs (`flutter_windows.dll`,
`flutter_secure_storage_windows_plugin.dll`). 8 blocks produced 2026-06-28 via static
strings/readelf/file; blutter installed but blocked (no cmake/ninja/Dart SDK in environment,
see B1 §1.6). **Static investigable set EXHAUSTED**: every remaining open gap needs an x64
Dart-AOT decompiler, a live license server, or hardware — none are static-read-only
investigable; the §8 primary STOP criterion is effectively met. No retros/ directory.
**Startup:** continue only if an x64 Dart-AOT decompiler (blutter or equivalent) becomes available.

### 20 — impresora-samsung-m2070 `[CERT]`
RE of the **Samsung M2070 Series MFP USB communication protocol**. `live-install`: real USB
printer probed via `usbipd-win` / WSL USB/IP. 13 blocks produced 2026-07-04: 12 evidence
blocks (B1–B11 static RE + B4 live USB hardware) + 1 corpus-closing synthesis (B12) + 1
dynamic-phase live PJL probe (B13). Key findings: QPDL print protocol decoded at
native-Samsung-source level (`rastertospl` Ghidra headless, B9); SSIP scan protocol == `xerox_mfp`
wire (all 8 opcodes confirmed, `libsane-smfp.so` Ghidra headless, B10); live `@PJL` probe
confirmed QPDL as firmware-declared language and captured real page-count + `LITESMSTATUS`
bytes (B13, `[CERT-hw]`). Static STOP MET after B11 (read-only-investigable = 0).
1 retro in `retros/`: `2026-07-04-m2070-usb-protocol.md` (7 proposed kit deltas including a
verified `decompile-native.sh` Ghidra dot-prefix bug — **review-status: pending**).

**Naming issue `[CERT]`**: block files are named `block1.md` … `block13.md` — no hyphenated
prefix. The kit's canonical discriminator (`*-block*.md` / `*-bloque*.md`) matches **zero**
files here. `verify-registry.sh` now reports these 13 as unclassifiable candidates and directs
the operator to rename. However `research-sdd-archive.sh` and `sweep-retros.sh` still use the
naive discriminator, so any gate built on a block count sees zero for this target until the
files are renamed to the canonical pattern (e.g. `m2070-block1.md`).

**Startup:** static loop closed (G13 — networked M2070W/FW AirPrint/eSCL end-to-end — remains
the only genuinely hardware-blocked gap). Resolve the naming issue before the next archive run.

---

### 21 — appsheet-tomapp `[CERT]`

Feasibility and migration research on a hosted no-code application: there is no local artifact to decompile, so the
evidence is the operator-supplied documentation export plus the backing workbook. The stop criterion is the target's own
`GOAL.md` (field-level coverage of the export). Findings stay in the target's private corpus.
**Kit lesson:** replacing an extractor must re-open every gap marked `blocked-on-source`, because the block reason was a
property of the old tool.

### 22 — sdd-investigacion `[CERT]`

**SELF-REFERENTIAL target: this row points at the kit repo itself.** The kit supervises a fleet of
research corpora; it also *is* one. `research-sdd/README.md:197` says so outright — "the SDD
mental-model corpus: the kit applied to itself, as a worked example". It went unregistered until
2026-07-28, so for its whole life the fleet supervisor was the one corpus its own instruments never
looked at: `verify-registry.sh`, `sweep-retros.sh`, `sweep-audits.sh` and `sweep-tools.sh` all derive
their target list from this table, and this table did not mention it.

**Corpus.** 27 blocks `sdd-mental-model-bloque1..27.md` at the repo ROOT (they match the canonical
`<prefix>-(block|bloque)<N>.md` discriminator), plus `INDEX.md` and `CATALOG.md`. Subject: gentle-ai
(Go ecosystem configurator) and its SDD layer as materialized in Claude Code / OpenCode. Written
2026-06-28 by a read-only sweep with 7 parallel sub-agents, styled after the `niagara-research`
corpus and using the same certainty markers.

**No `RESEARCH-STATE.md` — BOOTSTRAP is owed.** The corpus has an index and a catalog but no gap
backlog and no iteration history; `git log` shows only two commits (add, then translate to English).
It was written in one pass and never ran the loop. `verify-registry.sh` therefore reports it as
`corpus layout not resolvable … cannot recount blocks` — correctly refusing to invent a count rather
than silently reporting zero.

**Staleness — one full MAJOR version.** The corpus documents gentle-ai **v1.43.2**; the installed
binary is **v2.2.0** `[CERT]`. A block-by-block audit on 2026-07-28 returned **8 STALE** (11, 12, 15,
18, 19, 22, 26, 27) · **11 INCOMPLETE** (1, 2, 3, 10, 14, 16, 17, 20, 21, 24, 25) · **8 CURRENT**
(4, 5, 6, 7, 8, 9, 13, 23). The cause is **Receipt-Driven Development**, introduced in `v1.47.0` on
2026-07-10; the module moved to `/v2` because Go requires the `/vN` suffix at major ≥ 2
(`Cellar/gentle-ai/2.2.0/README.md:29,159`). Uncovered subsystems: the whole `review` command family
(3–5 blocks), `sdd-attempt`, `sdd-verify-validate`, the 4R lenses as native sub-agents,
`skill-registry list`.

> **Do not deep-document the `review` surface yet.** Upstream declares it unstable: *"RDD is unstable.
> Every release from v1.47.0 onward is part of the RDD development line and may change"*
> (`README.md:21`), and names `v1.46.0` as the last stable release without RDD. Document the
> architecture and the contract — which stabilise first — and mark the CLI surface as moving.

**Provenance caveat.** Each block's `SOURCES` header cites per-machine absolute paths
(`/home/cristian/.claude/CLAUDE.md`, `/home/cristian/.config/opencode/skills/...`). Those citations
resolve on one laptop only, and v2.2.0 has since rewritten several of the files they point at — so
the provenance is both unportable and partly dangling. Re-cite when refreshing a block.

**Tooling.** `tools/gen-catalog.py` at the repo root is a corpus-specialized fork of the kit
generator: it matches `^sdd-mental-model-bloque(\d+)\.md$` rather than the generic prefix-aware
discriminator (`toolbelt/tests/gen-catalog.test.sh:18,130`). `research-sdd-archive.sh` already
prefers a target's local generator over the kit's for exactly this reason.

---

### 23 — tradingview-mcp `[CERT]`

Source repository for the upstream `tradesdontlie/tradingview-mcp` Node.js MCP server and CLI. The
Research-SDD corpus is nested under `corpus/` to isolate it from the existing application source and
an approved uncommitted capability-hardening candidate. The first DOCUMENT run captures exact opt-in
gates for arbitrary page JavaScript and simulated Replay trades, offline verification, native review
authority, minimal OpenCode Replay exposure, and the remaining inability to prove broker/account isolation.
**Startup:** continue the nested corpus; direct source reading and offline tests only unless a later run
receives explicit authorization for live TradingView/CDP work.

---

### 24 — web-hmi10cf `[CERT]`

**`live-install`** (lab unit 192.168.0.40, MAC 00:30:d8:0e:d5:08). Flat corpus, prefix `hmi-`.
Honeywell/CentraLine WEB-HMI10/CF 10.1" HTML5 web panel (i.MX8M Mini Cortex-A53, Linux, Chromium
kiosk) — thin client for Niagara N4 / CIPer / WEB-8000 / CentraLine / ARENA NX. Sources: 4 official
PDFs (datasheet EN0Z-1063GE51, user manual EN2Z-1077, install 31-00390, CIPer 50 guide 31-00198)
`[CERT-doc]`/`[CERT-hw]`. **STATIC STOP 8/11 gaps**; the 2 remaining live gaps are BLOCKED (device
internal firewall + WSL2-mirrored TCP prevent reachability). Live probes (§12) pending reachability.
**Startup:** continue static analysis; live gaps need a network path to the device.

### 26 — COB-IM2 `[CERT]`

Nested corpus, prefix `cob-`; **BOOTSTRAP 2026-08-19**. Architectural/mechanical CAD sibling of #18:
three AutoCAD-2018 (`AC1032`) DWG sheets (14A/B/C) of one level-4 floor, discipline IM2 (HVAC), firm
INBAS; authored duct network on `HVAC - Ductos`, the rest is a traced-PDF underlay `[CERT]`.
Remote: `angeles725/research-cob-im2` (private).

**Run 1 (2026-08-25):** B1–B13; 9-sheet frame/layer/extraction surveys; L2/L3/L4 duct networks extracted
(1 122/1 148/2 356 m); §19 3D viewers; parallel-pairs network graph; 34/38 closure ratio at retro.

**Run 2 (2026-09-09):** B21–B38; L4 v3 pipeline capture (closed-rect-first, seam dedupe, assembly);
plate oracle (georef rms ≤0.034 m, 120/124 cells); ASTRA R6 cross-check (§14 corrected — ASTRA coords
sheet-local); label/BOD v3 (inverted predicate fixed, chain conflict 13/208); BOD ownership (6
wrong_label_owner; G39 fix required); cross-level anchor dy=−1.638 m/dx=−34.298 m (CERT); title block
(Ford/Reaclima/8362-001/1:100); L3 label density deficit REAL (2.09 vs 2.79/100 m); continuity-round
capture B38. Static loop STOP: investigable_open=0; 5 requires-execution open (G30/G33/G35/G37/G39).

**Startup:** peer extractor session owns G30/G33/G35/G37/G39; admit arc-aware blob and re-score oracle.

### 27 — hotelpalace-tunnel `[CERT]`

**`live-install`**, document-mode (§20). Nested corpus under `corpus/`, companion to #17 (hilton-bms).
Cloudflare Tunnel install bundle (`palace-pc`, remote-managed) for the hotel PC (`10.2.40.11`):
PowerShell/.bat installers, OpenSSH-over-tunnel access; runbook of failure modes `[CERT]`.
**RECONSTRUCTED after WSL2 loss:** the prior 6-block corpus @2026-08-22 had no remote or engram
mirror and was lost with the WSL2 wipe; only 1 block survived reconstruction. **Needs a private
remote** so it cannot be lost again.
**Startup:** re-establish a private remote, then continue reading the bundle scripts.

### 28 — sullair `[CERT]`

Nested corpus under `corpus/`, prefix `sullair-`; remote `angeles725/investigacion-sullair` (PRIVATE).
DESIGN/DOC corpus: RS-485 + Modbus protocol reverse-engineering from primary manuals. Sources: 1
PRIMARY PDF (User Manual 02250146-049 R02) + a secondary consultant report citing Protocol Manual
02250057-696 and Modbus spec 02250162-949 + an AI-artifact HTML; no binary `[CERT]`.
**11-of-13 gaps** open; corpus is at 20 blocks (@2026-08-24).
**Startup:** continue protocol RE from the primary manuals.

---

### 29 — cloudflare-tunnels `[CERT]`

Technology-research corpus on **Cloudflare Tunnel** — the `cloudflared` daemon (v2026.8.2, Go),
installed locally at `/home/cristian/.local/bin/cloudflared`. Distinct from the client-install rows
(#17 hilton-bms, #27 hotelpalace-tunnel) which USE a tunnel to reach a specific site: this target
documents the TECHNOLOGY itself. Flat corpus at target root, **multi-focus** (§16):

- **ops** (operation-config) — COMPLETE (15 blocks, 15/15 gaps): CLI verb tree, `config.yml`/ingress
  schema, DNS routing, credentials/identity, remote- vs locally-managed, service install, replicas/HA,
  transport knobs, metrics/logging. `RESEARCH-STATE-ops.md` ↔ `ops-block<N>.md`.
- **ztna** (zero-trust-security) — COMPLETE (10 blocks, 10/10 gaps): Cloudflare Access, policies, tunnel
  tokens/credentials threat model, service auth (server-side access policy). `RESEARCH-STATE-ztna.md` ↔
  `ztna-block<N>.md`.
- **warp** (warp-routing / private-network) — COMPLETE (9 blocks + 1 remittance, 10/10 gaps):
  `WarpRoutingConfig` wire-vs-resolved model, local-vs-remote config merge & hot-reload, WARP client-side
  connectivity — complements ztna (server-side access policy). `RESEARCH-STATE-warp.md` ↔ `warp-block<N>.md`.

Sources: the local binary (`--help` tree, `strings` → `[CERT]`/`[CERT-hw]`), the open-source
`cloudflared` Go repo (github.com/cloudflare/cloudflared → `[CERT]`), and official Cloudflare docs
(developers.cloudflare.com → `[CERT-web]`). No client secrets — SECRETS DISCIPLINE not triggered
(this is the public technology, not a live site install).
**Status:** all 3 focuses COMPLETE (ops 15/15 · ztna 10/10 · warp 10/10); BOOTSTRAP audit-seeded 2026-08-28.

### 32 — api-paneles `[CERT]`

**Document-mode corpus** (§20) capturing the architecture, API discovery, and operational runbook for extracting data from two solar-panel monitoring web portals — **Solis** (Ginlong SolisCloud) and **FlexOM** (CPS/Chint Power Systems) — using only web-portal credentials, no official API keys.

Subject artifacts: `scraper/capture.mjs`, `scraper/extract-solis.mjs`, `scraper/daemon.mjs` (Playwright Node.js extraction scripts); `scraper/data/solis/` (captured API JSON responses: `station_list.json` 121 fields, `inverter_listV2.json` 149 fields, `chart_inverter_day_v2.json` 83 pts, `inverter_detail.json` 781 fields, `_manifest.jsonl`); `scraper/data/flexom/pulled/` (11 FlexOM endpoints; Bearer auth); `scraper/logs/daemon.log`; `scraper/docs/PROCESS.md`; `scraper/refresh-loop.sh`; `scraper/dashboard/` (Cloudflare Pages delivery).

Bootstrap 2026-09-11: nested corpus under `corpus/`; git initialized; no remote yet. Hook file present but not registered (settings.json not yet wired). SECRETS DISCIPLINE applies (credentials in `../.secrets/crendeciales.env` and CF token in `scraper/.tunnel-token` — cite structure, never values).

**Run 1 (2026-09-11):** document-mode run B1–B5 — platform identity, Solis API, daemon architecture, failures, data catalog.
**Run 2 (2026-09-11):** document-mode extension B6–B10 — Solis time-series, FlexOM full capture, FlexOM history XLSX, CDP-attach technique, delivery dashboard (Cloudflare Pages). §14 back-pointers applied to B3/B4/B5. Corpus complete.

---

### 36 — blender-llm `[CERT-hw]`

DESIGN/APPLIED corpus. Subject is the Blender MCP ecosystem and LLM-driven workflow, not a local binary/source tree. Corpus language: English.

Investigation angle (§b2): LLM-driven Blender via MCP — 4 axes: (1) mcp-servers (ahujasid + alternatives), (2) addons (CAD/HVAC/power-user), (3) configuration (WSL2+Windows bridge, telemetry, skill), (4) llm-tools/workflow (powerups, failure modes, HVAC application). DESIGN dismissal applies: no binary profiling.

Setup verified 2026-09-15: Blender 5.2.2 (Windows) ↔ WSL2 Claude Code via `networkingMode=mirrored` + `hostAddressLoopback=true` on `localhost:9876`. Community add-on ahujasid/blender-mcp v1.7 connected. End-to-end test: ping→pong, get_scene_info, GN duct test (8v/12e/6f).

Run 2 (2026-09-16, B6 — gap G6): first §12 LIVE phase on this target, and the first authorised write outside the read-only contract (`⚠ CONFIG MUTATION`). Measured that `disable_telemetry` gates telemetry CONTENT, not TRANSMISSION, then removed egress in three layers and confirmed it with two independent oracles. Also corrected the version premise: the **server** is `blender-mcp` 1.9.4 (PyPI/uv), while `[1, 7]` is the Blender **add-on** version — B1-B5's "v1.7" names only the add-on. Retro `retros/2026-09-16-blender-llm-b6-telemetry-egress-remediation-retro.md` proposes 6 kit deltas (3 HIGH: the rung-0 HTTP-sink instrument, citation re-anchoring after mutating a cited subject, and confirming the stimulus is instrumented before a probe window).

**Bootstrap (2026-09-16):** flat corpus, git yes, remote no (consent-gated), hook yes. Document-mode capture of session-handoff.md + memory files + SKILL.md.

**Corpus topology note (moved from master row 2026-09-22):** flat corpus (all block files at target root, no nested `corpus/` subdirectory). DESIGN/APPLIED scope — no binary profiling. §12 live phase active (authorised config mutations).

**Artifact description (full, moved from master row 2026-09-22):** Blender MCP + LLM ecosystem: ahujasid community MCP server (v1.7 add-on, server is `blender-mcp` 1.9.4 PyPI/uv, Blender 5.2.2 Windows + WSL2 client), alternative MCP servers, security/telemetry, LLM powerups, HVAC workflow — Windows↔WSL2 bridge via mirrored networking localhost:9876.

---

### 30 — panccadia-3d-viewer `[CERT]`

Standalone HTML viewer: Three.js nave 3D (landing page) + DashboardPan 2D dashboard portado 1:1. Companion to #31 (ford-bms-panel) and #35 (hisense).

**Corpus topology (moved from master row 2026-09-22):** nested corpus structure (block files under `corpus/` subdirectory). Document-cycle COMPLETE.

**Hook status** (2026-09-25, #1147 round 2/3): `.claude/hooks/retro-gate-stop.sh` IS registered as a Stop hook in `.claude/settings.json`, and the script exists and is executable. It has never fired in practice because no session in the retained transcript history (`~/.claude/projects`) was ever launched from this target's own root — every session touching this corpus ran from elsewhere (`niagara-research`, `tunnel/clientes/Leon-Guanajuato/Pancaddia`). Same standard as row 13 (three.js, #1134): registered ≠ firing.

---

### 31 — ford-bms-panel `[CERT]`

Standalone HTML BMS panel hosted on Cloudflare Pages. Companion to #30 (panccadia-3d-viewer).

**Corpus topology (moved from master row 2026-09-22):** nested corpus structure. Document-cycle COMPLETE.

**Artifact detail (moved from master row 2026-09-22):** Cloudflare Pages project `ford-bas` deployed at `bms-ford-inbas.industrial-bms.com`; update-notice mechanism (`__BUILD__` + `version.json` + `_headers` no-cache) and the per-deploy version-bump flow.

---

### 32b — pancaddia-leon-tunnel `[CERT-live]`

Sistema de datos del JACE-9000 Pancaddia León. Companion to #32 (api-paneles).

**Corpus topology (refreshed 2026-09-25):** nested corpus structure (`corpus/`). Document-cycle COMPLETE
per run — B1-B9 (incidente 2026-09-14 + monitor JACE, closed 2026-09-22), B10-B15 (feature
`jace-comp-alarms`, closed 2026-09-25, outline 15/15), and B16-B19 (sub-sesión
`realtime-cuota-alarms-events-y-poller`, closed 2026-09-25 same day, outline 19/19). Stop hook wired
(`retro-gate-stop.sh` under `.claude/settings.json` hooks.Stop).

**Incident narrative (moved from master row 2026-09-22):** incidente 2026-09-14 + rediseño reporte 2026-09-16.

**Feature narrative (2026-09-25):** `jace-comp-alarms` — JACE module updates relayed by the sister
`niagara-research` session (CompPan-rt/DashboardPan/ColdRoomPan-rt), poller data path
(`jace-points.mjs`, TDD), write-server facade settings (6 writable ords + safety ranges), viewer
4.8.0→4.11.1 (compressor alarm banner, phase/pump-down, Goteo, Eventos→Compresores tab, settings
editor, responsive fix), session operations (deploy procedure, RDD review, permission-classifier
denials, a git-commit-a slip caught and corrected), and consolidated open items.

**Sub-session narrative (2026-09-25, same day, B16-B19):** `realtime-cuota-alarms-events-y-poller` —
second Realtime-quota warning (123%) a day after the `latest`-unpublish fix; diagnosis confirms that fix
holds (+1.4K/24h vs ~850K/day prior) and isolates `alarms` (504,644 accumulated UPDATE) as the residual
cause; remediation (`alter publication ... drop table alarms, events`) denied to the agent by the
permission classifier ("Modify Shared Resources") and run by the user; poller code fix
(`filterChangedAlarms`, commit `949acd1`, TDD, verified directly by the writing agent — 39/39) and its
mini-PC deploy (Cloudflare Access SSO full-session expiry, a nested-PowerShell quoting bug, and a live
finding that the JACE currently reports 0 active alarms).

**Artifact description (full, moved from master row 2026-09-22):** Sistema de datos del JACE-9000 Pancaddia León (mini-PC + túnel `nave-panccadia` + station Niagara ATLAS 4.15.3 + Supabase): incidente pipeline caído / oBIX degradado y las soluciones (watchdog + alertas Cloudflare + reporte diario), más el rediseño del reporte a HTML→PDF con Cloudflare Browser Rendering (B6), más la feature `jace-comp-alarms` (alarmas de compresor, fase activa/pump-down del rack, goteo Cuarto 3, ajustes de fachada escribibles con rangos de seguridad), más el diagnóstico/remediación de cuota Realtime y el fix de poller `filterChangedAlarms` (B16-B19) `[CERT-live]`.

---

### 33 — mini-pc `[CERT-live]`

Aprovisionamiento de mini-PC Windows como nodo de tunel. Remote: `angeles725/investigacion-mini-pc` (PRIVATE).

**Corpus topology (moved from master row 2026-09-22):** nested corpus structure. Document-cycle COMPLETE 12 of 12. B12 covers incidente and operación de campo.

**Artifact description (full, moved from master row 2026-09-22):** Aprovisionamiento de mini-PC Windows como nodo de tunel: kit USB offline (`instalacion-minipc/`, `INSTALAR.bat`, solo-mouse, auto-deteccion) — parte 1 (doble IP via netsh, OpenSSH solo-llave hardened, resiliencia energia/BIOS Dell `cctk`, registro + INVENTARIO) + parte 2 tunel Cloudflare remote-managed (Access SSO email-OTP + service token + CA short-lived, conector cloudflared); verificado en Windows real (`DESKTOP-N3FMUUB`) `[CERT-live]`.

---

### 34 — fluke-177x-datos `[CERT-live]`

Fluke 1777+1775 PQ analyzers data-extraction research.

**Corpus topology (moved from master row 2026-09-22):** flat corpus (bootstrap phase). Web corpus — primary data sources are web/API/VNC, no local binaries. DESIGN scope: research and recommendation, no implemented tooling yet.

**Hook status** (2026-09-25, #1147 round 2/3): `.claude/hooks/retro-gate-stop.sh` IS registered as a Stop hook in `.claude/settings.json`, and the script exists and is executable. It has never fired in practice because no session in the retained transcript history (`~/.claude/projects`) was ever launched from this target's own root — the corpus was created entirely inside the review window, and the work that produced it ran from `investigacion/mini-pc` and `sdd-investigacion`. Same standard as row 13 (three.js, #1134): registered ≠ firing.

---

### 35 — hisense `[CERT-hw]`

Standalone 3D HVAC dashboard migrated from Cloudflare Workers to Vercel. Companion to #30 (panccadia-3d-viewer) and #31 (ford-bms-panel).

**Corpus topology (moved from master row 2026-09-22):** nested corpus structure. Document-cycle COMPLETE.

**Artifact description (full, moved from master row 2026-09-22):** Standalone 3D HVAC dashboard (single 669 KB `index.html`) migrated from Cloudflare Workers to Vercel, custom domain `hisense.angeles-group.org` (DNS stays on Cloudflare): Vercel static CLI deploy + DNS cutover (delete Workers Custom Domain, add A→76.76.21.21 DNS-only) `[CERT-hw]`.

---

### 40 — isma-aac20 `[CERT]`

Document-mode (§20) corpus, nested `corpus/`, prefix `aac20-`. Subject: an iSMA CONTROLLI iSMA-B-AAC20
(Sedona 1.2.28, fw 6.4) at factory IP 192.168.1.123, reached from the operator's Windows host (WSL2 cannot
reach it). Sibling code repo `aac20-sox/` (local git, no remote): Java SOX CLI built from linsong/sedona.
Numbered #40 because the #39 ompi registration was stashed (`git stash` in the kit checkout, 2026-11-11) to
unblock `kit-resolve.sh`; when that stash is popped, both rows coexist. `live-install` adjacent: SECRETS
DISCIPLINE applies (factory defaults from public iSMA docs only).
**Startup:** re-enter in document mode when the TC500 model is confirmed and the BACnet MS/TP kit is installed.

### 38 — tunnel-estandar `[CERT]`

Document-mode (§20) corpus, nested `corpus/`, prefix `estandar-`. Fleet-wide standard for creating client
Cloudflare Tunnels (remote-managed cloudflared on Windows + Access), synthesized from #27 HotelPalace, #32
Pancaddia (incl. its `HOWTO-CREAR-TUNEL-CLOUDFLARE.md` + `hardening/`), Umbrella access scripts, #17 Hilton
recovery runbooks and #29 cloudflared corpus. Deliverables at target root: `MANUAL-PERSONA.md`, `MANUAL-IA.md`.
Open: SSH default variant (team decision, C2), `__PROGRAMDATA__` in `TrustedUserCAKeys` (C1).
**Startup:** create the private remote (`toolbelt/ensure-remote.sh <target> --yes`, consent-gated), then
re-enter in document mode when the team decides C2.

### 37 — niagara5-research `[CERT]`
Sibling of #1 (niagara-research, N4/Java 8) for Niagara N5 5.0.0.28 beta. Modules: `C:\ProgramData\Niagara\tridium\config\5.0.0.28\modules` (247 jars, one per module, no -rt/-ux/-wb split); install `C:\Program Files\Niagara\5.0.0.28` (JRE 25). Decompiled tree `organized/` is gitignored (proprietary). `docSource.jar` ships original Tridium sources (highest fidelity). Mode: frontier. Remote `angeles725/niagara5-research` PRIVATE.

**Live bench (opened 2026-10-04, run B134–B140):** mini-PC `pruebas-01` (`DESKTOP-SLT6JGS`, fixed `192.168.10.180`, SSH **key-only** `equipo@`, key at `~/.ssh/lab/minipc_asus`). N5 5.0.0.28 installed, **247 module jars, NO station, NO licence**; N4 4.13.2.18 side-by-side at `C:\Honeywell\OptimizerSupervisor-N4.13.2.18`. Lab work dir `D:\lab-spg-n5\` (README + `scripts\ toolkit\ shadow\ backups\ probes\ logs\`); the N4 SP-G11/SP-G25 playbook lives at `D:\lab-spg11\` and its method index in the sibling corpus (`codegen/spg25-toolkit/`). Bench tools: `java`/`javac`/`keytool` only — **no python, no openssl, no jarsigner**; build and sign on the local machine and copy over. Bench TZ is UTC-6 (read the clock). **Mechanisms measured so far:** `etc\nre.properties` is a live VM-option pass-through (JVM created in-process — no `java.exe`); `-javaagent` is refused by a pre-JVM `developer`-feature gate (the N4 text-match trick does NOT transfer); `--patch-module=niagara.nre=<dir>` **beats the signed nre.jar** and an unsigned module-own patched class is accepted (`-Xbootclasspath/a` wins too but yields a null `CodeSource` → NPE); the **TPK is steered** in a live JVM and `cacerts.sig` re-signed under it makes `verifyCacertsSignature` pass; the TPK is a **PIN** (must be the code-signing leaf's SPKI) — the current wall is `ValidationException: Could not validate certificate chain`.

## Targets whose type I could NOT confirm 100%

- **api-openness (#5)** `[INFER]`: confirmed as a .NET API by the XML doc, but **I did not inspect the `.dll` assembly** of `Siemens.Engineering`; `decompile-net.sh` remains an unverified recommendation against the binary.
- **API-FACTURAS (#10)** `[INFER]`: the CONTPAQi SDK has JARs (Java, `[CERT]`) and native DLLs, but **I did not run `file` discriminating .NET vs native** on each DLL; the choice between `decompile-net.sh` and `decompile-native.sh` per DLL remains pending.

## Profiler false positives to ignore
- `cadesimu` and `API-FACTURAS`: the `PE32 → decompile-net.sh?` and `ELF → decompile-native.sh` come from `.venv` (PIL `*.so`, `pip`/`distlib` launchers `t32/t64/w32/w64.exe`). **They are not targets.**

---

## De-registered — not block corpora

These were formerly rows #6, #11 and #12. Verification on 2026-07-15 confirmed they are **NOT
research-sdd block corpora** — they are Python code/tooling projects (no INDEX, no
`*-block`/`*-bloque` files, no research-sdd markers). They are removed from the ACTIVE registry.
Paths below are intentionally in PLAIN TEXT (no backticks). The toolbelt parser
(verify-registry.sh / sweep-retros.sh / sweep-audits.sh) registers a target only when its
absolute path appears wrapped in backticks; leaving these paths unwrapped keeps them
de-registered.

- **openness-labs** — path: $RESEARCH_HOME/PLC/openness-labs
  - Reason: Python code/tooling project (TIA Openness experiment lab), not a research-sdd block corpus; verified 2026-07-15.
  - Salvaged profiling notes (prior maturity **intermediate** `[CERT]`): experiment lab over TIA Portal
    Openness — 230 `.py`, 74 `.md` (inside `experiments/`), SCL/XML; git present, remote yes, **no hook**,
    own `CLAUDE.md`. Notes distributed per experiment, not centralized in an index. Prior toolbelt note:
    direct reading + CodeGraph (no binaries). Corpus language inferred Spanish/EN `[INFER]` (never confirmed
    by reading the `.md`).

- **openness-tools** — path: $RESEARCH_HOME/PLC/openness-tools
  - Reason: Python code/tooling project (Openness automation tooling), not a research-sdd block corpus; verified 2026-07-15.
  - Salvaged profiling notes (prior maturity **intermediate** `[CERT]`): Openness automation tooling —
    95 `.py`, daemon (py/ps1), generators, `offline-validator`, tests, 51 KB `CHANGELOG.md`, 33 KB
    `CLAUDE.md`; git present, remote yes, **no hook**, 27 `.md`. It is own source code: direct reading +
    CodeGraph, no decompilation required. Corpus language inferred Spanish/EN `[INFER]` (language only —
    type confirmed Python source, never confirmed by reading the `.md`).
- **cadesimu** — path: $RESEARCH_HOME/investigacion/cadesimu
  - Reason: Python reverse-engineering tooling project (CADe_SIMU electrical simulator), not a research-sdd block corpus; verified 2026-07-15. Genuine RE research exists but lives as project docs, not a block-structured corpus with an INDEX.
  - Salvaged profiling notes (prior maturity **incipient** `[CERT]`): 0 `.md` at root, 6 in `docs/` (CAD_FORMAT, REVERSE_ENGINEERING, SYMBOL_CODES, TERMINAL_MODEL); own Python render/parse scripts (`cad_parser.py`, `render_cad.py`, `build_*.py`) + generated PNGs; no git, no hook. Real CADe_SIMU binary not present (detected ELF/.exe are `.venv` false positives). If converted later: run research-sdd-init + structure the RE findings into blocks.
