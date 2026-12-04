package controllers

import (
	"context"
	"crawlablite.local/core/middlewares"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/user"
	"crawlablite.local/db/mongo"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNodeVisibilityIntegration(t *testing.T) {
	if os.Getenv("CRAWLABLITE_TEST_NODE_VIEW_MONGO") != "mongodb://127.0.0.1:37020" {
		t.Skip("isolated node-view fixture disabled")
	}
	viper.Set("mongo.uri", "mongodb://127.0.0.1:37020")
	viper.Set("mongo.db", "crawlablite_node_view_fixture")
	viper.Set("auth.disabled", false)
	t.Setenv("CRAWLABLITE_AUTH_JWT_KEY_FILE", filepath.Join(t.TempDir(), "api-jwt.key"))
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	client, e := mongo.GetMongoClient()
	if e != nil {
		t.Fatal(e)
	}
	db := client.Database("crawlablite_node_view_fixture")
	names, e := db.ListCollectionNames(ctx, bson.M{})
	if e != nil || len(names) != 0 {
		t.Fatal("fixture database must be empty")
	}
	defer db.Drop(context.Background())
	insert := func(col string, doc interface{}) {
		t.Helper()
		if _, e := db.Collection(col).InsertOne(ctx, doc); e != nil {
			t.Fatal(e)
		}
	}
	uid := primitive.NewObjectID()
	insert("users", bson.M{"_id": uid, "username": "node-view-admin", "role": "admin"})
	auth, e := user.GetUserServiceV2()
	if e != nil {
		t.Fatal(e)
	}
	u, e := service.NewModelServiceV2[models.UserV2]().GetById(uid)
	if e != nil {
		t.Fatal(e)
	}
	token, e := auth.MakeToken(u)
	if e != nil {
		t.Fatal(e)
	}
	offlineID := primitive.NewObjectID()
	for _, n := range []struct {
		name, status            string
		active, master, enabled bool
		id                      primitive.ObjectID
	}{
		{"master", "on", true, true, true, primitive.NewObjectID()},
		{"old-worker", "off", false, false, true, offlineID},
		{"remote-worker", "on", true, false, true, primitive.NewObjectID()},
		{"stale-status-worker", "on", false, false, true, primitive.NewObjectID()},
		{"registering-worker", "r", true, false, true, primitive.NewObjectID()},
		{"disabled-online-worker", "on", true, false, false, primitive.NewObjectID()},
	} {
		insert("nodes", bson.M{"_id": n.id, "name": n.name, "status": n.status, "active": n.active, "is_master": n.master, "enabled": n.enabled})
	}
	for i := 0; i < 14; i++ {
		insert("nodes", bson.M{"_id": primitive.NewObjectID(), "name": fmt.Sprintf("online-worker-%02d", i), "status": "on", "active": true, "enabled": true, "is_master": false})
	}
	taskID := primitive.NewObjectID()
	insert("tasks", bson.M{"_id": taskID, "node_id": offlineID, "status": "finished"})
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middlewares.AuthorizationMiddlewareV2(), PlatformMutationGuard())
	RegisterController(r.Group("/"), "/nodes", NewControllerV2[models.NodeV2]())
	req := func(path string) map[string]interface{} {
		t.Helper()
		w := httptest.NewRecorder()
		q := httptest.NewRequest("GET", path, nil)
		q.Header.Set("Authorization", token)
		r.ServeHTTP(w, q)
		if w.Code != 200 {
			t.Fatalf("node-view GET failed: %d %s", w.Code, w.Body.String())
		}
		out := map[string]interface{}{}
		if e := json.Unmarshal(w.Body.Bytes(), &out); e != nil {
			t.Fatal(e)
		}
		return out
	}
	query := func(page int, conditions []bson.M) string {
		raw, _ := json.Marshal(conditions)
		return fmt.Sprintf("/nodes?page=%d&size=10&conditions=%s", page, url.QueryEscape(string(raw)))
	}
	scope := []bson.M{{"key": "status", "op": "eq", "value": "on"}, {"key": "active", "op": "eq", "value": true}}
	first, second := req(query(1, scope)), req(query(2, scope))
	if first["total"] != float64(17) || second["total"] != float64(17) || len(first["data"].([]interface{})) != 10 || len(second["data"].([]interface{})) != 7 {
		t.Fatal("online pagination/total mismatch")
	}
	seenRemote, seenDisabled := false, false
	for _, page := range []map[string]interface{}{first, second} {
		for _, item := range page["data"].([]interface{}) {
			n := item.(map[string]interface{})
			if n["status"] != "on" || n["active"] != true {
				t.Fatal("non-live node leaked into live list")
			}
			seenRemote = seenRemote || n["name"] == "remote-worker"
			seenDisabled = seenDisabled || n["name"] == "disabled-online-worker"
		}
	}
	if !seenRemote || !seenDisabled {
		t.Fatal("online scope incorrectly restricted to local/enabled workers")
	}
	all := req("/nodes?all=true")
	if len(all["data"].([]interface{})) != 20 {
		t.Fatal("historical node dictionary was narrowed")
	}
	history := req(query(1, []bson.M{}))
	if history["total"] != float64(20) {
		t.Fatal("show-history query lost records")
	}
	off := req(query(1, []bson.M{{"key": "status", "op": "eq", "value": "off"}}))
	if off["total"] != float64(1) {
		t.Fatal("offline filter broken")
	}
	named := req(query(1, append(scope, bson.M{"key": "name", "op": "c", "value": "remote"})))
	if named["total"] != float64(1) {
		t.Fatal("search no longer composes with online scope")
	}
	if req("/nodes/" + offlineID.Hex())["data"].(map[string]interface{})["name"] != "old-worker" {
		t.Fatal("historical node detail lost")
	}
	var original bson.M
	if e = db.Collection("tasks").FindOne(ctx, bson.M{"_id": taskID}).Decode(&original); e != nil || original["node_id"] != offlineID {
		t.Fatal("historical task-node link changed")
	}
	count, e := db.Collection("nodes").CountDocuments(ctx, bson.M{})
	if e != nil || count != 20 {
		t.Fatal("visibility query mutated node registry")
	}
	t.Log("Real authenticated Mongo node pagination/search/history and task-node preservation passed")
}
