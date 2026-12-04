package controllers

import (
	"crawlablite.local/core/constants"
	"crawlablite.local/core/entity"
	"crawlablite.local/core/interfaces"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"errors"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"strings"
)

func ownedSpiderIDs(c *gin.Context) ([]primitive.ObjectID, error) {
	u := GetUserFromContextV2(c)
	spiders, e := service.NewModelServiceV2[models.SpiderV2]().GetManyContext(c.Request.Context(), spiderAccessQuery(u), nil)
	ids := []primitive.ObjectID{}
	for _, s := range spiders {
		ids = append(ids, s.Id)
	}
	return ids, e
}
func constrainMemberExport(c *gin.Context, target string, f *entity.Filter) (*entity.Filter, error) {
	u := GetUserFromContextV2(c)
	if u.Role == "admin" {
		return f, nil
	}
	if f == nil {
		f = &entity.Filter{}
	}
	var condition *entity.Condition
	switch target {
	case "spiders":
		ids, e := ownedSpiderIDs(c)
		if e != nil {
			return nil, e
		}
		condition = &entity.Condition{Key: "_id", Op: constants.FilterOpIn, Value: ids}
	case "projects", "tokens":
		condition = &entity.Condition{Key: "created_by", Op: constants.FilterOpEqual, Value: u.Id}
	case "tasks", "schedules":
		ids, e := ownedSpiderIDs(c)
		if e != nil {
			return nil, e
		}
		condition = &entity.Condition{Key: "spider_id", Op: constants.FilterOpIn, Value: ids}
	default:
		spiders, e := service.NewModelServiceV2[models.SpiderV2]().GetManyContext(c.Request.Context(), bson.M{"$and": []bson.M{spiderAccessQuery(u), {"col_name": target, "data_source_id": bson.M{"$in": []primitive.ObjectID{primitive.NilObjectID}}}}}, nil)
		if e != nil {
			return nil, e
		}
		if len(spiders) == 0 {
			return nil, errOwnership
		}
		ids := []primitive.ObjectID{}
		for _, s := range spiders {
			ids = append(ids, s.Id)
		}
		tasks, e := service.NewModelServiceV2[models.TaskV2]().GetManyContext(c.Request.Context(), bson.M{"spider_id": bson.M{"$in": ids}}, nil)
		if e != nil {
			return nil, e
		}
		tids := []primitive.ObjectID{}
		for _, t := range tasks {
			tids = append(tids, t.Id)
		}
		condition = &entity.Condition{Key: "_tid", Op: constants.FilterOpIn, Value: tids}
	}
	f.IsOr = false
	f.Conditions = append(f.Conditions, condition)
	return f, nil
}
func canReadExport(c *gin.Context, exp interfaces.Export) bool {
	e, ok := exp.(*entity.Export)
	if !ok {
		accessError(c, errors.New("invalid export"))
		return false
	}
	if !owns(GetUserFromContextV2(c), e.CreatedBy) {
		accessError(c, errOwnership)
		return false
	}
	return true
}
func protectMemberReads(c *gin.Context) error {
	u := GetUserFromContextV2(c)
	if u == nil || u.Role == "admin" {
		return nil
	}
	path := strings.TrimPrefix(c.FullPath(), "/api")
	parts := stringsSplitPath(path)
	kind := parts[0]
	if kind == "spiders" {
		if c.Param("id") != "" {
			// Signed-in UI users may inspect the public management roster only.
			// Source, settings, tasks, logs, results and token ACLs stay private.
			if path == "/spiders/:id/collaborators" && contextAccessToken(c) == nil {
				return nil
			}
			id, e := primitive.ObjectIDFromHex(c.Param("id"))
			if e != nil {
				return e
			}
			_, e = requireSpiderManager(c, id)
			return e
		}
		if contextAccessToken(c) != nil {
			c.Set("resource_query", spiderAccessQuery(u))
		}
	} else if kind == "tasks" || kind == "schedules" {
		if c.Param("id") != "" {
			id, e := primitive.ObjectIDFromHex(c.Param("id"))
			if e != nil {
				return e
			}
			var sid primitive.ObjectID
			if kind == "tasks" {
				t, e := service.NewModelServiceV2[models.TaskV2]().GetByIdContext(c.Request.Context(), id)
				if e != nil {
					return e
				}
				sid = t.SpiderId
			} else {
				s, e := service.NewModelServiceV2[models.ScheduleV2]().GetByIdContext(c.Request.Context(), id)
				if e != nil {
					return e
				}
				sid = s.SpiderId
			}
			_, e = requireSpiderManager(c, sid)
			return e
		}
		ids, e := ownedSpiderIDs(c)
		if e != nil {
			return e
		}
		c.Set("resource_query", bson.M{"spider_id": bson.M{"$in": ids}})
	} else if kind == "users" && path != "/users/me" || kind == "environments" || kind == "env" || kind == "data" || kind == "results" {
		return errOwnership
	} else if kind == "filters" {
		col := c.Param("col")
		if col != "spiders" && col != "projects" && col != "tasks" && col != "schedules" && col != "nodes" {
			return errOwnership
		}
		allowed := map[string]bool{"": true, "_id": true, "name": true, "status": true, "priority": true, "spider_id": true, "node_id": true, "project_id": true, "mode": true}
		if !allowed[c.Param("value")] || !allowed[c.Param("label")] {
			return errOwnership
		}
		if col == "spiders" {
			c.Set("resource_query", spiderAccessQuery(u))
		} else if col == "projects" && contextAccessToken(c) != nil {
			c.Set("resource_query", bson.M{"created_by": u.Id})
		} else if col == "tasks" || col == "schedules" {
			ids, e := ownedSpiderIDs(c)
			if e != nil {
				return e
			}
			c.Set("resource_query", bson.M{"spider_id": bson.M{"$in": ids}})
		}
	}
	return nil
}

func stringsSplitPath(value string) []string {
	return strings.Split(strings.Trim(strings.TrimPrefix(value, "/api"), "/"), "/")
}
