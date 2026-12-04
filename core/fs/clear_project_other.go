//go:build !linux

package fs

func checkProjectMounts(root string) error { return nil }
