package controllers

import (
	"context"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"crawlablite.local/core/lifecycle"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/nodeenv"
	"crawlablite.local/core/projectsync"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const projectSyncUploadTimeout = 2 * time.Minute

type projectSyncHandlers struct {
	workspace     func() string
	authorize     func(*gin.Context, primitive.ObjectID) error
	idle          func(context.Context, primitive.ObjectID) error
	lock          func(primitive.ObjectID) (func(), error)
	invalidate    func(*gin.Context)
	uploadTimeout time.Duration
	uploads       chan struct{}
}

func registerProjectSyncRoutes(group *gin.RouterGroup) {
	h := &projectSyncHandlers{
		workspace: func() string { return viper.GetString("workspace") },
		authorize: func(c *gin.Context, id primitive.ObjectID) error {
			s, err := requireSpiderManager(c, id)
			if err != nil {
				return err
			}
			if !s.GitId.IsZero() {
				return errors.New("本地同步仅支持独立上传的爬虫目录，不支持共享 Git 目录")
			}
			return nil
		},
		idle: func(ctx context.Context, id primitive.ObjectID) error {
			tasks, err := service.NewModelServiceV2[models.TaskV2]().GetManyContext(ctx, bson.M{"spider_id": id}, nil)
			if err != nil {
				return err
			}
			if err = checkTasksIdle(ctx, tasks); err != nil {
				return errors.New("该爬虫有运行、排队或停止中的任务，请结束后再发布/恢复")
			}
			return requireNpmIdle(ctx, id)
		},
		lock:          func(id primitive.ObjectID) (func(), error) { return nodeenv.Lock(id, true) },
		invalidate:    invalidateSpiderStorageScan,
		uploadTimeout: projectSyncUploadTimeout, uploads: make(chan struct{}, 1),
	}
	h.register(group)
}

func (h *projectSyncHandlers) register(group *gin.RouterGroup) {
	group.GET("/integrations/project-sync-client", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Content-Disposition", `attachment; filename="crawlablite_sync.py"`)
		c.Data(http.StatusOK, "text/x-python; charset=utf-8", projectsync.ClientSource)
	})
	group.GET("/spiders/:id/local-sync", h.state)
	group.GET("/spiders/:id/local-sync/snapshot", h.admit, h.snapshot)
	group.POST("/spiders/:id/local-sync/preview", h.admit, h.preview)
	group.POST("/spiders/:id/local-sync/publish", h.admit, h.publish)
	group.POST("/spiders/:id/local-sync/preview-files", h.admit, h.preview)
	group.POST("/spiders/:id/local-sync/preview-manifest", h.admit, h.preview)
	group.POST("/spiders/:id/local-sync/publish-files", h.admit, h.publish)
	group.POST("/spiders/:id/local-sync/rollback", h.rollback)
	group.POST("/spiders/:id/local-sync/recover", h.recover)
}

// Keep the memory bound for the whole decode/stage/response lifetime, not just
// the body read. Other handlers cannot pile up decoded 64 MiB source packages.
func (h *projectSyncHandlers) admit(c *gin.Context) {
	select {
	case h.uploads <- struct{}{}:
		defer func() { <-h.uploads }()
		c.Next()
	default:
		HandleErrorNoPrint(429, c, errors.New("已有项目快照或变更包正在处理，请稍后重试"))
	}
}

func (h *projectSyncHandlers) store(c *gin.Context) (projectsync.Store, bool) {
	c.Header("Cache-Control", "no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err == nil && id.IsZero() {
		err = errors.New("无效爬虫 ID")
	}
	if err == nil {
		err = h.authorize(c, id)
	}
	if err != nil {
		accessError(c, err)
		return projectsync.Store{}, false
	}
	return projectsync.Store{Workspace: h.workspace(), ID: id.Hex()}, true
}

func projectSyncError(c *gin.Context, err error) {
	code := http.StatusBadRequest
	if errors.Is(err, projectsync.ErrConflict) || errors.Is(err, projectsync.ErrRecovery) {
		code = http.StatusConflict
	}
	var pathError *os.PathError
	if errors.As(err, &pathError) {
		code = http.StatusInternalServerError
		err = errors.New("项目文件访问失败，请检查权限、磁盘空间及项目状态；提交结果未确认时请先 status")
	}
	HandleErrorNoPrint(code, c, err)
}

// Receipts contain no source bytes, physical paths or credentials.
func projectSyncReceipt(r projectsync.Record) gin.H {
	return gin.H{"release_id": r.Release, "base_revision": r.Base, "result_revision": r.Result, "status": r.Status, "kind": r.Kind, "rollback_of": r.RollbackOf, "created_at": r.Created, "changed_files": len(r.Changes), "warning": r.Warning}
}

func (h *projectSyncHandlers) state(c *gin.Context) {
	s, ok := h.store(c)
	if !ok {
		return
	}
	lifecycle.Gate.RLock()
	defer lifecycle.Gate.RUnlock()
	history, err := s.History()
	if err != nil {
		projectSyncError(c, err)
		return
	}
	out := gin.H{"version": projectsync.Version, "spider_id": s.ID, "ready": true, "history_limit": projectsync.HistoryLimit, "history": []gin.H{}, "web_upload": true}
	rows := []gin.H{}
	for _, r := range history {
		rows = append(rows, projectSyncReceipt(r))
		if r.Status != "succeeded" && r.Status != "reverted" {
			out["ready"] = false
		}
	}
	out["history"] = rows
	if out["ready"] == true {
		m, _, err := projectsync.Snapshot(s.Workspace, s.ID, false)
		if err != nil {
			projectSyncError(c, err)
			return
		}
		out["manifest"] = m
	}
	HandleSuccessWithData(c, out)
}

func (h *projectSyncHandlers) snapshot(c *gin.Context) {
	s, ok := h.store(c)
	if !ok {
		return
	}
	lifecycle.Gate.RLock()
	defer lifecycle.Gate.RUnlock()
	if err := projectsync.CheckReady(s.Workspace, s.ID); err != nil {
		projectSyncError(c, err)
		return
	}
	m, data, err := projectsync.Snapshot(s.Workspace, s.ID, true)
	if err != nil {
		projectSyncError(c, err)
		return
	}
	var blob []byte
	switch c.Query("format") {
	case "":
		blob, err = projectsync.SnapshotZIP(m, data)
	case "workspace":
		blob, err = projectsync.WorkspaceZIP(m, data, c.Query("base_url"))
	default:
		err = errors.New("不支持的项目下载格式")
	}
	if err != nil {
		projectSyncError(c, err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="`+s.ID+`.zip"`)
	c.Data(200, "application/zip", blob)
}

func (h *projectSyncHandlers) bundle(c *gin.Context, id string) (*projectsync.Bundle, bool) {
	web := strings.HasSuffix(c.FullPath(), "-files")
	metadata := strings.HasSuffix(c.FullPath(), "/preview-manifest")
	media, params, mediaErr := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if mediaErr != nil || (!web && !metadata && media != "application/zip") || (web && (media != "multipart/form-data" || params["boundary"] == "")) || (metadata && media != "application/json") {
		HandleErrorBadRequest(c, errors.New("变更请求格式不正确，请重新选择文件夹或使用同步工具"))
		return nil, false
	}
	rc := http.NewResponseController(c.Writer)
	if err := rc.SetReadDeadline(time.Now().Add(h.uploadTimeout)); err != nil {
		c.Request.Close = true
		c.Header("Connection", "close")
		HandleErrorNoPrint(503, c, errors.New("服务不支持上传超时保护，未接收变更包"))
		return nil, false
	}
	limit := int64(projectsync.MaxBundleBytes)
	if metadata {
		limit = projectsync.MaxManifestBytes
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
	var b *projectsync.Bundle
	var err error
	if metadata {
		var raw []byte
		raw, err = io.ReadAll(c.Request.Body)
		if err == nil {
			b, err = projectsync.ParseManifestPreview(raw, id)
		}
	} else if web {
		b, err = projectsync.ParseFilesUpload(c.Request.Body, params["boundary"], id)
	} else {
		var raw []byte
		raw, err = io.ReadAll(c.Request.Body)
		if err == nil {
			b, err = projectsync.ParseBundle(raw, id)
		}
	}
	if err != nil {
		c.Request.Close = true
		c.Header("Connection", "close")
		var timeout net.Error
		if errors.As(err, &timeout) && timeout.Timeout() {
			HandleErrorNoPrint(408, c, errors.New("变更包上传超过 2 分钟，未发布，请检查网络"))
		} else if max := new(http.MaxBytesError); errors.As(err, &max) {
			HandleErrorNoPrint(413, c, errors.New("变更请求超过大小上限，未发布"))
		} else {
			projectSyncError(c, err)
		}
		return nil, false
	}
	if err = rc.SetReadDeadline(time.Time{}); err != nil {
		HandleErrorNoPrint(503, c, errors.New("无法清除上传期限，未发布"))
		return nil, false
	}
	return b, true
}

func (h *projectSyncHandlers) preview(c *gin.Context) {
	s, ok := h.store(c)
	if !ok {
		return
	}
	b, ok := h.bundle(c, s.ID)
	if !ok {
		return
	}
	lifecycle.Gate.RLock()
	defer lifecycle.Gate.RUnlock()
	m, changes, err := s.Preview(b)
	if err != nil {
		projectSyncError(c, err)
		return
	}
	HandleSuccessWithData(c, gin.H{"release_id": b.Release, "base_revision": b.Base, "result_revision": m.Revision, "changes": changes})
}

func (h *projectSyncHandlers) mutationLock(c *gin.Context, s projectsync.Store) (func(), bool) {
	if !lifecycle.Gate.TryLock() {
		HandleErrorNoPrint(409, c, errors.New("平台正在执行项目操作，请稍后重试"))
		return nil, false
	}
	id, _ := primitive.ObjectIDFromHex(s.ID)
	if err := h.authorize(c, id); err != nil {
		lifecycle.Gate.Unlock()
		accessError(c, err)
		return nil, false
	}
	if err := h.idle(c.Request.Context(), id); err != nil {
		lifecycle.Gate.Unlock()
		HandleErrorNoPrint(409, c, err)
		return nil, false
	}
	unlock, err := h.lock(id)
	if err != nil {
		lifecycle.Gate.Unlock()
		HandleErrorNoPrint(409, c, err)
		return nil, false
	}
	if err = c.Request.Context().Err(); err != nil {
		unlock()
		lifecycle.Gate.Unlock()
		projectSyncError(c, err)
		return nil, false
	}
	return func() { unlock(); lifecycle.Gate.Unlock() }, true
}

func (h *projectSyncHandlers) publish(c *gin.Context) {
	s, ok := h.store(c)
	if !ok {
		return
	}
	b, ok := h.bundle(c, s.ID)
	if !ok {
		return
	}
	unlock, ok := h.mutationLock(c, s)
	if !ok {
		return
	}
	defer unlock()
	actor := ""
	if u := GetUserFromContextV2(c); u != nil {
		actor = u.Id.Hex()
	}
	r, err := s.Publish(b, actor)
	if err != nil {
		projectSyncError(c, err)
		return
	}
	h.invalidate(c)
	HandleSuccessWithData(c, projectSyncReceipt(*r))
}

type projectSyncRecoveryInput struct {
	Release   string `json:"release_id"`
	Expected  string `json:"expected_revision,omitempty"`
	Operation string `json:"operation_id,omitempty"`
}

func projectSyncRecoveryBody(c *gin.Context) (projectSyncRecoveryInput, bool) {
	var in projectSyncRecoveryInput
	raw, err := io.ReadAll(io.LimitReader(c.Request.Body, 4097))
	if err == nil && len(raw) <= 4096 {
		err = projectsync.StrictJSON(raw, &in)
	} else {
		err = errors.New("回滚/恢复请求超过大小上限")
	}
	if err == nil && !projectsync.ReleaseID.MatchString(in.Release) {
		err = errors.New("无效发布 ID")
	}
	if err != nil {
		projectSyncError(c, err)
		return in, false
	}
	return in, true
}

func (h *projectSyncHandlers) rollback(c *gin.Context) {
	s, ok := h.store(c)
	if !ok {
		return
	}
	in, ok := projectSyncRecoveryBody(c)
	if !ok {
		return
	}
	unlock, ok := h.mutationLock(c, s)
	if !ok {
		return
	}
	defer unlock()
	actor := ""
	if u := GetUserFromContextV2(c); u != nil {
		actor = u.Id.Hex()
	}
	r, err := s.Rollback(in.Release, in.Expected, in.Operation, actor)
	if err != nil {
		projectSyncError(c, err)
		return
	}
	h.invalidate(c)
	HandleSuccessWithData(c, projectSyncReceipt(*r))
}

func (h *projectSyncHandlers) recover(c *gin.Context) {
	s, ok := h.store(c)
	if !ok {
		return
	}
	in, ok := projectSyncRecoveryBody(c)
	if !ok {
		return
	}
	if in.Expected != "" || in.Operation != "" {
		projectSyncError(c, errors.New("recover 只接受 release_id"))
		return
	}
	unlock, ok := h.mutationLock(c, s)
	if !ok {
		return
	}
	defer unlock()
	r, err := s.Recover(in.Release)
	if err != nil {
		projectSyncError(c, err)
		return
	}
	h.invalidate(c)
	HandleSuccessWithData(c, projectSyncReceipt(*r))
}
