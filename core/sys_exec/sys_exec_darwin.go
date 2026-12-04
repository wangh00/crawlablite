//go:build darwin
// +build darwin

package sys_exec

import (
	"errors"
	"os/exec"
	"syscall"
)

func BuildCmd(cmdStr string) (cmd *exec.Cmd, err error) {
	args, err := SplitCommand(cmdStr)
	if err != nil {
		return nil, err
	}
	return exec.Command(args[0], args[1:]...), nil
}

func SetPgid(cmd *exec.Cmd) {
	if cmd == nil {
		return
	}
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	} else {
		cmd.SysProcAttr.Setpgid = true
	}
}

// Stop only a task-owned process group, never the backend's process group.
func killOwnedProcessGroup(cmd *exec.Cmd, force bool) (bool, error) {
	if cmd == nil || cmd.Process == nil || cmd.SysProcAttr == nil || !cmd.SysProcAttr.Setpgid {
		return false, nil
	}
	pid := cmd.Process.Pid
	group, err := syscall.Getpgid(pid)
	if errors.Is(err, syscall.ESRCH) {
		return true, nil
	}
	if err != nil {
		return true, err
	}
	if group != pid {
		return true, errors.New("refusing to signal a process group not owned by this task")
	}
	signal := syscall.SIGTERM
	if force {
		signal = syscall.SIGKILL
	}
	err = syscall.Kill(-group, signal)
	if errors.Is(err, syscall.ESRCH) {
		err = nil
	}
	return true, err
}
