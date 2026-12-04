package nodeenv

import (
	"context"
	"crawlablite.local/core/entity"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/pythonenv"
	"crawlablite.local/core/sys_exec"
	"crawlablite.local/core/utils"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/spf13/viper"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type AgentJob struct {
	Job   models.NodeDependencyJobV2 `json:"job"`
	Files []entity.RequirementFile   `json:"files"`
	Lease string                     `json:"lease"`
}
type AgentResult struct {
	NodeKey      string                 `json:"node_key"`
	JobId        string                 `json:"job_id"`
	Lease        string                 `json:"lease"`
	Status       string                 `json:"status"`
	Error        string                 `json:"error"`
	Logs         string                 `json:"logs"`
	LogOffset    int64                  `json:"log_offset"`
	LogTruncated bool                   `json:"log_truncated"`
	Packages     []entity.PythonPackage `json:"packages"`
}

func Execute(ctx context.Context, packet AgentJob, runtime *entity.NodeRuntime, publish func(context.Context, pythonenv.ProgressSnapshot) error) (result AgentResult) {
	job := packet.Job
	result = AgentResult{JobId: job.Id.Hex(), Lease: packet.Lease, Status: "failed", Packages: []entity.PythonPackage{}}
	log := &pythonenv.BoundedLog{}
	log.SetPhase("starting")
	stop := pythonenv.StartProgressReporter(ctx, log, publish)
	defer func() {
		stop()
		snapshot := log.Snapshot()
		result.Logs = snapshot.Logs
		result.LogOffset = snapshot.LogOffset
		result.LogTruncated = snapshot.LogTruncated
		if result.Error != "" {
			fmt.Fprintln(log, result.Error)
			snapshot = log.Snapshot()
			result.Logs = snapshot.Logs
			result.LogOffset = snapshot.LogOffset
			result.LogTruncated = snapshot.LogTruncated
		}
	}()
	fail := func(e error) AgentResult { result.Error = e.Error(); return result }
	if runtime == nil || runtime.Status != "ready" || runtime.NpmVersion == "" {
		return fail(errors.New("节点没有可用的Node.js/npm"))
	}
	if job.Id.IsZero() || job.SpiderId.IsZero() || !ValidRegistry(job.Registry) || (job.Command != "ci" && job.Command != "install") {
		return fail(errors.New("invalid npm operation"))
	}
	unlock, e := Lock(job.SpiderId, true)
	if e != nil {
		return fail(e)
	}
	defer unlock()
	root := filepath.Join(viper.GetString("workspace"), job.SpiderId.Hex())
	parent, e := ProjectPath(root, filepath.ToSlash(filepath.Dir(job.RequirementPath)))
	if e != nil {
		return fail(e)
	}
	if e = os.MkdirAll(parent, 0755); e != nil {
		return fail(e)
	}
	if free, e := freeBytes(parent); e != nil || free < 256*1024*1024 {
		return fail(errors.New("磁盘可用空间不足256MiB，请先清理空间"))
	}
	stage := filepath.Join(parent, ".crawlablite-npm-stage-"+job.Id.Hex())
	backup := filepath.Join(parent, ".crawlablite-npm-backup-"+job.Id.Hex())
	if e = os.Mkdir(stage, 0700); e != nil {
		return fail(e)
	}
	// These exact, newly-created paths never contain original source or credentials.
	defer os.RemoveAll(stage)
	for _, f := range packet.Files {
		if filepath.Dir(filepath.FromSlash(f.Path)) != filepath.Dir(filepath.FromSlash(job.RequirementPath)) {
			return fail(errors.New("invalid manifest snapshot directory"))
		}
		name := filepath.Base(f.Path)
		if name != "package.json" && name != "package-lock.json" && name != "npm-shrinkwrap.json" {
			return fail(errors.New("invalid manifest snapshot"))
		}
		if e = os.WriteFile(filepath.Join(stage, name), []byte(f.Content), 0600); e != nil {
			return fail(e)
		}
	}
	verified, e := Scan(stage, "package.json")
	if e != nil || !verified.Installable || verified.Command != job.Command {
		return fail(errors.New("invalid frozen npm manifests"))
	}
	// Preserve path-qualified digest when the chosen package.json is nested.
	expected, e := snapshotDigest(packet.Files, job.RequirementPath)
	if e != nil || expected != job.Digest {
		return fail(errors.New("npm清单摘要不匹配，请重新扫描"))
	}
	if e = os.Mkdir(filepath.Join(stage, "home"), 0700); e != nil {
		return fail(e)
	}
	for _, f := range []string{"user.npmrc", "global.npmrc"} {
		if e = os.WriteFile(filepath.Join(stage, f), nil, 0600); e != nil {
			return fail(e)
		}
	}
	base := []string{"--global=false", "--prefix=" + stage, "--cache=" + filepath.Join(stage, ".npm-cache"), "--userconfig=" + filepath.Join(stage, "user.npmrc"), "--globalconfig=" + filepath.Join(stage, "global.npmrc"), "--registry=" + job.Registry, "--ignore-scripts=true", "--audit=false", "--fund=false", "--update-notifier=false", "--fetch-retries=0", "--fetch-timeout=30000", "--engine-strict=true", "--include=dev", "--workspaces=false"}
	if job.Command == "install" {
		base = append(base, "--package-lock=false")
	}
	run := func(command string, args ...string) error {
		argv := append([]string{runtime.NpmExecutable, command}, base...)
		argv = append(argv, args...)
		cmd := exec.CommandContext(ctx, runtime.Executable, argv...)
		cmd.Dir = stage
		cmd.Env = cleanEnv(runtime.Executable, filepath.Join(stage, "home"))
		cmd.Stdout = log
		cmd.Stderr = log
		sys_exec.SetPgid(cmd)
		cmd.Cancel = func() error {
			return sys_exec.KillProcess(cmd, &sys_exec.KillProcessOptions{Timeout: time.Second, Force: true})
		}
		cmd.WaitDelay = 3 * time.Second
		fmt.Fprintf(log, "npm %s · %s · scripts disabled\n", command, job.RequirementPath)
		return cmd.Run()
	}
	log.SetPhase("installing")
	if e = run(job.Command); e != nil {
		return fail(fmt.Errorf("npm安装失败，原依赖未替换，可修复网络或清单后重试：%w", e))
	}
	log.SetPhase("checking")
	// Read only direct packages from npm's own inventory, not an untrusted console.
	argv := append([]string{runtime.NpmExecutable, "ls"}, base...)
	argv = append(argv, "--depth=0", "--json")
	cmd := exec.CommandContext(ctx, runtime.Executable, argv...)
	cmd.Dir = stage
	cmd.Env = cleanEnv(runtime.Executable, filepath.Join(stage, "home"))
	cmd.Stderr = log
	out, e := commandOutput(cmd, 1024*1024)
	if e != nil {
		return fail(fmt.Errorf("npm依赖检查失败，原依赖未替换：%w", e))
	}
	if len(out) > 1024*1024 {
		return fail(errors.New("npm库清单超过1MiB"))
	}
	var inventory struct {
		Dependencies map[string]struct {
			Version string `json:"version"`
		} `json:"dependencies"`
	}
	if e = json.Unmarshal(out, &inventory); e != nil || len(inventory.Dependencies) > 2000 {
		return fail(errors.New("npm库清单无效或超过2000项"))
	}
	for name, pkg := range inventory.Dependencies {
		if len(name) > 250 || len(pkg.Version) > 100 {
			return fail(errors.New("invalid npm package inventory"))
		}
		result.Packages = append(result.Packages, entity.PythonPackage{Name: name, Version: pkg.Version})
	}
	sort.Slice(result.Packages, func(i, j int) bool { return result.Packages[i].Name < result.Packages[j].Name })
	// On Master, never overwrite a changed source manifest. Workers receive code
	// through normal source sync later; node_modules itself remains node-local.
	if utils.IsMaster() {
		current, e := Scan(root, job.RequirementPath)
		if e != nil || current.Digest != job.Digest {
			return fail(errors.New("项目清单已改变，未替换依赖；请重新扫描"))
		}
	}
	log.SetPhase("publishing")
	modules := filepath.Join(parent, "node_modules")
	if _, e = ProjectPath(root, filepath.ToSlash(filepath.Join(filepath.Dir(job.RequirementPath), "node_modules"))); e != nil {
		return fail(e)
	}
	if _, e = os.Lstat(backup); e == nil {
		return fail(errors.New("npm回滚目录已存在，请检查后重试"))
	} else if !os.IsNotExist(e) {
		return fail(e)
	}
	if e = os.MkdirAll(filepath.Join(stage, "node_modules"), 0755); e != nil {
		return fail(e)
	}
	hadOld := false
	if fi, e := os.Lstat(modules); e == nil {
		if !fi.IsDir() {
			return fail(errors.New("node_modules必须是普通目录"))
		}
		if e = os.Rename(modules, backup); e != nil {
			return fail(e)
		}
		hadOld = true
	} else if !os.IsNotExist(e) {
		return fail(e)
	}
	if e = os.Rename(filepath.Join(stage, "node_modules"), modules); e != nil {
		if hadOld {
			if restore := os.Rename(backup, modules); restore != nil {
				return fail(fmt.Errorf("替换失败且恢复失败，请保留并检查%s：%w", filepath.Base(backup), restore))
			}
		}
		return fail(e)
	}
	if hadOld {
		if e = os.RemoveAll(backup); e != nil {
			fmt.Fprintln(log, "旧依赖备份未能清理：", filepath.Base(backup))
		}
	}
	result.Status = "succeeded"
	fmt.Fprintln(log, "npm依赖已安装到项目 node_modules；未启动爬虫，未修改全局Node/npm。")
	return result
}

func snapshotDigest(files []entity.RequirementFile, entry string) (string, error) {
	if len(files) < 1 || len(files) > 2 || files[0].Path != entry {
		return "", errors.New("invalid npm snapshot")
	}
	// Reuse the scanner to validate raw bytes before constructing the digest.
	var size int
	for _, f := range files {
		size += len(f.Content)
	}
	if size > 1280*1024 {
		return "", errors.New("npm snapshot too large")
	}
	return digestFiles(files), nil
}

func ValidPhase(s string) bool {
	return s == "starting" || s == "installing" || s == "checking" || s == "publishing"
}

// Used by the source synchronizer without importing model/database layers.
func IsLocalDependencyName(s string) bool {
	return s == "node_modules" || strings.HasPrefix(s, ".crawlablite-npm-")
}
