package prpipeline

import (
	"strings"
	"testing"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/kitworld"
)

func chainArgs(w *kitworld.World, extra ...string) []string {
	return append(append([]string{"--state-dir", w.Dir + "/st", "--per-commit"}, extra...), w.Wt, "7", "feat/x")
}

func sha8(c byte) string { return strings.Repeat(string(c), 8) }

func TestPerCommitReviewsEveryCommitAgainstItsParent(t *testing.T) {
	w := kitworld.New(t)
	f := newFakeRepo(t, w, 3)
	f.startRC[f.shas[1]] = 10 // the second commit is not due
	r := f.run(chainArgs(w, "--consent", "granted"))
	if r.rc != 0 || !strings.HasSuffix(r.out, "kit-pr-pipeline: merged: #7\n") {
		t.Fatalf("%+v", r)
	}
	if len(f.starts) != 4 || f.starts[0].base != "origin/main" || f.starts[0].head != f.tip() {
		t.Fatalf("the whole range is tried first, at the tip: %+v", f.starts)
	}
	for i, st := range f.starts[1:] {
		wantBase := f.mb
		if i > 0 {
			wantBase = f.shas[i-1]
		}
		if st.head != f.shas[i] || st.base != wantBase || st.doc != w.Dir+"/st/rdd-7-"+f.shas[i][:8]+".json" {
			t.Errorf("start %d found %+v, want HEAD %s base %s", i, st, f.shas[i], wantBase)
		}
	}
	if len(f.drives) != 2 || f.drives[0].head != f.shas[0] || f.drives[1].head != f.shas[2] {
		t.Errorf("a commit that is not due is not driven: %+v", f.drives)
	}
	if f.drives[0].doc != w.Dir+"/st/rdd-7-"+sha8('a')+".json" {
		t.Errorf("drive document %q", f.drives[0].doc)
	}
	if b, err := readFile(w.Dir + "/st/rdd-drive-7-" + sha8('c') + ".log"); err != nil || !strings.Contains(b, "acknowledged cccccccc") {
		t.Errorf("each drive has its own log: %q %v", b, err)
	}
	if !strings.Contains(w.Calls(), "RDDSTART head=aaaaaaaa --base-ref "+f.mb+" --consent granted "+w.Wt+" ") {
		t.Errorf("the consent grant is passed to every commit: %q", w.Calls())
	}
	if !f.restored() || f.released != 1 || len(f.locks) != 1 || f.locks[0] != "/r/.git/worktrees/lane/rsdd-merge-walk.lock" {
		t.Errorf("HEAD %s on %q, released %d, locks %v", f.head, f.sym, f.released, f.locks)
	}
	wantLines := "kit-pr-pipeline: rdd-chain: #7: the whole range was refused for its size; reviewing its 3 first-parent commits one by one (HEAD of the worktree moves and is restored)\n" +
		"kit-pr-pipeline: rdd-chain: commit 1/3 aaaaaaaa step 1\n" +
		"kit-pr-pipeline: rdd-chain: 3 commits: aaaaaaaa reviewed, bbbbbbbb not-due, cccccccc reviewed\n" +
		"kit-pr-pipeline: rdd-chain: HEAD restored to refs/heads/lane; every commit is reviewed or needs no review against its parent, a commit added later needs its own review before the merge gate allows it\n"
	for _, l := range strings.SplitAfter(wantLines, "\n") {
		if !strings.Contains(r.out, l) {
			t.Errorf("missing line %q in\n%s", l, r.out)
		}
	}
	// the order: every review, then HEAD back, then the gate, then CI and the merge
	calls := w.Calls()
	if ix := func(s string) int { return strings.Index(calls, s) }; !(ix("RDDSTART head=cccccccc") < ix("WALK restore refs/heads/lane") && ix("WALK restore") < ix("RUNALL")) {
		t.Errorf("HEAD is restored before the gate runs: %q", calls)
	}
}

func TestPerCommitFailuresNameTheCommitAndRestoreHead(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(f *fakeRepo)
		rc    int
		line  string
		steps int // rdd-start calls after the whole range
	}{
		{"too large", func(f *fakeRepo) { f.startRC[f.shas[1]] = 16 }, 26,
			"kit-pr-pipeline: rdd-too-large: #7 commit bbbbbbbb step 2: the native review refused this commit for its size (kit-rdd-start.sh exited 16); " +
				"split it into smaller commits, a retry of the same commit cannot succeed\n", 2},
		{"start error", func(f *fakeRepo) { f.startRC[f.shas[1]] = 7 }, 14, "kit-pr-pipeline: rdd-start-error: #7 commit bbbbbbbb step 2: kit-rdd-start.sh exited 7\n", 2},
		{"consent", func(f *fakeRepo) { f.startRC[f.shas[0]] = 15 }, 15,
			"kit-pr-pipeline: consent-required: #7 commit aaaaaaaa step 1: re-run with --consent granted to record the maintainer's standing grant\n", 1},
		{"degraded", func(f *fakeRepo) { f.startRC[f.shas[0]] = 3 }, 3, "kit-pr-pipeline: degraded: kit-rdd-start.sh reported a missing dependency\n", 1},
		{"not approved", func(f *fakeRepo) { f.driveRC[f.shas[1]] = 9 }, 13,
			"kit-pr-pipeline: rdd-not-approved: #7 commit bbbbbbbb step 2: the review did not reach acknowledgement (rc=9, log ", 2},
	} {
		w := kitworld.New(t)
		f := newFakeRepo(t, w, 3)
		tc.setup(f)
		r := f.run(chainArgs(w))
		if r.rc != tc.rc || !strings.Contains(r.out, tc.line) {
			t.Errorf("%s: %+v\nwant line %q", tc.name, r, tc.line)
		}
		if len(f.starts) != 1+tc.steps || !f.restored() || f.released != 1 {
			t.Errorf("%s: %d starts, HEAD %s on %q, released %d", tc.name, len(f.starts), f.head, f.sym, f.released)
		}
		for _, never := range []string{"RUNALL", "gh pr checks", "merge-gate.sh", "rdd-chain: 3 commits"} {
			if strings.Contains(w.Calls()+r.out, never) {
				t.Errorf("%s: %q after a failed walk", tc.name, never)
			}
		}
	}
}

func TestPerCommitMergeCommitIsReviewedAgainstItsFirstParent(t *testing.T) {
	w := kitworld.New(t)
	f := newFakeRepo(t, w, 2)
	f.parent[1] = f.shas[0] + " " + strings.Repeat("5", 40) // a merge of the lane with main
	if r := f.run(chainArgs(w)); r.rc != 0 || f.starts[2].base != f.shas[0] {
		t.Fatalf("%+v starts %+v", r, f.starts)
	}
}

func TestPerCommitIsOptInAndLeavesTheOtherExitsAlone(t *testing.T) {
	for _, tc := range []struct {
		name  string
		flag  bool
		whole int
		rc    int
	}{{"refused without the flag", false, 16, 26}, {"within budget", true, 0, 0}, {"not due", true, 10, 0}, {"start error", true, 7, 14}, {"consent", true, 15, 15}} {
		w := kitworld.New(t)
		f := newFakeRepo(t, w, 3)
		f.wholeRC = tc.whole
		args := []string{"--state-dir", w.Dir + "/st", "--no-gate"}
		if tc.flag {
			args = append(args, "--per-commit")
		}
		r := f.run(append(args, w.Wt, "7", "b"))
		if r.rc != tc.rc || len(f.starts) != 1 || len(f.calls) != 0 || len(f.locks) != 0 || strings.Contains(r.out, "rdd-chain") {
			t.Errorf("%s: %+v starts=%d git=%v locks=%v", tc.name, r, len(f.starts), f.calls, f.locks)
		}
	}
}

func TestPerCommitWithoutTheFlagKeepsTheSizeRefusalLine(t *testing.T) {
	w := kitworld.New(t)
	f := newFakeRepo(t, w, 3)
	r := f.run([]string{"--state-dir", w.Dir + "/st", "--no-gate", w.Wt, "7", "b"})
	want := "kit-pr-pipeline: rdd-too-large: #7: the native review refused the candidate for its size (kit-rdd-start.sh exited 16); " +
		"deliver it as smaller slices, a retry of the same candidate cannot succeed\n"
	if r.rc != 26 || !strings.HasSuffix(r.out, want) {
		t.Fatalf("%+v", r)
	}
}
