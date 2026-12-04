package networkmount

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func readCatalog(t *testing.T, m *Manager) hostReady {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(m.opts.RuntimeDir, "ready.json"))
	if e != nil {
		t.Fatal(e)
	}
	for _, forbidden := range []string{"password", "cipher", "username", "domain", "fixture-pass"} {
		if strings.Contains(string(b), forbidden) {
			t.Fatal("secret/management field in catalogue", forbidden)
		}
	}
	var c hostReady
	if e = json.Unmarshal(b, &c); e != nil || c.Version != 1 || c.CatalogVersion != 1 || !c.Ready || c.Mounts == nil {
		t.Fatalf("invalid catalogue: %+v %v", c, e)
	}
	return c
}

func TestMountCatalogDynamicKeysAndDirectoryRename(t *testing.T) {
	m, worker, d := hostFixture(t)
	initial := readCatalog(t, m)
	if len(initial.Mounts) != 0 {
		t.Fatal(initial)
	}
	in := input("nas")
	in.Key = "nas_shared"
	r, e := m.Create(context.Background(), in)
	if e != nil || r.Key != "nas_shared" {
		t.Fatal(r, e)
	}
	c := readCatalog(t, m)
	if len(c.Mounts) != 1 || c.Mounts[0].Key != r.Key || c.Mounts[0].Alias != "nas" {
		t.Fatal(c)
	}
	// Repeated calls by a running Worker see newly added mappings, without
	// restarting it or installing an SDK again. Existing mounts remain protected.
	release, e := worker.AcquireUse()
	if e != nil {
		t.Fatal(e)
	}
	mustCreate(t, m, "another")
	if len(readCatalog(t, m).Mounts) != 2 {
		t.Fatal("new mapping was not published")
	}
	in.Password = nil
	in.Key = "changed"
	if _, e = m.Update(context.Background(), "nas", in); ErrorCode(e) != "busy" {
		t.Fatal("key mutation bypassed task protection", e)
	}
	release()
	before := len(d.calls)
	if _, e = m.Update(context.Background(), "nas", in); e != nil {
		t.Fatal(e)
	}
	if len(d.calls) != before {
		t.Fatal("metadata edit remounted the NAS", d.calls[before:])
	}
	// A directory edit by an older client (missing key) preserves its identifier.
	in.Key = ""
	in.Alias = "new-directory"
	r, e = m.Update(context.Background(), "nas", in)
	if e != nil || r.Key != "changed" || r.Alias != "new-directory" {
		t.Fatal(r, e)
	}
	if e = m.Delete(context.Background(), "new-directory"); e != nil {
		t.Fatal(e)
	}
	c = readCatalog(t, m)
	if len(c.Mounts) != 1 || c.Mounts[0].Key != "another" {
		t.Fatal("deleted mapping remained in catalogue", c)
	}
}

func TestMountKeyValidationAndUniqueness(t *testing.T) {
	m, _, d := hostFixture(t)
	mustCreate(t, m, "nas")
	before := len(d.calls)
	in := input("second")
	in.Key = "nas"
	if _, e := m.Create(context.Background(), in); ErrorCode(e) != "conflict" {
		t.Fatal("duplicate key accepted", e)
	}
	in.Key = "../outside"
	if _, e := m.Create(context.Background(), in); ErrorCode(e) != "invalid" {
		t.Fatal("invalid key accepted", e)
	}
	d.put(MountInfo{Target: filepath.Join(m.opts.Root, "external"), Source: "//nas/share", Root: "/", FSType: "cifs"})
	in.Key = "external"
	if _, e := m.Create(context.Background(), in); ErrorCode(e) != "conflict" {
		t.Fatal("discovered key shadowed", e)
	}
	if len(d.calls) != before {
		t.Fatal("invalid metadata caused a NAS operation")
	}
}

func TestMountLegacyKeysMigrateWithoutCredentialsChanges(t *testing.T) {
	m, _, d := hostFixture(t)
	mustCreate(t, m, "nas")
	r := m.copyRecords()["nas"]
	cipher := r.PasswordCipher
	r.Key, r.Name = "", "Old display name, not a valid or unique key"
	if e := m.save(map[string]record{"nas": r}); e != nil {
		t.Fatal(e)
	}
	m.Close()
	next := New(m.opts, d)
	if e := next.Start(context.Background()); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(next.Close)
	got := next.copyRecords()["nas"]
	if got.Key != "nas" || got.PasswordCipher != cipher || got.Name != r.Name {
		t.Fatal("legacy mapping/credentials were changed")
	}
	if readCatalog(t, next).Mounts[0].Key != "nas" {
		t.Fatal("migrated mapping missing")
	}
}

func TestCatalogPublicationFailureInvalidatesOwner(t *testing.T) {
	m, worker, _ := hostFixture(t)
	mustCreate(t, m, "nas")
	// Atomic replacement must fail even as root, without corrupting credentials.
	name := filepath.Join(m.opts.RuntimeDir, "ready.json")
	if e := os.Remove(name); e != nil {
		t.Fatal(e)
	}
	if e := os.Mkdir(name, 0700); e != nil {
		t.Fatal(e)
	}
	if _, e := m.Create(context.Background(), input("second")); ErrorCode(e) != "state_failed" {
		t.Fatal("catalog failure hidden", e)
	}
	if _, e := worker.AcquireUse(); ErrorCode(e) != "unavailable" {
		t.Fatal("stale owner still accepted", e)
	}
	if m.cap.Ready || len(m.copyRecords()) != 2 {
		t.Fatal("committed mapping was misrepresented")
	}
}

func TestMountTaskEnvironmentUsesCurrentNodeOnly(t *testing.T) {
	m, worker, _ := hostFixture(t)
	inherited := []string{"PATH=/bin", "CRAWLABLITE_MOUNT_ROOT=/forged", "CRAWLABLITE_MOUNT_RUNTIME=/master/secret", "CRAWLABLITE_MOUNT_FAKE=1"}
	for _, node := range []*Manager{m, worker} {
		want := []string{"PATH=/bin", "CRAWLABLITE_MOUNT_ROOT=" + node.opts.Root, "CRAWLABLITE_MOUNT_RUNTIME=" + node.opts.RuntimeDir}
		if got := node.TaskEnvironment(inherited); !reflect.DeepEqual(got, want) {
			t.Fatal(got)
		}
	}
	disabled := New(Options{}, &fakeDriver{})
	if got := disabled.TaskEnvironment(inherited); !reflect.DeepEqual(got, []string{"PATH=/bin"}) {
		t.Fatal("remote/disabled node inherited Master's mapping", got)
	}
}

func TestMountCatalogSupportsFullMountLimit(t *testing.T) {
	m, worker, _ := hostFixture(t)
	for i := 0; i < MaxMounts; i++ {
		in := input("share-" + strconv.Itoa(i))
		in.Source = "//nas/shared/" + strings.Repeat("a", 200)
		if _, e := m.Create(context.Background(), in); e != nil {
			t.Fatal(e)
		}
	}
	b, e := os.ReadFile(filepath.Join(m.opts.RuntimeDir, "ready.json"))
	if e != nil || len(b) <= 4096 || len(readCatalog(t, m).Mounts) != MaxMounts {
		t.Fatal("catalogue fixture did not exceed the legacy status limit", e, len(b))
	}
	release, e := worker.AcquireUse()
	if e != nil {
		t.Fatal("Worker rejected a full catalogue", e)
	}
	release()
}
