package controllers

import (
	"bytes"
	"context"
	"crawlablite.local/core/constants"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/networkmount"
	"crawlablite.local/core/user"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type mountHTTPDriver struct {
	rows      map[string]networkmount.MountInfo
	mutations int
}

func (d *mountHTTPDriver) Capability() error { return nil }
func (d *mountHTTPDriver) Mounts() ([]networkmount.MountInfo, error) {
	out := []networkmount.MountInfo{}
	for _, r := range d.rows {
		out = append(out, r)
	}
	return out, nil
}
func (d *mountHTTPDriver) Prepare(ctx context.Context, root, work string) error {
	return os.MkdirAll(filepath.Join(work, "view"), 0700)
}
func (d *mountHTTPDriver) Mount(ctx context.Context, source, target, credential string, ro bool) error {
	d.mutations++
	d.rows[target] = networkmount.MountInfo{ID: d.mutations, Source: source, Target: target, FSType: "cifs", Root: "/", ReadOnly: ro}
	return nil
}
func (d *mountHTTPDriver) Unmount(ctx context.Context, target string) error {
	d.mutations++
	delete(d.rows, target)
	return nil
}
func (d *mountHTTPDriver) Move(ctx context.Context, from, to string) error {
	d.mutations++
	r := d.rows[from]
	r.Target = to
	d.rows[to] = r
	delete(d.rows, from)
	return nil
}
func (d *mountHTTPDriver) Bind(ctx context.Context, from, to string) error {
	d.mutations++
	r := d.rows[from]
	r.Target = to
	r.ID = d.mutations
	d.rows[to] = r
	return nil
}
func (d *mountHTTPDriver) Probe(ctx context.Context, target string, write bool) error { return nil }

// Real Gin routes, mutation guard, role/token checks and JSON binding. Actor
// injection is a test fixture; this does not pretend to test production JWT/SMB.
func TestNetworkMountHTTP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	base := t.TempDir()
	root := filepath.Join(base, "root")
	os.Mkdir(root, 0700)
	d := &mountHTTPDriver{rows: map[string]networkmount.MountInfo{}}
	m := networkmount.New(networkmount.Options{Enabled: true, Root: root, StateDir: filepath.Join(base, "state"), WorkDir: filepath.Join(base, "work")}, d)
	if e := m.Start(context.Background()); e != nil {
		t.Fatal(e)
	}
	r := gin.New()
	g := r.Group("/", func(c *gin.Context) {
		actor := c.GetHeader("X-Fixture-Actor")
		if actor == "" {
			c.AbortWithStatus(401)
			return
		}
		role := "admin"
		if actor == "member" {
			role = "normal"
		}
		u := &models.UserV2{Role: role}
		u.Id = primitive.NewObjectID()
		c.Set(constants.UserContextKey, u)
		if actor == "read-token" {
			c.Set(user.AccessTokenContextKey, &models.TokenV2{Kind: "api", Scope: "read"})
		}
		if actor == "bound-token" {
			c.Set(user.AccessTokenContextKey, &models.TokenV2{Kind: "api", Scope: "full", SpiderIDs: []primitive.ObjectID{primitive.NewObjectID()}})
		}
		c.Next()
	}, PlatformMutationGuard())
	h := MountController{Manager: m}
	g.GET("/mounts", h.List)
	g.POST("/mounts", h.Save)
	g.PUT("/mounts/:id", h.Save)
	g.DELETE("/mounts/:id", h.Delete)
	g.POST("/mounts/:id/check", h.Check)
	request := func(actor, method, path, raw string, want int) map[string]any {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Fixture-Actor", actor)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s %s actor=%s: got %d want %d: %s", method, path, actor, w.Code, want, w.Body.String())
		}
		if bytes.Contains(w.Body.Bytes(), []byte("fixture-password")) || bytes.Contains(w.Body.Bytes(), []byte("password_cipher")) {
			t.Fatal("credential leaked in response")
		}
		out := map[string]any{}
		if w.Body.Len() > 0 {
			if e := json.Unmarshal(w.Body.Bytes(), &out); e != nil {
				t.Fatal(e)
			}
		}
		return out
	}
	request("", http.MethodGet, "/mounts", "", 401)
	for _, actor := range []string{"member", "read-token", "bound-token"} {
		request(actor, "GET", "/mounts", "", 403)
		request(actor, "POST", "/mounts", `{}`, 403)
	}
	before := d.mutations
	out := request("admin", "GET", "/mounts", "", 200)
	if d.mutations != before {
		t.Fatal("GET mutated mounts")
	}
	if out["data"].(map[string]any)["capabilities"].(map[string]any)["scope"] != "host" {
		t.Fatal(out)
	}
	for _, raw := range []string{`{"name":"x","Name":"y"}`, `{"password_cipher":"injected"}`, `{} {}`, `[]`, strings.Repeat(" ", 17*1024)} {
		request("admin", "POST", "/mounts", raw, 400)
	}
	body := `{"source":"//192.168.110.10/shared","alias":"nas","username":"fixture","password":"fixture-password","read_only":false,"test_write":false}`
	created := request("admin", "POST", "/mounts", body, 200)
	if created["data"].(map[string]any)["key"] != "nas" {
		t.Fatal("legacy request did not receive a default SDK key")
	}
	if _, exists := created["data"].(map[string]any)["name"]; exists {
		t.Fatal("obsolete name returned by mount API")
	}
	request("admin", "POST", "/mounts", body, 409)
	request("admin", "POST", "/mounts", strings.Replace(body, `"alias":"nas"`, `"alias":"other","key":"nas"`, 1), 409)
	request("admin", "PUT", "/mounts/nas", strings.Replace(body, `"alias":"nas"`, `"alias":"nas","key":"../escape"`, 1), 400)
	request("admin", "POST", "/mounts/nas/check", `{"test_write":false}`, 200)
	request("admin", "POST", "/mounts/nas/check", `{"test_write":true,"command":"sh"}`, 400)
	release, e := m.AcquireUse()
	if e != nil {
		t.Fatal(e)
	}
	request("admin", "DELETE", "/mounts/nas", "", 409)
	request("admin", "PUT", "/mounts/nas", `{"key":"stable_key","source":"//192.168.110.10/shared","alias":"nas","username":"fixture","read_only":false}`, 409)
	request("admin", "PUT", "/mounts/nas", `{"name":"Renamed","source":"//192.168.110.10/shared","alias":"nas","username":"fixture","read_only":false}`, 200)
	request("admin", "PUT", "/mounts/nas", `{"name":"Renamed","source":"//192.168.110.10/other","alias":"nas","username":"fixture","read_only":false}`, 409)
	release()
	before = d.mutations
	keyed := request("admin", "PUT", "/mounts/nas", `{"key":"stable_key","source":"//192.168.110.10/shared","alias":"nas","username":"fixture","read_only":false}`, 200)
	if keyed["data"].(map[string]any)["key"] != "stable_key" || before != d.mutations {
		t.Fatal("key-only change remounted or lost the key")
	}
	request("admin", "DELETE", "/mounts/nas", "", 200)
	request("admin", "DELETE", "/mounts/nas", "", 404)
	out = request("admin", "GET", "/mounts", "", 200)
	if len(out["data"].(map[string]any)["mounts"].([]any)) != 0 {
		t.Fatal("deleted item remained")
	}
}
