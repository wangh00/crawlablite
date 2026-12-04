package pythonenv

import (
	"context"
	"crawlablite.local/core/entity"
	"crawlablite.local/core/sys_exec"
	"encoding/json"
	"errors"
	"fmt"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type AgentResult struct {
	NodeKey       string                 `json:"node_key"`
	JobId         primitive.ObjectID     `json:"job_id"`
	Lease         string                 `json:"lease"`
	Status        string                 `json:"status"`
	Logs          string                 `json:"logs"`
	Error         string                 `json:"error"`
	PythonVersion string                 `json:"python_version"`
	LogOffset     int64                  `json:"log_offset"`
	LogTruncated  bool                   `json:"log_truncated"`
	Packages      []entity.PythonPackage `json:"packages"`
}

func safeDirectory(id primitive.ObjectID) (string, error) {
	if id.IsZero() {
		return "", errors.New("invalid environment id")
	}
	root, e := filepath.Abs(Root())
	if e != nil {
		return "", e
	}
	dir := filepath.Join(root, id.Hex())
	rel, e := filepath.Rel(root, dir)
	if e != nil || rel != id.Hex() {
		return "", errors.New("invalid environment directory")
	}
	if fi, e := os.Lstat(dir); e == nil && (fi.Mode()&os.ModeSymlink != 0 || !fi.IsDir()) {
		return "", errors.New("environment directory must not be a link or file")
	}
	return dir, nil
}
func DetectRuntime() (*entity.PythonRuntime, error) {
	p, e := exec.LookPath("python3")
	if e != nil {
		p, e = exec.LookPath("python")
	}
	if e != nil {
		return nil, e
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, e := exec.CommandContext(ctx, p, "-I", "-c", "import sys; print(sys.version.split()[0])").Output()
	if e != nil {
		return nil, e
	}
	runtime := &entity.PythonRuntime{Executable: p, Version: strings.TrimSpace(string(out))}
	if _, err := sdkUpgradeWheel(); err == nil {
		runtime.SDKUpgradeVersion = SDKVersion
	}
	return runtime, nil
}
func CheckReady(id primitive.ObjectID) error {
	if _, e := safeDirectory(id); e != nil {
		return e
	}
	data, e := os.ReadFile(filepath.Join(Dir(id), ".crawlablite-ready"))
	if e != nil {
		return errors.New("Python环境尚未准备完成，请在环境页面查看安装任务")
	}
	if strings.TrimSpace(string(data)) != id.Hex() {
		return errors.New("Python环境就绪标记无效")
	}
	if fi, e := os.Stat(Python(id)); e != nil || fi.IsDir() {
		return errors.New("Python环境解释器不可用，请检查节点和持久化目录")
	}
	return nil
}

func Execute(ctx context.Context, packet AgentJob) AgentResult {
	return ExecuteWithProgress(ctx, packet, nil)
}
func ExecuteWithProgress(ctx context.Context, packet AgentJob, publish func(context.Context, ProgressSnapshot) error) AgentResult {
	j, e := packet.Job, packet.Environment
	out := AgentResult{JobId: j.Id, Lease: packet.Lease, Status: "failed", Packages: []entity.PythonPackage{}}
	logs := &boundedLog{phase: "starting"}
	stopReporter := startProgressReporter(ctx, logs, publish)
	defer stopReporter()
	capture := func() {
		s := logs.Snapshot()
		out.Logs = s.Logs
		out.LogOffset = s.LogOffset
		out.LogTruncated = s.LogTruncated
	}
	fail := func(err error) AgentResult { out.Error = err.Error(); capture(); return out }
	if j.EnvironmentId != e.Id || j.NodeId != e.NodeId || j.Id.IsZero() {
		return fail(errors.New("invalid job target"))
	}
	if j.Kind == "upgrade-sdk" {
		if !e.WithSDK {
			return fail(errors.New("该环境未预装平台SDK，不支持此升级操作"))
		}
		if err := ValidateSDKUpgrade(j.ExpectedSDKVersion, j.TargetSDKVersion); err != nil {
			return fail(err)
		}
	}
	unlock, err := Lock(e.Id, true)
	if err != nil {
		return fail(err)
	}
	defer unlock()
	dir, err := safeDirectory(e.Id)
	if err != nil {
		return fail(err)
	}
	if j.Kind == "create" || j.Kind == "install" || j.Kind == "upgrade-sdk" {
		free, er := freeBytes(Root())
		if er != nil {
			return fail(er)
		}
		if free < 256*1024*1024 {
			return fail(errors.New("节点环境目录剩余磁盘空间不足256MiB，请先释放空间；未执行安装"))
		}
	}
	jobsRoot := filepath.Join(Root(), "jobs")
	if err = os.MkdirAll(jobsRoot, 0700); err != nil {
		return fail(err)
	}
	if fi, er := os.Lstat(jobsRoot); er != nil || fi.Mode()&os.ModeSymlink != 0 || !fi.IsDir() {
		return fail(errors.New("invalid operation staging root"))
	}
	jobRoot := filepath.Join(jobsRoot, j.Id.Hex())
	if err = os.MkdirAll(jobRoot, 0700); err != nil {
		return fail(err)
	}
	defer os.RemoveAll(jobRoot)
	if fi, err := os.Lstat(jobRoot); err != nil || fi.Mode()&os.ModeSymlink != 0 {
		return fail(errors.New("invalid installation staging directory"))
	}
	run := func(binary string, args ...string) error {
		fmt.Fprintf(logs, "[%s] %s\n", time.Now().UTC().Format(time.RFC3339), filepath.Base(binary)+" -u "+strings.Join(args, " "))
		cmd := exec.CommandContext(ctx, binary, append([]string{"-u"}, args...)...)
		cmd.Dir = jobRoot
		cmd.Env = []string{"PATH=" + filepath.Join(dir, "bin") + string(os.PathListSeparator) + "/usr/local/bin:/usr/bin:/bin", "HOME=" + jobRoot, "LANG=C.UTF-8", "PYTHONNOUSERSITE=1", "PIP_CONFIG_FILE=" + os.DevNull}
		cmd.Stdout = logs
		cmd.Stderr = logs
		sys_exec.SetPgid(cmd)
		cmd.WaitDelay = 5 * time.Second
		cmd.Cancel = func() error {
			return sys_exec.KillProcess(cmd, &sys_exec.KillProcessOptions{Timeout: 2 * time.Second, Force: true})
		}
		return cmd.Run()
	}
	if j.Kind == "delete" {
		logs.SetPhase("deleting")
		if err = os.RemoveAll(dir); err != nil {
			return fail(err)
		}
		out.Status = "succeeded"
		fmt.Fprintln(logs, "已删除指定虚拟环境；未删除爬虫、任务或结果。")
		capture()
		return out
	}
	if j.Kind == "create" {
		logs.SetPhase("creating")
		if _, err = os.Lstat(dir); !os.IsNotExist(err) {
			return fail(errors.New("environment directory already exists; delete the failed environment before recreating"))
		}
		if err = run(e.BasePython, "-I", "-m", "venv", "--copies", dir); err != nil {
			return fail(fmt.Errorf("创建虚拟环境失败：%w", err))
		}
		if e.WithSDK {
			logs.SetPhase("installing")
			if err = run(Python(e.Id), "-I", "-m", "pip", "--isolated", "install", "--no-input", "--no-cache-dir", "--progress-bar", "off", "--disable-pip-version-check", "--no-index", "--find-links", "/opt/crawlablite/wheels", "crawlablite-sdk=="+SDKVersion); err != nil {
				return fail(fmt.Errorf("安装平台SDK失败：%w", err))
			}
		}
	} else if j.Kind == "install" {
		logs.SetPhase("installing")
		if !ValidIndex(e.IndexURL) {
			return fail(errors.New("invalid package index"))
		}
		_ = os.Remove(filepath.Join(dir, ".crawlablite-ready"))
		args := []string{"-I", "-m", "pip", "--isolated", "install", "--no-input", "--no-cache-dir", "--progress-bar", "off", "--disable-pip-version-check", "--retries", "0", "--timeout", "30", "--index-url", e.IndexURL}
		if e.WithSDK {
			// Inspect the actual interpreter, not potentially stale package metadata.
			probeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			probe := exec.CommandContext(probeCtx, Python(e.Id), "-I", "-B", "-c", "import importlib.metadata as m; print(m.version('crawlablite-sdk'))")
			probe.Dir = jobRoot
			probe.Env = []string{"PATH=" + filepath.Join(dir, "bin"), "HOME=" + jobRoot, "PYTHONNOUSERSITE=1"}
			version, probeErr := probe.Output()
			cancel()
			if probeErr != nil {
				return fail(errors.New("无法读取平台SDK版本，请修复环境后重试"))
			}
			constraints, constraintErr := sdkConstraintsForVersion(strings.TrimSpace(string(version)))
			if constraintErr != nil {
				return fail(constraintErr)
			}
			p := filepath.Join(jobRoot, "sdk-constraints.txt")
			if err = os.WriteFile(p, []byte(constraints), 0600); err != nil {
				return fail(err)
			}
			args = append(args, "-c", p)
		}
		if j.RequirementPath != "" {
			base := filepath.Join(jobRoot, "requirements")
			if err = os.MkdirAll(base, 0700); err != nil {
				return fail(err)
			}
			for _, file := range packet.Files {
				if filepath.IsAbs(file.Path) || strings.ContainsAny(file.Path, ":\\\x00") {
					return fail(errors.New("invalid requirement snapshot"))
				}
				p := filepath.Join(base, filepath.FromSlash(file.Path))
				rel, er := filepath.Rel(base, p)
				if er != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
					return fail(errors.New("requirement snapshot escapes staging"))
				}
				if err = os.MkdirAll(filepath.Dir(p), 0700); err != nil {
					return fail(err)
				}
				if err = os.WriteFile(p, []byte(file.Content), 0600); err != nil {
					return fail(err)
				}
			}
			if _, err = checkedFile(base, j.RequirementPath); err != nil {
				return fail(err)
			}
			args = append(args, "-r", filepath.Join(base, filepath.FromSlash(j.RequirementPath)))
		} else {
			if len(j.Packages) == 0 || len(j.Packages) > 50 {
				return fail(errors.New("invalid package count"))
			}
			for _, p := range j.Packages {
				if !ValidRequirement(p) {
					return fail(errors.New("invalid package specification"))
				}
			}
			args = append(args, j.Packages...)
		}
		if err = run(Python(e.Id), args...); err != nil {
			return fail(fmt.Errorf("安装失败（环境可能部分更新），请查看日志并修复：%w", err))
		}
	} else if j.Kind == "upgrade-sdk" {
		logs.SetPhase("preflighting")
		wheel, wheelErr := sdkUpgradeWheel()
		if wheelErr != nil {
			return fail(wheelErr)
		}
		if err = run(Python(e.Id), "-I", "-B", "-c", sdkUpgradePreflight, wheel, j.ExpectedSDKVersion, j.TargetSDKVersion); err != nil {
			return fail(fmt.Errorf("SDK升级前检查失败，未执行升级；请查看日志并刷新库列表：%w", err))
		}
		if err = run(Python(e.Id), "-I", "-m", "pip", "--isolated", "check"); err != nil {
			return fail(fmt.Errorf("现有依赖冲突，未执行SDK升级；请先修复依赖：%w", err))
		}
		if err = os.Remove(filepath.Join(dir, ".crawlablite-ready")); err != nil && !os.IsNotExist(err) {
			return fail(err)
		}
		logs.SetPhase("installing")
		// Force reinstall only this verified pure-Python wheel. This also repairs
		// a partially completed upgrade without changing unrelated dependencies.
		if err = run(Python(e.Id), "-I", "-m", "pip", "--isolated", "install", "--no-input", "--no-cache-dir", "--progress-bar", "off", "--disable-pip-version-check", "--no-index", "--no-deps", "--force-reinstall", wheel); err != nil {
			return fail(fmt.Errorf("SDK升级失败（可能部分更新），请查看日志并重试升级；无需删除环境：%w", err))
		}
		if err = run(Python(e.Id), "-I", "-B", "-c", "import sys, crawlablite, importlib.metadata as m; assert m.version('crawlablite-sdk') == sys.argv[1]; assert callable(crawlablite.mount_path)", j.TargetSDKVersion); err != nil {
			return fail(fmt.Errorf("SDK升级后导入检查失败，请查看日志并重试升级：%w", err))
		}
	} else if j.Kind != "inspect" {
		return fail(errors.New("unsupported environment operation"))
	}
	logs.SetPhase("checking")
	if err = run(Python(e.Id), "-I", "-m", "pip", "--isolated", "check"); err != nil {
		return fail(fmt.Errorf("环境依赖检查失败：%w", err))
	}
	logs.SetPhase("inventory")
	probe := exec.CommandContext(ctx, Python(e.Id), "-I", "-c", `import sys,json,importlib.metadata as m; print(json.dumps({'version':sys.version.split()[0],'packages':[{'name':d.metadata['Name'],'version':d.version} for d in m.distributions()]}))`)
	probe.Dir = jobRoot
	probe.Env = []string{"PATH=" + filepath.Join(dir, "bin"), "HOME=" + jobRoot, "PYTHONNOUSERSITE=1"}
	data, err := probe.Output()
	if err != nil {
		return fail(err)
	}
	var state struct {
		Version  string                 `json:"version"`
		Packages []entity.PythonPackage `json:"packages"`
	}
	if err = json.Unmarshal(data, &state); err != nil {
		return fail(err)
	}
	if len(state.Packages) > 2000 {
		return fail(errors.New("package inventory exceeds 2000 entries"))
	}
	if e.WithSDK {
		versions := map[string]string{}
		for _, p := range state.Packages {
			versions[strings.ToLower(p.Name)] = p.Version
		}
		_, sdkErr := sdkConstraintsForVersion(versions["crawlablite-sdk"])
		if sdkErr != nil || versions["grpcio"] != "1.84.0" || versions["protobuf"] != "7.36.2" {
			return fail(errors.New("平台SDK依赖缺失或版本冲突，请修复后刷新库列表"))
		}
		if j.Kind == "upgrade-sdk" && versions["crawlablite-sdk"] != j.TargetSDKVersion {
			return fail(errors.New("SDK升级后版本与目标不一致，请查看日志并重试升级"))
		}
	}
	sort.Slice(state.Packages, func(i, j int) bool {
		return strings.ToLower(state.Packages[i].Name) < strings.ToLower(state.Packages[j].Name)
	})
	if err = os.WriteFile(filepath.Join(dir, ".crawlablite-ready"), []byte(e.Id.Hex()+"\n"), 0600); err != nil {
		return fail(err)
	}
	out.Status = "succeeded"
	out.PythonVersion = state.Version
	out.Packages = state.Packages
	capture()
	return out
}
