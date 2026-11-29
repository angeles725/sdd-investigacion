package census

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

// Unit tests of the rules that the shell suite pinned with mutation controls (tests/census-target.test.sh, kit #943):
// each table row is the guard of one mutant, so a mutant of the Go source turns a row red. The expected values of
// parseList were read off the script's own _parse_list run in bash.
//
//	guard (shell mutant)                      Go test
//	flag/threshold comparison, MB arm         TestRowsStarOnCountOrBytes
//	.git exclusion                            TestExcludedIsTheGitPathTest
//	list tokens, separators, terminators      TestParseList
//	type token, hyphen, dotless compound      TestTypeToken
//	span whole-content / slash / short rules  TestSpanTypes
//	head list-shape / length / path rules     TestHeadClaims
//	trailing and leading boundaries           TestProseClaimsBoundaries
//	comment / fence / backtick stripping      TestStripped
//	setext / indented ATX / thematic breaks   TestHeadings
//	section scoping and level-1 end           TestSections
//	INHERITED forms                           TestInherited
//	(no ext), case folding                    TestExtOf, TestProseClaimsFoldsCase
//	number readers                            TestBashInt, TestAwkNum

var c8 = loc{}
var u8 = loc{utf8: true}

func TestBashInt(t *testing.T) {
	for _, c := range []struct {
		in   string
		want int64
		ok   bool
	}{
		{"1", 1, true}, {"0", 0, true}, {"  7 ", 7, true}, {"+2", 2, true}, {"-1", -1, true}, {"- 3", -3, true},
		{"010", 8, true}, {"0x10", 16, true}, {"0XfF", 255, true}, {"2#11", 3, true}, {"36#z", 35, true}, {"16#ff", 255, true},
		{"9223372036854775807", math.MaxInt64, true}, {"9223372036854775808", math.MinInt64, true}, {"99999999999999999999", 7766279631452241919, true},
		{"", 0, false}, {"1.5", 0, false}, {"abc", 0, false}, {"08", 0, false}, {"0x", 0, false}, {"1+1", 0, false}, {"--3", 0, false},
		{"37#1", 0, false}, {"#1", 0, false}, {"36#Z", 35, true}, {"10#9", 9, true}, {"2#0", 0, true}, {"1#1", 0, false}, {"2#2", 0, false}, {"2#", 0, false}, {"#1", 0, false}, {"0b1", 0, false}, {"3 4", 0, false},
	} {
		got, ok := bashInt(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("bashInt(%q) = %d, %v; want %d, %v", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestAwkNum(t *testing.T) {
	for _, c := range []struct {
		in   string
		want float64
	}{
		{"5", 5}, {" 3", 3}, {"\t\n4", 4}, {"2.5", 2.5}, {".5", .5}, {"5.", 5}, {"+3", 3}, {"-1", -1}, {"1e1", 10}, {"1E2", 100}, {"1e", 1}, {"1e+", 1}, {"0", 0}, {"9", 9}, {"0.5", .5}, {"9.9", 9.9}, {"1e9", 1e9}, {"1e05", 1e5}, {"1e09", 1e9}, {"05", 5}, {"1.09", 1.09}, {"1.9", 1.9}, {"1.0", 1}, {"1e+2x", 100},
		{"3x", 3}, {"abc", 0}, {"", 0}, {".", 0}, {"-", 0}, {"0x10", 0}, {"1_0", 1}, {"1e999", math.Inf(1)},
		{"+inf", math.Inf(1)}, {"-INF", math.Inf(-1)}, {"inf", 0}, {"+infinity", 0}, {" +inf", math.Inf(1)}, {"+inf ", math.Inf(1)}, {"+inf5", 0}, {"- 3", 0}, {"+.5", .5}, {"1.e1", 10}, {".e1", 0},
	} {
		if got := awkNum(c.in); got != c.want {
			t.Errorf("awkNum(%q) = %v, want %v", c.in, got, c.want)
		}
	}
	if n := awkNum("+nan"); !math.IsNaN(n) || math.Signbit(n) {
		t.Errorf("awkNum(+nan) = %v, want +nan", n)
	}
	if n := awkNum("-nan"); !math.IsNaN(n) || !math.Signbit(n) {
		t.Errorf("awkNum(-nan) = %v, want -nan", n)
	}
}

func TestLocaleOf(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	for _, c := range []struct {
		env  map[string]string
		utf8 bool
	}{
		{nil, false}, {map[string]string{"LC_ALL": "C"}, false}, {map[string]string{"LC_ALL": "C.UTF-8"}, true},
		{map[string]string{"LANG": "en_US.utf8"}, true}, {map[string]string{"LANG": "C"}, false},
		{map[string]string{"LC_ALL": "C", "LANG": "C.UTF-8"}, false}, {map[string]string{"LC_ALL": "C.UTF-8", "LANG": "C"}, true},
		{map[string]string{"LC_CTYPE": "C.UTF-8", "LANG": "C"}, true}, {map[string]string{"LC_ALL": "", "LC_CTYPE": "", "LANG": "es_ES.UTF-8"}, true},
		{map[string]string{"LC_ALL": "POSIX"}, false},
	} {
		if got := localeOf(env(c.env)); got.utf8 != c.utf8 {
			t.Errorf("localeOf(%v) utf8 = %v, want %v", c.env, got.utf8, c.utf8)
		}
	}
}

func TestLocaleClasses(t *testing.T) {
	for _, r := range "09azAZ" {
		if !c8.isAlnum(r) || !u8.isAlnum(r) || !c8.isWord(r) {
			t.Errorf("%q is alphanumeric", r)
		}
	}
	for _, r := range "/:@[`{ _-.\u00e9" {
		if r != '_' && (c8.isAlnum(r) || (r < 0x80 && u8.isAlnum(r))) {
			t.Errorf("%q is not an ASCII alphanumeric", r)
		}
	}
	if !c8.isWord('_') || !u8.isWord('_') || c8.isWord('-') || c8.isWord('.') {
		t.Error("a word character is alphanumeric or an underscore")
	}
	if !u8.isAlnum('é') || !u8.isAlnum('中') || !u8.isAlnum('٣') || u8.isAlnum('—') || c8.isAlnum('é') || u8.isAlnum(invalidBase+0xE9) {
		t.Error("only a UTF-8 locale has non-ASCII letters and digits, and an invalid byte is none")
	}
	for _, r := range " \t\n\v\f\r" {
		if !c8.isSpace(r) || !u8.isSpace(r) {
			t.Errorf("%q is a space", r)
		}
	}
	for _, r := range []rune{0x1680, 0x2000, 0x2006, 0x2008, 0x200A, 0x2028, 0x2029, 0x205F, 0x3000} {
		if !u8.isSpace(r) || c8.isSpace(r) {
			t.Errorf("U+%04X is a space in UTF-8 only", r)
		}
	}
	for _, r := range []rune{0x85, 0xA0, 0x2007, 0x200B, 0x202F, 0x1FFF, 0x3001, 'a', 0x7F, 0x80, 0x1F} {
		if u8.isSpace(r) || c8.isSpace(r) {
			t.Errorf("U+%04X is not a space", r)
		}
	}
	for r, want := range map[rune]rune{'A': 'a', 'Z': 'z', 'M': 'm', '@': '@', '[': '[', 'a': 'a', 'É': 'É'} {
		if got := c8.lowerRune(r); got != want {
			t.Errorf("C lowerRune(%q) = %q, want %q", r, got, want)
		}
	}
	if u8.lowerRune('É') != 'é' || u8.lowerRune(invalidBase+0xC9) != invalidBase+0xC9 {
		t.Error("UTF-8 folds É to é and leaves an invalid byte alone")
	}
}

func TestIsInvalidIsTheByteMarkerRange(t *testing.T) {
	for r, want := range map[rune]bool{invalidBase + 0x7F: false, invalidBase + 0x80: true, invalidBase + 0xFF: true, invalidBase + 0x100: false, invalidBase: false, invalidBase - 0x80: false, 'a': false, 0xE9: false} {
		if got := isInvalid(r); got != want {
			t.Errorf("isInvalid(U+%04X) = %v, want %v", r, got, want)
		}
	}
}

func TestLocaleTextRoundTrips(t *testing.T) {
	for _, s := range []string{"", "abc", "é中", "a\xffb", "\x80\xc3", "\xe9\xe9"} {
		for _, l := range []loc{c8, u8} {
			if got := l.text(l.runes(s)); got != s {
				t.Errorf("text(runes(%q)) = %q (utf8=%v)", s, got, l.utf8)
			}
		}
	}
	if c8.width("é") != 2 || u8.width("é") != 1 || u8.width("\xff\xff") != 2 || u8.width("") != 0 {
		t.Error("width counts bytes in C and characters in UTF-8, an invalid byte as one")
	}
	if got := c8.trimSpaceRight(nil); len(got) != 0 {
		t.Errorf("trimSpaceRight(nil) = %q", got)
	}
	if got := u8.trimSpaceRight(u8.runes("a \t")); string(got) != "a" {
		t.Errorf("trimSpaceRight = %q", got)
	}
	if got := u8.trimSpaceLeft(u8.runes(" \ta")); string(got) != "a" {
		t.Errorf("trimSpaceLeft = %q", got)
	}
}

func TestExtOf(t *testing.T) {
	for _, c := range []struct {
		l    loc
		path string
		want string
	}{
		{c8, "d/a.txt", "txt"}, {c8, "/.hidden", noExt}, {c8, "/a.txt", "txt"}, {c8, "/", noExt}, {c8, "a.PDF", "pdf"}, {c8, "Makefile", noExt}, {c8, ".bashrc", noExt}, {c8, "d/.hidden", noExt}, {c8, "a.", noExt},
		{c8, "a.b.", noExt}, {c8, "..foo", "foo"}, {c8, ".a.b", "b"}, {c8, "x. ", " "}, {c8, "a.tar.gz", "gz"}, {c8, "d.d/file", noExt}, {c8, "dir/", noExt},
		{c8, "", noExt}, {c8, "a.É", "É"}, {u8, "a.É", "é"}, {u8, "a.ÑANDÚ", "ñandú"}, {u8, "a.\xff", noExt}, {u8, "a.é\xff", noExt}, {u8, "a.b\xe9.txt", "txt"},
		{u8, "é.é", "é"}, {u8, ".é", noExt}, {c8, "a.\xff", "\xff"}, {u8, "a.\x80", noExt}, {u8, "a.\xff", noExt}, {u8, "ééé", noExt}, {u8, "é.", noExt}, {c8, "é.", noExt}, {u8, "a\xff.txt", "txt"}, {c8, "a\xff.txt", "txt"}, {c8, "é.É", "É"}, {u8, "é.É", "é"}, {c8, "a.1É", "1É"}, {u8, "a.1É", "1é"},
	} {
		if got := newHistogram(c.l).extOf(c.path); got != c.want {
			t.Errorf("extOf(%q, utf8=%v) = %q, want %q", c.path, c.l.utf8, got, c.want)
		}
	}
}

func TestExcludedIsTheGitPathTest(t *testing.T) {
	for p, want := range map[string]bool{
		"/a/.git/x": true, "a/.git/b/c": true, ".git/x": false, "./.git/x": true, "a/.git": false, "a/.github/x": false,
		"a/x.git/y": false, "a/.git.d/y": false, "/.git/": true, "x/.GIT/y": false,
	} {
		if got := excluded(p); got != want {
			t.Errorf("excluded(%q) = %v, want %v", p, got, want)
		}
	}
}

func TestRowsStarOnCountOrBytes(t *testing.T) {
	h := newHistogram(c8)
	for i := 0; i < 5; i++ {
		h.add("cnt", 1)
	}
	h.add("big", mib)
	h.add("almost", mib-1)
	h.add("small", 10)
	got := map[string]bool{}
	for _, r := range h.rows(5, mib) {
		got[r.ext] = r.starred
	}
	want := map[string]bool{"cnt": true, "big": true, "almost": false, "small": false}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("starred = %v, want %v", got, want)
	}
	for _, r := range newHistogram(c8).rows(5, mib) {
		t.Errorf("an empty histogram has a row: %+v", r)
	}
}

func TestRowsOrderAndFormat(t *testing.T) {
	h := newHistogram(c8)
	for _, e := range []string{"b", "b", "a", "a", "c", noExt, "zz", "zz", "zz"} {
		h.add(e, 0)
	}
	var got []string
	for _, r := range h.rows(100, 1e18) {
		got = append(got, r.text)
	}
	want := []string{
		"zz                       3         0.0  ",
		"b                        2         0.0  ",
		"a                        2         0.0  ",
		"c                        1         0.0  ",
		"(no ext)                 1         0.0  ",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("rows =\n%q\nwant\n%q", got, want)
	}
}

func TestRowsPadByCharacters(t *testing.T) {
	for _, c := range []struct {
		l    loc
		ext  string
		want string
	}{
		{u8, "éé", "éé" + strings.Repeat(" ", 14) + "         1         0.0  "},
		{c8, "éé", "éé" + strings.Repeat(" ", 12) + "         1         0.0  "},
		{c8, strings.Repeat("x", 20), strings.Repeat("x", 20) + "         1         0.0  "},
	} {
		h := newHistogram(c.l)
		h.add(c.ext, 0)
		if got := h.rows(5, 1e18)[0].text; got != c.want {
			t.Errorf("row of %q (utf8=%v) = %q, want %q", c.ext, c.l.utf8, got, c.want)
		}
	}
}

func TestMegabytes(t *testing.T) {
	for v, want := range map[float64]string{0: "       0.0", 1: "       0.0", mib: "       1.0", 1.5 * mib: "       1.5", -5: "      -0.0", 123456 * mib: "  123456.0"} {
		if got := megabytes(v / mib); got != want {
			t.Errorf("megabytes(%v) = %q, want %q", v/mib, got, want)
		}
	}
	for v, want := range map[float64]string{math.Inf(1): "+inf", math.Inf(-1): "-inf", math.NaN(): "+nan", math.Copysign(math.NaN(), -1): "-nan"} {
		if got := megabytes(v); got != want {
			t.Errorf("megabytes(%v) = %q, want %q", v, got, want)
		}
	}
}

func TestHistogramRecords(t *testing.T) {
	h := newHistogram(c8)
	h.file(10, "d/a.txt")
	h.file(5, "d/nl\nname.txt") // records "5 d/nl" and "name.txt"
	h.file(7, "z\n123 b.c")     // records "7 z" and "123 b.c"
	h.record("")                // an empty line is one (no ext) record of size 0
	h.record("  8 e.f")         // leading blanks: the path starts at a column counted from the record start
	got := map[string]tally{}
	for k, v := range h.types {
		got[k] = *v
	}
	// "  8 e.f": $1 is "8", so the path is what starts at column length($1)+2 = 3 of the whole record: "8 e.f".
	want := map[string]tally{"txt": {1, 10}, noExt: {4, 12}, "c": {1, 123}, "f": {1, 8}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("types = %v, want %v", got, want)
	}
}

func TestStarredType(t *testing.T) {
	for _, c := range []struct {
		row  string
		want string
		ok   bool
	}{
		{"pdf                      5         0.0  *", "pdf", true}, {"(no ext)                 5         0.0  *", "(no ext)", true},
		{"pdf                      4         0.0  ", "", false}, {"a  b                     5         0.0  *", "a b", true},
		{"                         5         0.0  *", "", false}, {"a\tb                      5         0.0  *", "a b", true},
		{"*                        5         0.0  *", "*", true}, {"*                        4         0.0  ", "", false},
	} {
		got, ok := starredType(c.row)
		if got != c.want || ok != c.ok {
			t.Errorf("starredType(%q) = %q, %v; want %q, %v", c.row, got, ok, c.want, c.ok)
		}
	}
}
