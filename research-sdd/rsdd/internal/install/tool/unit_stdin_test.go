//go:build unix

package tool

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/proc"
)

// RunStdin is the one child that is fed a stdin (sha256sum -c --status -); it must behave like proc.Run in the
// ways the recipes depend on: the stdin arrives, both streams are captured and capped, the status keeps the Popen
// convention (-N for a signal) and a child that outlives its bound is stopped as a group, TERM then KILL.

func runSh(t *testing.T, stdin, script string, timeout time.Duration, max int) (proc.Result, error) {
	t.Helper()
	dir := t.TempDir()
	forkMu.RLock()
	defer forkMu.RUnlock()
	return procRunner{}.RunStdin(proc.Spec{Argv: []string{"/bin/sh", "-c", script}, Dir: dir, Env: []string{"FOO=bar", "PATH=/usr/bin:/bin"}, Timeout: timeout, MaxBytes: max}, stdin)
}

func TestRunStdinFeedsStdinAndCapturesBothStreams(t *testing.T) {
	res, err := runSh(t, "hello world\nsecond\n", `read l; printf 'got:%s:%s\n' "$l" "$FOO"; pwd; echo oops >&2; exit 7`, 30*time.Second, 1<<20)
	if err != nil || res.ReturnCode != 7 || res.Reason != "" {
		t.Fatalf("res %+v err %v", res, err)
	}
	if got := string(res.Stdout); !strings.HasPrefix(got, "got:hello world:bar\n") || string(res.Stderr) != "oops\n" {
		t.Errorf("stdout %q stderr %q", res.Stdout, res.Stderr)
	}
}

func TestRunStdinReportsASignalAsNegative(t *testing.T) {
	res, err := runSh(t, "", `kill -9 $$`, 30*time.Second, 1<<20)
	if err != nil || res.ReturnCode != -9 {
		t.Errorf("res %+v err %v: a child killed by signal 9 reads -9 (Popen's convention)", res, err)
	}
}

func TestRunStdinCapsEachStream(t *testing.T) {
	if _, err := exec.LookPath("sleep"); err != nil {
		t.Skip("no sleep(1): the writes would be read as one")
	}
	// the pauses keep each printf a separate read of the pipe, so the cap is applied write by write
	res, err := runSh(t, "", `printf 0123456789ABCDEF; sleep 0.2; printf more; printf 0123456789ABCDEF >&2`, 30*time.Second, 10)
	if err != nil || string(res.Stdout) != "0123456789" || string(res.Stderr) != "0123456789" {
		t.Errorf("stdout %q stderr %q err %v: the cap keeps the first bytes of each stream", res.Stdout, res.Stderr, err)
	}
	res, _ = runSh(t, "", `printf 01234; sleep 0.2; printf 56789; sleep 0.2; printf ABC`, 30*time.Second, 8)
	if string(res.Stdout) != "01234567" {
		t.Errorf("a write that crosses the cap is cut, the next is dropped: %q", res.Stdout)
	}
}

func TestRunStdinStopsAChildThatOutlivesItsBound(t *testing.T) {
	if _, err := exec.LookPath("sleep"); err != nil {
		t.Skip("no sleep(1)")
	}
	start := time.Now()
	res, err := runSh(t, "", `sleep 30`, 300*time.Millisecond, 1<<20)
	if err != nil || res.Reason != proc.ReasonTimeout || res.ReturnCode != -15 {
		t.Errorf("res %+v err %v: TERM stops a child that obeys it (-15)", res, err)
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Errorf("took %v", d)
	}
}

func TestRunStdinKillsAChildThatIgnoresTerm(t *testing.T) {
	if _, err := exec.LookPath("sleep"); err != nil {
		t.Skip("no sleep(1)")
	}
	pidFile := t.TempDir() + "/grandchild.pid"
	start := time.Now()
	// TERM is ignored by the shell and, being inherited as ignored, by its sleeping child: only KILL of the whole group ends both
	res, err := runSh(t, "", `trap '' TERM; sleep 60 & echo $! > '`+pidFile+`'; wait`, 300*time.Millisecond, 1<<20)
	if err != nil || res.Reason != proc.ReasonTimeout || res.ReturnCode != -9 {
		t.Errorf("res %+v err %v: a child that ignores TERM is killed after the grace (-9)", res, err)
	}
	if d := time.Since(start); d < 300*time.Millisecond+proc.DefaultGrace-50*time.Millisecond {
		t.Errorf("KILL came after %v: the grace between TERM and KILL was not waited", d)
	}
	waitDead(t, pidOf(t, pidFile))
}

func TestRunStdinReportsAProgramThatCannotStart(t *testing.T) {
	_, err := procRunner{}.RunStdin(proc.Spec{Argv: []string{"/no/such/program"}, Dir: t.TempDir(), Timeout: time.Second, MaxBytes: 10}, "")
	var spawn *proc.SpawnError
	if !errors.As(err, &spawn) || spawn.Path != "/no/such/program" {
		t.Errorf("err %v: want a SpawnError naming the program", err)
	}
}
