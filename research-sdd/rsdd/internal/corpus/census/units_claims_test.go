package census

import (
	"reflect"
	"testing"
)

func TestParseList(t *testing.T) {
	for _, c := range []struct {
		in    string
		items []string
		seps  []string
		rest  string
		term  bool
	}{
		{"aaa, bbb — x", []string{"aaa", "bbb"}, []string{"", ","}, "—  x", true},
		{".aaa/.bbb", []string{".aaa", ".bbb"}, []string{"", "/"}, "", true},
		{"ccc, .zzz", []string{"ccc", ".zzz"}, []string{"", ","}, "", true},
		{"aaa\\", []string{"aaa"}, []string{""}, "\\", false},
		{"bbb-lib", []string{bad}, nil, "", true},
		{"ccc -d", []string{"ccc"}, []string{""}, "-d", false},
		{"git log", []string{"git"}, []string{""}, "log", false},
		{"aaa/", []string{"aaa", bad}, []string{""}, "", true},
		{"bbb,", []string{"bbb", bad}, []string{""}, "", true},
		{"aaa, pdf.js", []string{"aaa", bad}, []string{""}, "", true},
		{"- x", []string{bad}, nil, "x", false},
		{"**bbb** — dismissed", []string{"bbb"}, []string{""}, "—  dismissed", true},
		{"aaa/bbb: dismissed", []string{"aaa", "bbb"}, []string{"", "/"}, ": dismissed", true},
		{"aaa & bbb", []string{"aaa", "bbb"}, []string{"", "&"}, "", true},
		{"c, js", []string{"c", "js"}, []string{"", ","}, "", true},
		{"pdf.js", []string{bad}, nil, "", true},
		{"tar.gz", []string{bad}, nil, "", true},
		{".tar.gz — 5 files", []string{".tar.gz"}, []string{""}, "—  5 files", true},
		{"aaa --x", []string{"aaa"}, []string{""}, "--x", true},
		{"ccc - w", []string{"ccc"}, []string{""}, "- w", true},
		{"ccc -", []string{"ccc"}, []string{""}, "-", true},
		{"aaa:", []string{"aaa"}, []string{""}, ":", true},
		{"a b c", []string{"a"}, []string{""}, "b c", false},
		{"***", nil, nil, "", true},
		{"~~aaa~~, ~bbb~ — y", []string{"aaa", "bbb"}, []string{"", ","}, "—  y", true},
		{"aaa,,bbb", []string{"aaa", bad}, []string{""}, ",bbb", false},
		{"", nil, nil, "", true},
		{"—", []string{bad}, nil, "", true},
		{"aaa—x", []string{"aaa"}, []string{""}, "— x", true},
		{".a..b", []string{bad}, nil, "", true},
		{".a.b.c", []string{".a.b.c"}, []string{""}, "", true},
		{"a.b", []string{bad}, nil, "", true},
		{"_x1/.y", []string{"_x1", ".y"}, []string{"", "/"}, "", true},
		{"aaa , bbb", []string{"aaa", "bbb"}, []string{"", ","}, "", true},
		{"aaa/ bbb", []string{"aaa", "bbb"}, []string{"", "/"}, "", true},
	} {
		got := u8.parseList(c.in)
		if !reflect.DeepEqual(got.items, c.items) || !reflect.DeepEqual(got.seps, c.seps) || got.rest != c.rest || got.term != c.term {
			t.Errorf("parseList(%q) = %q %q %q %v; want %q %q %q %v", c.in, got.items, got.seps, got.rest, got.term, c.items, c.seps, c.rest, c.term)
		}
	}
	if got := u8.parseList("é, ñandú"); !reflect.DeepEqual(got.items, []string{"é", "ñandú"}) {
		t.Errorf("a UTF-8 locale reads é and ñandú as types: %q", got.items)
	}
	if got := c8.parseList("é, x"); !reflect.DeepEqual(got.items, []string{bad}) {
		t.Errorf("the C locale reads no non-ASCII type token: %q", got.items)
	}
}

func TestTypeToken(t *testing.T) {
	for in, want := range map[string]bool{
		"aaa": true, "a_1": true, ".aaa": true, ".tar.gz": true, ".a.b.c": true, "": false, ".": false, "..a": false, ".a.": false, "a.b": false,
		"a-b": false, "a b": false, ".a b": false, "a.": false, "_": true, "é": true,
	} {
		if got := u8.typeToken(u8.runes(in)); got != want {
			t.Errorf("typeToken(%q) = %v, want %v", in, got, want)
		}
	}
	if c8.typeToken(c8.runes("é")) {
		t.Error("the C locale has no non-ASCII word character")
	}
}

func TestSpanTypes(t *testing.T) {
	for _, c := range []struct {
		span string
		want []string
	}{
		{"aaa", []string{"aaa"}}, {".aaa/.bbb", []string{"aaa", "bbb"}}, {"ccc, .zzz", []string{"ccc", "zzz"}}, {".tar.gz", []string{"gz"}},
		{"c", []string{"c"}}, {"js", []string{"js"}}, {"ccc & zzz", []string{"ccc", "zzz"}}, {"dir/bbb", nil}, {"x/ccc/y", nil}, {"bin/sh", nil},
		{".aaa/bbb", nil}, {"aaa\\", nil}, {"bbb-lib", nil}, {"ccc -d", nil}, {"git log", nil}, {"aaa/", nil}, {"bbb,", nil}, {"aaa, pdf.js", nil},
		{"c, js", nil}, {"c&js", nil}, {".c, js", nil}, {".c, .js", []string{"c", "js"}}, {"", nil}, {"  ", nil}, {"ccc, jpg", []string{"ccc", "jpg"}},
	} {
		if got := u8.spanTypes(c.span); !reflect.DeepEqual(got, c.want) {
			t.Errorf("spanTypes(%q) = %q, want %q", c.span, got, c.want)
		}
	}
}

func TestSpanClaimsPairBackticksPerLine(t *testing.T) {
	got := u8.spanClaims([]string{"`aaa` and `bbb` plus `dir/ccc`", "unpaired ` tick .ccc", "`zzz", "wrapped `", "ccc` here", "``", "a`.js`b"})
	if want := []string{"aaa", "bbb", "js"}; !reflect.DeepEqual(got, want) {
		t.Errorf("spanClaims = %q, want %q", got, want)
	}
}

func TestHeadClaims(t *testing.T) {
	for _, c := range []struct {
		line string
		want []string
	}{
		{"- aaa, bbb — dismissed: fixtures", []string{"aaa", "bbb"}}, {"- .ccc — y", []string{"ccc"}}, {"- aaa/bbb: dismissed", []string{"aaa", "bbb"}},
		{"- **ccc** — dismissed", []string{"ccc"}}, {"- parser ccc — x", nil}, {"- **aaa files** — prose", nil}, {"- bbb rotation — prose", nil},
		{"- A handful of .zzz files", nil}, {"- .tar.gz — 5 files", []string{"gz"}}, {"- tar.gz — x", nil}, {"- gz.tar — x", nil},
		{"- js, c — x", nil}, {"- vendor/ccc — x", nil}, {"- vend/ccc — x", nil}, {"- ven/ccc — x", []string{"ven", "ccc"}}, {"- jpg/png", []string{"jpg", "png"}}, {"- bbb/ccc", []string{"bbb", "ccc"}},
		{"- ccc/ — directory", nil}, {"- aaa: dismissed", []string{"aaa"}}, {"- ccc - spaced hyphen", []string{"ccc"}}, {"- aaa", []string{"aaa"}},
		{"- aaa and more", nil}, {"- aaa, bbb and more", []string{"aaa"}}, {"* ccc — x", []string{"ccc"}}, {"+ ccc — x", []string{"ccc"}},
		{"  - ccc — x", []string{"ccc"}}, {"-ccc — x", nil}, {"- ", nil}, {"-", nil}, {"ccc — x", nil}, {"| ccc |", nil}, {"- .AAA, .Bbb — x", []string{"AAA", "Bbb"}},
		{"- .aaa/vendor", nil}, {"- aaa/vendor", nil}, {"- .aaa/.vendor", []string{"aaa", "vendor"}},
	} {
		if got := u8.headClaims([]string{c.line}); !reflect.DeepEqual(got, c.want) {
			t.Errorf("headClaims(%q) = %q, want %q", c.line, got, c.want)
		}
	}
}

func TestProseClaimsBoundaries(t *testing.T) {
	for _, c := range []struct {
		line string
		want bool
	}{
		{".aaa", true}, {"read .aaa files", true}, {"the .aaa.", true}, {"the .aaa. And", true}, {"(.aaa)", true}, {"[.aaa]", true}, {"\".aaa\"", true},
		{".aaa,", true}, {".aaa:", true}, {".aaa;", true}, {"x .aaa", true}, {"a\t.aaa", true}, {"x.y.aaa", false}, {".y.aaa", true}, {"x .y.aaa", true},
		{"notes.aaa", false}, {"x.aaa.map", false}, {".aaa.map", false}, {".aaax", false}, {"xaaa", false}, {"a/.aaa", false}, {"non-.aaa", false}, {"_.aaa", false},
		{".aaa_", false}, {".aaa1", false}, {".aaa.", true}, {".aaa..", true}, {".aaa.x", false}, {".aaa._", false}, {".aaa. x", true}, {"dir/aaa", false}, {"aaa", false},
		{"é.aaa", false}, {".aaaé", false}, {" .aaa", true}, {"-.aaa", false}, {"+.aaa", true}, {"=.aaa", true}, {".b.c.aaa", true}, {"x.b.c.aaa", false}, {"1.aaa", false},
		{".AAA", true}, {"read .Aaa", true}, {"..aaa", false}, {" ..aaa", false}, {".x..aaa", false},
	} {
		if got := u8.proseClaims([]string{c.line}, "aaa"); got != c.want {
			t.Errorf("proseClaims(%q, aaa) = %v, want %v", c.line, got, c.want)
		}
	}
	if !u8.proseClaims([]string{"nothing", "", "then .aaa here"}, "aaa") || u8.proseClaims(nil, "aaa") || u8.proseClaims([]string{""}, "aaa") {
		t.Error("claims are read line by line: a later line can claim, no line cannot")
	}
	if u8.proseClaims([]string{".aaa"}, "aa") || u8.proseClaims([]string{".aa"}, "aaa") {
		t.Error("a type is a whole token: .aaa does not claim aa and .aa does not claim aaa")
	}
}

func TestProseClaimsFoldsCase(t *testing.T) {
	if !u8.proseClaims([]string{".BBB"}, "bbb") || !c8.proseClaims([]string{".BBB"}, "bbb") || !u8.proseClaims([]string{".bbb"}, "BBB") {
		t.Error("the match ignores case")
	}
	if !u8.proseClaims([]string{".ÑANDÚ"}, "ñandú") || c8.proseClaims([]string{".ÑANDÚ"}, "ñandú") {
		t.Error("only a UTF-8 locale folds non-ASCII case")
	}
	if !u8.proseClaims([]string{"x.y.tar.gz"}, "gz") && u8.proseClaims([]string{"x.y.tar.gz"}, "tar") {
		t.Error("compound names claim nothing as filenames")
	}
	if !u8.proseClaims([]string{"unpack .tar.gz"}, "gz") || u8.proseClaims([]string{"unpack .tar.gz"}, "tar") {
		t.Error("'.tar.gz' claims its last segment, gz, and not tar")
	}
}

func TestMentionsAndClaimedExactly(t *testing.T) {
	if !u8.mentions([]string{"x", "the (NO EXT) files"}, noExt) || u8.mentions([]string{"no ext"}, noExt) || u8.mentions(nil, noExt) {
		t.Error("(no ext) is a case-folded substring of a line")
	}
	if !u8.claimedExactly([]string{"AAA", "bbb"}, "aaa") || u8.claimedExactly([]string{"aaax"}, "aaa") || u8.claimedExactly(nil, "aaa") {
		t.Error("a collected type equals the extension ignoring case")
	}
}

func TestInherited(t *testing.T) {
	for line, want := range map[string]bool{
		"- none — census inherited from parent": true, "- none -- census inherited": true, "  - NONE — Census Inherited": true, "-none — census inherited": true,
		"- none  —  census inherited": true, "- none — census inheritedZ": true, "none — census inherited": false, "- none - census inherited": false,
		"- none—census inherited": false, "- nonee — census inherited": false, "- none — censusinherited": false, "* none — census inherited": false,
		"- none —census inherited": false, "- none --census inherited": false, "- none ---- census inherited": false, "x - none — census inherited": false,
	} {
		if got := u8.inherited([]string{"## Dismissed file types", "", line}); got != want {
			t.Errorf("inherited(%q) = %v, want %v", line, got, want)
		}
	}
	if u8.inherited(nil) || u8.inherited([]string{""}) {
		t.Error("nothing declared, nothing inherited")
	}
}
