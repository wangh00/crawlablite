package controllers

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/user"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func scopeFixture(method, path, route string, token *models.TokenV2, body string) *gin.Context {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(method, path, bytes.NewBufferString(body))
	// Populate FullPath through an actual matched Gin route.
	r := gin.New()
	r.Handle(method, route, func(actual *gin.Context) { c = actual; c.Set(user.AccessTokenContextKey, token) })
	r.ServeHTTP(w, c.Request)
	return c
}
func TestAPITokenScopeRoutes(t *testing.T) {
	token := &models.TokenV2{Kind: "api", Scope: "read"}
	for _, s := range []struct {
		method, path string
		allowed      bool
	}{
		{"GET", "/spiders", true}, {"GET", "/integrations/context", true}, {"GET", "/integrations/skill", true}, {"GET", "/users/me", true},
		{"GET", "/users", false}, {"GET", "/env", false}, {"GET", "/tokens", false}, {"POST", "/spiders/:id/run", false},
	} {
		c := scopeFixture(s.method, s.path, s.path, token, "{}")
		if (guardAPIToken(c) == nil) != s.allowed {
			t.Fatal(s)
		}
	}
	token.Scope = "run"
	for _, s := range []struct {
		method, path string
		allowed      bool
	}{
		{"POST", "/tasks/run", true}, {"POST", "/tasks/:id/cancel", true}, {"POST", "/tasks/:id/restart", true}, {"POST", "/spiders/:id/run", true},
		{"POST", "/spiders/:id/files/save", false}, {"POST", "/tasks/:id/result-sync", false}, {"DELETE", "/spiders/:id", false}, {"POST", "/users", false},
		{"POST", "/export/json", false},
	} {
		c := scopeFixture(s.method, s.path, s.path, token, "{}")
		if (guardAPIToken(c) == nil) != s.allowed {
			t.Fatal(s)
		}
	}
	token.Scope = "manage"
	for _, path := range []string{"/users", "/tokens", "/settings"} {
		if guardAPIToken(scopeFixture("POST", path, path, token, "{}")) == nil {
			t.Fatal("manage exceeded crawler scope")
		}
	}
	token.Scope = "full"
	if guardAPIToken(scopeFixture("POST", "/users", "/users", token, "{}")) != nil {
		t.Fatal("full scope blocked")
	}
	if guardAPIToken(scopeFixture("POST", "/tokens", "/tokens", token, "{}")) == nil {
		t.Fatal("API minted token")
	}
	token.Kind = "legacy"
	if guardAPIToken(scopeFixture("GET", "/tokens", "/tokens", token, "")) != nil {
		t.Fatal("legacy session compatibility")
	}
}
func TestAPITokenBindingAndListIntersection(t *testing.T) {
	id := primitive.NewObjectID()
	other := primitive.NewObjectID()
	token := &models.TokenV2{Kind: "api", Scope: "run", SpiderIDs: []primitive.ObjectID{id}}
	c := scopeFixture("POST", "/tasks/run", "/tasks/run", token, `{"spider_id":"`+id.Hex()+`"}`)
	if e := guardAPIToken(c); e != nil {
		t.Fatal(e)
	}
	c = scopeFixture("POST", "/tasks/run", "/tasks/run", token, `{"spider_id":"`+other.Hex()+`"}`)
	if e := guardAPIToken(c); e == nil {
		t.Fatal("outside target admitted")
	}
	for _, path := range []string{"/spiders", "/tasks", "/schedules"} {
		c = scopeFixture("GET", path, path, token, "")
		c.Set("resource_query", bson.M{"fixture_acl": true})
		filterAPITokenLists(c)
		q, _ := c.Get("resource_query")
		data, _ := json.Marshal(q)
		if !bytes.Contains(data, []byte(id.Hex())) || !bytes.Contains(data, []byte("fixture_acl")) {
			t.Fatal("missing intersection")
		}
	}
}
func TestSkillBundleFixedResources(t *testing.T) {
	root := t.TempDir()
	os.Mkdir(filepath.Join(root, "scripts"), 0700)
	for name, data := range map[string]string{"SKILL.md": "---\nname: fixture\n---\n", "scripts/client.py": "print('fixture')", "secret.txt": "must-not-package"} {
		if e := os.WriteFile(filepath.Join(root, filepath.FromSlash(name)), []byte(data), 0600); e != nil {
			t.Fatal(e)
		}
	}
	skill, _ := skillBundle("crawlablite-control")
	blob, e := buildSkillBundle(root, skill)
	if e != nil {
		t.Fatal(e)
	}
	z, e := zip.NewReader(bytes.NewReader(blob), int64(len(blob)))
	if e != nil {
		t.Fatal(e)
	}
	if len(z.File) != 2 || z.File[0].Name != "crawlablite-control/SKILL.md" || z.File[1].Name != "crawlablite-control/scripts/client.py" {
		t.Fatal("unexpected resources")
	}
	os.Remove(filepath.Join(root, "scripts", "client.py"))
	if _, e := buildSkillBundle(root, skill); e == nil {
		t.Fatal("missing resource accepted")
	}
}

func TestMutationIdentityAliases(t *testing.T) {
	id := primitive.NewObjectID()
	other := primitive.NewObjectID()
	for _, raw := range []string{`{"spider_id":"` + id.Hex() + `","SPIDER_ID":"` + other.Hex() + `"}`, `{"cmd":"allowed","CMD":"different"}`, `{"ids":[],"ids":[]}`, `null`} {
		if uniqueMutationKeys([]byte(raw)) == nil {
			t.Fatal("ambiguous payload accepted")
		}
	}
	if uniqueMutationKeys([]byte(`{"ids":[],"IDſ":[]}`)) == nil {
		t.Fatal("Unicode case alias accepted")
	}
	if canonicalMutationKey("TOKEN") != canonicalMutationKey("toKen") {
		t.Fatal("JSON Unicode fold mismatch")
	}
	if e := uniqueMutationKeys([]byte(`{"spider_id":"` + id.Hex() + `","args":["中文"]}`)); e != nil {
		t.Fatal(e)
	}
	got, e := bodyObjectID(map[string]json.RawMessage{"SPIDER_ID": json.RawMessage(`"` + id.Hex() + `"`)}, "spider_id")
	if e != nil || got != id {
		t.Fatal("case insensitive binding diverged")
	}
	if _, e := bodyObjectID(map[string]json.RawMessage{"spider_id": json.RawMessage(`"` + id.Hex() + `"`), "SPIDER_ID": json.RawMessage(`"` + other.Hex() + `"`)}, "spider_id"); e == nil {
		t.Fatal("identity aliases accepted")
	}
}
