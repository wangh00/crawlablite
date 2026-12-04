package networkmount

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func (f *fakeDriver) PrepareConsumer(context.Context, string) error { return nil }

func hostFixture(t *testing.T) (*Manager, *Manager, *fakeDriver) {
	t.Helper()
	base := t.TempDir()
	opts := Options{Enabled: true, Root: filepath.Join(base, "storage"), StateDir: filepath.Join(base, "state"), WorkDir: filepath.Join(base, "work"), RuntimeDir: filepath.Join(base, "runtime")}
	if e := os.Mkdir(opts.Root, 0700); e != nil {
		t.Fatal(e)
	}
	d := &fakeDriver{info: map[string]MountInfo{}, fails: map[string]error{}}
	m := New(opts, d)
	if e := m.Start(context.Background()); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(m.Close)
	worker := New(Options{Enabled: true, Consumer: true, Root: opts.Root, RuntimeDir: opts.RuntimeDir}, d)
	if e := worker.Start(context.Background()); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(worker.Close)
	return m, worker, d
}

func TestHostMountNamelessAndWorkerTaskProtection(t *testing.T) {
	m, worker, d := hostFixture(t)
	in := input("nas")
	in.Name = ""
	r, e := m.Create(context.Background(), in)
	if e != nil {
		t.Fatal("name is still required", e)
	}
	public, _ := json.Marshal(r)
	if strings.Contains(string(public), `"name"`) {
		t.Fatal("obsolete name returned", string(public))
	}
	release, e := worker.AcquireUse()
	if e != nil {
		t.Fatal(e)
	}
	defer release()
	report, _ := m.List()
	if !report.Capabilities.InUse || report.Capabilities.Scope != "host" {
		t.Fatal(report.Capabilities)
	}
	if e = m.Delete(context.Background(), "nas"); ErrorCode(e) != "busy" {
		t.Fatal("Worker did not block deletion", e)
	}
	in.Source = "//192.168.110.10/other"
	in.Password = nil
	if _, e = m.Update(context.Background(), "nas", in); ErrorCode(e) != "busy" {
		t.Fatal("Worker did not block mapping change", e)
	}
	mustCreate(t, m, "added-while-running")
	if _, e = worker.Create(context.Background(), input("forbidden")); ErrorCode(e) != "unavailable" {
		t.Fatal("consumer attempted mount management", e)
	}
	if len(worker.copyRecords()) != 0 || len(worker.key) != 0 {
		t.Fatal("Worker received NAS configuration or a credential key")
	}
	for _, name := range []string{"owner.lock", "usage.lock", "ready.json"} {
		b, e := os.ReadFile(filepath.Join(m.opts.RuntimeDir, name))
		if e != nil {
			t.Fatal(e)
		}
		if strings.Contains(string(b), "fixture-pass") || strings.Contains(string(b), "password_cipher") {
			t.Fatal("credential leaked into worker runtime")
		}
	}
	release()
	release()
	if e = m.Delete(context.Background(), "nas"); e != nil {
		t.Fatal("idle Worker still blocks deletion", e)
	}
	if len(d.info) != 1 {
		t.Fatal(d.info)
	}
}

func TestHostMountOwnerRestartPreservesWorkerLeases(t *testing.T) {
	m, worker, d := hostFixture(t)
	mustCreate(t, m, "nas")
	release, e := worker.AcquireUse()
	if e != nil {
		t.Fatal(e)
	}
	defer release()
	oldSession := m.host.session
	if e = New(m.opts, d).Start(context.Background()); ErrorCode(e) != "unavailable" {
		t.Fatal("second controller accepted", e)
	}
	m.Close()
	if _, e = worker.AcquireUse(); ErrorCode(e) != "unavailable" {
		t.Fatal("stale ready marker accepted without owner", e)
	}
	m2 := New(m.opts, d)
	if e = m2.Start(context.Background()); e != nil {
		t.Fatal(e)
	}
	defer m2.Close()
	if m2.host.session == oldSession || onlyRow(t, m2).Status != "mounted" {
		t.Fatal("restart lost live mount or reused stale session")
	}
	if e = m2.Delete(context.Background(), "nas"); ErrorCode(e) != "busy" {
		t.Fatal("restart replaced the lease inode or lost Worker protection", e)
	}
	release()
	if e = m2.Delete(context.Background(), "nas"); e != nil {
		t.Fatal(e)
	}
}

func TestHostMountConsumerRejectsWrongRootAndStaleSession(t *testing.T) {
	m, worker, d := hostFixture(t)
	wrong := t.TempDir()
	other := New(Options{Enabled: true, Consumer: true, Root: wrong, RuntimeDir: m.opts.RuntimeDir}, d)
	if e := other.Start(context.Background()); e != nil {
		t.Fatal(e)
	}
	defer other.Close()
	if _, e := other.AcquireUse(); ErrorCode(e) != "unavailable" {
		t.Fatal("consumer accepted a different host/root mapping", e)
	}
	data, e := os.ReadFile(filepath.Join(m.opts.RuntimeDir, "ready.json"))
	if e != nil {
		t.Fatal(e)
	}
	var status hostReady
	_ = json.Unmarshal(data, &status)
	status.Session = strings.Repeat("0", 32)
	b, _ := json.Marshal(status)
	if e = os.WriteFile(filepath.Join(m.opts.RuntimeDir, "ready.json"), b, 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = worker.AcquireUse(); ErrorCode(e) != "unavailable" {
		t.Fatal("stale session accepted", e)
	}
}

func TestHostMountLateKernelChangeKeepsWorkerBlocked(t *testing.T) {
	m, worker, d := hostFixture(t)
	if e := m.begin("update", "nas"); e != nil {
		t.Fatal(e)
	}
	release, e := m.acquireChange()
	if e != nil {
		t.Fatal(e)
	}
	d.mu.Lock()
	d.pending = true
	d.mu.Unlock()
	release()
	m.end()
	if _, e = worker.AcquireUse(); e == nil {
		t.Fatal("Worker started before late mount syscall settled")
	}
	d.mu.Lock()
	d.pending = false
	d.mu.Unlock()
	until := time.Now().Add(3 * time.Second)
	for time.Now().Before(until) {
		unlock, e := worker.AcquireUse()
		if e == nil {
			unlock()
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("Worker did not recover after helper settlement")
}

func TestHostMountShortStatusProbeDoesNotFailTask(t *testing.T) {
	m, worker, _ := hostFixture(t)
	probe, e := m.host.change()
	if e != nil {
		t.Fatal(e)
	}
	go func() { time.Sleep(20 * time.Millisecond); probe() }()
	release, e := worker.AcquireUse()
	if e != nil {
		t.Fatal("short status probe incorrectly failed a task", e)
	}
	release()
}
