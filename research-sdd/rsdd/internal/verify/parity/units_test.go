package parity

// Guards of verify-parity.sh and the tests that pin them in Go (the script's mutation controls mutated its bash text and
// cannot mutate the shim; each guard below was mutated by hand and turned `go test` red):
//
//	G1 per-hex membership guard (the script's `# PARITY-CHECK` line; a missing hex is drift)   TestReportDrift, replay hex/single-drift
//	G2 empty deliverable is a note and exit 0, never a failure                                  TestReportNoTokens, replay hex/empty-deliverable-note
//	G3 token grammar: 3 or 6 digits kept, 4/5/7/8 rejected, a 9+ run cut at 8, #RGB expanded     TestTokens
//	G4 the discriminator of the block directory (decoys inject nothing)                          TestBlockLinesDirectory, replay blocks/decoys-*
//	G5 the helper-library guard (`failed to define block_file_filter`): no library any more      n/a - the discriminator is core/kit's, pinned by its own tests
//	G6 the large-palette lookup is not a pipe (the SIGPIPE race of the script)                   TestLargePaletteNoSpuriousDrift

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestTokens(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, src string
		want      []string
	}{
		{"three digits expand", "#abc", []string{"#aabbcc"}},
		{"three digits upper", "#ABC", []string{"#aabbcc"}},
		{"six digits lower the case", "#AbCdEf", []string{"#abcdef"}},
		{"two digits is not a token", "#ab", nil},
		{"four digits rejected", "#abcd", nil},
		{"five digits rejected", "#abcde", nil},
		{"seven digits rejected", "#abcdef0", nil},
		{"eight digits rejected", "#abcdef01", nil},
		{"nine digits are cut at eight and rejected", "#abcdef012", nil},
		{"a run ends at the first non hex", "#abcg #abcdefg", []string{"#aabbcc", "#abcdef"}},
		{"bare hash", "# #", nil},
		{"double hash", "##fff", []string{"#ffffff"}},
		{"adjacent tokens", "#fff#aaa", []string{"#aaaaaa", "#ffffff"}},
		{"no hash no token", "abcdef 112233", nil},
		{"a newline ends the run", "#ab\ncd", nil},
		{"hash at the very end", "x#", nil},
		{"three digits at the very end", "x#abc", []string{"#aabbcc"}},
		{"six digits at the very end", "#112233", []string{"#112233"}},
		{"nul makes the file binary", "#112233\x00#445566", nil},
		{"nul as the first byte makes the file binary", "\x00#112233", nil},
		{"nul as the last byte makes the file binary", "#112233\x00", nil},
		{"invalid utf-8 elsewhere is harmless", "\xff#112233\xfe", []string{"#112233"}},
	} {
		set := map[string]struct{}{}
		tokens([]byte(c.src), set)
		got := sorted(set)
		if len(got) == 0 {
			got = nil
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: tokens(%q) = %q, want %q", c.name, c.src, got, c.want)
		}
	}
}

func TestReportDrift(t *testing.T) {
	t.Parallel()
	var b bytes.Buffer
	pal := map[string]struct{}{"#112233": {}}
	if rc := report(&b, []string{"#112233", "#aabbcc"}, pal); rc != 1 || !strings.Contains(b.String(), "DRIFT  #aabbcc present") || strings.Contains(b.String(), "DRIFT  #112233") {
		t.Errorf("rc=%d out=%q: want exit 1 naming only #aabbcc", rc, b.String())
	}
	b.Reset()
	if rc := report(&b, []string{"#112233"}, pal); rc != 0 || !strings.Contains(b.String(), "ok     every deliverable hex") || strings.Contains(b.String(), "DRIFT") {
		t.Errorf("rc=%d out=%q: want exit 0 and the ok line", rc, b.String())
	}
}

func TestReportNoTokens(t *testing.T) {
	t.Parallel()
	var b bytes.Buffer
	if rc := report(&b, nil, map[string]struct{}{"#112233": {}}); rc != 0 || b.String() != "   note: deliverable has no extractable hex color tokens — nothing to check.\n" {
		t.Errorf("rc=%d out=%q", rc, b.String())
	}
}

func TestBlockLinesDirectory(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for _, n := range []string{"a-block1.md", "a-bloque22-x_y.md", "blocked-notes.md", "block3.md", "a-block1.txt", "A-Block1.md", "a-block1.template.md"} {
		if err := os.WriteFile(filepath.Join(dir, n), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, "sub", "z-block9.md"), 0o755); err != nil { // a directory named like a block
		t.Fatal(err)
	}
	got := blockLines(dir, true)
	want := []string{filepath.Join(dir, "a-block1.md"), filepath.Join(dir, "a-bloque22-x_y.md")}
	if !reflect.DeepEqual(sortedCopy(got), want) {
		t.Errorf("blockLines = %q, want %q", got, want)
	}
	if got := blockLines("anything", false); !reflect.DeepEqual(got, []string{"anything"}) {
		t.Errorf("a plain file is its own set, got %q", got)
	}
	if got := blockLines(filepath.Join(dir, "missing"), true); got != nil {
		t.Errorf("an unlistable directory has no blocks, got %q", got)
	}
}

func sortedCopy(in []string) []string {
	out := append([]string(nil), in...)
	for i := range out {
		for j := i + 1; j < len(out); j++ {
			if out[j] < out[i] {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

func TestJoinFind(t *testing.T) {
	t.Parallel()
	for _, c := range [][3]string{{"d", "n", "d/n"}, {"d/", "n", "d/n"}, {"d//", "n", "d//n"}, {".", "n", "./n"}, {"/", "n", "/n"}} {
		if got := joinFind(c[0], c[1]); got != c[2] {
			t.Errorf("joinFind(%q,%q) = %q, want %q", c[0], c[1], got, c[2])
		}
	}
}

func TestBaseName(t *testing.T) {
	t.Parallel()
	for _, c := range [][2]string{{"a/b.css", "b.css"}, {"dir/", "dir"}, {"dir//", "dir"}, {"/", "/"}, {".", "."}, {"a/b\n", "b"}, {"x\ny", "x\ny"}, {"a\n/", "a"}} {
		if got := baseName(c[0]); got != c[1] {
			t.Errorf("baseName(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

// G6: the script looked every hex up with `printf | grep -qxF` under pipefail and, at 1000+ entries, flagged present hexes
// as drift about nine runs in ten (a SIGPIPE on the producer). A lookup in a set has no producer to kill.
func TestLargePaletteNoSpuriousDrift(t *testing.T) {
	t.Parallel()
	var pal, del strings.Builder
	for i := 1; i <= 6000; i++ {
		fmt.Fprintf(&pal, "#%06x\n", i)
		if i%7 == 0 {
			fmt.Fprintf(&del, "#%06x ", i)
		}
	}
	box := t.TempDir()
	d, b := filepath.Join(box, "tokens.css"), filepath.Join(box, "block-1.md")
	for p, body := range map[string]string{d: del.String(), b: pal.String()} {
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 20; i++ {
		r := runGo(d, b)
		if r.RC != 0 || strings.Contains(r.Stdout, "DRIFT") || !strings.Contains(r.Stdout, "block palette hexes: 6000 (across 1 block file(s))") {
			t.Fatalf("run %d: rc=%d stdout=%q", i, r.RC, r.Stdout)
		}
	}
}
