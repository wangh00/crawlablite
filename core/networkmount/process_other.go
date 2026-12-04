//go:build !linux

package networkmount

import "os/exec"

func networkNamespace() string { return "" }

func configureProcess(cmd *exec.Cmd) {}
