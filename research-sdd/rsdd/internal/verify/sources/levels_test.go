package sources

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestHashRowsKeepRowsWithSevenPipesOrMore(t *testing.T) {
	t.Parallel()
	md := "| a/x.pdf | d | u | d | H1 | B1 |\n" + // 7 pipes: kept
		"| sources/b.pdf | d | u | d | H2 | B1 | x | y |\n" + // 9 pipes: kept
		"| c.pdf | d | u | H3 | B1 |\n" + // 6 pipes: skipped
		"|` d.pdf `| d | u | d | ` H4 ` | B1 |\n" + // backticks and blanks go
		`| e\|f.pdf | d | u | d | H5 | B1 |` + "\n" + // the escaped pipe is not a separator
		"| last.pdf | d | u | d | H6 | B1 |" // no newline: never read
	got := hashRows(registry{data: []byte(md)})
	want := []regRow{{"a/x.pdf", "H1"}, {"b.pdf", "H2"}, {"d.pdf", "H4"}, {"e|f.pdf", "H5"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("hashRows = %v, want %v", got, want)
	}
	if got := hashRows(registry{}); len(got) != 0 {
		t.Errorf("an empty registry has rows: %v", got)
	}
}

func TestRegisteredKeys(t *testing.T) {
	t.Parallel()
	md := "# t\n| File | Type |\n|---|---|\n| a.pdf | x |\n|` sources/b.md `| x |\n| : | x |\n|   | x |\n| web-snapshots/c d.md | x |\n" +
		`| p\|q.md | x |` + "\n  | indented.md | x |\n| sources/sources/e.md | x |\n"
	got := registeredKeys(registry{data: []byte(md)})
	want := []string{"a.pdf", "b.md", "web-snapshots/cd.md", "p|q.md", "sources/e.md"} // blanks inside a key go too
	if !reflect.DeepEqual(got, want) {
		t.Errorf("registeredKeys = %q, want %q", got, want)
	}
	if got := registeredKeys(registry{}); got != nil {
		t.Errorf("no registry has keys: %v", got)
	}
}

func TestElidedCitationRules(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]bool{"": true, "md": true, ".md": true, "....md": true, "x": true, "x.md": false, ".x.md": false, "..a.b": false, "a.": false, "...": true, ".": true} {
		if got := degenerateTail(in); got != want {
			t.Errorf("degenerateTail(%q) = %v, want %v", in, got, want)
		}
	}
	tails := []string{"", "md", "page.md", "x.y"}
	for _, c := range []struct {
		base, rel string
		want      bool
	}{
		{"page.md", "web-snapshots/a/page.md", true}, {"other.md", "web-snapshots/a/other.md", false}, {"a.md", "web-snapshots/zpage.md", true},
		{"x.md", "web-snapshots/x.md", false}, {"q.x.y", "web-snapshots/q.x.y", true}, {"z", "web-snapshots/mypage.md", true}, {"md", "md", false},
	} {
		if got := elidedCited(tails, c.base, c.rel); got != c.want {
			t.Errorf("elidedCited(%q, %q) = %v, want %v", c.base, c.rel, got, c.want)
		}
	}
	if elidedCited(nil, "a", "b") {
		t.Error("no tails, no elided citation")
	}
}

func TestEmptyDigestFindings(t *testing.T) {
	t.Parallel()
	recs := func(lines ...string) []string { return lines }
	for _, c := range []struct {
		name string
		in   []string
		want int
	}{
		{"sha256", recs("| a | " + emptySHA256 + " |"), 1},
		{"sha1", recs("| " + emptySHA1 + " |"), 1},
		{"md5", recs("|" + emptyMD5 + "|"), 1},
		{"uppercase and ticks", recs("| `" + toUpper(emptyMD5) + "` |"), 1},
		{"prefix 8 with ellipsis", recs("| " + emptySHA256[:8] + "… |"), 1},
		{"prefix 7 with ellipsis", recs("| " + emptySHA256[:7] + "… |"), 0},
		{"prefix 8 without ellipsis", recs("| " + emptySHA256[:8] + " |"), 0},
		{"ascii ellipsis", recs("| " + emptySHA1[:20] + "... |"), 1},
		{"full digest then ellipsis", recs("| " + emptyMD5 + "… |"), 1},
		{"longer than the digest", recs("| " + emptySHA1 + "ab… |"), 0},
		{"not a prefix", recs("| e3b0c44f… |"), 0},
		{"contained in a longer string", recs("| x" + emptyMD5 + " |"), 0},
		{"first cell", recs("| " + emptyMD5), 1},
		{"last cell without closing pipe", recs("| a | " + emptyMD5), 1},
		{"escaped pipe joins the cells", recs(`| x \| ` + emptyMD5 + " |"), 0},
		{"not a row", recs(emptyMD5, " | "+emptyMD5), 0},
		{"two cells on a row", recs("| " + emptyMD5 + " | " + emptySHA1 + " |"), 2},
		{"empty cell", recs("| | |"), 0},
		{"unicode blank inside", recs("| " + emptyMD5[:10] + " " + emptyMD5[10:] + " |"), 1},
	} {
		if got := emptyDigestFindings(c.in); len(got) != c.want {
			t.Errorf("%s: %d findings %q, want %d", c.name, len(got), got, c.want)
		}
	}
	got := emptyDigestFindings([]string{"x", "| a | " + emptySHA256 + " |"})
	want := "   empty-digest: SOURCES.md line 2 — a cell holds the sha256 digest of EMPTY input (e3b0c44298fc1c14…) — proves nothing (file missing/empty when hashed); re-hash the real file"
	if len(got) != 1 || got[0] != want {
		t.Errorf("finding text: %q", got)
	}
	if s, ok := trimElision("ab…"); s != "ab" || !ok {
		t.Error("trimElision …")
	}
	if s, ok := trimElision("ab..."); s != "ab" || !ok {
		t.Error("trimElision ...")
	}
	if s, ok := trimElision("ab.."); s != "ab.." || ok {
		t.Error("trimElision ..")
	}
}

func TestCitedPathsAndElidedTails(t *testing.T) {
	t.Parallel()
	files := []mdFile{
		{path: "a", data: []byte("sources/z.pdf sources/a.json,sources/x.jsonl sources/.../d.pdf sources/SOURCES.md\nsources/m.md sources/a.json\n")},
		{path: "bin", data: []byte("sources/hidden.pdf\x00")},
		{path: "b", data: []byte("web-snapshots/...tail.md) `web-snapshots/...q.md` web-snapshots/...a b web-snapshots/...tail.md\nweb-snapshots/.... x\n")},
	}
	m := &mdSet{loaded: true, grep: files}
	if got, want := citedPaths(m), []string{"sources/a.json", "sources/m.md", "sources/x.jsonl", "sources/z.pdf"}; !reflect.DeepEqual(got, want) {
		t.Errorf("citedPaths = %q, want %q", got, want)
	}
	if got, want := elidedTails(m), []string{".", "a", "q.md", "tail.md"}; !reflect.DeepEqual(got, want) {
		t.Errorf("elidedTails = %q, want %q", got, want)
	}
	if got := sortU([]string{"b", "a", "b", "a", "c"}); !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Errorf("sortU = %q", got)
	}
	if got := sortU(nil); len(got) != 0 {
		t.Errorf("sortU(nil) = %q", got)
	}
}

func TestNotVerbatimAndHead(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]bool{"(x) a.pdf": true, "a.pdf (old)": true, "a.pdf\t(old)": true, "a.pdf\u2003(old)": true, "a.pdf\u00a0(old)": false,
		"a.pdf(old)": false, "a.pdf": false, "": false, "a (": true, "(": true, " (": true, "\u3000(x": true} {
		if got := notVerbatim(in); got != want {
			t.Errorf("notVerbatim(%q) = %v, want %v", in, got, want)
		}
	}
	if head("abcdef", 3) != "abc" || head("ab", 3) != "ab" || head("", 3) != "" || head("abc", 3) != "abc" {
		t.Error("head")
	}
	if !isFull64Hex(shaOf("x")) || !isFull64Hex(toUpper(shaOf("x"))) || isFull64Hex(shaOf("x")[:63]) || isFull64Hex(shaOf("x")+"a") || isFull64Hex(shaOf("x")[:63]+"g") {
		t.Error("isFull64Hex")
	}
}

func TestFileSHA256AndReadable(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := filepath.Join(dir, "f")
	must(t, os.WriteFile(p, []byte("page"), 0o644))
	if got := fileSHA256(p); got != shaOf("page") {
		t.Errorf("fileSHA256 = %q", got)
	}
	if fileSHA256(filepath.Join(dir, "missing")) != "" || fileSHA256(dir) != "" {
		t.Error("an unreadable path has no digest")
	}
	if !readable(p) || readable(filepath.Join(dir, "missing")) {
		t.Error("readable")
	}
	if !bytes.Equal([]byte(shaOf("")), []byte(emptySHA256)) {
		t.Error("shaOf")
	}
}
