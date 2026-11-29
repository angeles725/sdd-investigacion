package cdphysical

import "strings"

// edgeCases are the list edges (first, middle, last, single), the argument and path shapes, the file contents and the
// allow-marker forms.
func edgeCases() []runCase {
	cs := listEdgeCases()
	cs = append(cs, argCases()...)
	cs = append(cs, contentCases()...)
	return append(cs, markerCases()...)
}

func listEdgeCases() []runCase {
	return []runCase{
		one("HIT on the first line of the file", map[string]string{"box/a.sh": lines(bad, pad, pad, pad, pad)}),
		one("HIT on a middle line of the file", map[string]string{"box/a.sh": lines(pad, pad, bad, pad, pad)}),
		one("HIT on the last line of the file", map[string]string{"box/a.sh": lines(pad, pad, pad, pad, bad)}),
		one("HIT on the only line of the file", map[string]string{"box/a.sh": lines(bad)}),
		one("the last line without a newline is not read", map[string]string{"box/a.sh": lines(pad, bad) + bad}),
		one("a one-line file without a newline is not read", map[string]string{"box/a.sh": bad}),
		one("an empty file", map[string]string{"box/a.sh": ""}),
		one("a file of newlines only", map[string]string{"box/a.sh": "\n\n\n"}),
		one("HIT in the first file only", map[string]string{"box/a.sh": lines(bad), "box/b.sh": lines(good), "box/c.sh": lines(pad)}),
		one("HIT in a middle file only", map[string]string{"box/a.sh": lines(good), "box/b.sh": lines(bad), "box/c.sh": lines(pad)}),
		one("HIT in the last file only", map[string]string{"box/a.sh": lines(good), "box/b.sh": lines(pad), "box/c.sh": lines(bad)}),
		one("a single file with a single compliant climb", map[string]string{"box/a.sh": lines(good)}),
		one("files are reported in path order", map[string]string{"box/z.sh": lines(bad), "box/a.sh": lines(bad), "box/m/b.sh": lines(bad), "box/B.sh": lines(bad), "box/m.sh": lines(bad)}),
		one("taint does not leak across files", map[string]string{
			"box/a.sh": lines(`SELF_DIR="$(cd "$(dirname "$0")" && pwd)"`),
			"box/b.sh": lines(`KIT="$(cd "$SELF_DIR/.." && pwd)"`),
		}),
		one("a climb before the taint is defined is not flagged", map[string]string{"box/a.sh": lines(`KIT="$(cd "$SELF_DIR/.." && pwd)"`, `SELF_DIR="$(cd "$(dirname "$0")" && pwd)"`, `K2="$(cd "$SELF_DIR/.." && pwd)"`)}),
		one("a statement first, middle and last on its line", map[string]string{"box/a.sh": lines(
			bad+"; echo x", "A=1; "+bad+"; B=2", "A=1; B=2; "+bad)}),
		one("an unclassifiable line together with a HIT", map[string]string{"box/a.sh": lines(`echo it's cd pwd`, bad)}),
		one("several HITs and several allowed", map[string]string{"box/a.sh": lines(bad, bad+"  # LINT-CD-PHYSICAL-OK: one", bad, "# LINT-CD-PHYSICAL-OK: two", bad)}),
	}
}

func argCases() []runCase {
	box := map[string]string{"box/a.sh": lines(bad), "other/b.sh": lines(bad)}
	return []runCase{
		{name: "no .sh files below a nested directory", files: map[string]string{"box/a/b/c/d.txt": ""}, args: []string{"{D}/box"}},
		{name: "two directories", files: box, args: []string{"{D}/box", "{D}/other"}},
		{name: "two directories in reverse order", files: box, args: []string{"{D}/other", "{D}/box"}},
		{name: "the same directory twice", files: box, args: []string{"{D}/box", "{D}/box"}},
		{name: "a directory and one below it", files: map[string]string{"box/a.sh": lines(bad), "box/s/b.sh": lines(bad)}, args: []string{"{D}/box", "{D}/box/s"}},
		{name: "an absent directory first, a present one after", files: box, args: []string{"{D}/nope", "{D}/box"}},
		{name: "a present directory first, an absent one after", files: box, args: []string{"{D}/box", "{D}/nope"}},
		{name: "every directory absent", args: []string{"{D}/n1", "{D}/n2"}},
		{name: "an empty argument", files: box, args: []string{""}},
		{name: "an empty argument and a directory", files: box, args: []string{"", "{D}/box"}},
		{name: "--help is a directory name", files: box, args: []string{"--help"}},
		{name: "-- is a directory name", files: box, args: []string{"--"}},
		{name: "--toolbelt alone is a directory name", files: box, args: []string{"--toolbelt"}},
		{name: "--toolbelt after the first argument is a directory name", files: box, args: []string{"{D}/box", "--toolbelt", "{D}/other"}},
		{name: "trailing slash", files: box, args: []string{"{D}/box/"}},
		{name: "two trailing slashes", files: box, args: []string{"{D}/box//"}},
		{name: "relative directory", files: box, args: []string{"box"}},
		{name: "dot", files: box, args: []string{"."}},
		{name: "dot slash", files: box, args: []string{"./"}},
		{name: "dot dot below the corpus", files: box, args: []string{"box/.."}},
		{name: "directory names with spaces and unicode", files: map[string]string{"my dir/a b.sh": lines(bad), "dïr-ñ/é.sh": lines(bad)}, args: []string{"{D}/my dir", "{D}/dïr-ñ"}},
		{name: "only names ending in .sh are scanned", files: map[string]string{"box/.sh": lines(bad), "box/x.SH": lines(bad), "box/x.sh.bak": lines(bad), "box/x.shx": lines(bad), "box/sh": lines(bad), "box/y.sh": lines(bad)}, args: []string{"{D}/box"}},
		{name: "a symlinked directory argument is not entered", files: box, links: map[string]string{"lnk": "{D}/box"}, args: []string{"{D}/lnk"}},
		{name: "a symlinked directory argument with a trailing slash is entered", files: box, links: map[string]string{"lnk": "{D}/box"}, args: []string{"{D}/lnk/"}},
		{name: "symlinks below the directory are not followed", files: map[string]string{"box/a.sh": lines(pad), "real/x.sh": lines(bad)}, links: map[string]string{"box/f.sh": "{D}/real/x.sh", "box/d": "{D}/real", "box/dangling.sh": "{D}/nope"}, args: []string{"{D}/box"}},
		{name: "a directory named like a script", files: map[string]string{"box/d.sh/x.sh": lines(bad)}, args: []string{"{D}/box"}},
		{name: "a directory below four levels", files: map[string]string{"box/a/b/c/d/e/f.sh": lines(bad)}, args: []string{"{D}/box"}},
	}
}

func contentCases() []runCase {
	return []runCase{
		one("CRLF line endings", map[string]string{"box/a.sh": strings.ReplaceAll(lines(bad, good, bad+"  # LINT-CD-PHYSICAL-OK: crlf"), "\n", "\r\n")}),
		one("a NUL byte inside a line", map[string]string{"box/a.sh": "KIT=\"$(cd \"$(dirname \"$0\")/..\x00\" && pwd)\"\n" + lines(bad)}),
		one("a NUL byte in the unterminated last line", map[string]string{"box/a.sh": lines(pad) + "x\x00"}),
		one("a very long line", map[string]string{"box/a.sh": lines(strings.Repeat("x=1; ", 400) + bad)}),
		one("invalid UTF-8 outside the marker", map[string]string{"box/a.sh": "echo \xff\xfe \"$(cd pwd)\"\n" + lines(bad)}),
		one("a line with cd but no pwd, and pwd but no cd", map[string]string{"box/a.sh": lines(`KIT="$(cd "$(dirname "$0")/..")"`, `KIT="$(dirname "$0")/..; pwd"`)}),
		one("a leading blank and a tab before the assignment", map[string]string{"box/a.sh": lines("   \t"+bad, "\t"+good)}),
		one("a comment line that mentions the pattern", map[string]string{"box/a.sh": lines("# "+bad, "  # "+bad, "echo x # "+bad)}),
		one("the pattern inside single quotes", map[string]string{"box/a.sh": lines(`echo '` + bad + `'`)}),
		one("export, readonly and declare forms", map[string]string{"box/a.sh": lines(`export `+bad, `readonly `+bad, `declare `+bad, `declare -x -r `+bad, `typeset `+bad, `local`+bad)}),
		one("function heads", map[string]string{"box/a.sh": lines(`f () { `+bad+"; }", `f ( ) {`+bad+"; }", `function f { `+bad+" }", `f(){local K="$(cd "$(dirname "$0")/.." && pwd)"; }`)}),
		one("references to a tainted variable in its forms", map[string]string{"box/a.sh": lines(
			`S="$(cd "$(dirname "$0")" && pwd)"`, `A="$(cd ${S}/.. && pwd)"`, `B="$(cd "$S"/.. && pwd)"`, `C="$(cd "${S}x/.." && pwd)"`, `D="$(cd "$SX/.." && pwd)"`, `E="$(cd "$S_/.." && pwd)"`)}),
		one("a tainted name that is a prefix of another", map[string]string{"box/a.sh": lines(
			`K="$(cd "$(dirname "$0")" && pwd)"`, `KIT_INSTALL="$(cd "$KX/../x" && pwd)"`, `KI="$(cd "$KIT_INSTALL/.." && pwd)"`)}),
		one("BASH_SOURCE and the shared idiom", map[string]string{"box/a.sh": lines(
			`D="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"`, `X="$(cd "$_rsdd_s/.." && pwd)"`)}),
		one("cd options before and after -P", map[string]string{"box/a.sh": lines(
			`A="$(cd -L -P "$(dirname "$0")/.." && pwd)"`, `B="$(cd -P -- "$(dirname "$0")/.." && pwd)"`, `C="$(cd -PL "$(dirname "$0")/.." && pwd)"`, `D="$(cd -P"$(dirname "$0")/.." && pwd)"`, `E="$(cd -P)"; F="$(cd .. -P && pwd $0)"`)}),
		one("pipes, ors and ands between climbs", map[string]string{"box/a.sh": lines(
			`A="$(cd "$(dirname "$0")" && cd -P .. && pwd)"`, `B="$(cd -P "$(dirname "$0")" && cd .. && pwd)"`, `C="$(cd -P "$(dirname "$0")" ; cd .. ; pwd)"`, `D="$(cd -P "$(dirname "$0")" | cd .. | pwd)"`)}),
		one("double-quoted and parenthesised groups", map[string]string{"box/a.sh": lines(
			`A="$( (cd "$(dirname "$0")/.." && pwd) )"`, `B=$( ( cd -P "$(dirname "$0")/.." ; pwd ) )`, `C="$(cd "$(dirname "$0")/.." && pwd)" # "`)}),
		one("braces and expansions", map[string]string{"box/a.sh": lines(
			`A="$(cd "${x:-$(dirname "$0")}/.." && pwd)"`, `B="$(cd "$(dirname "$0")/${y//a/b}/.." && pwd)"`, `C="$(cd "$(dirname "$0")/${y}}/.." && pwd)"`)}),
		one("backslash at the end and before a quote", map[string]string{"box/a.sh": lines(`A="$(cd "$(dirname "$0")/.." && pwd)" \`, `B="$(cd "$(dirname "$0")/..\" && pwd)"`, `C=x\`, `cd pwd \`)}),
		one("a hash inside words is not a comment", map[string]string{"box/a.sh": lines(`A="$(cd "$(dirname "$0")/.." && pwd)"; B=a#b; `+bad, `A=1;# c`+bad, `A=1; # c; `+bad)}),
	}
}

func markerCases() []runCase {
	m := func(name string, l ...string) runCase { return one(name, map[string]string{"box/a.sh": lines(l...)}) }
	return []runCase{
		m("marker with extra spaces", bad+"  #   LINT-CD-PHYSICAL-OK:    spaced reason  "),
		m("marker without a space after the hash", bad+" #LINT-CD-PHYSICAL-OK:tight"),
		m("marker with a tab reason", bad+" # LINT-CD-PHYSICAL-OK:\t"),
		m("marker with only spaces after the colon", bad+" # LINT-CD-PHYSICAL-OK:    "),
		m("marker with a space before the colon", bad+" # LINT-CD-PHYSICAL-OK : no"),
		m("lower-case marker", bad+" # lint-cd-physical-ok: no"),
		m("two markers on the line: the leftmost is read", bad+" # LINT-CD-PHYSICAL-OK: a # LINT-CD-PHYSICAL-OK: b"),
		m("marker text without a hash", bad+" LINT-CD-PHYSICAL-OK: no"),
		m("marker on the same and the previous line: the line wins", "# LINT-CD-PHYSICAL-OK: previous", bad+" # LINT-CD-PHYSICAL-OK: same"),
		m("same-line marker is empty, previous line holds one", "# LINT-CD-PHYSICAL-OK: previous", bad+" # LINT-CD-PHYSICAL-OK:"),
		m("marker two lines before is too far", "# LINT-CD-PHYSICAL-OK: far", pad, bad),
		m("marker on the line after is not read", bad, "# LINT-CD-PHYSICAL-OK: after"),
		m("a flagged first line has no previous line", bad+" # LINT-CD-PHYSICAL-OK: first"),
		m("marker on a flagged previous line covers the next", bad+" # LINT-CD-PHYSICAL-OK: one", bad),
		m("marker with unicode and a colon in the reason", bad+" # LINT-CD-PHYSICAL-OK: ñandú: ok — fine"),
		m("marker with a carriage return as the reason", bad+" # LINT-CD-PHYSICAL-OK:\r"),
		m("a marker comment in the middle of the line text", `A=1 # LINT-CD-PHYSICAL-OK: not the assignment's; `+bad),
	}
}
