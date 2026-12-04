package controllers

import (
	"context"
	"crawlablite.local/core/fs"
	"crawlablite.local/core/lifecycle"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/nodeenv"
	"crawlablite.local/core/projectsync"
	"encoding/json"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"io"
	"net/http"
)

func projectFilesIdle(ctx context.Context, s *models.SpiderV2) error {
	if err := projectsync.CheckReady(viper.GetString("workspace"), s.Id.Hex()); err != nil {
		return err
	}
	if !s.GitId.IsZero() {
		return errors.New("Git 关联目录可能被其他爬虫共用，不能一键清空；请使用独立上传的项目")
	}
	tasks, err := service.NewModelServiceV2[models.TaskV2]().GetManyContext(ctx, bson.M{"spider_id": s.Id}, nil)
	if err != nil {
		return err
	}
	if err = checkTasksIdle(ctx, tasks); err != nil {
		return errors.New("该爬虫有运行、排队或停止中的任务，请先结束相关任务再清空")
	}
	if err = requireNpmIdle(ctx, s.Id); err != nil {
		return err
	}
	return fs.CheckProjectClear(viper.GetString("workspace"), s.Id.Hex())
}

func GetSpiderFilesClearPolicy(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		accessError(c, err)
		return
	}
	s, err := requireSpiderManager(c, id)
	if err != nil {
		accessError(c, err)
		return
	}
	reason := ""
	if !lifecycle.Gate.TryRLock() {
		reason = "平台正在执行项目操作，请稍后刷新检查"
	} else {
		defer lifecycle.Gate.RUnlock()
		if err = projectFilesIdle(c.Request.Context(), s); err != nil {
			reason = err.Error()
		}
	}
	HandleSuccessWithData(c, gin.H{"can_clear": reason == "", "reason": reason, "confirm_name": s.Name})
}

type projectClearInput struct {
	ConfirmName string `json:"confirm_name"`
}

func parseProjectClearInput(reader io.Reader) (projectClearInput, error) {
	var input projectClearInput
	raw, err := io.ReadAll(io.LimitReader(reader, 4097))
	if err != nil || len(raw) > 4096 || uniqueMutationKeys(raw) != nil {
		return input, errors.New("清空确认参数无效")
	}
	var fields map[string]json.RawMessage
	if err = json.Unmarshal(raw, &fields); err != nil || len(fields) != 1 || fields["confirm_name"] == nil {
		return input, errors.New("清空仅接受爬虫名称确认，不接受文件路径")
	}
	if err = json.Unmarshal(raw, &input); err != nil || input.ConfirmName == "" {
		return input, errors.New("请输入爬虫名称确认")
	}
	return input, nil
}

func PostSpiderFilesClear(c *gin.Context) {
	input, err := parseProjectClearInput(c.Request.Body)
	if err != nil {
		accessError(c, err)
		return
	}
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		accessError(c, err)
		return
	}
	// Serializes dispatch, uploads and other admitted project mutations. The
	// HTTP guard deliberately does not take a nested read lock on this route.
	lifecycle.Gate.Lock()
	defer lifecycle.Gate.Unlock()
	s, err := requireSpiderManager(c, id)
	if err != nil {
		accessError(c, err)
		return
	}
	if input.ConfirmName != s.Name {
		HandleErrorNoPrint(http.StatusConflict, c, errors.New("爬虫名称不匹配或已变化，请刷新后重新确认"))
		return
	}
	if err = projectFilesIdle(c.Request.Context(), s); err != nil {
		HandleErrorNoPrint(http.StatusConflict, c, err)
		return
	}
	// A still-exiting local task or npm process can outlive its status update.
	unlock, err := nodeenv.Lock(id, true)
	if err != nil {
		HandleErrorNoPrint(http.StatusConflict, c, err)
		return
	}
	defer unlock()
	if err = c.Request.Context().Err(); err != nil {
		accessError(c, err)
		return
	}
	err = fs.ClearProjectFiles(viper.GetString("workspace"), id.Hex())
	// A failed recursive removal can be partial; stale hints must not look fresh.
	invalidateSpiderStorageScan(c)
	if err != nil {
		HandleErrorNoPrint(http.StatusInternalServerError, c, err)
		return
	}
	HandleSuccess(c)
}
