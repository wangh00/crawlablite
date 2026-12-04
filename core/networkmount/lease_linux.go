//go:build linux

package networkmount

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"syscall"
)

func tryFileLease(f *os.File, shared bool) (func(), error) {
	mode := syscall.LOCK_EX
	if shared {
		mode = syscall.LOCK_SH
	}
	if e := syscall.Flock(int(f.Fd()), mode|syscall.LOCK_NB); e != nil {
		if errors.Is(e, syscall.EWOULDBLOCK) || errors.Is(e, syscall.EAGAIN) {
			return nil, fail("busy", "本机 Master 或 Worker 有任务或挂载操作正在运行，请稍后重试")
		}
		return nil, fail("unavailable", "主机任务保护不可用，请检查本地协调目录")
	}
	return func() { _ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN) }, nil
}

func hostIdentity(root string) (string, error) {
	boot, e := os.ReadFile("/proc/sys/kernel/random/boot_id")
	info, x := os.Stat(root)
	if e != nil || x != nil || !info.IsDir() {
		return "", fail("unavailable", "无法确认本机挂载目录身份")
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || len(strings.TrimSpace(string(boot))) != 36 {
		return "", fail("unavailable", "无法确认宿主机身份")
	}
	return strings.TrimSpace(string(boot)) + ":" + strconv.FormatUint(uint64(stat.Dev), 10) + ":" + strconv.FormatUint(stat.Ino, 10), nil
}
