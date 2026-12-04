// Package networkmount manages node-local SMB mounts. It never writes MongoDB
// or project files, and never removes files from a network share.
package networkmount

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"
)

const MaxMounts = 32

type Error struct{ Code, Message string }

func (e *Error) Error() string        { return e.Message }
func fail(code, message string) error { return &Error{code, message} }
func ErrorCode(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return "operation_failed"
}

type Input struct {
	Name      string  `json:"name,omitempty"` // Accepted for older callers; no longer required by the UI.
	Key       string  `json:"key,omitempty"`  // Stable SDK identifier, independent of the directory alias.
	Source    string  `json:"source"`
	Alias     string  `json:"alias"`
	Username  string  `json:"username"`
	Domain    string  `json:"domain"`
	Password  *string `json:"password,omitempty"`
	ReadOnly  bool    `json:"read_only"`
	TestWrite bool    `json:"test_write"`
}

type Row struct {
	ID             string `json:"id"`
	Key            string `json:"key"`
	Source         string `json:"source"`
	MountPath      string `json:"mount_path"`
	Alias          string `json:"alias"`
	Username       string `json:"username"`
	Domain         string `json:"domain"`
	ReadOnly       bool   `json:"read_only"`
	HasCredentials bool   `json:"has_credentials"`
	Discovered     bool   `json:"discovered"`
	Status         string `json:"status"`
	Error          string `json:"error,omitempty"`
	CheckedAt      string `json:"checked_at,omitempty"`
	Readable       *bool  `json:"readable,omitempty"`
	Writable       *bool  `json:"writable,omitempty"`
}

type Capabilities struct {
	Enabled  bool   `json:"enabled"`
	Ready    bool   `json:"ready"`
	Reason   string `json:"reason,omitempty"`
	Root     string `json:"root"`
	Scope    string `json:"scope"`
	ServerID string `json:"server_id,omitempty"`
	InUse    bool   `json:"in_use"`
}
type Operation struct {
	Kind      string `json:"kind"`
	Alias     string `json:"alias"`
	Phase     string `json:"phase"`
	StartedAt string `json:"started_at"`
}
type Report struct {
	Capabilities Capabilities `json:"capabilities"`
	Mounts       []Row        `json:"mounts"`
	Operation    *Operation   `json:"operation,omitempty"`
}

type MountInfo struct {
	ID                           int
	Target, Source, Root, FSType string
	ReadOnly, Shared, Slave      bool
}
type Driver interface {
	Capability() error
	Mounts() ([]MountInfo, error)
	Prepare(context.Context, string, string) error
	Mount(context.Context, string, string, string, bool) error
	Unmount(context.Context, string) error
	Move(context.Context, string, string) error
	Bind(context.Context, string, string) error
	Probe(context.Context, string, bool) error
}
type Options struct {
	Enabled                 bool
	Root, StateDir, WorkDir string
	Namespace               string
	RuntimeDir              string
	Consumer                bool
}
type record struct {
	Name             string `json:"name,omitempty"` // Legacy state remains readable.
	Key              string `json:"key,omitempty"`
	Source           string `json:"source"`
	Alias            string `json:"alias"`
	Username         string `json:"username"`
	Domain           string `json:"domain"`
	ReadOnly         bool   `json:"read_only"`
	PasswordCipher   string `json:"password_cipher,omitempty"`
	NetworkNamespace string `json:"network_namespace,omitempty"`
}
type Manager struct {
	opMu      sync.Mutex
	useMu     sync.RWMutex
	users     atomic.Int64
	mu        sync.RWMutex
	opts      Options
	driver    Driver
	records   map[string]record
	checks    map[string]Row
	cap       Capabilities
	operation *Operation
	key       []byte
	host      *hostCoordinator
	changing  atomic.Bool
}

func New(opts Options, driver Driver) *Manager {
	if opts.Namespace == "" {
		if _, ok := driver.(SystemDriver); ok {
			opts.Namespace = networkNamespace()
		}
	}
	return &Manager{opts: opts, driver: driver, records: map[string]record{}, checks: map[string]Row{}, cap: Capabilities{Enabled: opts.Enabled, Root: opts.Root, Scope: "host"}}
}
func (m *Manager) phase(kind, alias, phase string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if phase == "" {
		m.operation = nil
		return
	}
	if m.operation == nil {
		m.operation = &Operation{Kind: kind, Alias: alias, StartedAt: time.Now().UTC().Format(time.RFC3339)}
	}
	m.operation.Phase = phase
}

func (m *Manager) systemPending() bool {
	check, ok := m.driver.(interface{ Pending() bool })
	return ok && check.Pending()
}

// AcquireUse protects all local task processes from a simultaneous unmount.
// Adding a different, previously unused alias does not need this exclusive lock.
func (m *Manager) AcquireUse() (func(), error) {
	if !m.opts.Enabled {
		return func() {}, nil
	}
	m.useMu.RLock()
	m.mu.RLock()
	ready := m.cap.Ready
	host := m.host
	m.mu.RUnlock()
	if !ready {
		m.useMu.RUnlock()
		return nil, fail("unavailable", "网络挂载尚未就绪，请检查挂载页面或禁用本机挂载功能")
	}
	if m.systemPending() {
		m.useMu.RUnlock()
		return nil, fail("busy", "系统仍在等待 NAS 操作返回，请稍后检查挂载状态再启动任务")
	}
	var releaseHost func()
	if host != nil {
		var e error
		releaseHost, e = host.use()
		if e != nil {
			m.useMu.RUnlock()
			return nil, e
		}
	}
	m.users.Add(1)
	var once sync.Once
	return func() {
		once.Do(func() {
			if releaseHost != nil {
				releaseHost()
			}
			m.users.Add(-1)
			m.useMu.RUnlock()
		})
	}, nil
}
