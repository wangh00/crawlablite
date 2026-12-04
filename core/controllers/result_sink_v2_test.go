package controllers

import (
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"testing"
)

func TestResultTaskScopeCannotBeOverriddenByFilter(t *testing.T) {
	taskID := primitive.NewObjectID()
	other := primitive.NewObjectID()
	q := scopeResultQuery(bson.M{"_tid": other}, taskID)
	clauses, ok := q["$and"].([]bson.M)
	if !ok || len(clauses) != 2 || clauses[0]["_tid"] != taskID || clauses[1]["_tid"] != other {
		t.Fatal("user filter can override task scope")
	}
	if q := scopeResultQuery(bson.M{"title": "fixture"}, primitive.NilObjectID); q["title"] != "fixture" {
		t.Fatal("spider filter lost")
	}
}
