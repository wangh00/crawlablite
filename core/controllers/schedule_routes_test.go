package controllers

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"testing"

	"crawlablite.local/core/schedule"
	"github.com/gin-gonic/gin"
)

func TestSchedulePreviewAndTriggerRoutesRegistered(t *testing.T) {
	router := gin.New()
	if err := InitRoutes(router); err != nil {
		t.Fatal(err)
	}
	routes := map[string]bool{}
	for _, route := range router.Routes() {
		routes[route.Method+" "+route.Path] = true
	}
	for _, path := range []string{"GET /schedules/cron-preview", "GET /schedules/:id/triggers", "GET /schedules/:id", "POST /schedules/:id/enable"} {
		if !routes[path] {
			t.Fatalf("missing route %s", path)
		}
	}
}

func TestScheduleCronPreviewHTTPReturnsInvalidWithoutWriting(t *testing.T) {
	router := gin.New()
	router.GET("/schedules/cron-preview", GetScheduleCronPreview)
	for _, sample := range []struct {
		expr  string
		valid bool
	}{
		{"0 9 * * 1-5", true},
		{"CRON_TZ=UTC 0 9 * * *", true},
		{"", false},
		{"CRON_TZ=UTC", false},
		{"0 0 9 * * *", false},
	} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", "/schedules/cron-preview?cron="+url.QueryEscape(sample.expr), nil))
		var response struct{ Data schedule.CronPreview }
		if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" || json.Unmarshal(w.Body.Bytes(), &response) != nil ||
			response.Data.Valid != sample.valid || (response.Data.Next != nil) != sample.valid {
			t.Fatalf("wrong preview for %q: %d %s", sample.expr, w.Code, w.Body.String())
		}
	}
}
