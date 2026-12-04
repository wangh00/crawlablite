package controllers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"crawlablite.local/core/argumenthints"
	"crawlablite.local/core/middlewares"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/user"
	"crawlablite.local/db/mongo"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Real Mongo/JWT/controller/subprocess, isolated tmpfs database only; never production.
func TestArgumentHintsIntegration(t *testing.T) {
	const uri = "mongodb://127.0.0.1:37021"
	if os.Getenv("CRAWLABLITE_TEST_ARGUMENTS_MONGO") != uri {
		t.Skip("isolated argparse fixture disabled")
	}
	viper.Set("mongo.uri", uri)
	viper.Set("mongo.db", "crawlablite_argparse_fixture")
	viper.Set("auth.disabled", false)
	work := t.TempDir()
	viper.Set("workspace", work)
	viper.Set("log.path", t.TempDir())
	viper.Set("node.metadata", t.TempDir())
	inspector := os.Getenv("CRAWLABLITE_TEST_INSPECTOR")
	if inspector == "" {
		inspector, _ = filepath.Abs("../../tools/inspect_argparse.py")
	}
	viper.Set("arguments.inspector", inspector)
	t.Setenv("CRAWLABLITE_AUTH_JWT_KEY_FILE", filepath.Join(t.TempDir(), "api-jwt.key"))
	t.Setenv("CRAWLABLITE_HINT_PRIVATE", "test-environment-value-must-not-leak")
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	client, e := mongo.GetMongoClient()
	if e != nil {
		t.Fatal(e)
	}
	db := client.Database("crawlablite_argparse_fixture")
	names, e := db.ListCollectionNames(ctx, bson.M{})
	if e != nil || len(names) != 0 {
		t.Fatal("fixture DB must be empty", e)
	}
	defer db.Drop(context.Background())
	insert := func(col string, d interface{}) {
		t.Helper()
		if _, e := db.Collection(col).InsertOne(ctx, d); e != nil {
			t.Fatal(e)
		}
	}
	actors := map[string]primitive.ObjectID{"admin": primitive.NewObjectID(), "owner": primitive.NewObjectID(), "member": primitive.NewObjectID(), "other": primitive.NewObjectID()}
	for name, id := range actors {
		role := "normal"
		if name == "admin" {
			role = "admin"
		}
		insert("users", bson.M{"_id": id, "username": name, "role": role, "password": "fixture-only-not-a-login"})
	}
	sid := primitive.NewObjectID()
	insert("spiders", bson.M{"_id": sid, "created_by": actors["owner"], "collaborator_ids": []primitive.ObjectID{actors["member"]}, "sharing_revision": 1, "cmd": "python -u main.py", "param": "--limit 8", "run_presets": []bson.M{{"name": "fixture preset", "param": "--limit 3"}}})
	root := filepath.Join(work, sid.Hex())
	if e := os.MkdirAll(root, 0700); e != nil {
		t.Fatal(e)
	}
	marker := filepath.Join(root, "executed")
	source := fmt.Sprintf(`open(%q, 'w').write('bad')
raise RuntimeError('entry must never run')
import argparse, os
p=argparse.ArgumentParser()
p.add_argument('-l', '--limit', type=int, default=0, help='最大条数')
p.add_argument('--runtime', default=os.getenv('CRAWLABLITE_HINT_PRIVATE'))
p.add_argument('--password', default='test-default-must-be-hidden')
`, marker)
	if e := os.WriteFile(filepath.Join(root, "main.py"), []byte(source), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(root, "other.py"), []byte("import argparse\np=argparse.ArgumentParser()\np.add_argument('--offset', default=7)\n"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(work, "outside.py"), []byte(source), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(filepath.Join(work, "outside.py"), filepath.Join(root, "link.py")); e != nil {
		t.Fatal(e)
	}
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middlewares.AuthorizationMiddlewareV2(), PlatformMutationGuard())
	r.GET("/spiders/:id/argument-hints", GetSpiderArgumentHints)
	svc, e := user.GetUserServiceV2()
	if e != nil {
		t.Fatal(e)
	}
	tokens := map[string]string{}
	for name, id := range actors {
		u, e := service.NewModelServiceV2[models.UserV2]().GetById(id)
		if e != nil {
			t.Fatal(e)
		}
		tokens[name], e = svc.MakeToken(u)
		if e != nil {
			t.Fatal(e)
		}
	}
	readSpider := func() bson.Raw {
		t.Helper()
		d, e := db.Collection("spiders").FindOne(ctx, bson.M{"_id": sid}).DecodeBytes()
		if e != nil {
			t.Fatal(e)
		}
		return d
	}
	baseline := readSpider()
	request := func(actor, id string, command *string, want int) *argumenthints.Report {
		t.Helper()
		path := "/spiders/" + id + "/argument-hints"
		if command != nil {
			path += "?cmd=" + url.QueryEscape(*command)
		}
		w := httptest.NewRecorder()
		q := httptest.NewRequest("GET", path, nil)
		if token := tokens[actor]; token != "" {
			q.Header.Set("Authorization", token)
		}
		r.ServeHTTP(w, q)
		if w.Code != want {
			t.Fatalf("%s %s: got %d want %d: %s", actor, path, w.Code, want, w.Body)
		}
		if strings.Contains(w.Body.String(), "test-default-must-be-hidden") || strings.Contains(w.Body.String(), "test-environment-value-must-not-leak") || strings.Contains(w.Body.String(), work) {
			t.Fatal("response leaked source default, environment or absolute workspace")
		}
		if want != 200 {
			return nil
		}
		var result struct {
			Data argumenthints.Report `json:"data"`
		}
		if e := json.Unmarshal(w.Body.Bytes(), &result); e != nil {
			t.Fatal(e)
		}
		return &result.Data
	}
	request("", sid.Hex(), nil, 401)
	request("other", sid.Hex(), nil, 403)
	request("owner", "invalid", nil, 400)
	for _, actor := range []string{"owner", "admin", "member"} {
		result := request(actor, sid.Hex(), nil, 200)
		if result.Status != "partial" || len(result.Arguments) != 3 || result.Arguments[0].DefaultText != "0" || result.Arguments[0].Help != "最大条数" || result.Arguments[1].DefaultKind != "dynamic" || result.Arguments[2].DefaultKind != "redacted" {
			t.Fatalf("wrong declaration report: %+v", result)
		}
	}
	command := "python other.py"
	if result := request("member", sid.Hex(), &command, 200); result.Entry != "other.py" || result.Arguments[0].Names[0] != "--offset" {
		t.Fatal("edited command ignored", result)
	}
	for _, cmd := range []string{"python ../outside.py", "python link.py", "python missing.py"} {
		if result := request("owner", sid.Hex(), &cmd, 200); result.Status != "unavailable" || len(result.Arguments) != 0 {
			t.Fatal("outside/missing/symlink not blocked", result)
		}
	}
	command = "bash main.py"
	if result := request("owner", sid.Hex(), &command, 200); result.Status != "unsupported" {
		t.Fatal("non-Python command inspected", result)
	}
	if !bytes.Equal(readSpider(), baseline) {
		t.Fatal("GET changed command, params, presets, permissions or persistent metadata")
	}
	if _, e := db.Collection("spiders").UpdateOne(ctx, bson.M{"_id": sid}, bson.M{"$set": bson.M{"collaborator_ids": []primitive.ObjectID{}, "sharing_revision": 2}}); e != nil {
		t.Fatal(e)
	}
	baseline = readSpider()
	request("member", sid.Hex(), nil, 403)
	request("owner", sid.Hex(), nil, 200)
	if !bytes.Equal(readSpider(), baseline) {
		t.Fatal("read after revoke mutated crawler")
	}
	for _, col := range []string{"tasks", "schedules", "results", "spider_stats"} {
		if n, e := db.Collection(col).CountDocuments(ctx, bson.M{}); e != nil || n != 0 {
			t.Fatal("hint request wrote runtime state", col, n, e)
		}
	}
	if raw, e := os.ReadFile(filepath.Join(root, "main.py")); e != nil || string(raw) != source {
		t.Fatal("hint request modified entry", e)
	}
	if _, e := os.Stat(marker); !os.IsNotExist(e) {
		t.Fatal("hint request executed source")
	}
	t.Log("PASS: real stdlib AST subprocess, Mongo/JWT ACL owner/admin/co-manager, revoke 403, command override, no script/env execution, no defaults/params/presets/tasks/data writes, traversal/symlink refusal")
}
