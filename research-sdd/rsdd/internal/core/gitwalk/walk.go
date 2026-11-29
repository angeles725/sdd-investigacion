// Package gitwalk is what a walk over the first-parent commits of a range shares (kit issues #2506, #2948): the
// merge gate and the pr-pipeline both review a large change one commit at a time, and a review's authority is bound
// to the worktree it ran in (#2213). A walk therefore moves only the HEAD pointer of the checked-out linked worktree
// (`git update-ref --no-deref HEAD <commit>`: no file, index or branch changes), records the original form first and
// puts it back on every exit path, under a lock in the worktree's own git directory so two walks never overlap.
package gitwalk

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"syscall"
)

// Result is one finished git command: its exit code (124 timed out, 127 not runnable) and standard output.
type Result struct {
	RC  int
	Out string
}

// Git is `git -C dir args...`.
type Git func(dir string, args ...string) Result

// Form is how HEAD stands: attached to Ref, or detached (Ref == "") at Sha.
type Form struct{ Ref, Sha string }

// Name is the ref, or "detached".
func (f Form) Name() string {
	if f.Ref == "" {
		return "detached"
	}
	return f.Ref
}

// ByHand is the command that puts the form back manually.
func (f Form) ByHand(dir string) string {
	if f.Ref == "" {
		return "git -C " + dir + " update-ref --no-deref HEAD " + f.Sha
	}
	return "git -C " + dir + " symbolic-ref HEAD " + f.Ref
}

// ReadForm reads HEAD's current form and commit. It is false when git cannot say (a symbolic-ref exit other than 0
// attached and 1 detached is not a form).
func ReadForm(git Git, dir string) (Form, bool) {
	c := git(dir, "symbolic-ref", "-q", "HEAD")
	if c.RC != 0 && c.RC != 1 {
		return Form{}, false
	}
	s := git(dir, "rev-parse", "--verify", "HEAD")
	if s.RC != 0 {
		return Form{}, false
	}
	f := Form{Sha: strings.TrimRight(s.Out, "\n")}
	if c.RC == 0 {
		f.Ref = strings.TrimRight(c.Out, "\n")
	}
	return f, true
}

// Walk is the HEAD-pointer state shared by a walk and its signal handler. The caller sets the exported fields.
type Walk struct {
	Git    Git
	Dir    string // the linked worktree
	Orig   Form   // how HEAD stood before the first move
	Pinned string // the commit HEAD must read as after the restore
	Msg    string // the reflog message of every move
	Tool   string // names the caller in the interrupt notice
	Err    io.Writer
	Exit   func(int) // ends the process once the handler has restored HEAD

	mu         sync.Mutex
	moved      bool   // HEAD was (or may have been) changed
	restored   bool   // restore ran; restoreWhy is its verdict
	restoreWhy string // "" = HEAD is back as recorded
	sig        string // the signal that interrupted the walk
}

// Move points HEAD at sha without touching anything else. It reports false when the walk was interrupted or git
// refused.
func (w *Walk) Move(sha string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.sig != "" || w.restored {
		return false
	}
	w.moved = true
	return w.Git(w.Dir, "update-ref", "-m", w.Msg, "--no-deref", "HEAD", sha).RC == 0
}

// Head is the commit HEAD reads as now, "" when git cannot say.
func (w *Walk) Head() string {
	s := w.Git(w.Dir, "rev-parse", "--verify", "HEAD")
	if s.RC != 0 {
		return ""
	}
	return strings.TrimRight(s.Out, "\n")
}

// Restore puts the recorded form back and verifies it (form and commit equal to the record and to the pinned
// head). It runs once; later calls return the same verdict. A walk that never moved HEAD has nothing to restore.
func (w *Walk) Restore() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.restored {
		return w.restoreWhy
	}
	w.restored = true
	if !w.moved {
		return ""
	}
	cmd := []string{"symbolic-ref", "HEAD", w.Orig.Ref}
	if w.Orig.Ref == "" {
		cmd = []string{"update-ref", "-m", w.Msg, "--no-deref", "HEAD", w.Orig.Sha}
	}
	ok := w.Git(w.Dir, cmd...).RC == 0
	if ok {
		now, read := ReadForm(w.Git, w.Dir)
		ok = read && now == w.Orig && now.Sha == w.Pinned
	}
	if !ok {
		w.restoreWhy = fmt.Sprintf("head-restore-failed (original %s %s) — restore by hand: %s", w.Orig.Name(), w.Orig.Sha, w.Orig.ByHand(w.Dir))
	}
	return w.restoreWhy
}

// Signalled is the interrupting signal's name, "" when none arrived.
func (w *Walk) Signalled() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.sig
}

// Watch restores HEAD and ends the process when INT or TERM arrives mid-walk: the child that is blocking the walk
// cannot be waited for. It returns when done is closed.
func (w *Walk) Watch(ch <-chan os.Signal, done <-chan struct{}) {
	select {
	case s := <-ch:
		name, code := "SIGTERM", 143
		if s == syscall.SIGINT {
			name, code = "SIGINT", 130
		}
		w.mu.Lock()
		w.sig = name
		w.mu.Unlock()
		fmt.Fprintf(w.Err, "%s: interrupted (%s): restoring HEAD to %s\n", w.Tool, name, w.Orig.Name())
		w.Restore()
		w.Exit(code)
	case <-done:
	}
}

// Begin installs the INT/TERM watcher. The returned func ends the walk's hold on the process: it restores HEAD (a
// panic still puts it back; a restore that already ran is not repeated) and removes the handler. Call it with defer.
func (w *Walk) Begin(env Env) (end func()) {
	ch, stop := env.Signals()
	done := make(chan struct{})
	go w.Watch(ch, done)
	return func() {
		w.Restore()
		close(done)
		stop()
	}
}
