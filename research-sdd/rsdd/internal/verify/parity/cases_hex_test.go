package parity

import (
	"fmt"
	"strings"
)

// hexCases: what counts as a hex token, how it is normalised, and the report's order and counts.
func hexCases() []dcase {
	pal := func(hexes ...string) string { return "palette: " + strings.Join(hexes, " ") + "\n" }
	forms := ":root{--a:#abc;--b:#ABC;--c:#AbC;--d:#abcd;--e:#abcde;--f:#abcdef;--g:#ABCDEF;--h:#abcdefa;--i:#abcdef01;" +
		"--j:#abcdef012;--k:#12;--l:#1;--m:#;--n:#zzz;--o:##fff;--p:#fff#aaa;x#bbb;(#eee);'#fff';\"#000\";#ggg;#ab-cd;#abcg;#abcdefg}\n"
	var big strings.Builder
	for i := 1; i <= 1500; i++ {
		fmt.Fprintf(&big, "#%06x\n", i*7)
	}
	var many strings.Builder
	for _, i := range []int{7, 14, 7000, 10500, 99999, 3} {
		fmt.Fprintf(&many, "--v: #%06x;\n", i)
	}
	return []dcase{
		mk("hex/clean", pair(":root { --a: #112233; --b: #445566; }\n", pal("#112233", "#445566", "#778899"))),
		mk("hex/single-drift", pair("--a: #112233; --x: #ff00ab;\n", pal("#112233"))),
		mk("hex/drift-first", pair("#000000 #112233 #445566\n", pal("#112233", "#445566"))),
		mk("hex/drift-middle", pair("#112233 #333333 #445566\n", pal("#112233", "#445566"))),
		mk("hex/drift-last", pair("#112233 #445566 #ffffff\n", pal("#112233", "#445566"))),
		mk("hex/drift-all-sorted", pair("#ddeeff #aabbcc #000001 #fedcba\n", pal("#112233"))),
		mk("hex/shorthand-equals-long", pair("--p: #FFF; --q: #0a0;\n", pal("#ffffff", "#00aa00"))),
		mk("hex/long-equals-shorthand-not", pair("--p: #ffffff;\n", pal("#fff", "#ABC"))),
		mk("hex/case-insensitive", pair("--t: #AABBCC; --u: #aabbcc; --v: #AaBbCc;\n", pal("#aabbcc"))),
		mk("hex/forms-all-drift", pair(forms, "no color here\n")),
		mk("hex/forms-vs-palette", pair(forms, pal("#aabbcc", "#ffffff", "#000000", "#aaabbb", "#abcdef"))),
		mk("hex/eight-digit-rejected", pair("--a: #11223344; --b: #aabbccdd;\n", pal("#112233"))),
		mk("hex/nine-digit-run", pair("--a: #112233445;\n", pal("#112233"))),
		mk("hex/duplicates-counted-once", pair("#112233 #112233 #112233 #112233\n", pal("#112233", "#112233", "#112233"))),
		mk("hex/empty-deliverable-note", pair("/* layout only */ .box { margin: 0 auto; }\n", pal("#112233"))),
		mk("hex/empty-file-deliverable", pair("", pal("#112233"))),
		mk("hex/empty-file-block", pair("--a: #112233;\n", "")),
		mk("hex/both-empty", pair("", "")),
		mk("hex/block-no-hex", pair("--a: #112233;\n", "# a block with no colors\n")),
		mk("hex/crlf", pair("--a: #112233;\r\n--b: #445566;\r\n", "palette #112233\r\n#445566\r\n")),
		mk("hex/no-trailing-newline", pair("--a: #112233 #99aabb", "palette #112233")),
		mk("hex/hash-at-line-end", pair("#\n112233\n#abc\n", pal("#aabbcc"))),
		mk("hex/many-per-line", pair(strings.Repeat("#112233 #445566 ", 200)+"\n", pal("#112233"))),
		mk("hex/long-line", pair(strings.Repeat("x", 120000)+" #112233 #aabbcc\n", pal("#112233"))),
		mk("hex/large-palette-clean", pair("#000007 #00000e #001b58 #00fffe\n", big.String())),
		mk("hex/large-palette-drift", pair(many.String(), big.String())),
		mk("hex/non-ascii-around", pair("é#abc©#def✓#112233ü\n", pal("#aabbcc", "#ddeeff"))),
		mk("hex/same-text-both", pair("#112233 #445566\n", "#112233 #445566\n")),
		mk("hex/binary-nul-deliverable", pair("#112233\x00#aabbcc\n", pal("#112233"))),
		mk("hex/binary-nul-block", pair("#112233 #aabbcc\n", "#112233\x00#aabbcc\n")),
		mk("hex/invalid-utf8-lines", pair("\xff#112233\n#aabbcc\xfe\n#fed\n", pal("#112233", "#aabbcc"))),
		mk("hex/css-realistic", pair(":root {\n  --bg: #0B0F14;\n  --fg: #e6edf3;\n  --accent: #3FB950;\n  --warn: #D29922;\n}\n/* #FFF */\n",
			"| role | value |\n|---|---|\n| bg | `#0b0f14` |\n| fg | `#E6EDF3` |\n| accent | `#3fb950` |\n")),
	}
}
