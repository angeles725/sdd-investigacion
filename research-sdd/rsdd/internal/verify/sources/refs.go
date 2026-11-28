package sources

import (
	"cmp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// stripParens is sed 's/([^)]*)//g': a "(" up to the next ")" goes, notes and all. A "(" with no ")" after it stays.
func stripParens(s string) string {
	if !strings.Contains(s, "(") {
		return s
	}
	var b strings.Builder
	for {
		open := strings.IndexByte(s, '(')
		if open < 0 {
			break
		}
		end := strings.IndexByte(s[open+1:], ')')
		if end < 0 {
			break
		}
		b.WriteString(s[:open])
		s = s[open+end+2:]
	}
	b.WriteString(s)
	return b.String()
}

// isWordRune is what GNU grep's \b treats as a word character in a UTF-8 locale: letters, decimal digits, letter
// numbers, the alphabetic marks (vowel signs) and "_". A combining accent is NOT one. (glibc's tables are older than
// Go's: every glibc word character is one here, and Go adds only characters of scripts encoded since.)
func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.Is(unicode.Nd, r) || unicode.Is(unicode.Nl, r) || unicode.Is(unicode.Other_Alphabetic, r)
}

// blockRefDigits are the digit runs of every match of grep -oiE '\bB(lock|loque)? ?[0-9]+' in s, in order. A
// match starts on a B (any case) that follows a non-word character; "lock"/"loque" and one space are optional; the
// digits are greedy. Matches do not overlap.
func blockRefDigits(s string) []string {
	var out []string
	for i := 0; i < len(s); {
		if s[i]|0x20 == 'b' && boundaryBefore(s, i) {
			if from, to := matchRef(s, i); to > 0 {
				out = append(out, s[from:to])
				i = to
				continue
			}
		}
		i++
	}
	return out
}

func boundaryBefore(s string, i int) bool {
	if i == 0 {
		return true
	}
	r, _ := utf8.DecodeLastRuneInString(s[:i])
	return !isWordRune(r)
}

// matchRef matches at the B on s[i]; it returns the digit run [from, to), or to == 0.
func matchRef(s string, i int) (from, to int) {
	j := i + 1
	switch {
	case hasFoldPrefix(s[j:], "loque"):
		j += 5
	case hasFoldPrefix(s[j:], "lock"):
		j += 4
	}
	if j < len(s) && s[j] == ' ' {
		j++
	}
	from = j
	for j < len(s) && s[j] >= '0' && s[j] <= '9' {
		j++
	}
	if j == from {
		return 0, 0
	}
	return from, j
}

func hasFoldPrefix(s, p string) bool { return strings.EqualFold(s[:min(len(p), len(s))], p) }

// refNumbers is `... | grep -oE '[0-9]+' | sort -un`: the cited block numbers, numerically ordered, one per value
// (the first spelling wins: "007" before "7" keeps "007").
func refNumbers(cell string) []string {
	ds := blockRefDigits(cell)
	sort.SliceStable(ds, func(a, b int) bool { return numLess(ds[a], ds[b]) })
	var out []string
	for _, d := range ds {
		if len(out) == 0 || numLess(out[len(out)-1], d) {
			out = append(out, d)
		}
	}
	return out
}

// numLess compares two digit strings as numbers of any length.
func numLess(a, b string) bool {
	a, b = strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")
	return cmp.Or(cmp.Compare(len(a), len(b)), strings.Compare(a, b)) < 0
}
