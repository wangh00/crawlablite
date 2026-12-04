package controllers

import (
	"context"
	"crawlablite.local/core/constants"
	"crawlablite.local/core/entity"
	"crawlablite.local/core/lifecycle"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/pythonenv"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

func pythonAdmin(c *gin.Context) bool {
	u := GetUserFromContextV2(c)
	t := contextAccessToken(c)
	if u == nil || u.Role != constants.RoleAdmin || (t != nil && t.Kind == "api" && (t.Scope != "full" || len(t.SpiderIDs) > 0)) {
		HandleErrorNoPrint(403, c, errors.New("仅管理员可修改节点上的Python环境；API令牌还需无限定的平台管理权限"))
		return false
	}
	if _, e := mutationBody(c); e != nil {
		accessError(c, e)
		return false
	}
	return true
}
func GetPythonEnvironments(c *gin.Context) {
	rows, e := service.NewModelServiceV2[models.PythonEnvironmentV2]().GetManyContext(c.Request.Context(), bson.M{"deleted": bson.M{"$ne": true}}, nil)
	if e != nil {
		accessError(c, e)
		return
	}
	if rows == nil {
		rows = []models.PythonEnvironmentV2{}
	}
	HandleSuccessWithData(c, rows)
}
func pythonEnv(c *gin.Context) (*models.PythonEnvironmentV2, error) {
	id, e := primitive.ObjectIDFromHex(c.Param("id"))
	if e != nil {
		return nil, e
	}
	row, e := service.NewModelServiceV2[models.PythonEnvironmentV2]().GetByIdContext(c.Request.Context(), id)
	if e == nil && row.Deleted {
		return nil, mongo.ErrNoDocuments
	}
	return row, e
}
func GetPythonEnvironment(c *gin.Context) {
	row, e := pythonEnv(c)
	if e != nil {
		accessError(c, e)
		return
	}
	HandleSuccessWithData(c, row)
}
func environmentBusy(ctx context.Context, id primitive.ObjectID) error {
	n, e := service.NewModelServiceV2[models.TaskV2]().Count(bson.M{"python_environment.id": id, "$or": []bson.M{{"status": bson.M{"$in": []string{"pending", "running"}}}, {"execution_claimed": true}}})
	if e != nil {
		return e
	}
	if n > 0 {
		return errors.New("该环境有运行或排队任务，请先停止相关任务")
	}
	return nil
}
func onlineEnvironmentNode(id primitive.ObjectID) (*models.NodeV2, error) {
	n, e := service.NewModelServiceV2[models.NodeV2]().GetById(id)
	if e != nil {
		return nil, e
	}
	if !n.Active || !n.Enabled || n.Status != constants.NodeStatusOnline || n.PythonRuntime == nil {
		return nil, errors.New("请选择已在线并支持环境管理的节点；旧Worker需升级后再使用")
	}
	return n, nil
}
func newEnvironmentJob(c *gin.Context, row *models.PythonEnvironmentV2, job models.PythonEnvironmentJobV2) (*models.PythonEnvironmentJobV2, error) {
	if row.Status == "queued" || row.Status == "running" {
		return nil, errors.New("该环境已有操作正在进行")
	}
	if _, e := onlineEnvironmentNode(row.NodeId); e != nil {
		return nil, e
	}
	if e := environmentBusy(c.Request.Context(), row.Id); e != nil {
		return nil, e
	}
	job.Id = primitive.NewObjectID()
	job.EnvironmentId = row.Id
	job.NodeId = row.NodeId
	job.Status = "queued"
	job.SetCreated(GetUserFromContextV2(c).Id)
	job.SetUpdated(GetUserFromContextV2(c).Id)
	svc := service.NewModelServiceV2[models.PythonEnvironmentV2]()
	result, e := svc.GetCol().GetCollection().UpdateOne(c.Request.Context(), bson.M{"_id": row.Id, "status": row.Status, "deleted": false}, bson.M{"$set": bson.M{"status": "queued", "last_job_id": job.Id, "error": "", "updated_ts": time.Now().UTC()}})
	if e != nil {
		return nil, e
	}
	if result.MatchedCount != 1 {
		return nil, errors.New("环境已变化，请刷新后重试")
	}
	if _, e = service.NewModelServiceV2[models.PythonEnvironmentJobV2]().InsertOne(job); e != nil {
		_ = svc.UpdateById(row.Id, bson.M{"$set": bson.M{"status": "error", "error": "创建安装任务失败"}})
		return nil, e
	}
	return &job, nil
}
func PostPythonEnvironment(c *gin.Context) {
	if !pythonAdmin(c) {
		return
	}
	var input struct {
		Name        string             `json:"name"`
		Description string             `json:"description"`
		NodeId      primitive.ObjectID `json:"node_id"`
		BasePython  string             `json:"base_python"`
		IndexURL    string             `json:"index_url"`
		WithSDK     *bool              `json:"with_sdk"`
	}
	if e := c.ShouldBindJSON(&input); e != nil {
		accessError(c, e)
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.IndexURL == "" {
		input.IndexURL = pythonenv.DefaultIndex
	}
	if len(input.Name) == 0 || len(input.Name) > 100 || len(input.Description) > 500 || strings.ContainsAny(input.Name, "\r\n\x00") || !pythonenv.ValidIndex(input.IndexURL) {
		accessError(c, errors.New("请检查名称、描述和软件源；软件源不得包含账号密码、查询参数或片段"))
		return
	}
	lifecycle.Gate.Lock()
	defer lifecycle.Gate.Unlock()
	n, e := onlineEnvironmentNode(input.NodeId)
	if e != nil {
		accessError(c, e)
		return
	}
	if input.BasePython != "" && input.BasePython != n.PythonRuntime.Executable {
		accessError(c, errors.New("只能使用节点当前公布的Python解释器，不自动下载其他Python版本"))
		return
	}
	svc := service.NewModelServiceV2[models.PythonEnvironmentV2]()
	count, e := svc.Count(bson.M{"node_id": n.Id, "name": input.Name, "deleted": false})
	if e != nil {
		accessError(c, e)
		return
	}
	if count > 0 {
		HandleErrorNoPrint(409, c, errors.New("该节点已有同名环境"))
		return
	}
	row := models.PythonEnvironmentV2{Name: input.Name, Description: input.Description, NodeId: n.Id, BasePython: n.PythonRuntime.Executable, PythonVersion: n.PythonRuntime.Version, IndexURL: input.IndexURL, WithSDK: input.WithSDK == nil || *input.WithSDK, Status: "new", Packages: []entity.PythonPackage{}}
	row.Id = primitive.NewObjectID()
	row.SetCreated(GetUserFromContextV2(c).Id)
	row.SetUpdated(GetUserFromContextV2(c).Id)
	if _, e = svc.InsertOne(row); e != nil {
		accessError(c, e)
		return
	}
	job, e := newEnvironmentJob(c, &row, models.PythonEnvironmentJobV2{Kind: "create"})
	if e != nil {
		accessError(c, e)
		return
	}
	HandleSuccessWithData(c, job)
}
func PutPythonEnvironment(c *gin.Context) {
	if !pythonAdmin(c) {
		return
	}
	var input struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		IndexURL    string `json:"index_url"`
	}
	if e := c.ShouldBindJSON(&input); e != nil {
		accessError(c, e)
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" || len(input.Name) > 100 || len(input.Description) > 500 || !pythonenv.ValidIndex(input.IndexURL) {
		accessError(c, errors.New("无效的环境名称或软件源"))
		return
	}
	lifecycle.Gate.Lock()
	defer lifecycle.Gate.Unlock()
	row, e := pythonEnv(c)
	if e != nil {
		accessError(c, e)
		return
	}
	if row.Status == "queued" || row.Status == "running" {
		HandleErrorNoPrint(409, c, errors.New("环境正在处理操作，请稍后修改"))
		return
	}
	svc := service.NewModelServiceV2[models.PythonEnvironmentV2]()
	n, e := svc.Count(bson.M{"_id": bson.M{"$ne": row.Id}, "node_id": row.NodeId, "name": input.Name, "deleted": false})
	if e != nil {
		accessError(c, e)
		return
	}
	if n > 0 {
		HandleErrorNoPrint(409, c, errors.New("该节点已有同名环境"))
		return
	}
	e = svc.UpdateById(row.Id, bson.M{"$set": bson.M{"name": input.Name, "description": input.Description, "index_url": input.IndexURL, "updated_ts": time.Now().UTC(), "updated_by": GetUserFromContextV2(c).Id}})
	if e != nil {
		accessError(c, e)
		return
	}
	HandleSuccess(c)
}
func PostPythonEnvironmentOperation(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !pythonAdmin(c) {
			return
		}
		var packages []string
		var upgrade struct {
			Expected string `json:"expected_sdk_version"`
			Target   string `json:"target_sdk_version"`
		}
		if kind == "upgrade-sdk" {
			if e := c.ShouldBindJSON(&upgrade); e != nil {
				accessError(c, e)
				return
			}
			if e := pythonenv.ValidateSDKUpgrade(upgrade.Expected, upgrade.Target); e != nil {
				accessError(c, e)
				return
			}
		}
		if kind == "install" {
			var input struct {
				Packages string `json:"packages"`
			}
			if e := c.ShouldBindJSON(&input); e != nil {
				accessError(c, e)
				return
			}
			var e error
			packages, e = pythonenv.ParsePackages(input.Packages)
			if e != nil {
				accessError(c, e)
				return
			}
		}
		lifecycle.Gate.Lock()
		defer lifecycle.Gate.Unlock()
		row, e := pythonEnv(c)
		if e != nil {
			accessError(c, e)
			return
		}
		if kind == "upgrade-sdk" {
			if !row.WithSDK || pythonenv.SDKVersionFromPackages(row.Packages) != upgrade.Expected || (upgrade.Expected == upgrade.Target && row.Status != "error") {
				HandleErrorNoPrint(409, c, errors.New("SDK状态已变化或已是当前兼容版本，请刷新库列表后重试"))
				return
			}
			n, err := onlineEnvironmentNode(row.NodeId)
			if err != nil || n.PythonRuntime.SDKUpgradeVersion != upgrade.Target {
				HandleErrorNoPrint(409, c, errors.New("所属节点未提供此SDK升级能力，请先升级该节点程序或镜像"))
				return
			}
		}
		if kind == "delete" {
			var input struct {
				ConfirmName string `json:"confirm_name"`
			}
			if e = c.ShouldBindJSON(&input); e != nil {
				accessError(c, e)
				return
			}
			if input.ConfirmName != row.Name {
				accessError(c, errors.New("请输入准确的环境名称确认删除"))
				return
			}
			n, e := service.NewModelServiceV2[models.SpiderV2]().Count(bson.M{"python_environment_id": row.Id})
			if e != nil {
				accessError(c, e)
				return
			}
			if n > 0 {
				HandleErrorNoPrint(409, c, errors.New("环境仍被爬虫引用，请先更换这些爬虫的环境"))
				return
			}
		}
		job, e := newEnvironmentJob(c, row, models.PythonEnvironmentJobV2{Kind: kind, Packages: packages, ExpectedSDKVersion: upgrade.Expected, TargetSDKVersion: upgrade.Target})
		if e != nil {
			HandleErrorNoPrint(409, c, e)
			return
		}
		HandleSuccessWithData(c, job)
	}
}
func GetPythonEnvironmentJob(c *gin.Context) {
	id, e := primitive.ObjectIDFromHex(c.Param("job_id"))
	if e != nil {
		accessError(c, e)
		return
	}
	job, e := service.NewModelServiceV2[models.PythonEnvironmentJobV2]().GetByIdContext(c.Request.Context(), id)
	if e != nil {
		accessError(c, e)
		return
	}
	HandleSuccessWithData(c, job)
}

// Trusted node channel. The existing cluster key is required, but no user/API
// token is exposed to pip and these routes do not accept arbitrary commands.
func PollPythonEnvironmentJob(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 3*1024*1024)
	var input struct {
		NodeKey string               `json:"node_key"`
		AgentId string               `json:"agent_id"`
		Runtime entity.PythonRuntime `json:"runtime"`
	}
	if e := c.ShouldBindJSON(&input); e != nil {
		accessError(c, e)
		return
	}
	if len(input.AgentId) != 32 || len(input.Runtime.Executable) > 500 || len(input.Runtime.Version) > 50 || len(input.Runtime.SDKUpgradeVersion) > 32 || strings.ContainsAny(input.Runtime.SDKUpgradeVersion, "\r\n\x00") {
		accessError(c, errors.New("invalid node capability"))
		return
	}
	n, e := service.NewModelServiceV2[models.NodeV2]().GetOne(bson.M{"key": input.NodeKey, "active": true, "enabled": true}, nil)
	if e != nil {
		accessError(c, e)
		return
	}
	jobs := service.NewModelServiceV2[models.PythonEnvironmentJobV2]()
	envs := service.NewModelServiceV2[models.PythonEnvironmentV2]()
	if n.PythonAgentId != input.AgentId {
		old, _ := jobs.GetMany(bson.M{"node_id": n.Id, "status": "running"}, nil)
		for _, j := range old {
			if j.AgentId == input.AgentId {
				continue
			}
			_ = envs.UpdateOne(bson.M{"_id": j.EnvironmentId, "last_job_id": j.Id}, bson.M{"$set": bson.M{"status": "error", "error": "节点重启中断操作；未自动重复安装，请检查环境后重试"}})
			_ = jobs.UpdateById(j.Id, bson.M{"$set": bson.M{"status": "failed", "error": "节点重启中断操作", "finished_ts": time.Now().UTC()}})
		}
	}
	if n.PythonAgentId != input.AgentId || n.PythonRuntime == nil || *n.PythonRuntime != input.Runtime {
		if e = service.NewModelServiceV2[models.NodeV2]().UpdateById(n.Id, bson.M{"$set": bson.M{"python_agent_id": input.AgentId, "python_runtime": input.Runtime}}); e != nil {
			accessError(c, e)
			return
		}
	}
	random := make([]byte, 16)
	if _, e = rand.Read(random); e != nil {
		accessError(c, e)
		return
	}
	lease := hex.EncodeToString(random)
	var job models.PythonEnvironmentJobV2
	e = jobs.GetCol().GetCollection().FindOneAndUpdate(c.Request.Context(), bson.M{"node_id": n.Id, "status": "queued"}, bson.M{"$set": bson.M{"status": "running", "agent_id": input.AgentId, "lease": lease, "started_ts": time.Now().UTC(), "phase": "starting"}}, options.FindOneAndUpdate().SetSort(bson.D{{Key: "created_ts", Value: 1}}).SetReturnDocument(options.After)).Decode(&job)
	if errors.Is(e, mongo.ErrNoDocuments) {
		HandleSuccessWithData(c, nil)
		return
	}
	if e != nil {
		accessError(c, e)
		return
	}
	row, e := envs.GetById(job.EnvironmentId)
	if e != nil {
		accessError(c, e)
		return
	}
	_ = envs.UpdateById(row.Id, bson.M{"$set": bson.M{"status": "running"}})
	HandleSuccessWithData(c, pythonenv.AgentJob{Job: job, Environment: *row, Lease: lease, Files: job.Files})
}
func ReportPythonEnvironmentJob(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 3*1024*1024)
	var result pythonenv.AgentResult
	if e := c.ShouldBindJSON(&result); e != nil {
		accessError(c, e)
		return
	}
	if result.LogOffset < 0 || result.LogOffset > (1<<60) || !utf8.ValidString(result.Logs) || len(result.Logs) > pythonenv.LogLimit || len(result.Error) > 2000 || len(result.Packages) > 2000 || (result.Status != "succeeded" && result.Status != "failed") {
		accessError(c, errors.New("invalid operation result"))
		return
	}
	n, e := service.NewModelServiceV2[models.NodeV2]().GetOne(bson.M{"key": result.NodeKey}, nil)
	if e != nil {
		accessError(c, e)
		return
	}
	jobs := service.NewModelServiceV2[models.PythonEnvironmentJobV2]()
	job, e := jobs.GetById(result.JobId)
	if e != nil {
		accessError(c, e)
		return
	}
	if job.NodeId != n.Id || job.Lease != result.Lease || result.Lease == "" {
		HandleErrorNoPrint(409, c, errors.New("stale environment lease"))
		return
	}
	if job.Status == result.Status {
		HandleSuccess(c)
		return
	}
	if job.Status != "running" {
		HandleErrorNoPrint(409, c, errors.New("operation was interrupted"))
		return
	}
	status := "error"
	if result.Status == "succeeded" {
		status = "ready"
		if job.Kind == "delete" {
			status = "deleted"
		}
	}
	fields := bson.M{"status": status, "error": result.Error, "updated_ts": time.Now().UTC()}
	if status == "ready" {
		fields["packages"] = result.Packages
		fields["python_version"] = result.PythonVersion
	}
	if status == "deleted" {
		fields["deleted"] = true
	}
	if e = service.NewModelServiceV2[models.PythonEnvironmentV2]().UpdateOne(bson.M{"_id": job.EnvironmentId, "last_job_id": job.Id}, bson.M{"$set": fields}); e != nil {
		accessError(c, e)
		return
	}
	phase := "failed"
	if result.Status == "succeeded" {
		phase = "completed"
	}
	if result.LogOffset < int64(len(result.Logs)) {
		result.LogOffset = int64(len(result.Logs))
	} // v0.2.19 nodes send final logs only.
	if e = jobs.UpdateById(job.Id, bson.M{"$set": bson.M{"status": result.Status, "logs": result.Logs, "phase": phase, "log_offset": result.LogOffset, "log_truncated": result.LogTruncated || result.LogOffset > pythonenv.LogLimit, "log_updated_ts": time.Now().UTC(), "error": result.Error, "finished_ts": time.Now().UTC()}}); e != nil {
		accessError(c, e)
		return
	}
	HandleSuccess(c)
}

func GetSpiderRequirements(c *gin.Context) {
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
	root, e := spiderWorkspace(c)
	if e != nil {
		accessError(c, e)
		return
	}
	paths, e := pythonenv.Discover(root)
	if e != nil {
		accessError(c, e)
		return
	}
	reports := []entity.RequirementReport{}
	for _, p := range paths {
		report, e := pythonenv.ScanRequirements(root, p)
		if e != nil {
			report = entity.RequirementReport{Path: p, Installable: false, Issues: []entity.RequirementIssue{{Path: p, Code: "invalid_include_or_file"}}}
		}
		reports = append(reports, report)
	}
	HandleSuccessWithData(c, gin.H{"environment_id": s.PythonEnvironmentId, "files": reports})
}
func PostSpiderRequirementsInstall(c *gin.Context) {
	if !pythonAdmin(c) {
		return
	}
	var input struct {
		EnvironmentId primitive.ObjectID `json:"environment_id"`
		Path          string             `json:"path"`
		Digest        string             `json:"digest"`
	}
	if e := c.ShouldBindJSON(&input); e != nil {
		accessError(c, e)
		return
	}
	lifecycle.Gate.Lock()
	defer lifecycle.Gate.Unlock()
	id, e := primitive.ObjectIDFromHex(c.Param("id"))
	if e != nil {
		accessError(c, e)
		return
	}
	s, e := service.NewModelServiceV2[models.SpiderV2]().GetById(id)
	if e != nil {
		accessError(c, e)
		return
	}
	if s.PythonEnvironmentId.IsZero() || s.PythonEnvironmentId != input.EnvironmentId {
		HandleErrorNoPrint(409, c, errors.New("请先保存爬虫的环境选择，再扫描并安装"))
		return
	}
	root, e := spiderWorkspace(c)
	if e != nil {
		accessError(c, e)
		return
	}
	report, e := pythonenv.ScanRequirements(root, input.Path)
	if e != nil {
		accessError(c, e)
		return
	}
	if !report.Installable {
		accessError(c, errors.New("requirements包含不支持的URL、本地路径或pip选项，请整理后重新扫描"))
		return
	}
	if report.Digest != input.Digest {
		HandleErrorNoPrint(409, c, errors.New("requirements或引用文件已改变，请重新扫描"))
		return
	}
	row, e := service.NewModelServiceV2[models.PythonEnvironmentV2]().GetById(s.PythonEnvironmentId)
	if e != nil || row.Deleted {
		accessError(c, fmt.Errorf("所选环境不存在"))
		return
	}
	job, e := newEnvironmentJob(c, row, models.PythonEnvironmentJobV2{Kind: "install", RequirementPath: input.Path, RequirementDigest: report.Digest, Files: report.Files})
	if e != nil {
		HandleErrorNoPrint(http.StatusConflict, c, e)
		return
	}
	HandleSuccessWithData(c, job)
}

// Full-tail snapshots are resumable after a missed update. The lease, node,
// running status and strictly increasing sequence protect final or newer logs.
func ReportPythonEnvironmentProgress(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 512*1024)
	var p pythonenv.AgentProgress
	if e := c.ShouldBindJSON(&p); e != nil {
		accessError(c, e)
		return
	}
	if p.Sequence <= 0 || p.Sequence > (1<<60) || p.LogOffset < int64(len(p.Logs)) || p.LogOffset > (1<<60) || len(p.Logs) > pythonenv.LogLimit || !utf8.ValidString(p.Logs) || !pythonenv.ValidPhase(p.Phase) {
		accessError(c, errors.New("invalid operation progress"))
		return
	}
	id, e := primitive.ObjectIDFromHex(p.JobId)
	if e != nil {
		accessError(c, e)
		return
	}
	n, e := service.NewModelServiceV2[models.NodeV2]().GetOne(bson.M{"key": p.NodeKey}, nil)
	if e != nil {
		accessError(c, e)
		return
	}
	jobs := service.NewModelServiceV2[models.PythonEnvironmentJobV2]()
	job, e := jobs.GetByIdContext(c.Request.Context(), id)
	if e != nil {
		accessError(c, e)
		return
	}
	if job.NodeId != n.Id || job.Lease != p.Lease || p.Lease == "" || job.Status != "running" {
		HandleErrorNoPrint(409, c, errors.New("stale environment lease or completed operation"))
		return
	}
	if p.Sequence <= job.LogSequence {
		HandleSuccess(c)
		return
	}
	filter := bson.M{"_id": id, "node_id": n.Id, "lease": p.Lease, "status": "running", "$or": []bson.M{{"log_sequence": bson.M{"$exists": false}}, {"log_sequence": bson.M{"$lt": p.Sequence}}}}
	fields := bson.M{"logs": p.Logs, "phase": p.Phase, "log_sequence": p.Sequence, "log_offset": p.LogOffset, "log_truncated": p.LogOffset > pythonenv.LogLimit, "log_updated_ts": time.Now().UTC()}
	result, e := jobs.GetCol().GetCollection().UpdateOne(c.Request.Context(), filter, bson.M{"$set": fields})
	if e != nil {
		accessError(c, e)
		return
	}
	if result.MatchedCount != 1 {
		HandleErrorNoPrint(409, c, errors.New("operation progress was superseded"))
		return
	}
	HandleSuccess(c)
}
