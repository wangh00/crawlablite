package controllers

import (
	"context"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/resultsink"
	"crawlablite.local/core/task/stats"
	"errors"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

func resolveResultSink(c *gin.Context, taskScope bool) (*models.ResultSinkSnapshot, primitive.ObjectID, error) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		return nil, id, err
	}
	if !taskScope {
		spider, e := service.NewModelServiceV2[models.SpiderV2]().GetByIdContext(c.Request.Context(), id)
		if e != nil {
			return nil, id, e
		}
		return resultsink.SpiderSnapshot(spider), primitive.NilObjectID, nil
	}
	task, err := service.NewModelServiceV2[models.TaskV2]().GetByIdContext(c.Request.Context(), id)
	if err != nil {
		return nil, id, err
	}
	if task.ResultSink != nil {
		return task.ResultSink, id, nil
	}
	spider, err := service.NewModelServiceV2[models.SpiderV2]().GetByIdContext(c.Request.Context(), task.SpiderId)
	if err != nil {
		return nil, id, err
	}
	return resultsink.SpiderSnapshot(spider), id, nil
}
func GetTaskResultPolicy(c *gin.Context) {
	sink, _, err := resolveResultSink(c, true)
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 6*time.Second)
	defer cancel()
	policy, err := resultsink.Policy(ctx, sink)
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	HandleSuccessWithData(c, policy)
}
func PostTaskResultSync(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	count, err := stats.ReconcileSQLTask(ctx, id)
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	HandleSuccessWithData(c, gin.H{"result_count": count, "source": "sql"})
}
func resultCursor(c *gin.Context, taskScope bool) {
	sink, tid, err := resolveResultSink(c, taskScope)
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	p, err := GetPagination(c)
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	if p.Size == 0 {
		p.Size = 100
	}
	if p.Size < 1 || p.Size > 1000 {
		HandleErrorBadRequest(c, errors.New("size must be 1..1000"))
		return
	}
	filter := bson.M{}
	if c.Query("conditions") != "" {
		filter, err = GetFilterQuery(c)
		if err != nil {
			HandleErrorBadRequest(c, err)
			return
		}
	}
	quick, err := resultQuickFilter(c.Query("search_field"), c.Query("search_op"), c.Query("search_value"), !sink.DataSourceId.IsZero())
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	if len(quick) > 0 {
		filter = bson.M{"$and": []bson.M{filter, quick}}
	}
	filter, err = memberResultFilter(c, tid, filter)
	if err != nil {
		accessError(c, err)
		return
	}
	out, err := resultsink.QueryCursor(c.Request.Context(), sink, tid, filter, c.Query("before_id"), p.Size)
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	if c.Query("summary") == "1" {
		rows, fields := resultsink.SummarizeRows(out.Data, 180)
		c.JSON(200, gin.H{"status": "ok", "message": "success", "data": rows, "has_more": out.HasMore, "next_cursor": out.NextCursor, "summary_fields": fields, "preview": true})
		return
	}
	// An explicit opt-in text preview. The original /data endpoint remains complete.
	preview := c.Query("preview") == "1"
	if preview {
		out.Data = resultsink.PreviewRows(out.Data, 500)
	}
	c.JSON(200, gin.H{"status": "ok", "message": "success", "data": out.Data, "has_more": out.HasMore, "next_cursor": out.NextCursor, "preview": preview})
}
func GetTaskDataCursor(c *gin.Context)   { resultCursor(c, true) }
func GetSpiderDataCursor(c *gin.Context) { resultCursor(c, false) }
