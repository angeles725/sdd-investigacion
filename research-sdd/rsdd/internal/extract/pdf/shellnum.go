package pdf

import "strings"

// The page numbers of the OCR tier come from bash: `printf '%d' "$n"` shows the number and `n=$((n+1))` moves it,
// both on whatever text the user put in -p. These two helpers are those two bash behaviours, no more.

// ifs is bash's default IFS: unquoted expansions split on these.
func isIFS(r rune) bool { return r == ' ' || r == '\t' || r == '\n' }

// literal parses one bash integer literal at the start of s: decimal, 0-prefixed octal, 0x hex. n is the number
// of bytes consumed (0: no digits). valid is false for a digit the base does not have ("08").
func literal(s string) (v int64, n int, valid bool) {
	base, i := int64(10), 0
	if len(s) > 1 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X') { // bash reads a bare "0x" as 0
		base, i = 16, 2
	} else if s != "" && s[0] == '0' {
		base, i = 8, 1
	}
	start := i
	for ; i < len(s); i++ {
		d := hexVal(s[i])
		if d < 0 || (base != 16 && d > 9) {
			break
		}
		if int64(d) >= base {
			return v, i, false
		}
		v = v*base + int64(d)
	}
	if i == start && base == 10 {
		return 0, 0, false
	}
	return v, i, true
}

func hexVal(c byte) int {
	if c >= '0' && c <= '9' {
		return int(c - '0')
	}
	if c >= 'a' && c <= 'f' {
		return int(c-'a') + 10
	}
	if c >= 'A' && c <= 'F' {
		return int(c-'A') + 10
	}
	return -1
}

// printfD is `printf '%d' "$s"` as bash prints it: strtoimax's number, whatever follows it ignored (bash warns on
// stderr and still prints the value), 0 when there is none.
func printfD(s string) int64 {
	s = strings.TrimLeft(s, " \t\n\v\f\r")
	neg := false
	if s != "" && (s[0] == '+' || s[0] == '-') {
		neg = s[0] == '-'
		s = s[1:]
	}
	v, _, _ := literal(s)
	if neg {
		return -v
	}
	return v
}

// arith says how `$((n+1))` ended.
type arith int

const (
	arithOK      arith = iota
	arithError         // bash fails the expansion (a fraction, "08", two numbers with a blank between them): the dispatch is abandoned
	arithUnbound       // a word: an unset variable under `set -u`, which ends the whole script with status 1
)

// addOne is `$((s+1))` for the expressions a page number can reasonably be: integer literals joined by '+', with
// an optional leading '+' and blanks around the parts; an all-blank string is 0. A word is read as an unset
// variable. Operators other than '+' are not evaluated: they are arithError.
func addOne(s string) (int64, arith) {
	t := strings.Trim(s, " \t\n")
	if t == "" {
		return 1, arithOK
	}
	t = strings.TrimPrefix(t, "+")
	var sum int64
	for {
		t = strings.TrimLeft(t, " \t\n")
		if t != "" && isWordStart(t[0]) {
			return 0, arithUnbound
		}
		v, used, valid := literal(t)
		if !valid || used == 0 {
			return 0, arithError
		}
		sum += v
		t = strings.TrimLeft(t[used:], " \t\n")
		if t == "" {
			return sum + 1, arithOK
		}
		if t[0] != '+' {
			return 0, arithError
		}
		t = t[1:]
	}
}

// isWordStart is a character that can begin a shell variable name.
func isWordStart(c byte) bool { return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
