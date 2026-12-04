package stats

import (
	"go.mongodb.org/mongo-driver/bson"
	"reflect"
	"testing"
	"time"
)

func TestDailyStatsPipelineUsesCreationTimestamp(t *testing.T) {
	query := bson.M{"created_ts": bson.M{"$gte": time.Date(2026, 9, 9, 5, 0, 0, 0, time.UTC)}}
	pipeline := dailyTasksStatsPipeline(query)
	if len(pipeline) != 4 {
		t.Fatalf("unexpected daily pipeline: %v", pipeline)
	}
	if !reflect.DeepEqual(pipeline[0][0].Value, query) {
		t.Fatal("date filter lost")
	}
	addFields := pipeline[1][0].Value.(bson.M)
	date := addFields["date"].(bson.M)["$dateToString"].(bson.M)
	if date["date"] != "$created_ts" {
		t.Fatal("daily grouping still depends on ObjectID timestamp")
	}
	if date["format"] != "%Y-%m-%d" || date["timezone"] != "Asia/Shanghai" {
		t.Fatal("existing daily format/timezone changed")
	}
	group := pipeline[2][0].Value.(bson.M)
	if !reflect.DeepEqual(group["tasks"], bson.M{"$sum": 1}) ||
		!reflect.DeepEqual(group["results"], bson.M{"$sum": "$result_count"}) {
		t.Fatal("task/result aggregation changed")
	}
	if !reflect.DeepEqual(pipeline[3][0].Value, bson.D{{Key: "_id", Value: 1}}) {
		t.Fatal("daily sort lost")
	}
}
