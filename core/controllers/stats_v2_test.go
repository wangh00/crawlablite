package controllers

import (
	models "crawlablite.local/core/models/models/v2"
	"go.mongodb.org/mongo-driver/bson"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestStatsWindowUsesV2CreationTimestamp(t *testing.T) {
	now := time.Date(2026, 10, 9, 5, 0, 0, 123000000, time.UTC)
	field, ok := reflect.TypeOf(models.BaseModelV2[models.TaskV2]{}).FieldByName("CreatedAt")
	if !ok {
		t.Fatal("V2 creation timestamp missing")
	}
	key := strings.Split(field.Tag.Get("bson"), ",")[0]
	query := statsDefaultQuery(now)
	if len(query) != 1 {
		t.Fatalf("unexpected scope: %v", query)
	}
	condition, ok := query[key].(bson.M)
	if !ok {
		t.Fatalf("query does not match stored V2 field %q: %v", key, query)
	}
	if got := condition["$gte"]; got != now.Add(-30*24*time.Hour) {
		t.Fatalf("wrong rolling cutoff: %v", got)
	}
	if _, exists := query["create_ts"]; exists {
		t.Fatal("legacy field still used")
	}
}

func TestStatsWindowRollsAndDoesNotShareMutableQuery(t *testing.T) {
	now := time.Date(2026, 10, 9, 5, 0, 0, 0, time.UTC)
	earlier := statsDefaultQuery(now)
	later := statsDefaultQuery(now.Add(48 * time.Hour))
	lower := earlier["created_ts"].(bson.M)["$gte"].(time.Time)
	upper := later["created_ts"].(bson.M)["$gte"].(time.Time)
	if upper.Sub(lower) != 48*time.Hour {
		t.Fatal("cutoff frozen at server startup")
	}
	earlier["created_ts"].(bson.M)["$gte"] = time.Time{}
	if statsDefaultQuery(now)["created_ts"].(bson.M)["$gte"] != lower {
		t.Fatal("request query shares mutable state")
	}
}
