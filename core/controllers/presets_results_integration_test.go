package controllers

import (
	"context"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/resultsink"
	"crawlablite.local/db/mongo"
	"database/sql"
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

// Run only against a temporary loopback fixture MongoDB, never the deployed database.
func TestPresetResultIntegration(t *testing.T) {
	if os.Getenv("CRAWLABLITE_TEST_FEATURE_MONGO") != "mongodb://127.0.0.1:37018" {
		t.Skip("isolated feature fixture disabled")
	}
	viper.Set("mongo.uri", "mongodb://127.0.0.1:37018")
	viper.Set("mongo.db", "crawlablite_feature_fixture")
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	client, e := mongo.GetMongoClient()
	if e != nil {
		t.Fatal(e)
	}
	if e = client.Ping(ctx, nil); e != nil {
		t.Fatal(e)
	}
	db := client.Database("crawlablite_feature_fixture")
	names, e := db.ListCollectionNames(ctx, bson.M{})
	if e != nil || len(names) != 0 {
		t.Fatal("fixture database must initially be empty")
	}
	defer db.Drop(context.Background())
	sid, tid, other := primitive.NewObjectID(), primitive.NewObjectID(), primitive.NewObjectID()
	colName := "feature_fixture_results"
	_, e = db.Collection("spiders").InsertOne(ctx, bson.M{"_id": sid, "name": "fixture", "cmd": "python main.py", "param": "--count 10", "priority": 5, "col_name": colName})
	if e != nil {
		t.Fatal(e)
	}
	for _, task := range []primitive.ObjectID{tid, other} {
		_, e = db.Collection("tasks").InsertOne(ctx, bson.M{"_id": task, "spider_id": sid, "result_sink": bson.M{"col_name": colName}})
		if e != nil {
			t.Fatal(e)
		}
	}
	item := primitive.NewObjectID()
	long := strings.Repeat("中文 内容", 400)
	_, e = db.Collection(colName).InsertMany(ctx, []interface{}{bson.M{"_id": item, "_tid": tid, "sku": "123456789012345678901234", "text": long, "title": "a.b%_", "nested": bson.M{"list": bson.A{1, "two"}}, "price": 12.5}, bson.M{"_id": primitive.NewObjectID(), "_tid": tid, "title": "other", "price": 20}, bson.M{"_id": primitive.NewObjectID(), "_tid": other, "title": "foreign"}})
	if e != nil {
		t.Fatal(e)
	}
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/spiders/:id/run-presets", GetSpiderRunPresets)
	r.PUT("/spiders/:id/run-presets", PutSpiderRunPresets)
	r.GET("/tasks/:id/data-cursor", GetTaskDataCursor)
	r.GET("/tasks/:id/data-items/:item_id", GetTaskDataItem)
	r.GET("/spiders/:id/data-cursor", GetSpiderDataCursor)
	r.GET("/spiders/:id/data-items/:item_id", GetSpiderDataItem)
	request := func(method, path string, body interface{}, status int) map[string]interface{} {
		raw, _ := json.Marshal(body)
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(string(raw)))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s %s: status=%d body=%s", method, path, w.Code, w.Body.String())
		}
		var response map[string]interface{}
		if e := json.Unmarshal(w.Body.Bytes(), &response); e != nil {
			t.Fatal(e)
		}
		return response
	}
	base := "/spiders/" + sid.Hex() + "/run-presets"
	initial := request("GET", base, nil, 200)["data"].(map[string]interface{})
	if len(initial["presets"].([]interface{})) != 0 || initial["revision"] != float64(0) {
		t.Fatal(initial)
	}
	payload := map[string]interface{}{"revision": 0, "presets": []map[string]interface{}{{"name": "测试参数", "use_args": true, "args": []string{"--label", "中文 空格", ""}, "timeout_seconds": 60, "cmd": "must-not-be-saved"}}}
	saved := request("PUT", base, payload, 200)["data"].(map[string]interface{})
	if saved["revision"] != float64(1) {
		t.Fatal(saved)
	}
	request("PUT", base, payload, 409)
	reload := request("GET", base, nil, 200)["data"].(map[string]interface{})
	args := reload["presets"].([]interface{})[0].(map[string]interface{})["args"].([]interface{})
	if args[1] != "中文 空格" || args[2] != "" {
		t.Fatal("argument boundaries lost")
	}
	var spider bson.M
	if e = db.Collection("spiders").FindOne(ctx, bson.M{"_id": sid}).Decode(&spider); e != nil {
		t.Fatal(e)
	}
	if spider["cmd"] != "python main.py" || spider["param"] != "--count 10" {
		t.Fatal("preset changed spider defaults")
	}
	request("PUT", base, map[string]interface{}{"revision": 1, "presets": []interface{}{}}, 200)
	path := "/tasks/" + tid.Hex() + "/data-cursor?size=1&summary=1"
	first := request("GET", path, nil, 200)
	if first["has_more"] != true || len(first["data"].([]interface{})) != 1 {
		t.Fatal(first)
	}
	second := request("GET", path+"&before_id="+first["next_cursor"].(string), nil, 200)
	if second["has_more"] != false {
		t.Fatal("unexpected third row")
	}
	read := request("GET", "/tasks/"+tid.Hex()+"/data-items/"+item.Hex(), nil, 200)["data"].(map[string]interface{})
	if read["text"] != long || read["nested"].(map[string]interface{})["list"] == nil {
		t.Fatal("full content lost")
	}
	request("GET", "/tasks/"+other.Hex()+"/data-items/"+item.Hex(), nil, 404)
	literal := request("GET", "/tasks/"+tid.Hex()+"/data-cursor?search_field=title&search_op=contains&search_value=%22a.b%25_%22", nil, 200)
	if len(literal["data"].([]interface{})) != 1 {
		t.Fatal("literal contains failed")
	}
	hex := request("GET", "/tasks/"+tid.Hex()+"/data-cursor?search_field=sku&search_op=eq&search_value=%22123456789012345678901234%22", nil, 200)
	if len(hex["data"].([]interface{})) != 1 {
		t.Fatal("hex business string was coerced")
	}
	if os.Getenv("CRAWLABLITE_TEST_FEATURE_MYSQL") == "1" {
		var cred struct {
			Host                         string
			Port                         int
			Username, Password, Database string
		}
		if e = json.NewDecoder(os.Stdin).Decode(&cred); e != nil {
			t.Fatal("credentials required on stdin")
		}
		if cred.Host != "192.168.110.10" || cred.Port != 3306 || cred.Database != "crawlablite" {
			t.Fatal("MySQL fixture scope mismatch")
		}
		t.Setenv("CRAWLABLITE_RESULT_SECRET_KEY_FILE", filepath.Join(t.TempDir(), "fixture.key"))
		encrypted, e := resultsink.EncryptPassword(cred.Password)
		if e != nil {
			t.Fatal(e)
		}
		dsID := primitive.NewObjectID()
		ds := &models.ResultDataSourceV2{Name: "UI fixture", Type: "mysql", Host: cred.Host, Port: cred.Port, Database: cred.Database, Username: cred.Username, Password: cred.Password, AutoCreateTable: true}
		ds.SetId(dsID)
		ds.EncryptedPassword = encrypted
		if e = resultsink.ValidateConfig(ds); e != nil {
			t.Fatal(e)
		}
		_, e = db.Collection("data_sources").InsertOne(ctx, ds)
		if e != nil {
			t.Fatal(e)
		}
		table := fmt.Sprintf("results_ui_fixture_%d", time.Now().UnixNano())
		sqlDB, e := resultsink.Open(ctx, ds)
		if e != nil {
			t.Fatal(e)
		}
		defer sqlDB.Close()
		var n int
		if e = sqlDB.QueryRowContext(ctx, "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema=? AND table_name=?", cred.Database, table).Scan(&n); e != nil || n != 0 {
			t.Fatal("SQL fixture baseline not empty")
		}
		// Only this newly generated fixture table is eligible for cleanup.
		if e = resultsink.InsertSQL(ctx, ds, table, tid, []map[string]interface{}{{"title": "a.b%_", "text": long, "nested": map[string]interface{}{"list": []interface{}{1, "two"}}, "sku": "123456789012345678901234", "price": 12.5}, {"title": "other", "price": 20}}); e != nil {
			t.Fatal(e)
		}
		defer func(db *sql.DB) {
			if _, e := db.ExecContext(context.Background(), "DROP TABLE `crawlablite`.`"+table+"`"); e != nil {
				t.Error("fixture cleanup failed")
			}
		}(sqlDB)
		_, e = db.Collection("tasks").UpdateOne(ctx, bson.M{"_id": tid}, bson.M{"$set": bson.M{"result_sink": bson.M{"col_name": table, "data_source_id": dsID}}})
		if e != nil {
			t.Fatal(e)
		}
		first = request("GET", path, nil, 200)
		second = request("GET", path+"&before_id="+first["next_cursor"].(string), nil, 200)
		if second["has_more"] != false {
			t.Fatal("SQL cursor failed")
		}
		literal = request("GET", "/tasks/"+tid.Hex()+"/data-cursor?search_field=title&search_op=contains&search_value=%22a.b%25_%22&summary=1", nil, 200)
		if len(literal["data"].([]interface{})) != 1 {
			t.Fatal("SQL literal filter")
		}
		row := literal["data"].([]interface{})[0].(map[string]interface{})
		if len([]rune(row["text"].(string))) != 181 {
			t.Fatal("SQL summary failed")
		}
		read = request("GET", "/tasks/"+tid.Hex()+"/data-items/"+row["_id"].(string), nil, 200)["data"].(map[string]interface{})
		if read["text"] != long {
			t.Fatal("SQL detail truncated")
		}
		foreign := primitive.NewObjectID()
		_, e = db.Collection("tasks").InsertOne(ctx, bson.M{"_id": foreign, "result_sink": bson.M{"col_name": table, "data_source_id": dsID}})
		if e != nil {
			t.Fatal(e)
		}
		request("GET", "/tasks/"+foreign.Hex()+"/data-items/"+row["_id"].(string), nil, 404)
		// Original page-number API path still reads complete payloads and counts accurately.
		old, count, e := resultsink.QuerySQL(ctx, ds, table, tid, bson.M{}, 1, 100)
		if e != nil || count != 2 || len(old) != 2 {
			t.Fatal("legacy query regression", e)
		}
	}
	t.Log("PASS: isolated Mongo preset persistence/CAS/argv, Mongo+MySQL cursor/detail/literal filters/task isolation and unchanged original query; production database not used")
}
