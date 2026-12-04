package controllers

import (
	models "crawlablite.local/core/models/models/v2"
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDataSourceBindingPreservesSecretsAndRejectsStatusInjection(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("PUT", "/data-sources/id", strings.NewReader(`{"port":"3307","status":"on","encrypted_password":"attacker","_id":"6ac86c418baf0e137dd50cd6"}`))
	c.Request.Header.Set("Content-Type", "application/json")
	old := &models.ResultDataSourceV2{Name: "fixture", Type: "mysql", Host: "192.0.2.32", Port: 3306, Database: "fixture", Username: "writer", EncryptedPassword: "original", Status: "off"}
	d, p, e := bindResultDataSource(c, old)
	if e != nil {
		t.Fatal(e)
	}
	if p != nil || d.EncryptedPassword != "original" || d.Status != "off" || !d.Id.IsZero() || d.Port != 3307 {
		t.Fatal("server-owned fields changed")
	}
	if old.Port != 3306 {
		t.Fatal("original config mutated")
	}
	if sameDataSourceDestination(d, old) {
		t.Fatal("destination changes not detected")
	}
}
