package networkmount

import (
	"path/filepath"
	"strings"
)

// This projection is shared with same-host task processes. Never add credentials,
// usernames, encrypted state, probe errors or administrator API tokens here.
type mountMapping struct {
	Key      string `json:"key"`
	Alias    string `json:"alias"`
	Source   string `json:"source"`
	ReadOnly bool   `json:"read_only"`
}

func (m *Manager) publishCatalog(ready bool) error {
	m.mu.RLock()
	h := m.host
	m.mu.RUnlock()
	if h == nil || m.opts.Consumer {
		return nil
	}
	report, e := m.List()
	if e == nil {
		entries := make([]mountMapping, 0, len(report.Mounts))
		keys := map[string]bool{}
		for _, row := range report.Mounts {
			if !ValidAlias(row.Key) || keys[row.Key] {
				e = fail("state_failed", "存在重复挂载标识，请检查本机挂载配置")
				break
			}
			keys[row.Key] = true
			entries = append(entries, mountMapping{Key: row.Key, Alias: row.Alias, Source: row.Source, ReadOnly: row.ReadOnly})
		}
		if e == nil {
			h.writeMu.Lock()
			h.mounts = entries
			e = h.publishLocked(ready)
			h.writeMu.Unlock()
		}
	}
	if e != nil {
		// A failed publication must not leave a believable, stale catalogue. The
		// SDK verifies this live owner lease as well as the JSON and kernel mount.
		h.close()
		message := "挂载配置已保存，但 SDK 映射发布失败；请检查磁盘和协调目录后重启服务"
		m.mu.Lock()
		m.cap.Ready = false
		m.cap.Reason = message
		m.mu.Unlock()
		return fail("state_failed", message)
	}
	return nil
}

// TaskEnvironment is applied AFTER user/global environment variables. A remote
// node never inherits the Master's catalogue or root. Disabled nodes receive no
// mount configuration, even if a global variable tries to supply one.
func (m *Manager) TaskEnvironment(env []string) []string {
	out := make([]string, 0, len(env)+2)
	for _, entry := range env {
		if !strings.HasPrefix(entry, "CRAWLABLITE_MOUNT_") {
			out = append(out, entry)
		}
	}
	m.mu.RLock()
	available := m.opts.Enabled && m.cap.Ready && m.host != nil
	m.mu.RUnlock()
	if available {
		out = append(out, "CRAWLABLITE_MOUNT_ROOT="+m.opts.Root,
			"CRAWLABLITE_MOUNT_RUNTIME="+filepath.Clean(m.opts.RuntimeDir))
	}
	return out
}
