package controllers

import (
	"bytes"
	"context"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	tasklog "crawlablite.local/core/task/log"
	"crawlablite.local/core/user"
	db "crawlablite.local/db/mongo"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTaskLogStorageIntegration(t *testing.T) {
	const uri = "mongodb://127.0.0.1:37023"
	if os.Getenv("CRAWLABLITE_TEST_PYENV_MONGO") != uri {
		t.Skip("isolated log fixture disabled")
	}
	viper.Set("mongo.uri", uri)
	viper.Set("mongo.db", "crawlablite_task_logs_fixture_24")
	viper.Set("auth.disabled", false)
	root := t.TempDir()
	viper.Set("log.path", root)
	viper.Set("log.maxTaskBytes", 8192)
	viper.Set("log.segmentBytes", 2048)
	viper.Set("log.maxTotalBytes", 32768)
	viper.Set("log.minFreeBytes", -1)
	t.Setenv("CRAWLABLITE_AUTH_JWT_KEY_FILE", filepath.Join(t.TempDir(), "api-jwt.key"))
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	client, e := db.GetMongoClient()
	if e != nil {
		t.Fatal(e)
	}
	database := client.Database("crawlablite_task_logs_fixture_24")
	names, e := database.ListCollectionNames(ctx, bson.M{})
	if e != nil || len(names) != 0 {
		t.Fatal("fixture DB must start empty", e)
	}
	defer database.Drop(context.Background())
	insert := func(col string, value any) {
		t.Helper()
		if _, e := database.Collection(col).InsertOne(ctx, value); e != nil {
			t.Fatal(e)
		}
	}
	actors := map[string]primitive.ObjectID{"admin": primitive.NewObjectID(), "owner": primitive.NewObjectID(), "other": primitive.NewObjectID()}
	tokens := map[string]string{}
	auth, e := user.GetUserServiceV2()
	if e != nil {
		t.Fatal(e)
	}
	for name, id := range actors {
		role := "normal"
		if name == "admin" {
			role = "admin"
		}
		insert("users", bson.M{"_id": id, "username": name, "role": role})
		u, e := service.NewModelServiceV2[models.UserV2]().GetById(id)
		if e != nil {
			t.Fatal(e)
		}
		tokens[name], e = auth.MakeToken(u)
		if e != nil {
			t.Fatal(e)
		}
	}
	sid, tid, empty := primitive.NewObjectID(), primitive.NewObjectID(), primitive.NewObjectID()
	insert("spiders", bson.M{"_id": sid, "name": "log-fixture", "created_by": actors["owner"]})
	for _, id := range []primitive.ObjectID{tid, empty} {
		insert("tasks", bson.M{"_id": id, "spider_id": sid, "status": "finished", "created_by": actors["owner"]})
	}
	raw, e := tasklog.GetFileLogDriver()
	if e != nil {
		t.Fatal(e)
	}
	driver := raw.(*tasklog.FileLogDriver)
	driver.SetActiveTasksProvider(func() (map[string]bool, error) { return map[string]bool{tid.Hex(): true}, nil })
	for i := 0; i < 200; i++ {
		if e = driver.WriteLine(tid.Hex(), fmt.Sprintf("LOG-%04d %s", i, strings.Repeat("汉", 20))); e != nil {
			t.Fatal(e)
		}
	}
	gin.SetMode(gin.TestMode)
	router := gin.New()
	if e = InitRoutes(router); e != nil {
		t.Fatal(e)
	}
	request := func(actor, path string, want int) *httptest.ResponseRecorder {
		t.Helper()
		q := httptest.NewRequest("GET", path, nil)
		q.Header.Set("Authorization", tokens[actor])
		w := httptest.NewRecorder()
		router.ServeHTTP(w, q)
		if w.Code != want {
			t.Fatalf("%s %s: %d != %d: %s", actor, path, w.Code, want, w.Body.String())
		}
		return w
	}
	path := "/tasks/" + tid.Hex() + "/logs"
	request("", path, 401)
	request("other", path, 403)
	request("other", path+"?download=true", 403)
	decode := func(w *httptest.ResponseRecorder) map[string]any {
		t.Helper()
		var out map[string]any
		if e := json.Unmarshal(w.Body.Bytes(), &out); e != nil {
			t.Fatal(e)
		}
		return out
	}
	for _, actor := range []string{"owner", "admin"} {
		out := decode(request(actor, path+"?tail=true&size=20&page=99999", 200))
		rows := out["data"].([]any)
		if len(rows) == 0 || !strings.Contains(fmt.Sprint(rows), "LOG-0199") {
			t.Fatal(out)
		}
		meta := out["log_meta"].(map[string]any)
		if meta["rotated"] != true || meta["max_task_bytes"] != float64(8192) {
			t.Fatal(out)
		}
		for _, secret := range []string{root, "api-jwt.key", "node_key", "lease"} {
			if strings.Contains(fmt.Sprint(out), secret) {
				t.Fatal("private metadata leaked")
			}
		}
	}
	bounded := decode(request("owner", path+"?page=9223372036854775807&size=999999", 200))
	if bounded["size"] != float64(2000) {
		t.Fatal(bounded)
	}
	exported := request("owner", path+"?download=true", 200)
	if exported.Body.Len() > 8192 || !strings.Contains(exported.Body.String(), "LOG-0199") || strings.Contains(exported.Body.String(), "LOG-0000") || !strings.Contains(exported.Header().Get("Content-Disposition"), tid.Hex()) {
		t.Fatal("download is not the retained snapshot")
	}
	var expected bytes.Buffer
	if e = driver.StreamSnapshot(tid.Hex(), &expected); e != nil || expected.String() != exported.Body.String() {
		t.Fatal(e)
	}
	missing := decode(request("owner", "/tasks/"+empty.Hex()+"/logs", 200))
	if len(missing["data"].([]any)) != 0 || missing["log_meta"].(map[string]any)["available"] != false {
		t.Fatal(missing)
	}
	viper.Set("log.minFreeBytes", int64(1)<<60)
	if e = driver.WriteLine(tid.Hex(), "pause-not-a-failed-RPC"); e != nil {
		t.Fatal(e)
	}
	paused := decode(request("owner", path, 200))
	if paused["log_meta"].(map[string]any)["write_paused"] != true {
		t.Fatal(paused)
	}
	task, e := service.NewModelServiceV2[models.TaskV2]().GetById(tid)
	if e != nil || task.Status != "finished" {
		t.Fatal("log pressure changed task state", e)
	}
	fmt.Println("PASS: real JWT/ACL for paged and streamed logs, rotating latest window, bounded page sizes/bytes, no private paths, empty/cleared metadata, low-disk pause without task mutation, download snapshot equals retained data")
}
