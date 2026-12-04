package controllers

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/taskprogress"
	"crawlablite.local/core/user"
	db "crawlablite.local/db/mongo"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Opt-in, exact loopback URI and dedicated empty DB: never run against platform data.
func TestTaskProgressIntegration(t *testing.T) {
	const uri = "mongodb://127.0.0.1:37028"
	if os.Getenv("CRAWLABLITE_TEST_PROGRESS_MONGO") != uri {
		t.Skip("isolated progress fixture disabled")
	}
	const databaseName = "crawlablite_progress_fixture_28"
	viper.Set("mongo.uri", uri)
	viper.Set("mongo.db", databaseName)
	viper.Set("auth.disabled", false)
	viper.Set("workspace", t.TempDir())
	viper.Set("grpc.authKey", "fixture-progress-worker-28")
	t.Setenv("CRAWLABLITE_AUTH_JWT_KEY_FILE", filepath.Join(t.TempDir(), "jwt.key"))
	mongoClient, e := db.GetMongoClient()
	if e != nil {
		t.Fatal(e)
	}
	database := mongoClient.Database(databaseName)
	ctx := context.Background()
	if names, e := database.ListCollectionNames(ctx, bson.M{}); e != nil || len(names) != 0 {
		t.Fatal("fixture database is not empty", e)
	}
	defer database.Drop(ctx)
	insert := func(collection string, value any) {
		t.Helper()
		if _, e := database.Collection(collection).InsertOne(ctx, value); e != nil {
			t.Fatal(e)
		}
	}
	ids := map[string]primitive.ObjectID{"admin": primitive.NewObjectID(), "member": primitive.NewObjectID(), "other": primitive.NewObjectID()}
	credentials := map[string]string{}
	for name, id := range ids {
		role := "normal"
		if name == "admin" {
			role = "admin"
		}
		insert("users", bson.M{"_id": id, "username": name, "password": "fixture-password", "role": role})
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
	sid, otherSID, nid, otherNID := primitive.NewObjectID(), primitive.NewObjectID(), primitive.NewObjectID(), primitive.NewObjectID()
	insert("spiders", bson.M{"_id": sid, "name": "fixture", "created_by": ids["member"]})
	insert("spiders", bson.M{"_id": otherSID, "name": "other", "created_by": ids["other"]})
	insert("nodes", bson.M{"_id": nid, "key": "fixture-progress-node", "active": true, "enabled": true, "status": "on"})
	insert("nodes", bson.M{"_id": otherNID, "key": "fixture-wrong-node", "active": true, "enabled": true, "status": "on"})
	tid, otherTID, legacyTID, sdkTID := primitive.NewObjectID(), primitive.NewObjectID(), primitive.NewObjectID(), primitive.NewObjectID()
	for _, id := range []primitive.ObjectID{tid, sdkTID} {
		insert("tasks", bson.M{"_id": id, "spider_id": sid, "node_id": nid, "status": "running", "execution_claimed": true, "cmd": "fixture-no-business-code"})
	}
	insert("tasks", bson.M{"_id": otherTID, "spider_id": otherSID, "status": "running", "node_id": nid, "execution_claimed": true})
	insert("tasks", bson.M{"_id": legacyTID, "spider_id": sid, "status": "finished", "task_progress": bson.M{"percentage": 98, "current": 100}})
	apiID := primitive.NewObjectID()
	rawAPI, e := user.GenerateAccessCredential(apiID)
	if e != nil {
		t.Fatal(e)
	}
	expires := time.Now().Add(time.Hour)
	insert("tokens", bson.M{"_id": apiID, "created_by": ids["admin"], "kind": "api", "scope": "read", "spider_ids": []primitive.ObjectID{sid},
		"token_hash": user.CredentialDigest(rawAPI), "password_digest": user.CredentialDigest("fixture-password"), "expires_at": expires})
	credentials["restricted"] = rawAPI
	token := strings.Repeat("a", 64)
	credentials["execution"] = "Bearer " + token
	digest := sha256.Sum256([]byte(token))
	bootstrap := func(id primitive.ObjectID, attempt string) bson.M {
		return bson.M{"task_id": id.Hex(), "node_key": "fixture-progress-node", "attempt": attempt, "token_hash": hex.EncodeToString(digest[:])}
	}
	gin.SetMode(gin.TestMode)
	router := gin.New()
	if e = InitRoutes(router); e != nil {
		t.Fatal(e)
	}
	perform := func(actor, method, path string, body any) *httptest.ResponseRecorder {
		var raw []byte
		if value, ok := body.(string); ok {
			raw = []byte(value)
		} else {
			raw, _ = json.Marshal(body)
		}
		r := httptest.NewRequest(method, path, bytes.NewReader(raw))
		r.Header.Set("Content-Type", "application/json")
		if credentials[actor] != "" {
			r.Header.Set("Authorization", credentials[actor])
		}
		if actor == "worker" {
			r.Header.Set("X-Crawlablite-Worker-Key", "fixture-progress-worker-28")
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		return w
	}
	requestFor := func(t *testing.T) func(string, string, string, any, int) map[string]any {
		return func(actor, method, path string, body any, want int) map[string]any {
			t.Helper()
			w := perform(actor, method, path, body)
			if w.Code != want {
				t.Fatalf("%s %s actor=%s code=%d want=%d %s", method, path, actor, w.Code, want, w.Body.String())
			}
			var packet map[string]any
			if e := json.Unmarshal(w.Body.Bytes(), &packet); e != nil {
				t.Fatal(e)
			}
			return packet
		}
	}
	base := "/task-progress/" + tid.Hex()
	read := "/tasks/" + tid.Hex() + "/progress"
	makeSnapshot := func(seq, completed int64, phase string) taskprogress.Snapshot {
		total := int64(100)
		return taskprogress.Snapshot{SchemaVersion: 1, Sequence: seq, Phase: phase, Completed: completed, Total: &total, Unit: "url"}
	}
	age := func() {
		_, e := database.Collection("tasks").UpdateOne(ctx, bson.M{"_id": tid}, bson.M{"$set": bson.M{"task_progress.received_ts": time.Now().Add(-3 * time.Second)}})
		if e != nil {
			t.Fatal(e)
		}
	}
	t.Run("bootstrap_and_read_ACL", func(t *testing.T) {
		request := requestFor(t)
		request("", "GET", base, nil, 401)
		request("admin", "GET", base, nil, 401)
		request("execution", "GET", "/tasks/"+tid.Hex(), nil, 401)
		request("admin", "POST", "/sync/task-progress/start", bootstrap(tid, strings.Repeat("1", 32)), 401)
		wrong := bootstrap(tid, strings.Repeat("1", 32))
		wrong["node_key"] = "fixture-wrong-node"
		request("worker", "POST", "/sync/task-progress/start", wrong, 409)
		packet := bootstrap(tid, strings.Repeat("1", 32))
		request("worker", "POST", "/sync/task-progress/start", packet, 200)
		request("worker", "POST", "/sync/task-progress/start", packet, 200)
		request("worker", "POST", "/sync/task-progress/start", bootstrap(tid, strings.Repeat("2", 32)), 409)
		request("execution", "GET", base, nil, 200)
		request("", "GET", read, nil, 401)
		request("other", "GET", read, nil, 403)
		request("member", "GET", read, nil, 200)
		request("restricted", "GET", read, nil, 200)
		request("restricted", "GET", "/tasks/"+otherTID.Hex()+"/progress", nil, 403)
		legacy := request("member", "GET", "/tasks/"+legacyTID.Hex()+"/progress", nil, 200)["data"].(map[string]any)
		if legacy["reported"] != false || legacy["snapshot"] != nil || legacy["phase_percent"] != nil {
			t.Fatal("legacy task invented progress")
		}
		database.Collection("tasks").UpdateOne(ctx, bson.M{"_id": legacyTID}, bson.M{"$set": bson.M{"task_progress": "pre-v1-format"}})
		legacy = request("member", "GET", "/tasks/"+legacyTID.Hex()+"/progress", nil, 200)["data"].(map[string]any)
		if legacy["reported"] != false {
			t.Fatal("legacy scalar progress was treated as v1")
		}
	})
	t.Run("strict_validation_idempotency_and_phases", func(t *testing.T) {
		request := requestFor(t)
		request("execution", "POST", base, makeSnapshot(10, 10, "detail"), 200)
		request("execution", "POST", base, makeSnapshot(10, 10, "detail"), 200)
		request("execution", "POST", base, makeSnapshot(9, 90, "detail"), 200)
		request("execution", "POST", base, makeSnapshot(10, 11, "detail"), 409)
		request("execution", "POST", base, makeSnapshot(11, 11, "detail"), 429)
		age()
		request("execution", "POST", base, makeSnapshot(11, 9, "detail"), 409)
		request("execution", "POST", base, `{"schema_version":1,"sequence":12,"phase":"detail","completed":12,"total":100,"unit":"url","task_id":"spoof"}`, 400)
		request("execution", "POST", base, `{"schema_version":1,"sequence":12,"sequence":13,"phase":"detail","completed":12,"total":100,"unit":"url"}`, 400)
		request("execution", "POST", base, strings.Repeat(" ", 4097), 413)
		request("execution", "POST", base, makeSnapshot(12, 12, "detail"), 200)
		request("execution", "POST", base, makeSnapshot(13, 0, "write"), 200)
		request("execution", "POST", base, makeSnapshot(14, 14, "detail"), 409)
		visible := request("member", "GET", read, nil, 200)
		raw, _ := json.Marshal(visible)
		for _, secret := range []string{token, "token_hash", "attempt", "closed_phases", "anchor_count"} {
			if strings.Contains(string(raw), secret) {
				t.Fatal("private state exposed")
			}
		}
		ordinary := request("member", "GET", "/tasks/"+tid.Hex(), nil, 200)
		raw, _ = json.Marshal(ordinary)
		if strings.Contains(string(raw), "task_progress") || strings.Contains(string(raw), hex.EncodeToString(digest[:])) {
			t.Fatal("generic model exposed execution state")
		}
	})

	t.Run("task_panel_batched_progress_and_scoped_counts", func(t *testing.T) {
		request := requestFor(t)
		basePath := "/tasks?stats=true&progress=true&summary=true&page=1&size=10"
		for actor, want := range map[string]float64{"admin": 4, "member": 3, "restricted": 3, "other": 1} {
			packet := request(actor, "GET", basePath, nil, 200)
			counts := packet["status_counts"].(map[string]any)
			if packet["total"] != want || counts["all"] != want || packet["summary_scope"] != "filters_without_status" || packet["progress_schema_version"] != float64(1) {
				t.Fatal("panel counts escaped ownership/token scope", actor, packet)
			}
			for _, entry := range packet["data"].([]any) {
				row := entry.(map[string]any)
				progress := row["progress"].(map[string]any)
				if progress["task_status"] != row["status"] {
					t.Fatal("status/progress drift")
				}
				if row["_id"] == legacyTID.Hex() && progress["reported"] != false {
					t.Fatal("legacy invented progress")
				}
				if row["_id"] == tid.Hex() && progress["reported"] != true {
					t.Fatal("v1 progress missing")
				}
			}
			raw, _ := json.Marshal(packet)
			for _, secret := range []string{token, "token_hash", "task_progress_session", "anchor_count", "closed_phases", "attempt"} {
				if strings.Contains(string(raw), secret) {
					t.Fatal("panel exposed private progress state", secret)
				}
			}
		}
		conditions := func(value string) string { return "&conditions=" + url.QueryEscape(value) }
		packet := request("member", "GET", basePath+conditions(`[{"key":"status","op":"eq","value":"finished"}]`), nil, 200)
		counts := packet["status_counts"].(map[string]any)
		if packet["total"] != float64(1) || counts["all"] != float64(3) || counts["running"] != float64(2) || counts["finished"] != float64(1) {
			t.Fatal("summary incorrectly used the status filter", packet)
		}
		packet = request("member", "GET", basePath+conditions(`[{"key":"spider_id","op":"eq","value":"`+otherSID.Hex()+`"}]`), nil, 200)
		if packet["total"] != float64(0) || packet["status_counts"].(map[string]any)["all"] != float64(0) {
			t.Fatal("filter/ACL intersection widened")
		}
		packet = request("member", "GET", strings.Replace(basePath, "page=1", "page=20", 1), nil, 200)
		if len(packet["data"].([]any)) != 0 || packet["total"] != float64(3) || packet["status_counts"].(map[string]any)["all"] != float64(3) {
			t.Fatal("empty page lost total or summary")
		}
		for _, tail := range []string{"&size=201", "&size=0", "&page=0", "&all=true", conditions(`[null]`), conditions(`[{"key":"status","op":"unknown","value":"running"}]`), conditions(`not-json`)} {
			request("member", "GET", "/tasks?progress=true&summary=true"+tail, nil, 400)
		}
		request("other", "GET", "/tasks/"+tid.Hex()+"?progress=true", nil, 403)
		request("restricted", "GET", "/tasks/"+otherTID.Hex()+"?progress=true", nil, 403)
		row := request("member", "GET", "/tasks/"+tid.Hex()+"?progress=true", nil, 200)["data"].(map[string]any)
		if row["progress"].(map[string]any)["reported"] != true {
			t.Fatal("detail omitted progress")
		}
		ordinary := request("member", "GET", "/tasks/"+tid.Hex(), nil, 200)["data"].(map[string]any)
		if _, ok := ordinary["progress"]; ok {
			t.Fatal("non-opt-in detail changed shape")
		}
	})

	t.Run("concurrent_reports_and_terminal_fence", func(t *testing.T) {
		request := requestFor(t)
		age()
		var wg sync.WaitGroup
		codes := make(chan int, 20)
		for seq := int64(20); seq < 40; seq++ {
			wg.Add(1)
			go func(seq int64) {
				defer wg.Done()
				codes <- perform("execution", "POST", base, makeSnapshot(seq, seq, "write")).Code
			}(seq)
		}
		wg.Wait()
		close(codes)
		for code := range codes {
			if code != 200 && code != 409 && code != 429 {
				t.Fatal("unexpected CAS race response", code)
			}
		}
		request("execution", "POST", base, makeSnapshot(100, 50, "finish"), 200)
		request("execution", "POST", base, makeSnapshot(30, 30, "write"), 200)
		var row progressTask
		database.Collection("tasks").FindOne(ctx, bson.M{"_id": tid}).Decode(&row)
		if row.Progress.Snapshot.Sequence != 100 {
			t.Fatal("late write overwrote newer phase")
		}
		wg.Add(2)
		go func() { defer wg.Done(); perform("execution", "POST", base, makeSnapshot(101, 60, "final")) }()
		go func() {
			defer wg.Done()
			database.Collection("tasks").UpdateOne(ctx, bson.M{"_id": tid}, bson.M{"$set": bson.M{"status": "cancelled"}})
		}()
		wg.Wait()
		request("execution", "POST", base, makeSnapshot(102, 100, "final"), 410)
		database.Collection("tasks").FindOne(ctx, bson.M{"_id": tid}).Decode(&row)
		if row.Status != "cancelled" {
			t.Fatal("telemetry revived task")
		}
		visible := request("member", "GET", read, nil, 200)["data"].(map[string]any)
		if visible["eta_seconds"] != nil || visible["task_status"] != "cancelled" {
			t.Fatal("terminal estimate retained")
		}
		if count, _ := database.Collection("tasks").CountDocuments(ctx, bson.M{}); count != 4 {
			t.Fatal("per-report history documents created", count)
		}
		raw, _ := bson.Marshal(row.Progress)
		if len(raw) > 4096 {
			t.Fatal("unbounded progress storage", len(raw))
		}
	})
	t.Run("new_execution_and_stale_capability", func(t *testing.T) {
		request := requestFor(t)
		// Simulate the queue claim's atomic reset. The real claim uses this same
		// status/session fence; platform restarts normally create a new task ID.
		database.Collection("tasks").UpdateOne(ctx, bson.M{"_id": tid}, bson.M{"$set": bson.M{"status": "running", "execution_claimed": true}, "$unset": bson.M{"task_progress_session": "", "task_progress": ""}})
		request("execution", "GET", base, nil, 401)
		newToken := strings.Repeat("b", 64)
		newDigest := sha256.Sum256([]byte(newToken))
		packet := bootstrap(tid, strings.Repeat("3", 32))
		packet["token_hash"] = hex.EncodeToString(newDigest[:])
		request("worker", "POST", "/sync/task-progress/start", packet, 200)
		request("execution", "POST", base, makeSnapshot(103, 100, "final"), 401)
		credentials["new-execution"] = "Bearer " + newToken
		request("new-execution", "POST", base, makeSnapshot(1, 0, "detail"), 200)
		for _, status := range []string{"finished", "error", "cancelled", "abnormal", "pending"} {
			database.Collection("tasks").UpdateOne(ctx, bson.M{"_id": tid}, bson.M{"$set": bson.M{"status": status}})
			request("new-execution", "POST", base, makeSnapshot(2, 1, "detail"), 410)
		}
	})
	t.Run("python_SDK_real_HTTP_to_Mongo", func(t *testing.T) {
		request := requestFor(t)
		python := os.Getenv("CRAWLABLITE_TEST_PROGRESS_PYTHON")
		if python == "" {
			t.Skip("Python SDK integration disabled")
		}
		request("worker", "POST", "/sync/task-progress/start", bootstrap(sdkTID, strings.Repeat("4", 32)), 200)
		server := httptest.NewServer(router)
		defer server.Close()
		code := `from crawlablite import Progress
p=Progress()
assert p.start_phase("detail",total=10,unit="url")
assert p.flush(2),p.status
assert p.advance(5)
assert p.flush(3.5),p.status
assert p.advance(5)
assert p.close(3.5)
print("SDK->HTTP->Mongo: acknowledged 10/10; task remains running")`
		command := exec.Command(python, "-c", code)
		command.Env = append(os.Environ(), "CRAWLABLITE_PROGRESS_URL="+server.URL+"/task-progress/"+sdkTID.Hex(), "CRAWLABLITE_PROGRESS_TOKEN="+token, "CRAWLABLITE_PROGRESS_SCHEMA_VERSION=1")
		out, e := command.CombinedOutput()
		if e != nil {
			t.Fatalf("SDK integration failed: %v %s", e, out)
		}
		t.Log(strings.TrimSpace(string(out)))
		visible := request("member", "GET", "/tasks/"+sdkTID.Hex()+"/progress", nil, 200)["data"].(map[string]any)
		if visible["phase_percent"] != float64(100) || visible["task_status"] != "running" || visible["finishing"] != true {
			t.Fatal("SDK end-to-end state mismatch", visible)
		}
	})
}
