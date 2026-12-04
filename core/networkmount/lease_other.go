//go:build !linux

package networkmount

import (
	"os"
	"path/filepath"
	"sync"
)

// Only for fake-driver unit tests. SystemDriver rejects non-Linux hosts.
var testLeases sync.Map

func tryFileLease(f *os.File, shared bool) (func(), error) {
	value, _ := testLeases.LoadOrStore(f.Name(), &sync.RWMutex{})
	lock := value.(*sync.RWMutex)
	if shared {
		if lock.TryRLock() {
			return lock.RUnlock, nil
		}
	} else if lock.TryLock() {
		return lock.Unlock, nil
	}
	return nil, fail("busy", "主机协调测试文件正在使用")
}

func hostIdentity(root string) (string, error) {
	if info, e := os.Stat(root); e != nil || !info.IsDir() {
		return "", fail("unavailable", "本机挂载目录不存在")
	}
	return "non-linux-fixture:" + filepath.Clean(root), nil
}
