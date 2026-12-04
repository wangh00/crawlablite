package controllers

import (
	"bytes"
	"context"
	"crawlablite.local/core/entity"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/pythonenv"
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
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Real JWT, routes, Mongo CAS and source snapshots. Node results are simulated
// here; actual venv/pip and full node execution are tested separately.
func TestPythonEnvironmentsIntegration(t *testing.T) {
	const uri = "mongodb://127.0.0.1:37023"
	if os.Getenv("CRAWLABLITE_TEST_PYENV_MONGO") != uri {
		t.Skip("isolated Python environment fixture disabled")
	}
	viper.Set("mongo.uri", uri)
	viper.Set("mongo.db", "crawlablite_python_env_fixture_20")
	viper.Set("auth.disabled", false)
	viper.Set("grpc.authKey", "fixture-node-channel-v20")
	work := t.TempDir()
	viper.Set("workspace", work)
	t.Setenv("CRAWLABLITE_AUTH_JWT_KEY_FILE", filepath.Join(t.TempDir(), "api-jwt.key"))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	client, e := db.GetMongoClient()
	if e != nil {
		t.Fatal(e)
	}
	database := client.Database("crawlablite_python_env_fixture_20")
	names, e := database.ListCollectionNames(ctx, bson.M{})
	if e != nil || len(names) != 0 {
		t.Fatal("fixture DB must be empty", e)
	}
	defer database.Drop(context.Background())
	insert := func(col string, value any) {
		t.Helper()
		if _, e := database.Collection(col).InsertOne(ctx, value); e != nil {
			t.Fatal(e)
		}
	}
	actors := map[string]primitive.ObjectID{"admin": primitive.NewObjectID(), "member": primitive.NewObjectID(), "other": primitive.NewObjectID()}
	for name, id := range actors {
		role := "normal"
		if name == "admin" {
			role = "admin"
		}
		insert("users", bson.M{"_id": id, "username": name, "password": "fixture-not-a-login-password", "role": role})
	}
	node := primitive.NewObjectID()
	insert("nodes", bson.M{"_id": node, "key": "fixture-node-v20", "name": "fixture-master", "is_master": true, "active": true, "enabled": true, "status": "on", "python_runtime": bson.M{"executable": "/usr/bin/python3", "version": "3.11.2"}})
	auth, e := user.GetUserServiceV2()
	if e != nil {
		t.Fatal(e)
	}
	tokens := map[string]string{}
	for name, id := range actors {
		u, e := service.NewModelServiceV2[models.UserV2]().GetById(id)
		if e != nil {
			t.Fatal(e)
		}
		tokens[name], e = auth.MakeToken(u)
		if e != nil {
			t.Fatal(e)
		}
	}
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
		if actor == "node" {
			r.Header.Set("X-Crawlablite-Worker-Key", "fixture-node-channel-v20")
		} else if tokens[actor] != "" {
			r.Header.Set("Authorization", tokens[actor])
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s actor=%s got %d want %d: %s", method, path, actor, w.Code, want, w.Body.String())
		}
		var out map[string]any
		if e := json.Unmarshal(w.Body.Bytes(), &out); e != nil {
			t.Fatal(e)
		}
		return out
	}
	request("", "GET", "/python-environments", nil, 401)
	request("member", "POST", "/python-environments", map[string]any{}, 403)
	body := map[string]any{"name": "fixture-env", "node_id": node.Hex(), "with_sdk": false, "index_url": "https://pypi.org/simple"}
	job := request("admin", "POST", "/python-environments", body, 200)["data"].(map[string]any)
	envId := job["environment_id"].(string)
	envOID, _ := primitive.ObjectIDFromHex(envId)
	request("admin", "POST", "/python-environments", body, 409)
	bad := map[string]any{"name": "bad-env", "node_id": node.Hex(), "base_python": "/bin/sh"}
	request("admin", "POST", "/python-environments", bad, 400)
	bad = map[string]any{"name": "bad-env", "node_id": node.Hex(), "index_url": "https://name:password@private.invalid/simple"}
	request("admin", "POST", "/python-environments", bad, 400)
	runtimeInfo := map[string]string{"executable": "/usr/bin/python3", "version": "3.11.2"}
	poll := func(wantJob bool) map[string]any {
		t.Helper()
		payload := map[string]any{"node_key": "fixture-node-v20", "agent_id": strings.Repeat("a", 32), "runtime": runtimeInfo}
		out := request("node", "POST", "/sync/python-environments/poll", payload, 200)
		if wantJob {
			if out["data"] == nil {
				t.Fatal("job missing")
			}
			return out["data"].(map[string]any)
		}
		if out["data"] != nil {
			t.Fatal("duplicate claim")
		}
		return nil
	}
	finish := func(packet map[string]any, status string, want int) {
		t.Helper()
		j := packet["job"].(map[string]any)
		request("node", "POST", "/sync/python-environments/result", map[string]any{"node_key": "fixture-node-v20", "job_id": j["_id"], "lease": packet["lease"], "status": status, "logs": "fixture <script>not HTML</script>", "python_version": "3.11.2", "packages": []map[string]string{{"name": "pip", "version": "23.0.1"}}}, want)
	}
	request("", "POST", "/sync/python-environments/poll", map[string]any{}, 401)
	packet := poll(true)
	poll(false)
	publicJob := request("member", "GET", "/python-environment-jobs/"+job["_id"].(string), nil, 200)
	raw, _ := json.Marshal(publicJob)
	for _, private := range []string{"\"lease\"", "\"agent_id\"", "\"files\""} {
		if bytes.Contains(raw, []byte(private)) {
			t.Fatal("private job state leaked")
		}
	}
	wrong := map[string]any{"node_key": "fixture-node-v20", "job_id": job["_id"], "lease": "wrong", "status": "succeeded"}
	request("node", "POST", "/sync/python-environments/result", wrong, 409)
	progress := map[string]any{"node_key": "fixture-node-v20", "job_id": job["_id"], "lease": packet["lease"], "sequence": 1, "phase": "creating", "logs": "live output before completion\n", "log_offset": 30}
	request("", "POST", "/sync/python-environments/progress", progress, 401)
	request("member", "POST", "/sync/python-environments/progress", progress, 401)
	progress["lease"] = "wrong"
	request("node", "POST", "/sync/python-environments/progress", progress, 409)
	progress["lease"] = packet["lease"]
	request("node", "POST", "/sync/python-environments/progress", progress, 200)
	live := request("member", "GET", "/python-environment-jobs/"+job["_id"].(string), nil, 200)["data"].(map[string]any)
	if live["status"] != "running" || live["logs"] != progress["logs"] || live["phase"] != "creating" || live["log_sequence"] != float64(1) || live["log_updated_ts"] == nil {
		t.Fatal("live report not visible", live)
	}
	progress["logs"] = "stale report"
	request("node", "POST", "/sync/python-environments/progress", progress, 200)
	live = request("member", "GET", "/python-environment-jobs/"+job["_id"].(string), nil, 200)["data"].(map[string]any)
	if live["logs"] == "stale report" {
		t.Fatal("stale sequence overwrote progress")
	}
	progress["sequence"] = 2
	progress["logs"] = strings.Repeat("x", 64*1024+1)
	progress["log_offset"] = 64*1024 + 1
	request("node", "POST", "/sync/python-environments/progress", progress, 400)
	progress["logs"] = "new tail"
	progress["log_offset"] = 1024 * 1024
	request("node", "POST", "/sync/python-environments/progress", progress, 200)
	live = request("member", "GET", "/python-environment-jobs/"+job["_id"].(string), nil, 200)["data"].(map[string]any)
	if live["log_truncated"] != true {
		t.Fatal("missing tail notice")
	}
	progress["sequence"] = 3
	progress["phase"] = "shell"
	request("node", "POST", "/sync/python-environments/progress", progress, 400)
	progress["phase"] = "installing"
	finish(packet, "succeeded", 200)
	finish(packet, "succeeded", 200)
	request("node", "POST", "/sync/python-environments/progress", progress, 409)
	live = request("member", "GET", "/python-environment-jobs/"+job["_id"].(string), nil, 200)["data"].(map[string]any)
	if live["status"] != "succeeded" || live["phase"] != "completed" || live["logs"] != "fixture <script>not HTML</script>" {
		t.Fatal("late progress overwrote terminal result", live)
	}
	sid := primitive.NewObjectID()
	insert("spiders", bson.M{"_id": sid, "name": "fixture spider", "created_by": actors["member"], "cmd": "python -u main.py", "col_name": "fixture_rows", "python_environment_id": envOID})
	folder := filepath.Join(work, sid.Hex())
	_ = os.MkdirAll(folder, 0700)
	_ = os.WriteFile(filepath.Join(folder, "requirements.txt"), []byte("requests>=2.31\n-r base.txt\n"), 0600)
	_ = os.WriteFile(filepath.Join(folder, "base.txt"), []byte("lxml>=5\n"), 0600)
	request("other", "GET", "/spiders/"+sid.Hex()+"/python-requirements", nil, 403)
	scan := func() map[string]any {
		t.Helper()
		out := request("member", "GET", "/spiders/"+sid.Hex()+"/python-requirements", nil, 200)["data"].(map[string]any)
		files := out["files"].([]any)
		if len(files) != 1 {
			t.Fatal(files)
		}
		return files[0].(map[string]any)
	}
	report := scan()
	if report["installable"] != true || report["entries"] != float64(2) {
		t.Fatal(report)
	}
	install := map[string]any{"environment_id": envId, "path": "requirements.txt", "digest": report["digest"]}
	request("member", "POST", "/spiders/"+sid.Hex()+"/python-requirements/install", install, 403)
	_ = os.WriteFile(filepath.Join(folder, "base.txt"), []byte("lxml>=6\n"), 0600)
	request("admin", "POST", "/spiders/"+sid.Hex()+"/python-requirements/install", install, 409)
	report = scan()
	install["digest"] = report["digest"]
	busyId := primitive.NewObjectID()
	insert("tasks", bson.M{"_id": busyId, "spider_id": sid, "status": "running", "execution_claimed": true, "python_environment": bson.M{"id": envOID}})
	request("admin", "POST", "/python-environments/"+envId+"/install", map[string]string{"packages": "requests"}, 409)
	_, _ = database.Collection("tasks").DeleteOne(ctx, bson.M{"_id": busyId})
	request("admin", "POST", "/python-environments/"+envId+"/install", map[string]string{"packages": "--index-url http://private.invalid"}, 400)
	request("admin", "POST", "/spiders/"+sid.Hex()+"/python-requirements/install", install, 200)
	request("admin", "POST", "/spiders/"+sid.Hex()+"/python-requirements/install", install, 409)
	packet = poll(true)
	frozen := packet["files"].([]any)
	if len(frozen) != 2 {
		t.Fatal("snapshot missing", frozen)
	}
	finish(packet, "failed", 200)
	request("admin", "POST", "/python-environments/"+envId+"/inspect", map[string]any{}, 200)
	packet = poll(true)
	finish(packet, "succeeded", 200)
	request("admin", "POST", "/python-environments/"+envId+"/delete", map[string]string{"confirm_name": "wrong"}, 400)
	request("admin", "POST", "/python-environments/"+envId+"/delete", map[string]string{"confirm_name": "fixture-env"}, 409)
	// Missing new field in an older full-form PUT must preserve the binding.
	request("member", "PUT", "/spiders/"+sid.Hex(), map[string]any{"name": "renamed", "cmd": "python -u main.py", "col_name": "fixture_rows"}, 200)
	s, e := service.NewModelServiceV2[models.SpiderV2]().GetById(sid)
	if e != nil || s.PythonEnvironmentId != envOID {
		t.Fatal("legacy PUT cleared binding", e)
	}
	request("member", "PUT", "/spiders/"+sid.Hex(), map[string]any{"name": "renamed", "cmd": "python -u main.py", "col_name": "fixture_rows", "python_environment_id": ""}, 200)
	s, e = service.NewModelServiceV2[models.SpiderV2]().GetById(sid)
	if e != nil || !s.PythonEnvironmentId.IsZero() {
		t.Fatal("explicit unbind failed", e)
	}
	request("admin", "POST", "/python-environments/"+envId+"/delete", map[string]string{"confirm_name": "fixture-env"}, 200)
	packet = poll(true)
	finish(packet, "succeeded", 200)
	request("member", "GET", "/python-environments/"+envId, nil, 404)
	out := request("member", "GET", "/python-environments", nil, 200)
	if len(out["data"].([]any)) != 0 {
		t.Fatal("deleted environment listed")
	}
	// SDK upgrades are explicit, version-bound operations, not ordinary installs.
	sdkEnv := primitive.NewObjectID()
	sdkSpider := primitive.NewObjectID()
	insert("python_environments", bson.M{"_id": sdkEnv, "name": "sdk-fixture", "node_id": node, "base_python": "/usr/bin/python3", "with_sdk": true, "status": "ready", "deleted": false, "packages": []entity.PythonPackage{{Name: "crawlablite-sdk", Version: "0.2.0"}}})
	insert("spiders", bson.M{"_id": sdkSpider, "name": "sdk-bound-fixture", "python_environment_id": sdkEnv, "created_by": actors["admin"]})
	actualSDKRuntime := os.Getenv("CRAWLABLITE_TEST_SDK_UPGRADE_RUNTIME") == "1"
	if actualSDKRuntime {
		previous := viper.Get("python.environments.path")
		viper.Set("python.environments.path", t.TempDir())
		defer viper.Set("python.environments.path", previous)
		fixture := models.PythonEnvironmentV2{WithSDK: true, BasePython: "/usr/bin/python3", NodeId: node}
		fixture.Id = sdkEnv
		job := models.PythonEnvironmentJobV2{EnvironmentId: sdkEnv, NodeId: node, Kind: "create"}
		job.Id = primitive.NewObjectID()
		created := pythonenv.Execute(ctx, pythonenv.AgentJob{Environment: fixture, Job: job, Lease: "isolated-http-sdk-fixture"})
		if created.Status != "succeeded" {
			t.Fatalf("real SDK fixture creation: %s\n%s", created.Error, created.Logs)
		}
		wheels, _ := filepath.Glob("/opt/crawlablite/wheels/crawlablite_sdk-0.2.0-*.whl")
		if len(wheels) != 1 {
			t.Fatal("legacy SDK wheel fixture unavailable")
		}
		output, err := exec.CommandContext(ctx, pythonenv.Python(sdkEnv), "-I", "-m", "pip", "--isolated", "install", "--no-index", "--no-deps", "--force-reinstall", wheels[0]).CombinedOutput()
		if err != nil {
			t.Fatalf("legacy SDK setup: %v\n%s", err, output)
		}
	}
	path := "/python-environments/" + sdkEnv.Hex() + "/upgrade-sdk"
	upgrade := map[string]string{"expected_sdk_version": "0.2.0", "target_sdk_version": pythonenv.SDKVersion}
	request("", "POST", path, upgrade, 401)
	request("member", "POST", path, upgrade, 403)
	request("admin", "POST", path, map[string]string{}, 400)
	request("admin", "POST", path, map[string]string{"expected_sdk_version": "0.2.0", "target_sdk_version": "0.3.0"}, 400)
	request("admin", "POST", path, map[string]string{"expected_sdk_version": "0.3.0", "target_sdk_version": pythonenv.SDKVersion}, 409)
	request("admin", "POST", path, upgrade, 409) // Old agent did not advertise support.
	runtimeInfo["sdk_upgrade_version"] = pythonenv.SDKVersion
	poll(false)
	updatedNode, e := service.NewModelServiceV2[models.NodeV2]().GetById(node)
	if e != nil || updatedNode.PythonRuntime.SDKUpgradeVersion != pythonenv.SDKVersion {
		t.Fatal("same-session capability not refreshed", e)
	}
	_, _ = database.Collection("python_environments").UpdateOne(ctx, bson.M{"_id": sdkEnv}, bson.M{"$set": bson.M{"with_sdk": false}})
	request("admin", "POST", path, upgrade, 409)
	_, _ = database.Collection("python_environments").UpdateOne(ctx, bson.M{"_id": sdkEnv}, bson.M{"$set": bson.M{"with_sdk": true}})
	for _, state := range []bson.M{{"status": "pending"}, {"status": "running"}, {"status": "cancelled", "execution_claimed": true}} {
		id := primitive.NewObjectID()
		state["_id"] = id
		state["python_environment"] = bson.M{"id": sdkEnv}
		insert("tasks", state)
		request("admin", "POST", path, upgrade, 409)
		_, _ = database.Collection("tasks").DeleteOne(ctx, bson.M{"_id": id})
	}
	sdkJob := request("admin", "POST", path, upgrade, 200)["data"].(map[string]any)
	if sdkJob["kind"] != "upgrade-sdk" || sdkJob["expected_sdk_version"] != "0.2.0" || sdkJob["target_sdk_version"] != pythonenv.SDKVersion {
		t.Fatal("upgrade target not frozen", sdkJob)
	}
	request("admin", "POST", path, upgrade, 409)
	packet = poll(true)
	request("node", "POST", "/sync/python-environments/progress", map[string]any{"node_key": "fixture-node-v20", "job_id": sdkJob["_id"], "lease": packet["lease"], "sequence": 1, "phase": "preflighting", "logs": "Checking SDK compatibility\n", "log_offset": 27}, 200)
	finish(packet, "failed", 200)
	sdkRow, e := service.NewModelServiceV2[models.PythonEnvironmentV2]().GetById(sdkEnv)
	if e != nil || sdkRow.Status != "error" || pythonenv.SDKVersionFromPackages(sdkRow.Packages) != "0.2.0" {
		t.Fatal("failed upgrade falsely published inventory", e)
	}
	request("admin", "POST", path, upgrade, 200)
	packet = poll(true)
	completeSDK := func(packet map[string]any) {
		t.Helper()
		if actualSDKRuntime {
			raw, _ := json.Marshal(packet)
			var actual pythonenv.AgentJob
			if err := json.Unmarshal(raw, &actual); err != nil {
				t.Fatal(err)
			}
			result := pythonenv.Execute(ctx, actual)
			if result.Status != "succeeded" || pythonenv.SDKVersionFromPackages(result.Packages) != pythonenv.SDKVersion {
				t.Fatalf("leased HTTP-to-SDK execution: %s\n%s", result.Error, result.Logs)
			}
			result.NodeKey = "fixture-node-v20"
			request("node", "POST", "/sync/python-environments/result", result, 200)
			return
		}
		j := packet["job"].(map[string]any)
		request("node", "POST", "/sync/python-environments/result", map[string]any{"node_key": "fixture-node-v20", "job_id": j["_id"], "lease": packet["lease"], "status": "succeeded", "python_version": "3.11.2", "logs": "offline SDK upgrade completed", "packages": []entity.PythonPackage{{Name: "crawlablite-sdk", Version: pythonenv.SDKVersion}, {Name: "grpcio", Version: "1.84.0"}, {Name: "protobuf", Version: "7.36.2"}}}, 200)
	}
	completeSDK(packet)
	sdkRow, e = service.NewModelServiceV2[models.PythonEnvironmentV2]().GetById(sdkEnv)
	bound, e2 := service.NewModelServiceV2[models.SpiderV2]().GetById(sdkSpider)
	if e != nil || e2 != nil || sdkRow.Status != "ready" || pythonenv.SDKVersionFromPackages(sdkRow.Packages) != pythonenv.SDKVersion || bound.PythonEnvironmentId != sdkEnv {
		t.Fatal("upgrade changed ID/binding or failed to publish target", e, e2)
	}
	upgrade["expected_sdk_version"] = pythonenv.SDKVersion
	request("admin", "POST", path, upgrade, 409)
	_, _ = database.Collection("python_environments").UpdateOne(ctx, bson.M{"_id": sdkEnv}, bson.M{"$set": bson.M{"status": "error"}})
	request("admin", "POST", path, upgrade, 200)
	packet = poll(true)
	completeSDK(packet) // Repair an interrupted same-version update.
	delete(runtimeInfo, "sdk_upgrade_version")
	poll(false)
	updatedNode, e = service.NewModelServiceV2[models.NodeV2]().GetById(node)
	if e != nil || updatedNode.PythonRuntime.SDKUpgradeVersion != "" {
		t.Fatal("old-node capability not cleared", e)
	}
	fmt.Println("PASS: live progress before completion, node auth/lease, monotonic snapshots, bounded tail, terminal overwrite guard, real JWT/ACL, routes, per-node create, capability selection, leased single claim, private fields, requirements snapshots/stale checks, admin installation, active-task block, repair, legacy binding preservation, explicit unbind and referenced delete protection")
	fmt.Println("PASS: explicit SDK upgrade, admin-only version-bound target, old-agent capability gate and refresh, active/pending/claimed task exclusion, duplicate suppression, failed inventory preservation, in-place retry/repair, target publication and unchanged crawler binding")
	if actualSDKRuntime {
		fmt.Println("PASS: real authenticated HTTP -> Mongo lease -> existing SDK 0.2.0 venv -> offline SDK 0.4.0 execution -> result/inventory -> unchanged crawler binding; same-version repair also executed")
	}
}
