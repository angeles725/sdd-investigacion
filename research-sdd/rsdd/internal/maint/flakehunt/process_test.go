package flakehunt

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

// What the differential test cannot see: how processes end. A signal, a suite that ignores TERM, a suite's
// background job, and the load workers are checked against the live process table, never by name-based kills.

// procs is the command lines (NUL-separated argv joined by spaces) of live processes ending with tail. Ending, not
// containing: a shell that was handed this very text on its command line must not match.
func procs(tail string) []string {
	var out []string
	dirs, _ := filepath.Glob("/proc/[0-9]*/cmdline")
	for _, d := range dirs {
		b, err := os.ReadFile(d)
		if err != nil {
			continue
		}
		if line := strings.TrimRight(strings.ReplaceAll(string(b), "\x00", " "), " "); strings.HasSuffix(line, tail) {
			out = append(out, line)
		}
	}
	return out
}

// until polls cond for up to limit.
func until(limit time.Duration, cond func() bool) bool {
	for end := time.Now().Add(limit); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if cond() {
			return true
		}
	}
	return cond()
}

// driven runs the command with a signal source the test owns and a short grace.
func driven(w *world, args []string, grace time.Duration) (sig chan os.Signal, done chan int) {
	sig, done = make(chan os.Signal, 4), make(chan int, 1)
	d := deps{pid: func() int { return 1 }, grace: grace, notify: func() (<-chan os.Signal, func()) { return sig, func() {} }}
	s, _, _ := w.stdio(w.cwd, w.env(false, nil))
	go func() { done <- run(args, s, d) }()
	return sig, done
}

func TestSignalStopsTheSuiteAndTheLoad(t *testing.T) {
	for _, tc := range []struct {
		name  string
		sig   syscall.Signal
		want  int
		sleep string
	}{{"term", syscall.SIGTERM, 143, "9.137"}, {"int", syscall.SIGINT, 130, "9.139"}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			w.fake("hang.test.sh", "exec sleep "+tc.sleep)
			out := w.out()
			sig, done := driven(w, []string{"--repo", w.repo, "--out", out, "--runs", "1", "--load", "2", "--load-timeout", "30", "--suite-timeout", "20", "--suite", "s/hang.test.sh"}, 500*time.Millisecond)
			tag := "kit-flake-hunt-load:" + out
			if !until(10*time.Second, func() bool { return len(procs(tag)) >= 2 && len(procs("sleep "+tc.sleep)) >= 1 }) {
				t.Fatalf("the load and the suite never both ran: %v / %v", procs(tag), procs("sleep "+tc.sleep))
			}
			t0 := time.Now()
			sig <- tc.sig
			rc := <-done
			if rc != tc.want {
				t.Errorf("exit %d, want %d", rc, tc.want)
			}
			if took := time.Since(t0); took > 3*time.Second {
				t.Errorf("the interrupted hunt took %v to exit (it waited for its children instead of stopping them)", took)
			}
			if left := procs(tag); len(left) > 0 {
				t.Errorf("load workers survived the interrupt: %v", left)
			}
			if left := procs("sleep " + tc.sleep); len(left) > 0 {
				t.Errorf("the suite survived the interrupt: %v", left)
			}
			if _, err := os.Stat(out + "/tmp/1-1"); err == nil {
				t.Errorf("the interrupted suite's TMPDIR was left behind")
			}
			if b, _ := os.ReadFile(out + "/results.tsv"); len(b) != 0 {
				t.Errorf("an interrupted suite was recorded: %q", b)
			}
		})
	}
}

func TestSignalBeforeTheFirstSuiteRunsNothing(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.standard()
	out := w.out()
	sig := make(chan os.Signal, 1)
	sig <- syscall.SIGTERM
	d := deps{pid: func() int { return 1 }, grace: time.Second, notify: func() (<-chan os.Signal, func()) { return sig, func() {} }}
	s, o, _ := w.stdio(w.cwd, w.env(false, nil))
	rc := run([]string{"--repo", w.repo, "--out", out, "--runs", "2", "--load", "0", "--suite", "s/stable.test.sh"}, s, d)
	if rc != 143 || o.Len() != 0 {
		t.Errorf("exit %d stdout %q, want 143 and nothing printed", rc, o.String())
	}
	if b, _ := os.ReadFile(out + "/results.tsv"); len(b) != 0 {
		t.Errorf("a suite ran after the signal: %q", b)
	}
}

// A suite that ignores TERM used to hang the hunt (timeout(1) sends TERM only): the group is KILLed after the grace.
func TestSuiteIgnoringTermIsKilledAfterTheGrace(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.fake("deaf.test.sh", `trap '' TERM; while :; do sleep 0.2; done`)
	out := w.out()
	s, o, _ := w.stdio(w.cwd, w.env(false, nil))
	t0 := time.Now()
	rc := run([]string{"--repo", w.repo, "--out", out, "--runs", "1", "--load", "0", "--suite-timeout", "1", "--suite", "s/deaf.test.sh"}, s,
		deps{pid: func() int { return 1 }, grace: 300 * time.Millisecond})
	if took := time.Since(t0); took > 8*time.Second {
		t.Errorf("the hunt took %v: the suite that ignores TERM was not killed", took)
	}
	if rc != 1 || !strings.Contains(o.String(), "broken: s/deaf.test.sh failed 1/1") {
		t.Errorf("exit %d stdout %q, want a TIMEOUT counted as a failure", rc, o.String())
	}
	if b, _ := os.ReadFile(out + "/results.tsv"); !strings.Contains(string(b), "\tTIMEOUT\t") {
		t.Errorf("results.tsv has no TIMEOUT row: %q", b)
	}
	if left := procs(w.repo + "/s/deaf.test.sh"); len(left) > 0 {
		t.Errorf("the suite survived: %v", left)
	}
}

// The bound stops the suite's whole group: its background job goes too (timeout(1) left it running).
func TestTimeoutStopsTheSuitesBackgroundJobs(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.fake("bg.test.sh", "sleep 8.771 & wait")
	s, _, _ := w.stdio(w.cwd, w.env(false, nil))
	rc := run([]string{"--repo", w.repo, "--out", w.out(), "--runs", "1", "--load", "0", "--suite-timeout", "1", "--suite", "s/bg.test.sh"}, s,
		deps{pid: func() int { return 1 }, grace: 300 * time.Millisecond})
	if rc != 1 {
		t.Errorf("exit %d, want 1", rc)
	}
	if !until(3*time.Second, func() bool { return len(procs("sleep 8.771")) == 0 }) {
		t.Errorf("the suite's background job survived the timeout: %v", procs("sleep 8.771"))
	}
}

// No load worker survives a normal exit, whatever the way out.
func TestNoWorkerSurvivesAnyWayOut(t *testing.T) {
	t.Parallel()
	for name, args := range map[string][]string{
		"clean":                  {"--suite", "s/stable.test.sh"},
		"findings":               {"--suite", "s/broken.test.sh"},
		"nothing":                {"--suite", "s/skip.test.sh"},
		"clean-with-file-issues": {"--suite", "s/stable.test.sh", "--file-issues=apply"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.standard()
			out := w.out()
			s, _, _ := w.stdio(w.cwd, w.env(false, nil))
			run(append([]string{"--repo", w.repo, "--out", out, "--runs", "1", "--load", "2", "--load-timeout", "30"}, args...), s,
				deps{pid: func() int { return 1 }, grace: 500 * time.Millisecond})
			if left := procs("kit-flake-hunt-load:" + out); len(left) > 0 {
				t.Errorf("load workers survived: %v", left)
			}
		})
	}
}

// A panic is an exit path too: the deferred stop runs while it unwinds (the cli turns it into `rsdd: internal-error`),
// so no worker outlives it.
func TestNoWorkerSurvivesAPanic(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.standard()
	out := w.out()
	s, _, _ := w.stdio(w.cwd, w.env(false, nil))
	s.Out = panicWriter{}
	func() {
		defer func() {
			if recover() == nil {
				t.Errorf("the report did not panic: the test would prove nothing")
			}
		}()
		run([]string{"--repo", w.repo, "--out", out, "--runs", "1", "--load", "2", "--load-timeout", "30", "--suite", "s/stable.test.sh"}, s,
			deps{pid: func() int { return 1 }, grace: 500 * time.Millisecond})
	}()
	if left := procs("kit-flake-hunt-load:" + out); len(left) > 0 {
		t.Errorf("load workers survived a panic: %v", left)
	}
}

// panicWriter is a stdout that cannot be written: the first line of the report panics.
type panicWriter struct{}

func (panicWriter) Write([]byte) (int, error) { panic("stdout is gone") }

// The worker is stopped when the parent process dies without running any cleanup (SIGKILL, a test timeout, a mutation
// run): Linux delivers TERM to the child at that moment. The test starts the parent as a helper process and kills it.
func TestWorkerDiesWithItsParent(t *testing.T) {
	t.Parallel()
	if runtime.GOOS != "linux" {
		t.Skip("PR_SET_PDEATHSIG is Linux-only")
	}
	w := newWorld(t)
	tag := "kit-flake-hunt-load:" + w.dir + "/out-parent"
	cmd := exec.Command(os.Args[0], "-test.run=^TestHelperStartsWorkers$")
	cmd.Env = append(w.env(false, nil), "FLAKEHUNT_HELPER=1", "FLAKEHUNT_HELPER_TAG="+tag, "FLAKEHUNT_HELPER_DIR="+w.dir)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if !until(10*time.Second, func() bool { return len(procs(tag)) >= 2 }) {
		_ = cmd.Process.Kill()
		t.Fatalf("the helper never started its workers: %v", procs(tag))
	}
	_ = cmd.Process.Kill() // the recorded helper, with no chance to clean up
	_ = cmd.Wait()
	if !until(10*time.Second, func() bool { return len(procs(tag)) == 0 }) {
		t.Errorf("workers outlived a parent killed without cleanup: %v", procs(tag))
	}
}

// TestHelperStartsWorkers is the parent of TestWorkerDiesWithItsParent: it starts two workers and waits to be killed.
func TestHelperStartsWorkers(t *testing.T) {
	if os.Getenv("FLAKEHUNT_HELPER") != "1" {
		t.Skip("helper process")
	}
	dir := os.Getenv("FLAKEHUNT_HELPER_DIR")
	p := &plan{loadN: 2, loadTimeout: "20", out: strings.TrimPrefix(os.Getenv("FLAKEHUNT_HELPER_TAG"), "kit-flake-hunt-load:"), tools: map[string]string{"timeout": dir + "/bin/timeout"}}
	startLoad(p, os.Environ(), dir)
	time.Sleep(time.Minute)
}

// Nothing in the package kills by name (CLAUDE.md section 4): every signal goes to a recorded group through core/proc.
func TestNothingKillsByName(t *testing.T) {
	t.Parallel()
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, _ := os.ReadFile(f)
		for _, bad := range []string{"pkill", "killall", "pgrep", "pidof", "syscall.Kill(", ".Process.Signal"} {
			if strings.Contains(string(b), bad) {
				t.Errorf("%s uses %s: stop processes through core/proc's guarded group signal", f, bad)
			}
		}
	}
}
