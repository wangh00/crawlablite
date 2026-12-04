package controllers

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

func TestTaskProgressRejectsMissingCapabilityBeforeDatabase(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/task-progress/:id", GetTaskProgressCapabilities)
	r.POST("/task-progress/:id", PostTaskProgress)
	for _, header := range []string{"", "Bearer invalid", "Basic user", "Bearer " + strings.Repeat("A", 64)} {
		for _, method := range []string{"GET", "POST"} {
			req := httptest.NewRequest(method, "/task-progress/012345678901234567890123", strings.NewReader(`{}`))
			req.Header.Set("Authorization", header)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != 401 {
				t.Fatal("unauthenticated request reached storage", w.Code)
			}
		}
	}
	viper.Set("grpc.authKey", "fixture-progress-key")
	t.Cleanup(func() { viper.Set("grpc.authKey", "") })
	r.POST("/sync/task-progress/start", SyncAuthorizationMiddleware(), StartTaskProgress)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("POST", "/sync/task-progress/start", strings.NewReader(`{}`)))
	if w.Code != 401 {
		t.Fatal("ordinary caller bootstrapped a task", w.Code)
	}
}
