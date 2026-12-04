package controllers

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"crawlablite.local/core/constants"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/nodeenv"
	"crawlablite.local/core/projectsync"
	"crawlablite.local/core/user"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const syncFixtureID = "0123456789abcdef01234567"

type syncHTTPFixture struct {
	work, root    string
	router        *gin.Engine
	h             *projectSyncHandlers
	busy          atomic.Bool
	invalidations atomic.Int32
}

func newSyncHTTPFixture(t *testing.T) *syncHTTPFixture {
	t.Helper()
	gin.SetMode(gin.TestMode)
	f := &syncHTTPFixture{work: t.TempDir()}
	f.root = filepath.Join(f.work, syncFixtureID)
	os.Mkdir(f.root, 0755)
	os.WriteFile(filepath.Join(f.root, "main.py"), []byte("print('original')\n"), 0644)
	owner, other := primitive.ObjectID{1}, primitive.ObjectID{2}
	sid, _ := primitive.ObjectIDFromHex(syncFixtureID)
	spider := &models.SpiderV2{BaseModelV2: models.BaseModelV2[models.SpiderV2]{Id: sid, CreatedBy: owner}, Name: "sync-fixture"}
	r := gin.New()
	group := r.Group("/api", func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		scope := "manage"
		uid := owner
		switch token {
		case "manage-fixture":
		case "read-fixture":
			scope = "read"
		case "run-fixture":
			scope = "run"
		case "foreign-binding":
		case "other-user":
			uid = other
		default:
			HandleErrorNoPrint(401, c, fmt.Errorf("login required"))
			return
		}
		binding := sid
		if token == "foreign-binding" {
			binding = primitive.ObjectID{3}
		}
		c.Set(constants.UserContextKey, &models.UserV2{BaseModelV2: models.BaseModelV2[models.UserV2]{Id: uid}, Role: "normal"})
		c.Set(user.AccessTokenContextKey, &models.TokenV2{Kind: "api", Scope: scope, SpiderIDs: []primitive.ObjectID{binding}})
		if err := guardAPIToken(c); err != nil {
			HandleErrorNoPrint(403, c, err)
			return
		}
		c.Next()
	})
	f.h = &projectSyncHandlers{workspace: func() string { return f.work }, authorize: func(c *gin.Context, id primitive.ObjectID) error {
		if id != sid || !canManageSpider(GetUserFromContextV2(c), spider) {
			return errOwnership
		}
		return nil
	}, idle: func(context.Context, primitive.ObjectID) error {
		if f.busy.Load() {
			return fmt.Errorf("fixture task is running")
		}
		return nil
	}, lock: func(primitive.ObjectID) (func(), error) { return func() {}, nil }, invalidate: func(*gin.Context) { f.invalidations.Add(1) }, uploadTimeout: 500 * time.Millisecond, uploads: make(chan struct{}, 1)}
	f.h.register(group)
	group.GET("/integrations/context", GetIntegrationContext)
	f.router = r
	return f
}

func syncHTTP(t *testing.T, client *http.Client, method, url, token string, body []byte) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, url, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", token)
	if method == "POST" {
		req.Header.Set("Content-Type", "application/zip")
	}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, raw
}

func syncBundleHTTP(t *testing.T, f *syncHTTPFixture, release, value string) []byte {
	t.Helper()
	m, _, err := projectsync.Snapshot(f.work, syncFixtureID, false)
	if err != nil {
		t.Fatal(err)
	}
	// Let the canonical client protocol hash source bytes using the same SHA256.
	old := m.Files[0]
	old.Size = int64(len(value))
	old.SHA256 = fmt.Sprintf("%x", sha256.Sum256([]byte(value)))
	meta := projectsync.BundleManifest{Version: 1, SpiderID: syncFixtureID, Release: release, Base: m.Revision, Files: []projectsync.File{old}, Deletes: []string{}}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	w, _ := z.Create("manifest.json")
	raw, _ := json.Marshal(meta)
	w.Write(raw)
	w, _ = z.Create("files/main.py")
	w.Write([]byte(value))
	z.Close()
	return buf.Bytes()
}

func TestProjectSyncHTTPPermissionsAndReceipt(t *testing.T) {
	f := newSyncHTTPFixture(t)
	srv := httptest.NewServer(f.router)
	defer srv.Close()
	path := srv.URL + "/api/spiders/" + syncFixtureID + "/local-sync"
	b := syncBundleHTTP(t, f, strings.Repeat("a", 32), "updated")
	for _, tc := range []struct {
		method, suffix, token string
		code                  int
	}{
		{"GET", "", "", 401}, {"GET", "", "foreign-binding", 403}, {"GET", "", "other-user", 403}, {"GET", "", "read-fixture", 200},
		{"POST", "/publish", "read-fixture", 403}, {"POST", "/publish", "run-fixture", 403}, {"POST", "/publish", "other-user", 403},
		{"POST", "/preview", "manage-fixture", 200},
	} {
		code, raw := syncHTTP(t, srv.Client(), tc.method, path+tc.suffix, tc.token, b)
		if code != tc.code {
			t.Fatal(tc, code, string(raw))
		}
	}
	f.busy.Store(true)
	if code, _ := syncHTTP(t, srv.Client(), "POST", path+"/publish", "manage-fixture", b); code != 409 {
		t.Fatal("active task admitted", code)
	}
	f.busy.Store(false)
	code, raw := syncHTTP(t, srv.Client(), "POST", path+"/publish", "manage-fixture", b)
	if code != 200 {
		t.Fatal(code, string(raw))
	}
	if f.invalidations.Load() != 1 {
		t.Fatal("missing advisory invalidation")
	}
	if code, raw = syncHTTP(t, srv.Client(), "POST", path+"/publish", "manage-fixture", b); code != 200 {
		t.Fatal("duplicate receipt", code, string(raw))
	}
	if code, _ = syncHTTP(t, srv.Client(), "GET", srv.URL+"/api/integrations/project-sync-client", "read-fixture", nil); code != 200 {
		t.Fatal("client download blocked")
	}
	if bytes.Contains(raw, []byte(f.work)) || bytes.Contains(raw, []byte("updated")) {
		t.Fatal("receipt exposed file path or content")
	}
}

func TestProjectSyncHTTPConcurrentBaseCannotOverwrite(t *testing.T) {
	f := newSyncHTTPFixture(t)
	srv := httptest.NewServer(f.router)
	defer srv.Close()
	path := srv.URL + "/api/spiders/" + syncFixtureID + "/local-sync/publish"
	bundles := [][]byte{syncBundleHTTP(t, f, strings.Repeat("b", 32), "first"), syncBundleHTTP(t, f, strings.Repeat("c", 32), "second")}
	start := make(chan struct{})
	codes := make(chan int, 2)
	var wg sync.WaitGroup
	for _, b := range bundles {
		wg.Add(1)
		go func(b []byte) {
			defer wg.Done()
			<-start
			code, _ := syncHTTP(t, srv.Client(), "POST", path, "manage-fixture", b)
			codes <- code
		}(b)
	}
	close(start)
	wg.Wait()
	close(codes)
	success := 0
	for code := range codes {
		if code == 200 {
			success++
		} else if code != 409 && code != 429 {
			t.Fatal(code)
		}
	}
	if success != 1 {
		t.Fatal("concurrent releases", success)
	}
}

func TestProjectSyncHTTPUploadDeadlineAndMemorySlot(t *testing.T) {
	f := newSyncHTTPFixture(t)
	f.h.uploadTimeout = 200 * time.Millisecond
	srv := httptest.NewServer(f.router)
	defer srv.Close()
	address := strings.TrimPrefix(srv.URL, "http://")
	conn, err := net.Dial("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	fmt.Fprintf(conn, "POST /api/spiders/%s/local-sync/publish HTTP/1.1\r\nHost: %s\r\nAuthorization: manage-fixture\r\nContent-Type: application/zip\r\nContent-Length: 100\r\n\r\nPK", syncFixtureID, address)
	deadline := time.Now().Add(time.Second)
	for len(f.h.uploads) == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	code, _ := syncHTTP(t, srv.Client(), "GET", srv.URL+"/api/spiders/"+syncFixtureID+"/local-sync/snapshot", "manage-fixture", nil)
	if code != 429 {
		t.Fatal("memory slot not bounded", code)
	}
	conn.SetReadDeadline(time.Now().Add(time.Second))
	res, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 408 {
		t.Fatal(res.StatusCode)
	}
	if len(f.h.uploads) != 0 || f.invalidations.Load() != 0 {
		t.Fatal("timeout leaked slot or published")
	}
	if code, _ = syncHTTP(t, srv.Client(), "GET", srv.URL+"/api/spiders/"+syncFixtureID+"/local-sync/snapshot", "manage-fixture", nil); code != 200 {
		t.Fatal("slot not released", code)
	}
}

func TestProjectSyncHTTPUnsupportedDeadlineFailsClosed(t *testing.T) {
	f := newSyncHTTPFixture(t)
	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/spiders/"+syncFixtureID+"/local-sync/publish", bytes.NewReader([]byte("PK")))
	req.Header.Set("Authorization", "manage-fixture")
	req.Header.Set("Content-Type", "application/zip")
	f.router.ServeHTTP(w, req)
	if w.Code != 503 || len(f.h.uploads) != 0 {
		t.Fatal("unprotected upload admitted", w.Code)
	}
}

func TestProjectSyncHTTPProjectLeaseBlocksPublication(t *testing.T) {
	old := viper.Get("metadata")
	viper.Set("metadata", t.TempDir())
	defer viper.Set("metadata", old)
	f := newSyncHTTPFixture(t)
	id, _ := primitive.ObjectIDFromHex(syncFixtureID)
	unlock, err := nodeenv.Lock(id, false)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	f.h.lock = func(id primitive.ObjectID) (func(), error) { return nodeenv.Lock(id, true) }
	srv := httptest.NewServer(f.router)
	defer srv.Close()
	b := syncBundleHTTP(t, f, strings.Repeat("f", 32), "must not publish")
	code, _ := syncHTTP(t, srv.Client(), "POST", srv.URL+"/api/spiders/"+syncFixtureID+"/local-sync/publish", "manage-fixture", b)
	if code != 409 || f.invalidations.Load() != 0 {
		t.Fatal("live process lease was bypassed", code)
	}
	if raw, _ := os.ReadFile(filepath.Join(f.root, "main.py")); string(raw) != "print('original')\n" {
		t.Fatal("source changed under a task lease")
	}
}

func TestProjectSyncPythonClientRoundTrip(t *testing.T) {
	f := newSyncHTTPFixture(t)
	srv := httptest.NewServer(f.router)
	defer srv.Close()
	python := os.Getenv("CRAWLABLITE_TEST_SYNC_PYTHON")
	if python == "" {
		var err error
		python, err = exec.LookPath("python")
		if err != nil {
			t.Fatal("Python 3.10+ required for sync end-to-end test")
		}
	}
	temp := t.TempDir()
	script := filepath.Join(temp, "crawlablite_sync.py")
	os.WriteFile(script, projectsync.ClientSource, 0600)
	local := filepath.Join(temp, "fix")
	run := func(wantOK bool, args ...string) []byte {
		t.Helper()
		cmd := exec.Command(python, append([]string{"-B", "-X", "utf8", script}, args...)...)
		for _, e := range os.Environ() {
			if !strings.HasPrefix(e, "CRAWLABLITE_TOKEN=") && !strings.HasPrefix(e, "CRAWLABLITE_BASE_URL=") {
				cmd.Env = append(cmd.Env, e)
			}
		}
		cmd.Env = append(cmd.Env, "CRAWLABLITE_TOKEN=manage-fixture", "CRAWLABLITE_BASE_URL="+srv.URL+"/api", "PYTHONDONTWRITEBYTECODE=1")
		raw, err := cmd.CombinedOutput()
		if (err == nil) != wantOK {
			t.Fatalf("client %v: %v\n%s", args, err, raw)
		}
		if bytes.Contains(raw, []byte("manage-fixture")) {
			t.Fatal("credential logged")
		}
		return raw
	}
	run(true, "check")
	run(true, "pull", syncFixtureID, "--dir", local)
	baseBinding, _ := os.ReadFile(filepath.Join(local, ".crawlablite-sync.json"))
	if raw, _ := os.ReadFile(filepath.Join(local, "main.py")); string(raw) != "print('original')\n" {
		t.Fatal("snapshot roundtrip")
	}
	os.WriteFile(filepath.Join(local, "main.py"), []byte("修复后的源码\n"), 0644)
	os.WriteFile(filepath.Join(local, ".env"), []byte("never-upload-secret"), 0600)
	run(true, "diff", "--dir", local)
	run(true, "push", "--dir", local)
	if raw, _ := os.ReadFile(filepath.Join(f.root, "main.py")); string(raw) != "print('original')\n" {
		t.Fatal("dry run mutated source")
	}
	raw := run(true, "push", "--dir", local, "--yes")
	var result struct {
		Receipt struct {
			ID string `json:"release_id"`
		} `json:"receipt"`
	}
	if err := json.Unmarshal(raw, &result); err != nil || result.Receipt.ID == "" {
		t.Fatal(string(raw), err)
	}
	if read, _ := os.ReadFile(filepath.Join(f.root, "main.py")); string(read) != "修复后的源码\n" {
		t.Fatal("publication mismatch")
	}
	if _, err := os.Stat(filepath.Join(f.root, ".env")); !os.IsNotExist(err) {
		t.Fatal("secret uploaded")
	}
	run(true, "status", "--dir", local)
	run(true, "push", "--dir", local, "--yes")
	// Model an interruption after the last source write but before the committed
	// journal: no code is executed, and only this owned temporary fixture changes.
	journal := filepath.Join(f.work, ".crawlablite-project-sync", syncFixtureID, result.Receipt.ID, "record.json")
	journalRaw, _ := os.ReadFile(journal)
	var record map[string]interface{}
	json.Unmarshal(journalRaw, &record)
	record["status"] = "applying"
	journalRaw, _ = json.Marshal(record)
	os.WriteFile(journal, journalRaw, 0600)
	var oldBinding, newBinding map[string]interface{}
	json.Unmarshal(baseBinding, &oldBinding)
	localBinding, _ := os.ReadFile(filepath.Join(local, ".crawlablite-sync.json"))
	json.Unmarshal(localBinding, &newBinding)
	pending := map[string]interface{}{"version": 1, "base_url": srv.URL + "/api", "base_revision": oldBinding["manifest"].(map[string]interface{})["revision"], "release_id": result.Receipt.ID, "manifest": newBinding["manifest"]}
	pendingRaw, _ := json.Marshal(pending)
	os.WriteFile(filepath.Join(local, ".crawlablite-sync-pending.json"), pendingRaw, 0600)
	os.WriteFile(filepath.Join(local, ".crawlablite-sync.json"), baseBinding, 0600)
	run(true, "status", "--dir", local)
	run(true, "recover", "--dir", local, "--release", result.Receipt.ID, "--yes")
	if read, _ := os.ReadFile(filepath.Join(f.root, "main.py")); string(read) != "print('original')\n" {
		t.Fatal("HTTP recovery did not restore original")
	}
	raw = run(true, "push", "--dir", local, "--yes")
	json.Unmarshal(raw, &result)
	run(true, "rollback", "--dir", local, "--release", result.Receipt.ID, "--yes")
	if read, _ := os.ReadFile(filepath.Join(local, "main.py")); string(read) != "修复后的源码\n" {
		t.Fatal("rollback overwrote local edit")
	}
	run(false, "push", "--dir", local, "--yes") // Server changed since the local baseline.
	if raw, _ := os.ReadFile(filepath.Join(local, ".crawlablite-sync.json")); bytes.Contains(raw, []byte("manage-fixture")) {
		t.Fatal("credential persisted")
	}
	// A clean pull is deliberate; no implicit local reset or merge is performed.
	local2 := filepath.Join(temp, "delete")
	run(true, "pull", syncFixtureID, "--dir", local2)
	os.Remove(filepath.Join(local2, "main.py"))
	run(false, "push", "--dir", local2, "--yes")
	run(true, "push", "--dir", local2, "--delete", "--yes")
	if _, err := os.Stat(filepath.Join(f.root, "main.py")); !os.IsNotExist(err) {
		t.Fatal("explicit deletion not applied")
	}
}
