package controllers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"crawlablite.local/core/yearbook"
	"github.com/gin-gonic/gin"
)

var yearbookID = regexp.MustCompile(`^[a-f0-9]{32}$`)
var yearbookUploadSlots = make(chan struct{}, 1)
var yearbookOnce sync.Once
var yearbookDefault *yearbook.Manager

const yearbookUploadTimeout = 2 * time.Minute

func isYearbookToolRoute(c *gin.Context) bool {
	path := strings.TrimPrefix(c.FullPath(), "/api")
	switch path {
	case "/tools/yearbook":
		return c.Request.Method == "GET"
	case "/tools/yearbook/jobs":
		return c.Request.Method == "GET" || c.Request.Method == "POST"
	case "/tools/yearbook/jobs/:job_id":
		return c.Request.Method == "GET" || c.Request.Method == "DELETE"
	case "/tools/yearbook/jobs/:job_id/download":
		return c.Request.Method == "GET"
	case "/tools/yearbook/jobs/:job_id/preview":
		return c.Request.Method == "GET"
	}
	return false
}

func RegisterYearbookRoutes(group *gin.RouterGroup) {
	yearbookOnce.Do(func() { yearbookDefault = yearbook.NewManager(yearbook.RunPython) })
	registerYearbookHandlers(group, yearbookDefault)
}
func registerYearbookHandlers(group *gin.RouterGroup, manager *yearbook.Manager) {
	registerYearbookHandlersWithUploadTimeout(group, manager, yearbookUploadTimeout)
}

func registerYearbookHandlersWithUploadTimeout(group *gin.RouterGroup, manager *yearbook.Manager, uploadTimeout time.Duration) {
	if uploadTimeout <= 0 {
		panic("yearbook upload timeout must be positive")
	}
	tool := group.Group("/tools/yearbook", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Header("X-Content-Type-Options", "nosniff")
		u := GetUserFromContextV2(c)
		if u == nil || u.Id.IsZero() {
			HandleErrorNoPrint(401, c, errors.New("请先登录"))
			return
		}
		// Crawler-control API credentials do not implicitly grant document tools.
		if contextAccessToken(c) != nil {
			HandleErrorNoPrint(403, c, errors.New("请使用网页登录态访问工具"))
			return
		}
		c.Set("yearbook_owner", u.Id.Hex())
		c.Next()
	})
	tool.GET("", func(c *gin.Context) {
		HandleSuccessWithData(c, gin.H{"max_upload_bytes": yearbook.MaxInput, "max_single_bytes": yearbook.MaxSingle, "max_files": yearbook.MaxFiles, "max_output_bytes": yearbook.MaxOutput, "retention_seconds": int(yearbook.Retention.Seconds()), "output_format": "xlsx", "archives": []string{"zip", "tar", "tar.gz", "tgz", "tar.bz2", "tbz2", "tar.xz", "txz"}, "memory_only": true})
	})
	tool.POST("/jobs", func(c *gin.Context) {
		select {
		case yearbookUploadSlots <- struct{}{}:
			defer func() { <-yearbookUploadSlots }()
		default:
			HandleErrorNoPrint(429, c, errors.New("当前有文件正在上传，请稍后重试"))
			return
		}
		// Gin 1.10 unwraps to the actual net/http writer. Set a real socket
		// deadline: cancelling a context or calling Body.Close does not reliably
		// interrupt a blocked server-side body read.
		controller := http.NewResponseController(c.Writer)
		if err := controller.SetReadDeadline(time.Now().Add(uploadTimeout)); err != nil {
			c.Request.Close = true
			c.Header("Connection", "close")
			HandleErrorNoPrint(503, c, errors.New("上传连接不支持读取超时控制，请联系管理员"))
			return
		}
		req, e := readYearbookUpload(c)
		if e == nil {
			// Consume a possible multipart epilogue under the same deadline and
			// MaxBytesReader. A completed boundary is not proof of a complete body.
			_, e = io.Copy(io.Discard, c.Request.Body)
		}
		if e != nil {
			// Do not clear an expired deadline and let net/http block again while
			// draining the rejected body. This connection must not be reused.
			c.Request.Close = true
			c.Header("Connection", "close")
			code := 400
			var timeout net.Error
			if errors.As(e, &timeout) && timeout.Timeout() {
				HandleErrorNoPrint(408, c, errors.New("上传超时，请检查网络后重新导入；未创建解析任务"))
				return
			}
			var max *http.MaxBytesError
			var f *yearbook.Failure
			if errors.As(e, &max) {
				code = 413
			}
			if errors.As(e, &f) {
				switch f.Code {
				case "limit_exceeded":
					code = 413
				case "format_not_supported":
					code = 415
				}
			}
			HandleErrorNoPrint(code, c, e)
			return
		}
		if e = controller.SetReadDeadline(time.Time{}); e != nil {
			c.Request.Close = true
			c.Header("Connection", "close")
			HandleErrorNoPrint(503, c, errors.New("上传连接状态无法恢复，请重新导入；未创建解析任务"))
			return
		}
		if c.Request.Context().Err() != nil {
			return // A disconnected upload must not start a new background job.
		}
		view, e := manager.Submit(c.GetString("yearbook_owner"), req)
		if e != nil {
			code := 409
			if errors.Is(e, yearbook.ErrBusy) {
				code = 429
			}
			HandleErrorNoPrint(code, c, e)
			return
		}
		c.JSON(202, gin.H{"data": view, "message": "success"})
	})
	tool.GET("/jobs", func(c *gin.Context) {
		id := c.Query("request_id")
		if !yearbookID.MatchString(id) {
			HandleErrorNoPrint(400, c, errors.New("无效请求标识"))
			return
		}
		view, e := manager.Get(c.GetString("yearbook_owner"), "", id)
		if e != nil {
			HandleErrorNoPrint(404, c, e)
			return
		}
		HandleSuccessWithData(c, view)
	})
	tool.GET("/jobs/:job_id", func(c *gin.Context) {
		view, e := manager.Get(c.GetString("yearbook_owner"), c.Param("job_id"), "")
		if e != nil {
			HandleErrorNoPrint(404, c, e)
			return
		}
		HandleSuccessWithData(c, view)
	})
	tool.GET("/jobs/:job_id/preview", func(c *gin.Context) {
		q := yearbook.PreviewRequest{Page: 1, PageSize: 50, ColumnPage: 1}
		values := c.Request.URL.Query()
		for key, items := range values {
			if len(items) != 1 {
				HandleErrorNoPrint(400, c, yearbook.ErrPreviewRequest)
				return
			}
			value, e := strconv.Atoi(items[0])
			if e != nil || value < 0 || value > 150001 {
				HandleErrorNoPrint(400, c, yearbook.ErrPreviewRequest)
				return
			}
			switch key {
			case "file":
				q.File = &value
			case "sheet":
				q.Sheet = value
			case "page":
				q.Page = value
			case "page_size":
				q.PageSize = value
			case "column_page":
				q.ColumnPage = value
			default:
				HandleErrorNoPrint(400, c, yearbook.ErrPreviewRequest)
				return
			}
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
		defer cancel()
		preview, e := manager.Preview(ctx, c.GetString("yearbook_owner"), c.Param("job_id"), q)
		if e != nil {
			code := 422
			if errors.Is(e, yearbook.ErrNotFound) {
				code = 404
			} else if errors.Is(e, yearbook.ErrPreviewRequest) {
				code = 400
			}
			HandleErrorNoPrint(code, c, e)
			return
		}
		HandleSuccessWithData(c, preview)
	})
	tool.DELETE("/jobs/:job_id", func(c *gin.Context) {
		if e := manager.Cancel(c.GetString("yearbook_owner"), c.Param("job_id")); e != nil {
			HandleErrorNoPrint(404, c, e)
			return
		}
		HandleSuccess(c)
	})
	tool.GET("/jobs/:job_id/download", func(c *gin.Context) {
		data, view, e := manager.Download(c.GetString("yearbook_owner"), c.Param("job_id"))
		if e != nil {
			code := 409
			if errors.Is(e, yearbook.ErrNotFound) {
				code = 404
			}
			HandleErrorNoPrint(code, c, e)
			return
		}
		typeName := "application/zip"
		if view.Mode == "single" {
			typeName = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
		}
		c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": view.Filename}))
		c.Data(200, typeName, data)
	})
}

func yearbookSafePath(value string) bool {
	if value == "" || utf8.RuneCountInString(value) > 512 || !utf8.ValidString(value) || strings.HasPrefix(value, "/") || strings.ContainsAny(value, "\\:") {
		return false
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return false
		}
	}
	for _, part := range strings.Split(value, "/") {
		if part == "" || part == "." || part == ".." || strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
			return false
		}
	}
	return true
}
func readYearbookUpload(c *gin.Context) (yearbook.Request, error) {
	var request yearbook.Request
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, yearbook.MaxInput+(2<<20))
	reader, e := c.Request.MultipartReader()
	if e != nil {
		return request, errors.New("请使用文件上传表单")
	}
	var manifest struct {
		Mode      string   `json:"mode"`
		Numbered  *bool    `json:"numbered"`
		RequestID string   `json:"request_id"`
		Paths     []string `json:"paths"`
	}
	seen := false
	size := 0
	for {
		part, e := reader.NextPart()
		if e == io.EOF {
			break
		}
		if e != nil {
			return request, e
		}
		if part.FormName() == "manifest" && part.FileName() == "" && !seen && len(request.Files) == 0 {
			data, e := io.ReadAll(io.LimitReader(part, 1<<20+1))
			part.Close()
			if e != nil {
				return request, e
			}
			if len(data) > 1<<20 {
				return request, errors.New("上传参数过大")
			}
			if e = uniqueMutationKeys(data); e != nil {
				return request, e
			}
			decoder := json.NewDecoder(bytes.NewReader(data))
			decoder.DisallowUnknownFields()
			if e = decoder.Decode(&manifest); e != nil {
				return request, errors.New("上传参数不正确")
			}
			if (manifest.Mode != "single" && manifest.Mode != "batch") || manifest.Numbered == nil || !yearbookID.MatchString(manifest.RequestID) || len(manifest.Paths) == 0 || len(manifest.Paths) > yearbook.MaxFiles || (manifest.Mode == "single" && len(manifest.Paths) != 1) {
				return request, errors.New("上传参数不正确")
			}
			for _, name := range manifest.Paths {
				if !yearbookSafePath(name) {
					return request, errors.New("文件路径必须是安全的相对路径")
				}
			}
			seen = true
			request.Mode = manifest.Mode
			request.Numbered = *manifest.Numbered
			request.RequestID = manifest.RequestID
			continue
		}
		if !seen || part.FormName() != "files" || part.FileName() == "" || len(request.Files) >= len(manifest.Paths) {
			part.Close()
			return request, errors.New("上传文件与清单不一致")
		}
		limit := yearbook.MaxInput - size
		if request.Mode == "single" {
			limit = yearbook.MaxSingle
		}
		data, e := io.ReadAll(io.LimitReader(part, int64(limit)+1))
		part.Close()
		if e != nil {
			return request, e
		}
		if len(data) > limit {
			return request, &yearbook.Failure{Code: "limit_exceeded", Message: "单文件上限 20 MiB，批量上传总量上限 64 MiB"}
		}
		size += len(data)
		request.Files = append(request.Files, yearbook.Input{Name: manifest.Paths[len(request.Files)], Data: data})
	}
	if !seen || len(request.Files) != len(manifest.Paths) {
		return request, errors.New("上传内容不完整")
	}
	if request.Mode == "single" {
		file := request.Files[0]
		lower := strings.ToLower(file.Name)
		if (!strings.HasSuffix(lower, ".xls") && !strings.HasSuffix(lower, ".xlsx")) || (!bytes.HasPrefix(file.Data, []byte{'P', 'K'}) && !bytes.HasPrefix(file.Data, []byte{0xd0, 0xcf, 0x11, 0xe0, 0xa1, 0xb1, 0x1a, 0xe1})) {
			return request, &yearbook.Failure{Code: "format_not_supported", Message: "格式不支持，仅支持真实的 XLS、XLSX 文件"}
		}
	}
	return request, nil
}
