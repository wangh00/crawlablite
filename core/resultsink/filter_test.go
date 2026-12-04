package resultsink

import (
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"reflect"
	"strings"
	"testing"
)

func TestSQLFilterIsParameterizedAndTaskRestricted(t *testing.T) {
	for _, typ := range []string{"mysql", "postgresql"} {
		d := configFixture()
		d.Type = typ
		task := primitive.NewObjectID()
		other := primitive.NewObjectID()
		bad := "x' OR 1=1 --"
		q, args, e := CompileFilter(d, bson.M{"_tid": other, "title": bad}, task)
		if e != nil {
			t.Fatal(e)
		}
		if strings.Contains(q, bad) || !strings.Contains(q, "_tid=") || args[0] != task.Hex() || args[1] != other.Hex() {
			t.Fatal("unbound input or lost task scope", q, args)
		}
		if typ == "postgresql" && !strings.Contains(q, "::jsonb") {
			t.Fatal("missing JSON cast")
		}
	}
}
func TestSQLFilterOperatorsAndLiteralSearch(t *testing.T) {
	d := configFixture()
	for _, q := range []bson.M{{"price": bson.M{"$gte": 1}}, {"name": bson.M{"$in": []interface{}{"a", "b"}}}, {"name": bson.M{"$regex": "a_%!", "$options": "i"}}, {"$and": []bson.M{{"name": "a"}, {"count": 2}}}} {
		s, _, e := CompileFilter(d, q, primitive.NilObjectID)
		if e != nil || s == "" {
			t.Fatal(s, e)
		}
	}
	_, args, e := CompileFilter(d, bson.M{"name": bson.M{"$regex": "a_%!", "$options": "i"}}, primitive.NilObjectID)
	if e != nil || !reflect.DeepEqual(args, []interface{}{`$."name"`, "%a!_!%!!%"}) {
		t.Fatal(args, e)
	}
}
func TestSQLFilterRejectsUnsupportedOperators(t *testing.T) {
	d := configFixture()
	for _, q := range []bson.M{{"$where": "drop"}, {"x.y": 1}, {"name": bson.M{"$regex": ".*"}}, {"name": bson.M{"$not": bson.M{"$regex": "x"}}}, {"name": bson.M{"$in": "invalid"}}} {
		if _, _, e := CompileFilter(d, q, primitive.NilObjectID); e == nil {
			t.Fatal("unsupported filter silently accepted", q)
		}
	}
}
