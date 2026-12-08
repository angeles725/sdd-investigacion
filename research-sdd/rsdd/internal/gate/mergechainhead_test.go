package gate

import (
	"errors"
	"strings"
	"syscall"
	"testing"
)

const cwHand = "git -C /repo symbolic-ref HEAD " + cwBranch

func TestChainHeadMovedDuringTheWalkDegrades(t *testing.T) {
	sc := newChain(t, 3)
	other := strings.Repeat("7", 40)
	sc.afterAssess = func(c *chainScn, i int) {
		if i == 1 {
			c.head, c.sym = other, ""
		}
	}
	out, errOut, rc := sc.run(mgArgs()...)
	why := "HEAD moved during the commit-chain walk (" + cwSha(2, 3) + " -> " + other + "); rerun"
	if out != cwOut("degraded: "+why) || errOut != "DEGRADED: "+why+"\n" || rc != 3 {
		t.Fatalf("out=%q err=%q rc=%d", out, errOut, rc)
	}
	if len(sc.assessAt) != 2 || !sc.restored() {
		t.Fatalf("assessed %d, restored %v (the original form is put back even after a foreign move)", len(sc.assessAt), sc.restored())
	}
}

func TestChainHeadUnreadableAfterAStepDegrades(t *testing.T) {
	sc := newChain(t, 2)
	sc.afterAssess = func(c *chainScn, i int) {
		c.headFailOnce = true
	}
	out, _, rc := sc.run(mgArgs()...)
	if rc != 3 || !strings.Contains(out, "degraded: HEAD moved during the commit-chain walk ("+cwSha(1, 2)+" -> unknown); rerun") {
		t.Fatalf("out=%q rc=%d", out, rc)
	}
}

func TestChainHeadMovedBeforeTheWalkDegrades(t *testing.T) {
	sc := newChain(t, 2)
	other := strings.Repeat("7", 40)
	sc.headReads = []string{hHead, hHead, other} // the pinned head, the read after the whole-range assess, the walk's own
	out, errOut, rc := sc.run(mgArgs()...)
	why := "HEAD moved before the commit-chain walk (" + hHead + " -> " + other + "); rerun"
	if out != cwOut("degraded: "+why) || errOut != "DEGRADED: "+why+"\n" || rc != 3 {
		t.Fatalf("out=%q err=%q rc=%d", out, errOut, rc)
	}
	if len(sc.moves) != 0 || len(sc.lockPaths) != 0 {
		t.Fatalf("nothing moves or locks before the check: moves=%v locks=%v", sc.moves, sc.lockPaths)
	}
}

func TestChainRestoresTheDetachedForm(t *testing.T) {
	sc := newChain(t, 2)
	sc.sym = ""
	out, _, rc := sc.run(mgArgs()...)
	if rc != 0 || !strings.Contains(out, "allow: commit_chain_reviewed") {
		t.Fatalf("out=%q rc=%d", out, rc)
	}
	last := ""
	if len(sc.moves) > 0 {
		last = sc.moves[len(sc.moves)-1]
	}
	if last != "update-ref --no-deref HEAD "+hHead || sc.head != hHead || sc.sym != "" {
		t.Fatalf("last move %q, HEAD %s on %q: the detached form is restored as it was", last, sc.head, sc.sym)
	}
	if strings.Contains(strings.Join(sc.moves, "|"), "symbolic-ref") {
		t.Fatalf("a detached HEAD never becomes symbolic: %v", sc.moves)
	}
}

func TestChainRestoreFailureNeverAllows(t *testing.T) {
	cases := []struct {
		name   string
		setup  func(c *chainScn)
		why    string
		detach bool
	}{
		{"restore command fails", func(c *chainScn) { c.failGit["symbolic-ref HEAD "] = failWith(128, "fatal") },
			"head-restore-failed (original " + cwBranch + " " + hHead + ") — restore by hand: " + cwHand, false},
		{"restored to another commit", func(c *chainScn) { c.restoreSkew = strings.Repeat("5", 40) },
			"head-restore-failed (original " + cwBranch + " " + hHead + ") — restore by hand: " + cwHand, false},
		{"restored but detached", func(c *chainScn) { c.restoreDetaches = true },
			"head-restore-failed (original " + cwBranch + " " + hHead + ") — restore by hand: " + cwHand, false},
		{"detached original not restored", func(c *chainScn) { c.failGit["update-ref -m "] = failWith(128, "fatal") },
			"head-restore-failed (original detached " + hHead + ") — restore by hand: git -C /repo update-ref --no-deref HEAD " + hHead, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sc := newChain(t, 2)
			if tc.detach {
				sc.sym = ""
			}
			tc.setup(sc)
			out, errOut, rc := sc.run(mgArgs()...)
			if out != cwOut("degraded: "+tc.why) || errOut != "DEGRADED: "+tc.why+"\n" || rc != 3 {
				t.Fatalf("out=%q err=%q rc=%d", out, errOut, rc)
			}
		})
	}
}

func TestChainRestoreFailureWinsOverARefusal(t *testing.T) {
	sc := newChain(t, 2)
	sc.steps[cwSha(1, 2)] = okOut(assessJSON("true", "high_risk"))
	sc.failGit["symbolic-ref HEAD "] = failWith(128, "fatal")
	out, _, rc := sc.run(mgArgs()...)
	if rc != 3 || !strings.Contains(out, "degraded: head-restore-failed (original "+cwBranch+" "+hHead+")") {
		t.Fatalf("out=%q rc=%d", out, rc)
	}
}

func TestChainMoveFailureDegradesAndRestores(t *testing.T) {
	sc := newChain(t, 2)
	sc.failGit["update-ref -m "] = failWith(128, "fatal: cannot lock ref")
	out, errOut, rc := sc.run(mgArgs()...)
	why := "cannot move HEAD to commit " + cwSha(1, 2) + " (git update-ref failed)"
	if out != cwOut("degraded: "+why) || errOut != "DEGRADED: "+why+"\n" || rc != 3 {
		t.Fatalf("out=%q err=%q rc=%d", out, errOut, rc)
	}
	if len(sc.assessAt) != 0 || !sc.restored() || sc.released != 1 {
		t.Fatalf("assessed %d, restored %v, released %d", len(sc.assessAt), sc.restored(), sc.released)
	}
}

func TestChainLock(t *testing.T) {
	t.Run("held by another walk", func(t *testing.T) {
		sc := newChain(t, 3)
		sc.lockHeld = true
		out, errOut, rc := sc.run(mgArgs()...)
		why := "walk-locked (another merge-gate commit-chain walk holds " + cwLock + ")"
		if out != cwOut("degraded: "+why) || errOut != "DEGRADED: "+why+"\n" || rc != 3 {
			t.Fatalf("out=%q err=%q rc=%d", out, errOut, rc)
		}
		if len(sc.moves) != 0 || len(sc.assessAt) != 0 {
			t.Fatalf("moves=%v assessed=%v", sc.moves, sc.assessAt)
		}
	})
	t.Run("cannot be created", func(t *testing.T) {
		sc := newChain(t, 3)
		sc.lockErr = errors.New("permission denied")
		out, _, rc := sc.run(mgArgs()...)
		why := "cannot take the walk lock " + cwLock + ": permission denied"
		if out != cwOut("degraded: "+why) || rc != 3 || len(sc.moves) != 0 {
			t.Fatalf("out=%q rc=%d moves=%v", out, rc, sc.moves)
		}
	})
}

func TestChainRepositoryQuestionsDegrade(t *testing.T) {
	cases := []struct{ name, prefix, why string }{
		{"list", "log --first-parent", "cannot list the first-parent commits of " + hBase + ".." + hHead},
		{"git dirs", "rev-parse --path-format=absolute", "cannot read the git directories of /repo"},
		{"index", "diff --cached --quiet", "cannot read the index state of /repo"},
		{"HEAD form", "symbolic-ref -q HEAD", "cannot read the HEAD form of /repo"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sc := newChain(t, 3)
			rc0 := 128
			if tc.name == "HEAD form" {
				rc0 = 2 // 1 means detached
			}
			sc.failGit[tc.prefix] = failWith(rc0, "fatal")
			out, errOut, rc := sc.run(mgArgs()...)
			if out != cwOut("degraded: "+tc.why) || errOut != "DEGRADED: "+tc.why+"\n" || rc != 3 || len(sc.moves) != 0 {
				t.Fatalf("out=%q err=%q rc=%d moves=%v", out, errOut, rc, sc.moves)
			}
		})
	}
	t.Run("an empty list is not a clean walk", func(t *testing.T) {
		sc := newChain(t, 3)
		sc.failGit["log --first-parent"] = okOut("")
		out, _, rc := sc.run(mgArgs()...)
		if rc != 3 || !strings.Contains(out, "degraded: cannot list the first-parent commits of ") {
			t.Fatalf("out=%q rc=%d", out, rc)
		}
	})
	t.Run("a commit without a parent", func(t *testing.T) {
		sc := newChain(t, 3)
		sc.commits[0].parents = ""
		out, _, rc := sc.run(mgArgs()...)
		if rc != 3 || !strings.Contains(out, "degraded: commit "+cwSha(1, 3)+" has no parent in "+hBase+".."+hHead) {
			t.Fatalf("out=%q rc=%d", out, rc)
		}
	})
}

func TestChainInterrupt(t *testing.T) {
	cases := []struct {
		sig  syscall.Signal
		name string
		code int
	}{{syscall.SIGINT, "SIGINT", 130}, {syscall.SIGTERM, "SIGTERM", 143}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sc := newChain(t, 3)
			sc.afterAssess = func(c *chainScn, i int) {
				if i == 1 {
					c.signal(tc.sig)
				}
			}
			out, errOut, rc := sc.run(mgArgs()...)
			if got := sc.exitCodes(); len(got) != 1 || got[0] != tc.code {
				t.Fatalf("exit codes %v, want [%d]", got, tc.code)
			}
			if !sc.restored() {
				t.Fatalf("HEAD = %s on %q: the handler restores before it exits", sc.head, sc.sym)
			}
			why := "interrupted (" + tc.name + ") during the commit-chain walk; HEAD restored"
			if strings.Contains(out, "allow:") || out != cwOut("degraded: "+why) || !strings.Contains(errOut, "merge-gate: interrupted ("+tc.name+"): restoring HEAD to "+cwBranch+"\n") || rc != 3 {
				t.Fatalf("out=%q err=%q rc=%d", out, errOut, rc)
			}
			if len(sc.assessAt) != 2 {
				t.Fatalf("no step runs after the signal: %d", len(sc.assessAt))
			}
		})
	}
}
