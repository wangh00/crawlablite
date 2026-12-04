package controllers

import (
	"crawlablite.local/core/constants"
	"crawlablite.local/core/interfaces"
	"crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/resultsink"
	"crawlablite.local/core/spider/admin"
	"crawlablite.local/core/sys_exec"
	"crawlablite.local/core/task/log"
	"crawlablite.local/core/task/scheduler"
	"crawlablite.local/core/utils"
	"crawlablite.local/db/mongo"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	mongo2 "go.mongodb.org/mongo-driver/mongo"
	"io"
	"net/http"
)

func GetTaskById(c *gin.Context) {
	// id
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}

	// task
	t, err := service.NewModelServiceV2[models.TaskV2]().GetById(id)
	if errors.Is(err, mongo2.ErrNoDocuments) {
		HandleErrorNotFound(c, err)
		return
	}
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}

	// spider
	t.Spider, _ = service.NewModelServiceV2[models.SpiderV2]().GetById(t.SpiderId)

	can := GetUserFromContextV2(c) != nil && GetUserFromContextV2(c).Role == "admin" || canManageSpider(GetUserFromContextV2(c), t.Spider)
	t.CanManage = &can
	// skip if task status is pending
	if t.Status == constants.TaskStatusPending {
		respondTaskPanelDetail(c, t)
		return
	}

	// task stat
	t.Stat, _ = service.NewModelServiceV2[models.TaskStatV2]().GetById(id)

	respondTaskPanelDetail(c, t)
}

func GetTaskList(c *gin.Context) {
	if c.Query("progress") == "true" || c.Query("summary") == "true" {
		getTaskPanelList(c)
		return
	}
	withStats := c.Query("stats")
	if withStats == "" {
		NewControllerV2[models.TaskV2]().GetList(c)
		return
	}

	// params
	pagination := MustGetPagination(c)
	query := MustGetFilterQuery(c)
	sort := MustGetSortOption(c)

	// get tasks
	tasks, err := service.NewModelServiceV2[models.TaskV2]().GetMany(query, &mongo.FindOptions{
		Sort:  sort,
		Skip:  pagination.Size * (pagination.Page - 1),
		Limit: pagination.Size,
	})
	if err != nil {
		if errors.Is(err, mongo2.ErrNoDocuments) {
			HandleErrorNotFound(c, err)
		} else {
			HandleErrorInternalServerError(c, err)
		}
		return
	}

	// check empty list
	if len(tasks) == 0 {
		HandleSuccessWithListData(c, nil, 0)
		return
	}

	// ids
	var taskIds []primitive.ObjectID
	var spiderIds []primitive.ObjectID
	for _, t := range tasks {
		taskIds = append(taskIds, t.Id)
		spiderIds = append(spiderIds, t.SpiderId)
	}

	// total count
	total, err := service.NewModelServiceV2[models.TaskV2]().Count(query)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}

	// stat list
	stats, err := service.NewModelServiceV2[models.TaskStatV2]().GetMany(bson.M{
		"_id": bson.M{
			"$in": taskIds,
		},
	}, nil)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}

	// cache stat list to dict
	statsDict := map[primitive.ObjectID]models.TaskStatV2{}
	for _, s := range stats {
		statsDict[s.Id] = s
	}

	// spider list
	spiders, err := service.NewModelServiceV2[models.SpiderV2]().GetMany(bson.M{
		"_id": bson.M{
			"$in": spiderIds,
		},
	}, nil)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}

	// cache spider list to dict
	spiderDict := map[primitive.ObjectID]models.SpiderV2{}
	for _, s := range spiders {
		spiderDict[s.Id] = s
	}

	// iterate list again
	for i, t := range tasks {
		// task stat
		ts, ok := statsDict[t.Id]
		if ok {
			tasks[i].Stat = &ts
		}

		// spider
		s, ok := spiderDict[t.SpiderId]
		if ok {
			tasks[i].Spider = &s
		}
	}

	// response
	HandleSuccessWithListData(c, tasks, total)
}

func PostTaskRun(c *gin.Context) {
	// task
	var t models.TaskV2
	if err := c.ShouldBindJSON(&t); err != nil {
		HandleErrorBadRequest(c, err)
		return
	}

	if err := sys_exec.ValidateArguments(t.Args); err != nil {
		HandleErrorBadRequest(c, err)
		return
	}

	// validate spider id
	if t.SpiderId.IsZero() {
		HandleErrorBadRequest(c, errors.New("spider id is required"))
		return
	}

	// spider
	s, err := service.NewModelServiceV2[models.SpiderV2]().GetById(t.SpiderId)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}

	// options
	opts := &interfaces.SpiderRunOptions{
		Mode:           t.Mode,
		TimeoutSeconds: t.TimeoutSeconds,
		Args:           t.Args,
		UseArgs:        t.UseArgs,
		NodeIds:        t.NodeIds,
		Cmd:            t.Cmd,
		Param:          t.Param,
		Priority:       t.Priority,
	}

	// user
	if u := GetUserFromContextV2(c); u != nil {
		opts.UserId = u.Id
	}

	// run
	adminSvc, err := admin.GetSpiderAdminServiceV2()
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	taskIds, err := adminSvc.Schedule(s.Id, opts)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}

	HandleSuccessWithData(c, taskIds)

}

func PostTaskRestart(c *gin.Context) {
	// id
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}

	// task
	t, err := service.NewModelServiceV2[models.TaskV2]().GetById(id)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}

	// options
	opts := &interfaces.SpiderRunOptions{
		Mode:           t.Mode,
		TimeoutSeconds: t.TimeoutSeconds,
		Args:           t.Args,
		UseArgs:        t.UseArgs,
		NodeIds:        t.NodeIds,
		Cmd:            t.Cmd,
		Param:          t.Param,
		Priority:       t.Priority,
	}

	// user
	if u := GetUserFromContextV2(c); u != nil {
		opts.UserId = u.Id
	}

	// run
	adminSvc, err := admin.GetSpiderAdminServiceV2()
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	taskIds, err := adminSvc.Schedule(t.SpiderId, opts)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}

	HandleSuccessWithData(c, taskIds)
}

func PostTaskCancel(c *gin.Context) {
	// id
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}

	// task
	t, err := service.NewModelServiceV2[models.TaskV2]().GetById(id)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}

	// validate
	if !utils.IsCancellable(t.Status) && !t.ExecutionClaimed {
		HandleErrorInternalServerError(c, errors.New("task is not cancellable"))
		return
	}

	u := GetUserFromContextV2(c)

	// cancel
	schedulerSvc, err := scheduler.GetTaskSchedulerServiceV2()
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	if err := schedulerSvc.Cancel(id, u.Id); err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}

	HandleSuccess(c)
}

func GetTaskLogs(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	driver, err := log.GetFileLogDriver()
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	files, ok := driver.(*log.FileLogDriver)
	if !ok {
		HandleErrorInternalServerError(c, errors.New("task log driver unavailable"))
		return
	}
	if c.Query("download") == "true" {
		snapshot, err := files.OpenSnapshot(id.Hex())
		if err != nil {
			HandleErrorInternalServerError(c, err)
			return
		}
		defer snapshot.Close()
		c.Header("Content-Type", "text/plain; charset=utf-8")
		c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="task-%s.log"`, id.Hex()))
		c.Header("Cache-Control", "no-store")
		c.Status(http.StatusOK)
		if _, err = io.CopyBuffer(c.Writer, snapshot, make([]byte, 64*1024)); err != nil {
			_ = c.Error(err)
		}
		return
	}
	p, err := GetPagination(c)
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	page, err := files.ReadPage(id.Hex(), p.Page, p.Size, c.Query("tail") == "true")
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"status": "ok", "message": "success", "data": page.Lines, "total": page.Total, "page": page.Page, "size": page.Size, "log_meta": page.Meta})
}

func GetTaskData(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	task, err := service.NewModelServiceV2[models.TaskV2]().GetById(id)
	if errors.Is(err, mongo2.ErrNoDocuments) {
		HandleErrorNotFound(c, err)
		return
	}
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	if task.ResultSink != nil {
		getResultSinkData(c, task.ResultSink, task.Id)
		return
	}
	spider, err := service.NewModelServiceV2[models.SpiderV2]().GetById(task.SpiderId)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	getResultSinkData(c, resultsink.TaskSnapshot(task, spider), task.Id)
}
