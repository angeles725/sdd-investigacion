package census

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
)

// Seeded random worlds: state files assembled from the fragments of the grammar, and trees of random names and
// sizes. They run only in the live differential (the golden replay of the named cases is what gremlins sees): a
// failure names the seed, and the case regenerates byte for byte from it.

const (
	defaultRandomStates = 80
	defaultRandomTrees  = 40
	defaultRandomChars  = 80
)

// CENSUS_RANDOM_STATES and CENSUS_RANDOM_TREES widen the live sweep (a stress run); the committed numbers keep the
// default run short.
func sweepSize(env string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(env)); err == nil && v > 0 {
		return v
	}
	return def
}

var stateFragments = []string{
	"## Gap-backlog", "## Gap-backlog", "## Dismissed file types", "## Dismissed file types", "# Appendix", "## Notes", "### Sub",
	"  ## Notes", "    ## Code", "#", "##", " # x", "Title", "Notes", "---", "===", "-----", "", "", "", "```", "~~~", "<!-- note", "-->",
	"<!-- one-line .ccc -->", "text <!-- mid .bbb --> tail .aaa", "`.aaa`", "`aaa`", "`bbb, .ccc`", "`dir/ccc`", "`.aaa/.bbb`", "`c, js`",
	"`ccc -d`", "`aaa\\`", "`x.bbb`", "unpaired ` tick .ccc", "`<!--` literal", "`a` `b` `.ccc`", "- aaa, bbb — x", "- .ccc — y", "- ccc", "- aaa/bbb: x",
	"- **bbb** — y", "- vendor/ccc — z", "- none — census inherited", "- none -- census inherited from x", "- .zzz — dismissed: irrelevant",
	"- parser ccc — x", "- js, c — x", "- .tar.gz — x", "- (no ext) — x", "* ccc/zzz - w", "  - aaa & bbb", ".aaa .bbb", ".aaa. and .bbb,", "x.ccc notes.aaa",
	"| high | G1 .ccc | x |", "| high | G2 read .aaa and .bbb | y |", "| row |", "1. item", "12) item", "> quote", "+ plus item", "text .aaa.map", "a/.bbb b-.ccc",
	".aaa .bbb .ccc .zzz .c .js .gz .tar .txt", "- .aaa, .bbb, .ccc — all", "(no ext) files", "aaa bbb ccc", ".AAA .Bbb", "é.aaa .cccé", "\t## Tabbed", "##\tTab", "## ", "text  .aaa  .bbb  .ccc",
}

var randomTargets = []map[string]string{
	targetXT(), targetXT(), targetShort(), targetComp(), targetNoExt(),
	merge(n("a", "txt", 5), n("b", "gz", 5), n("c", "tar", 6), one1("LICENSE"), one1("Makefile")),
	n("a", "txt", 2),
}

func one1(p string) map[string]string { return map[string]string{"corpus/" + p: "x\n"} }

func randomStateCase(i int) ccase {
	r := rand.New(rand.NewSource(int64(1000 + i)))
	var lines []string
	for k, total := 0, 6+r.Intn(24); k < total; k++ {
		lines = append(lines, stateFragments[r.Intn(len(stateFragments))])
	}
	state := strings.Join(lines, "\n")
	if r.Intn(4) != 0 {
		state += "\n"
	}
	if r.Intn(3) == 0 { // a guaranteed pair of sections so the verdict branches are reached
		state = "## Gap-backlog\n" + state + "\n## Dismissed file types\n- .zzz — x\n"
	}
	c := st(fmt.Sprintf("rnd-state-%03d", i), randomTargets[r.Intn(len(randomTargets))], state)
	c.live = true
	return c
}

// charAtoms build lines character by character: the delimiters of the claim grammar, the three type names and the
// markup that opens or ends a heading, a comment, a fence or a span.
var charAtoms = []string{"`", "`", ".", ".", "-", "--", "*", "~", ",", "/", "&", ":", "\\", " ", " ", "  ", "\t", "—", "aaa", "bbb", "ccc", "zzz", "c", "js",
	"gz", "tar", "<!--", "-->", "#", "##", "###", "|", "1", "2.", "(no ext)", "none", "census inherited", "é", "_", ">", "+", "=", "---", "```", "~~~"}

func randomCharState(i int) ccase {
	r := rand.New(rand.NewSource(int64(90000 + i)))
	var sb strings.Builder
	sb.WriteString("## Gap-backlog\n")
	for l, lines := 0, 3+r.Intn(12); l < lines; l++ {
		if r.Intn(8) == 0 {
			sb.WriteString([]string{"## Dismissed file types", "## Notes", "# Top", "", "```"}[r.Intn(5)])
		}
		for a, atoms := 0, 1+r.Intn(9); a < atoms; a++ {
			sb.WriteString(charAtoms[r.Intn(len(charAtoms))])
		}
		sb.WriteString("\n")
	}
	c := st(fmt.Sprintf("rnd-chars-%03d", i), randomTargets[r.Intn(len(randomTargets))], sb.String())
	c.live = true
	return c
}

var nameAtoms = []string{"a", "B", "doc", "x y", "é", "Ñ", "中", "tar", "gz", "TXT", "md", ".", "..", "-", "_", " ", "1", "log", "iso", "\n", "\t", "*"}

func randomTreeCase(i int) ccase {
	r := rand.New(rand.NewSource(int64(5000 + i)))
	c := ccase{name: fmt.Sprintf("rnd-tree-%03d", i), live: true, files: map[string]string{}, sparse: map[string]int64{}}
	for k, total := 0, 1+r.Intn(40); k < total; k++ {
		var name strings.Builder
		for a := 0; a < 1+r.Intn(4); a++ {
			name.WriteString(nameAtoms[r.Intn(len(nameAtoms))])
		}
		s := name.String()
		if strings.HasSuffix(s, "/") || s == "." || s == ".." || s == "" {
			s += "f"
		}
		dir := []string{"", "d/", "d/e/", ".git/", "q w/"}[r.Intn(5)]
		p := "corpus/" + dir + s
		if r.Intn(3) == 0 {
			c.sparse[p] = int64(r.Intn(3 << 20))
		} else {
			c.files[p] = "x\n"
		}
	}
	flags := [][]string{nil, {"--threshold-count", "2"}, {"--threshold-count", "1", "--threshold-mb", "0"}, {"--threshold-mb", "2"}}[r.Intn(4)]
	c.args = append([]string{"@C@"}, flags...)
	return c
}

func randomCases() []ccase {
	var cs []ccase
	for i := 0; i < sweepSize("CENSUS_RANDOM_STATES", defaultRandomStates); i++ {
		cs = append(cs, randomStateCase(i))
	}
	for i := 0; i < sweepSize("CENSUS_RANDOM_CHARS", defaultRandomChars); i++ {
		cs = append(cs, randomCharState(i))
	}
	for i := 0; i < sweepSize("CENSUS_RANDOM_TREES", defaultRandomTrees); i++ {
		cs = append(cs, randomTreeCase(i))
	}
	return cs
}

func allCases() []ccase {
	cs := append(argCases(), treeCases()...)
	cs = append(cs, stateCases()...)
	cs = append(cs, headingCases()...)
	return cs
}
