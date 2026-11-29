package sources

import "testing"

// allCases is every hand-written case, in table order.
func allCases() []runCase {
	var all []runCase
	for _, t := range [][]runCase{layoutCases(), markerCases(), registryCases(), citationCases(), snapshotCases(), hashCases(), digestCases()} {
		all = append(all, t...)
	}
	return all
}

// Every table feeds the differential, the goldens and the unit cases; an empty one means a table lost its entries.
func TestCaseTablesAreNotEmptyAndNamesAreUnique(t *testing.T) {
	t.Parallel()
	for i, table := range [][]runCase{layoutCases(), markerCases(), registryCases(), citationCases(), snapshotCases(), hashCases(), digestCases()} {
		if len(table) == 0 {
			t.Errorf("case table %d is empty", i)
		}
	}
	seen := map[string]bool{}
	for _, c := range allCases() {
		if seen[c.name] {
			t.Errorf("case %q is listed twice", c.name)
		}
		seen[c.name] = true
	}
}
