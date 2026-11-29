package prpipeline

import (
	"errors"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/gitwalk"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/kitworld"
)

const notWalkable = "kit-pr-pipeline: rdd-chain-not-walkable: #7: "

// A guard that refuses ends the run before anything moves, with the typed state and exit 27: nothing is locked
// unless the guard is the lock, no commit is reviewed, and neither the gate nor CI runs.
func TestPerCommitGuardsRefuseBeforeAnythingMoves(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(f *fakeRepo)
		why   string
	}{
		{"main worktree", func(f *fakeRepo) { f.main = true }, "main-worktree, run the pipeline from a linked worktree"},
		{"staged changes", func(f *fakeRepo) { f.staged = 1 }, "staged-changes, commit or unstage them"},
		{"index unreadable", func(f *fakeRepo) { f.staged = 128 }, "cannot read the index state of WT"},
		{"git directories", func(f *fakeRepo) { f.fail["rev-parse --path-format"] = gitwalk.Result{RC: 128} }, "cannot read the git directories of WT"},
		{"HEAD form", func(f *fakeRepo) { f.fail["symbolic-ref -q HEAD"] = gitwalk.Result{RC: 2} }, "cannot read the HEAD form of WT"},
		{"HEAD moved before the walk", func(f *fakeRepo) { f.headReads = []string{f.tip(), strings.Repeat("7", 40)} },
			"HEAD moved before the commit-chain walk (TIP -> " + strings.Repeat("7", 40) + "); rerun"},
		{"HEAD unreadable", func(f *fakeRepo) { f.fail["rev-parse --verify HEAD"] = gitwalk.Result{RC: 128} }, "cannot read HEAD of WT"},
		{"merge base", func(f *fakeRepo) { f.fail["merge-base"] = gitwalk.Result{RC: 1} }, "cannot find the merge base of origin/main and TIP"},
		{"list", func(f *fakeRepo) { f.fail["log --first-parent"] = gitwalk.Result{RC: 128} }, "cannot list the first-parent commits of MB..TIP"},
		{"lock held", func(f *fakeRepo) { f.lockHeld = true }, "walk-locked (another kit-pr-pipeline commit-chain walk holds /r/.git/worktrees/lane/rsdd-merge-walk.lock)"},
		{"lock error", func(f *fakeRepo) { f.lockErr = errors.New("permission denied") },
			"cannot take the walk lock /r/.git/worktrees/lane/rsdd-merge-walk.lock: permission denied"},
	} {
		w := kitworld.New(t)
		f := newFakeRepo(t, w, 3)
		tc.setup(f)
		why := strings.NewReplacer("WT", w.Wt, "TIP", f.tip(), "MB", f.mb).Replace(tc.why)
		r := f.run(chainArgs(w))
		if r.rc != 27 || !strings.HasSuffix(r.out, notWalkable+why+"\n") {
			t.Errorf("%s: %+v\nwant suffix %q", tc.name, r, notWalkable+why)
		}
		if len(f.starts) != 1 || len(f.moves) != 0 || f.sym != "refs/heads/lane" || strings.Contains(w.Calls(), "RUNALL") {
			t.Errorf("%s: starts %d, moves %v, HEAD on %q, calls %q", tc.name, len(f.starts), f.moves, f.sym, w.Calls())
		}
	}
}

func TestPerCommitMoreThanSixtyCommitsIsNotWalked(t *testing.T) {
	w := kitworld.New(t)
	f := newFakeRepo(t, w, 61)
	r := f.run(chainArgs(w))
	if r.rc != 27 || !strings.HasSuffix(r.out, notWalkable+"chain-too-long, more than 60 first-parent commits\n") || len(f.moves) != 0 || len(f.starts) != 1 {
		t.Fatalf("%+v moves=%v starts=%d", r, f.moves, len(f.starts))
	}
	f = newFakeRepo(t, kitworld.New(t), 60)
	if r = f.run(chainArgs(f.w)); r.rc != 0 || len(f.starts) != 61 {
		t.Fatalf("sixty commits are walked: %+v starts=%d", r, len(f.starts))
	}
}

// One first-parent commit is the whole range: there is nothing smaller to review, so the size refusal stands.
func TestPerCommitOneCommitKeepsTheSizeRefusal(t *testing.T) {
	w := kitworld.New(t)
	f := newFakeRepo(t, w, 1)
	r := f.run(chainArgs(w))
	want := "kit-pr-pipeline: rdd-too-large: #7: the native review refused the candidate for its size (kit-rdd-start.sh exited 16); " +
		"deliver it as smaller slices, a retry of the same candidate cannot succeed\n"
	if r.rc != 26 || !strings.HasSuffix(r.out, want) || len(f.moves) != 0 || len(f.locks) != 0 {
		t.Fatalf("%+v moves=%v locks=%v", r, f.moves, f.locks)
	}
}

func TestPerCommitHeadMovedDuringAStepStopsAndRestores(t *testing.T) {
	w := kitworld.New(t)
	f := newFakeRepo(t, w, 3)
	other := strings.Repeat("7", 40)
	f.afterStart = func(f *fakeRepo, i int) {
		if i == 2 { // the second commit's rdd-start (the whole range is call 0)
			f.head = other
		}
	}
	r := f.run(chainArgs(w))
	want := notWalkable + "HEAD moved during the commit-chain review (" + f.shas[1] + " -> " + other + "); rerun\n"
	if r.rc != 27 || !strings.HasSuffix(r.out, want) || !f.restored() || len(f.starts) != 3 || len(f.drives) != 1 {
		t.Fatalf("%+v restored=%v starts=%d drives=%d", r, f.restored(), len(f.starts), len(f.drives))
	}
}

func TestPerCommitCannotMoveHead(t *testing.T) {
	w := kitworld.New(t)
	f := newFakeRepo(t, w, 3)
	f.fail["update-ref -m"] = gitwalk.Result{RC: 128}
	r := f.run(chainArgs(w))
	if r.rc != 27 || !strings.HasSuffix(r.out, notWalkable+"cannot move HEAD to commit "+f.shas[0]+" (git update-ref failed)\n") || len(f.starts) != 1 {
		t.Fatalf("%+v starts=%d", r, len(f.starts))
	}
}

// A restore that fails is never followed by the gate: the walker prints how to put HEAD back by hand.
func TestPerCommitRestoreFailureNeverContinues(t *testing.T) {
	w := kitworld.New(t)
	f := newFakeRepo(t, w, 3)
	f.fail["symbolic-ref HEAD "] = gitwalk.Result{RC: 128}
	r := f.run(chainArgs(w))
	want := notWalkable + "head-restore-failed (original refs/heads/lane " + f.tip() + ") — restore by hand: git -C " + w.Wt + " symbolic-ref HEAD refs/heads/lane\n"
	if r.rc != 27 || !strings.HasSuffix(r.out, want) || strings.Contains(w.Calls(), "RUNALL") || strings.Contains(r.out, "rdd-chain: 3 commits") {
		t.Fatalf("%+v", r)
	}
}

func TestPerCommitInterruptRestoresBeforeTheExit(t *testing.T) {
	for _, tc := range []struct {
		sig  syscall.Signal
		name string
		code int
	}{{syscall.SIGINT, "SIGINT", 130}, {syscall.SIGTERM, "SIGTERM", 143}} {
		w := kitworld.New(t)
		f := newFakeRepo(t, w, 3)
		f.afterStart = func(f *fakeRepo, i int) {
			if i == 1 { // the first commit's rdd-start
				f.sigs <- tc.sig
				for end := time.Now().Add(10 * time.Second); f.exitCodes() == nil && time.Now().Before(end); { // the handler restores, then ends the process
					time.Sleep(time.Millisecond)
				}
			}
		}
		r := f.run(chainArgs(w))
		if got := f.exitCodes(); len(got) != 1 || got[0] != tc.code {
			t.Errorf("%s: exit codes %v", tc.name, got)
		}
		if !f.restored() || len(f.starts) != 2 || strings.Contains(w.Calls(), "RUNALL") {
			t.Errorf("%s: restored=%v starts=%d calls=%q", tc.name, f.restored(), len(f.starts), w.Calls())
		}
		if want := notWalkable + "interrupted (" + tc.name + ") during the commit-chain review; HEAD restored\n"; r.rc != 27 || !strings.HasSuffix(r.out, want) {
			t.Errorf("%s: %+v", tc.name, r)
		}
		if !strings.Contains(r.err, "kit-pr-pipeline: interrupted ("+tc.name+"): restoring HEAD to refs/heads/lane\n") {
			t.Errorf("%s: stderr %q", tc.name, r.err)
		}
	}
}

func TestPerCommitDetachedHeadIsRestoredDetached(t *testing.T) {
	w := kitworld.New(t)
	f := newFakeRepo(t, w, 3)
	f.sym = ""
	if r := f.run(chainArgs(w)); r.rc != 0 {
		t.Fatalf("%+v", r)
	}
	if f.sym != "" || f.head != f.tip() || strings.Contains(strings.Join(f.calls, "|"), "symbolic-ref HEAD") {
		t.Errorf("HEAD %s on %q: a detached HEAD stays detached", f.head, f.sym)
	}
}

func TestPerCommitDryRunPlanNamesTheWalk(t *testing.T) {
	w := kitworld.New(t)
	f := newFakeRepo(t, w, 3)
	st := w.Dir + "/st"
	plan := func(consent, size, gate, tail string) string {
		return "kit-pr-pipeline: plan: 1. fetch origin; restack: merge origin/main into the branch only when it is behind (conflict -> abort, exit 11)\n" +
			"kit-pr-pipeline: plan: 2. push HEAD to origin:b (3 tries)\n" +
			"kit-pr-pipeline: plan: 3. size-check hook: " + size + "\n" +
			"kit-pr-pipeline: plan: 4. RDD: assess origin/main..HEAD; if due, STATUS -> START; consent " + consent + "; then follow the review to acknowledgement" + tail + "\n" +
			"kit-pr-pipeline: plan: 5. gate: " + gate + "\n" +
			"kit-pr-pipeline: plan: 6. CI wait on PR #7, then merge-gate --merge (degraded retried)\n" +
			"kit-pr-pipeline: plan: state dir " + st + "; nothing was run\n"
	}
	const perCommit = "; --per-commit: a range refused for its size (rdd-start exit 16) is reviewed one first-parent commit at a time against its parent " +
		"(at most 60; HEAD moved and restored; exit 27 when it cannot be walked)"
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--dry-run"}, plan("NOT given (the envelope is printed, exit 15)", "none", "flock'd run-all.sh -j 4 --prove-teeth", "")},
		{[]string{"--dry-run", "--per-commit"}, plan("NOT given (the envelope is printed, exit 15)", "none", "flock'd run-all.sh -j 4 --prove-teeth", perCommit)},
		{[]string{"--dry-run", "--per-commit", "--consent", "granted", "--size-check", "true", "--no-gate"}, plan("granted", "true", "skipped", perCommit)},
	} {
		r := f.run(append(append([]string{"--state-dir", st}, tc.args...), w.Wt, "7", "b"))
		if r.rc != 0 || r.out != tc.want || len(f.starts) != 0 || len(f.calls) != 0 {
			t.Errorf("%v: %+v\nwant\n%s", tc.args, r, tc.want)
		}
	}
}

func TestHelpNamesPerCommitAndItsState(t *testing.T) {
	var opt, row string
	for _, l := range strings.Split(help, "\n") {
		if strings.HasPrefix(l, "#   --per-commit ") {
			opt = l
		}
		if strings.HasPrefix(l, "#   rdd-chain-not-walkable ") {
			row = l
		}
	}
	if !strings.Contains(opt, "first-parent commit") || !strings.Contains(opt, "rdd-too-large") {
		t.Errorf("help has no --per-commit option line: %q", opt)
	}
	if f := strings.Fields(row); len(f) < 4 || f[2] != "27" || !strings.Contains(row, "main worktree") {
		t.Errorf("help has no `rdd-chain-not-walkable 27` row: %q", row)
	}
}
