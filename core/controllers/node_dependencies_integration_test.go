package controllers

import (
	"bytes"
	"context"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/nodeenv"
	"crawlablite.local/core/user"
	db "crawlablite.local/db/mongo"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNodeDependenciesIntegration(t *testing.T) {
	const uri = "mongodb://127.0.0.1:37023"
	if os.Getenv("CRAWLABLITE_TEST_NODE_DEPS_MONGO") != uri {
		t.Skip("isolated Node dependency fixture disabled")
	}
	viper.Set("mongo.uri", uri)
	viper.Set("mongo.db", "crawlablite_node_fixture_27")
	viper.Set("auth.disabled", false)
	viper.Set("workspace", t.TempDir())
	t.Setenv("CRAWLABLITE_AUTH_JWT_KEY_FILE", filepath.Join(t.TempDir(), "api-jwt.key"))
	viper.Set("grpc.authKey", "fixture-node-channel-27")
	client, e := db.GetMongoClient()
	if e != nil {
		t.Fatal(e)
	}
	database := client.Database("crawlablite_node_fixture_27")
	ctx := context.Background()
	if names, e := database.ListCollectionNames(ctx, bson.M{}); e != nil || len(names) > 0 {
		t.Fatal("fixture database not empty", e)
	}
	defer database.Drop(ctx)
	ids := map[string]primitive.ObjectID{"admin": primitive.NewObjectID(), "member": primitive.NewObjectID(), "other": primitive.NewObjectID()}
	credentials := map[string]string{}
	for name, id := range ids {
		role := "normal"
		if name == "admin" {
			role = "admin"
		}
		if _, e = database.Collection("users").InsertOne(ctx, bson.M{"_id": id, "username": name, "password": "fixture-password", "role": role}); e != nil {
			t.Fatal(e)
		}
	}
	auth, e := user.GetUserServiceV2()
	if e != nil {
		t.Fatal(e)
	}
	for name, id := range ids {
		u, e := service.NewModelServiceV2[models.UserV2]().GetById(id)
		if e != nil {
			t.Fatal(e)
		}
		credentials[name], e = auth.MakeToken(u)
		if e != nil {
			t.Fatal(e)
		}
	}
	sid, nid := primitive.NewObjectID(), primitive.NewObjectID()
	database.Collection("spiders").InsertOne(ctx, bson.M{"_id": sid, "name": "fixture-node", "created_by": ids["member"], "cmd": "node main.js"})
	database.Collection("nodes").InsertOne(ctx, bson.M{"_id": nid, "name": "fixture-node", "key": "fixture-node-key-27", "active": true, "enabled": true, "status": "on"})
	root := filepath.Join(viper.GetString("workspace"), sid.Hex())
	os.MkdirAll(root, 0700)
	packagePath := filepath.Join(root, "package.json")
	os.WriteFile(packagePath, []byte(`{"dependencies":{"axios":"^1.0.0"},"description":"snapshot-CANARY-27"}`), 0600)
	gin.SetMode(gin.TestMode)
	router := gin.New()
	if e = InitRoutes(router); e != nil {
		t.Fatal(e)
	}
	request := func(actor, method, path string, body any, want int) map[string]any {
		t.Helper()
		raw, _ := json.Marshal(body)
		r := httptest.NewRequest(method, path, bytes.NewReader(raw))
		r.Header.Set("Content-Type", "application/json")
		if credentials[actor] != "" {
			r.Header.Set("Authorization", credentials[actor])
		}
		if actor == "node" {
			r.Header.Set("X-Crawlablite-Worker-Key", "fixture-node-channel-27")
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s actor=%s status=%d want=%d %s", method, path, actor, w.Code, want, w.Body.String())
		}
		var out map[string]any
		if e := json.Unmarshal(w.Body.Bytes(), &out); e != nil {
			t.Fatal(e)
		}
		return out
	}
	base := "/spiders/" + sid.Hex()
	request("", "GET", base+"/node-manifests", nil, 401)
	request("other", "GET", base+"/node-manifests", nil, 403)
	r := request("member", "GET", base+"/node-manifests", nil, 200)["data"].(map[string]any)["files"].([]any)[0].(map[string]any)
	if _, exists := r["files"]; exists {
		t.Fatal("raw manifests exposed")
	}
	body := bson.M{"node_id": nid, "path": "package.json", "digest": r["digest"], "registry": "https://registry.npmjs.org/"}
	request("member", "POST", base+"/node-dependencies/install", body, 403)
	request("admin", "POST", base+"/node-dependencies/install", body, 409)
	runtime := bson.M{"executable": "/usr/local/bin/node", "version": "v22.23.3", "npm_executable": "/usr/local/lib/node_modules/npm/bin/npm-cli.js", "npm_version": "10.9.0", "status": "ready"}
	poll := bson.M{"node_key": "fixture-node-key-27", "agent_id": strings.Repeat("a", 32), "runtime": runtime}
	request("", "POST", "/sync/node-dependencies/poll", poll, 401)
	request("node", "POST", "/sync/node-dependencies/poll", poll, 200)
	var n models.NodeV2
	database.Collection("nodes").FindOne(ctx, bson.M{"_id": nid}).Decode(&n)
	if n.NodeRuntime == nil || n.NodeRuntime.Version != "v22.23.3" {
		t.Fatal("capability not recorded")
	}
	bad := bson.M{"node_id": nid, "path": "package.json", "digest": r["digest"], "registry": "https://secret:password@example.invalid/"}
	request("admin", "POST", base+"/node-dependencies/install", bad, 400)
	os.WriteFile(packagePath, []byte(`{"dependencies":{"axios":"^2.0.0"}}`), 0600)
	request("admin", "POST", base+"/node-dependencies/install", body, 409)
	r = request("member", "GET", base+"/node-manifests", nil, 200)["data"].(map[string]any)["files"].([]any)[0].(map[string]any)
	body["digest"] = r["digest"]
	tid := primitive.NewObjectID()
	database.Collection("tasks").InsertOne(ctx, bson.M{"_id": tid, "spider_id": sid, "status": "running"})
	request("admin", "POST", base+"/node-dependencies/install", body, 409)
	database.Collection("tasks").DeleteOne(ctx, bson.M{"_id": tid})
	created := request("admin", "POST", base+"/node-dependencies/install", body, 200)["data"].(map[string]any)
	jid := created["_id"].(string)
	for _, key := range []string{"files", "lease", "agent_id"} {
		if _, ok := created[key]; ok {
			t.Fatal("private node channel field exposed", key)
		}
	}
	request("admin", "POST", base+"/node-dependencies/install", body, 409)
	request("member", "PUT", base, bson.M{"name": "blocked"}, 409)
	if e := nodeenv.CheckDispatch(ctx, sid, nid); e == nil {
		t.Fatal("dispatch overlaps queued install")
	}
	request("member", "GET", "/node-dependency-jobs/"+jid, nil, 200)
	request("other", "GET", "/node-dependency-jobs/"+jid, nil, 403)
	packet := request("node", "POST", "/sync/node-dependencies/poll", poll, 200)["data"].(map[string]any)
	lease := packet["lease"].(string)
	if len(packet["files"].([]any)) != 1 {
		t.Fatal("missing frozen manifests")
	}
	progress := bson.M{"node_key": "fixture-node-key-27", "job_id": jid, "lease": lease, "sequence": 2, "logs": "LATEST", "log_offset": 6, "phase": "installing"}
	request("node", "POST", "/sync/node-dependencies/progress", progress, 200)
	progress["sequence"] = 1
	progress["logs"] = "OLDER"
	request("node", "POST", "/sync/node-dependencies/progress", progress, 200)
	got := request("member", "GET", "/node-dependency-jobs/"+jid, nil, 200)["data"].(map[string]any)
	if got["logs"] != "LATEST" {
		t.Fatal("old progress overwrote new log")
	}
	result := bson.M{"node_key": "fixture-node-key-27", "job_id": jid, "lease": lease, "status": "failed", "logs": "NETWORK", "log_offset": 7, "error": "fixture network failure"}
	request("node", "POST", "/sync/node-dependencies/result", result, 200)
	if e := nodeenv.CheckDispatch(ctx, sid, nid); e == nil {
		t.Fatal("failed dependency allowed dispatch")
	}
	request("node", "POST", "/sync/node-dependencies/progress", progress, 409)
	created = request("admin", "POST", base+"/node-dependencies/install", body, 200)["data"].(map[string]any)
	jid = created["_id"].(string)
	packet = request("node", "POST", "/sync/node-dependencies/poll", poll, 200)["data"].(map[string]any)
	lease = packet["lease"].(string)
	result = bson.M{"node_key": "fixture-node-key-27", "job_id": jid, "lease": "wrong", "status": "succeeded", "logs": "OK", "log_offset": 2}
	request("node", "POST", "/sync/node-dependencies/result", result, 409)
	result["lease"] = lease
	result["packages"] = []bson.M{{"name": "axios", "version": "2.0.0"}}
	request("node", "POST", "/sync/node-dependencies/result", result, 200)
	if e := nodeenv.CheckDispatch(ctx, sid, nid); e != nil {
		t.Fatal("successful retry did not unlock dispatch", e)
	}
	states := request("member", "GET", base+"/node-dependencies", nil, 200)["data"].([]any)
	if len(states) != 1 || states[0].(map[string]any)["status"] != "ready" {
		t.Fatal(states)
	}
	// A node restart fails a running operation without silently retrying npm.
	created = request("admin", "POST", base+"/node-dependencies/install", body, 200)["data"].(map[string]any)
	jid = created["_id"].(string)
	request("node", "POST", "/sync/node-dependencies/poll", poll, 200)
	poll["agent_id"] = strings.Repeat("b", 32)
	request("node", "POST", "/sync/node-dependencies/poll", poll, 200)
	got = request("member", "GET", "/node-dependency-jobs/"+jid, nil, 200)["data"].(map[string]any)
	if got["status"] != "failed" {
		t.Fatal("restart replayed installation", got)
	}
}
