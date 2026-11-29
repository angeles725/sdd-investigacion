package sources

import (
	"os"
	"strings"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/findx"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/shellx"
)

// blockFiles are the `find "$corpus" -maxdepth 1 -type f` lines that name block N (-iname '*block<N>.md' or
// '*bloque<N>.md'), the way `mapfile -t` reads them.
func (v *scan) blockFiles(n string) []string {
	return mapfileLines(findx.Files(v.corpus, 1, func(e findx.Entry) bool {
		return findx.NameSuffix(e.Name, "block"+n+".md", true) || findx.NameSuffix(e.Name, "bloque"+n+".md", true)
	}))
}

// references reports whether one of the block files mentions the source's basename. A path the listing broke up
// (a newline in a file name) does not exist, so it cannot.
func (v *scan) references(files []string, base string) bool {
	for _, p := range files {
		data, ok := v.blockText[p]
		if !ok {
			b, err := os.ReadFile(p)
			if err == nil {
				data = b
			}
			v.blockText[p] = data
		}
		if data != nil && grepQF(data, base) {
			return true
		}
	}
	return false
}

// notVerbatim is the `case` of the #1608 WARN: a File cell that starts with "(" or holds a blank followed by "(".
func notVerbatim(cell string) bool {
	if strings.HasPrefix(cell, "(") {
		return true
	}
	prev := rune(0)
	for _, r := range cell {
		if r == '(' && shellx.IsBlank(prev) {
			return true
		}
		prev = r
	}
	return false
}

// crossCheckCitations is LEVEL 4: the "Blocks that cite it" column of the registry must not FABRICATE citations.
// Every block a row NAMES (B60, [Block 21], Bloque 7; notes in parentheses are prose) must reference that file;
// the check is by basename and succeeds if ANY block file of that number does (a multi-focus corpus has several).
// It returns how many citations it checked.
func (v *scan) crossCheckCitations() int {
	cited := 0
	for _, raw := range v.src.loopLines() {
		f := rowFields(raw)
		fcell, bcell := unmask(cellAt(f, 2)), unmask(cellAt(f, 7))
		file := shellx.TrimBlanks(strings.ReplaceAll(fcell, "`", ""))
		if file == "" || file == "File" || strings.Contains(file, "---") {
			continue
		}
		base := baseCmd(file)
		bcell = stripParens(bcell)
		if notVerbatim(file) && len(blockRefDigits(bcell)) > 0 {
			v.say("   WARN: SOURCES.md File cell [%s] is not a verbatim in-block token (leading \"(\" / \"(not committed)\" / parenthetical annotation) — the registry→block cross-check cannot match it; put annotations in column 2", file)
		}
		for _, n := range refNumbers(bcell) {
			cited++
			files := v.blockFiles(n)
			if len(files) == 0 {
				v.say("   WARN: SOURCES.md names B%s for '%s', but no *block%s.md/*bloque%s.md resolves (naming mismatch — not checked).", n, base, n, n)
			} else if !v.references(files, base) {
				v.say("   FABRICATED-CITE: SOURCES.md claims B%s cites '%s', but none of %d *block%s.md file(s) reference it.", n, base, len(files), n)
				v.rc = 1
			}
		}
	}
	return cited
}

func (v *scan) mentionedInBlocks(base string) bool {
	for _, f := range v.mds.regular() {
		if f.err == nil && grepQF(f.data, base) {
			return true
		}
	}
	return false
}

// warnUnchecked is the anti-silent-zero guard of LEVEL 4: no parseable citation was declared (0 checked) although the
// registry has rows, so say so when a block does mention a preserved file on disk (any extension, SOURCES.md
// excluded): the fabrication check ran on nothing.
func (v *scan) warnUnchecked() {
	found := false
	for _, f := range mapfileLines(findx.Files(v.corpus+"/sources", findx.NoLimit, func(e findx.Entry) bool { return e.Name != "SOURCES.md" })) {
		if base := baseCmd(f); f != "" && base != "" && v.mentionedInBlocks(base) {
			found = true
			break
		}
	}
	if found {
		v.say("   WARN: LEVEL-4 fabricated-citation cross-check ran on 0 declared block citations — no parseable B<n> reference in any \"Blocks that cite it\" cell — but blocks cite preserved sources on disk, so fabrication is UNCHECKED for this corpus.")
	}
}
