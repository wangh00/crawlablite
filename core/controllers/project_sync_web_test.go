package controllers

import (
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"crawlablite.local/core/projectsync"
)

func webHTTPForm(t *testing.T, f *syncHTTPFixture, release string) ([]byte, string) {
	t.Helper()
	m, _, err := projectsync.Snapshot(f.work, syncFixtureID, false)
	if err != nil {
		t.Fatal(err)
	}
	file := m.Files[0]
	file.Size = 3
	file.SHA256 = "11507a0e2f5e69d5dfa40a62a1bd7b6ee57e6bcd85c67c9b8431b36fff21c437"
	meta := projectsync.BundleManifest{Version: 1, SpiderID: syncFixtureID, Release: release, Base: m.Revision, Files: []projectsync.File{file}, Deletes: []string{}}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, _ := w.CreateFormField("manifest")
	raw, _ := json.Marshal(meta)
	part.Write(raw)
	part, _ = w.CreateFormFile("file_0", "main.py")
	part.Write([]byte("new"))
	w.Close()
	return buf.Bytes(), w.FormDataContentType()
}

func TestProjectSyncWebHTTPMultipartScopeAndWorkspace(t *testing.T) {
	f := newSyncHTTPFixture(t)
	srv := httptest.NewServer(f.router)
	defer srv.Close()
	endpoint := srv.URL + "/api/spiders/" + syncFixtureID + "/local-sync"
	body, contentType := webHTTPForm(t, f, strings.Repeat("1", 32))
	for _, scope := range []string{"read-fixture", "run-fixture", "foreign-binding", "other-user", "manage-fixture"} {
		req, _ := http.NewRequest("POST", endpoint+"/preview-files", bytes.NewReader(body))
		req.Header.Set("Authorization", scope)
		req.Header.Set("Content-Type", contentType)
		res, err := srv.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(res.Body)
		res.Body.Close()
		want := 403
		if scope == "manage-fixture" {
			want = 200
		}
		if res.StatusCode != want {
			t.Fatal(scope, res.StatusCode, string(raw))
		}
	}
	reader := multipart.NewReader(bytes.NewReader(body), strings.TrimPrefix(contentType, "multipart/form-data; boundary="))
	part, err := reader.NextPart()
	if err != nil {
		t.Fatal(err)
	}
	metadata, err := io.ReadAll(part)
	if err != nil {
		t.Fatal(err)
	}
	for _, scope := range []string{"read-fixture", "run-fixture", "foreign-binding", "other-user", "manage-fixture"} {
		req, _ := http.NewRequest("POST", endpoint+"/preview-manifest", bytes.NewReader(metadata))
		req.Header.Set("Authorization", scope)
		req.Header.Set("Content-Type", "application/json")
		res, err := srv.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(res.Body)
		res.Body.Close()
		want := 403
		if scope == "manage-fixture" {
			want = 200
		}
		if res.StatusCode != want {
			t.Fatal("metadata preview scope", scope, res.StatusCode, string(raw))
		}
	}
	req, _ := http.NewRequest("GET", endpoint+"/snapshot?format=workspace&base_url=http%3A%2F%2Ffixture.invalid%2Fapi", nil)
	req.Header.Set("Authorization", "manage-fixture")
	res, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	blob, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode, string(blob))
	}
	z, err := zip.NewReader(bytes.NewReader(blob), int64(len(blob)))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range z.File {
		if f.Name == ".crawlablite-sync.json" {
			found = true
		}
	}
	if !found {
		t.Fatal("no workspace baseline")
	}
}

func TestProjectSyncWebActualBrowserComposableHTTP(t *testing.T) {
	f := newSyncHTTPFixture(t)
	os.WriteFile(filepath.Join(f.root, "keep.py"), []byte("keep"), 0644)
	srv := httptest.NewServer(f.router)
	defer srv.Close()
	node := os.Getenv("CRAWLABLITE_TEST_SYNC_NODE")
	if node == "" {
		var err error
		node, err = exec.LookPath("node")
		if err != nil {
			t.Fatal("Node 20+ required for browser HTTP fixture")
		}
	}
	script, err := filepath.Abs(filepath.Join("..", "..", "tools", "test_project_sync_browser_http.cjs"))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(node, script)
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "CRAWLABLITE_TEST_WEB_BASE=") && !strings.HasPrefix(entry, "CRAWLABLITE_TEST_WEB_TOKEN=") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	cmd.Env = append(cmd.Env, "CRAWLABLITE_TEST_WEB_BASE="+srv.URL+"/api", "CRAWLABLITE_TEST_WEB_TOKEN=manage-fixture")
	raw, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("web client: %v\n%s", err, raw)
	}
	if b, _ := os.ReadFile(filepath.Join(f.root, "main.py")); string(b) != "browser-unbound-safe\n" {
		t.Fatal("web publication did not reach actual source")
	}
	if b, _ := os.ReadFile(filepath.Join(f.root, "pkg", "binary.bin")); !bytes.Equal(b, []byte{0, 255, 128}) {
		t.Fatal("web binary was changed")
	}
	if b, _ := os.ReadFile(filepath.Join(f.root, "keep.py")); string(b) != "keep" {
		t.Fatal("unbound selection deleted an absent file")
	}
	if _, err = os.Stat(filepath.Join(f.root, ".env")); !os.IsNotExist(err) {
		t.Fatal("excluded secret reached platform")
	}
	t.Log(strings.TrimSpace(string(raw)))
}

func TestProjectSyncWebMultipartEpilogueDeadline(t *testing.T) {
	f := newSyncHTTPFixture(t)
	f.h.uploadTimeout = 200 * time.Millisecond
	srv := httptest.NewServer(f.router)
	defer srv.Close()
	body, contentType := webHTTPForm(t, f, strings.Repeat("2", 32))
	address := strings.TrimPrefix(srv.URL, "http://")
	conn, err := net.Dial("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	fmt.Fprintf(conn, "POST /api/spiders/%s/local-sync/publish-files HTTP/1.1\r\nHost: %s\r\nAuthorization: manage-fixture\r\nContent-Type: %s\r\nContent-Length: %d\r\n\r\n", syncFixtureID, address, contentType, len(body)+32)
	conn.Write(body) // Closing boundary exists, but the declared epilogue stalls.
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	res, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 408 || len(f.h.uploads) != 0 || f.invalidations.Load() != 0 {
		t.Fatal("epilogue timeout did not fail closed", res.StatusCode)
	}
	if raw, _ := os.ReadFile(filepath.Join(f.root, "main.py")); string(raw) != "print('original')\n" {
		t.Fatal("stalled body published source")
	}
}
