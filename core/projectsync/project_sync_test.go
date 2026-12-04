package projectsync

import (
	"archive/zip"
	"bytes"
	projectfs "crawlablite.local/core/fs"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const fixtureID = "0123456789abcdef01234567"

func fixture(t *testing.T) (Store, string) {
	t.Helper()
	work := t.TempDir()
	root := filepath.Join(work, fixtureID)
	if err := os.Mkdir(root, 0755); err != nil {
		t.Fatal(err)
	}
	return Store{Workspace: work, ID: fixtureID}, root
}
func put(t *testing.T, root, name, value string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(value), 0644); err != nil {
		t.Fatal(err)
	}
}
func snapshot(t *testing.T, s Store) Manifest {
	t.Helper()
	m, _, err := Snapshot(s.Workspace, s.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	return m
}
func rawBundle(t *testing.T, m BundleManifest, data map[string][]byte, extra func(*zip.Writer)) []byte {
	t.Helper()
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	raw, _ := json.Marshal(m)
	w, _ := z.Create("manifest.json")
	w.Write(raw)
	for _, f := range m.Files {
		w, _ = z.Create("files/" + f.Path)
		w.Write(data[f.Path])
	}
	if extra != nil {
		extra(z)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
func bundle(t *testing.T, s Store, release string, data map[string]string, deletes ...string) *Bundle {
	t.Helper()
	m := BundleManifest{Version: Version, SpiderID: s.ID, Release: release, Base: snapshot(t, s).Revision, Files: []File{}, Deletes: append([]string{}, deletes...)}
	payload := map[string][]byte{}
	for p, v := range data {
		raw := []byte(v)
		m.Files = append(m.Files, File{p, digest(raw), int64(len(raw)), 0644})
		payload[p] = raw
	}
	b, err := ParseBundle(rawBundle(t, m, payload, nil), s.ID)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestProjectSyncSnapshotPolicy(t *testing.T) {
	s, root := fixture(t)
	for p, v := range map[string]string{"main.py": "print('原样')\n", "pkg/图像.bin": "\x00\xff\x80", ".env": "SECRET", ".git/config": "SECRET", ".venv/x": "ignored", "node_modules/a.js": "ignored", "data/old.csv": "preserve", "output/a": "preserve", "keys/auth.key": "ignored", "credentials.json": "ignored"} {
		put(t, root, p, v)
	}
	m, data, err := Snapshot(s.Workspace, s.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Files) != 2 || len(data) != 2 {
		t.Fatal(m.Files)
	}
	if data["pkg/图像.bin"][1] != 255 {
		t.Fatal("binary coercion")
	}
	if snapshot(t, s).Revision != m.Revision {
		t.Fatal("unstable revision")
	}
	blob, err := SnapshotZIP(m, data)
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(blob), int64(len(blob)))
	if err != nil || len(z.File) != 3 {
		t.Fatal(err)
	}
	if bytes.Contains(blob, []byte("SECRET")) {
		t.Fatal("secret included")
	}
}

func TestProjectSyncPathBoundsAndPortability(t *testing.T) {
	for _, p := range []string{"../x", "/x", `C:\x`, `a\b`, "a//b", "a/./b", "a/../b", "CON.py", "foo.", "foo ", "a\nb", ".env", "data/a", "a/.git/config", "nested/node_modules/a", "a.key", "a/credentials.json", "e\u0301.py"} {
		if ValidatePath(p) == nil {
			t.Fatal("path accepted", p)
		}
	}
	for _, p := range []string{"main.py", "pkg/中文.py", "a-b/settings.example.json", "data_loader.py"} {
		if err := ValidatePath(p); err != nil {
			t.Fatal(p, err)
		}
	}
	state := func(p string) File { return File{p, strings.Repeat("a", 64), 1, 0644} }
	for _, files := range [][]File{{state("A.py"), state("a.py")}, {state("Pkg/a"), state("pkg/b")}, {state("a"), state("a/b")}} {
		if validateFiles(files) == nil {
			t.Fatal("collision admitted")
		}
	}
}

func TestProjectSyncStrictJSON(t *testing.T) {
	for _, raw := range []string{`null`, `[]`, `{"version":1,"VERSION":2}`, `{"version":1,"files":[{"path":"a","PATH":"b"}]}`, `{"version":1} {}`, `{"unknown":true}`, `{"spider_id":"x","ſpider_id":"y"}`} {
		var m BundleManifest
		if StrictJSON([]byte(raw), &m) == nil {
			t.Fatal("ambiguous JSON", raw)
		}
	}
}

func TestProjectSyncBundleRejectsMalformedInput(t *testing.T) {
	s, root := fixture(t)
	put(t, root, "main.py", "before")
	b := bundle(t, s, strings.Repeat("a", 32), map[string]string{"main.py": "after"})
	cases := map[string][]byte{"not zip": []byte("fake"), "extra": rawBundle(t, b.BundleManifest, b.Data, func(z *zip.Writer) { w, _ := z.Create("unlisted"); w.Write([]byte("x")) }), "duplicate": rawBundle(t, b.BundleManifest, b.Data, func(z *zip.Writer) { z.Create("manifest.json") })}
	m := b.BundleManifest
	m.SpiderID = "1123456789abcdef01234567"
	cases["wrong spider"] = rawBundle(t, m, b.Data, nil)
	m = b.BundleManifest
	m.Files = append([]File{}, m.Files...)
	m.Files[0].SHA256 = strings.Repeat("f", 64)
	cases["bad hash"] = rawBundle(t, m, b.Data, nil)
	m = b.BundleManifest
	m.Deletes = []string{"main.py"}
	cases["upload and delete"] = rawBundle(t, m, b.Data, nil)
	cases["symlink"] = rawBundle(t, b.BundleManifest, b.Data, func(z *zip.Writer) {
		header := &zip.FileHeader{Name: "link"}
		header.SetMode(os.ModeSymlink | 0777)
		z.CreateHeader(header)
	})
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseBundle(raw, s.ID); err == nil {
				t.Fatal("admitted malformed bundle")
			}
		})
	}
	if snapshot(t, s).Revision != b.Base {
		t.Fatal("validation mutated source")
	}
}

func TestProjectSyncPublishBackupIdempotencyAndRollback(t *testing.T) {
	s, root := fixture(t)
	put(t, root, "main.py", "old")
	put(t, root, "pkg/remove.py", "remove")
	put(t, root, ".env", "secret")
	put(t, root, "node_modules/a", "dependency")
	original := snapshot(t, s)
	b := bundle(t, s, strings.Repeat("b", 32), map[string]string{"main.py": "new", "pkg/new.py": "added\n"}, "pkg/remove.py")
	preview, changes, err := s.Preview(b)
	if err != nil || len(changes) != 3 {
		t.Fatal(err, changes)
	}
	r, err := s.Publish(b, "fixture-actor")
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != "succeeded" || r.Result != preview.Revision || snapshot(t, s).Revision != r.Result {
		t.Fatal(r)
	}
	if _, err = os.Stat(filepath.Join(root, "pkg/remove.py")); !os.IsNotExist(err) {
		t.Fatal("not deleted")
	}
	if read, _ := os.ReadFile(filepath.Join(root, ".env")); string(read) != "secret" {
		t.Fatal("secret changed")
	}
	if read, _ := os.ReadFile(filepath.Join(root, "node_modules/a")); string(read) != "dependency" {
		t.Fatal("dependencies changed")
	}
	again, err := s.Publish(b, "other")
	if err != nil || again.Release != r.Release {
		t.Fatal("idempotency failed", err)
	}
	tampered := *b
	tampered.Hash = strings.Repeat("c", 64)
	if _, err = s.Publish(&tampered, "fixture"); err == nil {
		t.Fatal("ID reused for different bundle")
	}
	reverse, err := s.Rollback(r.Release, r.Result, strings.Repeat("c", 32), "fixture")
	if err != nil {
		t.Fatal(err)
	}
	if reverse.Kind != "rollback" || reverse.RollbackOf != r.Release || snapshot(t, s).Revision != original.Revision {
		t.Fatal("rollback mismatch")
	}
	if _, err = s.Rollback(r.Release, r.Result, strings.Repeat("d", 32), "fixture"); !errors.Is(err, ErrConflict) {
		t.Fatal("stale rollback admitted", err)
	}
}

func TestProjectSyncDeleteOnly(t *testing.T) {
	s, root := fixture(t)
	put(t, root, "a.py", "a")
	b := bundle(t, s, strings.Repeat("1", 32), map[string]string{}, "a.py")
	if _, err := s.Publish(b, "fixture"); err != nil {
		t.Fatal(err)
	}
	if len(snapshot(t, s).Files) != 0 {
		t.Fatal("delete only failed")
	}
}

func TestProjectSyncConflictsDoNotWrite(t *testing.T) {
	s, root := fixture(t)
	put(t, root, "main.py", "old")
	b := bundle(t, s, strings.Repeat("2", 32), map[string]string{"main.py": "new"})
	put(t, root, "unrelated.py", "other changed this")
	current := snapshot(t, s)
	if _, err := s.Publish(b, "fixture"); !errors.Is(err, ErrConflict) {
		t.Fatal("unrelated edit not detected", err)
	}
	if snapshot(t, s).Revision != current.Revision {
		t.Fatal("conflicting update wrote source")
	}
	h, _ := s.History()
	if len(h) != 0 {
		t.Fatal("conflict created a release")
	}
}

func TestProjectSyncAutomaticFailureRestoresAllFiles(t *testing.T) {
	for fail := 1; fail <= 3; fail++ {
		t.Run(fmt.Sprint(fail), func(t *testing.T) {
			s, root := fixture(t)
			put(t, root, "a.py", "a-old")
			put(t, root, "z.py", "z-old")
			before := snapshot(t, s)
			b := bundle(t, s, strings.Repeat("3", 32), map[string]string{"a.py": "a-new", "new/n.py": "new"}, "z.py")
			s.afterWrite = func(i int) error {
				if i == fail {
					return errors.New("fixture disk failure")
				}
				return nil
			}
			if _, err := s.Publish(b, "fixture"); err == nil {
				t.Fatal("fault not triggered")
			}
			if snapshot(t, s).Revision != before.Revision {
				t.Fatal("partial update remained")
			}
			if err := CheckReady(s.Workspace, s.ID); err != nil {
				t.Fatal(err)
			}
			h, err := s.History()
			if err != nil || len(h) != 1 || h[0].Status != "reverted" {
				t.Fatal(h, err)
			}
		})
	}
}

func interrupted(t *testing.T) (Store, string, *Bundle, Manifest) {
	t.Helper()
	s, root := fixture(t)
	put(t, root, "a.py", "old")
	original := snapshot(t, s)
	b := bundle(t, s, strings.Repeat("4", 32), map[string]string{"a.py": "new", "z/new.py": "new"})
	s.afterWrite = func(i int) error { panic("simulated process exit") }
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("interruption not triggered")
			}
		}()
		s.Publish(b, "fixture")
	}()
	s.afterWrite = nil
	return s, root, b, original
}

func TestProjectSyncInterruptedPublishBlocksUntilRecovery(t *testing.T) {
	s, _, b, original := interrupted(t)
	if !errors.Is(CheckReady(s.Workspace, s.ID), ErrRecovery) {
		t.Fatal("pending release did not block dispatch")
	}
	if _, _, err := s.Preview(b); !errors.Is(err, ErrRecovery) {
		t.Fatal("pending release admitted preview")
	}
	r, err := s.Recover(b.Release)
	if err != nil || r.Status != "reverted" {
		t.Fatal(r, err)
	}
	if snapshot(t, s).Revision != original.Revision || CheckReady(s.Workspace, s.ID) != nil {
		t.Fatal("recovery failed")
	}
	if _, err = s.Recover(b.Release); err != nil {
		t.Fatal("recovery not idempotent", err)
	}
}

func TestProjectSyncRecoveryRejectsExternalEdits(t *testing.T) {
	s, root, b, _ := interrupted(t)
	put(t, root, "a.py", "external writer")
	if _, err := s.Recover(b.Release); err == nil {
		t.Fatal("external edit overwritten")
	}
	raw, _ := os.ReadFile(filepath.Join(root, "a.py"))
	if string(raw) != "external writer" {
		t.Fatal("external source changed")
	}
	if !errors.Is(CheckReady(s.Workspace, s.ID), ErrRecovery) {
		t.Fatal("recovery guard cleared")
	}
}

func TestProjectSyncRecoveryRejectsCorruptedBackup(t *testing.T) {
	s, _, b, _ := interrupted(t)
	history, _ := historyRoot(s.Workspace, s.ID, false)
	put(t, filepath.Join(history, b.Release), "before/a.py", "corrupt")
	if _, err := s.Recover(b.Release); err == nil {
		t.Fatal("corrupt backup accepted")
	}
}

func TestProjectSyncHistoryRetention(t *testing.T) {
	s, root := fixture(t)
	put(t, root, "main.py", "start")
	for i := 1; i <= 7; i++ {
		b := bundle(t, s, fmt.Sprintf("%032x", i), map[string]string{"main.py": fmt.Sprint(i)})
		if _, err := s.Publish(b, "fixture"); err != nil {
			t.Fatal(err)
		}
	}
	h, err := s.History()
	if err != nil || len(h) != HistoryLimit {
		t.Fatal(len(h), err)
	}
	if r, _ := s.Find(fmt.Sprintf("%032x", 1)); r != nil {
		t.Fatal("old backup not pruned")
	}
	if _, err = s.Rollback(fmt.Sprintf("%032x", 1), snapshot(t, s).Revision, strings.Repeat("9", 32), "fixture"); err == nil {
		t.Fatal("pruned release rollback admitted")
	}
}

func TestProjectSyncOrphanBeforeIntentIsSafelyCleaned(t *testing.T) {
	s, root := fixture(t)
	put(t, root, "main.py", "old")
	history, err := historyRoot(s.Workspace, s.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	put(t, history, ".prepare-fixture/before/main.py", "incomplete backup")
	if err = CheckReady(s.Workspace, s.ID); err != nil {
		t.Fatal("pre-intent orphan incorrectly blocked original source", err)
	}
	b := bundle(t, s, strings.Repeat("6", 32), map[string]string{"main.py": "new"})
	if _, err = s.Publish(b, "fixture"); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(history, ".prepare-fixture")); !os.IsNotExist(err) {
		t.Fatal("orphan not removed")
	}
}

func TestProjectSyncMalformedJournalFailsClosed(t *testing.T) {
	s, _ := fixture(t)
	dir, err := historyRoot(s.Workspace, s.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	put(t, dir, strings.Repeat("a", 32)+"/record.json", "{broken")
	if CheckReady(s.Workspace, s.ID) == nil {
		t.Fatal("broken journal ignored")
	}
}

func TestProjectSyncPlanLimitsApplyToResultNotOldPlusNew(t *testing.T) {
	files := []File{}
	for i := 0; i < MaxFiles; i++ {
		files = append(files, File{fmt.Sprintf("old/%04d.py", i), digest(nil), 0, 0644})
	}
	m := makeManifest(fixtureID, files)
	b := &Bundle{BundleManifest: BundleManifest{Version: 1, SpiderID: fixtureID, Base: m.Revision, Files: []File{}, Deletes: []string{}}, Data: map[string][]byte{}}
	for i := 0; i < MaxFiles/2; i++ {
		b.Files = append(b.Files, File{fmt.Sprintf("new/%04d.py", i), digest(nil), 0, 0644})
		b.Deletes = append(b.Deletes, fmt.Sprintf("old/%04d.py", i))
	}
	result, _, err := Plan(m, b)
	if err != nil || len(result.Files) != MaxFiles {
		t.Fatal("valid at-capacity replacement rejected", err)
	}
}

func TestProjectSyncFilesystemReadersWaitForWholeRelease(t *testing.T) {
	s, root := fixture(t)
	put(t, root, "a.py", "old")
	put(t, root, "z.py", "old")
	b := bundle(t, s, strings.Repeat("e", 32), map[string]string{"a.py": "new", "z.py": "new"})
	first := make(chan struct{})
	resume := make(chan struct{})
	published := make(chan error, 1)
	s.afterWrite = func(i int) error {
		if i == 1 {
			close(first)
			<-resume
		}
		return nil
	}
	go func() { _, err := s.Publish(b, "fixture"); published <- err }()
	<-first
	read := make(chan []byte, 1)
	go func() { v, _ := projectfs.NewFsServiceV2(root).GetFile("a.py"); read <- v }()
	select {
	case <-read:
		t.Fatal("legacy reader saw partial release")
	case <-time.After(30 * time.Millisecond):
	}
	close(resume)
	if err := <-published; err != nil {
		t.Fatal(err)
	}
	select {
	case v := <-read:
		if string(v) != "new" {
			t.Fatal(string(v))
		}
	case <-time.After(time.Second):
		t.Fatal("reader lock leaked")
	}
}

func TestProjectSyncLinksAndOversizedSources(t *testing.T) {
	s, root := fixture(t)
	foreign := t.TempDir()
	put(t, foreign, "secret", "not source")
	if err := os.Symlink(foreign, filepath.Join(root, "link")); err == nil {
		if _, _, err := Snapshot(s.Workspace, s.ID, true); err == nil {
			t.Fatal("source followed a link")
		}
		os.Remove(filepath.Join(root, "link"))
	} else {
		t.Log("symlink creation unavailable; path/bundle link checks still tested")
	}
	f, err := os.Create(filepath.Join(root, "huge.py"))
	if err != nil {
		t.Fatal(err)
	}
	f.Truncate(MaxFileBytes + 1)
	f.Close()
	if _, _, err := Snapshot(s.Workspace, s.ID, true); err == nil {
		t.Fatal("oversized file read")
	}
}
