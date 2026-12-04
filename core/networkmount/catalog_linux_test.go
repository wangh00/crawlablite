//go:build linux

package networkmount

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Requires an explicitly started disposable Samba service. No production NAS,
// platform database, project directory or credentials are used by this fixture.
func TestMountLinuxSDKCatalogFixture(t *testing.T) {
	if os.Getenv("CRAWLABLITE_MOUNT_SDK_FIXTURE") != "disposable-samba-only" {
		t.Skip("isolated SDK/CIFS fixture disabled")
	}
	m := New(Options{Enabled: true, Root: "/fixture/storage", StateDir: "/fixture/state", WorkDir: "/run/sdk-mount-fixture", RuntimeDir: "/fixture/runtime"}, SystemDriver{})
	defer m.Close()
	ctx := context.Background()
	if e := m.Start(ctx); e != nil {
		t.Fatal(e)
	}
	python := func(code string) {
		t.Helper()
		cmd := exec.Command("python", "-B", "-c", "import sys; sys.path.insert(0, '/fixture/source/sdk/python'); from crawlablite import mount_path, MountReadOnlyError, MountNotFoundError; "+code)
		cmd.Env = m.TaskEnvironment(os.Environ())
		if out, e := cmd.CombinedOutput(); e != nil {
			t.Fatalf("SDK/CIFS probe failed: %v\n%s", e, out)
		}
	}
	pass := "fixture-pass,with-punctuation"
	in := Input{Key: "nas_shared", Source: "//crawlablite-smb-fixture/shared", Alias: "nas", Username: "fixture", Password: &pass}
	if _, e := m.Create(ctx, in); e != nil {
		t.Fatal(e)
	}
	python(`p = mount_path('nas_shared', writable=True); assert str(p) == '/fixture/storage/nas'; assert p == mount_path(source=r'\\crawlablite-smb-fixture\shared'); (p / 'sdk-proof.txt').write_text('sdk-to-real-cifs', encoding='utf-8')`)
	in.Alias, in.Password, in.Key = "renamed", nil, ""
	if r, e := m.Update(ctx, "nas", in); e != nil || r.Key != "nas_shared" {
		t.Fatal("directory rename lost SDK key", r, e)
	}
	python(`p = mount_path('nas_shared', writable=True); assert str(p) == '/fixture/storage/renamed'; assert (p / 'sdk-proof.txt').read_text(encoding='utf-8') == 'sdk-to-real-cifs'`)
	in.ReadOnly = true
	if _, e := m.Update(ctx, "renamed", in); e != nil {
		t.Fatal(e)
	}
	python("\ntry:\n mount_path('nas_shared', writable=True)\nexcept MountReadOnlyError:\n pass\nelse:\n raise AssertionError('read-only mount accepted for writing')\n")
	if e := m.Delete(ctx, "renamed"); e != nil {
		t.Fatal(e)
	}
	python("\ntry:\n mount_path('nas_shared')\nexcept MountNotFoundError:\n pass\nelse:\n raise AssertionError('deleted mapping returned a path')\n")
	if e := os.WriteFile(filepath.Join(m.opts.Root, "renamed", "must-not-fall-back.txt"), []byte("bad"), 0600); e == nil {
		t.Fatal("removed share fell back to local writes")
	}
	readCatalog(t, m)
}
