package controllers

import (
	"encoding/json"
	"errors"
	"strings"

	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/user"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func contextAccessToken(c *gin.Context) *models.TokenV2 {
	value, ok := c.Get(user.AccessTokenContextKey)
	if !ok {
		return nil
	}
	t, _ := value.(*models.TokenV2)
	return t
}
func tokenHasSpiderBinding(c *gin.Context) bool {
	t := contextAccessToken(c)
	return t != nil && t.Kind == "api" && len(t.SpiderIDs) > 0
}
func tokenAllowsSpider(c *gin.Context, id primitive.ObjectID) bool {
	t := contextAccessToken(c)
	if t == nil || t.Kind != "api" || len(t.SpiderIDs) == 0 {
		return true
	}
	for _, allowed := range t.SpiderIDs {
		if allowed == id {
			return true
		}
	}
	return false
}
func tokenScopeError() error {
	return errors.New("令牌权限不足：请检查权限范围和限定爬虫；账号权限仍同时生效")
}
func guardAPIToken(c *gin.Context) error {
	t := contextAccessToken(c)
	if t == nil || t.Kind == "legacy" {
		return nil
	}
	path := strings.TrimPrefix(c.FullPath(), "/api")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	kind := parts[0]
	method := c.Request.Method
	// An integration credential cannot mint/inspect/reconfigure other credentials.
	if kind == "tokens" || kind == "export" {
		return tokenScopeError()
	}
	if t.Scope == "full" && !tokenHasSpiderBinding(c) {
		return nil
	}
	read := method == "GET" || method == "HEAD"
	if read {
		switch kind {
		case "spiders", "tasks", "schedules", "nodes":
		case "projects":
			if tokenHasSpiderBinding(c) {
				return tokenScopeError()
			}
		case "users":
			if path != "/users/me" {
				return tokenScopeError()
			}
		case "integrations":
			if path != "/integrations/context" && path != "/integrations/skill" && path != "/integrations/project-sync-client" {
				return tokenScopeError()
			}
		default:
			return tokenScopeError()
		}
	} else {
		run := method == "POST" && ((kind == "spiders" && len(parts) == 3 && parts[2] == "run") ||
			path == "/tasks/run" || (kind == "tasks" && len(parts) == 3 && (parts[2] == "restart" || parts[2] == "cancel")))
		if t.Scope == "read" {
			return tokenScopeError()
		}
		if t.Scope == "run" && !run {
			return tokenScopeError()
		}
		if t.Scope == "manage" && kind != "spiders" && kind != "tasks" && kind != "schedules" {
			return tokenScopeError()
		}
	}
	if t.Scope == "run" {
		if e := guardRunCommand(c, path, kind, parts); e != nil {
			return e
		}
	}
	if !tokenHasSpiderBinding(c) {
		return nil
	}
	if kind != "spiders" && kind != "tasks" && kind != "schedules" {
		return nil
	}
	if path == "/tasks/run" {
		body, e := mutationBody(c)
		if e != nil {
			return e
		}
		sid, e := bodyObjectID(body, "spider_id")
		if e != nil {
			return e
		}
		if !tokenAllowsSpider(c, sid) {
			return tokenScopeError()
		}
		return nil
	}
	if read && c.Param("id") == "" {
		return nil
	} // list filter is applied after account ACL
	if !read && method == "POST" && len(parts) == 1 {
		if kind == "spiders" {
			return tokenScopeError()
		} // a new crawler cannot be inside a fixed allowlist
		body, e := mutationBody(c)
		if e != nil {
			return e
		}
		sid, e := bodyObjectID(body, "spider_id")
		if e != nil {
			return e
		}
		if !tokenAllowsSpider(c, sid) {
			return tokenScopeError()
		}
		return nil
	}
	var ids []primitive.ObjectID
	if c.Param("id") != "" {
		id, e := primitive.ObjectIDFromHex(c.Param("id"))
		if e != nil {
			return e
		}
		ids = []primitive.ObjectID{id}
	} else {
		var e error
		ids, e = mutationIDs(c)
		if e != nil {
			return e
		}
	}
	for _, id := range ids {
		sid := id
		if kind == "tasks" {
			row, e := service.NewModelServiceV2[models.TaskV2]().GetByIdContext(c.Request.Context(), id)
			if e != nil {
				return e
			}
			sid = row.SpiderId
		} else if kind == "schedules" {
			row, e := service.NewModelServiceV2[models.ScheduleV2]().GetByIdContext(c.Request.Context(), id)
			if e != nil {
				return e
			}
			sid = row.SpiderId
			if method == "PUT" {
				body, e := mutationBody(c)
				if e != nil {
					return e
				}
				next, e := bodyObjectID(body, "spider_id")
				if e != nil {
					return e
				}
				if !tokenAllowsSpider(c, next) {
					return tokenScopeError()
				}
			}
		}
		if !tokenAllowsSpider(c, sid) {
			return tokenScopeError()
		}
	}
	if method == "PATCH" && kind == "schedules" {
		body, e := mutationBody(c)
		if e != nil {
			return e
		}
		var update map[string]json.RawMessage
		if e = json.Unmarshal(body["update"], &update); e != nil {
			return e
		}
		if _, ok := update["spider_id"]; ok {
			sid, e := bodyObjectID(update, "spider_id")
			if e != nil {
				return e
			}
			if !tokenAllowsSpider(c, sid) {
				return tokenScopeError()
			}
		}
	}
	return nil
}
func filterAPITokenLists(c *gin.Context) {
	t := contextAccessToken(c)
	if !tokenHasSpiderBinding(c) || c.Param("id") != "" {
		return
	}
	path := strings.TrimPrefix(c.FullPath(), "/api")
	field := ""
	if path == "/spiders" {
		field = "_id"
	}
	if path == "/tasks" || path == "/schedules" {
		field = "spider_id"
	}
	if field == "" {
		return
	}
	q := bson.M{field: bson.M{"$in": t.SpiderIDs}}
	if old, ok := c.Get("resource_query"); ok {
		q = bson.M{"$and": bson.A{old, q}}
	}
	c.Set("resource_query", q)
}

// Run-only credentials may supply parameters, not replace an approved program.
func guardRunCommand(c *gin.Context, path, kind string, parts []string) error {
	if c.Request.Method != "POST" || !(path == "/tasks/run" || (kind == "spiders" && len(parts) == 3 && parts[2] == "run")) {
		return nil
	}
	body, e := mutationBody(c)
	if e != nil {
		return e
	}
	command := ""
	for key, raw := range body {
		if strings.EqualFold(key, "cmd") {
			if e = json.Unmarshal(raw, &command); e != nil {
				return e
			}
		}
	}
	if command == "" {
		return nil
	}
	var id primitive.ObjectID
	if kind == "spiders" {
		id, e = primitive.ObjectIDFromHex(c.Param("id"))
	} else {
		id, e = bodyObjectID(body, "spider_id")
	}
	if e != nil {
		return e
	}
	spider, e := service.NewModelServiceV2[models.SpiderV2]().GetByIdContext(c.Request.Context(), id)
	if e != nil {
		return e
	}
	if command != spider.Cmd {
		return errors.New("运行权限不能更改执行命令；请沿用爬虫命令，或使用爬虫管理权限")
	}
	return nil
}
