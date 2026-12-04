package controllers

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestTaskPanelFilterShapeAndScope(t *testing.T) {
	gin.SetMode(gin.TestMode)
	guard := bson.M{"spider_id": primitive.NewObjectID()}
	contextFor := func(raw string) *gin.Context {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest("GET", "/tasks?conditions="+url.QueryEscape(raw), nil)
		c.Set("resource_query", guard)
		return c
	}
	for _, raw := range []string{`[null]`, `{}`, `not-json`, `[{"key":"$or","op":"eq","value":1}]`, `[{"key":"status","op":"unknown","value":"running"}]`} {
		if _, _, err := taskPanelQueries(contextFor(raw)); err == nil {
			t.Fatal("accepted malformed filter", raw)
		}
	}
	query, summary, err := taskPanelQueries(contextFor(`[{"key":"status","op":"eq","value":"running"},{"key":"priority","op":"eq","value":5}]`))
	if err != nil {
		t.Fatal(err)
	}
	clauses := query["$and"].([]bson.M)
	sumClauses := summary["$and"].([]bson.M)
	if !reflect.DeepEqual(clauses[1], guard) || !reflect.DeepEqual(sumClauses[1], guard) || clauses[0]["status"] != "running" || sumClauses[0]["priority"] != float64(5) {
		t.Fatal("query scope lost", query, summary)
	}
	if _, ok := sumClauses[0]["status"]; ok {
		t.Fatal("status included in summary")
	}
	query, summary, err = taskPanelQueries(contextFor(""))
	if err != nil || query == nil || summary == nil {
		t.Fatal("empty filters lost the scope")
	}
}

func TestTaskPanelProgressLegacyAndPrivateState(t *testing.T) {
	for _, legacy := range []any{bson.M{"percentage": 99}, "pre-v1", bson.M{"snapshot": bson.M{"schema_version": 1, "completed": 100}}} {
		raw, _ := bson.Marshal(bson.M{"value": legacy})
		view := taskPanelView(bson.Raw(raw).Lookup("value"), "finished", time.Now())
		if view.Reported || view.PhasePercent != nil || view.Snapshot != nil {
			t.Fatal("legacy data invented progress", view)
		}
	}
	raw, _ := bson.Marshal(bson.M{"value": bson.M{"snapshot": bson.M{"schema_version": 1, "sequence": 2, "phase": "detail", "completed": 40, "total": 100, "unit": "url"}, "received_ts": time.Now(), "rate": 5, "samples": 2, "anchor_count": 8, "closed_phases": []string{"secret"}}})
	view := taskPanelView(bson.Raw(raw).Lookup("value"), "error", time.Now())
	if !view.Reported || view.PhasePercent == nil || *view.PhasePercent != 40 || view.ETASeconds != nil || view.RatePerSecond != nil {
		t.Fatal("terminal phase mutated", view)
	}
	packet, _ := json.Marshal(view)
	var public map[string]any
	json.Unmarshal(packet, &public)
	for _, key := range []string{"anchor_count", "closed_phases", "rate", "samples", "token_hash", "attempt"} {
		if _, ok := public[key]; ok {
			t.Fatal("private state exposed", key)
		}
	}
}
