package controllers

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"crawlablite.local/core/constants"
	models "crawlablite.local/core/models/models/v2"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestSpiderCatalogDTOSeparatesBrowsingAndManagement(t *testing.T) {
	owner, member, outsider := primitive.NewObjectID(), primitive.NewObjectID(), primitive.NewObjectID()
	s := models.SpiderV2{
		BaseModelV2: models.BaseModelV2[models.SpiderV2]{Id: primitive.NewObjectID(), CreatedBy: owner},
		Name:        "public label", CollaboratorIDs: []primitive.ObjectID{member},
		Cmd: "python -u main.py --limit 10", Param: "private-parameter", ColName: "private-sink",
		Stat: &models.SpiderStatV2{Tasks: 3, Results: 7, LastTask: &models.TaskV2{Param: "private-last-task", Stat: &models.TaskStatV2{StartTs: time.Now()}}},
	}
	for _, actor := range []struct {
		id   primitive.ObjectID
		role string
		can  bool
	}{{owner, "normal", true}, {member, "normal", true}, {outsider, "normal", false}, {outsider, "admin", true}} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Set(constants.UserContextKey, &models.UserV2{BaseModelV2: models.BaseModelV2[models.UserV2]{Id: actor.id}, Role: actor.role})
		raw, err := json.Marshal(spiderCatalogRow(c, s))
		if err != nil {
			t.Fatal(err)
		}
		var row map[string]interface{}
		if err = json.Unmarshal(raw, &row); err != nil || row["can_manage"] != actor.can || row["name"] != s.Name {
			t.Fatalf("bad catalog row: %s / %v", raw, err)
		}
		if row["cmd"] != s.Cmd {
			t.Fatalf("startup command must be visible to all catalog readers: %s", raw)
		}
		if !actor.can && (strings.Contains(string(raw), "private-") || row["param"] != nil) {
			t.Fatalf("catalog leaked private configuration: %s", raw)
		}
		if actor.can && row["param"] != s.Param {
			t.Fatal("manager lost execution settings")
		}
	}
}

func TestSpiderCatalogFilterIntersectsExistingTokenScope(t *testing.T) {
	id := primitive.NewObjectID()
	u := &models.UserV2{BaseModelV2: models.BaseModelV2[models.UserV2]{Id: id}, Role: "normal"}
	for _, scope := range []string{"", "all", "managed", "unmanaged", "invalid"} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest("GET", "/spiders?management="+scope, nil)
		c.Set(constants.UserContextKey, u)
		original := bson.M{"_id": bson.M{"$in": []primitive.ObjectID{primitive.NewObjectID()}}}
		c.Set("resource_query", original)
		err := applySpiderManagementFilter(c)
		if (scope == "invalid") != (err != nil) {
			t.Fatalf("scope %q: %v", scope, err)
		}
		if scope == "managed" || scope == "unmanaged" {
			value, _ := c.Get("resource_query")
			terms := value.(bson.M)["$and"].(bson.A)
			if len(terms) != 2 || terms[0].(bson.M)["_id"] == nil {
				t.Fatal("catalog scope replaced existing token restriction")
			}
		}
	}
}
