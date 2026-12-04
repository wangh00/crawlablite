package controllers

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"crawlablite.local/core/entity"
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

func TestSpiderSharingCapabilities(t *testing.T) {
	owner, member, outsider := primitive.NewObjectID(), primitive.NewObjectID(), primitive.NewObjectID()
	s := &models.SpiderV2{BaseModelV2: models.BaseModelV2[models.SpiderV2]{CreatedBy: owner}, CollaboratorIDs: []primitive.ObjectID{member}}
	actor := func(id primitive.ObjectID, role string) *models.UserV2 {
		return &models.UserV2{BaseModelV2: models.BaseModelV2[models.UserV2]{Id: id}, Role: role}
	}
	for _, x := range []struct {
		u    *models.UserV2
		s    *models.SpiderV2
		want bool
	}{
		{nil, s, false}, {actor(primitive.NilObjectID, "admin"), s, false}, {actor(owner, "normal"), s, true},
		{actor(member, "normal"), s, true}, {actor(outsider, "normal"), s, false}, {actor(outsider, "admin"), s, true}, {actor(owner, "normal"), nil, false},
	} {
		if got := canManageSpider(x.u, x.s); got != x.want {
			t.Fatalf("capability=%v want=%v", got, x.want)
		}
	}
	if owns(actor(member, "normal"), s.CreatedBy) {
		t.Fatal("co-manager became creator")
	}
	if len(spiderAccessQuery(actor(outsider, "admin"))) != 0 || len(spiderAccessQuery(actor(member, "normal"))["$or"].(bson.A)) != 2 {
		t.Fatal("wrong scope query")
	}
	if _, ok := spiderAccessQuery(nil)["_id"]; !ok {
		t.Fatal("anonymous scope must be empty")
	}
}

func TestSpiderSharingNormalizationAndRevision(t *testing.T) {
	owner := primitive.NewObjectID()
	a, b := primitive.NewObjectID(), primitive.NewObjectID()
	ids, e := normalizeCollaboratorIDs([]primitive.ObjectID{b, a}, owner)
	if e != nil || len(ids) != 2 || ids[0].Hex() > ids[1].Hex() {
		t.Fatal("stable normalized members", e)
	}
	for _, bad := range [][]primitive.ObjectID{{primitive.NilObjectID}, {owner}, {a, a}, make([]primitive.ObjectID, 101)} {
		if _, e = normalizeCollaboratorIDs(bad, owner); e == nil {
			t.Fatal("invalid list accepted")
		}
	}
	ids, e = normalizeCollaboratorIDs(nil, owner)
	if e != nil || ids == nil || len(ids) != 0 {
		t.Fatal("revocation must persist an empty array")
	}
	if len(collaborationRevisionQuery(a, 0)["$or"].(bson.A)) != 2 || collaborationRevisionQuery(a, 2)["sharing_revision"] != int64(2) {
		t.Fatal("legacy/CAS revision query")
	}
	for _, key := range []string{"collaborator_ids", "COLLABORATOR_IDS", "sharing_revision", "Sharing_Revision", "collaborator_ids.0", "$set", "created_by"} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		raw, _ := json.Marshal(bson.M{key: []primitive.ObjectID{a}})
		c.Set("mutation_body", map[string]json.RawMessage{"update": raw})
		if protectPatch(c, "spiders") == nil {
			t.Fatalf("protected PATCH field accepted: %s", key)
		}
	}
}

// Opt-in fixture: real Mongo and persisted users/JWT, never production mounts.
// The dispatch endpoint below only proves the real authorization branch, not runner execution.
func TestSpiderSharingIntegration(t *testing.T) {
	const uri = "mongodb://127.0.0.1:37020"
	if os.Getenv("CRAWLABLITE_TEST_SHARING_MONGO") != uri {
		t.Skip("isolated sharing fixture disabled")
	}
	viper.Set("mongo.uri", uri)
	viper.Set("mongo.db", "crawlablite_sharing_fixture")
	viper.Set("auth.disabled", false)
	work := t.TempDir()
	viper.Set("workspace", work)
	viper.Set("log.path", t.TempDir())
	viper.Set("node.metadata", t.TempDir())
	viper.Set("metadata", t.TempDir())
	t.Setenv("CRAWLABLITE_AUTH_JWT_KEY_FILE", filepath.Join(t.TempDir(), "api-jwt.key"))
	t.Setenv("CRAWLABLITE_RESULT_SECRET_KEY_FILE", filepath.Join(t.TempDir(), "result-sink.key"))
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	client, e := mongo.GetMongoClient()
	if e != nil {
		t.Fatal(e)
	}
	db := client.Database("crawlablite_sharing_fixture")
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
	update := func(col string, id primitive.ObjectID, fields bson.M) {
		t.Helper()
		if _, e := db.Collection(col).UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": fields}); e != nil {
			t.Fatal(e)
		}
	}
	count := func(col string, q bson.M) int64 {
		t.Helper()
		n, e := db.Collection(col).CountDocuments(ctx, q)
		if e != nil {
			t.Fatal(e)
		}
		return n
	}
	actors := map[string]primitive.ObjectID{"admin": primitive.NewObjectID(), "owner": primitive.NewObjectID(), "member": primitive.NewObjectID(), "other": primitive.NewObjectID()}
	for name, id := range actors {
		role := "normal"
		if name == "admin" {
			role = "admin"
		}
		insert("users", bson.M{"_id": id, "username": name, "role": role, "password": "must-not-leak", "email": "private@example.invalid", "settings": bson.M{"private": "must-not-leak"}})
	}
	sa, sb, ta, tb, plan := primitive.NewObjectID(), primitive.NewObjectID(), primitive.NewObjectID(), primitive.NewObjectID(), primitive.NewObjectID()
	for _, x := range []struct {
		id, owner primitive.ObjectID
		table     string
	}{{sa, actors["owner"], "sharing_fixture_a"}, {sb, actors["other"], "sharing_fixture_b"}} {
		insert("spiders", bson.M{"_id": x.id, "name": x.table, "created_by": x.owner, "col_name": x.table, "cmd": "python main.py", "priority": 5})
		insert("spider_stats", bson.M{"_id": x.id, "tasks": 1, "results": 1})
		if e := os.MkdirAll(filepath.Join(work, x.id.Hex()), 0700); e != nil {
			t.Fatal(e)
		}
	}
	for _, x := range []struct {
		id, sid, owner primitive.ObjectID
		table          string
	}{{ta, sa, actors["owner"], "sharing_fixture_a"}, {tb, sb, actors["other"], "sharing_fixture_b"}} {
		insert("tasks", bson.M{"_id": x.id, "spider_id": x.sid, "created_by": x.owner, "status": "finished", "priority": 5, "result_sink": bson.M{"col_name": x.table}})
		insert("task_stats", bson.M{"_id": x.id, "result_count": 1, "end_ts": time.Now().Add(-time.Minute)})
		insert(x.table, bson.M{"_id": primitive.NewObjectID(), "_tid": x.id, "text": "fixture"})
	}
	insert("schedules", bson.M{"_id": plan, "spider_id": sa, "created_by": actors["owner"], "enabled": false})
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middlewares.AuthorizationMiddlewareV2(), PlatformMutationGuard())
	r.GET("/spiders", GetSpiderList)
	r.POST("/spiders", PostSpider)
	r.PUT("/spiders/:id", PutSpiderById)
	r.PATCH("/spiders", PatchSpidersWithSinkGuard)
	r.GET("/spiders/:id", GetSpiderById)
	r.GET("/spiders/:id/collaborators", GetSpiderCollaborators)
	r.PUT("/spiders/:id/collaborators", PutSpiderCollaborators)
	r.GET("/tasks", GetTaskList)
	r.GET("/tasks/:id", GetTaskById)
	r.PUT("/tasks/:id", PutTaskEditable)
	r.DELETE("/tasks/:id", DeleteTaskById)
	r.GET("/schedules", NewControllerV2[models.ScheduleV2]().GetList)
	r.GET("/filters/:col/:value/:label", GetFilterColFieldOptions)
	r.POST("/spiders/:id/files/save", PostSpiderSaveFile)
	r.GET("/spiders/:id/files/clear-policy", GetSpiderFilesClearPolicy)
	r.POST("/spiders/:id/files/clear", PostSpiderFilesClear)
	admitted, release := make(chan struct{}), make(chan struct{})
	r.POST("/spiders/:id/files/barrier", func(c *gin.Context) {
		close(admitted)
		<-release
		HandleSuccess(c)
	})
	dispatches := 0
	r.POST("/spiders/:id/run", func(c *gin.Context) { dispatches++; HandleSuccess(c) })
	r.POST("/export/check", func(c *gin.Context) {
		f, e := constrainMemberExport(c, c.Query("target"), &entity.Filter{})
		if e != nil {
			accessError(c, e)
			return
		}
		HandleSuccessWithData(c, f)
	})
	r.GET("/spiders/:id/data-cursor", GetSpiderDataCursor)
	r.GET("/spiders/:id/delete-policy", GetSpiderDeletePolicy)
	r.GET("/spiders/:id/data-delete-policy", GetResultDeletePolicy(false))
	r.POST("/spiders/:id/data-clear", mutateResults(false, "clear"))
	r.DELETE("/spiders/:id/result-table", mutateResults(false, "drop"))
	r.DELETE("/spiders/:id", DeleteSpiderById)
	r.DELETE("/spiders", DeleteSpiderList)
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
	req := func(actor, method, path string, body interface{}, want int) map[string]interface{} {
		t.Helper()
		raw, _ := json.Marshal(body)
		w := httptest.NewRecorder()
		q := httptest.NewRequest(method, path, strings.NewReader(string(raw)))
		q.Header.Set("Content-Type", "application/json")
		q.Header.Set("Authorization", tokens[actor])
		r.ServeHTTP(w, q)
		if w.Code != want {
			t.Fatalf("%s %s actor=%s status=%d want=%d body=%s", method, path, actor, w.Code, want, w.Body.String())
		}
		if strings.Contains(path, "collaborators") && strings.Contains(w.Body.String(), "must-not-leak") {
			t.Fatal("private account fields leaked")
		}
		var out map[string]interface{}
		if e := json.Unmarshal(w.Body.Bytes(), &out); e != nil {
			t.Fatal(e)
		}
		return out
	}
	base := "/spiders/" + sa.Hex()
	sharing := base + "/collaborators"
	data := func(out map[string]interface{}) map[string]interface{} { return out["data"].(map[string]interface{}) }
	listLen := func(actor, path string, n int) {
		t.Helper()
		out := req(actor, "GET", path, nil, 200)
		if int(out["total"].(float64)) != n {
			t.Fatalf("%s count=%v want=%d", path, out["total"], n)
		}
	}
	grant := func(actor string, ids []primitive.ObjectID, rev int64, want int) map[string]interface{} {
		return req(actor, "PUT", sharing, bson.M{"collaborator_ids": ids, "revision": rev}, want)
	}
	req("", "GET", sharing, nil, 401)
	publicRoster := data(req("member", "GET", sharing, nil, 200))
	if publicRoster["can_edit"] != false || len(publicRoster["candidates"].([]interface{})) != 0 {
		t.Fatal("catalog reader obtained sharing edit rights or candidate users")
	}
	req("other", "POST", base+"/run", nil, 403)
	listLen("member", "/spiders?all=true&management=managed", 0)
	listLen("owner", "/spiders?all=true&management=managed", 1)
	listLen("member", "/spiders?all=true", 2)
	listLen("owner", "/spiders?all=true", 2)
	listLen("member", "/spiders?management=unmanaged", 2)
	listLen("owner", "/spiders?management=unmanaged", 1)
	listLen("admin", "/spiders?management=unmanaged", 0)
	req("member", "GET", "/spiders?management=invalid", nil, 400)
	// Metadata visibility must not grant settings/files/tasks/result access.
	req("member", "GET", base, nil, 403)
	req("member", "GET", "/tasks/"+ta.Hex(), nil, 403)
	update("spiders", sa, bson.M{"param": "catalog-private-parameter"})
	update("tasks", ta, bson.M{"param": "catalog-private-task-parameter"})
	update("spider_stats", sa, bson.M{"last_task_id": ta})
	for _, path := range []string{"/spiders?all=true", "/spiders?page=1&size=1", "/spiders?stats=true"} {
		out := req("member", "GET", path, nil, 200)
		raw, _ := json.Marshal(out)
		if strings.Contains(string(raw), "catalog-private") || strings.Contains(string(raw), "\"col_name\"") {
			t.Fatalf("private settings in public catalog %s: %s", path, raw)
		}
		for _, value := range out["data"].([]interface{}) {
			if value.(map[string]interface{})["cmd"] != "python main.py" {
				t.Fatal("public catalog must include the startup command")
			}
			if value.(map[string]interface{})["can_manage"] != false {
				t.Fatal("unmanaged row lacks explicit access flag")
			}
		}
	}
	initial := data(req("owner", "GET", sharing, nil, 200))
	if initial["revision"] != float64(0) || initial["can_edit"] != true || len(initial["candidates"].([]interface{})) != 2 {
		t.Fatal("legacy owner state", initial)
	}
	for _, body := range []bson.M{{"collaborator_ids": nil, "revision": 0}, {"collaborator_ids": []primitive.ObjectID{}}, {"collaborator_ids": []primitive.ObjectID{}, "revision": -1}, {"collaborator_ids": []primitive.ObjectID{}, "revision": 1000000000}} {
		req("owner", "PUT", sharing, body, 400)
	}
	for _, ids := range [][]primitive.ObjectID{{actors["owner"]}, {primitive.NilObjectID}, {actors["admin"]}, {primitive.NewObjectID()}, {actors["member"], actors["member"]}} {
		grant("owner", ids, 0, 400)
	}
	saved := data(grant("owner", []primitive.ObjectID{actors["member"]}, 0, 200))
	if saved["revision"] != float64(1) {
		t.Fatal("revision did not advance")
	}
	grant("owner", []primitive.ObjectID{}, 0, 409)
	readonly := data(req("member", "GET", sharing, nil, 200))
	if readonly["can_edit"] != false || len(readonly["candidates"].([]interface{})) != 0 {
		t.Fatal("co-manager can enumerate candidates")
	}
	grant("member", []primitive.ObjectID{actors["other"]}, 1, 403)
	listLen("member", "/spiders?all=true&management=managed", 1)
	listLen("member", "/spiders?all=true", 2)
	listLen("member", "/spiders?management=unmanaged", 1)
	listLen("member", "/tasks?all=true", 1)
	listLen("member", "/schedules?all=true", 1)
	filter := req("member", "GET", "/filters/spiders/_id/name", nil, 200)["data"].([]interface{})
	if len(filter) != 1 {
		t.Fatal("filter leaked foreign crawler")
	}
	if data(req("member", "GET", "/tasks/"+ta.Hex(), nil, 200))["can_manage"] != true {
		t.Fatal("task capability missing")
	}
	req("member", "GET", "/tasks/"+tb.Hex(), nil, 403)
	req("member", "POST", base+"/run", nil, 200)
	if dispatches != 1 {
		t.Fatal("dispatch guard")
	}
	req("member", "POST", base+"/files/save", bson.M{"path": "main.py", "data": "print('sharing-fixture')"}, 200)
	if b, e := os.ReadFile(filepath.Join(work, sa.Hex(), "main.py")); e != nil || string(b) != "print('sharing-fixture')" {
		t.Fatal("co-manager file update failed", e)
	}
	req("member", "PUT", base, bson.M{"name": "shared edit", "cmd": "python main.py", "priority": 5, "col_name": "sharing_fixture_a", "created_by": actors["member"], "collaborator_ids": []primitive.ObjectID{actors["other"]}, "sharing_revision": 999}, 200)
	var persisted models.SpiderV2
	db.Collection("spiders").FindOne(ctx, bson.M{"_id": sa}).Decode(&persisted)
	if persisted.CreatedBy != actors["owner"] || persisted.SharingRevision != 1 || !reflect.DeepEqual(persisted.CollaboratorIDs, []primitive.ObjectID{actors["member"]}) {
		t.Fatal("generic PUT overwrote identity/ACL")
	}
	for _, key := range []string{"collaborator_ids", "COLLABORATOR_IDS", "sharing_revision", "created_by"} {
		req("member", "PATCH", "/spiders", bson.M{"ids": []primitive.ObjectID{sa}, "update": bson.M{key: []primitive.ObjectID{actors["other"]}}}, 400)
	}
	req("owner", "POST", "/spiders", bson.M{"name": "injected", "col_name": "sharing_fixture_new", "COLLABORATOR_IDS": []primitive.ObjectID{actors["other"]}}, 400)
	req("member", "PUT", "/tasks/"+ta.Hex(), bson.M{"priority": 7, "cmd": "python main.py"}, 200)
	exportFilter := data(req("member", "POST", "/export/check?target=spiders", nil, 200))
	if len(exportFilter["conditions"].([]interface{})) != 1 {
		t.Fatal("export scope missing")
	}
	req("member", "POST", "/export/check?target=sharing_fixture_b", nil, 403)
	rows := req("member", "GET", base+"/data-cursor?size=25", nil, 200)["data"].([]interface{})
	if len(rows) != 1 {
		t.Fatal("result read")
	}
	if data(req("member", "GET", base+"/data-delete-policy", nil, 200))["can_drop"] != true {
		t.Fatal("co-manager whole table capability")
	}
	update("tasks", ta, bson.M{"status": "running"})
	req("member", "POST", base+"/data-clear", bson.M{"confirm": "sharing_fixture_a"}, 409)
	req("member", "DELETE", base, bson.M{}, 409)
	update("tasks", ta, bson.M{"status": "finished"})
	req("member", "POST", base+"/data-clear", bson.M{"confirm": "wrong"}, 400)
	// Another crawler/historical task sharing the table remains outside this grant.
	update("spiders", sb, bson.M{"col_name": "sharing_fixture_a"})
	update("tasks", tb, bson.M{"result_sink": bson.M{"col_name": "sharing_fixture_a"}})
	req("member", "POST", base+"/data-clear", bson.M{"confirm": "sharing_fixture_a"}, 403)
	req("member", "DELETE", "/spiders", bson.M{"ids": []primitive.ObjectID{sa, sb}}, 403)
	if count("spiders", bson.M{}) != 2 {
		t.Fatal("mixed bulk deletion partially changed state")
	}
	update("spiders", sb, bson.M{"col_name": "sharing_fixture_b"})
	update("tasks", tb, bson.M{"result_sink": bson.M{"col_name": "sharing_fixture_b"}})
	unknown := primitive.NewObjectID()
	insert("sharing_fixture_a", bson.M{"_id": unknown, "_tid": primitive.NewObjectID(), "text": "orphan"})
	req("member", "POST", base+"/data-clear", bson.M{"confirm": "sharing_fixture_a"}, 403)
	db.Collection("sharing_fixture_a").DeleteOne(ctx, bson.M{"_id": unknown})
	// Revocation must wait for an already-authorized mutation, but no subsequent
	// mutation may enter under the old ACL after the update response is received.
	asyncRequest := func(actor, method, path string, body interface{}) <-chan int {
		done := make(chan int, 1)
		go func() {
			raw, _ := json.Marshal(body)
			w := httptest.NewRecorder()
			q := httptest.NewRequest(method, path, strings.NewReader(string(raw)))
			q.Header.Set("Content-Type", "application/json")
			q.Header.Set("Authorization", tokens[actor])
			r.ServeHTTP(w, q)
			done <- w.Code
		}()
		return done
	}
	mutationDone := asyncRequest("member", "POST", base+"/files/barrier", nil)
	select {
	case <-admitted:
	case <-time.After(3 * time.Second):
		t.Fatal("authorized mutation never entered")
	}
	revokeDone := asyncRequest("admin", "PUT", sharing, bson.M{"collaborator_ids": []primitive.ObjectID{}, "revision": 1})
	select {
	case code := <-revokeDone:
		close(release)
		t.Fatalf("revocation did not wait for admitted mutation: %d", code)
	case <-time.After(100 * time.Millisecond):
	}
	close(release)
	for _, done := range []<-chan int{mutationDone, revokeDone} {
		select {
		case code := <-done:
			if code != 200 {
				t.Fatalf("concurrent mutation/revocation failed: %d", code)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("authorization gate deadlocked")
		}
	}
	req("member", "GET", base, nil, 403)
	req("member", "GET", "/tasks/"+ta.Hex(), nil, 403)
	req("member", "POST", base+"/run", nil, 403)
	req("member", "POST", base+"/files/save", bson.M{"path": "main.py", "data": "not written"}, 403)
	req("member", "DELETE", base, nil, 403)
	req("member", "POST", "/export/check?target=sharing_fixture_a", nil, 403)
	listLen("member", "/spiders?all=true&management=managed", 0)
	listLen("member", "/spiders?all=true", 2)
	if dispatches != 1 {
		t.Fatal("revoked member passed dispatch guard")
	}
	grant("owner", []primitive.ObjectID{actors["member"]}, 2, 200)
	req("member", "POST", base+"/data-clear", bson.M{"confirm": "sharing_fixture_a"}, 200)
	if count("sharing_fixture_a", bson.M{}) != 0 {
		t.Fatal("co-manager clear failed")
	}
	insert("sharing_fixture_a", bson.M{"_id": primitive.NewObjectID(), "_tid": ta, "text": "drop fixture"})
	req("member", "DELETE", base, bson.M{"delete_result_table": true, "confirm_table": "sharing_fixture_a", "result_data_source_id": primitive.NilObjectID}, 200)
	if count("spiders", bson.M{"_id": sa}) != 0 || count("tasks", bson.M{"spider_id": sa}) != 0 || count("schedules", bson.M{"spider_id": sa}) != 0 || count("spiders", bson.M{"_id": sb}) != 1 {
		t.Fatal("cascade scope")
	}
	names, _ = db.ListCollectionNames(ctx, bson.M{"name": "sharing_fixture_a"})
	if len(names) != 0 {
		t.Fatal("co-manager DROP left collection")
	}
	// Two creators' sessions saving the same legacy revision cannot overwrite
	// one another: exactly one commit is admitted, including from a fresh baseline.
	sc := primitive.NewObjectID()
	insert("spiders", bson.M{"_id": sc, "created_by": actors["owner"], "name": "CAS fixture"})
	casPath := "/spiders/" + sc.Hex() + "/collaborators"
	a := asyncRequest("owner", "PUT", casPath, bson.M{"collaborator_ids": []primitive.ObjectID{actors["member"]}, "revision": 0})
	b := asyncRequest("owner", "PUT", casPath, bson.M{"collaborator_ids": []primitive.ObjectID{actors["other"]}, "revision": 0})
	codes := []int{<-a, <-b}
	if !((codes[0] == 200 && codes[1] == 409) || (codes[0] == 409 && codes[1] == 200)) {
		t.Fatalf("concurrent CAS results: %v", codes)
	}
	var cas models.SpiderV2
	if e := db.Collection("spiders").FindOne(ctx, bson.M{"_id": sc}).Decode(&cas); e != nil || cas.SharingRevision != 1 || len(cas.CollaboratorIDs) != 1 {
		t.Fatal("CAS changed ACL more than once", e)
	}
	// A separate owned project exercises real JWT + middleware + lifecycle gates
	// and filesystem changes, never a user workspace or production database.
	clearID, clearTask := primitive.NewObjectID(), primitive.NewObjectID()
	insert("spiders", bson.M{"_id": clearID, "name": "清空演示", "created_by": actors["owner"], "collaborator_ids": []primitive.ObjectID{actors["member"]}, "storage_scan": bson.M{"stale": false}, "storage_annotation": "self_managed"})
	insert("tasks", bson.M{"_id": clearTask, "spider_id": clearID, "status": "running"})
	clearRoot := filepath.Join(work, clearID.Hex())
	if e := os.MkdirAll(filepath.Join(clearRoot, ".git"), 0700); e != nil {
		t.Fatal(e)
	}
	marker := filepath.Join(clearRoot, ".git", "config")
	os.WriteFile(marker, []byte("fixture"), 0600)
	clearPath := "/spiders/" + clearID.Hex() + "/files/clear"
	req("", "POST", clearPath, bson.M{"confirm_name": "清空演示"}, 401)
	req("other", "POST", clearPath, bson.M{"confirm_name": "清空演示"}, 403)
	req("owner", "POST", clearPath, bson.M{"confirm_name": "wrong"}, 409)
	if data(req("member", "GET", clearPath+"-policy", nil, 200))["can_clear"] != false {
		t.Fatal("running project allowed")
	}
	req("member", "POST", clearPath, bson.M{"confirm_name": "清空演示"}, 409)
	for _, fields := range []bson.M{{"status": "pending"}, {"status": "cancelled", "execution_claimed": true}} {
		update("tasks", clearTask, fields)
		req("owner", "POST", clearPath, bson.M{"confirm_name": "清空演示"}, 409)
	}
	if _, e := os.Stat(marker); e != nil {
		t.Fatal("denied clear removed files", e)
	}
	update("tasks", clearTask, bson.M{"status": "finished", "execution_claimed": false})
	npmJob := primitive.NewObjectID()
	insert("node_dependency_jobs", bson.M{"_id": npmJob, "spider_id": clearID, "status": "running"})
	req("owner", "POST", clearPath, bson.M{"confirm_name": "清空演示"}, 409)
	update("node_dependency_jobs", npmJob, bson.M{"status": "failed"})
	update("spiders", clearID, bson.M{"git_id": primitive.NewObjectID()})
	req("admin", "POST", clearPath, bson.M{"confirm_name": "清空演示"}, 409)
	update("spiders", clearID, bson.M{"git_id": primitive.NilObjectID})
	if data(req("owner", "GET", clearPath+"-policy", nil, 200))["can_clear"] != true {
		t.Fatal("idle clear rejected")
	}
	req("member", "POST", clearPath, bson.M{"confirm_name": "清空演示"}, 200)
	entries, e := os.ReadDir(clearRoot)
	if e != nil || len(entries) != 0 {
		t.Fatal("directory not empty", e)
	}
	if count("spiders", bson.M{"_id": clearID}) != 1 || count("tasks", bson.M{"_id": clearTask}) != 1 || count("sharing_fixture_b", bson.M{}) != 1 {
		t.Fatal("clear removed metadata, tasks or foreign results")
	}
	var cleared models.SpiderV2
	if e := db.Collection("spiders").FindOne(ctx, bson.M{"_id": clearID}).Decode(&cleared); e != nil || cleared.StorageRevision != 1 || !cleared.StorageAnnotationStale || cleared.StorageScan == nil || !cleared.StorageScan.Stale {
		t.Fatal("advisory metadata not invalidated", e)
	}
	req("owner", "POST", clearPath, bson.M{"confirm_name": "清空演示"}, 200)
	t.Log("real JWT grant/read/edit/file/task/filter/export scoping, CAS, revocation, running/shared/orphan protections, whole-project clear guards and co-manager cascade DROP passed")
}
