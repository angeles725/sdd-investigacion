package prpipeline

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/cli"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/gitwalk"
	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/testkit/kitworld"
)

// fakeRepo is the git, the lock, the signals and the review steps of one per-commit walk: a linked worktree on branch
// lane whose HEAD is a model, so a test sees exactly where HEAD stood when each step ran. Everything it does is also
// appended to the world's calls.log, so the order against the pipeline's own calls (RUNALL, gh) is visible.
type fakeRepo struct {
	t      *testing.T
	w      *kitworld.World
	shas   []string // the lane's commits, oldest first: "aaaaaaaa...", "bbbbbbbb...", ...
	parent []string // the parents field of `git log` per commit (first parent first)
	mb     string

	head, sym string
	main      bool // the worktree is the main one
	staged    int  // exit of `git diff --cached --quiet`
	headReads []string
	fail      map[string]gitwalk.Result // an answer by command prefix
	moves     []string
	calls     []string

	startRC, driveRC map[string]int // by the HEAD the step finds (a commit's 40-character id)
	wholeRC          int            // rdd-start of the whole range (HEAD at the tip)
	afterStart       func(f *fakeRepo, i int)
	starts, drives   []stepSeen

	lockHeld bool
	lockErr  error
	locks    []string
	released int
	sigs     chan os.Signal
	mu       sync.Mutex
	exits    []int
}

// stepSeen is what rdd-start or rdd-drive found when it ran.
type stepSeen struct{ head, base, doc string }

func newFakeRepo(t *testing.T, w *kitworld.World, n int) *fakeRepo {
	f := &fakeRepo{t: t, w: w, mb: strings.Repeat("9", 40), fail: map[string]gitwalk.Result{}, wholeRC: 16,
		startRC: map[string]int{}, driveRC: map[string]int{}, sigs: make(chan os.Signal, 1)}
	prev := f.mb
	for i := 0; i < n; i++ {
		sha := strings.Repeat(string(rune('a'+i%26)), 40)
		f.shas = append(f.shas, sha)
		f.parent = append(f.parent, prev)
		prev = sha
	}
	f.head, f.sym = prev, "refs/heads/lane"
	return f
}

func (f *fakeRepo) tip() string { return f.shas[len(f.shas)-1] }

func (f *fakeRepo) note(format string, a ...any) {
	fh, err := os.OpenFile(f.w.State+"/calls.log", os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		f.t.Fatal(err)
	}
	defer fh.Close()
	fmt.Fprintf(fh, format+"\n", a...)
}

func (f *fakeRepo) Git(dir string, args ...string) gitwalk.Result {
	key := strings.Join(args, " ")
	f.calls = append(f.calls, key)
	for p, r := range f.fail {
		if strings.HasPrefix(key, p) {
			return r
		}
	}
	switch {
	case key == "rev-parse --verify HEAD":
		if len(f.headReads) > 0 {
			h := f.headReads[0]
			f.headReads = f.headReads[1:]
			return gitwalk.Result{Out: h + "\n"}
		}
		return gitwalk.Result{Out: f.head + "\n"}
	case strings.HasPrefix(key, "merge-base "):
		return gitwalk.Result{Out: f.mb + "\n"}
	case key == "symbolic-ref -q HEAD":
		if f.sym == "" {
			return gitwalk.Result{RC: 1}
		}
		return gitwalk.Result{Out: f.sym + "\n"}
	case strings.HasPrefix(key, "rev-parse --path-format=absolute"):
		if f.main {
			return gitwalk.Result{Out: "/r/.git\n/r/.git\n"}
		}
		return gitwalk.Result{Out: "/r/.git/worktrees/lane\n/r/.git\n"}
	case key == "diff --cached --quiet":
		return gitwalk.Result{RC: f.staged}
	case strings.HasPrefix(key, "log --first-parent"):
		var b strings.Builder
		for i, sha := range f.shas {
			fmt.Fprintf(&b, "%s\t%s\tstep %d\n", sha, f.parent[i], i+1)
		}
		return gitwalk.Result{Out: b.String()}
	case strings.HasPrefix(key, "update-ref -m "):
		f.head, f.sym = args[len(args)-1], ""
		f.moves = append(f.moves, key)
		f.note("WALK move %s", f.head[:8])
	case strings.HasPrefix(key, "symbolic-ref HEAD "):
		f.head, f.sym = f.tip(), args[2]
		f.note("WALK restore %s", f.sym)
	}
	return gitwalk.Result{}
}

func (f *fakeRepo) Lock(path string) (func(), bool, error) {
	f.locks = append(f.locks, path)
	if f.lockErr != nil {
		return nil, false, f.lockErr
	}
	if f.lockHeld {
		return nil, false, nil
	}
	return func() { f.released++ }, true, nil
}

func (f *fakeRepo) Signals() (<-chan os.Signal, func()) { return f.sigs, func() {} }

func (f *fakeRepo) Exit(code int) {
	f.mu.Lock()
	f.exits = append(f.exits, code)
	f.mu.Unlock()
}

func (f *fakeRepo) exitCodes() []int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]int(nil), f.exits...)
}

// restored is HEAD back on lane at the tip.
func (f *fakeRepo) restored() bool { return f.sym == "refs/heads/lane" && f.head == f.tip() }

func (f *fakeRepo) seen(args []string) stepSeen {
	return stepSeen{head: f.head, base: args[1], doc: args[len(args)-1]}
}

func (f *fakeRepo) start(args []string, s cli.Stdio) int {
	f.note("RDDSTART head=%s %s", f.head[:8], strings.Join(args, " "))
	st := f.seen(args)
	f.starts = append(f.starts, st)
	fmt.Fprintf(s.Out, "kit-rdd-start: stub head=%s base=%s\n", st.head[:8], st.base)
	if st.base == "origin/main" {
		return f.wholeRC
	}
	rc := f.startRC[st.head]
	if f.afterStart != nil {
		f.afterStart(f, len(f.starts)-1)
	}
	return rc
}

func (f *fakeRepo) drive(args []string, s cli.Stdio) int {
	f.note("RDDDRIVE head=%s %s", f.head[:8], strings.Join(args, " "))
	f.drives = append(f.drives, stepSeen{head: f.head, doc: args[1]})
	fmt.Fprintf(s.Out, "RUN drive\nacknowledged %s\n", f.head[:8])
	return f.driveRC[f.head]
}

// run is the pipeline against this fake, with the gate left to run-all's stub.
func (f *fakeRepo) run(args []string, extra ...string) result {
	f.t.Helper()
	happy(f.w)
	s, o, e := f.w.Stdio(f.w.Wt, append([]string{prepare(f.t, f.w)}, extra...)...)
	rc := run(args, s, deps{start: f.start, drive: f.drive, sleep: func(time.Duration) {}, walk: walkDeps{env: f, git: f.Git}})
	return result{o.String(), e.String(), rc}
}
