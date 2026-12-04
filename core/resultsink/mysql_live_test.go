package resultsink

import (
	"context"
	models "crawlablite.local/core/models/models/v2"
	"encoding/json"
	"fmt"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"os"
	"testing"
	"time"
)

// Explicitly opt in. Reads credentials only from stdin; touches only a fresh fixture table in crawlablite.
func TestMySQLLiveOptimizedResults(t *testing.T) {
	if os.Getenv("CRAWLABLITE_TEST_MYSQL_LIVE") != "1" {
		t.Skip("live MySQL test disabled")
	}
	var cred struct {
		Host     string
		Port     int
		Username string
		Password string
		Database string
	}
	if e := json.NewDecoder(os.Stdin).Decode(&cred); e != nil {
		t.Fatal("credentials required via stdin")
	}
	if cred.Host != "192.168.110.10" || cred.Port != 3306 || cred.Database != "crawlablite" {
		t.Fatal("fixture scope mismatch")
	}
	ds := &models.ResultDataSourceV2{Name: "isolated fixture", Type: "mysql", Host: cred.Host, Port: cred.Port, Database: cred.Database, Username: cred.Username, Password: cred.Password, AutoCreateTable: true}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	db, e := Open(ctx, ds)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	table := fmt.Sprintf("results_mysql_unit_%d", time.Now().UnixNano())
	exists, e := tableExists(ctx, db, ds, table)
	if e != nil || exists {
		t.Fatal("fixture baseline not empty")
	}
	o := MySQLOptions{UniqueBy: []string{"sku"}, IndexFields: []string{"price", "title"}, OnConflict: "skip", FieldTypes: map[string]string{"price": "number"}}
	if e = o.Validate(); e != nil {
		t.Fatal(e)
	}
	if e = ensureMySQLTable(ctx, db, ds, table, o); e != nil {
		t.Fatal("create managed schema", e)
	}
	// Drop only the exact new fixture created in this test, never a preexisting table.
	defer func() {
		if _, err := db.ExecContext(context.Background(), "DROP TABLE "+qualified(ds, table)); err != nil {
			t.Error("fixture cleanup failed")
		}
	}()
	task := primitive.NewObjectID()
	other := primitive.NewObjectID()
	payloads := [][]byte{[]byte(`{"sku":"a","price":1,"title":"中文"}`), []byte(`{"sku":"a","price":9,"title":"重复"}`), []byte(`{"sku":"b","price":2,"title":"其他"}`)}
	makeIDs := func(n int) []string {
		ids := make([]string, n)
		for i := range ids {
			ids[i] = primitive.NewObjectID().Hex()
		}
		return ids
	}
	out, e := insertMySQLBatch(ctx, db, ds, table, task, payloads, makeIDs(3), o)
	if e != nil || out.Inserted != 2 || out.Skipped != 1 {
		t.Fatal("duplicate skip", out, e)
	}
	out, e = insertMySQLBatch(ctx, db, ds, table, task, payloads, makeIDs(3), o)
	if e != nil || out.Inserted != 0 || out.Skipped != 3 {
		t.Fatal("all skipped", out, e)
	}
	out, e = insertMySQLBatch(ctx, db, ds, table, other, payloads, makeIDs(3), o)
	if e != nil || out.Inserted != 2 || out.Skipped != 1 {
		t.Fatal("cross-task uniqueness", out, e)
	}
	fail := o
	fail.OnConflict = "error"
	out, e = insertMySQLBatch(ctx, db, ds, table, task, [][]byte{[]byte(`{"sku":"c","price":3}`), payloads[0]}, makeIDs(2), fail)
	if e == nil || out.Inserted != 0 {
		t.Fatal("duplicate error not rolled back", out, e)
	}
	rows, total, e := QuerySQL(ctx, ds, table, task, bson.M{}, 1, 10)
	if e != nil || total != 2 || len(rows) != 2 {
		t.Fatal("page/task scope", total, e)
	}
	rows, total, e = QuerySQL(ctx, ds, table, primitive.NilObjectID, bson.M{"price": bson.M{"$gte": 2}}, 1, 10)
	if e != nil || total != 2 || len(rows) != 2 {
		t.Fatal("indexed number filter", total, e)
	}
	_, total, e = QuerySQL(ctx, ds, table, task, bson.M{"sku": "c"}, 1, 10)
	if e != nil || total != 0 {
		t.Fatal("rollback lost", total, e)
	}
	_, total, e = QuerySQL(ctx, ds, table, task, bson.M{"title": "中文"}, 1, 10)
	if e != nil || total != 1 {
		t.Fatal("indexed string filter", total, e)
	}
	_, total, e = QuerySQL(ctx, ds, table, task, bson.M{"_tid": other.Hex()}, 1, 10)
	if e != nil || total != 0 {
		t.Fatal("task scope spoofed", total, e)
	}
	empty := [][]byte{[]byte(`{"sku":"null","price":null,"title":null}`)}
	out, e = insertMySQLBatch(ctx, db, ds, table, task, empty, makeIDs(1), o)
	if e != nil || out.Inserted != 1 {
		t.Fatal("nullable business fields", out, e)
	}
	_, total, e = QuerySQL(ctx, ds, table, task, bson.M{"price": 0}, 1, 10)
	if e != nil || total != 0 {
		t.Fatal("NULL became zero", total, e)
	}
	// Policy changes are refused without ALTER or data deletion.
	changed := o
	changed.IndexFields = []string{"price"}
	changed.FieldTypes = map[string]string{"price": "number", "sku": "string"}
	if e = ensureMySQLTable(ctx, db, ds, table, changed); e == nil {
		t.Fatal("accepted schema change")
	}
	_, total, e = QuerySQL(ctx, ds, table, primitive.NilObjectID, bson.M{}, 1, 10)
	if e != nil || total != 5 {
		t.Fatal("fixture rows changed", total, e)
	}
	t.Log("PASS: real MySQL generated columns/unique index/bulk/skip/rollback/filter/pagination/task isolation; fixture cleaned")
}
