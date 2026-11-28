package census

import "testing"

// The mutation controls of the retired shell suite (tests/census-target.test.sh --prove-teeth, kit #943 and #1299) each
// neutered ONE guard of the bash body and asserted the exact verdict flipped. The body is gone; the guard of each
// control is now a rule of the Go source, and the case(s) below show its verdict byte for byte (the recorded output of
// the frozen script, replayed in every mutant build of `make teeth`). The unit tests of units*_test.go pin the same
// guards on the helpers. TestMutationControlsMapToCases keeps the table honest: every named case exists and has a
// recording, so a renamed or dropped case cannot leave a guard without its test.
var mutationControls = []struct {
	control string
	cases   []string
}{
	{"teeth: threshold comparison forced true", []string{"state-no-match-below-thresholds", "args-count-4"}},
	{"teeth-git: .git exclusion removed", []string{"walk-git-dir-excluded", "walk-git-nested-excluded"}},
	{"teeth-mb: byte comparison neutered", []string{"size-exactly-1mb-stars", "size-one-byte-below-1mb", "args-mb-2"}},
	{"xcheck-hole: hole-count gate neutered", []string{"xc-23-all-uncovered"}},
	{"xcheck-scope: every section counted as a claim", []string{"xc-24-mention-outside-sections"}},
	{"xcheck-unread / absent: state probes removed", []string{"xc-45-state-is-directory", "xc-45d-state-unreadable", "xc-26-state-absent"}},
	{"xcheck-emptyarg: empty --state path accepted", []string{"args-state-empty-is-usage"}},
	{"xcheck-comment: comment stripping neutered", []string{"xc-34-multiline-comment", "xc-42-headings-inside-comment"}},
	{"xcheck-fence: fence tracking neutered", []string{"xc-36-fenced-block"}},
	{"xcheck-lead / trail: token boundaries dropped", []string{"xc-37-filenames-in-prose", "xc-46-compound-filename"}},
	{"xcheck-bare: leading-dot requirement dropped", []string{"xc-47-bare-words"}},
	{"xcheck-span / head: span and Dismissed-head readers removed", []string{"xc-48b-span-short-types", "xc-50-head-forms"}},
	{"xcheck-headlist: list separators dropped", []string{"xc-49-dismissed-heads"}},
	{"xcheck-spansep / spanhyph / spanword / rest: whole-content rule dropped", []string{"xc-58-span-path-separator", "xc-59-span-hyphen", "xc-60-span-words"}},
	{"xcheck-compound: compound-segment prefix removed", []string{"xc-51-compound-dotted"}},
	{"xcheck-slash: span slash-list rule removed", []string{"xc-67-span-slash-paths"}},
	{"xcheck-trailsep / hbang: trailing separator and invalid-head guards removed", []string{"xc-68-trailing-separators"}},
	{"xcheck-smixed: span invalid-token refusal removed", []string{"xc-69-span-mixed-list"}},
	{"xcheck-hlast / hdotless: head compound claims the wrong segment", []string{"xc-62-head-compound", "xc-63-head-dotless-compound"}},
	{"xcheck-hlist / hlen: head list-shape and length rules dropped", []string{"xc-64-head-prose-words", "xc-65-head-short-bare"}},
	{"xcheck-tickopen / unpaired: backtick awareness of the comment opener", []string{"xc-52-ticked-comment-opener", "xc-57-unpaired-backtick"}},
	{"xcheck-unterm: unterminated-comment disclosure removed", []string{"xc-53-unterminated-comment"}},
	{"xcheck-h1 / h1inh: level-1 heading no longer ends a section", []string{"xc-54-level-one-ends-section", "xc-55-level-one-ends-dismissed"}},
	{"xcheck-case: case folding dropped", []string{"xc-25-boundary-and-case"}},
	{"xcheck-noext: (no ext) claim lookup removed", []string{"xc-30b-no-ext-dismissed"}},
	{"xcheck-inherited / inhscope / inhdd: INHERITED forms and scope", []string{"xc-31-inherited", "xc-40-inherited-in-wrong-section", "xc-41-inherited-ascii-dashes"}},
	{"xcheck-nosec / okcaveat / nostar / nostate: typed states", []string{"xc-27-no-sections", "xc-19-all-named-ok", "xc-29-no-starred", "xc-45f-no-state-flag"}},
	{"kit #2007 span-61 / span-70: bare and dotted span lists", []string{"xc-61-span-lists", "xc-70-span-dotted-slash"}},
	{"kit #2007 hpath / sshort / swrap: head path list, short span items, wrapped span", []string{"xc-71-head-path-list", "xc-72-span-short-items", "xc-73-wrapped-span"}},
	{"kit #2007 setext / thematic / list rule / indent: heading forms", []string{"xc-74-setext-h1", "xc-74c-setext-titles-start-sections", "xc-75c-thematic-break-after-blank", "xc-76-list-item-rule", "xc-75-indented-atx-three", "xc-75b-indented-atx-four-is-code"}},
	{"kit #2007 fence-blank / tablerow / emptyheading / setext-heading / setext-quote", []string{"xc-77-fence-adjacency", "xc-78-table-row-rule", "xc-79-empty-h2", "xc-79b-empty-h1", "xc-80-heading-rule", "xc-80b-quote-rule"}},
}

func TestMutationControlsMapToCases(t *testing.T) {
	have := map[string]bool{}
	for _, c := range allCases() {
		have[c.name] = true
	}
	stored := readReplay(t)
	for _, m := range mutationControls {
		if len(m.cases) == 0 {
			t.Errorf("%q names no case", m.control)
		}
		for _, name := range m.cases {
			if !have[name] {
				t.Errorf("%q: case %q does not exist", m.control, name)
			}
			if _, ok := recorded(stored, name, locC); !ok {
				t.Errorf("%q: case %q has no recording", m.control, name)
			}
		}
	}
}
