package nodeenv

import (
	"bytes"
	"errors"
	"os/exec"
)

type limitedOutput struct {
	bytes.Buffer
	limit int
}

func (b *limitedOutput) Write(p []byte) (int, error) {
	remaining := b.limit - b.Len()
	if len(p) > remaining {
		if remaining > 0 {
			b.Buffer.Write(p[:remaining])
		}
		return remaining, errors.New("command output exceeds limit")
	}
	return b.Buffer.Write(p)
}
func commandOutput(cmd *exec.Cmd, limit int) ([]byte, error) {
	b := &limitedOutput{limit: limit}
	cmd.Stdout = b
	e := cmd.Run()
	return b.Bytes(), e
}
