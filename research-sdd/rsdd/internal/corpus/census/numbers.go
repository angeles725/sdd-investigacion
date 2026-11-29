package census

import (
	"math"
	"strconv"
	"strings"
)

// The two number readers of the script. --threshold-mb went through bash arithmetic (`$(( THRESH_MB * 1048576 ))`)
// and --threshold-count through awk (`-v tc=... ... tc + 0`).

// bashInt reads the integers bash arithmetic accepts as a whole expression: blanks around one optional sign and one
// literal, decimal, 0-octal, 0x-hex or base#digits (base 2 to 36). Overflow wraps like the shell's intmax_t. Any
// other expression (an operator, a variable name, a fraction, a digit too big for its base) is not read here: the
// script ran it through the shell, which evaluated names and operators, failed on the rest and carried on with an
// empty threshold, so every type was starred.
func bashInt(s string) (int64, bool) {
	s = strings.Trim(s, " \t\n")
	neg := false
	if s != "" && (s[0] == '-' || s[0] == '+') {
		neg = s[0] == '-'
		s = strings.TrimLeft(s[1:], " \t\n")
	}
	base := int64(10)
	switch {
	case len(s) > 2 && (s[:2] == "0x" || s[:2] == "0X"):
		base, s = 16, s[2:]
	case len(s) > 1 && s[0] == '0':
		base, s = 8, s[1:]
	default:
		if prefix, digits, ok := strings.Cut(s, "#"); ok {
			b, err := strconv.Atoi(prefix)
			if err != nil || b < 2 || b > 36 || prefix != strconv.Itoa(b) {
				return 0, false
			}
			base, s = int64(b), digits
		}
	}
	if s == "" {
		return 0, false
	}
	var v int64
	for i := 0; i < len(s); i++ {
		d := digitValue(s[i])
		if d < 0 || int64(d) >= base {
			return 0, false
		}
		v = v*base + int64(d)
	}
	if neg {
		v = -v
	}
	return v, true
}

func digitValue(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'z':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'Z':
		return int(c-'A') + 10
	}
	return -1
}

// awkNum is `x + 0` of gawk for a string: leading blanks, a sign, digits with an optional fraction and exponent,
// and nothing else counts; a hex or any other text stops the number (no digits is 0). A signed inf or nan is read,
// as gawk reads them in its input data (the sign is required; blanks may surround them).
func awkNum(s string) float64 {
	i := 0
	for i < len(s) && strings.IndexByte(" \t\n\v\f\r", s[i]) >= 0 {
		i++
	}
	start := i
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
		switch strings.ToLower(strings.TrimRight(s[i:], " \t\n\v\f\r")) {
		case "inf":
			return math.Inf(map[bool]int{true: -1, false: 1}[s[start] == '-'])
		case "nan":
			return math.Copysign(math.NaN(), map[bool]float64{true: -1, false: 1}[s[start] == '-'])
		}
	}
	digits := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
		digits++
	}
	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			digits++
		}
	}
	if digits == 0 {
		return 0
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		if j < len(s) && s[j] >= '0' && s[j] <= '9' {
			for j < len(s) && s[j] >= '0' && s[j] <= '9' {
				j++
			}
			i = j
		}
	}
	f, err := strconv.ParseFloat(s[start:i], 64)
	if err != nil && !strings.Contains(err.Error(), "range") {
		return 0
	}
	return f
}
