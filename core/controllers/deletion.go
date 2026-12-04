package controllers

import (
	"context"
	"crawlablite.local/core/lifecycle"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/resultsink"
	"crawlablite.local/core/schedule"
	"crawlablite.local/db/mongo"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Keep a crawler's metadata until dependent records have been removed successfully.
// Standalone Mongo cannot atomically transact across SQL, Mongo and the filesystem.
func deletionError(c *gin.Context, e error) {
	if errors.Is(e, errActiveTasks) {
		HandleErrorNoPrint(http.StatusConflict, c, e)
		return
	}
	accessError(c, e)
}
func removeEntityDir(root string, id primitive.ObjectID) error {
	if root == "" {
		return errors.New("未配置清理目录，文件保留")
	}
	base, e := filepath.Abs(root)
	if e != nil {
		return e
	}
	if base == filepath.VolumeName(base)+string(os.PathSeparator) {
		return errors.New("禁止清理根目录")
	}
	target := filepath.Join(base, id.Hex())
	rel, e := filepath.Rel(base, target)
	if e != nil || rel == "" || rel == "." || strings.HasPrefix(rel, "..") {
		return errors.New("清理路径越界")
	}
	return os.RemoveAll(target)
}
func refreshSpiderTotals(ctx context.Context, id primitive.ObjectID) error {
	tasks, e := service.NewModelServiceV2[models.TaskV2]().GetManyContext(ctx, bson.M{"spider_id": id}, nil)
	if e != nil {
		return e
	}
	ids := []primitive.ObjectID{}
	for _, t := range tasks {
		ids = append(ids, t.Id)
	}
	var stats []models.TaskStatV2
	if len(ids) > 0 {
		stats, e = service.NewModelServiceV2[models.TaskStatV2]().GetManyContext(ctx, bson.M{"_id": bson.M{"$in": ids}}, nil)
		if e != nil {
			return e
		}
	}
	var total int64
	for _, s := range stats {
		total += int64(s.ResultCount)
	}
	return service.NewModelServiceV2[models.SpiderStatV2]().UpdateByIdContext(ctx, id, bson.M{"$set": bson.M{"results": total, "tasks": len(tasks)}})
}
func refreshDeletedResultCounts(ctx context.Context, refs []sinkReference) error {
	spiderIDs := map[primitive.ObjectID]bool{}
	for _, r := range refs {
		target := r.Task.ResultSink
		if target == nil && r.Spider != nil {
			target = resultsink.SpiderSnapshot(r.Spider)
		}
		if target == nil {
			continue
		}
		n, e := resultsink.CountResults(ctx, target, r.Task.Id)
		if e != nil {
			return e
		}
		if e = service.NewModelServiceV2[models.TaskStatV2]().UpdateByIdContext(ctx, r.Task.Id, bson.M{"$set": bson.M{"result_count": n, "result_sync_ts": time.Now().UTC()}}); e != nil {
			return e
		}
		spiderIDs[r.Task.SpiderId] = true
	}
	for id := range spiderIDs {
		if e := refreshSpiderTotals(ctx, id); e != nil {
			return e
		}
	}
	return nil
}
func GetSpiderDeletePolicy(c *gin.Context) {
	id, e := primitive.ObjectIDFromHex(c.Param("id"))
	if e != nil {
		accessError(c, e)
		return
	}
	s, e := service.NewModelServiceV2[models.SpiderV2]().GetByIdContext(c.Request.Context(), id)
	if e != nil {
		accessError(c, e)
		return
	}
	tasks, e := service.NewModelServiceV2[models.TaskV2]().GetManyContext(c.Request.Context(), bson.M{"spider_id": id}, nil)
	if e != nil {
		accessError(c, e)
		return
	}
	n, e := service.NewModelServiceV2[models.ScheduleV2]().Count(bson.M{"spider_id": id})
	if e != nil {
		accessError(c, e)
		return
	}
	manage := canManageSpider(GetUserFromContextV2(c), s)
	reason := ""
	if !manage {
		reason = errOwnership.Error()
	} else if e = checkTasksIdle(c.Request.Context(), tasks); e != nil {
		reason = e.Error()
	} else if e = requireNpmIdle(c.Request.Context(), id); e != nil {
		reason = e.Error()
	}
	HandleSuccessWithData(c, gin.H{"can_delete": reason == "", "reason": reason, "tasks": len(tasks), "schedules": n, "results_retained": true, "result_table": spiderDeleteTablePolicy(c)})
}
func deleteSpiders(c *gin.Context, ids []primitive.ObjectID) {
	options, parseErr := getSpiderDeleteOptions(c, ids)
	if parseErr != nil {
		accessError(c, parseErr)
		return
	}
	tableRemoved := false
	fail := func(e error) {
		if tableRemoved {
			HandleErrorNoPrint(http.StatusInternalServerError, c, fmt.Errorf("结果表已删除，但爬虫及其关联资源清理未全部完成；请刷新后重试仅删除爬虫：%w", e))
		} else {
			deletionError(c, e)
		}
	}

	lifecycle.Gate.Lock()
	defer lifecycle.Gate.Unlock()
	ctx, cancel := context.WithTimeout(c.Request.Context(), 45*time.Second)
	defer cancel()
	spiders := []models.SpiderV2{}
	for _, id := range ids {
		if e := requireNpmIdle(ctx, id); e != nil {
			fail(e)
			return
		}
		s, e := requireSpiderManager(c, id)
		if e != nil {
			fail(e)
			return
		}
		spiders = append(spiders, *s)
	}
	tasks, e := service.NewModelServiceV2[models.TaskV2]().GetManyContext(ctx, bson.M{"spider_id": bson.M{"$in": ids}}, nil)
	if e != nil {
		fail(e)
		return
	}
	if e = checkTasksIdle(ctx, tasks); e != nil {
		fail(e)
		return
	}
	schedules, e := service.NewModelServiceV2[models.ScheduleV2]().GetManyContext(ctx, bson.M{"spider_id": bson.M{"$in": ids}}, nil)
	if e != nil {
		fail(e)
		return
	}
	taskIDs := []primitive.ObjectID{}
	for _, t := range tasks {
		taskIDs = append(taskIDs, t.Id)
	}
	scheduleIDs := []primitive.ObjectID{}
	for _, s := range schedules {
		scheduleIDs = append(scheduleIDs, s.Id)
	}
	warnings := []string{}
	var removedResults int64
	if options.DeleteResultTable {
		scope, x := loadDeleteScope(c, false)
		if x != nil {
			fail(x)
			return
		}
		if options.ConfirmTable == "" || options.ConfirmTable != scope.Sink.ColName || options.ResultDataSourceID == nil || *options.ResultDataSourceID != scope.Sink.DataSourceId {
			accessError(c, errors.New("结果表名称或数据源已变化，请刷新删除弹窗并输入准确表名"))
			return
		}
		if scope.Reason != "" {
			deletionError(c, errActiveTasks)
			return
		}
		if x = validateWholeResultDelete(ctx, GetUserFromContextV2(c), scope); x != nil {
			fail(x)
			return
		}
		var warning string
		removedResults, warning, x = dropResultScope(ctx, scope)
		if x != nil {
			fail(x)
			return
		}
		tableRemoved = true
		if warning != "" {
			warnings = append(warnings, warning)
		}
	}
	if e = service.NewModelServiceV2[models.ScheduleV2]().DeleteManyContext(ctx, bson.M{"spider_id": bson.M{"$in": ids}}); e != nil {
		fail(e)
		return
	}
	schedule.RemoveDeletedPlans(scheduleIDs)
	if len(taskIDs) > 0 {
		q := bson.M{"_id": bson.M{"$in": taskIDs}}
		for _, col := range []string{"task_queue", "task_stats", "tasks"} {
			if _, e = mongo.GetMongoCol(col).GetCollection().DeleteMany(ctx, q); e != nil {
				fail(e)
				return
			}
		}
	}
	for _, col := range []string{"node_dependency_jobs", "node_dependencies"} {
		if _, e = mongo.GetMongoCol(col).GetCollection().DeleteMany(ctx, bson.M{"spider_id": bson.M{"$in": ids}}); e != nil {
			fail(e)
			return
		}
	}
	for _, col := range []string{"spider_stats", "spiders"} {
		if _, e = mongo.GetMongoCol(col).GetCollection().DeleteMany(ctx, bson.M{"_id": bson.M{"$in": ids}}); e != nil {
			fail(e)
			return
		}
	}
	for _, id := range taskIDs {
		if e = removeEntityDir(viper.GetString("log.path"), id); e != nil {
			warnings = append(warnings, "任务日志清理失败："+id.Hex())
		}
	}
	for _, s := range spiders {
		if s.GitId.IsZero() {
			if e = removeEntityDir(viper.GetString("workspace"), s.Id); e != nil {
				warnings = append(warnings, "爬虫目录清理失败："+s.Id.Hex())
			}
		}
	}
	HandleSuccessWithData(c, gin.H{"deleted_spiders": len(ids), "deleted_tasks": len(taskIDs), "deleted_schedules": len(schedules), "results_retained": !tableRemoved, "result_table_deleted": tableRemoved, "deleted_results": removedResults, "historical_tables_retained": true, "warnings": warnings})
}
func DeleteSpiderById(c *gin.Context) {
	ids, e := mutationIDs(c)
	if e != nil {
		accessError(c, e)
		return
	}
	deleteSpiders(c, ids)
}
func DeleteSpiderList(c *gin.Context) {
	ids, e := mutationIDs(c)
	if e != nil {
		accessError(c, e)
		return
	}
	deleteSpiders(c, ids)
}
func deleteTaskRecords(c *gin.Context) {
	ids, e := mutationIDs(c)
	if e != nil {
		accessError(c, e)
		return
	}
	lifecycle.Gate.Lock()
	defer lifecycle.Gate.Unlock()
	ctx := c.Request.Context()
	tasks := []models.TaskV2{}
	for _, id := range ids {
		t, x := service.NewModelServiceV2[models.TaskV2]().GetByIdContext(ctx, id)
		if x != nil {
			deletionError(c, x)
			return
		}
		u := GetUserFromContextV2(c)
		if u == nil || u.Role != "admin" {
			if _, x = requireSpiderManager(c, t.SpiderId); x != nil {
				deletionError(c, x)
				return
			}
		}
		tasks = append(tasks, *t)
	}
	if e = checkTasksIdle(ctx, tasks); e != nil {
		deletionError(c, e)
		return
	}
	for _, col := range []string{"task_queue", "task_stats", "tasks"} {
		if _, e = mongo.GetMongoCol(col).GetCollection().DeleteMany(ctx, bson.M{"_id": bson.M{"$in": ids}}); e != nil {
			deletionError(c, e)
			return
		}
	}
	warnings := []string{}
	spiders := map[primitive.ObjectID]bool{}
	for _, t := range tasks {
		spiders[t.SpiderId] = true
		if e = removeEntityDir(viper.GetString("log.path"), t.Id); e != nil {
			warnings = append(warnings, "日志清理失败："+t.Id.Hex())
		}
	}
	for id := range spiders {
		if e = refreshSpiderTotals(ctx, id); e != nil {
			warnings = append(warnings, "统计待校准："+id.Hex())
		}
	}
	HandleSuccessWithData(c, gin.H{"deleted_tasks": len(ids), "results_retained": true, "warnings": warnings})
}
func DeleteTaskById(c *gin.Context) { deleteTaskRecords(c) }
func DeleteList(c *gin.Context)     { deleteTaskRecords(c) }
func DeleteSchedules(c *gin.Context) {
	ids, e := mutationIDs(c)
	if e != nil {
		accessError(c, e)
		return
	}
	svc, e := schedule.GetScheduleServiceV2()
	if e != nil {
		accessError(c, e)
		return
	}
	if e = svc.Delete(c.Request.Context(), ids); e != nil {
		accessError(c, e)
		return
	}
	HandleSuccess(c)
}
func PutTaskEditable(c *gin.Context) {
	id, e := primitive.ObjectIDFromHex(c.Param("id"))
	if e != nil {
		accessError(c, e)
		return
	}
	old, e := service.NewModelServiceV2[models.TaskV2]().GetByIdContext(c.Request.Context(), id)
	if e != nil {
		accessError(c, e)
		return
	}
	var p models.TaskV2
	if e = c.ShouldBindJSON(&p); e != nil {
		accessError(c, e)
		return
	}
	if activeTask(*old) {
		deletionError(c, errActiveTasks)
		return
	}
	if p.Priority < 1 || p.Priority > 10 || p.TimeoutSeconds < 0 || p.TimeoutSeconds > 604800 {
		accessError(c, errors.New("invalid priority or timeout"))
		return
	}
	e = service.NewModelServiceV2[models.TaskV2]().UpdateByIdContext(c.Request.Context(), id, bson.M{"$set": bson.M{"priority": p.Priority, "cmd": p.Cmd, "param": p.Param, "args": p.Args, "use_args": p.UseArgs, "timeout_seconds": p.TimeoutSeconds}})
	if e != nil {
		accessError(c, e)
		return
	}
	HandleSuccess(c)
}
