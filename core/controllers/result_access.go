package controllers

import (
	"context"
	"crawlablite.local/core/constants"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/resultsink"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"strings"
)

func sinkKey(ctx context.Context, s *models.ResultSinkSnapshot) (string, error) {
	if e := resultsink.ValidateSnapshot(ctx, s); e != nil {
		return "", e
	}
	if s.DataSourceId.IsZero() {
		return "mongo:" + s.ColName, nil
	}
	ds, e := service.NewModelServiceV2[models.ResultDataSourceV2]().GetByIdContext(ctx, s.DataSourceId)
	if e != nil {
		return "", e
	}
	return strings.Join([]string{ds.Type, strings.ToLower(ds.Host), resultsink.Address(ds), ds.Database, ds.Schema, s.ColName}, "|"), nil
}

type sinkReference struct {
	Task   models.TaskV2
	Spider *models.SpiderV2
}

func sinkReferences(ctx context.Context, sink *models.ResultSinkSnapshot) ([]sinkReference, []models.SpiderV2, error) {
	key, e := sinkKey(ctx, sink)
	if e != nil {
		return nil, nil, e
	}
	sameCache := map[string]bool{}
	same := func(candidate *models.ResultSinkSnapshot) (bool, error) {
		if candidate == nil || !strings.EqualFold(candidate.ColName, sink.ColName) {
			return false, nil
		}
		cached := candidate.DataSourceId.Hex() + ":" + candidate.ColName
		if match, ok := sameCache[cached]; ok {
			return match, nil
		}
		value, x := sinkKey(ctx, candidate)
		if x != nil {
			return false, x
		}
		match := value == key
		if !match && !candidate.DataSourceId.IsZero() && !sink.DataSourceId.IsZero() {
			match, x = resultsink.SamePhysicalSQLTarget(ctx, sink, candidate)
			if x != nil {
				return false, x
			}
		}
		sameCache[cached] = match
		return match, nil
	}
	spiders, e := service.NewModelServiceV2[models.SpiderV2]().GetManyContext(ctx, bson.M{}, nil)
	if e != nil {
		return nil, nil, e
	}
	byID := map[primitive.ObjectID]*models.SpiderV2{}
	shared := []models.SpiderV2{}
	for i := range spiders {
		s := &spiders[i]
		byID[s.Id] = s
		match, x := same(resultsink.SpiderSnapshot(s))
		if x != nil {
			return nil, nil, x
		}
		if match {
			shared = append(shared, *s)
		}
	}
	// Consider historical snapshots even when current crawler targets changed.
	tasks, e := service.NewModelServiceV2[models.TaskV2]().GetManyContext(ctx, bson.M{}, nil)
	if e != nil {
		return nil, nil, e
	}
	refs := []sinkReference{}
	for _, t := range tasks {
		s := byID[t.SpiderId]
		target := t.ResultSink
		if target == nil && s != nil {
			target = resultsink.SpiderSnapshot(s)
		}
		if target == nil {
			continue
		}
		match, x := same(target)
		if x != nil {
			return nil, nil, x
		}
		if match {
			refs = append(refs, sinkReference{t, s})
		}
	}
	return refs, shared, nil
}
func validateMemberTarget(c *gin.Context, sink *models.ResultSinkSnapshot) error {
	if e := resultsink.ValidateSnapshot(c.Request.Context(), sink); e != nil {
		return e
	}
	u := GetUserFromContextV2(c)
	if u != nil && u.Role == constants.RoleAdmin {
		return nil
	}
	refs, shared, e := sinkReferences(c.Request.Context(), sink)
	if e != nil {
		return e
	}
	for _, s := range shared {
		if !canManageSpider(u, &s) {
			return fmt.Errorf("%w：不能绑定其他成员正在使用的结果表", errOwnership)
		}
	}
	for _, r := range refs {
		if r.Spider == nil || !canManageSpider(u, r.Spider) {
			return fmt.Errorf("%w：不能绑定包含其他成员历史任务的结果表", errOwnership)
		}
	}
	return nil
}
func validateMemberSinkBody(c *gin.Context, p map[string]json.RawMessage) error {
	var name string
	if v, ok := p["col_name"]; ok {
		if e := json.Unmarshal(v, &name); e != nil {
			return e
		}
	}
	if name == "" {
		return nil
	}
	ds, e := bodyObjectID(p, "data_source_id")
	if e != nil {
		return e
	}
	return validateMemberTarget(c, &models.ResultSinkSnapshot{DataSourceId: ds, ColName: name})
}
func activeTask(t models.TaskV2) bool {
	return t.Status == constants.TaskStatusPending || t.Status == constants.TaskStatusRunning || t.ExecutionClaimed
}

var errActiveTasks = errors.New("请先停止正在运行的任务（包括准备中/停止中），并取消已经排队的任务，再执行删除；尚未触发的定时计划不会阻止删除")

func checkTasksIdle(ctx context.Context, tasks []models.TaskV2) error {
	for _, t := range tasks {
		if activeTask(t) {
			return errActiveTasks
		}
		if t.Status == constants.TaskStatusCancelled && t.Pid > 0 {
			st, e := service.NewModelServiceV2[models.TaskStatV2]().GetByIdContext(ctx, t.Id)
			if e != nil || st.EndTs.IsZero() {
				return errActiveTasks
			}
		}
	}
	return nil
}

// Constrain spider-level result reads to this spider's historical tasks for members.
func memberResultFilter(c *gin.Context, tid primitive.ObjectID, q bson.M) (bson.M, error) {
	u := GetUserFromContextV2(c)
	if u == nil || (u.Role == "admin" && !tokenHasSpiderBinding(c)) || !tid.IsZero() {
		return q, nil
	}
	sid, e := primitive.ObjectIDFromHex(c.Param("id"))
	if e != nil {
		return nil, e
	}
	tasks, e := service.NewModelServiceV2[models.TaskV2]().GetManyContext(c.Request.Context(), bson.M{"spider_id": sid}, nil)
	if e != nil {
		return nil, e
	}
	if len(tasks) > 10000 {
		return nil, errors.New("任务数超过权限查询上限，请使用具体任务的数据页")
	}
	ids := []primitive.ObjectID{}
	for _, t := range tasks {
		ids = append(ids, t.Id)
	}
	if q == nil {
		q = bson.M{}
	}
	return bson.M{"$and": []bson.M{q}, "_tid": bson.M{"$in": ids}}, nil
}
func memberCanReadResult(c *gin.Context, tid primitive.ObjectID, row bson.M) error {
	u := GetUserFromContextV2(c)
	if u == nil || (u.Role == "admin" && !tokenHasSpiderBinding(c)) || !tid.IsZero() {
		return nil
	}
	var id primitive.ObjectID
	switch v := row["_tid"].(type) {
	case primitive.ObjectID:
		id = v
	case string:
		var e error
		id, e = primitive.ObjectIDFromHex(v)
		if e != nil {
			return errOwnership
		}
	default:
		return errOwnership
	}
	t, e := service.NewModelServiceV2[models.TaskV2]().GetByIdContext(c.Request.Context(), id)
	if e != nil {
		return errOwnership
	}
	sid, e := primitive.ObjectIDFromHex(c.Param("id"))
	if e != nil || t.SpiderId != sid {
		return errOwnership
	}
	return nil
}
