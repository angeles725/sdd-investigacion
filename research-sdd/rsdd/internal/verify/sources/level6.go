package sources

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/shellx"
)

// minPrefix is the shortest elided hash prefix LEVEL 6 will verify (8 hex = 32 bits: birthday collisions make fewer
// meaningless at corpus scale).
const minPrefix = 8

// regRow is a registry row split for the hash levels: the File cell as a path relative to sources/ and the sha256
// cell, both without backticks or blanks (tr -d: space and tab only).
type regRow struct{ name, digest string }

// hashRows are the rows LEVEL 6 and the uncovered-surface count look at: every `while read` line (a last line
// without a newline is not read) with at least 7 pipes once escaped pipes are masked. Fewer pipes means the sha256
// cell shifted left, and reading a Blocks id as a hash is the misparse the guard stops; MORE pipes still align the
// first six fields, so those rows are kept.
func hashRows(r registry) []regRow {
	var rows []regRow
	for _, line := range r.loopLines() {
		m := maskPipes(line)
		if pipeCount(m) < 7 {
			continue
		}
		f := strings.Split(m, "|")
		rows = append(rows, regRow{
			name:   strings.TrimPrefix(fileKey(unmask(cellAt(f, 2))), "sources/"),
			digest: fileKey(unmask(cellAt(f, 6))),
		})
	}
	return rows
}

// fileSHA256 is `sha256sum < file | cut -d' ' -f1` (symlinks followed); "" when the file cannot be read.
func fileSHA256(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}

func isFull64Hex(s string) bool { return len(s) == 64 && isHexString(strings.ToLower(s)) }

// checkHashes is LEVEL 6: the registered sha256 of every web-snapshot row is recomputed against the file on disk.
// A full hash that differs, or an elided prefix (>= 8 hex) that does not start the disk hash, is a FAIL; a missing
// or too short hash is only reported as unverifiable.
func (v *scan) checkHashes() {
	verified, unverif := 0, 0
	for _, row := range hashRows(v.src) {
		if !strings.HasPrefix(row.name, "web-snapshots/") {
			continue
		}
		file := v.corpus + "/sources/" + row.name
		if st, err := os.Stat(file); err != nil || !st.Mode().IsRegular() {
			continue
		}
		rel := strings.TrimPrefix(file, v.corpus+"/")
		if !readable(file) {
			v.say("   unreadable-snapshot: %s — registered file exists but cannot be read; hash integrity not checkable (FAIL)", rel)
			v.rc = 1
			continue
		}
		switch ok, unv := v.judgeHash(rel, file, row.digest); {
		case unv:
			unverif++
		case ok:
			verified++
		}
	}
	if verified+unverif > 0 {
		v.say("-- web-snapshot hashes: %d verified · %d unverifiable (missing/short-prefix = WARN)", verified, unverif)
	}
}

func readable(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	f.Close()
	return true
}

// judgeHash compares one registered hash with the file; ok means verified, unverifiable means it could not be.
func (v *scan) judgeHash(rel, file, reg string) (ok, unverifiable bool) {
	if isFull64Hex(reg) {
		want, disk := strings.ToLower(reg), fileSHA256(file)
		if want == disk {
			return true, false
		}
		v.say("   hash-mismatch: %s — registered %s… but file hashes %s… (tampered/corrupted or stale registration)", rel, head(want, 16), head(disk, 16))
		v.rc = 1
		return false, false
	}
	if reg == "" || strings.HasPrefix(reg, "(") {
		v.say("   unverifiable-hash: %s — registered hash is missing; integrity not checkable", rel)
		return false, true
	}
	pfx := reg
	if i := strings.Index(pfx, "…"); i >= 0 {
		pfx = pfx[:i]
	}
	if i := strings.Index(pfx, "..."); i >= 0 {
		pfx = pfx[:i]
	}
	pfx = shellx.RemoveBytes(pfx, shellx.WsClass) // tr -d '[:space:]' works on bytes
	lower := strings.ToLower(pfx)
	if !isHexString(lower) || len(lower) < minPrefix {
		v.say("   unverifiable-hash: %s — registered hash is truncated (prefix %d chars < %d; too short to verify)", rel, utf8.RuneCountInString(pfx), minPrefix)
		return false, true
	}
	disk := head(fileSHA256(file), len(lower))
	if disk == lower {
		return true, false
	}
	v.say("   prefix-mismatch: %s — registered prefix %s… but file hashes %s… (tampered or stale registration)", rel, lower, disk)
	v.rc = 1
	return false, false
}

// head is the first n characters of s (cut -c1-n).
func head(s string, n int) string { return s[:min(n, len(s))] }
