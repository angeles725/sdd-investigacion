# Doctrine diet — plan (kit issue #2204, decision D7)

Source: `odd/tasks/overengineering-audit-2026-11-28.md` (D7, section 9 items 3-6) and issue #2204 (`status:approved`).
Goal: same rules, far less always-loaded text. Target (D7): the always-read METHODOLOGY core (HOT-CORE) toward
**40,000 characters**; the budget constant in `hotcore-budget.test.sh` goes DOWN in the same commit as every text
move (ratchet), at most 5% above the new measurement. Branch `docs/doctrine-diet-2204`, base `origin/main` 07ef9dee.

## 1. What a research session loads today

Measured 2026-11-29 on 07ef9dee with `wc -c` (bytes) and a script that sizes each `## N.` section the way
`hotcore-budget.test.sh` does (T7). Characters differ from bytes by the UTF-8 multibyte marks (≈ 0.8%).

| Item | Lines | Bytes | Read when |
|---|---|---|---|
| METHODOLOGY.md HOT-CORE (§1 §2 §3 §4 §7 §8 §8b §9 §11 §17) | 905 | 95,024 (≈ 94.3k chars) | once per context |
| METHODOLOGY.md, rest of the file (SITUATIONAL §3b §5 §6 … §23) | 3,775 | ≈ 420,300 | when the phase fires |
| `skills/research-sdd/SKILL.md` | 317 | 29,196 | skill launch |
| `PROMPT-LOOP.md` | 1,369 | 138,018 | the loop prompt, every context |
| `PROMPT-LOOP-APPENDIX.md` | 1,070 | 93,922 | on demand, by anchor |
| `TARGETS.md` (Always read first, item 2) | — | 83,443 | per target start |
| `toolbelt/tool-registry.md` (item 3) | — | 208,706 | per target start |
| SessionStart cards | — | budget < 8,000 chars (`kit-session-cost` spec) | session start |

SessionStart cards were NOT re-measured here: `verify-session-budget.sh` needs a target with
`.claude/settings.json` (an empty target prints `absent-input`). The only figure I can cite is the #2128 incident
(decoded 9,514 / 9,578 characters, before its fix); measure it in the slice that touches the hooks.

HOT-CORE by section (bytes; the order of slices follows the size column):

| § | Title | Before S1 | After S1 | Main content type |
|---|---|---|---|---|
| 8 | Stopping criterion | 34,254 | 28,447 | rules + reopen / frontier / model-tier / saturation instrument text |
| 3 | Provenance markers | 13,921 | 13,360 | marker table, ~20 situational usage rules, sub-conventions |
| 11 | Self-verification | 12,313 | 10,907 | per-block checks + instrument detail + incident notes |
| 8b | Gap-backlog cell grammar | 9,962 | 9,962 | grammar tables (rules) + migration list + child-gap grammar |
| 1 | Guiding principle | 6,871 | 6,871 | not yet read for this plan |
| 7 | State and memory | 5,573 | 5,573 | not yet read |
| 4 | Anatomy of a block | 5,419 | 5,419 | not yet read |
| 9 | Golden rules | 3,914 | 3,914 | not yet read |
| 2, 17 | Phases, resume | 1,150 + 1,647 | same | small |
| | **HOT-CORE** | **95,024** | **87,250** | |

## 2. Honest size of the target

Rationale / incident / example moves alone, at the rate slice 1 measured (8.2% of HOT-CORE for 42 fragments from
three sections), will not reach 40,000: I estimate 65-75k characters after the rationale-only slices below.
Closing the rest needs a decision this plan does not take: **demoting situational rules** (reopen / frontier /
campaign / instrument-semantics paragraphs of §8, §8b child-gap grammar, §3 situational usage rules) from HOT-CORE
to SITUATIONAL sections with named triggers, as the tier model already does for §5, §6, §12 …. That changes WHEN a
rule is read (still mandatory when its trigger fires), not WHAT the rule says, but it is a doctrine change and
needs the maintainer's OK before slice 6. Acceptance of #2204 also asks for an A/B on one real target (loop
continues, STOP honored, blocks verify); no slice here has run it.

## 3. Rules every slice follows

- A **rule** is an imperative the loop must follow. Rationale, measured incidents, history, worked examples and
  instrument descriptions move; every rule sentence stays in the core. When in doubt the sentence stays.
- Moves are done by script (`/tmp` scratch, exact start/end markers, asserted unique), never retyped, so a moved
  fragment is byte-identical. Proof per slice: each fragment is found verbatim in its new home AND in the parent
  commit's METHODOLOGY.md AND absent from the new METHODOLOGY.md; a token-multiset diff shows nothing else left.
- Where text left, a `[why:KEY]` tag stays; its anchor is `### KEY` in
  `research-sdd/docs/doctrine/METHODOLOGY-RATIONALE.md` (the METHODOLOGY header explains the convention once).
  Pure evidence pointers with no reason stay in `docs/METHODOLOGY-PROVENANCE.md`.
- Before moving, grep tests (shell + Go) for the phrases; a pinned phrase stays or its suite is updated in the same
  commit and the report says so. Slice 1 found none pinned in METHODOLOGY.md.
- `HOTCORE_BUDGET_LINES` / `HOTCORE_BUDGET_BYTES` are lowered in the same commit to measurement + < 5%.
- Each slice ≤ ~400 changed lines (a moved fragment counts twice: removed and added).
- Suites per slice, `--prove-teeth`, session vars unset: `hotcore-budget`, `doctrine-absence`,
  `skill-invariants`, `ci-workflow-doc-consistency`, `verify-doc-consistency`, plus any suite that reads
  METHODOLOGY.md (`grep -l METHODOLOGY.md research-sdd/{toolbelt,install}/tests/*.test.sh`).

## 4. Slices, in order

| # | Slice | Text moves | Estimate (bytes out of HOT-CORE) | Status |
|---|---|---|---|---|
| S1 | Rationale, incident notes, examples in §3, §8, §11 | 42 fragments → `METHODOLOGY-RATIONALE.md` §3 / §8 / §11 (36 anchors) | −7,774 (measured) | **done** |
| S2 | §8 remainder (mode definitions, cadence/model rationale, pause contrasts, examples) + `doctrine-absence` walk over `docs/doctrine/` (pulled forward from S9) | 20 fragments → `METHODOLOGY-RATIONALE.md` §8 (15 anchors) | −1,978 (measured; estimate was −5k to −8k) | **done** |
| S3 | §8b: intro rationale, fleet counts, R4 parser notes | 13 fragments → `METHODOLOGY-RATIONALE.md` §8b (9 anchors); grammar tables and regexes stay | −2,513 (measured) | **done** |
| S4 | §3: usage-rule rationale and worked cases, verdict logic of "Sealing [CERT] adversarially" | 14 fragments → `METHODOLOGY-RATIONALE.md` §3 (11 anchors) | −1,318 (measured) | **done** |
| S5 | §1, §4, §7, §9, §11 remainder: read, then same treatment | → `METHODOLOGY-RATIONALE.md` | −2k to −4k (estimate; sections not read yet) | |
| S6 | **Item 5** (needs the SKILL.md path `research-sdd/skills/research-sdd/SKILL.md` and `render-profile*`/`profile-invariants*` in the edit surfaces): one copy of the HOT-CORE / SITUATIONAL tier lists (see section 5) | SKILL.md bullet + PROMPT-LOOP "Always read first" item 1 collapse to a reference | net ≈ −0.9k over the three files (−3.7k out, +2.5k tier map, +0.3k references); HOT-CORE unchanged | |
| S7 | Maintainer decision (section 2): demote situational rules of HOT-CORE to SITUATIONAL | whole paragraphs → new `###` SITUATIONAL sections with triggers; tier lists updated in the one copy | needed for 40k; size depends on the decision | blocked on OK |
| S8 | PROMPT-LOOP.md (138k) and SKILL.md (29k) pass: special cases to the APPENDIX by anchor (existing pattern), launcher text deduplicated | → `PROMPT-LOOP-APPENDIX.md` | separate budget; not in D7's number | |
| S9 | A/B on one real target (the `doctrine-absence` walk part moved to S2) | loop continues, STOP honored, blocks verify | n/a | |

Measured yields (S1 −7,774, S2 −1,978, S3 −2,513, S4 −1,318 bytes) show that rationale-only moves have little left
in §3, §8 and §8b: a paragraph-by-paragraph check of §8 found almost no verbatim overlap with PROMPT-LOOP.md
(0-26% of 5-word windows per paragraph), so "collapse to a pointer" is paraphrase removal, not dedupe, and is a rule
move. All slices share ONE rationale file (`METHODOLOGY-RATIONALE.md`), not the separate files first planned, so the
`[why:KEY]` convention names one document. Budget margins are about 1% from S2 on (not 5%) so the previous
slice's text fails the new budget. `retired-phrases.txt` still describes the old walk scope in its header comment
(outside the edit surfaces of this task).

## 5. Item 5: duplicated tier lists (SKILL.md vs PROMPT-LOOP.md)

Today the HOT-CORE and SITUATIONAL §-lists are written twice, by hand:
`skills/research-sdd/SKILL.md` step 1 (the `HOT-CORE —` and `SITUATIONAL —` bullets, 2,492 bytes, with triggers) and
`PROMPT-LOOP.md` "Always read first" item 1 (1,235 bytes, bare §-lists). `hotcore-budget.test.sh` T1 / T2 exist only to keep
the two copies equal (kit issue #962 found §3b, §8b and §20b missing from both).

Proposal: ONE copy, in METHODOLOGY.md as a short "Tier map" under the header (the file that owns the sections;
the SKILL.md version, with triggers, ~2.5k bytes). SKILL.md and PROMPT-LOOP.md each keep one line: "Read METHODOLOGY.md in two tiers; the tier map is
its first block" plus the cadence slot markers, which `render-profile` / `profile-invariants` pin.

Cases of `hotcore-budget.test.sh` after S6 (42 checks incl. teeth today):

| Case | Fate |
|---|---|
| T1, T2 (SKILL vs PROMPT-LOOP set equality) | **retire**, with their teeth: nothing left to compare |
| T3, T3b (§8b in HOT-CORE only) | keep, re-anchored on the single copy |
| T4, T4b, T5, T5b (§3b / §20b in SITUATIONAL, trigger text bounded) | keep, re-anchored |
| T6 (every numbered section in exactly one tier) | keep: it is the orphan-section guard |
| T7 (size budget; id list is read live from the tier list) | keep; the id list moves to the single copy; budget lowered |
| T8 (every §-token names a real section), T9 (no numbered-looking heading the parser rejects) | keep |

S6 touches `render-profile` / `profile-invariants` expectations about the slot markers: those suites are outside
the surfaces this task may edit, so S6 needs its own edit-surface approval.

## 6. Results ledger (fill per slice)

| Slice | HOT-CORE lines / bytes | `HOTCORE_BUDGET_LINES` / `_BYTES` | Commit |
|---|---|---|---|
| base | 905 / 95,024 | 920 / 100,000 | 07ef9dee |
| S1 | 841 / 87,250 | 880 / 91,000 | 9d0e23af (PR #2941) |
| S2 | 826 / 85,272 | 835 / 86,000 | c383fb15 |
| S3 | 817 / 82,759 | 825 / 83,500 | 3b2acfac |
| S4 | 811 / 81,441 | 818 / 82,200 | 9de8309d |

HOT-CORE after S4: 81,441 bytes (−14.3% from base). The D7 target of 40,000 characters needs S7.
