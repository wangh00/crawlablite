package projectsync

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"strings"
	"testing"
)

func webForm(t *testing.T, m BundleManifest, data map[string][]byte, extra bool) ([]byte, string) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	f, _ := w.CreateFormField("manifest")
	raw, _ := json.Marshal(m)
	f.Write(raw)
	for i, file := range m.Files {
		f, _ = w.CreateFormFile("file_"+string(rune('0'+i)), "../../not-a-server-path")
		f.Write(data[file.Path])
	}
	if extra {
		f, _ = w.CreateFormField("unlisted")
		f.Write([]byte("extra"))
	}
	w.Close()
	return buf.Bytes(), w.Boundary()
}

func TestProjectSyncWebWorkspaceExtractsToSourceAndCLIBinding(t *testing.T) {
	s, root := fixture(t)
	put(t, root, "main.py", "code")
	put(t, root, "pkg/中文.bin", "\x00\xff")
	put(t, root, ".env", "excluded")
	m, data, err := Snapshot(s.Workspace, s.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	blob, err := WorkspaceZIP(m, data, "http://fixture.invalid/api/")
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(blob), int64(len(blob)))
	if err != nil {
		t.Fatal(err)
	}
	if len(z.File) != 3 {
		t.Fatal("workspace leaked excluded files", len(z.File))
	}
	for _, f := range z.File {
		if strings.HasPrefix(f.Name, "files/") || f.Name == "manifest.json" || f.Name == ".env" {
			t.Fatal("internal ZIP layout or secret exposed", f.Name)
		}
		r, _ := f.Open()
		b, _ := io.ReadAll(r)
		r.Close()
		if f.Name == ".crawlablite-sync.json" {
			var binding struct {
				Version  int      `json:"version"`
				Base     string   `json:"base_url"`
				Manifest Manifest `json:"manifest"`
			}
			if err = json.Unmarshal(b, &binding); err != nil || binding.Base != "http://fixture.invalid/api" || binding.Manifest.Revision != m.Revision || binding.Version != 1 {
				t.Fatal("invalid binding", err)
			}
		} else if !bytes.Equal(data[f.Name], b) {
			t.Fatal("workspace bytes changed", f.Name)
		}
	}
	for _, url := range []string{"", "file:///etc", "http://user:password@fixture.invalid/api", "http://fixture.invalid/api?token=secret", "http://fixture.invalid/api#fragment"} {
		if _, err = WorkspaceZIP(m, data, url); err == nil {
			t.Fatal("unsafe API binding accepted", url)
		}
	}
}

func TestProjectSyncWebMultipartValidatesBinaryAndCanonicalReceipt(t *testing.T) {
	s, root := fixture(t)
	put(t, root, "a.py", "old")
	b := bundle(t, s, strings.Repeat("7", 32), map[string]string{"a.py": "\x00\xff\x80"})
	raw, boundary := webForm(t, b.BundleManifest, b.Data, false)
	parsed, err := ParseFilesUpload(bytes.NewReader(raw), boundary, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(parsed.Data["a.py"], b.Data["a.py"]) {
		t.Fatal("binary source altered")
	}
	raw2, boundary2 := webForm(t, b.BundleManifest, b.Data, false)
	again, err := ParseFilesUpload(bytes.NewReader(raw2), boundary2, s.ID)
	if err != nil || again.Hash != parsed.Hash {
		t.Fatal("multipart boundary changed receipt identity", err)
	}
	if _, err = s.Publish(parsed, "web-fixture"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Publish(again, "web-fixture"); err != nil {
		t.Fatal("web idempotency failed", err)
	}
}

func TestProjectSyncWebMultipartRejectsBeforePublication(t *testing.T) {
	s, root := fixture(t)
	put(t, root, "a.py", "old")
	b := bundle(t, s, strings.Repeat("8", 32), map[string]string{"a.py": "new"})
	original := snapshot(t, s).Revision
	for _, kind := range []string{"wrong-target", "hash", "extra", "missing-file", "duplicate-delete", "bad-path", "trailing-duplicate", "oversize"} {
		t.Run(kind, func(t *testing.T) {
			m := b.BundleManifest
			m.Files = append([]File{}, m.Files...)
			data := map[string][]byte{"a.py": b.Data["a.py"]}
			extra := false
			switch kind {
			case "wrong-target":
				m.SpiderID = "1123456789abcdef01234567"
			case "hash":
				data["a.py"] = []byte("bad")
			case "extra", "trailing-duplicate":
				extra = true
			case "missing-file":
				data["a.py"] = nil
			case "duplicate-delete":
				m.Deletes = []string{"a.py"}
			case "bad-path":
				m.Files[0].Path = "../escape"
			case "oversize":
				m.Files[0].Size = MaxFileBytes + 1
			}
			raw, boundary := webForm(t, m, data, extra)
			if _, err := ParseFilesUpload(bytes.NewReader(raw), boundary, s.ID); err == nil {
				t.Fatal("invalid multipart accepted")
			}
			if snapshot(t, s).Revision != original {
				t.Fatal("validation modified source")
			}
		})
	}
}

func TestProjectSyncWebDeleteOnlyAndUnlistedManifestFields(t *testing.T) {
	s, root := fixture(t)
	put(t, root, "a.py", "old")
	b := bundle(t, s, strings.Repeat("9", 32), map[string]string{}, "a.py")
	raw, boundary := webForm(t, b.BundleManifest, b.Data, false)
	parsed, err := ParseFilesUpload(bytes.NewReader(raw), boundary, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Publish(parsed, "fixture"); err != nil {
		t.Fatal(err)
	}
	if len(snapshot(t, s).Files) != 0 {
		t.Fatal("delete-only browser change set failed")
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	f, _ := w.CreateFormField("manifest")
	f.Write([]byte(`{"version":1,"VERSION":2}`))
	w.Close()
	if _, err = ParseFilesUpload(&buf, w.Boundary(), s.ID); err == nil {
		t.Fatal("duplicate manifest field accepted")
	}
}

func TestProjectSyncWebMetadataPreviewNeverPublishesEmptyFiles(t *testing.T) {
	s, root := fixture(t)
	put(t, root, "a.py", "old")
	b := bundle(t, s, strings.Repeat("5", 32), map[string]string{"a.py": "new"})
	raw, _ := json.Marshal(b.BundleManifest)
	preview, err := ParseManifestPreview(raw, s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(preview.Data) != 0 {
		t.Fatal("metadata preview retained source bytes")
	}
	if _, _, err = s.Preview(preview); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Publish(preview, "fixture"); err == nil {
		t.Fatal("metadata-only preview was publishable")
	}
	if snapshot(t, s).Revision != b.Base {
		t.Fatal("metadata preview changed source")
	}
	h, _ := s.History()
	if len(h) != 0 {
		t.Fatal("metadata preview created a release")
	}
}
