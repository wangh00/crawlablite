package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"crawlablite.local/core/constants"
	"crawlablite.local/core/entity"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/taskprogress"
	"crawlablite.local/core/utils"
	db "crawlablite.local/db/mongo"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// An opt-in read DTO, never a persisted model or a worker credential transport.
type taskPanelRow struct {
	models.TaskV2
	Progress *taskprogress.View `json:"progress,omitempty"`
}

type taskPanelProgressRow struct {
	ID       primitive.ObjectID `bson:"_id"`
	Status   string             `bson:"status"`
	Claimed  bool               `bson:"execution_claimed"`
	Progress bson.RawValue      `bson:"task_progress"`
}

func taskPanelView(raw bson.RawValue, status string, now time.Time) taskprogress.View {
	var state taskprogress.State
	var value *taskprogress.State
	if document, ok := raw.DocumentOK(); ok && bson.Unmarshal(document, &state) == nil {
		value = &state
	}
	return taskprogress.Present(value, status, now)
}

// Only IDs from an already authorized page are projected. One query per page,
// with no session, token hash, rate anchor or unbounded raw state in the DTO.
func taskPanelProgress(ctx context.Context, tasks []models.TaskV2) ([]taskPanelRow, error) {
	rows := make([]taskPanelRow, len(tasks))
	ids := make([]primitive.ObjectID, len(tasks))
	for i, task := range tasks {
		rows[i].TaskV2 = task
		ids[i] = task.Id
	}
	if len(ids) == 0 {
		return rows, nil
	}
	cursor, err := progressCollection().Find(ctx, bson.M{"_id": bson.M{"$in": ids}}, options.Find().SetProjection(bson.M{"status": 1, "execution_claimed": 1, "task_progress": 1}).SetMaxTime(2*time.Second))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	byID := map[primitive.ObjectID]taskPanelProgressRow{}
	for cursor.Next(ctx) {
		var row taskPanelProgressRow
		if err = cursor.Decode(&row); err != nil {
			return nil, err
		}
		byID[row.ID] = row
	}
	if err = cursor.Err(); err != nil {
		return nil, err
	}
	now := time.Now()
	for i, task := range tasks {
		row, ok := byID[task.Id]
		if !ok {
			row.Status = task.Status
		}
		view := taskPanelView(row.Progress, row.Status, now)
		rows[i].Progress = &view
		if ok {
			rows[i].Status = row.Status
			rows[i].ExecutionClaimed = row.Claimed
		}
	}
	return rows, nil
}

func respondTaskPanelDetail(c *gin.Context, task *models.TaskV2) {
	if c.Query("progress") != "true" {
		HandleSuccessWithData(c, task)
		return
	}
	c.Header("Cache-Control", "no-store")
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	rows, err := taskPanelProgress(ctx, []models.TaskV2{*task})
	if err != nil {
		progressFailure(c, 503, "task progress read unavailable")
		return
	}
	HandleSuccessWithData(c, rows[0])
}

func taskPanelQueries(c *gin.Context) (bson.M, bson.M, error) {
	var filter *entity.Filter
	if raw := c.Query("conditions"); raw != "" {
		var conditions []*entity.Condition
		if len(raw) > 16384 || json.Unmarshal([]byte(raw), &conditions) != nil || len(conditions) > 64 {
			return nil, nil, errors.New("invalid task filters")
		}
		for _, cond := range conditions {
			if cond == nil || cond.Key == "" || len(cond.Key) > 128 || strings.HasPrefix(cond.Key, "$") {
				return nil, nil, errors.New("invalid task filter")
			}
		}
		var err error
		filter, err = GetFilter(c)
		if err != nil {
			return nil, nil, err
		}
	} else {
		filter = &entity.Filter{}
	}
	query, err := utils.FilterToQuery(filter)
	if err != nil {
		return nil, nil, err
	}
	summaryFilter := &entity.Filter{}
	for _, cond := range filter.Conditions {
		if cond.Key != "status" {
			summaryFilter.Conditions = append(summaryFilter.Conditions, cond)
		}
	}
	summary, err := utils.FilterToQuery(summaryFilter)
	if err != nil {
		return nil, nil, err
	}
	guard := func(q bson.M) bson.M {
		if q == nil {
			q = bson.M{}
		}
		if access, ok := c.Get("resource_query"); ok {
			return bson.M{"$and": []bson.M{q, access.(bson.M)}}
		}
		return q
	}
	return guard(query), guard(summary), nil
}

func taskPanelCounts(ctx context.Context, query bson.M) (map[string]int64, error) {
	cursor, err := progressCollection().Aggregate(ctx, []bson.M{{"$match": query}, {"$group": bson.M{"_id": bson.M{"$cond": []any{bson.M{"$in": []any{"$status", []string{"pending", "running", "finished", "error", "cancelled", "abnormal"}}}, "$status", "other"}}, "count": bson.M{"$sum": 1}}}}, options.Aggregate().SetMaxTime(2*time.Second))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	counts := map[string]int64{"all": 0, "pending": 0, "running": 0, "finished": 0, "error": 0, "cancelled": 0, "abnormal": 0, "other": 0}
	for cursor.Next(ctx) {
		var row struct {
			Status interface{} `bson:"_id"`
			Count  int64       `bson:"count"`
		}
		if err = cursor.Decode(&row); err != nil {
			return nil, err
		}
		key, _ := row.Status.(string)
		if _, ok := counts[key]; !ok || key == "all" {
			key = "other"
		}
		counts[key] += row.Count
		counts["all"] += row.Count
	}
	return counts, cursor.Err()
}

func getTaskPanelList(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	page, size := 1, 10
	var err error
	if c.Query("page") != "" {
		page, err = strconv.Atoi(c.Query("page"))
	}
	if err != nil || page < 1 || page > 1000000 {
		HandleErrorBadRequest(c, errors.New("invalid task page"))
		return
	}
	if c.Query("size") != "" {
		size, err = strconv.Atoi(c.Query("size"))
	}
	if err != nil || size < 1 || size > 200 || MustGetFilterAll(c) {
		HandleErrorBadRequest(c, errors.New("task page size must be between 1 and 200"))
		return
	}
	query, summary, err := taskPanelQueries(c)
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	svc := service.NewModelServiceV2[models.TaskV2]()
	tasks, err := svc.GetManyContext(ctx, query, &db.FindOptions{Sort: MustGetSortOption(c), Skip: size * (page - 1), Limit: size})
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	total, err := progressCollection().CountDocuments(ctx, query, options.Count().SetMaxTime(2*time.Second))
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	taskIDs, spiderIDs := []primitive.ObjectID{}, []primitive.ObjectID{}
	for _, task := range tasks {
		taskIDs = append(taskIDs, task.Id)
		spiderIDs = append(spiderIDs, task.SpiderId)
	}
	if len(tasks) > 0 {
		stats, e := service.NewModelServiceV2[models.TaskStatV2]().GetManyContext(ctx, bson.M{"_id": bson.M{"$in": taskIDs}}, nil)
		if e != nil {
			HandleErrorInternalServerError(c, e)
			return
		}
		spiders, e := service.NewModelServiceV2[models.SpiderV2]().GetManyContext(ctx, bson.M{"_id": bson.M{"$in": spiderIDs}}, nil)
		if e != nil {
			HandleErrorInternalServerError(c, e)
			return
		}
		statByID := map[primitive.ObjectID]*models.TaskStatV2{}
		for i := range stats {
			statByID[stats[i].Id] = &stats[i]
		}
		spiderByID := map[primitive.ObjectID]*models.SpiderV2{}
		for i := range spiders {
			spiderByID[spiders[i].Id] = &spiders[i]
		}
		user := GetUserFromContextV2(c)
		for i := range tasks {
			task := &tasks[i]
			task.Stat = statByID[task.Id]
			task.Spider = spiderByID[task.SpiderId]
			can := user != nil && user.Role == "admin" || canManageSpider(user, task.Spider)
			task.CanManage = &can
		}
	}
	response := gin.H{"status": constants.HttpResponseStatusOk, "message": constants.HttpResponseMessageSuccess, "data": tasks, "total": total}
	if c.Query("progress") == "true" {
		rows, e := taskPanelProgress(ctx, tasks)
		if e != nil {
			progressFailure(c, 503, "task progress read unavailable")
			return
		}
		response["data"] = rows
		response["progress_schema_version"] = 1
	}
	if c.Query("summary") == "true" {
		counts, e := taskPanelCounts(ctx, summary)
		if e != nil {
			response["summary_error"] = "task summary read unavailable"
		} else {
			response["status_counts"] = counts
			response["summary_scope"] = "filters_without_status"
		}
	}
	c.AbortWithStatusJSON(http.StatusOK, response)
}
