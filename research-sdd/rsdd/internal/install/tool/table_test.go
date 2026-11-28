//go:build unix

package tool

import (
	"os"
	"strings"
	"testing"
)

// TestEveryRecordingHasAScenario: a recording whose scenario was renamed or deleted is dead weight that could mask a
// missing case.
func TestEveryRecordingHasAScenario(t *testing.T) {
	known := map[string]bool{}
	for _, sc := range allScenarios() {
		known[sc.name+".json"] = true
	}
	ents, err := os.ReadDir(recordedDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(ents) != len(known) {
		t.Errorf("%d recordings for %d scenarios", len(ents), len(known))
	}
	for _, e := range ents {
		if !known[e.Name()] {
			t.Errorf("recording %s belongs to no scenario", e.Name())
		}
	}
}

// TestTableCoversTheRecipesAndTheBashEdges: the scenario table was written to reach every recipe, every flag and
// every bash message of the frozen script; a family dropped by accident must fail here, not pass by being absent.
func TestTableCoversTheRecipesAndTheBashEdges(t *testing.T) {
	names := map[string]bool{}
	for _, sc := range allScenarios() {
		names[sc.name] = true
	}
	if len(names) < 300 {
		t.Errorf("only %d scenarios: a family is missing", len(names))
	}
	for _, r := range catalog() {
		found := false
		for n := range names {
			if len(n) > len(r.name) && n[:len(r.name)+1] == r.name+"-" {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("no scenario exercises the recipe %s", r.name)
		}
	}
}

func TestScenarioNamesAreUniqueAndSafe(t *testing.T) {
	seen := map[string]bool{}
	for _, sc := range allScenarios() {
		if sc.name == "" || strings.ContainsAny(sc.name, "/ \t\n") || seen[sc.name] {
			t.Errorf("scenario name %q is empty, has a separator or repeats", sc.name)
		}
		seen[sc.name] = true
	}
	if len(seen) == 0 {
		t.Error("no scenario registered: an empty table proves nothing")
	}
}
