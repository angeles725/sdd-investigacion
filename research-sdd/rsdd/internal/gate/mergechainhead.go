package gate

import (
	"fmt"
	"os"
	"sync"
	"syscall"
)

// A commit-chain walk moves only the HEAD pointer of the checked-out linked worktree (`git update-ref --no-deref
// HEAD <commit>`: no file, index or branch changes; assess runs --committed-only), because a review's authority is
// bound to the worktree it ran in. The original form is recorded first and put back on every exit path.

const chainMoveMsg = "rsdd-merge-gate-commit-chain-walk"

// headForm is how HEAD stood before the walk: attached to ref, or detached (ref == "") at sha.
type headForm struct{ ref, sha string }

func (h headForm) name() string {
	if h.ref == "" {
		return "detached"
	}
	return h.ref
}

// byHand is the command that restores the form manually.
func (h headForm) byHand(cwd string) string {
	if h.ref == "" {
		return "git -C " + cwd + " update-ref --no-deref HEAD " + h.sha
	}
	return "git -C " + cwd + " symbolic-ref HEAD " + h.ref
}

// chainWalk is the state shared by the walk and its signal handler.
type chainWalk struct {
	g    *mergeGate
	orig headForm

	mu         sync.Mutex
	moved      bool   // HEAD was (or may have been) changed
	restored   bool   // restore ran; restoreWhy is its verdict
	restoreWhy string // "" = HEAD is back as recorded
	sig        string // the signal that interrupted the walk
}

// readForm reads HEAD's current form and commit.
func (w *chainWalk) readForm() (headForm, bool) {
	g := w.g
	c := g.r.Git(g.cwd, "symbolic-ref", "-q", "HEAD")
	if c.RC != 0 && c.RC != 1 {
		return headForm{}, false
	}
	sha, ok := g.git("rev-parse", "--verify", "HEAD")
	if !ok {
		return headForm{}, false
	}
	h := headForm{sha: sha}
	if c.RC == 0 {
		h.ref = cmdSub(string(c.Stdout))
	}
	return h, true
}

// move points HEAD at sha without touching anything else. It reports false when the walk was interrupted or git
// refused.
func (w *chainWalk) move(sha string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.sig != "" || w.restored {
		return false
	}
	w.moved = true
	return w.g.r.Git(w.g.cwd, "update-ref", "-m", chainMoveMsg, "--no-deref", "HEAD", sha).RC == 0
}

// restore puts the recorded form back and verifies it (form and commit equal to the record and to the pinned
// head). It runs once; later calls return the same verdict. A walk that never moved HEAD has nothing to restore.
func (w *chainWalk) restore() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.restored {
		return w.restoreWhy
	}
	w.restored = true
	if !w.moved {
		return ""
	}
	g := w.g
	cmd := []string{"symbolic-ref", "HEAD", w.orig.ref}
	if w.orig.ref == "" {
		cmd = []string{"update-ref", "-m", chainMoveMsg, "--no-deref", "HEAD", w.orig.sha}
	}
	ok := g.r.Git(g.cwd, cmd...).RC == 0
	if ok {
		now, read := w.readForm()
		ok = read && now == w.orig && now.sha == g.head
	}
	if !ok {
		w.restoreWhy = fmt.Sprintf("head-restore-failed (original %s %s) — restore by hand: %s", w.orig.name(), w.orig.sha, w.orig.byHand(g.cwd))
	}
	return w.restoreWhy
}

// signalled is the interrupting signal's name, "" when none arrived.
func (w *chainWalk) signalled() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.sig
}

// watch restores HEAD and ends the process when INT or TERM arrives mid-walk: the assess child may be blocking
// the walk, so the restore cannot wait for it.
func (w *chainWalk) watch(ch <-chan os.Signal, done <-chan struct{}) {
	select {
	case s := <-ch:
		name, code := "SIGTERM", 143
		if s == syscall.SIGINT {
			name, code = "SIGINT", 130
		}
		w.mu.Lock()
		w.sig = name
		w.mu.Unlock()
		fmt.Fprintf(w.g.s.Err, "merge-gate: interrupted (%s): restoring HEAD to %s\n", name, w.orig.name())
		w.restore()
		w.g.r.Exit(code)
	case <-done:
	}
}

// chainSubject is a commit subject as one bounded printable line: control characters become spaces, at most 72 runes.
func chainSubject(s string) string {
	r := []rune(s)
	for i, c := range r {
		if c < 0x20 || c == 0x7f || (c >= 0x80 && c < 0xa0) {
			r[i] = ' '
		}
	}
	if len(r) > 72 {
		r = r[:72]
	}
	return string(r)
}
