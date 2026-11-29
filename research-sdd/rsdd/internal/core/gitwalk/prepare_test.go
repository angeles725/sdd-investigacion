package gitwalk

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func opts() Opts {
	return Opts{Tool: "walker", Runner: "the walker", Msg: testMsg, Err: &bytes.Buffer{}}
}

func TestPrepareAWalkableChain(t *testing.T) {
	r := newRepo(t, 3)
	c := &counting{}
	env := &fakeEnv{}
	ch, ref := Prepare(c.git, env, opts(), r.wt, r.mb, r.tip())
	if ref != nil || ch == nil {
		t.Fatalf("refused: %+v", ref)
	}
	if len(ch.Steps) != 3 || ch.Steps[0].Sha != r.shas[0] || ch.Steps[0].Parent != r.mb {
		t.Errorf("steps %+v", ch.Steps)
	}
	if len(env.paths) != 1 || !strings.HasSuffix(env.paths[0], "/.git/worktrees/lane/"+LockName) {
		t.Errorf("lock path %v: the lock lives in the worktree's own git directory", env.paths)
	}
	w := ch.Walk
	if w.Orig != (Form{Ref: "refs/heads/lane", Sha: r.tip()}) || w.Pinned != r.tip() || w.Dir != r.wt || w.Msg != testMsg || w.Tool != "walker" {
		t.Errorf("walk %+v", w)
	}
	if c.ran("update-ref") != 0 {
		t.Errorf("nothing moves while preparing: %v", c.calls)
	}
	ch.Release()
	if env.released != 1 {
		t.Errorf("released %d", env.released)
	}
}

func TestPrepareRefusals(t *testing.T) {
	longList := Result{Out: strings.Repeat(strings.Repeat("a", 40)+"\t"+strings.Repeat("b", 40)+"\ts\n", MaxChain+1)}
	r := newRepo(t, 3)
	other := r.shas[1] // a commit that exists, but not where HEAD is
	cases := []struct {
		name string
		fail map[string]Result
		head string
		want Refusal
	}{
		{"one commit", map[string]Result{"log --first-parent": {Out: strings.Repeat("a", 40) + "\t" + r.mb + "\tonly\n"}}, "", Refusal{Single, ""}},
		{"too long", map[string]Result{"log --first-parent": longList}, "", Refusal{Guard, "chain-too-long, more than 60 first-parent commits"}},
		{"git directories", map[string]Result{"rev-parse --path-format=absolute": {RC: 128}}, "", Refusal{Degraded, "cannot read the git directories of " + r.wt}},
		{"index", map[string]Result{"diff --cached --quiet": {RC: 128}}, "", Refusal{Degraded, "cannot read the index state of " + r.wt}},
		{"staged", map[string]Result{"diff --cached --quiet": {RC: 1}}, "", Refusal{Guard, "staged-changes, commit or unstage them"}},
		{"HEAD form", map[string]Result{"symbolic-ref -q HEAD": {RC: 2}}, "", Refusal{Degraded, "cannot read the HEAD form of " + r.wt}},
		{"list", map[string]Result{"log --first-parent": {RC: 128}}, "", Refusal{Degraded, "cannot list the first-parent commits of " + r.mb + ".." + r.tip()}},
		{"no parent", map[string]Result{"log --first-parent": {Out: strings.Repeat("a", 40) + "\t\tx\n" + strings.Repeat("c", 40) + "\t" + r.mb + "\ty\n"}}, "",
			Refusal{Degraded, "commit " + strings.Repeat("a", 40) + " has no parent in " + r.mb + ".." + r.tip()}},
		{"head moved", nil, other, Refusal{Degraded, "HEAD moved before the commit-chain walk (" + other + " -> " + r.tip() + "); rerun"}},
	}
	for _, tc := range cases {
		c := &counting{fail: tc.fail}
		env := &fakeEnv{}
		head := tc.head
		if head == "" {
			head = r.tip()
		}
		mb := r.mb
		ch, ref := Prepare(c.git, env, opts(), r.wt, mb, head)
		if ch != nil || ref == nil || *ref != tc.want {
			t.Errorf("%s: chain=%v ref=%+v, want %+v", tc.name, ch, ref, tc.want)
		}
		if len(env.paths) != 0 || c.ran("update-ref") != 0 {
			t.Errorf("%s: a refusal locks and moves nothing: locks %v, calls %v", tc.name, env.paths, c.calls)
		}
	}
}

func TestPrepareRefusesTheMainWorktree(t *testing.T) {
	r := newRepo(t, 0)
	for _, f := range []string{"a", "b"} {
		if err := writeFile(r.main+"/"+f, f); err != nil {
			t.Fatal(err)
		}
		run(t, r.main, "add", f)
		run(t, r.main, "commit", "-q", "-m", f)
	}
	tip := run(t, r.main, "rev-parse", "HEAD")
	ch, ref := Prepare(git, &fakeEnv{}, opts(), r.main, r.mb, tip)
	if ch != nil || ref == nil || *ref != (Refusal{Guard, "main-worktree, run the walker from a linked worktree"}) {
		t.Fatalf("chain=%v ref=%+v", ch, ref)
	}
}

func TestPrepareLockRefusals(t *testing.T) {
	r := newRepo(t, 3)
	var p string
	for name, tc := range map[string]struct {
		env  *fakeEnv
		want string
	}{
		"held": {&fakeEnv{held: true}, "walk-locked (another walker commit-chain walk holds LOCK)"},
		"err":  {&fakeEnv{lockErr: errors.New("permission denied")}, "cannot take the walk lock LOCK: permission denied"},
	} {
		c := &counting{}
		ch, ref := Prepare(c.git, tc.env, opts(), r.wt, r.mb, r.tip())
		if len(tc.env.paths) != 1 {
			t.Fatalf("%s: locks %v", name, tc.env.paths)
		}
		p = tc.env.paths[0]
		if want := strings.ReplaceAll(tc.want, "LOCK", p); ch != nil || ref == nil || *ref != (Refusal{Degraded, want}) {
			t.Errorf("%s: chain=%v ref=%+v, want %q", name, ch, ref, want)
		}
		if c.ran("update-ref") != 0 {
			t.Errorf("%s: moved HEAD: %v", name, c.calls)
		}
	}
}

// The bound is inclusive: 60 commits are walked, 61 are not.
func TestPrepareBoundIsInclusive(t *testing.T) {
	r := newRepo(t, 3)
	list := func(n int) Result {
		return Result{Out: strings.Repeat(strings.Repeat("a", 40)+"\t"+strings.Repeat("b", 40)+"\ts\n", n)}
	}
	c := &counting{fail: map[string]Result{"log --first-parent": list(MaxChain)}}
	if ch, ref := Prepare(c.git, &fakeEnv{}, opts(), r.wt, r.mb, r.tip()); ref != nil || len(ch.Steps) != MaxChain {
		t.Fatalf("%d commits: %+v", MaxChain, ref)
	}
	c = &counting{fail: map[string]Result{"log --first-parent": list(MaxChain + 1)}}
	if _, ref := Prepare(c.git, &fakeEnv{}, opts(), r.wt, r.mb, r.tip()); ref == nil || ref.Kind != Guard {
		t.Fatalf("%d commits: %+v", MaxChain+1, ref)
	}
}
