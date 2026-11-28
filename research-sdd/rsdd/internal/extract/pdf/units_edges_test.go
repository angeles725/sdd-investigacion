package pdf

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// Boundary cases of the small helpers: every character class edge, the integer limit, the empty and the shortest
// inputs. Each pins a comparison the mutation run flips.

func TestAwkNumberDigitEdges(t *testing.T) {
	for in, want := range map[string]float64{
		"1.9": 1.9, "1.05": 1.05, ".9": 0.9, ".05": 0.05, "1.09": 1.09, "5e09": 5e9, "5e9": 5e9, "5e19": 5e19, "5e10": 5e10, "5e90": 5e90, "5e00": 5, "2e5": 2e5,
		"0": 0, "9": 9, "09": 9, "90": 90, "0.0": 0, "9.9": 9.9, "1e": 1, "1e-": 1, "1e-0": 1, "1e-9": 1e-9,
	} {
		if got := awkNumber(in); got != want {
			t.Errorf("awkNumber(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestAwkIntAtTheInt64Limit(t *testing.T) {
	for in, want := range map[float64]string{
		9223372036854775807:  "9223372036854775808", // the nearest float64 is 2^63
		-9223372036854775808: "-9223372036854775808", 1e19: "10000000000000000000", -1e19: "-10000000000000000000", 4503599627370496: "4503599627370496",
	} {
		if got := awkInt(in); got != want {
			t.Errorf("awkInt(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestAsciiAlnumClassEdges(t *testing.T) {
	member := "09azAZ"
	neighbours := "/:`{@[" // the byte before and after each range
	if got := asciiAlnum([]byte(member)); got != len(member) {
		t.Errorf("members: %d of %d", got, len(member))
	}
	if got := asciiAlnum([]byte(neighbours)); got != 0 {
		t.Errorf("non-members counted: %d", got)
	}
}

func TestHexAndWordStartEdges(t *testing.T) {
	for _, c := range "0123456789abcdefABCDEF" {
		if hexVal(byte(c)) < 0 {
			t.Errorf("hexVal(%q) is not a digit", c)
		}
	}
	for _, c := range "/:`g@G[{" {
		if hexVal(byte(c)) >= 0 {
			t.Errorf("hexVal(%q) is a digit", c)
		}
	}
	for c, want := range map[byte]int{'0': 0, '9': 9, 'a': 10, 'f': 15, 'A': 10, 'F': 15} {
		if hexVal(c) != want {
			t.Errorf("hexVal(%q) = %d, want %d", c, hexVal(c), want)
		}
	}
	for _, c := range "_azAZ" {
		if !isWordStart(byte(c)) {
			t.Errorf("isWordStart(%q) = false", c)
		}
	}
	for _, c := range "09`{@[/-" {
		if isWordStart(byte(c)) {
			t.Errorf("isWordStart(%q) = true", c)
		}
	}
	for _, in := range []string{"a", "z1", "A", "Z", "_", "a+1", "1+z"} {
		if _, kind := addOne(in); kind != arithUnbound {
			t.Errorf("addOne(%q) kind %d, want unbound", in, kind)
		}
	}
}

func TestLiteralBasesAndLimits(t *testing.T) {
	for _, tc := range []struct {
		in    string
		v     int64
		n     int
		valid bool
	}{
		{"0", 0, 1, true}, {"7", 7, 1, true}, {"07", 7, 2, true}, {"00", 0, 2, true}, {"010", 8, 3, true}, {"08", 0, 1, false}, {"0x", 0, 2, true},
		{"0xA", 10, 3, true}, {"0Xff", 255, 4, true}, {"0xfg", 15, 3, true}, {"12", 12, 2, true}, {"1a", 1, 1, true}, {"", 0, 0, false}, {"a", 0, 0, false},
		{"9", 9, 1, true}, {"0x9", 9, 3, true}, {"0x0", 0, 3, true},
	} {
		if v, n, valid := literal(tc.in); v != tc.v || n != tc.n || valid != tc.valid {
			t.Errorf("literal(%q) = %d,%d,%v want %d,%d,%v", tc.in, v, n, valid, tc.v, tc.n, tc.valid)
		}
	}
}

// ${p%.*}: the shortest suffix starting with a dot, wherever the dot is.
func TestTrimExtIsThePosixShortestSuffixRemoval(t *testing.T) {
	for in, want := range map[string]string{
		"a.pdf": "a", "a.b.pdf": "a.b", ".pdf": "", "/d/.pdf": "/d/", "/d.e/f": "/d", "/d/f": "/d/f", "": "", ".": "", "a.": "a", "/x/a.b/": "/x/a",
	} {
		if got := trimExt(in); got != want {
			t.Errorf("trimExt(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTheChainOfRoutes(t *testing.T) {
	for _, tc := range []struct {
		j    *job
		want string
	}{
		{&job{o: options{engine: "marker", premium: true}, hasText: true}, "marker"},
		{&job{hasText: true}, "pymupdf pdftotext"},
		{&job{hasText: true, o: options{premium: true}}, "pymupdf pdftotext"},
		{&job{o: options{premium: true}}, "marker docling ocrmypdf tesseract"},
		{&job{}, "ocrmypdf tesseract"},
	} {
		if got := strings.Join(tc.j.chain(), " "); got != tc.want {
			t.Errorf("%+v: %q, want %q", tc.j.o, got, tc.want)
		}
		for _, name := range tc.j.chain() {
			if tc.j.o.engine == "" && !knownEngines[name] {
				t.Errorf("the chain names %q, which --engine does not know", name)
			}
		}
	}
}

func TestEveryEngineNameHasARoute(t *testing.T) {
	j := &job{}
	for name := range knownEngines {
		if r := j.route(name); r.method == "" || r.run == nil {
			t.Errorf("engine %q has no route", name)
		}
	}
	if len(knownEngines) != 6 {
		t.Errorf("engines: %v", knownEngines)
	}
	if r := j.route("no-such"); r.run != nil {
		t.Error("an unknown engine must have no route")
	}
}

func TestTheReportForEveryMethodAndLayer(t *testing.T) {
	for _, tc := range []struct {
		method, rel, layer string
		hasText, mojibake  bool
	}{
		{"pymupdf", "text-layer", "yes", true, false},
		{"pdftotext", "text-layer", "yes", true, false},
		{"ocrmypdf+pymupdf", "ocr-lossy (verify numbers/quotes)", "no (scanned)", false, false},
		{"marker", "ocr-lossy (verify numbers/quotes)", "mojibake (garbled — re-render)", false, true},
		{"docling", "ocr-lossy (verify numbers/quotes)", "no (scanned)", false, false},
		{"tesseract", "ocr-lossy (verify numbers/quotes)", "no (scanned)", false, false},
	} {
		var out bytes.Buffer
		j := &job{d: Deps{Out: &out}, in: "/d/a b.pdf", out: "/o/x.md", sha: "0123456789abcdef", pages: "7", fonts: 2, chars: 9, hasText: tc.hasText, mojibake: tc.mojibake}
		j.o.rng = "2-3"
		j.report(tc.method)
		want := "extract-pdf: OK\n  method     : " + tc.method + "  [" + tc.rel + "]\n  text_layer : " + tc.layer + "  (fonts=2, sample_chars=9)\n" +
			"  pages      : 2-3/7\n  output     : /o/x.md\n  SOURCES.md : | a b.pdf | PDF | local | 0123456789ab… | method:" + tc.method + " |\n"
		if out.String() != want {
			t.Errorf("%s: %q", tc.method, out.String())
		}
	}
	for _, sha := range []string{"", "abc", "0123456789a", "0123456789ab", "0123456789abc"} {
		var out bytes.Buffer
		j := &job{d: Deps{Out: &out}, in: "/a.pdf", sha: sha}
		j.report("pymupdf")
		if want := " | " + sha[:min(12, len(sha))] + "… |"; !strings.Contains(out.String(), want) {
			t.Errorf("sha %q: %q", sha, out.String())
		}
	}
	var out bytes.Buffer
	j := &job{d: Deps{Out: &out}, in: "/a.pdf", out: "/o.md", sha: "x"}
	j.o.quiet = true
	j.report("pymupdf")
	if out.String() != "/o.md\n" {
		t.Errorf("quiet: %q", out.String())
	}
}

func TestTheDefaultBoundsAreFiveMinutesAndFourHours(t *testing.T) {
	if DefaultProbeTimeout != 300*time.Second || DefaultEngineTimeout != 4*time.Hour || MaxCapture != 512<<20 {
		t.Errorf("%s %s %d", DefaultProbeTimeout, DefaultEngineTimeout, MaxCapture)
	}
}
