package pdf

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

func legacyLines(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(legacyScript)
	if err != nil {
		t.Fatal(err)
	}
	return strings.SplitAfter(string(b), "\n")
}

// The embedded files are the frozen script's own text, read back from it: the help is `sed -n '2,40p'` and the
// program is the body of the `<<'PY'` heredoc.
func TestTheHelpIsLinesTwoToFortyOfTheFrozenScript(t *testing.T) {
	lines := legacyLines(t)
	if got := strings.Join(lines[1:40], ""); helpText != got {
		t.Errorf("help text differs from `sed -n 2,40p` of the frozen script:\n%q\n%q", helpText, got)
	}
	if !strings.HasPrefix(helpText, "#\n# extract-pdf.sh — Research-SDD PDF") || !strings.Contains(helpText, "#     -h, --help     this help\n") {
		t.Errorf("help text: %q", helpText[:60])
	}
}

func TestTheEmbeddedProgramIsTheHeredocOfTheFrozenScript(t *testing.T) {
	lines := legacyLines(t)
	start, end := -1, -1
	for i, l := range lines {
		if strings.HasSuffix(strings.TrimRight(l, "\n"), "<<'PY'") {
			start = i + 1
		}
		if start >= 0 && end < 0 && l == "PY\n" {
			end = i
		}
	}
	if start < 0 || end < 0 {
		t.Fatalf("heredoc not found in the frozen script (%d,%d)", start, end)
	}
	if want := strings.Join(lines[start:end], ""); pymupdfSource != want {
		t.Errorf("embedded program differs from the heredoc:\n%q\n%q", pymupdfSource, want)
	}
}

func TestParseArgsFirstEventWins(t *testing.T) {
	for _, tc := range []struct {
		args    []string
		o       options
		help    bool
		problem string
	}{
		{nil, options{lang: "spa+eng"}, false, ""},
		{[]string{"a.pdf"}, options{lang: "spa+eng", in: "a.pdf"}, false, ""},
		{[]string{"a.pdf", "b.pdf"}, options{lang: "spa+eng", in: "b.pdf"}, false, ""},
		{[]string{"-o", "x", "-p", "1-2", "--lang", "eng", "--engine", "marker", "--premium", "-f", "-q", "a"},
			options{out: "x", rng: "1-2", lang: "eng", engine: "marker", in: "a", premium: true, force: true, quiet: true}, false, ""},
		{[]string{"--force", "--quiet", "a"}, options{lang: "spa+eng", in: "a", force: true, quiet: true}, false, ""},
		{[]string{"-o", ""}, options{lang: "spa+eng"}, false, ""},
		{[]string{"-o", "-q"}, options{lang: "spa+eng", out: "-q"}, false, ""},
		{[]string{"-h", "--bogus"}, options{lang: "spa+eng"}, true, ""},
		{[]string{"--help"}, options{lang: "spa+eng"}, true, ""},
		{[]string{"--bogus", "-h"}, options{lang: "spa+eng"}, false, "unknown option: --bogus"},
		{[]string{"-"}, options{lang: "spa+eng"}, false, "unknown option: -"},
		{[]string{"--"}, options{lang: "spa+eng"}, false, "unknown option: --"},
		{[]string{"-O"}, options{lang: "spa+eng"}, false, "unknown option: -O"},
		{[]string{"a", "-o"}, options{lang: "spa+eng", in: "a"}, false, "option -o needs a value"},
		{[]string{"-p"}, options{lang: "spa+eng"}, false, "option -p needs a value"},
		{[]string{"--lang"}, options{lang: "spa+eng"}, false, "option --lang needs a value"},
		{[]string{"--engine"}, options{lang: "spa+eng"}, false, "option --engine needs a value"},
		{[]string{"-q", "-h", "-o"}, options{lang: "spa+eng", quiet: true}, true, ""},
	} {
		got := parseArgs(tc.args)
		if got.o != tc.o || got.help != tc.help || got.problem != tc.problem {
			t.Errorf("%q: got %+v", tc.args, got)
		}
	}
}

func TestAwkNumberIsTheNumericPrefix(t *testing.T) {
	for in, want := range map[string]float64{
		"": 0, "0": 0, "7": 7, "05": 5, " 4": 4, "\t\n9": 9, "+2": 2, "-2": -2, "1.5": 1.5, ".5": 0.5, "5.": 5, "7x": 7, "x7": 0, "a": 0,
		"1e2": 100, "1E2": 100, "1e": 1, "1e+": 1, "1e+2": 100, "1e-2": 0.01, "0x10": 0, "1 2": 1, ".": 0, "+": 0, "-.": 0, "1.2.3": 1.2,
	} {
		if got := awkNumber(in); got != want {
			t.Errorf("awkNumber(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestAwkIntTruncatesTowardZero(t *testing.T) {
	for in, want := range map[float64]string{0: "0", 1: "1", 2.9: "2", -2.9: "-2", 2.5: "2", 1e15: "1000000000000000", 1e19: "10000000000000000000"} {
		if got := awkInt(in); got != want {
			t.Errorf("awkInt(%v) = %q, want %q", in, got, want)
		}
	}
}

// The anchors: the first one before everything, every form feed starts the next page, every record ends with a
// newline. Form feeds first, middle and last in a record, and no form feed at all.
func TestAnchorPagesFormFeedPositions(t *testing.T) {
	a := func(n string) string { return "<!-- ===== p." + n + " ===== -->" }
	for _, tc := range []struct{ name, text, first, want string }{
		{"empty text", "", "1", "\n" + a("1") + "\n\n"},
		{"one line no form feed", "x\n", "1", "\n" + a("1") + "\n\nx\n"},
		{"last line without a newline", "x", "1", "\n" + a("1") + "\n\nx\n"},
		{"form feed alone", "\f", "1", "\n" + a("1") + "\n\n" + "\n\n" + a("2") + "\n\n\n"},
		{"form feed last in the record", "x\f", "3", "\n" + a("3") + "\n\nx\n\n" + a("4") + "\n\n\n"},
		{"form feed first in the record", "\fx\n", "1", "\n" + a("1") + "\n\n\n\n" + a("2") + "\n\nx\n"},
		{"form feed in the middle", "a\fb\n", "1", "\n" + a("1") + "\n\na\n\n" + a("2") + "\n\nb\n"},
		{"two form feeds in one record", "a\fb\fc\n", "1", "\n" + a("1") + "\n\na\n\n" + a("2") + "\n\nb\n\n" + a("3") + "\n\nc\n"},
		{"first page a fraction keeps counting", "a\f\fb", "1.5", "\n" + a("1") + "\n\na\n\n" + a("2") + "\n\n\n\n" + a("3") + "\n\nb\n"},
		{"first page not a number is zero", "a\fb", "x", "\n" + a("0") + "\n\na\n\n" + a("1") + "\n\nb\n"},
		{"blank lines are records", "\n\n", "1", "\n" + a("1") + "\n\n\n\n"},
	} {
		if got := anchorPages(tc.text, tc.first); got != tc.want {
			t.Errorf("%s: got %q want %q", tc.name, got, tc.want)
		}
	}
}

func TestPrintfDReadsTheNumberPrefixLikeBash(t *testing.T) {
	for in, want := range map[string]int64{
		"": 0, "0": 0, "3": 3, "010": 8, "08": 0, "0x10": 16, "0X1f": 31, "0x": 0, "0xg": 0, " 3": 3, "\t3": 3, "+3": 3, "-3": -3, "1.5": 1, "1 2": 1,
		"abc": 0, "12abc": 12, "9": 9, "07": 7, "1+1": 1,
	} {
		if got := printfD(in); got != want {
			t.Errorf("printfD(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestAddOneEvaluatesThePageNumberLikeBashArithmetic(t *testing.T) {
	for _, tc := range []struct {
		in   string
		n    int64
		kind arith
	}{
		{"1", 2, arithOK}, {"0", 1, arithOK}, {"10", 11, arithOK}, {"010", 9, arithOK}, {"0x10", 17, arithOK}, {"0x", 1, arithOK},
		{"+3", 4, arithOK}, {" 3 ", 4, arithOK}, {"", 1, arithOK}, {"  ", 1, arithOK}, {"1+1", 3, arithOK}, {"1 + 2 + 3", 7, arithOK}, {"+1+1", 3, arithOK},
		{"08", 0, arithError}, {"1 2", 0, arithError}, {"1.5", 0, arithError}, {"1+", 0, arithError}, {"+", 0, arithError}, {"1*2", 0, arithError}, {"12abc", 0, arithError}, {"1+2x", 0, arithError},
		{"abc", 0, arithUnbound}, {"_x", 0, arithUnbound}, {"1+abc", 0, arithUnbound}, {"X1", 0, arithUnbound},
	} {
		if n, kind := addOne(tc.in); kind != tc.kind || (kind == arithOK && n != tc.n) {
			t.Errorf("addOne(%q) = %d,%d want %d,%d", tc.in, n, kind, tc.n, tc.kind)
		}
	}
}

// The font count: the newlines after the two header lines of pdffonts, first / middle / last / single.
func TestCountAfterHeader(t *testing.T) {
	for in, want := range map[string]int{
		"": 0, "h": 0, "h\n": 0, "h\n-": 0, "h\n-\n": 0, "h\n-\nf": 0, "h\n-\nf\n": 1, "h\n-\nf1\nf2\n": 2, "h\n-\nf1\nf2": 1, "h\n-\n\n": 1, "\n\n\n": 1, "h\n-\nf1\nf2\nf3\n": 3,
	} {
		if got := countAfterHeader([]byte(in)); got != want {
			t.Errorf("countAfterHeader(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestSampleCountsAreByteClasses(t *testing.T) {
	if got := nonSpace([]byte(" \t\n\v\f\rab c\xc3\xa9")); got != 5 {
		t.Errorf("nonSpace = %d", got)
	}
	if got := asciiAlnum([]byte("aZ09_-é \n")); got != 4 {
		t.Errorf("asciiAlnum = %d", got)
	}
	if nonSpace(nil) != 0 || asciiAlnum(nil) != 0 {
		t.Error("empty sample must count zero")
	}
}

func TestPagesTotalIsTheSecondFieldOfEveryPagesLine(t *testing.T) {
	for _, tc := range []struct{ stub, want string }{
		{"pdfinfo", "3"}, {"pdfinfo-first", "5"}, {"pdfinfo-last", "5"}, {"pdfinfo-multi", "3\n4"}, {"pdfinfo-novalue", ""},
		{"pdfinfo-glued", "\n7"}, {"pdfinfo-nomatch", ""}, {"pdfinfo-empty", ""}, {"pdfinfo-12", "12"},
	} {
		w := newWorld(t, scenario{stubs: []string{tc.stub}})
		r := w.goRun([]string{"--engine", "pdftotext", "-f", "-o", w.work + "/o.md", "in/a.pdf"})
		want := "  pages      : all/" + tc.want + "\n"
		if !strings.Contains(r.out, want) {
			t.Errorf("%s: %q does not contain %q", tc.stub, r.out, want)
		}
	}
}

func TestErrTextIsTheCLibraryText(t *testing.T) {
	for _, path := range []string{"/proc/no/such/dir", "/proc/self/cmdline/x"} {
		_, err := os.Stat(path)
		if got := errText(err); got != "No such file or directory" && got != "Not a directory" {
			t.Errorf("%s: %q", path, got)
		}
	}
	if got := errText(os.ErrInvalid); got != "invalid argument" {
		t.Errorf("a non-errno error keeps its text: %q", got)
	}
}

func TestFirstMarkdownSkipsNothingThatMatchesAndIsDepthFirstInNameOrder(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"b/x.md", "a/sub/z.md", "a/y.md", ".hidden.md", "c.txt"} {
		p := dir + "/" + f
		if err := os.MkdirAll(p[:strings.LastIndex(p, "/")], 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got := firstMarkdown(dir); got != dir+"/.hidden.md" {
		t.Errorf("a dot file matches find -name '*.md': got %q", got)
	}
	if err := os.Remove(dir + "/.hidden.md"); err != nil {
		t.Fatal(err)
	}
	if got := firstMarkdown(dir); got != dir+"/a/sub/z.md" {
		t.Errorf("depth first, name order: got %q", got)
	}
	if got := firstMarkdown(t.TempDir()); got != "" {
		t.Errorf("an empty directory has none: %q", got)
	}
	if got := firstMarkdown(dir + "/missing"); got != "" {
		t.Errorf("an absent directory has none: %q", got)
	}
}

func TestIsIFSAndSlugsAreWhatTheyName(t *testing.T) {
	for r, want := range map[rune]bool{' ': true, '\t': true, '\n': true, '\r': false, 'a': false, '-': false} {
		if isIFS(r) != want {
			t.Errorf("isIFS(%q) = %v", r, !want)
		}
	}
	if got := reflect.DeepEqual(strings.FieldsFunc(" a\tb\nc  ", isIFS), []string{"a", "b", "c"}); !got {
		t.Error("word splitting")
	}
}
