package controllers

import (
	"context"
	"crawlablite.local/core/lifecycle"
	"crawlablite.local/core/middlewares"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/resultsink"
	"crawlablite.local/core/task/scheduler"
	"crawlablite.local/core/user"
	"crawlablite.local/db/mongo"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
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

func TestOwnsResource(t *testing.T) {
	a, b := primitive.NewObjectID(), primitive.NewObjectID()
	for _, c := range []struct {
		u     *models.UserV2
		owner primitive.ObjectID
		want  bool
	}{
		{nil, a, false}, {&models.UserV2{}, a, false}, {&models.UserV2{Role: "normal", BaseModelV2: models.BaseModelV2[models.UserV2]{Id: a}}, a, true},
		{&models.UserV2{Role: "normal", BaseModelV2: models.BaseModelV2[models.UserV2]{Id: a}}, b, false},
		{&models.UserV2{Role: "normal", BaseModelV2: models.BaseModelV2[models.UserV2]{Id: a}}, primitive.NilObjectID, false},
		{&models.UserV2{Role: "admin", BaseModelV2: models.BaseModelV2[models.UserV2]{Id: a}}, b, true},
	} {
		if got := owns(c.u, c.owner); got != c.want {
			t.Fatalf("ownership result %v, want %v", got, c.want)
		}
	}
}
func TestDeletionAccessIntegration(t *testing.T) {
	if os.Getenv("CRAWLABLITE_TEST_DELETE_MONGO") != "mongodb://127.0.0.1:37019" {
		t.Skip("isolated deletion fixture disabled")
	}
	viper.Set("mongo.uri", "mongodb://127.0.0.1:37019")
	viper.Set("mongo.db", "crawlablite_delete_fixture")
	work, logs := filepath.Join(t.TempDir(), "workspace"), filepath.Join(t.TempDir(), "logs")
	viper.Set("workspace", work)
	viper.Set("log.path", logs)
	viper.Set("node.metadata", t.TempDir())
	t.Setenv("CRAWLABLITE_AUTH_JWT_KEY_FILE", filepath.Join(t.TempDir(), "api-jwt.key"))
	t.Setenv("CRAWLABLITE_RESULT_SECRET_KEY_FILE", filepath.Join(t.TempDir(), "result-sink.key"))
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()
	client, e := mongo.GetMongoClient()
	if e != nil {
		t.Fatal(e)
	}
	db := client.Database("crawlablite_delete_fixture")
	names, e := db.ListCollectionNames(ctx, bson.M{})
	if e != nil || len(names) != 0 {
		t.Fatal("fixture DB must be empty")
	}
	defer db.Drop(context.Background())
	admin, alpha, beta := primitive.NewObjectID(), primitive.NewObjectID(), primitive.NewObjectID()
	sa, sb, ta, tb, plan := primitive.NewObjectID(), primitive.NewObjectID(), primitive.NewObjectID(), primitive.NewObjectID(), primitive.NewObjectID()
	actors := map[string]primitive.ObjectID{"admin": admin, "alpha": alpha, "beta": beta}
	insert := func(col string, d interface{}) {
		t.Helper()
		if _, e := db.Collection(col).InsertOne(ctx, d); e != nil {
			t.Fatal(e)
		}
	}
	for name, id := range actors {
		role := "normal"
		if name == "admin" {
			role = "admin"
		}
		insert("users", bson.M{"_id": id, "username": name, "role": role, "password": "fixture-only", "created_by": admin})
	}
	insert("spiders", bson.M{"_id": sa, "name": "alpha", "created_by": alpha, "col_name": "delete_fixture_shared", "cmd": "python main.py", "priority": 5})
	insert("spiders", bson.M{"_id": sb, "name": "beta", "created_by": beta, "col_name": "delete_fixture_beta", "cmd": "python main.py", "priority": 5})
	for _, x := range []struct {
		id, sid, owner primitive.ObjectID
		table          string
	}{{ta, sa, alpha, "delete_fixture_shared"}, {tb, sb, beta, "delete_fixture_beta"}} {
		insert("tasks", bson.M{"_id": x.id, "spider_id": x.sid, "status": "finished", "created_by": x.owner, "result_sink": bson.M{"col_name": x.table}})
		insert("task_stats", bson.M{"_id": x.id, "result_count": 3, "end_ts": time.Now().Add(-time.Minute)})
		insert("spider_stats", bson.M{"_id": x.sid, "results": 3, "tasks": 1})
	}
	insert("schedules", bson.M{"_id": plan, "spider_id": sa, "enabled": true, "entry_id": 7, "cron": "0 0 * * *", "created_by": alpha})
	insert("tokens", bson.M{"_id": primitive.NewObjectID(), "created_by": alpha, "token": "fixture alpha"})
	secretToken := primitive.NewObjectID()
	insert("tokens", bson.M{"_id": secretToken, "created_by": admin, "token": "fixture admin"})
	gin.SetMode(gin.TestMode)
	r := gin.New()
	viper.Set("auth.disabled", false)
	authSvc, e := user.GetUserServiceV2()
	if e != nil {
		t.Fatal(e)
	}
	tokens := map[string]string{}
	for name, id := range actors {
		u, e := service.NewModelServiceV2[models.UserV2]().GetById(id)
		if e != nil {
			t.Fatal(e)
		}
		tokens[name], e = authSvc.MakeToken(u)
		if e != nil {
			t.Fatal(e)
		}
	}
	forged := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"id": admin.Hex(), "username": "admin", "nbf": time.Now().Unix() - 1})
	tokens["forged"], _ = forged.SignedString([]byte("crawlab"))
	r.Use(middlewares.AuthorizationMiddlewareV2(), PlatformMutationGuard())
	r.GET("/spiders", NewControllerV2[models.SpiderV2]().GetList)
	r.GET("/spiders/:id", NewControllerV2[models.SpiderV2]().GetById)
	r.GET("/spiders/:id/data-cursor", GetSpiderDataCursor)
	r.GET("/spiders/:id/data-items/:item_id", GetSpiderDataItem)
	r.GET("/spiders/:id/run-presets", GetSpiderRunPresets)
	r.GET("/tasks/:id/logs", func(c *gin.Context) { HandleSuccess(c) })
	r.POST("/export/:type", PostExport)
	r.GET("/spiders/:id/delete-policy", GetSpiderDeletePolicy)
	r.DELETE("/spiders/:id", DeleteSpiderById)
	r.DELETE("/spiders", DeleteSpiderList)
	r.PATCH("/spiders", PatchSpidersWithSinkGuard)
	r.POST("/spiders", PostSpider)
	r.POST("/spiders/:id/run", func(c *gin.Context) { HandleSuccess(c) }) // no runner is started in fixture
	r.POST("/spiders/:id/files/save", PostSpiderSaveFile)
	r.DELETE("/tasks/:id", DeleteTaskById)
	r.DELETE("/tasks", DeleteList)
	r.POST("/tasks/run", func(c *gin.Context) { HandleSuccess(c) })
	r.PUT("/users/me", PutUserById)
	r.POST("/users", PostUser)
	r.POST("/users/:id/change-password", PostUserChangePassword)
	RegisterController(r.Group("/"), "/tokens", NewControllerV2[models.TokenV2]())
	for _, scope := range []struct {
		path string
		task bool
	}{{"tasks", true}, {"spiders", false}} {
		r.GET("/"+scope.path+"/:id/data-delete-policy", GetResultDeletePolicy(scope.task))
		r.DELETE("/"+scope.path+"/:id/data-items/:item_id", mutateResults(scope.task, "rows"))
		r.DELETE("/"+scope.path+"/:id/data-items", mutateResults(scope.task, "rows"))
		r.POST("/"+scope.path+"/:id/data-clear", mutateResults(scope.task, "clear"))
	}
	r.DELETE("/spiders/:id/result-table", mutateResults(false, "drop"))
	req := func(actor, method, path string, body interface{}, want int) map[string]interface{} {
		t.Helper()
		raw, _ := json.Marshal(body)
		w := httptest.NewRecorder()
		q := httptest.NewRequest(method, path, strings.NewReader(string(raw)))
		q.Header.Set("Content-Type", "application/json")
		q.Header.Set("Authorization", tokens[actor])
		r.ServeHTTP(w, q)
		if w.Code != want {
			t.Fatalf("%s %s actor=%s code=%d want=%d body=%s", method, path, actor, w.Code, want, w.Body.String())
		}
		var out map[string]interface{}
		if e = json.Unmarshal(w.Body.Bytes(), &out); e != nil {
			t.Fatal(e)
		}
		return out
	}
	count := func(col string, q bson.M) int64 {
		t.Helper()
		n, e := db.Collection(col).CountDocuments(ctx, q)
		if e != nil {
			t.Fatal(e)
		}
		return n
	}
	update := func(col string, id primitive.ObjectID, fields bson.M) {
		t.Helper()
		if _, e := db.Collection(col).UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": fields}); e != nil {
			t.Fatal(e)
		}
	}
	viper.Set("grpc.authKey", "fixture-worker-key")
	syncRouter := gin.New()
	syncRouter.Use(SyncAuthorizationMiddleware())
	syncRouter.GET("/sync/:id/download", GetSyncDownload)
	os.MkdirAll(filepath.Join(work, sa.Hex()), 0700)
	os.WriteFile(filepath.Join(work, sa.Hex(), "worker.py"), []byte("fixture"), 0600)
	for _, x := range []struct {
		key, path string
		status    int
	}{{"", "worker.py", 401}, {"wrong", "worker.py", 401}, {"fixture-worker-key", "worker.py", 200}, {"fixture-worker-key", "../../metadata/api-jwt.key", 400}} {
		w := httptest.NewRecorder()
		q := httptest.NewRequest("GET", "/sync/"+sa.Hex()+"/download?path="+x.path, nil)
		q.Header.Set("X-Crawlablite-Worker-Key", x.key)
		syncRouter.ServeHTTP(w, q)
		if w.Code != x.status {
			t.Fatalf("worker sync key/path guard: got %d want %d", w.Code, x.status)
		}
	}
	req("forged", "DELETE", "/spiders/"+sa.Hex(), nil, 401)
	base := "/spiders/" + sa.Hex()
	req("alpha", "GET", "/spiders/"+sb.Hex(), nil, 403)
	req("alpha", "GET", "/spiders/"+sb.Hex()+"/data-cursor?size=25", nil, 403)
	req("alpha", "GET", "/spiders/"+sb.Hex()+"/run-presets", nil, 403)
	req("alpha", "GET", "/tasks/"+tb.Hex()+"/logs", nil, 403)
	list := req("alpha", "GET", "/spiders?all=true", nil, 200)["data"].([]interface{})
	if len(list) != 1 {
		t.Fatal("member spider list leaked foreign resources")
	}
	req("alpha", "POST", "/export/json?target=users", nil, 403)
	req("alpha", "POST", "/export/json?target=delete_fixture_beta", nil, 403)

	foreign := "/spiders/" + sb.Hex()
	req("alpha", "POST", foreign+"/run", nil, 403)
	req("alpha", "POST", "/tasks/run", bson.M{"spider_id": sb}, 403)
	req("alpha", "POST", foreign+"/files/save", bson.M{"path": "main.py", "data": "must not write"}, 403)
	req("alpha", "DELETE", "/spiders", bson.M{"ids": []primitive.ObjectID{sa, sb}}, 403)
	if count("spiders", bson.M{}) != 2 {
		t.Fatal("mixed bulk deletion was not rejected before writes")
	}
	req("alpha", "PATCH", "/spiders", bson.M{"ids": []primitive.ObjectID{sa}, "update": bson.M{"created_by": beta}}, 400)
	req("alpha", "POST", "/spiders", bson.M{"name": "cannot steal table", "col_name": "delete_fixture_beta"}, 403)
	req("alpha", "POST", "/spiders", bson.M{"name": "cannot use metadata", "col_name": "users"}, 400)
	req("alpha", "PUT", "/users/me", bson.M{"_id": admin, "username": "alpha", "role": "admin", "created_by": admin, "email": "fixture"}, 200)
	var u models.UserV2
	db.Collection("users").FindOne(ctx, bson.M{"_id": alpha}).Decode(&u)
	if u.Role != "normal" || u.CreatedBy != admin {
		t.Fatal("self profile escalated privileges")
	}
	req("alpha", "POST", "/users", bson.M{"username": "rogue", "password": "fixture", "role": "admin"}, 403)
	req("alpha", "POST", "/users/"+admin.Hex()+"/change-password", bson.M{"password": "must not change"}, 403)
	tokenRows := req("alpha", "GET", "/tokens?all=true", nil, 200)["data"].([]interface{})
	if len(tokenRows) != 1 {
		t.Fatal("member can read foreign tokens")
	}
	req("alpha", "GET", "/tokens/"+secretToken.Hex(), nil, 403)
	update("tasks", ta, bson.M{"status": "running"})
	req("alpha", "DELETE", base, nil, 409)
	update("tasks", ta, bson.M{"status": "cancelled", "execution_claimed": true})
	req("admin", "DELETE", base, nil, 409)
	update("tasks", ta, bson.M{"status": "pending", "execution_claimed": false})
	req("alpha", "DELETE", base, nil, 409)
	update("tasks", ta, bson.M{"status": "finished", "execution_claimed": false})
	policy := req("alpha", "GET", base+"/delete-policy", nil, 200)["data"].(map[string]interface{})
	if policy["can_delete"] != true || policy["schedules"] != float64(1) {
		t.Fatal("future schedules must not block deletion")
	}
	// Simulate an existing shared physical table, with another owner's task.
	update("spiders", sb, bson.M{"col_name": "delete_fixture_shared"})
	update("tasks", tb, bson.M{"result_sink": bson.M{"col_name": "delete_fixture_shared"}})
	a1, a2, a3, b1, unknown := primitive.NewObjectID(), primitive.NewObjectID(), primitive.NewObjectID(), primitive.NewObjectID(), primitive.NewObjectID()
	for _, x := range []struct{ id, tid primitive.ObjectID }{{a1, ta}, {a2, ta}, {a3, ta}, {b1, tb}, {unknown, primitive.NewObjectID()}} {
		insert("delete_fixture_shared", bson.M{"_id": x.id, "_tid": x.tid, "text": "fixture"})
	}
	memberRows := req("alpha", "GET", base+"/data-cursor?size=25", nil, 200)["data"].([]interface{})
	if len(memberRows) != 3 {
		t.Fatal("shared table read leaked other member or orphan rows")
	}
	req("alpha", "GET", base+"/data-items/"+b1.Hex(), nil, 403)
	req("alpha", "GET", base+"/data-items/"+a1.Hex(), nil, 200)
	adminRows := req("admin", "GET", base+"/data-cursor?size=25", nil, 200)["data"].([]interface{})
	if len(adminRows) != 5 {
		t.Fatal("admin lost shared table visibility")
	}
	req("alpha", "DELETE", base+"/data-items", bson.M{"ids": []string{}}, 400)
	req("alpha", "DELETE", base+"/data-items", bson.M{"ids": []string{a1.Hex(), b1.Hex()}}, 409)
	if count("delete_fixture_shared", bson.M{}) != 5 {
		t.Fatal("foreign selection partially deleted own row")
	}
	req("alpha", "DELETE", base+"/data-items/"+a1.Hex(), nil, 200)
	var st models.TaskStatV2
	db.Collection("task_stats").FindOne(ctx, bson.M{"_id": ta}).Decode(&st)
	if st.ResultCount != 2 {
		t.Fatal("result count not repaired")
	}
	req("alpha", "DELETE", "/tasks/"+ta.Hex()+"/data-items/"+b1.Hex(), nil, 409)
	req("alpha", "POST", base+"/data-clear", bson.M{"confirm": "delete_fixture_shared"}, 403)
	req("admin", "POST", base+"/data-clear", bson.M{"confirm": "wrong name"}, 400)
	update("tasks", tb, bson.M{"status": "running"})
	req("admin", "POST", base+"/data-clear", bson.M{"confirm": "delete_fixture_shared"}, 409)
	update("tasks", tb, bson.M{"status": "finished"})
	req("admin", "POST", base+"/data-clear", bson.M{"confirm": "delete_fixture_shared"}, 200)
	if count("delete_fixture_shared", bson.M{}) != 0 {
		t.Fatal("table not cleared")
	}
	insert("delete_fixture_shared", bson.M{"_id": primitive.NewObjectID(), "_tid": ta, "text": "drop fixture"})
	req("admin", "DELETE", base+"/result-table", bson.M{"confirm": "delete_fixture_shared"}, 200)
	names, _ = db.ListCollectionNames(ctx, bson.M{"name": "delete_fixture_shared"})
	if len(names) != 0 {
		t.Fatal("Mongo collection was not dropped")
	}
	// Orphan rows alone also prevent member whole-table deletion (not just metadata references).
	update("spiders", sb, bson.M{"col_name": "delete_fixture_beta"})
	update("tasks", tb, bson.M{"result_sink": bson.M{"col_name": "delete_fixture_beta"}})
	insert("delete_fixture_shared", bson.M{"_id": primitive.NewObjectID(), "_tid": primitive.NewObjectID(), "text": "preserved orphan"})
	req("alpha", "DELETE", base+"/result-table", bson.M{"confirm": "delete_fixture_shared"}, 403)
	for _, id := range []primitive.ObjectID{sa, sb} {
		os.MkdirAll(filepath.Join(work, id.Hex()), 0755)
		os.WriteFile(filepath.Join(work, id.Hex(), "main.py"), []byte("fixture"), 0644)
	}
	for _, id := range []primitive.ObjectID{ta, tb} {
		os.MkdirAll(filepath.Join(logs, id.Hex()), 0755)
		os.WriteFile(filepath.Join(logs, id.Hex(), "log"), []byte("fixture"), 0644)
	}
	req("alpha", "POST", base+"/files/save", bson.M{"path": "../" + sb.Hex() + "/main.py", "data": "escape"}, 500)
	contents, _ := os.ReadFile(filepath.Join(work, sb.Hex(), "main.py"))
	if string(contents) != "fixture" {
		t.Fatal("file traversal modified foreign crawler")
	}
	insert("task_queue", bson.M{"_id": ta})
	req("alpha", "DELETE", base, nil, 200)
	if count("spiders", bson.M{"_id": sa}) != 0 || count("schedules", bson.M{"_id": plan}) != 0 || count("tasks", bson.M{"_id": ta}) != 0 || count("task_stats", bson.M{"_id": ta}) != 0 || count("task_queue", bson.M{"_id": ta}) != 0 {
		t.Fatal("dependent records remained")
	}
	if count("delete_fixture_shared", bson.M{}) != 1 {
		t.Fatal("crawler deletion deleted collected data")
	}
	if _, e = os.Stat(filepath.Join(work, sa.Hex())); !os.IsNotExist(e) {
		t.Fatal("crawler directory not removed")
	}
	if _, e = os.Stat(filepath.Join(logs, ta.Hex())); !os.IsNotExist(e) {
		t.Fatal("task logs not removed")
	}
	if _, e = os.Stat(filepath.Join(work, sb.Hex(), "main.py")); e != nil {
		t.Fatal("other crawler files changed")
	}
	// A stale dispatch must wait until deletion exits and then fail without enqueueing.
	lifecycle.Gate.Lock()
	finished := make(chan error, 1)
	go func() {
		svc := &scheduler.ServiceV2{}
		_, e := svc.Enqueue(&models.TaskV2{SpiderId: sa}, alpha)
		finished <- e
	}()
	select {
	case <-finished:
		t.Fatal("dispatch ignored lifecycle gate")
	case <-time.After(50 * time.Millisecond):
	}
	lifecycle.Gate.Unlock()
	select {
	case e := <-finished:
		if e == nil {
			t.Fatal("deleted crawler was enqueued")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("dispatch remained blocked")
	}
	req("alpha", "DELETE", "/tasks/"+tb.Hex(), nil, 403)
	req("admin", "DELETE", "/tasks/"+tb.Hex(), nil, 200)
	if count("spiders", bson.M{"_id": sb}) != 1 {
		t.Fatal("task deletion deleted its crawler")
	}
	// Combined crawler + current-table deletion is opt-in and prevalidates all conditions.
	makeFixture := func(table string) (primitive.ObjectID, primitive.ObjectID) {
		sid, tid := primitive.NewObjectID(), primitive.NewObjectID()
		insert("spiders", bson.M{"_id": sid, "name": "optional table deletion", "created_by": alpha, "col_name": table, "cmd": "python main.py"})
		insert("tasks", bson.M{"_id": tid, "spider_id": sid, "status": "finished", "result_sink": bson.M{"col_name": table}})
		insert("task_stats", bson.M{"_id": tid, "result_count": 1, "end_ts": time.Now()})
		insert("spider_stats", bson.M{"_id": sid, "results": 1, "tasks": 1})
		insert(table, bson.M{"_id": primitive.NewObjectID(), "_tid": tid, "value": "own fixture"})
		return sid, tid
	}
	sDrop, tDrop := makeFixture("optional_delete_mongo")
	dropBase := "/spiders/" + sDrop.Hex()
	options := bson.M{"delete_result_table": true, "confirm_table": "optional_delete_mongo", "result_data_source_id": primitive.NilObjectID.Hex()}
	req("beta", "DELETE", dropBase, options, 403)
	req("alpha", "DELETE", dropBase, bson.M{"delete_result_table": "true"}, 400)
	req("alpha", "DELETE", dropBase, bson.M{"delete_result_table": true, "confirm_table": "wrong", "result_data_source_id": primitive.NilObjectID.Hex()}, 400)
	req("alpha", "DELETE", dropBase, bson.M{"delete_result_table": true, "confirm_table": "optional_delete_mongo", "result_data_source_id": primitive.NewObjectID().Hex()}, 400)
	req("alpha", "DELETE", dropBase, bson.M{"delete_result_table": true, "confirm_table": "optional_delete_mongo"}, 400)
	req("alpha", "DELETE", "/spiders", bson.M{"ids": []primitive.ObjectID{sDrop}, "delete_result_table": true}, 400)
	if count("spiders", bson.M{"_id": sDrop}) != 1 || count("optional_delete_mongo", bson.M{}) != 1 {
		t.Fatal("failed confirmation deleted resources")
	}
	update("tasks", tDrop, bson.M{"status": "running"})
	req("alpha", "DELETE", dropBase, options, 409)
	update("tasks", tDrop, bson.M{"status": "finished"})
	insert("schedules", bson.M{"_id": primitive.NewObjectID(), "spider_id": sDrop, "cron": "0 0 1 1 *", "enabled": true})
	tablePolicy := req("alpha", "GET", dropBase+"/delete-policy", nil, 200)["data"].(map[string]interface{})["result_table"].(map[string]interface{})
	if tablePolicy["can_drop"] != true {
		t.Fatalf("owner cannot choose table deletion: %+v", tablePolicy)
	}
	out := req("alpha", "DELETE", dropBase, options, 200)["data"].(map[string]interface{})
	if out["result_table_deleted"] != true || out["results_retained"] != false || count("spiders", bson.M{"_id": sDrop}) != 0 || count("schedules", bson.M{"spider_id": sDrop}) != 0 {
		t.Fatal("combined deletion incomplete")
	}
	names, _ = db.ListCollectionNames(ctx, bson.M{"name": "optional_delete_mongo"})
	if len(names) != 0 {
		t.Fatal("combined deletion kept collection structure")
	}
	sKeep, _ := makeFixture("optional_keep_mongo")
	req("alpha", "DELETE", "/spiders/"+sKeep.Hex(), bson.M{"delete_result_table": false}, 200)
	if count("optional_keep_mongo", bson.M{}) != 1 {
		t.Fatal("unchecked option did not retain results")
	}
	// Unknown ownership and shared writers refuse before removing the spider or its plans.
	sShared, _ := makeFixture("optional_shared_mongo")
	sOther, tOther := makeFixture("optional_other_mongo")
	update("spiders", sOther, bson.M{"created_by": beta, "col_name": "optional_shared_mongo"})
	update("tasks", tOther, bson.M{"result_sink": bson.M{"col_name": "optional_shared_mongo"}})
	sharedBase := "/spiders/" + sShared.Hex()
	sharedOpts := bson.M{"delete_result_table": true, "confirm_table": "optional_shared_mongo", "result_data_source_id": primitive.NilObjectID.Hex()}
	req("alpha", "DELETE", sharedBase, sharedOpts, 403)
	if count("spiders", bson.M{"_id": sShared}) != 1 {
		t.Fatal("shared rejection removed crawler")
	}
	update("tasks", tOther, bson.M{"status": "running"})
	req("admin", "DELETE", sharedBase, sharedOpts, 409)
	update("tasks", tOther, bson.M{"status": "finished"})
	req("admin", "DELETE", sharedBase, sharedOpts, 200)
	if count("spiders", bson.M{"_id": sOther}) != 1 {
		t.Fatal("admin table choice removed other crawler")
	}
	sUnknown, _ := makeFixture("optional_unknown_mongo")
	insert("optional_unknown_mongo", bson.M{"_id": primitive.NewObjectID(), "value": "orphan fixture"})
	req("alpha", "DELETE", "/spiders/"+sUnknown.Hex(), bson.M{"delete_result_table": true, "confirm_table": "optional_unknown_mongo", "result_data_source_id": primitive.NilObjectID.Hex()}, 403)
	req("alpha", "DELETE", "/spiders/"+sUnknown.Hex(), nil, 200)
	if count("optional_unknown_mongo", bson.M{}) != 2 {
		t.Fatal("fallback crawler-only deletion lost results")
	}
	t.Log("Combined deletion default/opt-in, stale target, future plan, shared ownership and runtime checks passed")
	if os.Getenv("CRAWLABLITE_TEST_DELETE_MYSQL") == "1" {
		var credentials struct {
			Host     string
			Port     int
			User     string
			Password string
		}
		if e = json.NewDecoder(os.Stdin).Decode(&credentials); e != nil {
			t.Fatal("fixture credentials required on stdin")
		}
		if credentials.Host != "192.168.110.10" || credentials.Port != 3306 {
			t.Fatal("MySQL fixture target outside scope")
		}
		name := "results_delete_fixture_" + primitive.NewObjectID().Hex()
		ds := &models.ResultDataSourceV2{Name: "deletion fixture", Type: "mysql", ConnectType: "standard", Host: credentials.Host, Port: credentials.Port, Database: "crawlablite", Username: credentials.User, Password: credentials.Password, TLSMode: "disable", AutoCreateTable: true}
		ds.Id = primitive.NewObjectID()
		ds.CreatedBy = beta
		ds.EncryptedPassword, e = resultsink.EncryptPassword(ds.Password)
		if e != nil {
			t.Fatal(e)
		}
		insert("data_sources", ds)
		sink := &models.ResultSinkSnapshot{DataSourceId: ds.Id, ColName: name}
		defer resultsink.DropResultTable(context.Background(), sink)
		tc := primitive.NewObjectID()
		insert("tasks", bson.M{"_id": tc, "spider_id": sb, "status": "finished", "result_sink": sink})
		insert("task_stats", bson.M{"_id": tc, "result_count": 3})
		update("spiders", sb, bson.M{"col_name": name, "data_source_id": ds.Id})
		if e = resultsink.InsertSQL(ctx, ds, name, tc, []map[string]interface{}{{"sku": "a", "text": strings.Repeat("large", 1000)}, {"sku": "b"}, {"sku": "c"}}); e != nil {
			t.Fatal(e)
		}
		page, e := resultsink.QueryCursor(ctx, sink, tc, bson.M{}, "", 25)
		if e != nil || len(page.Data) != 3 {
			t.Fatal(e)
		}
		if len(req("beta", "GET", "/spiders/"+sb.Hex()+"/data-cursor?size=25", nil, 200)["data"].([]interface{})) != 3 {
			t.Fatal("SQL ownership read scope failed")
		}
		first := page.Data[0]["_id"].(string)
		req("alpha", "DELETE", foreign+"/data-items/"+first, nil, 403)
		req("beta", "DELETE", foreign+"/data-items/"+first, nil, 200)
		n, e := resultsink.CountSQL(ctx, ds, name, tc)
		if e != nil || n != 2 {
			t.Fatalf("SQL delete count=%d err=%v", n, e)
		}
		req("beta", "POST", "/tasks/"+tc.Hex()+"/data-clear", bson.M{"confirm": tc.Hex()}, 200)
		// Optimized SDK tables with generated fields/unique indexes are accepted unchanged.
		if _, e = resultsink.InsertMySQL(ctx, sink, tc, []map[string]interface{}{{"sku": "a"}}, resultsink.MySQLOptions{}); e == nil {
			t.Fatal("optimized insert must reject the legacy table policy")
		}
		req("beta", "DELETE", foreign+"/result-table", bson.M{"confirm": name}, 200)
		if _, e = resultsink.InsertMySQL(ctx, sink, tc, []map[string]interface{}{{"sku": "a", "price": 2}, {"sku": "b", "price": 3}}, resultsink.MySQLOptions{UniqueBy: []string{"sku"}, IndexFields: []string{"price"}, FieldTypes: map[string]string{"price": "number"}}); e != nil {
			t.Fatal(e)
		}
		policy := req("beta", "GET", foreign+"/data-delete-policy", nil, 200)["data"].(map[string]interface{})
		if policy["can_drop"] != true {
			t.Fatal("owner cannot maintain own MySQL table")
		}
		req("beta", "POST", foreign+"/data-clear", bson.M{"confirm": name}, 200)
		req("beta", "DELETE", foreign+"/result-table", bson.M{"confirm": name}, 200)
		// Reuse only this test's own SQL table; combined deletion must drop it and retain unrelated metadata.
		if _, e = resultsink.InsertMySQL(ctx, sink, tc, []map[string]interface{}{{"sku": "combo", "price": 7}}, resultsink.MySQLOptions{UniqueBy: []string{"sku"}, IndexFields: []string{"price"}, FieldTypes: map[string]string{"price": "number"}}); e != nil {
			t.Fatal(e)
		}
		req("beta", "DELETE", foreign, bson.M{"delete_result_table": true, "confirm_table": "wrong", "result_data_source_id": ds.Id.Hex()}, 400)
		if count("spiders", bson.M{"_id": sb}) != 1 {
			t.Fatal("bad SQL confirmation removed crawler")
		}
		req("beta", "DELETE", foreign, bson.M{"delete_result_table": true, "confirm_table": name, "result_data_source_id": ds.Id.Hex()}, 200)
		page, e = resultsink.QueryCursor(ctx, sink, tc, bson.M{}, "", 25)
		if e != nil || len(page.Data) != 0 {
			t.Fatal("SQL table remained after combined crawler deletion")
		}
		fmt.Println("Real MySQL legacy/optimized single-delete, task clear, table clear, DROP and ownership passed; only own fixture table touched")
	}
	t.Log("Isolated ownership, runtime guard, schedules/files/logs, result preservation, shared-table and stats checks passed")
}
