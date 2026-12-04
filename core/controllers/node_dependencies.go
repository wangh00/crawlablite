package controllers

import (
	"context"
	"crawlablite.local/core/constants"
	"crawlablite.local/core/entity"
	"crawlablite.local/core/lifecycle"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/nodeenv"
	"crawlablite.local/core/pythonenv"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var errNpmBusy = errors.New("该爬虫正在安装npm依赖，完成后再修改或删除项目")

func npmAdmin(c *gin.Context) bool {
	u := GetUserFromContextV2(c)
	t := contextAccessToken(c)
	if u == nil || u.Role != constants.RoleAdmin || (t != nil && t.Kind == "api" && (t.Scope != "full" || len(t.SpiderIDs) > 0)) {
		HandleErrorNoPrint(403, c, errors.New("仅管理员可安装节点上的npm依赖；API令牌还需无限定的平台管理权限"))
		return false
	}
	if _, e := mutationBody(c); e != nil {
		accessError(c, e)
		return false
	}
	return true
}

func GetSpiderNodeManifests(c *gin.Context) {
	id, e := primitive.ObjectIDFromHex(c.Param("id"))
	if e != nil {
		accessError(c, e)
		return
	}
	s, e := requireSpiderManager(c, id)
	if e != nil {
		accessError(c, e)
		return
	}
	if !s.GitId.IsZero() {
		accessError(c, errors.New("Git关联目录暂不支持一键npm安装，请使用独立上传的爬虫项目"))
		return
	}
	root, e := spiderWorkspace(c)
	if e != nil {
		accessError(c, e)
		return
	}
	paths, e := nodeenv.Discover(root)
	if e != nil {
		accessError(c, e)
		return
	}
	reports := []entity.NodeManifest{}
	for _, p := range paths {
		r, e := nodeenv.Scan(root, p)
		if e != nil {
			r = entity.NodeManifest{Path: p, Issues: []string{"invalid_manifest"}, Installable: false}
		}
		reports = append(reports, r)
	}
	HandleSuccessWithData(c, gin.H{"files": reports})
}

func GetSpiderNodeDependencies(c *gin.Context) {
	id, e := primitive.ObjectIDFromHex(c.Param("id"))
	if e != nil {
		accessError(c, e)
		return
	}
	if _, e = requireSpiderManager(c, id); e != nil {
		accessError(c, e)
		return
	}
	rows, e := service.NewModelServiceV2[models.NodeDependencyV2]().GetManyContext(c.Request.Context(), bson.M{"spider_id": id}, nil)
	if e != nil {
		accessError(c, e)
		return
	}
	if rows == nil {
		rows = []models.NodeDependencyV2{}
	}
	HandleSuccessWithData(c, rows)
}

func nodeProjectBusy(id primitive.ObjectID) error {
	n, e := service.NewModelServiceV2[models.TaskV2]().Count(bson.M{"spider_id": id, "$or": []bson.M{{"status": bson.M{"$in": []string{"pending", "running"}}}, {"execution_claimed": true}}})
	if e != nil {
		return e
	}
	if n > 0 {
		return errors.New("该爬虫有运行或排队任务，请先结束相关任务再安装npm依赖")
	}
	return nil
}

func PostSpiderNodeInstall(c *gin.Context) {
	if !npmAdmin(c) {
		return
	}
	var input struct {
		NodeId   primitive.ObjectID `json:"node_id"`
		Path     string             `json:"path"`
		Digest   string             `json:"digest"`
		Registry string             `json:"registry"`
	}
	if e := c.ShouldBindJSON(&input); e != nil {
		accessError(c, e)
		return
	}
	if input.Registry == "" {
		input.Registry = nodeenv.DefaultRegistry
	}
	if !nodeenv.ValidRegistry(input.Registry) || !regexp.MustCompile(`^[a-f0-9]{64}$`).MatchString(input.Digest) {
		accessError(c, errors.New("请检查npm软件源与扫描摘要"))
		return
	}
	lifecycle.Gate.Lock()
	defer lifecycle.Gate.Unlock()
	id, e := primitive.ObjectIDFromHex(c.Param("id"))
	if e != nil {
		accessError(c, e)
		return
	}
	s, e := requireSpiderManager(c, id)
	if e != nil {
		accessError(c, e)
		return
	}
	if !s.GitId.IsZero() {
		accessError(c, errors.New("Git关联目录暂不支持一键npm安装"))
		return
	}
	n, e := service.NewModelServiceV2[models.NodeV2]().GetById(input.NodeId)
	if e != nil {
		accessError(c, e)
		return
	}
	if !n.Active || !n.Enabled || n.Status != constants.NodeStatusOnline || n.NodeRuntime == nil || n.NodeRuntime.Status != "ready" || n.NodeRuntime.NpmVersion == "" {
		HandleErrorNoPrint(409, c, errors.New("请选择在线且已上报Node.js/npm能力的节点；旧节点需升级"))
		return
	}
	if e = nodeProjectBusy(id); e != nil {
		HandleErrorNoPrint(409, c, e)
		return
	}
	if busy, e := nodeenv.Active(c.Request.Context(), id); e != nil {
		accessError(c, e)
		return
	} else if busy {
		HandleErrorNoPrint(409, c, errors.New("该项目已有npm安装操作，请勿重复提交"))
		return
	}
	root, e := spiderWorkspace(c)
	if e != nil {
		accessError(c, e)
		return
	}
	report, e := nodeenv.Scan(root, input.Path)
	if e != nil {
		accessError(c, e)
		return
	}
	if !report.Installable {
		accessError(c, errors.New("npm清单包含暂不支持的本地/URL/Git依赖、workspaces或配置，请整理后重新扫描"))
		return
	}
	if report.Digest != input.Digest {
		HandleErrorNoPrint(409, c, errors.New("package.json或锁文件已变化，请重新扫描"))
		return
	}
	h := sha256.Sum256([]byte(id.Hex() + ":" + n.Id.Hex() + ":" + input.Path))
	var dependencyId primitive.ObjectID
	copy(dependencyId[:], h[:12])
	job := models.NodeDependencyJobV2{DependencyId: dependencyId, SpiderId: id, NodeId: n.Id, RequirementPath: input.Path, Digest: report.Digest, Registry: input.Registry, Command: report.Command, Kind: "install", Status: "queued", Files: report.Files}
	job.Id = primitive.NewObjectID()
	job.SetCreated(GetUserFromContextV2(c).Id)
	job.SetUpdated(GetUserFromContextV2(c).Id)
	state := models.NodeDependencyV2{SpiderId: id, NodeId: n.Id, Path: input.Path, Packages: []entity.PythonPackage{}}
	state.Id = dependencyId
	state.SetCreated(GetUserFromContextV2(c).Id)
	state.SetUpdated(GetUserFromContextV2(c).Id)
	states := service.NewModelServiceV2[models.NodeDependencyV2]()
	// Create indexes only after an explicit install request, not on page entry or
	// runtime reporting. No unused per-project collection is created by scanning.
	_, e = service.NewModelServiceV2[models.NodeDependencyJobV2]().GetCol().GetCollection().Indexes().CreateMany(c.Request.Context(), []mongo.IndexModel{
		{Keys: bson.D{{Key: "node_id", Value: 1}, {Key: "status", Value: 1}, {Key: "created_ts", Value: 1}}},
		{Keys: bson.D{{Key: "spider_id", Value: 1}, {Key: "status", Value: 1}}},
	})
	if e != nil {
		accessError(c, e)
		return
	}
	_, e = states.GetCol().GetCollection().Indexes().CreateOne(c.Request.Context(), mongo.IndexModel{Keys: bson.D{{Key: "spider_id", Value: 1}, {Key: "node_id", Value: 1}, {Key: "path", Value: 1}}, Options: options.Index().SetUnique(true)})
	if e != nil {
		accessError(c, e)
		return
	}
	_, e = states.GetCol().GetCollection().UpdateOne(c.Request.Context(), bson.M{"_id": dependencyId, "spider_id": id, "node_id": n.Id, "path": input.Path}, bson.M{"$setOnInsert": state}, options.Update().SetUpsert(true))
	if e != nil {
		accessError(c, e)
		return
	}
	e = states.UpdateById(dependencyId, bson.M{"$set": bson.M{"status": "queued", "last_job_id": job.Id, "registry": job.Registry, "digest": job.Digest, "error": "", "updated_ts": time.Now().UTC()}})
	if e != nil {
		accessError(c, e)
		return
	}
	if _, e = service.NewModelServiceV2[models.NodeDependencyJobV2]().InsertOne(job); e != nil {
		_ = states.UpdateById(dependencyId, bson.M{"$set": bson.M{"status": "error", "error": "创建npm安装任务失败，请重试"}})
		accessError(c, e)
		return
	}
	HandleSuccessWithData(c, job)
}

func GetNodeDependencyJob(c *gin.Context) {
	id, e := primitive.ObjectIDFromHex(c.Param("job_id"))
	if e != nil {
		accessError(c, e)
		return
	}
	job, e := service.NewModelServiceV2[models.NodeDependencyJobV2]().GetByIdContext(c.Request.Context(), id)
	if e != nil {
		accessError(c, e)
		return
	}
	if _, e = requireSpiderManager(c, job.SpiderId); e != nil {
		accessError(c, e)
		return
	}
	if !tokenAllowsSpider(c, job.SpiderId) {
		accessError(c, errOwnership)
		return
	}
	HandleSuccessWithData(c, job)
}

func validNodeRuntime(r entity.NodeRuntime) bool {
	if len(r.Executable) > 500 || len(r.NpmExecutable) > 500 || len(r.Version) > 50 || len(r.NpmVersion) > 50 {
		return false
	}
	if strings.ContainsAny(r.Executable+r.NpmExecutable, "\x00\r\n") {
		return false
	}
	if r.Status != "ready" && r.Status != "missing" && r.Status != "error" {
		return false
	}
	if r.NpmVersion != "" && (!regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(r.NpmVersion) || r.NpmExecutable == "") {
		return false
	}
	return r.Status != "ready" || (r.Executable != "" && regexp.MustCompile(`^v\d+\.\d+\.\d+$`).MatchString(r.Version))
}

func PollNodeDependencyJob(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16*1024)
	var input struct {
		NodeKey string             `json:"node_key"`
		AgentId string             `json:"agent_id"`
		Runtime entity.NodeRuntime `json:"runtime"`
	}
	if e := c.ShouldBindJSON(&input); e != nil {
		accessError(c, e)
		return
	}
	if !regexp.MustCompile(`^[a-f0-9]{32}$`).MatchString(input.AgentId) || !validNodeRuntime(input.Runtime) {
		accessError(c, errors.New("invalid Node capability"))
		return
	}
	lifecycle.Gate.Lock()
	defer lifecycle.Gate.Unlock()
	n, e := service.NewModelServiceV2[models.NodeV2]().GetOne(bson.M{"key": input.NodeKey, "active": true, "enabled": true}, nil)
	if e != nil {
		accessError(c, e)
		return
	}
	jobs := service.NewModelServiceV2[models.NodeDependencyJobV2]()
	states := service.NewModelServiceV2[models.NodeDependencyV2]()
	if n.NodeAgentId != input.AgentId {
		old, e := jobs.GetMany(bson.M{"node_id": n.Id, "status": "running"}, nil)
		if e != nil {
			accessError(c, e)
			return
		}
		for _, j := range old {
			if j.AgentId == input.AgentId {
				continue
			}
			msg := "节点重启中断npm安装，未自动重试；请重新扫描并安装"
			if e = states.UpdateOne(bson.M{"_id": j.DependencyId, "last_job_id": j.Id}, bson.M{"$set": bson.M{"status": "error", "error": msg}}); e != nil {
				accessError(c, e)
				return
			}
			if e = jobs.UpdateById(j.Id, bson.M{"$set": bson.M{"status": "failed", "phase": "failed", "error": msg, "finished_ts": time.Now().UTC()}}); e != nil {
				accessError(c, e)
				return
			}
		}
	}
	if e = service.NewModelServiceV2[models.NodeV2]().UpdateById(n.Id, bson.M{"$set": bson.M{"node_agent_id": input.AgentId, "node_runtime": input.Runtime, "node_runtime_ts": time.Now().UTC()}}); e != nil {
		accessError(c, e)
		return
	}
	if input.Runtime.Status != "ready" || input.Runtime.NpmVersion == "" {
		HandleSuccessWithData(c, nil)
		return
	}
	var running models.NodeDependencyJobV2
	if e = jobs.GetCol().GetCollection().FindOne(c.Request.Context(), bson.M{"node_id": n.Id, "status": "running"}).Decode(&running); e == nil {
		HandleSuccessWithData(c, nil)
		return
	} else if !errors.Is(e, mongo.ErrNoDocuments) {
		accessError(c, e)
		return
	}
	random := make([]byte, 16)
	if _, e = rand.Read(random); e != nil {
		accessError(c, e)
		return
	}
	lease := hex.EncodeToString(random)
	var job models.NodeDependencyJobV2
	e = jobs.GetCol().GetCollection().FindOneAndUpdate(c.Request.Context(), bson.M{"node_id": n.Id, "status": "queued"}, bson.M{"$set": bson.M{"status": "running", "agent_id": input.AgentId, "lease": lease, "started_ts": time.Now().UTC(), "phase": "starting"}}, options.FindOneAndUpdate().SetSort(bson.D{{Key: "created_ts", Value: 1}}).SetReturnDocument(options.After)).Decode(&job)
	if errors.Is(e, mongo.ErrNoDocuments) {
		HandleSuccessWithData(c, nil)
		return
	}
	if e != nil {
		accessError(c, e)
		return
	}
	if e = states.UpdateOne(bson.M{"_id": job.DependencyId, "last_job_id": job.Id}, bson.M{"$set": bson.M{"status": "running"}}); e != nil {
		accessError(c, e)
		return
	}
	HandleSuccessWithData(c, nodeenv.AgentJob{Job: job, Files: job.Files, Lease: lease})
}

func npmLease(c *gin.Context, nodeKey, jobId, lease string) (*models.NodeDependencyJobV2, error) {
	id, e := primitive.ObjectIDFromHex(jobId)
	if e != nil {
		return nil, e
	}
	n, e := service.NewModelServiceV2[models.NodeV2]().GetOne(bson.M{"key": nodeKey}, nil)
	if e != nil {
		return nil, e
	}
	j, e := service.NewModelServiceV2[models.NodeDependencyJobV2]().GetByIdContext(c.Request.Context(), id)
	if e != nil {
		return nil, e
	}
	if j.NodeId != n.Id || lease == "" || j.Lease != lease || j.Status != "running" || j.AgentId != n.NodeAgentId {
		return nil, errors.New("stale npm lease or completed operation")
	}
	return j, nil
}

func ReportNodeDependencyProgress(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 512*1024)
	var p pythonenv.AgentProgress
	if e := c.ShouldBindJSON(&p); e != nil {
		accessError(c, e)
		return
	}
	if p.Sequence <= 0 || p.Sequence > 1<<60 || p.LogOffset < int64(len(p.Logs)) || p.LogOffset > 1<<60 || len(p.Logs) > pythonenv.LogLimit || !utf8.ValidString(p.Logs) || !nodeenv.ValidPhase(p.Phase) {
		accessError(c, errors.New("invalid npm progress"))
		return
	}
	j, e := npmLease(c, p.NodeKey, p.JobId, p.Lease)
	if e != nil {
		HandleErrorNoPrint(409, c, e)
		return
	}
	_, e = service.NewModelServiceV2[models.NodeDependencyJobV2]().GetCol().GetCollection().UpdateOne(c.Request.Context(), bson.M{"_id": j.Id, "lease": p.Lease, "status": "running", "$or": []bson.M{{"log_sequence": bson.M{"$lt": p.Sequence}}, {"log_sequence": bson.M{"$exists": false}}}}, bson.M{"$set": bson.M{"logs": p.Logs, "phase": p.Phase, "log_sequence": p.Sequence, "log_offset": p.LogOffset, "log_truncated": p.LogOffset > pythonenv.LogLimit, "log_updated_ts": time.Now().UTC()}})
	if e != nil {
		accessError(c, e)
		return
	}
	HandleSuccess(c)
}

func ReportNodeDependencyResult(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 512*1024)
	var p nodeenv.AgentResult
	if e := c.ShouldBindJSON(&p); e != nil {
		accessError(c, e)
		return
	}
	if (p.Status != "succeeded" && p.Status != "failed") || len(p.Error) > 2000 || len(p.Logs) > pythonenv.LogLimit || !utf8.ValidString(p.Logs) || p.LogOffset < int64(len(p.Logs)) || p.LogOffset > 1<<60 || len(p.Packages) > 2000 {
		accessError(c, errors.New("invalid npm result"))
		return
	}
	for _, pkg := range p.Packages {
		if len(pkg.Name) > 250 || len(pkg.Version) > 100 {
			accessError(c, errors.New("invalid npm inventory"))
			return
		}
	}
	lifecycle.Gate.Lock()
	defer lifecycle.Gate.Unlock()
	j, e := npmLease(c, p.NodeKey, p.JobId, p.Lease)
	if e != nil {
		HandleErrorNoPrint(409, c, e)
		return
	}
	status, phase := "ready", "completed"
	if p.Status == "failed" {
		status, phase = "error", "failed"
	}
	fields := bson.M{"status": status, "error": p.Error, "updated_ts": time.Now().UTC()}
	if p.Status == "succeeded" {
		fields["packages"] = p.Packages
	}
	if e = service.NewModelServiceV2[models.NodeDependencyV2]().UpdateOne(bson.M{"_id": j.DependencyId, "last_job_id": j.Id}, bson.M{"$set": fields}); e != nil {
		accessError(c, e)
		return
	}
	e = service.NewModelServiceV2[models.NodeDependencyJobV2]().UpdateById(j.Id, bson.M{"$set": bson.M{"status": p.Status, "phase": phase, "logs": p.Logs, "error": p.Error, "log_offset": p.LogOffset, "log_truncated": p.LogOffset > pythonenv.LogLimit, "log_updated_ts": time.Now().UTC(), "finished_ts": time.Now().UTC()}})
	if e != nil {
		accessError(c, e)
		return
	}
	HandleSuccess(c)
}

func requireNpmIdle(ctx context.Context, id primitive.ObjectID) error {
	busy, e := nodeenv.Active(ctx, id)
	if e != nil {
		return e
	}
	if busy {
		return errNpmBusy
	}
	return nil
}
