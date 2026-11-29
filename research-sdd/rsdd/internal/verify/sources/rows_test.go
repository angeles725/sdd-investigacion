package sources

import (
	"reflect"
	"testing"
)

func TestDataRows(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, in string
		want     int
	}{
		{"empty", "", 0},
		{"header and separator", regHead, 0},
		{"one row", reg(row("a", "x", "B1")), 1},
		{"several", reg(row("a", "x", "B1"), row("b", "x", "B1"), row("c", "x", "B1")), 3},
		{"needs pipe and space", "|a| b |\n|\ta | b |\n", 0},
		{"leading space is no row", " | a | b |\n", 0},
		{"File prefix skipped", "| File | x |\n|   Filename | x |\n| Fil | x |\n", 1},
		{"separator-like skipped", "| --- | --- |\n| :-: | |\n| - |\n| a - |\n", 1},
		{"separator with CR counts", "| --- | --- |\r\n", 1},
		{"tab after pipe is no separator char", "|\t| x |\n", 0},
		{"unterminated last line counts", "| a | b |", 1},
		{"invalid UTF-8 row dropped", "| a | b |\n| caf\xe9 | b |\n| c | d |\n", 2},
		{"NUL anywhere", "| a | b |\n\x00\n", 0},
		{"NUL first", "\x00\n| a | b |\n", 0},
		{"prose", "hello\n|a\nworld\n", 0},
	} {
		if got := dataRows([]byte(c.in)); got != c.want {
			t.Errorf("%s: dataRows = %d, want %d", c.name, got, c.want)
		}
	}
}

func TestSeparatorAndHeaderTests(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]bool{"---": true, " - : ": true, ":-:": true, "": false, "a": false, "-a-": false, "\t": false, "- -": true} {
		if got := isSepCell(in); got != want {
			t.Errorf("isSepCell(%q) = %v", in, got)
		}
	}
	for in, want := range map[string]bool{"| File": true, "|    File x": true, "|File": true, "| file": false, "|\tFile": false, "| x File": false} {
		if got := isHeaderRow(in); got != want {
			t.Errorf("isHeaderRow(%q) = %v", in, got)
		}
	}
	for in, want := range map[string]bool{"|---": true, "|:-|-:| ": true, "| ": true, "|": false, "|-\r": false, "|a": false, "|-a": false} {
		if got := isSeparatorRow(in); got != want {
			t.Errorf("isSeparatorRow(%q) = %v", in, got)
		}
	}
}

func TestSchemaWarnings(t *testing.T) {
	t.Parallel()
	conforming := regHead
	five := "| File | Type | Origin | Date | sha256 |\n|---|---|---|---|---|\n| a | b | c | d | e |\n| short |\n"
	for _, c := range []struct {
		name, in string
		want     []string
	}{
		{"clean", conforming + row("a", "x", "B1") + "\n", nil},
		{"no sha256 header", "| a | b |\n|---|---|\n| 1 | 2 | 3 |\n", nil},
		{"five columns: one warning, rows unchecked", five,
			[]string{"   WARN: SOURCES.md registry header has 5 columns (expected 6 per template); schema non-conforming (data rows not individually checked)"}},
		{"short row", conforming + "| a | b |\n", []string{"   WARN: SOURCES.md line 5 — malformed row (got 2 columns, expected 6); sha256/Blocks cells untrustworthy — fix the registry"}},
		{"long row", conforming + "| a | b | c | d | e | f | g |\n", []string{"   WARN: SOURCES.md line 5 — malformed row (got 7 columns, expected 6); sha256/Blocks cells untrustworthy — fix the registry"}},
		{"row without closing pipe has one column fewer", conforming + "| a | b | c | d | e | f\n", []string{"   WARN: SOURCES.md line 5 — malformed row (got 5 columns, expected 6); sha256/Blocks cells untrustworthy — fix the registry"}},
		{"blank line ends the block", conforming + "\n| a | b |\n", nil},
		{"prose line ends the block", conforming + "text\n| a | b |\n", nil},
		{"escaped pipe stays inside its cell", conforming + `| a \| b | c | d | e | f | g |` + "\n", nil},
		{"uppercase and ticks", "| File | `SHA256` |\n|---|---|\n", []string{"   WARN: SOURCES.md registry header has 2 columns (expected 6 per template); schema non-conforming (data rows not individually checked)"}},
		{"separator first leaves the next row the header", "|---|---|\n| File | sha256 |\n| a |\n", []string{"   WARN: SOURCES.md registry header has 2 columns (expected 6 per template); schema non-conforming (data rows not individually checked)"}},
		{"second table", conforming + row("a", "x", "B1") + "\n\n| p | q |\n|---|---|\n| 1 | 2 | 3 |\n", nil},
		{"a lone pipe row", "|\n", nil},
		{"line with CR", "| File | sha256 | x | y | z | w |\r\n|---|---|---|---|---|---|\r\n| a | b |\r\n", []string{"   WARN: SOURCES.md line 3 — malformed row (got 2 columns, expected 6); sha256/Blocks cells untrustworthy — fix the registry"}},
	} {
		if got := schemaWarnings(registryRecords(c.in)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}

func registryRecords(s string) []string { return registry{data: []byte(s)}.records() }
