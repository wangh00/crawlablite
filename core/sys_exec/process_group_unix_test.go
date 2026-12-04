//go:build linux || darwin

package sys_exec

import (
	"bufio"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestKillOwnedGroupStopsChild(t *testing.T) {
	cmd := exec.Command("sh", "-c", "sleep 60 & echo $!; wait")
	SetPgid(cmd)
	output, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }()
	line, err := bufio.NewReader(output).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	child, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil {
		t.Fatal(err)
	}
	pgid, err := syscall.Getpgid(child)
	if err != nil || pgid != cmd.Process.Pid {
		t.Fatalf("child group %d: %v", pgid, err)
	}
	if err = KillProcess(cmd, &KillProcessOptions{Force: true}); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	deadline := time.Now().Add(2 * time.Second)
	for {
		err = syscall.Kill(child, 0)
		if err == syscall.ESRCH {
			return
		}
		// A zombie is already terminated; Docker init reaps adopted children in live validation.
		b, e := os.ReadFile("/proc/" + strconv.Itoa(child) + "/status")
		if e == nil && strings.Contains(string(b), "State:\tZ") {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("child still running after group kill")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
func TestKillDoesNotSignalForeignGroup(t *testing.T) {
	cmd := exec.Command("sleep", "60")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	// Misconfigured attributes must not cause signaling the test/backend group.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	handled, err := killOwnedProcessGroup(cmd, true)
	if !handled || err == nil {
		t.Fatal("foreign group was not rejected")
	}
}
