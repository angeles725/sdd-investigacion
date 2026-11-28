package sources

import (
	"reflect"
	"testing"
)

func TestStripParens(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"B1 (see B7)": "B1 ", "(a)(b)c": "c", "no parens": "no parens", "(unclosed B1": "(unclosed B1", "a(b)c(d": "ac(d",
		"((a)b)": "b)", "()": "", "x)y": "x)y", "(a) (b) B2": "  B2",
	} {
		if got := stripParens(in); got != want {
			t.Errorf("stripParens(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBlockRefDigits(t *testing.T) {
	t.Parallel()
	for in, want := range map[string][]string{
		"B1": {"1"}, "b2": {"2"}, "Block 21": {"21"}, "BLOCK21": {"21"}, "Bloque 7": {"7"}, "bloque7": {"7"}, "B 12": {"12"},
		"B12, B13": {"12", "13"}, "[Block 3]": {"3"}, "AB1": nil, "_B1": nil, "1B2": nil, "xblock3": nil, "-B1": {"1"}, "(B1)": {"1"},
		"B": nil, "Block": nil, "Block  5": nil, "Blockx 5": nil, "B1B2": {"1"}, "B007": {"007"}, "é B4": {"4"}, "éB4": nil, "e\u0301B4": {"4"},
		"B\t5": nil, "Bl 5": nil, "B12345678901234567890": {"12345678901234567890"}, "": nil, "block 1 and Bloque 2": {"1", "2"},
	} {
		if got := blockRefDigits(in); !reflect.DeepEqual(got, want) {
			t.Errorf("blockRefDigits(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRefNumbersSortNumericallyAndKeepTheFirstSpelling(t *testing.T) {
	t.Parallel()
	for in, want := range map[string][]string{
		"B3, B1, B3": {"1", "3"}, "B10 B9 B2": {"2", "9", "10"}, "B007, B7": {"007"}, "B7, B007": {"7"}, "B0 B00": {"0"},
		"B100 B99 B101": {"99", "100", "101"}, "": nil, "B99999999999999999999 B1": {"1", "99999999999999999999"},
	} {
		if got := refNumbers(in); !reflect.DeepEqual(got, want) {
			t.Errorf("refNumbers(%q) = %q, want %q", in, got, want)
		}
	}
	for _, c := range []struct {
		a, b string
		less bool
	}{{"1", "2", true}, {"2", "1", false}, {"1", "1", false}, {"09", "10", true}, {"010", "9", false}, {"0", "00", false}, {"", "1", true}} {
		if numLess(c.a, c.b) != c.less {
			t.Errorf("numLess(%q, %q) != %v", c.a, c.b, c.less)
		}
	}
}

func TestIsWordRune(t *testing.T) {
	t.Parallel()
	for r, want := range map[rune]bool{'a': true, 'Z': true, '5': true, '_': true, '-': false, ' ': false, '(': false, 'é': true, 'ñ': true, '中': true,
		'\u0301': false, '\u2160': true, '٣': true, '\u00b2': false, '\u00a0': false, '\u2014': false, '\u0903': true} {
		if got := isWordRune(r); got != want {
			t.Errorf("isWordRune(%q) = %v, want %v", r, got, want)
		}
	}
}
