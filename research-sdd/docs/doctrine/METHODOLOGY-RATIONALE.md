# METHODOLOGY rationale, measured incidents and worked examples

Not an operating rule: read it only to audit why a rule in `research-sdd/METHODOLOGY.md` exists. Kit issue #2204
(doctrine diet) moves rationale, incident history and worked examples out of the always-read HOT-CORE sections into
this file, one anchor per moved block. Every fragment below is the original text, verbatim; the rule sentence it
annotated stayed in METHODOLOGY.md and now carries a `[why:KEY]` tag whose anchor is `#KEY` here. Per-rule evidence
pointers that carry no reason of their own stay in [`METHODOLOGY-PROVENANCE.md`](../METHODOLOGY-PROVENANCE.md).

## §3

### s3-taxonomy-history

From §3, Taxonomy decisions under load (kit issue #433):

Several runs proposed new meanings for existing markers; absorbing any one alone would have split the
taxonomy, so they were decided together:

### s3-static-defect-sibling

From §3, Static-defect / runtime-exploitability split:

(This is the static-authoring sibling of §12's post-live CONFIRMED/GATED/DEFERRED
  verdicts.)

### s3-live-wins

From §3, The live system wins:

(e.g. B64 refuted B55 §55.3 against the real
  LOGO!)

### s3-breadth-example

From §3, Certainty RANK ≠ INFORMATIVENESS:

(A live station's default dashboard showed 2 cards `[CERT-live]` while a real on-disk
  config held the true 20-type / 26-card catalog.)

### s3-contract-mismatch

From §3, Verify the DATA against the declared contract:

A contract
  mismatch that goes unrecorded corrupts every downstream block that cites the erroneous value.

### s3-infer-examples

From §3, [INFER] sub-convention — a "corpus-assigned" value:

(used
B21→B28 in the dashboards corpus)

From §3, [INFER] sub-convention — a "computed-value":

Example: an airtime table computed via the
`[INFER — computed via Semtech AN1200.13]` formula, cross-checked against an earlier block's published anchors.

### s3-engram-mirror

From §3, Engram `#id` is NOT a valid `[CERT]` citation:

A block that cites `engram #N` as `[CERT]` is not reproducible — a reviewer cannot follow that citation to the source.

### s3-physical-inspection

From §3, Physical-inspection evidence:

This extends the probe-output citation format to visual captures;

### s3-tracker-close

From §3, Tracker-close is not a fix in your build:

The installed/live evidence outranks the tracker exactly as live outranks doc.

### s3-in-code-comments

From §3, In-code maintainer comments are primary-source evidence (example):

(e.g. `"never call X from here — not thread-safe, silently lost"`)

From §3, In-code maintainer comments are primary-source evidence (why first-party):

— it is first-party, versioned, and co-located with the implementation

### s3-capability-enabled

From §3, CAPABILITY ≠ ENABLED:

A `[CERT-web]`
  "supports" claim and a `[CERT-hw]` "enabled right now" claim answer different questions; conflating them
  inflates the attack surface assessment (cf. §12 GATED-BY-DEPLOYMENT).

### s3-per-record

From §3, Per-record certainty for heuristic datasets:

A single block-level confidence annotation
  is unusable downstream;

### s3-negative-existence

From §3, Negative-existence claims carry the same open-it obligation (example):

("no `com.tridium.niagarad.license.*` exists in `niagarad.jar`")

From §3, Negative-existence claims carry the same open-it obligation (symmetry):

— the same discipline that requires a positive claim to cite the opened source applies symmetrically to absence

### s3-corpus-assigned-why

From §3, `[INFER]` sub-convention — a "corpus-assigned" value:

It stays `[INFER]` because the tool verifies FITNESS, not provenance —
the literal value is still the researcher's, not the source's.

### s3-computed-vs-assigned

From §3, `[INFER]` sub-convention — a "computed-value" (contrast with corpus-assigned):

It differs from the corpus-assigned case in BOTH halves:
the value comes from a formula (not a named role), and the verification is a cross-check against a published
anchor (not a tool certifying fitness, as WCAG contrast does).

### s3-live-vs-doc

From §3, When `[CERT-live]` and `[CERT-doc]` disagree:

; the two ranks answer different questions

### s3-seal-verdict

From §3, Sealing `[CERT]` adversarially (verdict logic):

KILL on majority-refute of VALID votes (`>= ceil(valid/2)`); `INSUFFICIENT` below a quorum of 2 or when surviving skeptics carry a mean `confidence` below 0.7 (backward-compatible: confidence-less votes keep plain SURVIVES).

From §3, Sealing `[CERT]` adversarially (cost):

LOCAL `file:line` claims are cheap (skeptics read the cited source, no web); web-verifiable claims are expensive.

## §8

### s8-backlog-rarely-empties

From §8, `tried:` clause for blocked entries:

(The backlog rarely empties — each block uncovers 1-4 new gaps; exhaustion of the
   *read-only* subset is the real terminator.)

From §8, `tried:` clause for blocked entries (coverage identity):

(exactly one term of the coverage
identity)

From §8, `tried:` clause for blocked entries (enforcement):

; `derive_missing_tried` (P23) is `needs:`-anchored and WARN-only, so no pre-closure enforcement
is lost.

### s8-blocked-subtypes

From §8, `blocked-by-design` vs `blocked-on-live-arrival`:

the evidence already describes WHY each alternative was ruled
out; naming the sub-type tells a future reader whether to await hardware or treat the gap as permanently
static-only.

### s8-typed-row

From §8, A refused or deferred-by-policy step must become a typed backlog row:

it cannot be found by `verify-state.sh` derivation, does not appear in `investigable_open`,
and silently vanishes when the loop advances. A typed gap row is recall-findable; a prose note is not.

### s8-sub-line

From §8, Apply the stopping criterion to sub-lines too:

A bounded "we cannot answer X because the data has property Y" is a real finding that converts an
open loop into a closed one; a pause deferred to "later" is not. This is the §8 stopping criterion
applied at sub-line granularity rather than corpus granularity — the same rule, one level down.

### s8-long-analysis

From §8, A long analysis is justified by a question only it can answer:

A running Ghidra decompile does not earn priority over a
`llvm-pdbutil` census that already produced the same answer in minutes — the question is answered,
and continuing is waste, not rigor.

### s8-saturation-prompt

From §8, Saturation is a soft REVIEW prompt:

The backlog rarely empties (each
block uncovers 1-4 new gaps), so a subject can be substantively SATURATED long before the criteria above
fire.

From §8, Saturation is a soft REVIEW prompt:

; it complements the §8 STOP decision by flagging a diminishing-returns subject for human/agent review

### s8-saturation-cell

From §8, The saturation prompt reads the `New gaps uncovered` cell by header name:

measured on
the fleet before kit issue #420, 35 of 50 iteration-history tables were unreadable to the saturation parser, and
the dominant residue was identifier lists. **Instrument (as of #420, merged 0df9a51):** `research-sdd-status.sh`
selects the column by header name (`New gaps` / `Nuevos gaps`, never by position); each cell counts as its
leading integer (`3`, `+1`, `3 new`) or `0` for the `none…` / `ninguno` family; gap-id lists, `—` and empty cells
are REPORTED as unreadable — `unreadable window — N of last 3 rows unrecognised (forms: …)` when they sit in the
window, a `[WARN: N of M rows unreadable]` suffix when older — never guessed; a table with no such column prints
`no New-gaps column (header: …)`.

From §8, The saturation prompt reads the `New gaps uncovered` cell by header name (unnumbered rows):

Structural rows with no iteration number (`—`-indexed bootstrap, reopen and synthesis rows) are not iterations:
kit issue #449 excludes them from the last-3 window with a visible `[N unnumbered row(s) excluded]` note and,
when the latest row is an unnumbered row that seeded gaps, appends `latest unnumbered row seeded N gaps — not
yet an iteration` (`research-sdd-status.sh`, kit issue #449).

### s8-load-bearing

From §8, LOAD-BEARING-ANSWER-COMPLETE:

This is distinct from the focus-closing
synthesis (which fires at FOCUS-level exhaustion): the intermediate synthesis checkpoint lets a focus
accumulate secondary evidence without obscuring that the primary question is already settled. A gap
labeled "secondary detail — does not change composition answer" at this checkpoint is honest about its
weight; a focus that skips this checkpoint forces the reader to re-derive primacy from the block sequence.

### s8-negative-proof

From §8, A gap closes on a negative finding too:

(Proven on protocols B136: the Sox gap was closed by demonstrating Sox's absence across 973 jars,
cited.)

### s8-active-close

From §8, ACTIVE CLOSE:

A gap declared closed without an active-close audit may carry unacknowledged scope gaps and inherited assumptions — two of the most common sources of false closures in multi-block campaigns.

### s8-subject-coverage

From §8, Coverage over the SUBJECT is a second, different metric:

Measured on niagara-research: 318
top-level modules with Java, 170 cited by some block, 148 (47 %) never cited by any of 763 blocks, while every focus
reported its known-gap ratio honestly.

### s8-cited-basename

From §8, A unit counts as CITED only when one of its unambiguous file basenames appears:

Measured on niagara: bare-stem matching turned `This.java`, `Open.java`, `User.java` from bundled third-party code into false citations and hid ~91 uncovered modules.

### s8-counters

From §8, Gap counters are NOT mutually exclusive:

A gap that carries `Priority: deferred` AND `Status: requires-execution` AND appears under `## Blocked gaps`
is counted in `deferred_open`, `requires_execution_open`, AND `blocked_open` — all three. This is correct:
one gap satisfies all three conditions.

### s8-known-gaps-live

From §8, `known_gaps` DENOMINATOR MUST BE LIVE:

A stale denominator inflates the coverage ratio: a run that closes 10 gaps against a 10-gap bootstrap reads 100 % even when it seeded 4 new gaps it never addressed.

From §8, `known_gaps` DENOMINATOR MUST BE LIVE (caveat b):

`verify-state.sh` CHECK 3 WARNs only on two-or-more DISTINCT denominators among the canonical coverage lines OUTSIDE the `## Iteration history` table (which it strips first); it never reads the envelope `known_gaps` field. Only CHECK D's corner (`gaps_closed == known_gaps` while investigable gaps remain) is enforced automatically; general `known_gaps` drift (a stale denominator with open gaps still counted) is now partially enforced: a new WARN-only CHECK H (search `IDENTITY-SUM-CHECK` in `verify-state.sh`) flags drift in this identity (it adds the derived in-place-blocked term of §21.1; absent OR non-integer `deferred_open` is treated as 0), though it remains advisory (WARN, not FAIL).

### s8-paused-operator

From §8, OPERATOR-DIRECTED PAUSE is a named pause type:

(Source: niagara optimizer-docs)

From §8, OPERATOR-DIRECTED PAUSE is a named pause type (cross-reference):

PROMPT-LOOP step 7 (STOPPING → RETRO CHECKPOINT) carries the loop-step mirror of this rule and defers to this §8 rule for the `PAUSED (operator-directed)` label.

### s8-delegate-heavy

From §8, Delegate heavy sweeps for loop longevity:

A closed loop dies at compaction.

From §8, Delegate heavy sweeps for loop longevity (context hygiene):

This is context hygiene, not a speed trick — every inline decompiler dump shortens the loop.

### s8-model-confirmed

From §8, Multi-phase workflows and delegated research MUST assign a model per effort level:

— confirmed by `adversarial-verify.js` (`// MODEL: skeptics run
on model:'sonnet'`) and model-tiers.v1.md §1 ("4R review lenses" listed under structural
tier)

### s8-verify-sonnet

From §8, Verify stays on `sonnet`:

A `haiku` verifier lacks the
reasoning depth to catch subtle mis-certifications and produces false `[CERT]` without the oversight
the step exists to provide.

### s8-reopen-examples

From §8, Reopening a STOPPED loop for a bounded experiment (single question):

(logosoft
B76: one hardware question)

From §8, Reopening a STOPPED loop for a bounded experiment (multi-gap):

(three.js run 2: four new gaps G16-G19 plus two
rescoped)

From §8, Reopening a STOPPED loop for a bounded experiment (SCALING):

(three.js: 32 gap-backlog + 32 iteration-
history rows across 5 reopens in one file)

From §8, Reopening a STOPPED loop for a bounded experiment (pause contrast):

NOTE — this paragraph is for
a genuinely-EXHAUSTED STOP reopened for NEW work; resuming a focus that merely PAUSED on the budget cap with
gaps still queued is lighter and needs no new authorization (see "PAUSED (budget-cap) ≠ STOPPED" above).

### s8-grade-upgrade

From §8, A STOPPED focus may also be reopened to raise its evidence grade:

This category is legitimate and distinct from churn: the 2026-08-07 platform-native Ghidra sub-pass reopened a STOPPED native-decompilation focus to upgrade strings/RTTI evidence to decompiled function bodies, and surfaced 4 security facts that lower-fidelity evidence had not reached.

### s8-live-injection

From §8, Live backlog injection ≠ reopening a STOPPED loop:

This is LIGHTER than the reopen above, which re-arms a genuinely-exhausted STOP for NEW work with its own
budget: here the loop never stopped, so the new gaps just extend the queue it is already draining (e.g. a
backlog widened mid-run with `+BG13 modernización` and `BG11 → chihuahua` at the user's request).

### s8-document-cadence

From §8, Documenting a problem is part of finishing it:

This is guidance about WHEN to write,
not a new instrument or a new failure mode: the §7 `undocumented_findings` counter already tracks whatever
is genuinely undocumented (a `mem_save` with no block), and it clears the moment the block is written,
however late. A block written late and then decremented to 0 is not "still undocumented" under this rule —
it is exactly what §7 already calls done. The reason to write promptly is not to avoid inventing debt the
counter would otherwise miss; it is that a delayed write-up is where the root cause gets lost and a symptom
gets mistaken for it.

### s8-gap-split

From §8, Static+live gap-split rule:

an unsplit gap loses its
static work permanently when the loop exits.

### s8-identity-examples

From §8, Identity negatives ≠ feature absence (external-URL sweeps):

, e.g.
no `three` dependency, a different renderer stack

### s8-pre-stop-dump

From §8, Pre-stop artifact audit:

An uncited dump is body-grade evidence that
was acquired but never captured — a false-negative exhaustion signal.

### s8-coverage-universe

From §8, The coverage universe is DECLARED, never inferred:

(bundled third-party libraries such as commonsIo, hsqldb, qpid)

From §8, The coverage universe is DECLARED, never inferred (hidden defaults):

A hidden default exclusion list would be an inferred universe.

### s8-paused-budget

From §8, PAUSED (budget-cap) ≠ STOPPED (exhaustion) (consolidation):

— a run worth pausing is usually worth consolidating

From §8, PAUSED (budget-cap) ≠ STOPPED (exhaustion) (resume):

; that is lighter than "Reopening
a STOPPED loop" below, which reopens a genuinely-exhausted focus for a NEW question

### s8-two-modes

From §8, Two execution modes (self-paced):

(`/loop`, no human present —
the loop agent drives, self-reschedules, and delegates only each gap's heavy sweep)

From §8, Two execution modes (orchestrated):

(a
human present — the driver chains one sub-agent per iteration and delegates the WHOLE iteration: decompile +
write + self-verify + commit, keeping its own context near-empty across many blocks)

### s8-reschedule

From §8, Reschedule cadence:

Short delays keep the prompt cache warm (≤300s), so continuous iterations run
cheaper and faster.

### s8-model-principle

From §8, Match the delegated model to the sweep:

— the same principle SDD encodes as a per-phase table, applied here as a
task-type heuristic (the loop is one repeated role, not a fixed pipeline)

### s8-closed-loop

From §8, Closed loop while working, open loop when done (example):

(e.g. a security thread tying this focus to
findings in sibling focuses)

From §8, Closed loop while working, open loop when done (synthesis):

A synthesis block is a valid terminal artifact at FOCUS level, not only at
corpus level — it is the right call whenever a focus produced a thread worth consolidating before moving on.

### s8-frontier-distinct

From §8, Frontier mode (5th investigation mode):

Distinct from a grade-upgrade reopen (which deepens evidence for questions already asked on a STOPPED focus) and from live-backlog injection (which extends an active loop's queue).

### s8-three-buckets

From §8, Read-only investigable set exhausted (PRIMARY):

— lesson from logosoft

## §11

### s11-track-record

From §11, Token check:

(Track record this enforces: 12/12
  blocks across TRANE+EduVolt had zero hallucinated citations.)

### s11-design-example

From §11, Marker tally (design/applied block):

(e.g. protocols B137 at ~0.48 was a sound integration plan)

### s11-quoted-markers

From §11, Marker tally (quoted vs own markers):

(Doctrine only here; distinguishing quoted
  from own markers mechanically is a separate slice.)

### s11-edge-triggered

From §11, The corpus linters are edge-triggered agent calculators too:

This RECONCILES the tension with
"no per-block orchestrator gate": a linter can only surface a NEW defect when ITS input changed, so triggering it
exactly on that input's edit adds ZERO redundant corpus re-scans, yet catches the defect in the ITERATION that
introduced it instead of letting it survive to the STOP backstop (§5, §8).

### s11-artifact-incident

From §11, Block-evidence artifacts are gate-enforced (not `extern`):

—
bloque125 sealed load-bearing `[CERT]`s to `B125-*.txt` dumps that were never preserved, and an earlier version
that matched backticked single-line citations only let them pass clean.

### s11-trust-self-report

From §11, The orchestrator TRUSTS this self-report:

This is not a soft preference: on the protocols
run the orchestrator ran a per-block Bash gatekeeper (ls + git log + grep the star claim) after all 6
blocks — every one PASSed and **caught nothing**, while the one real error (a B131 byte-order default) was
caught later by **cross-block correction (§14)**, not by any per-iteration re-check. So the real
error-capture mechanism is §14, not an orchestrator gatekeeper — per-block Bash re-verify only adds
permission friction and driver bloat for no demonstrated catch.

### s11-enumeration

From §11, For an ENUMERATION or set-membership claim, read the code that DEFINES the set:

; two operator-caught errors in one session — `freeze*` misclassified, `startDelay` misclassified — were both prevented by a single 55-line read of `DashboardReader.java:80-134`.

### s11-de-escalation

From §11, DE-ESCALATION IS A VALID ITERATION-HISTORY OUTCOME:

(Source: niagara-research B341 "driver re-verify (downgraded overstated finding)"; B347 "2 de-escalations"; B349 §349.5.)
## §8b

### s8b-origin

From §8b, Gap-backlog cell grammar (intro):

that
historically carried uncontrolled free text. Both parsers silently dropped non-conforming rows:
a `pending` row with a qualified Priority vanished from `investigable_open` without warning (same
defect family as issue #143).

### s8b-deferred-readers

From §8b, `deferred` is normative:

It is a parked routing class with its own envelope field (`deferred_open`)
and two dedicated readers (`count_deferred()` in `research-sdd-status.sh`, `derive_deferred()` in
`verify-state.sh`).

### s8b-qualifier-concepts

From §8b, Qualifiers are forbidden:

The observed qualifiers encoded four unrelated concepts (routing class,
provenance/lineage, workflow debt, structural notes) with no single machine meaning — no safe
strip-and-route is possible.

### s8b-closed-words

From §8b, Status cell contract (closed markers):

— they appear negated inside open asides and parsers cannot reliably distinguish the forms

### s8b-fleet-counts

From §8b, Table shape (accepted shapes):

(7 files in the fleet)

From §8b, Table shape (accepted shapes):

(2 files in the fleet)

### s8b-escaped-pipe

From §8b, Table shape (escaped pipe):

: GitHub's GFM renderer treats any `\|` in a table cell as an escaped pipe
(verified against `POST /markdown`, mode `gfm`), and the kit's table readers mask it before splitting
(`BP-ESCAPED-PIPE`, `GFM-EP-*`)

### s8b-child-gap-form

From §8b, Child-gap bullet grammar at OPEN time (query form):

(the clause reads: the `rg` command in a code span, then "single hit: block18.md"), which is the form real blocks use

From §8b, Child-gap bullet grammar at OPEN time (clause end):

A clause body ends at the next clause token, a `;`, or its sentence end (including before a digit-led sentence), so trailing prose is never read as the result.

### s8b-child-gap-numbers

From §8b, Child-gap bullet grammar at OPEN time (measured-by incidents):

(the B114-header and "4,209 types vs 2,418 typelinks" incidents; PROMPT-LOOP "GAP NUMBERS ARE ALSO HYPOTHESES")

From §8b, Child-gap bullet grammar at OPEN time (what counts as a number):

Numbers are read from the whole bullet except the clause bodies; decimals, percentages and unit-suffixed figures (`12.5%`, `2.5x`, `3k`) count, as does a figure inside `[Block 4, 247 classes]` (the block number does not). Not numbers: the gap id, the priority parenthetical, code spans, `B<n>` / `§N` references, 3-part versions and bare two-part ones (`4.15`), ISO dates, `:N` line references and tokens glued to letters (`N5`, `v2`).

From §8b, Child-gap bullet grammar at OPEN time (twin check):

This is the open-time twin of the dispatch-time check (pending wave10-11 #3).

### s8b-r4-parse

From §8b, Child-gap bullet grammar at OPEN time (R4 judged sections):

The SUMMARY line carries `r4-triggers=<n>`, the number of bullets inspected, so a file with no child-gap section reads `r4-triggers=0` rather than a silent clean. A judged section starts at an open-time heading naming child gaps (excluded only when the title ends in `closed` / `resolved`, starts with `closed` / `resolved` / `no child gaps`; `Child gaps opened (none resolved yet)` and `Gaps not yet closed` stay judged) and runs to the next heading of the same or a higher level, so `###` sub-headings stay inside it; a whole-line `**Child gaps opened**` label or a `- Child gaps opened:` list-item label starts one that runs to the next heading (a setext heading also ends it). Bullets in a code fence or a `>` quote are not judged, and gap-id bullets outside every judged section are counted as `r4-unscoped=<n>` (always printed) instead of vanishing.
