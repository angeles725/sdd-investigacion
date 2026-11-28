//go:build unix && !nodiff

package tool

import "testing"

// TestRecordLegacy rewrites testdata/recorded from the frozen script. It does nothing without -update-recorded.
func TestRecordLegacy(t *testing.T) {
	if !*updateRecorded {
		t.Skip("run with -update-recorded to re-record the legacy outcomes")
	}
	for _, sc := range allScenarios() {
		t.Run(sc.name, func(t *testing.T) {
			t.Parallel()
			o := sc.run(t, (*world).legacy)
			sc.checkExpectations(t, "legacy", o)
			writeRecorded(t, sc.name, o)
		})
	}
}
