package controllers

import (
	"bytes"
	"context"
	"crawlablite.local/core/constants"
	"crawlablite.local/core/networkmount"
	"encoding/json"
	"errors"
	"github.com/gin-gonic/gin"
	"io"
	"net/http"
	"time"
)

type MountController struct{ Manager *networkmount.Manager }

func mountAdmin(c *gin.Context) bool {
	u := GetUserFromContextV2(c)
	token := contextAccessToken(c)
	if u == nil || u.Role != constants.RoleAdmin || (token != nil && token.Kind == "api" && (token.Scope != "full" || len(token.SpiderIDs) > 0)) {
		HandleErrorNoPrint(http.StatusForbidden, c, errors.New("仅平台管理员可管理本机网络挂载"))
		return false
	}
	return true
}
func mountError(c *gin.Context, e error) {
	status := http.StatusBadRequest
	switch networkmount.ErrorCode(e) {
	case "busy", "conflict":
		status = http.StatusConflict
	case "not_found":
		status = http.StatusNotFound
	case "unavailable", "unsupported", "disabled":
		status = http.StatusServiceUnavailable
	case "state_failed", "rollback_failed":
		status = http.StatusInternalServerError
	case "timeout":
		status = http.StatusGatewayTimeout
	}
	// Never print raw requests, account credentials, or subprocess errors.
	HandleErrorNoPrint(status, c, e)
}
func mountBody(c *gin.Context, value any) error {
	raw, e := io.ReadAll(io.LimitReader(c.Request.Body, 16*1024+1))
	if e != nil || len(raw) > 16*1024 {
		return errors.New("挂载请求过大或无法读取")
	}
	if e = uniqueMutationKeys(raw); e != nil {
		return e
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if e = d.Decode(value); e != nil {
		return errors.New("挂载参数无效或包含不支持的字段")
	}
	var extra any
	if e = d.Decode(&extra); e != io.EOF {
		return errors.New("挂载请求只能包含一个 JSON 对象")
	}
	return nil
}
func (h MountController) List(c *gin.Context) {
	if !mountAdmin(c) {
		return
	}
	rows, e := h.Manager.List()
	if e != nil {
		mountError(c, e)
		return
	}
	HandleSuccessWithData(c, rows)
}
func (h MountController) Save(c *gin.Context) {
	if !mountAdmin(c) {
		return
	}
	var input networkmount.Input
	if e := mountBody(c, &input); e != nil {
		mountError(c, e)
		return
	}
	// Complete the bounded operation even when the page closes. A lost HTTP
	// response is resolved by refreshing live state, not automatic replay.
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	var row networkmount.Row
	var e error
	if c.Request.Method == http.MethodPost {
		row, e = h.Manager.Create(ctx, input)
	} else {
		row, e = h.Manager.Update(ctx, c.Param("id"), input)
	}
	input.Password = nil
	if e != nil {
		mountError(c, e)
		return
	}
	HandleSuccessWithData(c, row)
}
func (h MountController) Delete(c *gin.Context) {
	if !mountAdmin(c) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if e := h.Manager.Delete(ctx, c.Param("id")); e != nil {
		mountError(c, e)
		return
	}
	HandleSuccess(c)
}
func (h MountController) Check(c *gin.Context) {
	if !mountAdmin(c) {
		return
	}
	var input struct {
		TestWrite bool `json:"test_write"`
	}
	if e := mountBody(c, &input); e != nil {
		mountError(c, e)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	row, e := h.Manager.Check(ctx, c.Param("id"), input.TestWrite)
	if e != nil {
		mountError(c, e)
		return
	}
	HandleSuccessWithData(c, row)
}
func registerMountRoutes(group *gin.RouterGroup) {
	// Default() only constructs the manager. Startup/recovery is explicitly run
	// by Master before local tasks start, never as a side effect of GET.
	h := MountController{Manager: networkmount.Default()}
	group.GET("/mounts", h.List)
	group.POST("/mounts", h.Save)
	group.PUT("/mounts/:id", h.Save)
	group.DELETE("/mounts/:id", h.Delete)
	group.POST("/mounts/:id/check", h.Check)
}
