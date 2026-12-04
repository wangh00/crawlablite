package controllers

import (
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRunPresetRejectsBadInputWithoutDatabase(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct{ path, body string }{{"/spiders/bad/run-presets", `{"presets":[],"revision":0}`}, {"/spiders/111111111111111111111111/run-presets", `{"presets":[]}`}, {"/spiders/111111111111111111111111/run-presets", `{"presets":[],"revision":-1}`}, {"/spiders/111111111111111111111111/run-presets", `{"presets":[{"name":"","args":[]}],"revision":0}`}} {
		r := gin.New()
		r.PUT("/spiders/:id/run-presets", PutSpiderRunPresets)
		w := httptest.NewRecorder()
		req := httptest.NewRequest("PUT", tc.path, strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		if w.Code != 400 {
			t.Fatalf("status=%d %s", w.Code, w.Body.String())
		}
	}
}
func TestResultQuickFilterLiteralTypesAndSafety(t *testing.T) {
	q, e := resultQuickFilter("sku", "eq", `"123456789012345678901234"`, false)
	if e != nil || q["sku"] != "123456789012345678901234" {
		t.Fatal("business id string coerced", q, e)
	}
	for _, tc := range []struct{ f, o, v string }{{"x.y", "eq", "1"}, {"$where", "eq", `"evil"`}, {"x", "unknown", "1"}, {"x", "eq", "{}"}, {"x", "contains", "123"}, {"_tid", "eq", `"bad"`}} {
		if _, e := resultQuickFilter(tc.f, tc.o, tc.v, true); e == nil {
			t.Fatal("unsafe filter", tc)
		}
	}
	if q, e = resultQuickFilter("price", "gt", "12.5", true); e != nil || q == nil {
		t.Fatal(q, e)
	}
}
