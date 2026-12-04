package resultsink

import (
	"context"
	models "crawlablite.local/core/models/models/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"strings"
	"testing"
)

func TestResultSummaryPreservesPayloadAndMetadata(t *testing.T) {
	id := primitive.NewObjectID()
	nested := bson.M{"list": bson.A{"one", "two"}}
	rows := []bson.M{{"_id": id, "_tid": id, "text": strings.Repeat("中", 400), "nested": nested, "number": 3, "null": nil, "bool": true, "_preview_fields": "business"}}
	out, fields := SummarizeRows(rows, 180)
	if len([]rune(out[0]["text"].(string))) != 181 || out[0]["_id"] != id || out[0]["number"] != 3 || out[0]["null"] != nil {
		t.Fatal("invalid summary")
	}
	if len(fields[id.Hex()]) != 2 || out[0]["_preview_fields"] != "business" {
		t.Fatal("preview collision")
	}
	if len([]rune(rows[0]["text"].(string))) != 400 || rows[0]["nested"].(bson.M)["list"] == nil {
		t.Fatal("stored payload mutated")
	}
	out[0]["text"] = "changed"
	if rows[0]["text"] == "changed" {
		t.Fatal("row alias")
	}
}
func TestResultDetailRejectsInvalidIDBeforeConnecting(t *testing.T) {
	for _, id := range []string{"bad", "000000000000000000000000"} {
		if _, e := ReadResult(context.Background(), nil, primitive.NilObjectID, id); e == nil {
			t.Fatal("invalid id accepted")
		}
	}
}
func TestSQLLiteralContainsIsBoundAndEscaped(t *testing.T) {
	ds := &models.ResultDataSourceV2{Type: "mysql"}
	where, args, e := CompileFilter(ds, bson.M{"title": bson.M{"$contains": "a.b%_!' OR 1=1"}}, primitive.NewObjectID())
	if e != nil {
		t.Fatal(e)
	}
	if strings.Contains(where, "OR 1=1") || !strings.Contains(where, "ESCAPE '!'") {
		t.Fatal("unbound contains")
	}
	if args[len(args)-1] != "%a.b!%!_!!' OR 1=1%" {
		t.Fatal(args)
	}
	if _, _, e = CompileFilter(ds, bson.M{"title": bson.M{"$contains": 123}}, primitive.NilObjectID); e == nil {
		t.Fatal("non-string contains")
	}
}
