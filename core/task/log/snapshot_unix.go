//go:build !windows

package log

import "os"

func openLogSnapshot(path string) (*os.File, error) { return os.Open(path) }
