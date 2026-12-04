package controllers

import (
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProjectClearCannotUseLegacyRootDelete(t *testing.T) {
	for _, path := range []string{"", ".", "./", "~", "/", "sub/.."} {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("DELETE", "/spiders/fixture/files", strings.NewReader(`{"path":"`+path+`"}`))
		c.Request.Header.Set("Content-Type", "application/json")
		DeleteBaseFileFile("unused-fixture", c)
		if w.Code != 400 {
			t.Fatalf("legacy root delete accepted: %q: %d", path, w.Code)
		}
	}
}

func TestProjectClearConfirmationPayload(t *testing.T) {
	input, err := parseProjectClearInput(strings.NewReader(`{"confirm_name":"fixture 项目"}`))
	if err != nil || input.ConfirmName != "fixture 项目" {
		t.Fatal(input, err)
	}
	for _, raw := range []string{"", `null`, `[]`, `{}`, `{"confirm_name":null}`, `{"confirm_name":""}`, `{"confirm_name":123}`, `{"confirm_name":"one","confirm_name":"two"}`, `{"confirm_name":"fixture","path":"../another"}`, `{"confirm_name":"fixture"} {}`, `{"confirm_name":"` + strings.Repeat("x", 4096) + `"}`} {
		if _, err := parseProjectClearInput(strings.NewReader(raw)); err == nil {
			t.Fatal("invalid confirmation accepted", raw[:min(80, len(raw))])
		}
	}
}
