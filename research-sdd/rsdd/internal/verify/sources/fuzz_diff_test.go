//go:build !nodiff && unix

package sources

import (
	"fmt"
	"math/rand/v2"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// A seeded generator of corpora that mixes everything the cases above name: block files with legends, markers,
// citations and block references; a sources/ tree with documents and web snapshots under odd names; a SOURCES.md
// whose rows are right, wrong, short, long, escaped, elided or digests of nothing. Each corpus is run through the
// legacy script and the Go command; a seed that differs is a defect (the failure prints the seed and the corpus).

type gen struct{ r *rand.Rand }

func (g gen) pick(xs ...string) string { return xs[g.r.IntN(len(xs))] }
func (g gen) chance(p int) bool        { return g.r.IntN(100) < p }

var fuzzNames = []string{"ds.pdf", "My File.pdf", "ñandú.htm", "a.html", "x y/z.pdf", "d\\e.pdf", "dot..pdf", "-dash.pdf", "UP.PDF", "t\tab.pdf"}
var fuzzSnaps = []string{"web-snapshots/a.md", "web-snapshots/b c.md", "web-snapshots/d/e/f.md", "web-snapshots/ñ.md", "web-snapshots/g.md", "web-snapshots/h\\i.md"}

func (g gen) blockLine() string {
	return g.pick("## 1.1 [CERT] local claim", "[CERT-doc] sources/ds.pdf §1", "[CERT-a] asserted", "[CERT-web] web claim", "see ds.pdf and My File.pdf",
		"see sources/web-snapshots/a.md", "see web-snapshots/...f.md", "see web-snapshots/b c.md", "cites sources/ghost.json", "sources/.../x.pdf",
		"sources/ñandú.htm", "web-snapshots/...x.md and web-snapshots/....md", "sources/data.jsonl sources/data.ndjson", "see ñandú.htm", "plain text", "(see web-snapshots/...e/f.md)", "")
}

func (g gen) block(n int) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("# Block %d\n", n))
	if g.chance(60) {
		b.WriteString("> `[CERT-a]` legend; `[CERT-doc]` legend\n\n")
		if g.chance(80) {
			b.WriteString(g.pick("---", "---  ", "--- x") + "\n\n")
		}
		if g.chance(15) {
			b.WriteString("## heading\n---\n")
		}
	}
	for i := g.r.IntN(5); i >= 0; i-- {
		b.WriteString(g.blockLine() + "\n")
	}
	return b.String()
}

func (g gen) shaCell(content string) string {
	h := shaOf(content)
	return g.pick(h, strings.ToUpper(h), h[:16]+"…", h[:12]+"...", h[:7]+"…", h[:8], "deadbeefdeadbeef…", "", "(unhashed)", "`"+h+"`", " "+h+" ", "text", emptySHA256, emptyMD5[:10]+"…", emptySHA1, h+"a")
}

func (g gen) blocksCell() string {
	return g.pick("B1", "B2", "B1, B2", "[Block 3]", "Bloque 1", "B9", "—", "", "B1 (see B7)", "B01", "B 2", "b3", "AB1", "TBD", "B2 \\| B1")
}

func (g gen) fileCell(snapContent map[string]string) string {
	var f string
	if len(snapContent) > 0 && g.chance(50) {
		keys := make([]string, 0, len(snapContent))
		for k := range snapContent {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		f = keys[g.r.IntN(len(keys))]
	} else {
		f = g.pick(fuzzNames...)
	}
	f = g.pick(f, f, f, "`"+f+"`", " "+f+" ", "sources/"+f, "(not committed) "+f, f+" (old)", "\t"+f+"\t")
	return f
}

func (g gen) registry(snaps map[string]string) string {
	var b strings.Builder
	if g.chance(85) {
		b.WriteString(g.pick("# External sources preserved\n\n", "", "Notes\n\n"))
		b.WriteString(g.pick("| File | Type | Origin (URL) | Date (UTC) | sha256 | Citing blocks |\n|---|---|---|---|---|---|\n",
			"| File | Type | Origin | Date | sha256 |\n|---|---|---|---|---|\n", "| File | Type | Origin | Date | sha256 | Blocks | X |\n|---|---|---|---|---|---|---|\n",
			"| file | a | b | c | SHA256 | blocks |\n|:--|:-:|--:|---|---|---|\n"))
	}
	for i := g.r.IntN(7); i >= 0; i-- {
		var content string
		f := g.fileCell(snaps)
		content = snaps[strings.TrimSpace(strings.TrimPrefix(strings.Trim(f, "`\t "), "sources/"))]
		switch g.r.IntN(12) {
		case 0:
			b.WriteString(g.pick("| short | row |", "| a | b | c | d | e | f | g | h | i |", "text line", "", "## more", "| x | y\\|z | u | d | h | B1 |") + "\n")
		case 1:
			b.WriteString("| " + f + " | doc | http://x | 2026-01-01 | " + g.shaCell(content) + " | " + g.blocksCell() + "\n")
		default:
			b.WriteString("| " + f + " | doc | http://x | 2026-01-01 | " + g.shaCell(content) + " | " + g.blocksCell() + " |\n")
		}
	}
	s := b.String()
	if g.chance(15) {
		s = strings.TrimSuffix(s, "\n")
	}
	if g.chance(5) {
		s = strings.ReplaceAll(s, "\n", "\r\n")
	}
	return s
}

func (g gen) fixture() fixture {
	f := fixture{files: m{}}
	dir := g.pick("", "", "", "corpus/", "notes/")
	for n := 1 + g.r.IntN(3); n > 0; n-- {
		name := g.pick("x-block%d.md", "y-block%d.md", "z-bloque%d.md", "block%d.md", "x-block%d.template.md", "other%d.md")
		f.files[dir+fmt.Sprintf(name, g.r.IntN(4)+1)] = g.block(n)
	}
	base := dir + "sources/"
	snaps := map[string]string{}
	for _, n := range fuzzNames {
		if g.chance(35) {
			f.files[base+n] = g.pick("", "doc")
		}
	}
	for _, n := range fuzzSnaps {
		if g.chance(40) {
			c := g.pick("page", "other", "")
			f.files[base+n] = c
			snaps[n] = c
		}
	}
	if g.chance(85) {
		f.files[base+"SOURCES.md"] = g.registry(snaps)
	}
	if g.chance(10) {
		f.files[base+"data.jsonl"] = "{}"
	}
	return f
}

func TestDifferentialRandomCorpora(t *testing.T) {
	t.Parallel()
	seeds := uint64(400)
	if n, err := strconv.Atoi(os.Getenv("RSDD_FUZZ_SEEDS")); err == nil && n > 0 { // a longer hunt on demand
		seeds = uint64(n)
	}
	for seed := uint64(1); seed <= seeds; seed++ {
		t.Run(fmt.Sprintf("seed-%d", seed), func(t *testing.T) {
			t.Parallel()
			g := gen{rand.New(rand.NewPCG(seed, 2718))}
			fx := g.fixture()
			dir := fx.build(t)
			assertSame(t, fmt.Sprintf("seed %d files %v", seed, keysOf(fx.files)), dir)
		})
	}
}
