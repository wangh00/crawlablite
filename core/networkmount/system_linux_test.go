//go:build linux

package networkmount

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMountLinuxHelperCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer cancel()
	started := time.Now()
	_, e := command(ctx, "sh", "-c", "sleep 20 & wait")
	if ErrorCode(e) != "timeout" || time.Since(started) > time.Second {
		t.Fatal("helper cancellation did not return promptly", e)
	}
	until := time.Now().Add(3 * time.Second)
	for len(commandSlots) != 0 && time.Now().Before(until) {
		time.Sleep(10 * time.Millisecond)
	}
	if len(commandSlots) != 0 || (SystemDriver{}).Pending() {
		t.Fatal("cancelled helper or pending state was not reaped")
	}
}

// Explicit disposable Samba fixture only. It must never target the user's NAS.
func TestMountLinuxFilesystemFixture(t *testing.T) {
	if os.Getenv("CRAWLABLITE_MOUNT_KERNEL_FIXTURE") != "disposable-samba-only" {
		t.Skip("isolated Linux mount fixture disabled")
	}
	root := "/fixture/storage"
	opts := Options{Enabled: true, Root: root, StateDir: "/fixture/state", WorkDir: "/run/network-mount-fixture", RuntimeDir: "/fixture/runtime"}
	d := SystemDriver{}
	m := New(opts, d)
	defer m.Close()
	ctx := context.Background()
	if e := m.Start(ctx); e != nil {
		t.Fatal(e)
	}
	if e := os.Mkdir(filepath.Join(root, "must-not-write-local"), 0700); e == nil {
		t.Fatal("unmounted management root is writable")
	}
	pass := "fixture-pass,with-punctuation"
	in := Input{Name: "Disposable NAS", Source: "//crawlablite-smb-fixture/shared", Alias: "nas", Username: "fixture", Password: &pass, TestWrite: true}
	r, e := m.Create(ctx, in)
	if e != nil {
		debugFixture(t, m, in)
		t.Fatal(e)
	}
	if r.Status != "mounted" || r.Writable == nil || !*r.Writable {
		t.Fatal(r)
	}
	proof := filepath.Join(root, "nas", "proof.txt")
	if e = os.WriteFile(proof, []byte("saved-directly-through-cifs"), 0600); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(proof)
	if e != nil || string(b) != "saved-directly-through-cifs" {
		t.Fatal(string(b), e)
	}
	wrong := "fixture-incorrect-password"
	bad := in
	bad.Password = &wrong
	if _, e = m.Update(ctx, "nas", bad); ErrorCode(e) != "needs_auth" {
		t.Fatal("wrong password accepted", e)
	}
	if onlyRow(t, m).Status != "mounted" {
		t.Fatal("credential failure disturbed active mount")
	}
	release, e := m.AcquireUse()
	if e != nil {
		t.Fatal(e)
	}
	if e = m.Delete(ctx, "nas"); ErrorCode(e) != "busy" {
		t.Fatal("active task did not block unmount", e)
	}
	release()
	in.Alias = "renamed"
	in.Password = nil
	in.TestWrite = false
	r, e = m.Update(ctx, "nas", in)
	if e != nil {
		t.Fatal(e)
	}
	b, e = os.ReadFile(filepath.Join(root, "renamed", "proof.txt"))
	if e != nil || string(b) != "saved-directly-through-cifs" {
		t.Fatal("path edit lost access", e)
	}
	in.ReadOnly = true
	r, e = m.Update(ctx, "renamed", in)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(root, "renamed", "must-not-write.txt"), []byte("blocked"), 0600); e == nil {
		t.Fatal("read-only NAS is writable")
	}
	in.ReadOnly = false
	r, e = m.Update(ctx, "renamed", in)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = m.Check(ctx, "renamed", false); e != nil {
		t.Fatal(e)
	}
	if e = os.Mkdir(filepath.Join(root, "renamed", "subdir"), 0770); e != nil {
		t.Fatal(e)
	}
	sub := in
	sub.Alias = "subdirectory"
	sub.Source = "//crawlablite-smb-fixture/shared/subdir"
	sub.Password = &pass
	sub.TestWrite = true
	if _, e = m.Create(ctx, sub); e != nil {
		raw, _ := os.ReadFile("/proc/self/mountinfo")
		for _, line := range strings.Split(string(raw), "\n") {
			if strings.Contains(line, " - cifs ") {
				t.Log("fixture raw mountinfo", line)
			}
		}
		infos, _ := d.Mounts()
		for _, info := range infos {
			if info.FSType == "cifs" {
				t.Logf("fixture CIFS mount: %+v normalized=%q", info, mountSource(info))
			}
		}
		t.Fatal("SMB subdirectory mount", e)
	}
	if e = os.WriteFile(filepath.Join(root, "subdirectory", "nested.txt"), []byte("subdirectory-output"), 0600); e != nil {
		t.Fatal(e)
	}
	if b, e = os.ReadFile(filepath.Join(root, "renamed", "subdir", "nested.txt")); e != nil || string(b) != "subdirectory-output" {
		t.Fatal("subdirectory path mismatch", e)
	}
	if e = m.Delete(ctx, "subdirectory"); e != nil {
		t.Fatal(e)
	}
	if e = m.Delete(ctx, "renamed"); e != nil {
		t.Fatal(e)
	}
	if e = os.MkdirAll(filepath.Join(root, "renamed", "fallback"), 0700); e == nil {
		t.Fatal("deleted mount silently fell back to local storage")
	}
	report, e := m.List()
	if e != nil || len(report.Mounts) != 0 {
		t.Fatal(report, e)
	}
	infos, e := d.Mounts()
	if e != nil {
		t.Fatal(e)
	}
	for _, i := range infos {
		if strings.Contains(i.Target, "stage-") || strings.Contains(i.Target, "rollback-") {
			t.Fatal("temporary mount leaked", i)
		}
	}
	// Leave a final mount for the host-side harness to verify two-way propagation
	// and data preservation after recreating the fixture client container.
	in.Alias = "retained"
	in.Password = &pass
	if _, e = m.Create(ctx, in); e != nil {
		t.Fatal(e)
	}
	t.Log("Verified real CIFS read/write, wrong credentials, alias edit, readonly changes, task-use lock, deletion and no local fallback; final fixture mount retained for host propagation check")
}

func debugFixture(t *testing.T, m *Manager, in Input) {
	// Disposable fixture only: expose command diagnostics without adding any
	// production stderr logger or ever inspecting the user's NAS credentials.
	if os.Getenv("CRAWLABLITE_MOUNT_KERNEL_FIXTURE") != "disposable-samba-only" {
		return
	}
	stage, e := m.tempDir("diagnostic-")
	if e != nil {
		return
	}
	defer m.cleanupTemp(stage)
	r := record{Username: in.Username, Domain: in.Domain}
	cred, clean, e := credentials(m.opts.WorkDir, r, *in.Password)
	if e != nil {
		return
	}
	defer clean()
	out, e := command(context.Background(), "mount.cifs", in.Source, stage, "-o", "credentials="+cred+",iocharset=utf8,nosuid,nodev,noexec,nosharesock,rw")
	t.Logf("fixture raw mount result: %v; %s", e, out)
	if e == nil {
		t.Log("fixture probe result", m.driver.Probe(context.Background(), stage, true))
		if e = m.ensureTarget("diagnostic"); e == nil {
			out, e = command(context.Background(), "mount", "--move", stage, filepath.Join(m.opts.Root, "diagnostic"))
			t.Logf("fixture raw move result: %v; %s", e, out)
			if e == nil {
				_ = m.driver.Unmount(context.Background(), filepath.Join(m.opts.Root, "diagnostic"))
			}
		}
	}
}

func TestMountLinuxRecreatedContainerFixture(t *testing.T) {
	if os.Getenv("CRAWLABLITE_MOUNT_RESTORE_FIXTURE") != "disposable-samba-only" {
		t.Skip("isolated restore fixture disabled")
	}
	opts := Options{Enabled: true, Root: "/fixture/storage", StateDir: "/fixture/state", WorkDir: "/run/network-mount-fixture", RuntimeDir: "/fixture/runtime"}
	m := New(opts, SystemDriver{})
	defer func() { m.Close() }()
	if e := m.Start(context.Background()); e != nil {
		t.Fatal(e)
	}
	r := onlyRow(t, m)
	if r.ID != "retained" || r.Status != "mounted" {
		t.Fatal(r)
	}
	proof := filepath.Join(opts.Root, "retained", "proof.txt")
	b, e := os.ReadFile(proof)
	if e != nil || string(b) != "saved-directly-through-cifs" {
		t.Fatal("NAS connection not restored in recreated network namespace", e)
	}
	if e = os.WriteFile(filepath.Join(opts.Root, "retained", "after-recreate.txt"), []byte("recreated-client-can-write"), 0600); e != nil {
		t.Fatal(e)
	}
	if m.records["retained"].NetworkNamespace != m.opts.Namespace {
		t.Fatal("new network namespace not persisted")
	}
	// Simulate a host reboot losing its kernel mount but retaining only the
	// encrypted, host-local state. Recovery must use the saved NAS credentials.
	if e := m.driver.Unmount(context.Background(), filepath.Join(opts.Root, "retained")); e != nil {
		t.Fatal(e)
	}
	m.Close()
	m = New(opts, SystemDriver{})
	if e := m.Start(context.Background()); e != nil {
		t.Fatal("saved credential recovery", e)
	}
	if r := onlyRow(t, m); r.Status != "mounted" || !r.HasCredentials {
		t.Fatal("saved credentials did not restore the missing mount", r)
	}
	if b, e = os.ReadFile(proof); e != nil || string(b) != "saved-directly-through-cifs" {
		t.Fatal("restored mount lost NAS access", e)
	}
	if e := m.Delete(context.Background(), "retained"); e != nil {
		t.Fatal(e)
	}
	t.Log("Verified recreated container reuses the host-network CIFS connection; encrypted credentials restore a missing kernel mount; NAS files are preserved")
}
