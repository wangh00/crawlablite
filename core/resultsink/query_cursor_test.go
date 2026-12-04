package resultsink

import (
	models "crawlablite.local/core/models/models/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"testing"
)

func TestCursorScopeIsANDedAndBound(t *testing.T) {
	task := primitive.NewObjectID()
	other := primitive.NewObjectID()
	before := primitive.NewObjectID()
	q, e := CursorFilter(bson.M{"_tid": other}, before.Hex())
	if e != nil {
		t.Fatal(e)
	}
	ds := &models.ResultDataSourceV2{Type: "mysql"}
	where, args, e := CompileFilter(ds, q, task)
	if e != nil {
		t.Fatal(e)
	}
	if where == "" || len(args) != 3 {
		t.Fatalf("unbounded or unscoped cursor: %s %v", where, args)
	}
	if _, e = CursorFilter(bson.M{}, "not-an-id"); e == nil {
		t.Fatal("invalid cursor accepted")
	}
}
func TestPreviewDoesNotMutateStoredRow(t *testing.T) {
	rows := []bson.M{{"_id": "identifier", "text": "一二三四五六"}}
	out := PreviewRows(rows, 3)
	if out[0]["text"] != "一二三…" || rows[0]["text"] != "一二三四五六" || out[0]["_id"] != "identifier" {
		t.Fatal("preview corrupted payload or id")
	}
}
