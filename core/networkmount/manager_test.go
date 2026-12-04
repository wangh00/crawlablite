package networkmount

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeDriver struct {
	mu         sync.Mutex
	info       map[string]MountInfo
	calls      []string
	fails      map[string]error
	probe      func(string, bool) error
	beforeMove func()
	nextID     int
	pending    bool
}

func (f *fakeDriver) Capability() error { return nil }
func (f *fakeDriver) Pending() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.pending
}
func (f *fakeDriver) Mounts() ([]MountInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []MountInfo{}
	for _, r := range f.info {
		out = append(out, r)
	}
	return out, nil
}
func (f *fakeDriver) Prepare(ctx context.Context, root, work string) error {
	return os.MkdirAll(filepath.Join(work, "view"), 0700)
}
func (f *fakeDriver) act(name string) error {
	f.calls = append(f.calls, name)
	if e := f.fails[name]; e != nil {
		delete(f.fails, name)
		return e
	}
	return nil
}
func (f *fakeDriver) Mount(ctx context.Context, source, target, credentials string, ro bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if e := f.act("mount"); e != nil {
		return e
	}
	b, e := os.ReadFile(credentials)
	if e != nil {
		return e
	}
	if !strings.Contains(string(b), "password=fixture-pass,with-punctuation") {
		return fail("needs_auth", "fixture rejected credentials")
	}
	f.nextID++
	f.info[target] = MountInfo{ID: f.nextID, Target: target, Source: source, Root: "/", FSType: "cifs", ReadOnly: ro}
	return nil
}
func (f *fakeDriver) Unmount(ctx context.Context, target string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if e := f.act("unmount"); e != nil {
		return e
	}
	delete(f.info, target)
	return nil
}
func (f *fakeDriver) Move(ctx context.Context, from, to string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.beforeMove != nil {
		f.beforeMove()
		f.beforeMove = nil
	}
	if e := f.act("move"); e != nil {
		return e
	}
	r, ok := f.info[from]
	if !ok {
		return errors.New("missing staged filesystem")
	}
	r.Target = to
	f.info[to] = r
	delete(f.info, from)
	return nil
}
func (f *fakeDriver) Bind(ctx context.Context, from, to string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if e := f.act("bind"); e != nil {
		return e
	}
	r, ok := f.info[from]
	if !ok {
		return errors.New("missing bind source")
	}
	r.Target = to
	f.nextID++
	r.ID = f.nextID
	f.info[to] = r
	return nil
}
func (f *fakeDriver) Probe(ctx context.Context, target string, write bool) error {
	f.mu.Lock()
	e := f.act("probe")
	hook := f.probe
	f.mu.Unlock()
	if e != nil {
		return e
	}
	if hook != nil {
		return hook(target, write)
	}
	return nil
}
func (f *fakeDriver) put(r MountInfo) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nextID++
	r.ID = f.nextID
	f.info[r.Target] = r
}
func fixture(t *testing.T) (*Manager, *fakeDriver) {
	t.Helper()
	base := t.TempDir()
	root := filepath.Join(base, "storage")
	if e := os.Mkdir(root, 0750); e != nil {
		t.Fatal(e)
	}
	d := &fakeDriver{info: map[string]MountInfo{}, fails: map[string]error{}}
	m := New(Options{Enabled: true, Root: root, StateDir: filepath.Join(base, "state"), WorkDir: filepath.Join(base, "work")}, d)
	if e := m.Start(context.Background()); e != nil {
		t.Fatal(e)
	}
	return m, d
}
func input(alias string) Input {
	pass := "fixture-pass,with-punctuation"
	return Input{Name: "Fixture NAS", Source: `\\192.168.110.10\shared`, Alias: alias, Username: "fixture", Password: &pass}
}
func mustCreate(t *testing.T, m *Manager, alias string) Row {
	t.Helper()
	r, e := m.Create(context.Background(), input(alias))
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func onlyRow(t *testing.T, m *Manager) Row {
	t.Helper()
	r, e := m.List()
	if e != nil || len(r.Mounts) != 1 {
		t.Fatalf("list: %+v %v", r, e)
	}
	return r.Mounts[0]
}

func TestMountValidationAndMountInfo(t *testing.T) {
	for _, source := range []string{`\\192.168.110.10\shared`, "//nas.example/shared/path with spaces", "//NAS/shared/中文"} {
		if _, e := NormalizeSource(source); e != nil {
			t.Fatal(source, e)
		}
	}
	for _, source := range []string{"/etc/passwd", "smb://user:pass@nas/shared", "//999.999.1.2/share", "//nas/../etc", "//nas/share/../../x", "//nas/share,credentials=x", "//nas/share\npassword=x", "//nas:445/share", "//nas//x", "//nas/share//x"} {
		if _, e := NormalizeSource(source); e == nil {
			t.Fatalf("accepted %q", source)
		}
	}
	for _, alias := range []string{"../x", "/etc", "a/b", "UPPER", "..", "", strings.Repeat("a", 49)} {
		in := input(alias)
		if _, e := validateInput(in); e == nil {
			t.Fatal("accepted alias", alias)
		}
	}
	in := input("nas")
	in.Password = new(string)
	*in.Password = "secret\nusername=admin"
	if _, e := validateInput(in); e == nil {
		t.Fatal("credential injection accepted")
	}
	data := "41 22 0:40 /subdir /mnt/storage/nas\\040one rw,nosuid shared:12 - cifs //nas/shared rw,username=user\n42 22 0:41 / /mnt/storage/readonly ro shared:16 - cifs //nas/other rw\n"
	rows, e := ParseMountInfo(strings.NewReader(data))
	if e != nil || len(rows) != 2 {
		t.Fatal(rows, e)
	}
	if rows[0].Target != "/mnt/storage/nas one" || !rows[0].Shared || mountSource(rows[0]) != "//nas/shared/subdir" || !rows[1].ReadOnly {
		t.Fatal(rows)
	}
	if _, e = ParseMountInfo(strings.NewReader("broken\n")); e == nil {
		t.Fatal("accepted invalid mountinfo")
	}
}
func TestMountCreateListDeleteAndLocalEncryption(t *testing.T) {
	m, d := fixture(t)
	in := input("nas")
	in.TestWrite = true
	r, e := m.Create(context.Background(), in)
	if e != nil {
		t.Fatal(e)
	}
	if r.Status != "mounted" || r.Writable == nil || !*r.Writable || !r.HasCredentials || r.Source != `\\192.168.110.10\shared` {
		t.Fatalf("row %+v", r)
	}
	b, e := os.ReadFile(filepath.Join(m.opts.StateDir, "mounts.json"))
	if e != nil {
		t.Fatal(e)
	}
	if strings.Contains(string(b), *in.Password) {
		t.Fatal("plaintext password persisted")
	}
	api, _ := json.Marshal(onlyRow(t, m))
	if strings.Contains(string(api), "password_cipher") || strings.Contains(string(api), *in.Password) {
		t.Fatal("secret returned through API")
	}
	entries, _ := os.ReadDir(m.opts.WorkDir)
	for _, x := range entries {
		if strings.HasPrefix(x.Name(), "credentials-") {
			t.Fatal("temporary credential leaked")
		}
	}
	if runtime.GOOS == "linux" {
		for _, name := range []string{"mounts.json", "credentials.key"} {
			s, _ := os.Stat(filepath.Join(m.opts.StateDir, name))
			if s.Mode().Perm() != 0600 {
				t.Fatal("secret file mode", s.Mode())
			}
		}
	}
	before := len(d.calls)
	if _, e = m.List(); e != nil {
		t.Fatal(e)
	}
	if len(d.calls) != before {
		t.Fatal("GET performed a mutation or network probe")
	}
	if e = m.Delete(context.Background(), "nas"); e != nil {
		t.Fatal(e)
	}
	report, _ := m.List()
	if len(report.Mounts) != 0 {
		t.Fatal("deleted record remained")
	}
	if _, ok, _ := m.actual("nas"); ok {
		t.Fatal("deleted mount remained")
	}
	if len(d.info) != 0 {
		t.Fatal("staging mount leaked", d.info)
	}
}
func TestMountCredentialFailureAndNoPartialRegistration(t *testing.T) {
	m, d := fixture(t)
	d.fails["mount"] = fail("needs_auth", "Access rejected")
	if _, e := m.Create(context.Background(), input("nas")); ErrorCode(e) != "needs_auth" {
		t.Fatal(e)
	}
	r, _ := m.List()
	if len(r.Mounts) != 0 || len(d.info) != 0 {
		t.Fatal("failed mount was registered or leaked")
	}
	if _, e := m.Create(context.Background(), input("nas")); e != nil {
		t.Fatal("retry failed", e)
	}
	if _, e := m.Create(context.Background(), input("nas")); ErrorCode(e) != "conflict" {
		t.Fatal("duplicate create accepted", e)
	}
}
func TestMountTaskUseLocksMappingChangesButAllowsNewAndRename(t *testing.T) {
	m, _ := fixture(t)
	mustCreate(t, m, "nas")
	release, e := m.AcquireUse()
	if e != nil {
		t.Fatal(e)
	}
	if e = m.Delete(context.Background(), "nas"); ErrorCode(e) != "busy" {
		t.Fatal(e)
	}
	in := input("nas")
	in.Password = nil
	in.Name = "Renamed"
	if _, e = m.Update(context.Background(), "nas", in); e != nil {
		t.Fatal("metadata edit blocked", e)
	}
	in.Source = "//192.168.110.10/changed"
	if _, e = m.Update(context.Background(), "nas", in); ErrorCode(e) != "busy" {
		t.Fatal("mapping changed during task", e)
	}
	mustCreate(t, m, "nas2")
	release()
	release()
	if _, e = m.Update(context.Background(), "nas", in); e != nil {
		t.Fatal("idle mapping update", e)
	}
}
func TestMountUpdateSourceAliasCredentialsAndReadonly(t *testing.T) {
	m, _ := fixture(t)
	mustCreate(t, m, "old")
	in := input("new")
	in.Source = "//192.168.110.10/other/subdir"
	in.ReadOnly = true
	in.Password = nil
	r, e := m.Update(context.Background(), "old", in)
	if e != nil {
		t.Fatal(e)
	}
	if r.Alias != "new" || !r.ReadOnly || r.Status != "mounted" || onlyRow(t, m).ID != "new" {
		t.Fatal(r)
	}
	if _, ok, _ := m.actual("old"); ok {
		t.Fatal("old alias remained mounted")
	}
	in.Username = "changed"
	if _, e = m.Update(context.Background(), "new", in); ErrorCode(e) != "needs_auth" {
		t.Fatal("old password reused for new account", e)
	}
	if _, e = m.Check(context.Background(), "new", true); ErrorCode(e) != "invalid" {
		t.Fatal(e)
	}
}
func TestMountEditAndDeleteRollback(t *testing.T) {
	for _, mode := range []string{"move", "unmount", "save"} {
		t.Run(mode, func(t *testing.T) {
			m, d := fixture(t)
			mustCreate(t, m, "nas")
			in := input("new")
			in.Password = nil
			in.Source = "//192.168.110.10/other"
			if mode == "save" {
				d.beforeMove = func() {
					p := filepath.Join(m.opts.StateDir, "mounts.json")
					if e := os.Rename(p, p+".original"); e != nil {
						t.Fatal(e)
					}
					if e := os.Mkdir(p, 0700); e != nil {
						t.Fatal(e)
					}
				}
			} else {
				d.fails[mode] = fail("operation_failed", "fixture failed")
			}
			if _, e := m.Update(context.Background(), "nas", in); e == nil {
				t.Fatal("fault reported success")
			}
			r := onlyRow(t, m)
			if r.ID != "nas" || r.Status != "mounted" || !sameSource(mountSource(d.info[r.MountPath]), "//192.168.110.10/shared") {
				t.Fatal("original not restored", r, d.info)
			}
			if _, ok, _ := m.actual("new"); ok {
				t.Fatal("new mount leaked")
			}
		})
	}
	m, d := fixture(t)
	mustCreate(t, m, "nas")
	d.fails["unmount"] = fail("busy", "fixture in use")
	if e := m.Delete(context.Background(), "nas"); ErrorCode(e) != "busy" {
		t.Fatal(e)
	}
	if onlyRow(t, m).Status != "mounted" {
		t.Fatal("delete failure lost original")
	}
}
func TestMountDiscoveryNoPasswordAndRestore(t *testing.T) {
	m, d := fixture(t)
	target := filepath.Join(m.opts.Root, "existing")
	d.put(MountInfo{Target: target, Source: "//192.168.110.10/shared", Root: "/", FSType: "cifs"})
	r := onlyRow(t, m)
	if !r.Discovered || r.HasCredentials || r.Status != "mounted" {
		t.Fatal(r)
	}
	before := len(d.calls)
	in := Input{Name: "Existing NAS", Source: r.Source, Alias: r.Alias}
	r, e := m.Update(context.Background(), r.ID, in)
	if e != nil {
		t.Fatal(e)
	}
	if r.Discovered || r.HasCredentials || len(d.calls) != before+1 {
		t.Fatal("existing mount required login or remount", r, d.calls)
	}
	id := m.cap.ServerID
	m2 := New(m.opts, d)
	if e = m2.Start(context.Background()); e != nil {
		t.Fatal(e)
	}
	if m2.cap.ServerID != id || onlyRow(t, m2).Status != "mounted" {
		t.Fatal("same-host restart lost identity")
	}
	d.mu.Lock()
	delete(d.info, target)
	d.mu.Unlock()
	m3 := New(m.opts, d)
	if e = m3.Start(context.Background()); e != nil {
		t.Fatal(e)
	}
	if onlyRow(t, m3).Status != "needs_auth" {
		t.Fatal("unknown credentials claimed restorable")
	}
	other, _ := fixture(t)
	report, _ := other.List()
	if len(report.Mounts) != 0 || report.Capabilities.ServerID == id {
		t.Fatal("different host inherited local state")
	}
}
func TestMountRecoveryUsesSavedCredentialsWithoutWriteProbe(t *testing.T) {
	m, d := fixture(t)
	mustCreate(t, m, "nas")
	d.mu.Lock()
	d.info = map[string]MountInfo{}
	d.mu.Unlock()
	writeSeen := false
	d.probe = func(_ string, write bool) error { writeSeen = write; return nil }
	m2 := New(m.opts, d)
	if e := m2.Start(context.Background()); e != nil {
		t.Fatal(e)
	}
	if onlyRow(t, m2).Status != "mounted" || writeSeen {
		t.Fatal("recovery failed or wrote without request")
	}
	if len(d.info) != 1 {
		t.Fatal("recovery leaked temporary mounts", d.info)
	}
}
func TestMountForeignFilesAndTamperedStateFailClosed(t *testing.T) {
	m, d := fixture(t)
	path := filepath.Join(m.opts.WorkDir, "view", "nas")
	os.Mkdir(path, 0750)
	os.WriteFile(filepath.Join(path, "keep"), []byte("local business file"), 0600)
	if _, e := m.Create(context.Background(), input("nas")); ErrorCode(e) != "conflict" {
		t.Fatal("covered local files", e)
	}
	if len(d.calls) > 0 {
		t.Fatal(d.calls)
	}
	os.WriteFile(filepath.Join(m.opts.StateDir, "mounts.json"), []byte(`{"version":99,"mounts":{}}`), 0600)
	m2 := New(m.opts, d)
	if e := m2.Start(context.Background()); ErrorCode(e) != "state_failed" {
		t.Fatal(e)
	}
	if _, e := m2.AcquireUse(); e == nil {
		t.Fatal("tasks allowed with unprotected mount root")
	}
	d.put(MountInfo{Target: filepath.Join(m.opts.Root, "foreign"), Source: "local", FSType: "tmpfs"})
	if _, e := m.Create(context.Background(), input("foreign")); ErrorCode(e) != "conflict" {
		t.Fatal("foreign mount overwritten", e)
	}
}
func TestMountPendingOperationIsVisibleAndNoDuplicateExecution(t *testing.T) {
	m, d := fixture(t)
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	d.probe = func(_ string, _ bool) error { close(entered); <-release; return nil }
	go func() { _, e := m.Create(context.Background(), input("nas")); done <- e }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("probe did not start")
	}
	report, e := m.List()
	if e != nil || report.Operation == nil || report.Operation.Phase != "verifying" {
		t.Fatal(report, e)
	}
	if _, e = m.Create(context.Background(), input("other")); ErrorCode(e) != "busy" {
		t.Fatal("concurrent operation accepted", e)
	}
	close(release)
	if e = <-done; e != nil {
		t.Fatal(e)
	}
	report, _ = m.List()
	if report.Operation != nil {
		t.Fatal("operation never completed")
	}
}
func TestMountDisabledGETAndErrorRedaction(t *testing.T) {
	base := t.TempDir()
	m := New(Options{Root: "/mnt/storage", StateDir: filepath.Join(base, "unused")}, nil)
	if e := m.Start(context.Background()); ErrorCode(e) != "disabled" {
		t.Fatal(e)
	}
	if _, e := m.List(); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(m.opts.StateDir); !os.IsNotExist(e) {
		t.Fatal("disabled GET created local state")
	}
	e := commandError("mount error(13): Permission denied secret=do-not-return", errors.New("failed"))
	if ErrorCode(e) != "needs_auth" || strings.Contains(e.Error(), "secret") {
		t.Fatal("stderr leaked", e)
	}
}

func TestMountExplicitWriteCheckAndFailedReadRetry(t *testing.T) {
	m, d := fixture(t)
	mustCreate(t, m, "nas")
	in := input("nas")
	in.Password = nil
	in.TestWrite = true
	writeSeen := false
	d.probe = func(_ string, write bool) error { writeSeen = write; return nil }
	before := len(d.calls)
	r, e := m.Update(context.Background(), "nas", in)
	if e != nil || !writeSeen || r.Writable == nil || !*r.Writable || len(d.calls) != before+1 || d.calls[before] != "probe" {
		t.Fatal("explicit write check was skipped or remounted an unchanged mapping", r, e, d.calls)
	}
	d.fails["probe"] = fail("probe_failed", "fixture read failure")
	if _, e = m.Check(context.Background(), "nas", false); ErrorCode(e) != "probe_failed" || onlyRow(t, m).Status != "error" {
		t.Fatal("failed probe was hidden", e)
	}
	if r, e = m.Check(context.Background(), "nas", false); e != nil || r.Status != "mounted" || r.Error != "" || writeSeen {
		t.Fatal("read check could not recover after a transient failure", r, e)
	}
}

func TestMountVerificationMismatchRollsBackOnlyPublishedMount(t *testing.T) {
	m, d := fixture(t)
	mustCreate(t, m, "nas")
	in := input("new")
	in.Password = nil
	in.Source = "//192.168.110.10/other"
	d.beforeMove = func() {
		for key, r := range d.info {
			if strings.Contains(key, "stage-") {
				r.Source = "//192.168.110.10/unexpected"
				d.info[key] = r
			}
		}
	}
	if _, e := m.Update(context.Background(), "nas", in); ErrorCode(e) != "operation_failed" {
		t.Fatal("mismatch reported success", e)
	}
	if r := onlyRow(t, m); r.ID != "nas" || r.Status != "mounted" || len(d.info) != 1 {
		t.Fatal("verification failure leaked the new mount or lost the original", r, d.info)
	}
}

func TestMountDeleteSaveFailureRestoresOriginal(t *testing.T) {
	m, d := fixture(t)
	mustCreate(t, m, "nas")
	p := filepath.Join(m.opts.StateDir, "mounts.json")
	if e := os.Rename(p, p+".original"); e != nil {
		t.Fatal(e)
	}
	if e := os.Mkdir(p, 0700); e != nil {
		t.Fatal(e)
	}
	if e := m.Delete(context.Background(), "nas"); ErrorCode(e) != "state_failed" {
		t.Fatal("save failure reported success", e)
	}
	if r := onlyRow(t, m); r.ID != "nas" || r.Status != "mounted" || len(d.info) != 1 {
		t.Fatal("delete save failure lost the original", r, d.info)
	}
}

func TestMountPendingKernelHelperBlocksNewTaskAndMutation(t *testing.T) {
	m, d := fixture(t)
	d.pending = true
	report, e := m.List()
	if e != nil || report.Operation == nil || report.Operation.Phase != "waiting_system" {
		t.Fatal("late kernel operation is not visible", report, e)
	}
	if _, e = m.AcquireUse(); ErrorCode(e) != "busy" {
		t.Fatal("new task raced a late operation", e)
	}
	if _, e = m.Create(context.Background(), input("nas")); ErrorCode(e) != "busy" {
		t.Fatal("new mutation raced a late operation", e)
	}
	d.pending = false
	mustCreate(t, m, "nas")
}
