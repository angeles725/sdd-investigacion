package census

import "fmt"

// The argument contract of the script: sequential parsing (the first problem ends the run), the two thresholds and
// their parsers (bash arithmetic for MB, awk numbers for the count), --state, and the three usage errors.

// n lays count files named <prefix><i>.<ext> under the corpus.
func n(prefix, ext string, count int) map[string]string {
	m := map[string]string{}
	for i := 1; i <= count; i++ {
		m[fmt.Sprintf("corpus/%s%d.%s", prefix, i, ext)] = "x\n"
	}
	return m
}

func merge(ms ...map[string]string) map[string]string {
	out := map[string]string{}
	for _, m := range ms {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}

func argCases() []ccase {
	pdf5 := n("doc", "pdf", 5)
	mix := merge(n("a", "txt", 3), n("b", "md", 2), n("c", "iso", 1))
	return []ccase{
		{name: "args-none", args: []string{}},
		{name: "args-nonexistent", args: []string{"@T@/nope"}},
		{name: "args-target-is-file", files: map[string]string{"f.txt": "x"}, args: []string{"@T@/f.txt"}},
		{name: "args-empty-target", args: []string{""}},
		{name: "args-empty-then-real", args: []string{"", "@C@"}, files: pdf5},
		{name: "args-unknown-flag", files: pdf5, args: []string{"@C@", "--bogus"}},
		{name: "args-unknown-flag-first", args: []string{"--bogus", "@C@"}},
		{name: "args-single-dash", args: []string{"-", "@C@"}},
		{name: "args-double-dash", args: []string{"--", "@C@"}},
		{name: "args-extra-arg", files: pdf5, args: []string{"@C@", "@T@"}},
		{name: "args-help-short", args: []string{"-h"}},
		{name: "args-help-long", args: []string{"--help"}},
		{name: "args-help-after-target", files: pdf5, args: []string{"@C@", "--help"}},
		{name: "args-help-after-missing-target", args: []string{"@T@/nope", "-h"}},
		{name: "args-help-after-bad-flag", args: []string{"--bogus", "-h"}},
		{name: "args-help-after-extra", args: []string{"@C@", "@T@", "-h"}},
		{name: "args-help-before-bad-flag", args: []string{"-h", "--bogus"}},
		{name: "args-flags-first", files: pdf5, args: []string{"--threshold-count", "3", "--threshold-mb", "2", "@C@"}},
		{name: "args-flags-between", files: pdf5, args: []string{"--threshold-count", "3", "@C@", "--threshold-mb", "2"}},
		{name: "args-flag-repeated-last-wins", files: mix, args: []string{"@C@", "--threshold-count", "9", "--threshold-count", "2"}},
		{name: "args-count-3", files: mix, args: []string{"@C@", "--threshold-count", "3"}},
		{name: "args-count-4", files: mix, args: []string{"@C@", "--threshold-count", "4"}},
		{name: "args-count-0-stars-all", files: mix, args: []string{"@C@", "--threshold-count", "0"}},
		{name: "args-count-negative", files: mix, args: []string{"@C@", "--threshold-count", "-1"}},
		{name: "args-count-fraction", files: mix, args: []string{"@C@", "--threshold-count", "2.5"}},
		{name: "args-count-exponent", files: mix, args: []string{"@C@", "--threshold-count", "1e1"}},
		{name: "args-count-plus-sign", files: mix, args: []string{"@C@", "--threshold-count", "+3"}},
		{name: "args-count-leading-blank", files: mix, args: []string{"@C@", "--threshold-count", " 3"}},
		{name: "args-count-trailing-junk", files: mix, args: []string{"@C@", "--threshold-count", "3x"}},
		{name: "args-count-word", files: mix, args: []string{"@C@", "--threshold-count", "abc"}},
		{name: "args-count-hex-is-zero", files: mix, args: []string{"@C@", "--threshold-count", "0x10"}},
		{name: "args-count-plus-inf", files: mix, args: []string{"@C@", "--threshold-count", "+inf"}},
		{name: "args-count-inf-bare", files: mix, args: []string{"@C@", "--threshold-count", "inf"}},
		{name: "args-count-minus-nan", files: mix, args: []string{"@C@", "--threshold-count", "-nan"}},
		{name: "args-count-blank-plus-inf", files: mix, args: []string{"@C@", "--threshold-count", " +inf"}},
		{name: "args-count-plus-inf-trailing-blank", files: mix, args: []string{"@C@", "--threshold-count", "+INF "}},
		{name: "args-count-dot-only", files: mix, args: []string{"@C@", "--threshold-count", "."}},
		{name: "args-count-empty-is-default", files: pdf5, args: []string{"@C@", "--threshold-count", ""}},
		{name: "args-count-looks-like-flag", files: mix, args: []string{"@C@", "--threshold-count", "--threshold-mb"}},
		{name: "args-mb-2", files: map[string]string{}, sparse: map[string]int64{"corpus/big.bin": 2 << 20}, args: []string{"@C@", "--threshold-mb", "2"}},
		{name: "args-mb-3-above-file", sparse: map[string]int64{"corpus/big.bin": 2 << 20}, args: []string{"@C@", "--threshold-mb", "3"}},
		{name: "args-mb-0-stars-all", files: mix, args: []string{"@C@", "--threshold-mb", "0"}},
		{name: "args-mb-negative-stars-all", files: mix, args: []string{"@C@", "--threshold-mb", "-1"}},
		{name: "args-mb-hex", sparse: map[string]int64{"corpus/big.bin": 16 << 20}, args: []string{"@C@", "--threshold-mb", "0x10"}},
		{name: "args-mb-octal", sparse: map[string]int64{"corpus/big.bin": 8 << 20}, args: []string{"@C@", "--threshold-mb", "010"}},
		{name: "args-mb-base-hash", sparse: map[string]int64{"corpus/big.bin": 3 << 20}, args: []string{"@C@", "--threshold-mb", "2#11"}},
		{name: "args-mb-blanks", sparse: map[string]int64{"corpus/big.bin": 2 << 20}, args: []string{"@C@", "--threshold-mb", " 2 "}},
		{name: "args-mb-plus-sign", sparse: map[string]int64{"corpus/big.bin": 2 << 20}, args: []string{"@C@", "--threshold-mb", "+2"}},
		{name: "args-mb-empty-is-default", sparse: map[string]int64{"corpus/big.bin": 1 << 20}, args: []string{"@C@", "--threshold-mb", ""}},
		{name: "args-mb-wraps-negative", files: mix, args: []string{"@C@", "--threshold-mb", "9999999999999"}},
		{name: "args-mb-huge-literal", files: mix, args: []string{"@C@", "--threshold-mb", "99999999999999999999"}},
		{name: "args-mb-max-no-wrap", files: mix, args: []string{"@C@", "--threshold-mb", "8796093022207"}},
		{name: "args-state-empty-is-usage", files: pdf5, args: []string{"@C@", "--state", ""}},
		{name: "args-state-missing-value", files: pdf5, args: []string{"@C@", "--state"}},
		{name: "args-state-absent", files: pdf5, args: []string{"@C@", "--state", "@T@/no-such.md"}},
		{name: "args-state-is-dir", files: pdf5, args: []string{"@C@", "--state", "@C@"}},
		{name: "args-state-is-dash", files: pdf5, args: []string{"@C@", "--state", "-"}},
		{name: "args-state-before-target", files: merge(pdf5, map[string]string{"st.md": stateOK}), args: []string{"--state", "@T@/st.md", "@C@"}},
		{name: "args-cwd-relative-target", files: pdf5, cwd: ".", args: []string{"corpus"}},
		{name: "args-cwd-dot-target", files: pdf5, cwd: "corpus", args: []string{"."}},
		{name: "args-cwd-dotslash-target", files: pdf5, cwd: ".", args: []string{"./corpus"}},
		{name: "args-trailing-slash", files: pdf5, args: []string{"@C@/"}},
		{name: "args-double-trailing-slash", files: pdf5, args: []string{"@C@//"}},
		{name: "args-dotdot-target", files: pdf5, cwd: "corpus", args: []string{"../corpus"}},
	}
}

// stateOK is a state file naming .pdf in the backlog.
const stateOK = "# state\n\n## Gap-backlog\n\n| high | G1 read the .pdf files | x |\n\n## Dismissed file types\n\n- .zzz — dismissed: none\n"
