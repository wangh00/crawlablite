package networkmount

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Host coordination uses local file leases, not Mongo, Docker's socket or a
// new daemon. Consumers receive this directory read-only, never NAS secrets.
type hostCoordinator struct {
	dir, root, session, identity, serverID string
	owner                                  func()
	closed                                 atomic.Bool
	paused                                 atomic.Bool
	writeMu                                sync.Mutex
	mounts                                 []mountMapping // Non-secret projection only; guarded by writeMu.
}

type hostReady struct {
	Version        int            `json:"version"`
	Session        string         `json:"session"`
	Identity       string         `json:"identity"`
	ServerID       string         `json:"server_id"`
	Ready          bool           `json:"ready"`
	CatalogVersion int            `json:"catalog_version"`
	Mounts         []mountMapping `json:"mounts"`
}

func openLocalLease(name string, create, shared bool) (func(), error) {
	flags := os.O_RDONLY
	if create {
		flags = os.O_RDWR | os.O_CREATE
	}
	if s, e := os.Lstat(name); e == nil && !s.Mode().IsRegular() {
		return nil, fail("state_failed", "主机协调文件不是普通文件")
	}
	f, e := os.OpenFile(name, flags, 0600)
	if e != nil {
		return nil, fail("unavailable", "无法打开主机挂载协调文件，请检查本机目录映射")
	}
	opened, e := f.Stat()
	actual, x := os.Lstat(name)
	if e != nil || x != nil || !actual.Mode().IsRegular() || !os.SameFile(opened, actual) {
		f.Close()
		return nil, fail("state_failed", "主机协调文件在读取时发生变化")
	}
	unlock, e := tryFileLease(f, shared)
	if e != nil {
		f.Close()
		return nil, e
	}
	var once sync.Once
	return func() { once.Do(func() { unlock(); f.Close() }) }, nil
}

// GET status probes briefly take an exclusive usage lease. A bounded local
// retry prevents those microsecond probes from spuriously failing a new task
// or a restarting controller. This never retries mount/NAS operations.
func waitLocalLease(name string, create, shared bool) (func(), error) {
	until := time.Now().Add(250 * time.Millisecond)
	for {
		release, e := openLocalLease(name, create, shared)
		if e == nil || ErrorCode(e) != "busy" || time.Now().After(until) {
			return release, e
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func newHostCoordinator(root, dir string, controller bool) (*hostCoordinator, error) {
	if !filepath.IsAbs(dir) || filepath.Clean(dir) != dir {
		return nil, fail("invalid", "主机协调目录必须使用规范的绝对路径")
	}
	if rel, e := filepath.Rel(root, dir); e == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return nil, fail("invalid", "主机协调文件不能放在 NAS 挂载目录内")
	}
	if controller {
		if e := os.MkdirAll(dir, 0700); e != nil {
			return nil, fail("state_failed", "无法创建主机挂载协调目录")
		}
	}
	if info, e := os.Lstat(dir); e != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, fail("state_failed", "主机挂载协调目录无效，请检查本机目录映射")
	}
	identity, e := hostIdentity(root)
	if e != nil {
		return nil, e
	}
	h := &hostCoordinator{dir: dir, root: root, identity: identity}
	if !controller {
		return h, nil
	}
	h.owner, e = waitLocalLease(filepath.Join(dir, "owner.lock"), true, false)
	if e != nil {
		return nil, fail("unavailable", "本机已有挂载控制进程，或协调目录不可用")
	}
	good := false
	defer func() {
		if !good {
			h.owner()
		}
	}()
	token := make([]byte, 16)
	if _, e = rand.Read(token); e != nil {
		return nil, fail("state_failed", "无法生成主机挂载会话")
	}
	h.session = hex.EncodeToString(token)
	// Keep the inode stable: workers may already hold a lease on usage.lock.
	// A new owner token invalidates any ready marker from a previous process.
	f, e := os.OpenFile(filepath.Join(dir, "owner.lock"), os.O_WRONLY|os.O_TRUNC, 0600)
	if e != nil {
		return nil, fail("state_failed", "无法初始化主机挂载会话")
	}
	_, e = f.WriteString(h.session)
	if e == nil {
		e = f.Sync()
	}
	if x := f.Close(); e == nil {
		e = x
	}
	if e != nil {
		return nil, fail("state_failed", "无法保存主机挂载会话")
	}
	f, e = os.OpenFile(filepath.Join(dir, "usage.lock"), os.O_CREATE|os.O_RDONLY, 0600)
	if e != nil {
		return nil, fail("state_failed", "无法初始化主机任务保护文件")
	}
	f.Close()
	if e = h.publish(false); e != nil {
		return nil, e
	}
	good = true
	return h, nil
}

func (h *hostCoordinator) publish(ready bool) error {
	h.writeMu.Lock()
	defer h.writeMu.Unlock()
	if ready && h.closed.Load() {
		return nil
	}
	return h.publishLocked(ready)
}

func (h *hostCoordinator) publishLocked(ready bool) error {
	if ready && h.closed.Load() {
		return fail("unavailable", "本机挂载控制已停止")
	}
	b, e := json.Marshal(hostReady{Version: 1, Session: h.session, Identity: h.identity, ServerID: h.serverID, Ready: ready, CatalogVersion: 1, Mounts: h.mounts})
	if len(b) > 64*1024 {
		return fail("state_failed", "挂载映射清单超过大小限制")
	}
	if e == nil {
		e = atomicFile(filepath.Join(h.dir, "ready.json"), b)
	}
	if e != nil {
		return fail("state_failed", "无法更新主机挂载就绪状态")
	}
	return nil
}

func (h *hostCoordinator) checkReady() error {
	if h.closed.Load() {
		return fail("unavailable", "本机挂载控制已停止")
	}
	// A stale JSON file is insufficient: an existing backend must hold the owner
	// lease, and its session plus this host/root identity must match the marker.
	release, e := openLocalLease(filepath.Join(h.dir, "owner.lock"), false, false)
	if e == nil {
		release()
		return fail("unavailable", "本机挂载控制尚未启动，请等待控制节点就绪")
	}
	if ErrorCode(e) != "busy" {
		return e
	}
	owner, e := readLocal(filepath.Join(h.dir, "owner.lock"), 64)
	if e != nil {
		return fail("unavailable", "无法确认本机挂载会话")
	}
	b, e := readLocal(filepath.Join(h.dir, "ready.json"), 64*1024)
	var status hostReady
	if e != nil || json.Unmarshal(b, &status) != nil || status.Version != 1 || !status.Ready || len(status.Session) != 32 || status.Session != string(owner) || status.Identity != h.identity {
		return fail("unavailable", "本机挂载尚未就绪或目录映射不一致，请检查运行环境")
	}
	return nil
}

func (h *hostCoordinator) use() (func(), error) {
	release, e := waitLocalLease(filepath.Join(h.dir, "usage.lock"), false, true)
	if e != nil {
		return nil, e
	}
	if e = h.checkReady(); e != nil {
		release()
		return nil, e
	}
	return release, nil
}

func (h *hostCoordinator) change() (func(), error) {
	return openLocalLease(filepath.Join(h.dir, "usage.lock"), false, false)
}

func (h *hostCoordinator) inUse() bool {
	release, e := h.change()
	if e != nil {
		return true
	} // Fail closed on missing/unreadable coordination.
	release()
	return false
}

func (h *hostCoordinator) pauseUntilSettled(pending func() bool) {
	if !h.paused.CompareAndSwap(false, true) {
		return
	}
	_ = h.publish(false)
	go func() {
		defer h.paused.Store(false)
		for pending() && !h.closed.Load() {
			time.Sleep(100 * time.Millisecond)
		}
		if !h.closed.Load() {
			_ = h.publish(true)
		}
	}()
}

func (h *hostCoordinator) close() {
	if h.closed.Swap(true) {
		return
	}
	if h.owner != nil {
		_ = h.publish(false)
		h.owner()
	}
}

func (m *Manager) Close() {
	m.opMu.Lock()
	defer m.opMu.Unlock()
	m.mu.Lock()
	m.cap.Ready = false
	h := m.host
	m.host = nil
	m.mu.Unlock()
	if h != nil {
		h.close()
	}
}

func (m *Manager) acquireChange() (func(), error) {
	if !m.useMu.TryLock() {
		return nil, fail("busy", "本机 Master 或 Worker 有任务运行，请结束后再修改或删除挂载")
	}
	var hostRelease func()
	if m.host != nil {
		var e error
		hostRelease, e = m.host.change()
		if e != nil {
			m.useMu.Unlock()
			return nil, e
		}
	}
	m.changing.Store(true)
	return func() {
		finish := func() {
			if hostRelease != nil {
				hostRelease()
			}
			m.changing.Store(false)
			m.useMu.Unlock()
		}
		if m.systemPending() {
			go func() {
				for m.systemPending() {
					time.Sleep(100 * time.Millisecond)
				}
				finish()
			}()
		} else {
			finish()
		}
	}, nil
}
