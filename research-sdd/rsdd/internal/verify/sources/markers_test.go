package sources

import (
	"errors"
	"reflect"
	"testing"
)

func TestFenceLine(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		recs []string
		want int
	}{
		{"quote then fence", []string{"# B", "> legend", "---", "body"}, 3},
		{"fence needs a quote first", []string{"# B", "---", "> legend", "body"}, 0},
		{"heading stops the scan", []string{"> legend", "## x", "---"}, 0},
		{"heading needs a space after ##", []string{"> legend", "##x", "---"}, 3},
		{"bare ## is no heading", []string{"> legend", "##", "---"}, 3},
		{"### is no heading either: ## then #", []string{"> legend", "### x", "---"}, 3},
		{"unicode space after ##", []string{"> legend", "## x", "---"}, 0},
		{"no-break space after ##", []string{"> legend", "## x", "---"}, 3},
		{"fence with trailing blanks", []string{"> q", "---  \t"}, 2},
		{"fence with CR", []string{"> q", "---\r"}, 2},
		{"fence with text", []string{"> q", "--- x"}, 0},
		{"dashes only two", []string{"> q", "--"}, 0},
		{"four dashes", []string{"> q", "----"}, 0},
		{"indented quote", []string{" \t> q", "---"}, 2},
		{"indented fence is no fence", []string{"> q", " ---"}, 0},
		{"first fence wins", []string{"> q", "---", "---"}, 2},
		{"quote on the fence line is too late", []string{"---", "> q"}, 0},
		{"empty", nil, 0},
		{"unicode space before the quote", []string{"　> q", "---"}, 2},
		{"nbsp before the quote is no space", []string{" > q", "---"}, 0},
	} {
		if got := fenceLine(c.recs); got != c.want {
			t.Errorf("%s: fenceLine = %d, want %d", c.name, got, c.want)
		}
	}
}

func TestLegendStrippedKeepsWhatFollowsTheFence(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"# B\n> legend [CERT-a]\n---\nbody [CERT-doc]\nmore\n": "body [CERT-doc]\nmore",
		"no fence at all [CERT-a]\n":                           "no fence at all [CERT-a]\n",
		"> q\n---\n":                                           "",
	} {
		if got := string(legendStripped([]byte(in))); got != want {
			t.Errorf("legendStripped(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMarkerCounts(t *testing.T) {
	t.Parallel()
	files := []mdFile{
		{data: []byte("> [CERT-a] [CERT-doc] legend\n---\n[CERT-web] w\n")},
		{data: []byte("[CERT-doc] [CERT-doc]\n")},
		{data: []byte("[CERT-a] [CERT\x00-doc]\n")},
		{data: []byte("[CERT-doc]"), err: errors.New("unreadable")},
		{data: []byte("[CERT-web] [CERT-a]")},
	}
	doc, a, web := markerCounts(files)
	if got := []int{doc, a, web}; !reflect.DeepEqual(got, []int{2, 2, 2}) {
		t.Errorf("markerCounts = %v, want [2 2 2]", got)
	}
	if d, a, w := markerCounts(nil); d+a+w != 0 {
		t.Error("no files, no markers")
	}
}
