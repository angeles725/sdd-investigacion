package cdphysical

import (
	"fmt"
	"math/rand"
	"strings"
)

// genSeeds are the seeds of the generated corpora; each is a fixed, independent stream, so a failure reproduces.
var genSeeds = []int64{2270, 1921, 1033}

const (
	genPerSeed  = 25
	genFiles    = 3
	genLines    = 40
	genSoupFrac = 3 // one line in genSoupFrac is a soup of shell tokens, the rest are mutated derivations
)

var genVars = []string{"K", "KIT", "KX", "HERE", "SELF_DIR", "_RSDD_SELF", "exported_dir", "KIT_INSTALL"}

var genPrefixes = []string{"", "", "local ", "export ", "declare -r ", "declare -rx ", "readonly ", "f(){ local ", "g() { ", "  ", "\t"}

var genRoots = []string{
	`"$(dirname "$0")`, `"$(dirname -- "$0")`, `"$(dirname "${0}")`, `"$(dirname "${BASH_SOURCE[0]}")`, `"$_rsdd_s`, `"$(dirname $0)`, `"$X`,
}

var genTail = []string{`/.."`, `"`, `/../.."`, `/x"`, `/.."; echo hi`, ` # LINT-CD-PHYSICAL-OK: why`, ` # old; `, `/.." || cd ..`, `/.."; cd ..`}

var genSoup = []string{
	"cd ", "cd -P ", "cd\t", "cd-P ", `cd"`, "pwd", " pwd -P", " && ", "; ", " || ", " | ", `"$(`, "$(", ")", "(", ")", "`", `"`, "'", `\`, "#", " # ",
	"${", "}", "${x//;/ }", `dirname "$0"`, "..", "/", "$KIT", "${KIT}", "$K", "BASH_SOURCE", "KIT=", "K=", "local ", " ", "é", "-P", "$(case a in a) ", " ;; esac)", "{", "$'a\\'b'",
}

func genLine(r *rand.Rand) string {
	if r.Intn(genSoupFrac) == 0 {
		var b strings.Builder
		for n := 3 + r.Intn(12); n > 0; n-- {
			b.WriteString(genSoup[r.Intn(len(genSoup))])
		}
		if r.Intn(3) != 0 {
			b.WriteString(" cd pwd")
		}
		return b.String()
	}
	pre := genPrefixes[r.Intn(len(genPrefixes))]
	v := genVars[r.Intn(len(genVars))]
	cd := []string{"cd ", "cd -P ", "cd -- ", "cd -P -- ", "cd\t"}[r.Intn(5)]
	root := genRoots[r.Intn(len(genRoots))]
	if r.Intn(3) == 0 {
		root = `"$` + genVars[r.Intn(len(genVars))]
	}
	pwd := []string{"pwd", "pwd -P"}[r.Intn(2)]
	line := fmt.Sprintf(`%s%s="$(%s%s%s && %s)"%s`, pre, v, cd, root, genTail[r.Intn(len(genTail))], pwd, []string{"", "; echo x", "  # note", " ;;"}[r.Intn(4)])
	if r.Intn(4) == 0 { // drop or double one character: the unbalanced shapes
		i := r.Intn(len(line))
		if r.Intn(2) == 0 {
			line = line[:i] + line[i+1:]
		} else {
			line = line[:i] + string(line[i:i+1]) + line[i:]
		}
	}
	return line
}

// generatedCases are seeded random scripts: mutated derivations and token soup, in several files per corpus.
func generatedCases() []runCase {
	var out []runCase
	for _, seed := range genSeeds {
		r := rand.New(rand.NewSource(seed))
		for i := 0; i < genPerSeed; i++ {
			files := map[string]string{}
			for f := 0; f < genFiles; f++ {
				ls := make([]string, 1+r.Intn(genLines))
				for j := range ls {
					ls[j] = genLine(r)
				}
				body := strings.Join(ls, "\n")
				if r.Intn(5) != 0 {
					body += "\n"
				}
				files[fmt.Sprintf("box/g%d.sh", f)] = body
			}
			out = append(out, runCase{name: fmt.Sprintf("generated-%d-%d", seed, i), files: files, args: []string{"{D}/box"}})
		}
	}
	return out
}
