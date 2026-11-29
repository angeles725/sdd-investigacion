package census

import "strings"

// The two lookups that close a starred type: a literal '.ext' in the live prose of the claim sections, and a type
// the span and Dismissed-head readers collected. They are the script's `grep -qiE` and `grep -qixF`, with the
// case folding of the locale.

// proseClaims reports whether some line of the claim text names '.<ext>' as a standalone token:
//
//	(^|[^[:alnum:]_./-])(\.[[:alnum:]_]+)*\.EXT([^[:alnum:]_.]|\.([^[:alnum:]_]|$)|$)
//
// A name followed by more of itself ('notes.js', 'x.js.map', 'a/js', 'non-js') claims nothing; a sentence-final
// '.js.' does; a compound prefix ('.tar.gz' for gz) is part of the token.
func (l loc) proseClaims(claims []string, ext string) bool {
	want := append([]rune{'.'}, l.runes(l.lower(ext))...)
	for _, line := range claims {
		rs := l.runes(l.lower(line))
		for p := 0; p+len(want) <= len(rs); p++ {
			if rs[p] == '.' && equalRunes(rs[p:p+len(want)], want) && l.leadOK(rs, p) && l.trailOK(rs, p+len(want)) {
				return true
			}
		}
	}
	return false
}

func equalRunes(a, b []rune) bool {
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// leadOK: the token starts at p after any number of '.word' segments, and what precedes them is the start of the
// line or a character that cannot be part of a name.
func (l loc) leadOK(rs []rune, p int) bool {
	cur := p
	for {
		if cur == 0 || !l.nameChar(rs[cur-1]) {
			return true
		}
		j := cur
		for j > 0 && l.isWord(rs[j-1]) {
			j--
		}
		if j == cur || j == 0 || rs[j-1] != '.' {
			return false
		}
		cur = j - 1
	}
}

// nameChar is a character the leading boundary refuses: [[:alnum:]_./-].
func (l loc) nameChar(r rune) bool { return l.isWord(r) || r == '.' || r == '/' || r == '-' }

// trailOK: the token ends at e at the end of the line, before a character that is not a word character or a dot, or
// before a dot that is itself followed by the end or a non-word character.
func (l loc) trailOK(rs []rune, e int) bool {
	if e == len(rs) {
		return true
	}
	switch c := rs[e]; {
	case c == '.':
		return e+1 == len(rs) || !l.isWord(rs[e+1])
	default:
		return !l.isWord(c)
	}
}

// mentions is `grep -qiF -- needle` over the lines.
func (l loc) mentions(lines []string, needle string) bool {
	n := l.lower(needle)
	for _, line := range lines {
		if strings.Contains(l.lower(line), n) {
			return true
		}
	}
	return false
}

// claimedExactly is `grep -qixF -- ext` over the collected types.
func (l loc) claimedExactly(types []string, ext string) bool {
	e := l.lower(ext)
	for _, t := range types {
		if l.lower(t) == e {
			return true
		}
	}
	return false
}
