//go:build linux

package networkmount

import (
	"os"
	"os/exec"
	"strconv"
	"syscall"
)

func networkNamespace() string {
	if s, e := os.Stat("/run/crawlablite-host-netns"); e == nil {
		if stat, ok := s.Sys().(*syscall.Stat_t); ok {
			return "host-net:[" + strconv.FormatUint(stat.Ino, 10) + "]"
		}
	}
	name, _ := os.Readlink("/proc/self/ns/net")
	return name
}

func configureProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return os.ErrProcessDone
		}
		e := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if e == syscall.ESRCH {
			return os.ErrProcessDone
		}
		return e
	}
}
