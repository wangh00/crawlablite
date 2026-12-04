package controllers

import (
	"context"
	"crawlablite.local/core/lifecycle"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/resultsink"
	"errors"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"net/http"
	"time"
)

type resultDeleteScope struct {
	Sink     *models.ResultSinkSnapshot
	Tid      primitive.ObjectID
	SpiderID primitive.ObjectID
	Allowed  []primitive.ObjectID
	Refs     []sinkReference
	Shared   []models.SpiderV2
	Owner    bool
	Whole    bool
	Reason   string
}

func loadDeleteScope(c *gin.Context, task bool) (*resultDeleteScope, error) {
	sink, tid, e := resolveResultSink(c, task)
	if e != nil {
		return nil, e
	}
	sid, e := primitive.ObjectIDFromHex(c.Param("id"))
	if e != nil {
		return nil, e
	}
	if task {
		t, e := service.NewModelServiceV2[models.TaskV2]().GetByIdContext(c.Request.Context(), sid)
		if e != nil {
			return nil, e
		}
		sid = t.SpiderId
	}
	s, e := service.NewModelServiceV2[models.SpiderV2]().GetByIdContext(c.Request.Context(), sid)
	if e != nil {
		return nil, e
	}
	refs, shared, e := sinkReferences(c.Request.Context(), sink)
	if e != nil {
		return nil, e
	}
	u := GetUserFromContextV2(c)
	scope := &resultDeleteScope{Sink: sink, Tid: tid, SpiderID: sid, Refs: refs, Shared: shared, Owner: canManageSpider(u, s), Whole: true, Allowed: []primitive.ObjectID{}}
	for _, r := range refs {
		if r.Task.SpiderId == sid && (tid.IsZero() || r.Task.Id == tid) {
			scope.Allowed = append(scope.Allowed, r.Task.Id)
		}
		if r.Spider == nil && (u == nil || u.Role != "admin") || r.Spider != nil && !canManageSpider(u, r.Spider) {
			scope.Whole = false
		}
	}
	for _, r := range shared {
		if !canManageSpider(u, &r) {
			scope.Whole = false
		}
	}
	if !scope.Owner {
		scope.Reason = errOwnership.Error()
		scope.Whole = false
	} else {
		tasks := []models.TaskV2{}
		for _, r := range refs {
			tasks = append(tasks, r.Task)
		}
		if e = checkTasksIdle(c.Request.Context(), tasks); e != nil {
			scope.Reason = e.Error()
			scope.Whole = false
		}
	}
	if tokenHasSpiderBinding(c) {
		scope.Whole = false
	}
	if !tid.IsZero() {
		scope.Whole = false
	}
	return scope, nil
}
func GetResultDeletePolicy(task bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		scope, e := loadDeleteScope(c, task)
		if e != nil {
			accessError(c, e)
			return
		}
		typ := "mongodb"
		if !scope.Sink.DataSourceId.IsZero() {
			ds, e := service.NewModelServiceV2[models.ResultDataSourceV2]().GetByIdContext(c.Request.Context(), scope.Sink.DataSourceId)
			if e != nil {
				accessError(c, e)
				return
			}
			typ = ds.Type
		}
		allowed := []string{}
		for _, id := range scope.Allowed {
			allowed = append(allowed, id.Hex())
		}
		HandleSuccessWithData(c, gin.H{"can_delete": scope.Owner && scope.Reason == "", "can_clear": scope.Owner && scope.Reason == "" && (task || scope.Whole), "can_drop": scope.Owner && scope.Reason == "" && !task && scope.Whole, "reason": scope.Reason, "table": scope.Sink.ColName, "type": typ, "shared_spiders": len(scope.Shared), "allowed_task_ids": allowed, "whole_reason": "共用结果表时需具有所有关联爬虫的管理权限才能整表操作；无法确定归属的旧数据仅管理员可清理"})
	}
}
func mutateResults(task bool, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		lifecycle.Gate.Lock()
		defer lifecycle.Gate.Unlock()
		scope, e := loadDeleteScope(c, task)
		if e != nil {
			accessError(c, e)
			return
		}
		if !scope.Owner {
			accessError(c, errOwnership)
			return
		}
		if scope.Reason != "" {
			HandleErrorNoPrint(http.StatusConflict, c, errors.New(scope.Reason))
			return
		}
		var p struct {
			IDs     []string `json:"ids"`
			Confirm string   `json:"confirm"`
		}
		if c.Param("item_id") != "" {
			p.IDs = []string{c.Param("item_id")}
		} else if e = c.ShouldBindJSON(&p); e != nil {
			accessError(c, e)
			return
		}
		if action == "rows" && (len(p.IDs) == 0 || len(p.IDs) > 500) {
			accessError(c, errors.New("请选择 1..500 条记录；空列表不会清空结果"))
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 45*time.Second)
		defer cancel()
		tids := scope.Allowed
		if action != "rows" {
			expected := scope.Sink.ColName
			if task {
				expected = scope.Tid.Hex()
			}
			if p.Confirm != expected {
				accessError(c, errors.New("请输入准确的任务 ID 或结果表名确认删除"))
				return
			}
			if !task {
				if e = validateWholeResultDelete(ctx, GetUserFromContextV2(c), scope); e != nil {
					deletionError(c, e)
					return
				}
				tids = nil
			}
		}
		var n int64
		warning := ""
		if action == "drop" {
			n, warning, e = dropResultScope(ctx, scope)
		} else {
			n, e = resultsink.DeleteResults(ctx, scope.Sink, tids, p.IDs)
		}
		if e != nil {
			HandleErrorNoPrint(http.StatusConflict, c, e)
			return
		}
		if action != "drop" {
			if e = refreshDeletedResultCounts(ctx, scope.Refs); e != nil {
				warning = "数据操作已完成，部分统计校准失败；请刷新或稍后校准，不要重复删除"
			}
		}
		HandleSuccessWithData(c, gin.H{"deleted_count": n, "table_removed": action == "drop", "stats_warning": warning, "sink_binding_retained": true})
	}
}
