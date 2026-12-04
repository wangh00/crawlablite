//go:build windows
// +build windows

package sys_exec

import (
	"os/exec"
)

func BuildCmd(cmdStr string) (cmd *exec.Cmd, err error) {
	args, err := SplitCommand(cmdStr)
	if err != nil {
		return nil, err
	}
	return exec.Command(args[0], args[1:]...), nil
}

func SetPgid(cmd *exec.Cmd)                                         {}
func killOwnedProcessGroup(cmd *exec.Cmd, force bool) (bool, error) { return false, nil }
