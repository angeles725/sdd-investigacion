//go:build linux

package proc

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestBindToParentSetsTheDeathSignalAndKeepsTheGroup(t *testing.T) {
	for _, order := range []string{"group-first", "bind-first"} {
		cmd := exec.Command("true")
		if order == "group-first" {
			SetNewGroup(cmd)
			BindToParent(cmd)
		} else {
			BindToParent(cmd)
			SetNewGroup(cmd)
		}
		sp := cmd.SysProcAttr
		if sp == nil || sp.Pdeathsig != syscall.SIGKILL || !sp.Setpgid {
			t.Errorf("%s: SysProcAttr = %+v, want Pdeathsig SIGKILL and Setpgid", order, sp)
		}
	}
}

// Identity is the pid-reuse-proof "is this still that process": alive plus the start time of /proc/<pid>/stat.
func TestIdentityOfThisProcessAndOfAGoneOne(t *testing.T) {
	start, alive := Identity(os.Getpid())
	if !alive || start == 0 {
		t.Fatalf("Identity(self) = %d, %v; want a live process with a start time", start, alive)
	}
	if again, _ := Identity(os.Getpid()); again != start {
		t.Errorf("the start time of one process changed: %d then %d", start, again)
	}
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := cmd.Process.Pid
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	if cs, ok := Identity(pid); !ok || cs == 0 || cs < start {
		t.Errorf("Identity(child) = %d, %v; a child starts after its parent (%d)", cs, ok, start)
	}
	_ = cmd.Process.Kill()
	// killed but not yet reaped: a zombie holds no lock and runs nothing, so it is not alive
	deadline := time.Now().Add(5 * time.Second)
	for _, ok := Identity(pid); ok && time.Now().Before(deadline); _, ok = Identity(pid) {
		time.Sleep(10 * time.Millisecond)
	}
	if _, ok := Identity(pid); ok {
		t.Errorf("a killed, unreaped child (pid %d) must not be alive", pid)
	}
	_ = cmd.Wait()
	if _, ok := Identity(pid); ok {
		t.Errorf("a reaped child (pid %d) must not be alive", pid)
	}
	for _, bad := range []int{0, -1, 1 << 30} {
		if _, ok := Identity(bad); ok {
			t.Errorf("Identity(%d) must not be alive", bad)
		}
	}
}

// A group member that ignores TERM is KILLed after the grace, and a group already gone costs nothing.
func TestStopGroupKillsAMemberThatIgnoresTerm(t *testing.T) {
	pidFile := filepath.Join(t.TempDir(), "member")
	cmd := exec.Command("/bin/sh", "-c", `trap '' TERM; sleep 60 & echo $! > "$1"; wait`, "sh", pidFile)
	SetNewGroup(cmd)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	lead := cmd.Process.Pid
	var g Group
	g.Record(lead)
	member := 0
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		if member > 1 {
			if _, ok := Identity(member); ok {
				_ = syscall.Kill(member, syscall.SIGKILL) // the member this test itself started
			}
		}
	})
	deadline := time.Now().Add(5 * time.Second)
	for member == 0 && time.Now().Before(deadline) {
		if b, err := os.ReadFile(pidFile); err == nil && strings.HasSuffix(string(b), "\n") {
			member, _ = strconv.Atoi(strings.TrimSpace(string(b)))
		}
		time.Sleep(10 * time.Millisecond)
	}
	if member <= 1 {
		t.Fatalf("the member never recorded its pid (%d)", member)
	}
	if err := StopGroup(&g, lead, 300*time.Millisecond); err != nil {
		t.Fatalf("StopGroup = %v", err)
	}
	_ = cmd.Wait()
	deadline = time.Now().Add(5 * time.Second)
	for _, ok := Identity(member); ok; _, ok = Identity(member) {
		if time.Now().After(deadline) {
			t.Fatalf("member %d survived StopGroup", member)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := StopGroup(&g, lead, 300*time.Millisecond); err != nil {
		t.Errorf("a group that is already gone is not an error: %v", err)
	}
}

func TestParseStatTakesTheFieldsAfterTheLastParenthesis(t *testing.T) {
	const tail = " R 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 987654 20 21"
	for _, comm := range []string{"(sleep)", "(a b)", "(x) S 9 (y)", "()"} {
		start, state, ok := parseStat([]byte("4242 " + comm + tail + "\n"))
		if !ok || start != 987654 || state != "R" {
			t.Errorf("comm %s: start=%d state=%q ok=%v", comm, start, state, ok)
		}
	}
	for _, bad := range []string{"", "4242 (x", "4242 (x) R 1 2", "4242 (x)" + strings.Repeat(" 1", 19) + " nope"} {
		if _, _, ok := parseStat([]byte(bad)); ok {
			t.Errorf("parseStat(%q) must not parse", bad)
		}
	}
}
