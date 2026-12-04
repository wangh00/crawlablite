package networkmount

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
)

func readLocal(name string, max int64) ([]byte, error) {
	s, e := os.Lstat(name)
	if e != nil {
		return nil, e
	}
	if !s.Mode().IsRegular() || s.Size() > max {
		return nil, fail("state_failed", "本机配置必须是大小受限的普通文件，不允许符号链接")
	}
	f, e := os.Open(name)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	opened, e := f.Stat()
	if e != nil || !os.SameFile(s, opened) {
		return nil, fail("state_failed", "本机配置文件在读取时发生变化")
	}
	b, e := io.ReadAll(io.LimitReader(f, max+1))
	if e != nil || int64(len(b)) > max {
		return nil, fail("state_failed", "本机配置文件超过大小限制")
	}
	return b, nil
}

type state struct {
	Version  int               `json:"version"`
	ServerID string            `json:"server_id"`
	Mounts   map[string]record `json:"mounts"`
}

func atomicFile(name string, data []byte) error {
	f, e := os.CreateTemp(filepath.Dir(name), ".mount-state-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if e = f.Chmod(0600); e == nil {
		_, e = f.Write(data)
	}
	if e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e == nil {
		e = closeErr
	}
	if e == nil {
		e = os.Rename(f.Name(), name)
	}
	return e
}
func (m *Manager) load() error {
	if e := os.MkdirAll(m.opts.StateDir, 0700); e != nil {
		return fail("state_failed", "无法创建本机挂载配置目录")
	}
	if e := os.Chmod(m.opts.StateDir, 0700); e != nil {
		return fail("state_failed", "无法保护本机挂载配置目录")
	}
	statePath := filepath.Join(m.opts.StateDir, "mounts.json")
	b, e := readLocal(statePath, 256*1024)
	if e != nil && !os.IsNotExist(e) {
		return fail("state_failed", "无法读取本机挂载配置")
	}
	s := state{Version: 1, Mounts: map[string]record{}}
	if e == nil {
		if len(b) > 256*1024 || json.Unmarshal(b, &s) != nil || s.Version != 1 || len(s.Mounts) > MaxMounts || s.Mounts == nil {
			return fail("state_failed", "本机挂载配置损坏，已停止自动挂载")
		}
	}
	keys := map[string]bool{}
	for id, r := range s.Mounts {
		if id != r.Alias || !ValidAlias(id) {
			return fail("state_failed", "本机挂载目录配置无效")
		}
		if r.Key == "" {
			r.Key = r.Alias // Old names were not unique; never reuse them as SDK keys.
		}
		if !ValidAlias(r.Key) || keys[r.Key] {
			return fail("state_failed", "本机挂载标识无效或重复，已停止自动挂载")
		}
		keys[r.Key] = true
		if _, e := validateInput(Input{Name: r.Name, Key: r.Key, Source: r.Source, Alias: r.Alias, Username: r.Username, Domain: r.Domain, ReadOnly: r.ReadOnly}); e != nil {
			return fail("state_failed", "本机挂载配置无效")
		}
		s.Mounts[id] = r
	}
	keyPath := filepath.Join(m.opts.StateDir, "credentials.key")
	key, e := readLocal(keyPath, 32)
	if os.IsNotExist(e) {
		// Never replace a missing key for existing encrypted credentials.
		for _, r := range s.Mounts {
			if r.PasswordCipher != "" {
				return fail("state_failed", "本机凭据密钥缺失；不会生成新密钥覆盖旧配置")
			}
		}
		key = make([]byte, 32)
		if _, e = rand.Read(key); e == nil {
			e = atomicFile(keyPath, key)
		}
	}
	if e != nil || len(key) != 32 {
		return fail("state_failed", "无法读取本机凭据密钥")
	}
	if s.ServerID == "" {
		id := make([]byte, 16)
		if _, e = rand.Read(id); e != nil {
			return fail("state_failed", "无法生成本机标识")
		}
		s.ServerID = hex.EncodeToString(id)
	}
	m.mu.Lock()
	m.key = key
	m.records = s.Mounts
	m.cap.ServerID = s.ServerID
	m.mu.Unlock()
	return m.save(s.Mounts)
}
func (m *Manager) save(rows map[string]record) error {
	m.mu.RLock()
	serverID := m.cap.ServerID
	m.mu.RUnlock()
	b, e := json.MarshalIndent(state{Version: 1, ServerID: serverID, Mounts: rows}, "", "  ")
	if e == nil {
		e = atomicFile(filepath.Join(m.opts.StateDir, "mounts.json"), b)
	}
	if e != nil {
		return fail("state_failed", "无法保存本机挂载配置，操作未完成")
	}
	return nil
}
func (m *Manager) seal(password string) (string, error) {
	block, e := aes.NewCipher(m.key)
	if e != nil {
		return "", fail("state_failed", "本机凭据密钥不可用")
	}
	g, e := cipher.NewGCM(block)
	if e != nil {
		return "", e
	}
	nonce := make([]byte, g.NonceSize())
	if _, e = rand.Read(nonce); e != nil {
		return "", e
	}
	return base64.StdEncoding.EncodeToString(g.Seal(nonce, nonce, []byte(password), []byte("crawlablite-network-mount-v1"))), nil
}
func (m *Manager) unseal(value string) (string, error) {
	block, e := aes.NewCipher(m.key)
	if e != nil {
		return "", fail("state_failed", "本机凭据密钥不可用")
	}
	g, e := cipher.NewGCM(block)
	if e != nil {
		return "", e
	}
	b, e := base64.StdEncoding.DecodeString(value)
	if e != nil || len(b) < g.NonceSize() {
		return "", fail("needs_auth", "保存的凭据不可用，请重新验证账号")
	}
	plain, e := g.Open(nil, b[:g.NonceSize()], b[g.NonceSize():], []byte("crawlablite-network-mount-v1"))
	if e != nil {
		return "", fail("needs_auth", "保存的凭据不可用，请重新验证账号")
	}
	return string(plain), nil
}
func credentials(dir string, r record, password string) (string, func(), error) {
	f, e := os.CreateTemp(dir, "credentials-")
	if e != nil {
		return "", nil, fail("state_failed", "无法创建临时认证文件")
	}
	cleanup := func() { os.Remove(f.Name()) }
	if e = f.Chmod(0600); e == nil {
		_, e = io.WriteString(f, "username="+r.Username+"\npassword="+password+"\ndomain="+r.Domain+"\n")
	}
	closeErr := f.Close()
	if e == nil {
		e = closeErr
	}
	if e != nil {
		cleanup()
		return "", nil, fail("state_failed", "无法写入临时认证文件")
	}
	return f.Name(), cleanup, nil
}
