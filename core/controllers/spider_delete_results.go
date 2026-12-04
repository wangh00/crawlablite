package controllers

import (
	"context"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/resultsink"
	"crawlablite.local/db/mongo"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

type spiderDeleteOptions struct {
	DeleteResultTable  bool                `json:"delete_result_table"`
	ConfirmTable       string              `json:"confirm_table"`
	ResultDataSourceID *primitive.ObjectID `json:"result_data_source_id"`
}

func getSpiderDeleteOptions(c *gin.Context, ids []primitive.ObjectID) (spiderDeleteOptions, error) {
	var options spiderDeleteOptions
	body, e := mutationBody(c)
	if e != nil {
		return options, e
	}
	for key, target := range map[string]interface{}{"delete_result_table": &options.DeleteResultTable, "confirm_table": &options.ConfirmTable, "result_data_source_id": &options.ResultDataSourceID} {
		if raw, ok := body[key]; ok {
			if e = json.Unmarshal(raw, target); e != nil {
				return options, errors.New("删除选项格式不正确")
			}
		}
	}
	if options.DeleteResultTable && (len(ids) != 1 || c.Param("id") == "") {
		return options, errors.New("同时删除结果表仅支持单个爬虫，请逐个确认；批量删除默认保留结果")
	}
	return options, nil
}

// Identical whole-table ownership rules for standalone maintenance and cascade deletion.
func validateWholeResultDelete(ctx context.Context, u *models.UserV2, scope *resultDeleteScope) error {
	if !scope.Owner || !scope.Whole {
		return errOwnership
	}
	if scope.Reason != "" {
		return errActiveTasks
	}
	if u == nil {
		return errOwnership
	}
	if u.Role != "admin" {
		owned := []primitive.ObjectID{}
		for _, r := range scope.Refs {
			owned = append(owned, r.Task.Id)
		}
		n, e := resultsink.UnownedResults(ctx, scope.Sink, owned)
		if e != nil {
			return e
		}
		if n > 0 {
			return fmt.Errorf("%w：结果表包含无法确认归属的数据，整表操作仅管理员可执行", errOwnership)
		}
	}
	return nil
}
func dropResultScope(ctx context.Context, scope *resultDeleteScope) (int64, string, error) {
	n, e := resultsink.DropResultTable(ctx, scope.Sink)
	if e != nil {
		return 0, "", e
	}
	warning := ""
	ids := []primitive.ObjectID{}
	for _, r := range scope.Refs {
		ids = append(ids, r.Task.Id)
	}
	if len(ids) > 0 {
		if _, e = mongo.GetMongoCol("tasks").GetCollection().UpdateMany(ctx, bson.M{"_id": bson.M{"$in": ids}}, bson.M{"$set": bson.M{"result_table_deleted_ts": time.Now().UTC()}}); e != nil {
			warning = "表已删除，部分统计标记待修复；不要重复删除"
		}
	}
	if e = refreshDeletedResultCounts(ctx, scope.Refs); e != nil {
		warning = "数据表已删除，部分统计校准失败；请刷新或稍后校准，不要重复删除"
	}
	return n, warning, nil
}
func spiderDeleteTablePolicy(c *gin.Context) gin.H {
	result := gin.H{"can_drop": false, "name": "", "data_source_id": primitive.NilObjectID.Hex(), "reason": "未配置结果表", "affected_spiders": 0, "historical_tables_retained": true}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	copy := c.Copy()
	copy.Request = c.Request.WithContext(ctx)
	scope, e := loadDeleteScope(copy, false)
	if e != nil {
		result["reason"] = "无法确认结果表删除条件：" + e.Error()
		return result
	}
	result["name"] = scope.Sink.ColName
	result["data_source_id"] = scope.Sink.DataSourceId.Hex()
	affected := map[primitive.ObjectID]bool{}
	for _, s := range scope.Shared {
		affected[s.Id] = true
	}
	for _, r := range scope.Refs {
		affected[r.Task.SpiderId] = true
	}
	result["affected_spiders"] = len(affected)
	if scope.Reason != "" {
		result["reason"] = scope.Reason
		return result
	}
	if e = validateWholeResultDelete(ctx, GetUserFromContextV2(c), scope); e != nil {
		result["reason"] = e.Error()
		return result
	}
	// Read-only compatibility check for SQL, including an already absent table.
	if !scope.Sink.DataSourceId.IsZero() {
		if _, e = resultsink.UnownedResults(ctx, scope.Sink, nil); e != nil {
			result["reason"] = "无法确认结果表删除条件：" + e.Error()
			return result
		}
	}
	result["can_drop"] = true
	result["reason"] = ""
	return result
}
