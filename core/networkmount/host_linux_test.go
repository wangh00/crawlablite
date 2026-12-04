//go:build linux

package networkmount

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestHostLinuxLeaseChild(t *testing.T) {
	name := os.Getenv("CRAWLABLITE_TEST_HOST_LEASE")
	if name == "" {
		t.Skip("explicit disposable lease child only")
	}
	release, e := openLocalLease(name, false, true)
	if e != nil {
		t.Fatal(e)
	}
	defer release()
	_, _ = os.Stdout.WriteString("LEASE_READY\n")
	time.Sleep(20 * time.Second)
}

func TestHostLinuxCrossProcessTaskLeaseAndCrashRelease(t *testing.T) {
	m, _, _ := hostFixture(t)
	mustCreate(t, m, "nas")
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	child := exec.CommandContext(ctx, exe, "-test.run=^TestHostLinuxLeaseChild$", "-test.timeout=25s")
	child.Env = append(os.Environ(), "CRAWLABLITE_TEST_HOST_LEASE="+filepath.Join(m.opts.RuntimeDir, "usage.lock"))
	pipe, e := child.StdoutPipe()
	if e != nil {
		t.Fatal(e)
	}
	if e = child.Start(); e != nil {
		t.Fatal(e)
	}
	defer child.Process.Kill()
	scanner := bufio.NewScanner(pipe)
	ready := false
	for scanner.Scan() {
		if scanner.Text() == "LEASE_READY" {
			ready = true
			break
		}
	}
	if !ready {
		t.Fatal("disposable child did not hold its lease")
	}
	if e = m.Delete(context.Background(), "nas"); ErrorCode(e) != "busy" {
		t.Fatal("separate process did not protect mount", e)
	}
	if e = child.Process.Kill(); e != nil {
		t.Fatal(e)
	}
	_ = child.Wait()
	if e = m.Delete(context.Background(), "nas"); e != nil {
		t.Fatal("lease survived process exit", e)
	}
}

func fixtureSignal(t *testing.T, name string) {
	t.Helper()
	if e := os.WriteFile(filepath.Join("/fixture/control", name), []byte("ok"), 0600); e != nil {
		t.Fatal(e)
	}
}
func fixtureWait(t *testing.T, name string) {
	t.Helper()
	until := time.Now().Add(40 * time.Second)
	for time.Now().Before(until) {
		if _, e := os.Stat(filepath.Join("/fixture/control", name)); e == nil {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("timed out waiting for disposable fixture phase", name)
}

func TestHostLinuxSharedControllerFixture(t *testing.T) {
	if os.Getenv("CRAWLABLITE_HOST_SHARING_FIXTURE") != "disposable-samba-only" {
		t.Skip("isolated same-host controller fixture disabled")
	}
	m := New(Options{Enabled: true, Root: "/fixture/storage", StateDir: "/fixture/state", WorkDir: "/run/network-mount-fixture", RuntimeDir: "/fixture/runtime"}, SystemDriver{})
	defer m.Close()
	ctx := context.Background()
	if e := m.Start(ctx); e != nil {
		t.Fatal(e)
	}
	pass := "fixture-pass,with-punctuation"
	in := Input{Source: "//crawlablite-smb-fixture/shared", Alias: "shared", Username: "fixture", Password: &pass, TestWrite: true}
	if _, e := m.Create(ctx, in); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile("/fixture/storage/shared/master.txt", []byte("master-output"), 0600); e != nil {
		t.Fatal(e)
	}
	fixtureSignal(t, "owner-ready")
	fixtureWait(t, "worker-holding")
	if e := m.Delete(ctx, "shared"); ErrorCode(e) != "busy" {
		t.Fatal("cross-container Worker did not block delete", e)
	}
	in.Alias = "renamed"
	in.Password = nil
	if _, e := m.Update(ctx, "shared", in); ErrorCode(e) != "busy" {
		t.Fatal("cross-container Worker did not block edit", e)
	}
	report, e := m.List()
	if e != nil || !report.Capabilities.InUse {
		t.Fatal("Worker use not visible", e)
	}
	added := in
	added.Alias = "added-while-running"
	added.Password = &pass
	if _, e = m.Create(ctx, added); e != nil {
		t.Fatal("new independent alias blocked by active Worker", e)
	}
	fixtureSignal(t, "blocked-proven")
	fixtureWait(t, "worker-released")
	if _, e = m.Update(ctx, "shared", in); e != nil {
		t.Fatal(e)
	}
	ro := added
	ro.Alias = "readonly"
	ro.ReadOnly = true
	ro.TestWrite = false
	if _, e = m.Create(ctx, ro); e != nil {
		t.Fatal(e)
	}
	fixtureSignal(t, "alias-updated")
	fixtureWait(t, "worker-done")
	for _, id := range []string{"readonly", "renamed", "added-while-running"} {
		if e = m.Delete(ctx, id); e != nil {
			t.Fatal(id, e)
		}
	}
	m.Close()
	fixtureSignal(t, "owner-done")
	t.Log("Verified credential-free same-host Workers, real CIFS sharing, dynamic propagation, cross-container edit/delete protection, and preserved NAS files")
}

func fixtureConsumer(t *testing.T) *Manager {
	t.Helper()
	raw, e := os.ReadFile("/proc/self/status")
	if e != nil {
		t.Fatal(e)
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, "CapEff:") {
			n, e := strconv.ParseUint(strings.TrimSpace(strings.TrimPrefix(line, "CapEff:")), 16, 64)
			if e != nil || n&(1<<21) != 0 || n&(1<<2) != 0 {
				t.Fatal("Worker unexpectedly has extra mount capabilities")
			}
		}
	}
	for _, secretPath := range []string{"/fixture/state", "/run/crawlablite-host-netns"} {
		if _, e := os.Stat(secretPath); !os.IsNotExist(e) {
			t.Fatal("Worker can see controller secrets or host namespace", secretPath, e)
		}
	}
	if e := os.WriteFile("/fixture/runtime/must-not-write", []byte("blocked"), 0600); e == nil {
		t.Fatal("Worker coordination mapping is writable")
	}
	m := New(Options{Enabled: true, Consumer: true, Root: "/fixture/storage", RuntimeDir: "/fixture/runtime"}, SystemDriver{})
	if e := m.Start(context.Background()); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(m.Close)
	if e := os.Mkdir("/fixture/storage/local-fallback", 0700); e == nil {
		t.Fatal("unmounted root is writable in Worker")
	}
	return m
}

func TestHostLinuxLateWorkerFixture(t *testing.T) {
	if os.Getenv("CRAWLABLITE_HOST_LATE_WORKER_FIXTURE") != "disposable-samba-only" {
		t.Skip("isolated late Worker fixture disabled")
	}
	m := fixtureConsumer(t)
	release, e := m.AcquireUse()
	if e != nil {
		t.Fatal(e)
	}
	defer release()
	b, e := os.ReadFile("/fixture/storage/shared/master.txt")
	if e != nil || string(b) != "master-output" {
		t.Fatal("existing child mount not inherited", e)
	}
	if e = os.WriteFile("/fixture/storage/shared/late-worker.txt", []byte("late-worker-output"), 0600); e != nil {
		t.Fatal("read-only root made existing NAS child read-only", e)
	}
	t.Log("Verified Worker started after an existing mount can write its NAS child while root/coordination stay read-only")
}

func TestHostLinuxSharedWorkerFixture(t *testing.T) {
	if os.Getenv("CRAWLABLITE_HOST_WORKER_FIXTURE") != "disposable-samba-only" {
		t.Skip("isolated same-host Worker fixture disabled")
	}
	m := fixtureConsumer(t)
	fixtureWait(t, "owner-ready")
	release, e := m.AcquireUse()
	if e != nil {
		t.Fatal(e)
	}
	defer release()
	b, e := os.ReadFile("/fixture/storage/shared/master.txt")
	if e != nil || string(b) != "master-output" {
		t.Fatal("Master output not visible to Worker", e)
	}
	if e = os.WriteFile("/fixture/storage/shared/worker.txt", []byte("worker-output"), 0600); e != nil {
		t.Fatal(e)
	}
	fixtureSignal(t, "worker-holding")
	fixtureWait(t, "blocked-proven")
	if e = os.WriteFile("/fixture/storage/added-while-running/worker-dynamic.txt", []byte("dynamic-output"), 0600); e != nil {
		t.Fatal("new mount not propagated while Worker runs", e)
	}
	release()
	fixtureSignal(t, "worker-released")
	fixtureWait(t, "alias-updated")
	if b, e = os.ReadFile("/fixture/storage/renamed/worker.txt"); e != nil || string(b) != "worker-output" {
		t.Fatal("edited alias not propagated", e)
	}
	if e = os.WriteFile("/fixture/storage/renamed/worker-edited.txt", []byte("edited-output"), 0600); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile("/fixture/storage/readonly/must-not-write", []byte("blocked"), 0600); e == nil {
		t.Fatal("read-only NAS flag not propagated")
	}
	fixtureSignal(t, "worker-done")
	fixtureWait(t, "owner-done")
	if e = os.MkdirAll("/fixture/storage/renamed/fallback", 0700); e == nil {
		t.Fatal("removed mount silently became local output in Worker")
	}
	if _, e = m.AcquireUse(); ErrorCode(e) != "unavailable" {
		t.Fatal("Worker used stale ready state after owner stopped", e)
	}
	t.Log("Verified early Worker dynamic mounts, NAS read/write, readonly/removal propagation, shared task lease, no local fallback and stopped-owner detection")
}
