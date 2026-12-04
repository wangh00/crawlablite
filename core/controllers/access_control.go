package controllers

import (
	"bytes"
	"crawlablite.local/core/constants"
	"crawlablite.local/core/lifecycle"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/projectsync"
	"crawlablite.local/db/mongo"
	"encoding/json"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	mongo2 "go.mongodb.org/mongo-driver/mongo"
	"io"
	"net/http"
	"strings"
	"unicode"
)

func owns(u *models.UserV2, creator primitive.ObjectID) bool {
	return u != nil && !u.Id.IsZero() && (u.Role == constants.RoleAdmin || (!creator.IsZero() && creator == u.Id))
}

var errOwnership = errors.New("权限不足：成员只能操作自己创建或获授权共同管理的爬虫及其任务和数据")

func requireSpiderManager(c *gin.Context, id primitive.ObjectID) (*models.SpiderV2, error) {
	s, e := service.NewModelServiceV2[models.SpiderV2]().GetByIdContext(c.Request.Context(), id)
	if e != nil {
		return nil, e
	}
	if !canManageSpider(GetUserFromContextV2(c), s) {
		return nil, errOwnership
	}
	return s, nil
}
func accessError(c *gin.Context, e error) {
	code := http.StatusBadRequest
	if errors.Is(e, errNpmBusy) {
		code = http.StatusConflict
	}
	if errors.Is(e, errOwnership) || errors.Is(e, errSharingOwner) {
		code = http.StatusForbidden
	}
	if errors.Is(e, mongo2.ErrNoDocuments) {
		code = http.StatusNotFound
	}
	HandleErrorNoPrint(code, c, e)
}

// Match encoding/json's Unicode simple-fold equivalence, including long-s and
// Kelvin-sign aliases, without quadratic comparisons between request fields.
func canonicalMutationKey(key string) string {
	return strings.Map(func(r rune) rune {
		smallest := r
		for next := unicode.SimpleFold(r); next != r; next = unicode.SimpleFold(next) {
			if next < smallest {
				smallest = next
			}
		}
		return smallest
	}, key)
}

// JSON struct binding is case-insensitive. Reject duplicate aliases before any
// authorization check, so the controller cannot consume a different value.
func uniqueMutationKeys(raw []byte) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	first, e := d.Token()
	if e != nil {
		return e
	}
	if first != json.Delim('{') {
		return errors.New("request body must be an object")
	}
	seen := map[string]bool{}
	for d.More() {
		value, e := d.Token()
		if e != nil {
			return e
		}
		key, ok := value.(string)
		if !ok {
			return errors.New("invalid JSON key")
		}
		normalized := canonicalMutationKey(key)
		if seen[normalized] {
			return errors.New("重复或大小写冲突的请求字段")
		}
		seen[normalized] = true
		var field json.RawMessage
		if e = d.Decode(&field); e != nil {
			return e
		}
	}
	_, e = d.Token()
	return e
}
func mutationBody(c *gin.Context) (map[string]json.RawMessage, error) {
	if v, ok := c.Get("mutation_body"); ok {
		return v.(map[string]json.RawMessage), nil
	}
	b, e := io.ReadAll(io.LimitReader(c.Request.Body, 2*1024*1024+1))
	if e != nil {
		return nil, e
	}
	c.Request.Body = io.NopCloser(bytes.NewReader(b))
	if len(b) > 2*1024*1024 {
		return nil, errors.New("request body exceeds 2 MiB")
	}
	out := map[string]json.RawMessage{}
	if len(b) > 0 {
		if e = uniqueMutationKeys(b); e != nil {
			return nil, e
		}
		if e = json.Unmarshal(b, &out); e != nil {
			return nil, e
		}
	}
	c.Set("mutation_body", out)
	return out, nil
}
func bodyObjectID(p map[string]json.RawMessage, k string) (primitive.ObjectID, error) {
	var id primitive.ObjectID
	var selected json.RawMessage
	found := false
	for key, raw := range p {
		if !strings.EqualFold(key, k) {
			continue
		}
		if found {
			return id, errors.New("重复或大小写冲突的身份字段")
		}
		selected = raw
		found = true
	}
	if found {
		if e := json.Unmarshal(selected, &id); e != nil {
			return id, e
		}
	}
	return id, nil
}

func mutationIDs(c *gin.Context) ([]primitive.ObjectID, error) {
	if value := c.Param("id"); value != "" {
		id, e := primitive.ObjectIDFromHex(value)
		return []primitive.ObjectID{id}, e
	}
	p, e := mutationBody(c)
	if e != nil {
		return nil, e
	}
	var ids []primitive.ObjectID
	if e = json.Unmarshal(p["ids"], &ids); e != nil {
		return nil, e
	}
	if len(ids) == 0 || len(ids) > 100 {
		return nil, errors.New("select 1..100 records")
	}
	seen := map[primitive.ObjectID]bool{}
	for _, id := range ids {
		if id.IsZero() || seen[id] {
			return nil, errors.New("invalid or duplicate record ID")
		}
		seen[id] = true
	}
	return ids, nil
}
func protectPatch(c *gin.Context, kind string) error {
	p, e := mutationBody(c)
	if e != nil {
		return e
	}
	var update map[string]json.RawMessage
	if e = json.Unmarshal(p["update"], &update); e != nil {
		return e
	}
	for k := range update {
		if strings.EqualFold(k, "python_environment_id") {
			return errors.New("请在单个爬虫配置中修改Python环境，不支持批量修改")
		}
		key := strings.ToLower(k)
		if strings.Contains(k, ".") || strings.HasPrefix(k, "$") || key == "_id" || key == "created_by" || key == "created_ts" || key == "password" || key == "token" || key == "collaborator_ids" || key == "sharing_revision" {
			return errors.New("不允许修改身份、创建者或内部字段")
		}
		if kind == "tasks" && k != "priority" {
			return errors.New("任务仅允许修改优先级；请用运行/停止接口修改执行状态")
		}
		if strings.EqualFold(k, "spider_id") {
			id, e := bodyObjectID(update, "spider_id")
			if e != nil {
				return e
			}
			if _, e = requireSpiderManager(c, id); e != nil {
				return e
			}
		}
	}
	return nil
}

// Enforce ownership on every HTTP mutation, not just visible buttons.
func PlatformMutationGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		if e := guardAPIToken(c); e != nil {
			HandleErrorNoPrint(403, c, e)
			return
		}
		// These exact routes operate solely on the signed-in user's ephemeral
		// uploads. They neither mutate crawler resources nor use JSON bodies.
		if isYearbookToolRoute(c) {
			c.Next()
			return
		}
		if c.Request.Method == "GET" || c.Request.Method == "HEAD" || c.Request.Method == "OPTIONS" {
			readPath := strings.TrimPrefix(c.FullPath(), "/api")
			if readPath == "/spiders/:id/files/list" || readPath == "/spiders/:id/files/get" || readPath == "/spiders/:id/files/info" {
				lifecycle.Gate.RLock()
				defer lifecycle.Gate.RUnlock()
			}
			if e := protectMemberReads(c); e != nil {
				accessError(c, e)
				return
			}
			filterAPITokenLists(c)
			path := strings.TrimPrefix(c.FullPath(), "/api")
			u := GetUserFromContextV2(c)
			if strings.HasPrefix(path, "/tokens") && u != nil && u.Role != "admin" {
				if c.Param("id") != "" {
					id, e := primitive.ObjectIDFromHex(c.Param("id"))
					if e != nil {
						accessError(c, e)
						return
					}
					var d struct {
						CreatedBy primitive.ObjectID `bson:"created_by"`
					}
					e = mongo.GetMongoCol("tokens").GetCollection().FindOne(c.Request.Context(), bson.M{"_id": id, "created_by": u.Id}).Decode(&d)
					if e != nil {
						accessError(c, errOwnership)
						return
					}
				} else {
					c.Set("token_owner", u.Id)
				}
			}
			c.Next()
			return
		}
		u := GetUserFromContextV2(c)
		if u == nil || u.Id.IsZero() {
			HandleErrorUnauthorized(c, errors.New("login required"))
			return
		}
		path := strings.TrimPrefix(c.FullPath(), "/api")
		parts := strings.Split(strings.Trim(path, "/"), "/")
		kind := parts[0]
		sharingUpdate := c.Request.Method == "PUT" && kind == "spiders" && len(parts) == 3 && parts[2] == "collaborators"
		if !sharingUpdate && (kind == "spiders" || kind == "tasks" || kind == "schedules" || kind == "export") {
			spiderAccessGate.RLock()
			defer spiderAccessGate.RUnlock()
		}
		// Dispatch/deletion take their own gate. Never recursively acquire RWMutex reads.
		destructive := c.Request.Method == "DELETE" && (kind == "spiders" || kind == "tasks") && (len(parts) <= 2 || strings.Contains(path, "data-items") || strings.Contains(path, "result-table")) || strings.Contains(path, "data-clear")
		projectClear := kind == "spiders" && c.Request.Method == "POST" && len(parts) == 4 && parts[2] == "files" && parts[3] == "clear"
		localSync := kind == "spiders" && len(parts) >= 3 && parts[2] == "local-sync"
		fileMutation := kind == "spiders" && len(parts) >= 3 && parts[2] == "files" && !projectClear && !strings.HasSuffix(path, "/export")
		dispatch := strings.HasSuffix(path, "/run") || strings.HasSuffix(path, "/restart") || kind == "python-environments" || strings.HasSuffix(path, "/python-requirements/install") || strings.HasSuffix(path, "/node-dependencies/install")
		if !destructive && !dispatch && !sharingUpdate && !projectClear && !localSync {
			lifecycle.Gate.RLock()
			defer lifecycle.Gate.RUnlock()
		}
		var e error
		switch kind {
		case "spiders":
			if c.Request.Method == "POST" && len(parts) == 1 {
				p, x := mutationBody(c)
				e = x
				if e == nil {
					for key := range p {
						if strings.EqualFold(key, "collaborator_ids") || strings.EqualFold(key, "sharing_revision") {
							e = errors.New("请在创建爬虫后通过共同管理接口授权")
						}
					}
				}
				if e == nil {
					e = validateMemberSinkBody(c, p)
				}
			} else {
				ids, x := mutationIDs(c)
				e = x
				if e == nil {
					for _, id := range ids {
						if _, e = requireSpiderManager(c, id); e != nil {
							break
						}
					}
				}
				if e == nil && c.Request.Method == "PUT" && len(parts) == 2 {
					p, x := mutationBody(c)
					e = x
					if e == nil {
						e = validateMemberSinkBody(c, p)
					}
				}
			}
		case "tasks", "schedules":
			if c.Request.Method == "POST" && (len(parts) == 1 || path == "/tasks/run") {
				if kind == "tasks" && len(parts) == 1 {
					e = errors.New("请使用运行任务接口")
				} else {
					p, x := mutationBody(c)
					e = x
					if e == nil {
						id, x := bodyObjectID(p, "spider_id")
						e = x
						if e == nil {
							_, e = requireSpiderManager(c, id)
						}
					}
				}
			} else {
				ids, x := mutationIDs(c)
				e = x
				if e == nil {
					for _, id := range ids {
						var sid primitive.ObjectID
						if kind == "tasks" {
							var t *models.TaskV2
							t, e = service.NewModelServiceV2[models.TaskV2]().GetByIdContext(c.Request.Context(), id)
							if e == nil {
								sid = t.SpiderId
							}
						} else {
							var s *models.ScheduleV2
							s, e = service.NewModelServiceV2[models.ScheduleV2]().GetByIdContext(c.Request.Context(), id)
							if e == nil {
								sid = s.SpiderId
							}
						}
						if e != nil {
							break
						}
						if kind != "tasks" || u.Role != "admin" {
							_, e = requireSpiderManager(c, sid)
						}
						if e != nil {
							break
						}
					}
				}
				if e == nil && c.Request.Method == "PUT" {
					p, x := mutationBody(c)
					e = x
					if e == nil && kind == "schedules" {
						id, x := bodyObjectID(p, "spider_id")
						e = x
						if e == nil {
							_, e = requireSpiderManager(c, id)
						}
					}

				}
			}
		case "users":
			if path == "/users/me" && c.Request.Method == "PUT" {
			} else if u.Role != constants.RoleAdmin && strings.HasSuffix(path, "/change-password") {
				id, x := primitive.ObjectIDFromHex(c.Param("id"))
				e = x
				if e == nil && id != u.Id {
					e = errOwnership
				}
			} else if u.Role != constants.RoleAdmin {
				e = errOwnership
			}
		case "data-sources", "projects", "tokens":
			if c.Param("id") != "" || c.Request.Method == "DELETE" || c.Request.Method == "PATCH" {
				ids, x := mutationIDs(c)
				e = x
				if e == nil {
					colName := kind
					if kind == "data-sources" {
						colName = "data_sources"
					}
					for _, id := range ids {
						var d struct {
							CreatedBy primitive.ObjectID `bson:"created_by"`
						}
						e = mongo.GetMongoCol(colName).GetCollection().FindOne(c.Request.Context(), bson.M{"_id": id}).Decode(&d)
						if e != nil {
							break
						}
						if !owns(u, d.CreatedBy) {
							e = errOwnership
							break
						}
					}
				}
			}
		default:
			if kind != "export" && u.Role != constants.RoleAdmin {
				e = errOwnership
			}
		}
		if e == nil && kind == "spiders" && c.Param("id") != "" && !strings.HasSuffix(path, "/node-dependencies/install") {
			id, x := primitive.ObjectIDFromHex(c.Param("id"))
			e = x
			if e == nil {
				e = requireNpmIdle(c.Request.Context(), id)
			}
			if e == nil && fileMutation {
				e = projectsync.CheckReady(viper.GetString("workspace"), id.Hex())
			}
		}
		if e == nil && kind == "spiders" && c.Param("id") == "" && (c.Request.Method == "PATCH" || c.Request.Method == "DELETE") {
			ids, x := mutationIDs(c)
			e = x
			if e == nil {
				for _, id := range ids {
					if e = requireNpmIdle(c.Request.Context(), id); e != nil {
						break
					}
				}
			}
		}
		if e == nil && kind == "users" && (c.Request.Method == "DELETE" || c.Request.Method == "PATCH") {
			ids, x := mutationIDs(c)
			e = x
			if e == nil {
				for _, id := range ids {
					if id == u.Id {
						e = errors.New("不能批量修改或删除当前登录管理员")
						break
					}
				}
			}
		}
		if e == nil && c.Request.Method == "PATCH" {
			e = protectPatch(c, kind)
		}
		if e != nil {
			accessError(c, e)
			return
		}
		c.Next()
	}
}
