### fetch-doc

| Tool | Description |
|---|---|
| `rsdd sources fetch-doc [--replace] doc <url> <target-dir> [datasheets\|manuals] [name]` / `[--replace] web <url> <target-dir>` / `ocr <pdf>` | Go port of `fetch-doc.sh` (epic #2270); the row `fetch-doc.sh ...` in the web-page table above still describes the modes, the overwrite policy, the part-file name and the exit contract (0 ok, 1 failure, 2 usage, 3 degraded, 4 destination exists, 5 destination is a symlink). `fetch-doc.sh` is now a compatibility shim (`rsdd_exec sources fetch-doc "$@"`, same PID, signals reach the Go process); callers (`verify-sources.sh`, `profile-target.sh`, `lib/scripts-manifest.sh`, `research-sdd-status.sh`) are unchanged. Engine packages: `internal/sources/{fetchdoc,runner,slug,redirect,download,place}` and the core-tier `internal/core/srcregistry`. |

Packages (one responsibility each): `fetchdoc` composes the command (arguments, doc/web/ocr stages, signals, test seam);
`runner` runs an external tool in its own process group; `slug` derives the web snapshot name; `redirect` resolves permanent
301/308 redirects; `download` fetches with curl then wget through a part file; `place` installs, archives (`--replace`), retargets
and sweeps stale part files; `core/srcregistry` is the SOURCES.md table.

Exported API for other domains (the verify-sources port), package `internal/core/srcregistry` (core tier, so any domain may import it):

- Row parsing and queries: `ParseRows`, `Row` (`Line`, `File`, `Type`, `Origin`, `Date`, `SHA`, `Citing`), `Row.IsHeader`,
  `Row.IsSeparator`, `FormatRow`, `SafeCell`, `HasRow`, `Header`, `SourcesFile`.
- Pure edits: `InsertRow` (the first-table insert of the old awk), `RetargetFile` (sha-scoped).
- Edits on disk: `Append`, `Retarget` (each under the registry lock; `AppendWait`, `RetargetWait` bound the wait, `ErrBusy` is the busy state), `Has`.
- Hashing and identity: `SHA256Hex`, `FileSHA256`, `Identity` (document identity, no size cap).

Intended divergences from the retired script (each pinned from both sides: `TestIntendedDivergences` for the new behaviour and
`TestDivergencesPinnedAgainstLegacy` for the old one, in `internal/sources/fetchdoc`):

- **Missing arguments are usage errors.** A missing mode, url, target directory or pdf is exit 2 with `fetch-doc: <reason>` and the
  usage line; the script died with bash's `line N: 2: url` message and exit 1.
- **A name or sub-directory cannot leave `sources/`.** `../`, `/`, `.`, `..` and an absolute sub are refused; the script wrote outside.
- **A `|` or control character in the name or sub-directory is refused** (the script split the SOURCES.md row).
- **A typed URL containing `|` is percent-encoded** (`%7C`) in the Origin cell; the script cut the cell.
- **A URL that starts with `-` or holds control characters is refused** (curl option injection).
- **SOURCES.md keeps its mode** (a new file is 0644); the script left it 0600 through `mktemp`.
- **No sha256 tool is a dependency.** The hash is computed in process; the script's exit 3 `DEGRADED: no sha256 tool` is gone, and so
  is the `web_slug` degraded state. `cp` is no longer a dependency either (the web fallback copy is in process).
- **OCR is loud.** A tesseract failure prints a notice and exits 1 (the script aborted silently with the tool's status); a PDF with no
  pages prints a notice and exits 1 (the script exited 0 silently).
- **`ocr` stops its own stage on INT/TERM.** Both stages (pdftoppm, then tesseract per page) run under the session context like the
  doc and web stages: the run exits 130/143, the stage's process group is killed, no later page starts and the temporary directory is
  removed. The script answered the same 130/143 with the same cleanup (its EXIT trap) when the signal reached its whole process
  group, but a TERM sent to the script alone left the running pdftoppm/tesseract as an orphan; the Go command never does. Pinned by
  `TestSignalDuringOCRStopsTheRunAndCleansUp`.
- **An unreadable `SOURCES.md` stops the sweep and `--replace` instead of reading as "no rows".** An absent `SOURCES.md` still means
  no rows; one that exists but cannot be read (no read permission, a directory in its place) makes the stale-part sweep and the
  `--replace` archive step print `fetch-doc: REFUSED: cannot read <sources>/SOURCES.md: <reason> — <what was not done>` and exit 1 before
  anything is deleted or renamed. The script dropped the error, so a registered file carrying the part-file marker could be swept as
  debris and a replace could move bytes it could not re-register. Pinned by `TestSweepRefusesWhenTheRegistryIsUnreadableAndDeletesNothing`,
  `TestReplaceRefusesWhenTheRegistryIsUnreadableAndRenamesNothing` (package `place`) and `TestUnreadableRegistryRefusesTheRunAndDeletesNothing`.
- **A failed registry update during `--replace` undoes the archive (#2750).** The old bytes are renamed to their versioned name and
  the row is then retargeted; if the retarget fails, the rename is reversed, the run prints `fetch-doc: could not update SOURCES.md: <reason>`
  and `fetch-doc: the archive step was undone; ...`, and exits 1 with the tree and `SOURCES.md` as they were. If the reverse rename
  fails too, the message names the exact repair (`repair: mv -- '<versioned>' '<dest>'`; the old bytes sit under the versioned name
  while `SOURCES.md` still lists `<dest>`). When the versioned copy already existed (A->B->A->B), `<dest>` is now removed only after the
  row moved, so a failed update leaves it in place. The script left the old bytes archived and `SOURCES.md` still listing the old path.
  Pinned by `TestArchiveUndoesTheRenameWhenTheRetargetFails`, `TestArchiveNamesTheRepairWhenTheUndoFails` and
  `TestArchiveKeepsDestWhenTheVersionedCopyExistsAndTheRetargetFails` (package `place`) and the divergence case
  `replace-registry-failure-undoes-the-archive` (both sides).
- **A failed registry write removes the file this run installed (#2750).** The file is installed first and its row written next; if the
  row cannot be written the run prints `fetch-doc: cannot update SOURCES.md: <reason>` and `fetch-doc: <dest> was removed again because
  it could not be registered`, exits 1, and the next run is not refused with exit 4. The file is removed only while its path still holds the
  bytes whose sha256 this run took before the install; a file with other bytes is left in place and the message says so. When the removal
  fails the message names the exact repair (`repair: rm -- '<dest>'`). With `--replace` only the new file goes: the old bytes stay
  registered under their versioned name. The script left the installed file in `sources/` with no row (exit 1). Pinned by
  `TestRegistryWriteFailureRemovesTheFileThisRunInstalled`, `TestRegistryWriteFailureKeepsAFileWhoseBytesChanged`,
  `TestRegistryWriteFailureNamesTheRepairWhenTheRemovalFails`, `TestRegistryWriteFailureAfterReplaceKeepsTheArchivedBytesRegistered`
  (doc and web) and the divergence case `registry-write-failure-removes-the-installed-file` (both sides).
- **Writers of `SOURCES.md` take an exclusive lock, with a bounded wait (#2750).** `Append` and `Retarget` read the document, edit it and
  replace it atomically; two runs on one target could read the same bytes and the second replace lost the first run's row (the script
  had the same race, and no test can make it deterministic from the legacy side, so there is no differential case for it). Both now
  hold an exclusive `flock` (`kitmaint.FlockWait`, polled every 50 ms) on the `sources/` directory itself for the whole read-modify-write: not
  on `SOURCES.md` (the atomic replace swaps its inode) and not on a lock file (nothing new appears in `sources/`). The wait is
  `srcregistry.LockWait` (30 s); `AppendWait` and `RetargetWait` take it as an argument. A lock still held after the wait is the typed busy
  state `srcregistry.ErrBusy`: the run prints `fetch-doc: BUSY: SOURCES.md is locked by another writer (waited 30 s): <sources dir>; the
  row was not written`, removes the file it installed (see above) and exits 1, and the document is untouched. A directory that cannot be
  locked (a filesystem without `flock`) is an error `cannot lock <dir>: <reason>`, never a silent unlocked write. Off unix there is no
  `flock` and the lock is a no-op, as for the other `kitmaint` users. Readers (`Has`, verify-sources) take no lock: they see the old or the
  new document. Pinned by `TestConcurrentAppendsLoseNoRow`, `TestAppendAndRetargetReportBusyAndChangeNothing`,
  `TestAppendWaitsForTheLockWithinItsBound`, `TestAppendOnAMissingDirectoryFails` (package `srcregistry`), `TestFlockWaitSaysWhyItGaveUp`
  (package `kitmaint`) and `TestBusyRegistryIsTypedAndRemovesTheInstalledFile` (package `fetchdoc`).
- **The PDF hint falls back to the `%PDF-` magic** when `file(1)` is missing.
- **A failing `mkdir` is a typed message.**
- **Test seam (test-only).** `FETCHDOC_TEST_SEAM=1` with `FETCHDOC_TEST_AT=install|after-fork` runs `FETCHDOC_TEST_CMD` with `$$`
  replaced by the pid; `HTML` is exported only in the web stages. Inert without the opt-in.

- **Liveness of a part file's pid is `kill(pid, 0)`**, not `/proc/<pid>`: EPERM counts as alive, and a pid that does not name one
  process (unparsable, `0`, negative, above 2^31-1) is kept, never swept. Off unix the answer is always "alive", so the stale
  sweep deletes nothing without proof. Pinned by `TestAliveKeepsEveryPidThatDoesNotNameOneProcess`.
- **A refused name never probes the downloader.** An invalid name, sub-directory or URL is refused (exit 2) before the curl/wget
  availability check, so the usage error is the same on a host with neither tool; the script probed first and exited 3.
- **The file is hashed before it is installed.** The staged part file is hashed and only then moved into `sources/`, so a hashing
  failure leaves nothing placed and the next run is not refused with exit 4 (the script installed, then hashed). The hash is a
  plain streaming `crypto/sha256` (`srcregistry.FileSHA256`), so it works on every OS. Pinned by
  `TestHashFailureLeavesNothingPlacedInDocAndWebMode` through the `Deps.Hash` seam.
- **A signal that reached the process before the install point is honoured.** `session.Block` settles every queued signal and the run
  checks it right after, so the run exits 130/143 with nothing installed instead of completing with exit 0 (the script's trap could
  lose the same signal in the window). A signal that arrives after the block is ignored until the row is written, as before.
  Residual, declared: a signal delivered by the OS after `Block` returned but before the row is written is ignored by design.
- **`.SOURCES.md.<random>.tmp` is a transient file inside `sources/`.** The atomic replace of `SOURCES.md` is the shared
  `fsx.WriteAtomicMode` (write, chmod to the registry's mode, fsync, rename). Each write creates a temp of its own, as the script's
  `mktemp` did, so two runs on one target never write through the same file, never a torn document; the lost row of two
  overlapping read-modify-write cycles is closed by the registry lock below (#2750). The temp is removed on every error path and never left behind by a run that returns; a run killed
  mid-write can leave one, which nothing reads. Pinned by `TestAppendKeepsTheModeLeavesNoTempAndReportsAWriteFailure` and the `fsx`
  tests (`TestWriteAtomicModeNeverTouchesAnotherWritersTemp`).
- **The process runner is cross-platform.** Process groups (a cancel also stops what curl/pandoc started) exist on unix only;
  elsewhere a cancel ends the child itself. `GOOS=windows` and `GOOS=darwin` builds of `rsdd` are part of `make cross`.
- **The file modes are pinned from both sides.** `sources-md-keeps-its-mode` asserts the legacy 0600 (mktemp) against the Go 0644 /
  preserved mode; the differential snapshot compares content only.

Unchanged and pinned by the differential (52 scenarios, `testdata/legacy/fetch-doc.sh` is the frozen oracle): the curl argument
shapes, the redirect rules and notices, the wget fallback, versioned `--replace` names, the stale part sweep, INT/TERM handling
(130/143, whole process group cancelled, signals ignored from install until the row is written).
