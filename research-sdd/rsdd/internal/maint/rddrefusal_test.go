package maint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Kit issue #2870. The refusal fixtures under testdata/rdd-start follow the published failure envelope
// (gentle-ai.review-integration.failure/v2: code, message, optional cause) and carry the message text of
// gentle-ai 5.1.0. They are built from that contract, not captured from a run: a refused START leaves no record.
const (
	budgetMsg = "The candidate's complete reviewer evidence exceeds the native context budget, so no review authority " +
		"was created; review this change as smaller candidates that each fit under it."
	assessLine = "kit-rdd-start: assess: rc=0 risk=high review_due=True reason=high_risk\n"
	hintLine   = "kit-rdd-start: hint: deliver this change as smaller slices and review each one; a retry of the same candidate cannot succeed\n"
	budgetLine = "kit-rdd-start: rdd-too-large: lens_context_budget_exceeded: " + budgetMsg + "\n"
)

func refusalFixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "rdd-start", name))
	if err != nil {
		t.Fatalf("fixture %s: %v", name, err)
	}
	return string(b)
}

func TestStartSizeRefusalIsItsOwnState(t *testing.T) {
	budget := refusalFixture(t, "start-failure-budget.json")
	for _, c := range []struct {
		name   string
		setup  func(f *fake)
		args   []string
		starts int
	}{
		{"direct START", func(f *fake) { f.on(startTokens, 1, budget) }, nil, 1},
		{"granted START", func(f *fake) {
			f.on(startTokens, 0, fixture(t, "consent.json"))
			f.on("review start --cwd /x --consent granted --target T1", 1, budget)
		}, []string{"--consent", "granted"}, 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFake()
			f.due(t)
			c.setup(f)
			out, errs, rc, outfile := runStart(t, f, c.args...)
			if rc != 16 || out != assessLine+budgetLine+hintLine || errs != "" {
				t.Fatalf("rc=%d err=%q out:\n%s", rc, errs, out)
			}
			if n := strings.Count(f.callLines(), "review start"); n != c.starts || strings.Contains(f.callLines(), "declined") {
				t.Fatalf("%d START calls, want %d:\n%s", n, c.starts, f.callLines())
			}
			if _, err := os.Stat(outfile); err == nil {
				t.Fatal("output file written for a refused START")
			}
		})
	}
}

func TestStartSizeRefusalUnderTheOlderFieldNames(t *testing.T) {
	f := newFake()
	f.due(t)
	f.on(startTokens, 0, `{"action":"refused","reason_code":"lens_context_budget_exceeded"}`)
	out, _, rc, _ := runStart(t, f)
	if rc != 16 || out != assessLine+"kit-rdd-start: rdd-too-large: lens_context_budget_exceeded\n"+hintLine {
		t.Fatalf("rc=%d out:\n%s", rc, out)
	}
}

// Any other START that started nothing stays rdd-start-error (14) and says what the provider answered.
func TestStartOtherRefusalsNameTheNativeAnswer(t *testing.T) {
	long := strings.Repeat("m", 450)
	for _, c := range []struct{ name, reply, want string }{
		{"failure envelope", refusalFixture(t, "start-failure-other.json"),
			"(reason=gate_scope_changed): The review delivery gate denied the current target."},
		{"failure envelope with a cause", `{"code":"store_locked","message":"The store is busy.","cause":"lock held by pid 7"}`,
			"(reason=store_locked): The store is busy. (cause: lock held by pid 7)"},
		{"older shape, both fields", fixture(t, "start-refused.json"), "(action=refused reason=managed_assets_outdated)"},
		{"older shape, action only", `{"action":"refused"}`, "(action=refused)"},
		{"older shape, reason only", `{"reason_code":"managed_assets_outdated"}`, "(reason=managed_assets_outdated)"},
		{"code wins over reason_code", `{"code":"new_name","reason_code":"old_name"}`, "(reason=new_name)"},
		{"message without a code", `{"code":7,"message":"only prose"}`, "(no reason code): only prose"},
		{"unknown shape", `{"foo": 1, "bar": ["x"]}`, `(unrecognised answer): {"foo": 1, "bar": ["x"]}`},
		{"empty object", `{}`, "(unrecognised answer): {}"},
		{"size code as a prefix only", `{"code":"lens_context_budget_exceeded_soon"}`, "(reason=lens_context_budget_exceeded_soon)"},
		{"size code as a suffix only", `{"code":"not_lens_context_budget_exceeded"}`, "(reason=not_lens_context_budget_exceeded)"},
		{"control characters and line breaks", `{"code":"c","message":"one\ntwo\u001b[31m\tthree\r"}`, "(reason=c): one two[31m three"},
		{"overlong message", `{"code":"c","message":"` + long + `"}`, "(reason=c): " + strings.Repeat("m", 400) + "..."},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFake()
			f.due(t)
			f.on(startTokens, 1, c.reply)
			out, errs, rc, outfile := runStart(t, f)
			want := assessLine + "kit-rdd-start: rdd-start-error: START did not start a review " + c.want + "\n"
			if rc != 14 || out != want || errs != "" {
				t.Fatalf("rc=%d err=%q out:\n%s\nwant:\n%s", rc, errs, out, want)
			}
			if _, err := os.Stat(outfile); err == nil {
				t.Fatal("output file written for a refused START")
			}
		})
	}
}

// The unknown-shape text is bounded: a large answer never floods the typed line.
func TestStartUnknownAnswerIsBounded(t *testing.T) {
	f := newFake()
	f.due(t)
	f.on(startTokens, 0, `{"blob":"`+strings.Repeat("z", 900)+`"}`)
	out, _, rc, _ := runStart(t, f)
	want := assessLine + `kit-rdd-start: rdd-start-error: START did not start a review (unrecognised answer): {"blob": "` +
		strings.Repeat("z", 290) + "...\n"
	if rc != 14 || out != want {
		t.Fatalf("rc=%d out:\n%s", rc, out)
	}
}

// A reply that carries a continuation started a review whatever else it says: the refusal reader is not asked.
func TestStartWithAContinuationIsNeverARefusal(t *testing.T) {
	f := newFake()
	f.due(t)
	f.on(startTokens, 0, `{"code":"lens_context_budget_exceeded","next_transition":{"kind":"execute"}}`)
	out, _, rc, _ := runStart(t, f)
	if rc != 0 || !strings.HasSuffix(out, "kit-rdd-start: started: no consent envelope\n") {
		t.Fatalf("rc=%d out=%q", rc, out)
	}
}
