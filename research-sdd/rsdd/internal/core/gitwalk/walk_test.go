package gitwalk

import (
	"bytes"
	"os"
	"strings"
	"syscall"
	"testing"
)

const testMsg = "rsdd-test-walk"

func newWalk(t *testing.T, r *repo, g Git) *Walk {
	t.Helper()
	orig, ok := ReadForm(g, r.wt)
	if !ok {
		t.Fatal("cannot read the HEAD form")
	}
	return &Walk{Git: g, Dir: r.wt, Orig: orig, Pinned: r.tip(), Msg: testMsg, Tool: "walker", Err: &bytes.Buffer{}, Exit: func(int) {}}
}

func TestReadFormAttachedAndDetached(t *testing.T) {
	r := newRepo(t, 2)
	f, ok := ReadForm(git, r.wt)
	if !ok || f != (Form{Ref: "refs/heads/lane", Sha: r.tip()}) || f.Name() != "refs/heads/lane" {
		t.Fatalf("attached: %+v %v", f, ok)
	}
	run(t, r.wt, "update-ref", "--no-deref", "HEAD", r.shas[0])
	f, ok = ReadForm(git, r.wt)
	if !ok || f != (Form{Sha: r.shas[0]}) || f.Name() != "detached" {
		t.Fatalf("detached: %+v %v", f, ok)
	}
	if _, ok := ReadForm(git, t.TempDir()); ok {
		t.Fatal("outside a repository the form is unreadable, not detached")
	}
}

func TestFormByHand(t *testing.T) {
	if got := (Form{Ref: "refs/heads/lane", Sha: "abc"}).ByHand("/wt"); got != "git -C /wt symbolic-ref HEAD refs/heads/lane" {
		t.Errorf("attached: %q", got)
	}
	if got := (Form{Sha: "abc"}).ByHand("/wt"); got != "git -C /wt update-ref --no-deref HEAD abc" {
		t.Errorf("detached: %q", got)
	}
}

func TestMoveTouchesOnlyTheHeadPointer(t *testing.T) {
	r := newRepo(t, 3)
	w := newWalk(t, r, git)
	index := run(t, r.wt, "ls-files", "-s")
	if !w.Move(r.shas[0]) {
		t.Fatal("Move refused")
	}
	if got := run(t, r.wt, "rev-parse", "HEAD"); got != r.shas[0] {
		t.Errorf("HEAD = %s, want %s", got, r.shas[0])
	}
	if git(r.wt, "symbolic-ref", "-q", "HEAD").RC != 1 {
		t.Error("HEAD stays attached: the pointer was not moved with --no-deref")
	}
	if got := run(t, r.wt, "rev-parse", "refs/heads/lane"); got != r.tip() {
		t.Errorf("the branch moved to %s", got)
	}
	if got := run(t, r.wt, "reflog", "-1", "--format=%gs"); got != testMsg {
		t.Errorf("reflog message %q, want %q", got, testMsg)
	}
	if got := run(t, r.wt, "ls-files", "-s"); got != index {
		t.Errorf("the index changed: %q -> %q", index, got)
	}
	if got := run(t, r.wt, "diff", "--name-only"); got != "" {
		t.Errorf("files changed: %q", got)
	}
	if w.Head() != r.shas[0] {
		t.Errorf("Head() = %q", w.Head())
	}
}

func TestRestoreBringsBackEachForm(t *testing.T) {
	for _, detached := range []bool{false, true} {
		r := newRepo(t, 3)
		if detached {
			run(t, r.wt, "update-ref", "--no-deref", "HEAD", r.tip())
		}
		w := newWalk(t, r, git)
		want := w.Orig
		if !w.Move(r.shas[0]) || !w.Move(r.shas[1]) {
			t.Fatal("Move refused")
		}
		if why := w.Restore(); why != "" {
			t.Fatalf("detached=%v: restore: %s", detached, why)
		}
		if got, _ := ReadForm(git, r.wt); got != want {
			t.Errorf("detached=%v: form %+v, want %+v", detached, got, want)
		}
		if detached && git(r.wt, "symbolic-ref", "-q", "HEAD").RC != 1 {
			t.Error("a detached HEAD never becomes symbolic")
		}
	}
}

func TestRestoreIsOnceAndNoopWithoutAMove(t *testing.T) {
	r := newRepo(t, 2)
	c := &counting{}
	w := newWalk(t, r, c.git)
	n := len(c.calls)
	if why := w.Restore(); why != "" || len(c.calls) != n {
		t.Fatalf("a walk that never moved HEAD restores nothing: %q, %d new calls", why, len(c.calls)-n)
	}
	r2 := newRepo(t, 2)
	c2 := &counting{}
	w2 := newWalk(t, r2, c2.git)
	w2.Move(r2.shas[0])
	w2.Restore()
	n = len(c2.calls)
	if w2.Restore() != "" || len(c2.calls) != n {
		t.Fatalf("a second restore runs git again: %v", c2.calls[n:])
	}
	if w2.Move(r2.shas[1]) || len(c2.calls) != n {
		t.Fatalf("no move after the restore: %v", c2.calls[n:])
	}
}

func TestRestoreFailureSaysHowToDoItByHand(t *testing.T) {
	cases := []struct {
		name     string
		detached bool
		fail     string
		want     string
	}{
		{"attached", false, "symbolic-ref HEAD", "head-restore-failed (original refs/heads/lane SHA) — restore by hand: git -C WT symbolic-ref HEAD refs/heads/lane"},
		{"detached", true, "update-ref -m " + testMsg + " --no-deref HEAD SHA", "head-restore-failed (original detached SHA) — restore by hand: git -C WT update-ref --no-deref HEAD SHA"},
	}
	for _, tc := range cases {
		r := newRepo(t, 2)
		if tc.detached {
			run(t, r.wt, "update-ref", "--no-deref", "HEAD", r.tip())
		}
		repl := strings.NewReplacer("SHA", r.tip(), "WT", r.wt)
		c := &counting{}
		w := newWalk(t, r, c.git)
		w.Move(r.shas[0])
		c.fail = map[string]Result{repl.Replace(tc.fail): {RC: 128}}
		if got := w.Restore(); got != repl.Replace(tc.want) {
			t.Errorf("%s: %q\nwant %q", tc.name, got, repl.Replace(tc.want))
		}
		if again := w.Restore(); again != repl.Replace(tc.want) {
			t.Errorf("%s: a later call returns the same verdict, got %q", tc.name, again)
		}
	}
}

func TestRestoreChecksTheRecordAndThePinnedHead(t *testing.T) {
	r := newRepo(t, 3)
	w := newWalk(t, r, git)
	w.Pinned = r.shas[0] // HEAD comes back as recorded but is not the commit the caller pinned
	w.Move(r.shas[1])
	if why := w.Restore(); !strings.HasPrefix(why, "head-restore-failed (original refs/heads/lane "+r.tip()+")") {
		t.Fatalf("restore verdict %q", why)
	}
}

func TestMoveFailsWhenGitRefuses(t *testing.T) {
	r := newRepo(t, 2)
	w := newWalk(t, r, git)
	if w.Move(strings.Repeat("1", 40)) {
		t.Fatal("moved HEAD to a commit that does not exist")
	}
}

func TestWatchRestoresAndEndsTheProcess(t *testing.T) {
	for _, tc := range []struct {
		sig  syscall.Signal
		name string
		code int
	}{{syscall.SIGINT, "SIGINT", 130}, {syscall.SIGTERM, "SIGTERM", 143}} {
		r := newRepo(t, 2)
		w := newWalk(t, r, git)
		var errOut bytes.Buffer
		var codes []int
		w.Err, w.Exit = &errOut, func(c int) { codes = append(codes, c) }
		w.Move(r.shas[0])
		ch := make(chan os.Signal, 1)
		ch <- tc.sig
		w.Watch(ch, make(chan struct{}))
		if len(codes) != 1 || codes[0] != tc.code || w.Signalled() != tc.name {
			t.Errorf("%s: exit codes %v, signalled %q", tc.name, codes, w.Signalled())
		}
		if want := "walker: interrupted (" + tc.name + "): restoring HEAD to refs/heads/lane\n"; errOut.String() != want {
			t.Errorf("%s: notice %q, want %q", tc.name, errOut.String(), want)
		}
		if got, _ := ReadForm(git, r.wt); got != w.Orig {
			t.Errorf("%s: HEAD %+v is not restored before the exit", tc.name, got)
		}
		if w.Move(r.shas[1]) {
			t.Errorf("%s: no move after a signal", tc.name)
		}
	}
}

func TestWatchReturnsWhenTheWalkIsDone(t *testing.T) {
	r := newRepo(t, 2)
	w := newWalk(t, r, git)
	exited := false
	w.Exit = func(int) { exited = true }
	done := make(chan struct{})
	close(done)
	w.Watch(make(chan os.Signal), done)
	if exited || w.Signalled() != "" {
		t.Fatal("a finished walk is not interrupted")
	}
}

func TestBeginRestoresAndStopsTheWatcher(t *testing.T) {
	r := newRepo(t, 2)
	w := newWalk(t, r, git)
	env := &fakeEnv{}
	end := w.Begin(env)
	w.Move(r.shas[0])
	end()
	if got, _ := ReadForm(git, r.wt); got != w.Orig || env.stopped != 1 {
		t.Fatalf("form %+v, stopped %d: end restores HEAD (a panic path too) and removes the handler", got, env.stopped)
	}
}
