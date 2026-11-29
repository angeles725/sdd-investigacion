//go:build unix && !nodiff

package sweep

import (
	"os"
	"sync"
	"syscall"
	"testing"
	"time"
)

// The reproduction of kit issue #2943. The differentials run the frozen scripts of a world while the other
// parallel subtests fork; a script written (and still open for writing) at the instant of such a fork is
// inherited by the child, and the exec of that script then fails with ETXTBSY ("bad interpreter: Text file
// busy"). Every stager must therefore write under syscall.ForkLock (execfile): while a fork holds it, none may
// get as far as creating its file. Not parallel: it holds the process-wide lock for the length of the wait.
func TestStagedScriptsAreWrittenUnderTheForkLock(t *testing.T) {
	stagers := []struct {
		name  string
		files []string
		stage func(*world)
	}{
		{"audits", []string{"sweep-audits.sh", "sweep-audits-hook.sh"}, (*world).stageAudits},
		{"breakthroughs", []string{"sweep-breakthroughs.sh", "sweep-breakthroughs-hook.sh"}, (*world).stageBT},
		{"retros", []string{"sweep-retros.sh", "sweep-retros-hook.sh"}, (*world).stageLegacy},
		{"tools", []string{"sweep-tools.sh", "sweep-tools-hook.sh"}, (*world).stageTools},
		{"all", []string{"sweep-all.sh"}, (*world).stageAll},
		{"stub", []string{"verify-registry.sh"}, func(w *world) { w.stub("verify-registry.sh", "exit 0") }},
	}
	worlds := make([]*world, len(stagers))
	for i := range stagers {
		worlds[i] = newWorld(t)
	}
	var wg sync.WaitGroup
	syscall.ForkLock.Lock() // a fork in progress
	released := false
	release := func() {
		if !released {
			released = true
			syscall.ForkLock.Unlock()
		}
	}
	defer release()
	for i, s := range stagers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.stage(worlds[i])
		}()
	}
	time.Sleep(200 * time.Millisecond)
	for i, s := range stagers {
		for _, f := range s.files {
			if _, err := os.Stat(worlds[i].kit + "/toolbelt/" + f); err == nil {
				t.Errorf("%s: %s was created while a fork held syscall.ForkLock", s.name, f)
			}
		}
	}
	release()
	wg.Wait()
	for i, s := range stagers {
		for _, f := range s.files {
			if _, err := os.Stat(worlds[i].kit + "/toolbelt/" + f); err != nil {
				t.Errorf("%s: %s missing after the fork released the lock: %v", s.name, f, err)
			}
		}
	}
}
