// Package yearbook provides bounded, ephemeral conversion jobs, not crawler tasks.
package yearbook

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"
	"sync"
	"time"
)

const (
	MaxInput  = 64 << 20
	MaxSingle = 20 << 20
	MaxOutput = 32 << 20
	MaxFiles  = 500
	MaxHeld   = 160 << 20
	Retention = 15 * time.Minute
)

var ErrBusy = errors.New("工具队列或内存空间已满，请清除已完成结果后稍后重试")
var ErrNotFound = errors.New("解析记录已过期、已清除或无权访问，请重新导入")
var ErrConflict = errors.New("该请求标识已用于其它内容，请重新选择文件")

type Input struct {
	Name string `json:"name"`
	Data []byte `json:"-"`
}
type Request struct {
	Mode      string  `json:"mode"`
	Numbered  bool    `json:"numbered"`
	RequestID string  `json:"request_id"`
	Files     []Input `json:"-"`
}
type Progress struct {
	Phase     string `json:"phase"`
	Total     int    `json:"total"`
	Completed int    `json:"completed"`
	Current   string `json:"current"`
	Success   int    `json:"success"`
	Failed    int    `json:"failed"`
	Ignored   int    `json:"ignored"`
}
type View struct {
	ID        string     `json:"id"`
	RequestID string     `json:"request_id"`
	Mode      string     `json:"mode"`
	Status    string     `json:"status"`
	Progress  Progress   `json:"progress"`
	Filename  string     `json:"filename"`
	Size      int        `json:"size"`
	Report    *Report    `json:"report,omitempty"`
	Error     string     `json:"error,omitempty"`
	ErrorCode string     `json:"error_code,omitempty"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}
type Failure struct{ Code, Message string }

func (e *Failure) Error() string { return e.Message }

type RunOutput struct {
	Data   []byte
	Report *Report
}
type Runner func(context.Context, Request, func(Progress)) (RunOutput, error)
type job struct {
	running       bool
	view          View
	owner, digest string
	request       Request
	cost          int
	result        []byte
	ctx           context.Context
	cancel        context.CancelFunc
}
type Manager struct {
	mu     sync.Mutex
	jobs   map[string]*job
	used   int
	queue  chan *job
	ctx    context.Context
	stop   context.CancelFunc
	runner Runner
}

func NewManager(runner Runner) *Manager {
	ctx, stop := context.WithCancel(context.Background())
	m := &Manager{jobs: map[string]*job{}, queue: make(chan *job, 3), ctx: ctx, stop: stop, runner: runner}
	go m.work()
	return m
}
func (m *Manager) Close() {
	m.stop()
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, j := range m.jobs {
		j.cancel()
	}
}
func active(status string) bool { return status == "queued" || status == "running" }
func (m *Manager) sweep() {
	now := time.Now()
	for id, j := range m.jobs {
		if j.view.ExpiresAt != nil && now.After(*j.view.ExpiresAt) {
			m.used -= j.cost
			delete(m.jobs, id)
			j.result = nil
		}
	}
}
func fingerprint(req Request) string {
	h := sha256.New()
	h.Write([]byte(fmt.Sprintf("%s:%t", req.Mode, req.Numbered)))
	for _, f := range req.Files {
		b, _ := json.Marshal([]any{f.Name, len(f.Data)})
		h.Write(b)
		h.Write(f.Data)
	}
	return hex.EncodeToString(h.Sum(nil))
}
func (m *Manager) Submit(owner string, req Request) (View, error) {
	if owner == "" || (req.Mode != "single" && req.Mode != "batch") || len(req.Files) == 0 || len(req.Files) > MaxFiles || (req.Mode == "single" && len(req.Files) != 1) || len(req.RequestID) != 32 {
		return View{}, errors.New("解析参数不正确")
	}
	size := 0
	for _, f := range req.Files {
		size += len(f.Data)
	}
	if size > MaxInput || (req.Mode == "single" && size > MaxSingle) {
		return View{}, ErrBusy
	}
	digest := fingerprint(req)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sweep()
	if m.ctx.Err() != nil {
		return View{}, ErrBusy
	}
	for id, j := range m.jobs {
		if j.owner == owner && j.view.RequestID != req.RequestID && !j.running && !active(j.view.Status) && len(j.result) == 0 {
			m.used -= j.cost
			delete(m.jobs, id)
		}
	}
	count := 0
	owned := 0
	for _, j := range m.jobs {
		if j.owner == owner && j.view.RequestID == req.RequestID {
			if j.digest != digest {
				return View{}, ErrConflict
			}
			return j.view, nil
		}
		if j.owner == owner {
			owned++
		}
		if active(j.view.Status) {
			count++
			if j.owner == owner {
				return View{}, errors.New("已有解析正在进行，请先完成或取消")
			}
		}
	}
	cost := MaxOutput + maxReportHeld
	for _, f := range req.Files {
		cost += len(f.Data)
	}
	if count >= 3 || owned >= 4 || len(m.jobs) >= 64 || m.used+cost > MaxHeld {
		return View{}, ErrBusy
	}
	var random [16]byte
	if _, e := rand.Read(random[:]); e != nil {
		return View{}, e
	}
	id := hex.EncodeToString(random[:])
	ctx, cancel := context.WithCancel(m.ctx)
	name := "年鉴解析结果.zip"
	if req.Mode == "single" {
		name = strings.TrimSuffix(path.Base(req.Files[0].Name), path.Ext(req.Files[0].Name)) + "_parsed.xlsx"
	}
	j := &job{owner: owner, digest: digest, request: req, cost: cost, ctx: ctx, cancel: cancel,
		view: View{ID: id, RequestID: req.RequestID, Mode: req.Mode, Status: "queued", Filename: name, Progress: Progress{Phase: "queued"}}}
	select {
	case m.queue <- j:
		m.jobs[id] = j
		m.used += cost
		return j.view, nil
	default:
		cancel()
		return View{}, ErrBusy
	}
}
func (m *Manager) Get(owner, id, requestID string) (View, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sweep()
	if id != "" {
		j := m.jobs[id]
		if j != nil && j.owner == owner {
			return j.view, nil
		}
	} else if requestID != "" {
		for _, j := range m.jobs {
			if j.owner == owner && j.view.RequestID == requestID {
				return j.view, nil
			}
		}
	}
	return View{}, ErrNotFound
}
func (m *Manager) Download(owner, id string) ([]byte, View, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sweep()
	j := m.jobs[id]
	if j == nil || j.owner != owner {
		return nil, View{}, ErrNotFound
	}
	if len(j.result) == 0 {
		return nil, j.view, errors.New("结果尚未生成或已清除")
	}
	return j.result, j.view, nil
}
func (m *Manager) Cancel(owner, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sweep()
	j := m.jobs[id]
	if j == nil || j.owner != owner {
		return ErrNotFound
	}
	j.cancel()
	if !j.running {
		m.used -= j.cost
		j.cost = 0
		j.request.Files = nil
		j.result = nil
	}
	j.view.Status = "cancelled"
	j.view.Progress.Phase = "cancelled"
	j.view.Size = 0
	j.view.Report = nil
	expires := time.Now().Add(Retention)
	j.view.ExpiresAt = &expires
	return nil
}
func (m *Manager) work() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-m.ctx.Done():
			return
		case <-ticker.C:
			m.mu.Lock()
			m.sweep()
			m.mu.Unlock()
		case j := <-m.queue:
			m.mu.Lock()
			if j.view.Status != "queued" {
				m.mu.Unlock()
				continue
			}
			j.view.Status = "running"
			j.running = true
			request := j.request
			m.mu.Unlock()
			ctx, cancel := context.WithTimeout(j.ctx, 5*time.Minute)
			output, err := m.runner(ctx, request, func(p Progress) {
				if p.Total < 0 || p.Total > 1500 || p.Completed < 0 || p.Completed > p.Total || p.Success < 0 || p.Failed < 0 || p.Ignored < 0 || len(p.Current) > 2048 {
					return
				}
				m.mu.Lock()
				defer m.mu.Unlock()
				if j.view.Status == "running" {
					j.view.Progress = p
				}
			})
			deadline := errors.Is(ctx.Err(), context.DeadlineExceeded)
			cancel()
			j.cancel()
			m.mu.Lock()
			j.running = false
			m.used -= j.cost
			j.cost = 0
			j.request.Files = nil
			if j.view.Status != "cancelled" {
				j.view.Status = "failed"
				j.view.ErrorCode = "execution_failed"
				j.view.Error = "工具未返回有效结果，请重试"
				if err != nil {
					var f *Failure
					if errors.As(err, &f) {
						j.view.ErrorCode = f.Code
						j.view.Error = f.Message
					} else {
						j.view.ErrorCode = "execution_failed"
						j.view.Error = "工具执行失败，请重试或联系管理员检查运行环境"
					}
				}
				if deadline {
					j.view.ErrorCode = "timeout"
					j.view.Error = "处理超过 5 分钟，请减少文件数量后重试"
				}
				if err == nil && len(output.Data) > 0 && len(output.Data) <= MaxOutput {
					j.result = output.Data
					j.cost = len(output.Data)
					j.view.Size = len(output.Data)
					j.view.Status = "finished"
					j.view.ErrorCode = ""
					j.view.Error = ""
					if j.view.Progress.Failed > 0 {
						j.view.Status = "partial"
						if j.view.Progress.Success == 0 {
							j.view.Status = "failed"
							j.view.Error = "未产生可导出数据，可下载处理报告查看原因"
						}
					}
					p, r := j.view.Progress, output.Report
					if request.Mode == "batch" && r != nil && p.Phase == "finished" &&
						r.total() == p.Total && p.Completed == p.Total && r.Success == p.Success && r.Review+r.Failed == p.Failed {
						j.view.Report = r
					}
				} else if request.Mode == "single" && !deadline && output.Report != nil {
					j.view.Report = output.Report
				}
				if j.view.Report != nil {
					j.cost += j.view.Report.held
				}
			}
			m.used += j.cost
			expires := time.Now().Add(Retention)
			j.view.ExpiresAt = &expires
			m.mu.Unlock()
		}
	}
}
