package yearbook

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

type boundedOutput struct {
	bytes.Buffer
	cancel context.CancelFunc
}

func (b *boundedOutput) Write(p []byte) (int, error) {
	if b.Len()+len(p) > MaxOutput {
		b.cancel()
		return 0, &Failure{"limit_exceeded", "导出结果超过 32 MiB，请拆分文件后重试"}
	}
	return b.Buffer.Write(p)
}
func RunPython(ctx context.Context, req Request, progress func(Progress)) (RunOutput, error) {
	python := os.Getenv("CRAWLABLITE_TOOLS_PYTHON")
	if python == "" {
		python = "python"
	}
	script := os.Getenv("CRAWLABLITE_YEARBOOK_WORKER")
	if script == "" {
		script = filepath.Join("..", "tools", "yearbook", "worker.py")
	}
	script, e := filepath.Abs(script)
	if e != nil {
		return RunOutput{}, e
	}
	if _, e = os.Stat(script); e != nil {
		return RunOutput{}, &Failure{"runtime_unavailable", "工具程序未部署，请联系管理员"}
	}
	python, e = exec.LookPath(python)
	if e != nil {
		return RunOutput{}, &Failure{"runtime_unavailable", "内置工具 Python 环境不可用，请联系管理员"}
	}
	files := make([]map[string]any, 0, len(req.Files))
	for _, f := range req.Files {
		files = append(files, map[string]any{"name": f.Name, "size": len(f.Data)})
	}
	metadata, _ := json.Marshal(map[string]any{"mode": req.Mode, "numbered": req.Numbered, "files": files})
	header := make([]byte, 4)
	binary.BigEndian.PutUint32(header, uint32(len(metadata)))
	readers := []io.Reader{bytes.NewReader(header), bytes.NewReader(metadata)}
	for _, f := range req.Files {
		readers = append(readers, bytes.NewReader(f.Data))
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := exec.CommandContext(ctx, python, "-I", "-B", "-X", "utf8", script)
	cmd.Env = []string{}
	cmd.Stdin = io.MultiReader(readers...)
	// Do not pass platform credentials, crawler variables or user Python hooks.
	for _, key := range []string{"PATH", "SystemRoot", "WINDIR", "LANG", "LC_ALL", "TZ"} {
		if v, ok := os.LookupEnv(key); ok {
			cmd.Env = append(cmd.Env, key+"="+v)
		}
	}
	output := &boundedOutput{cancel: cancel}
	cmd.Stdout = output
	stderr, e := cmd.StderrPipe()
	if e != nil {
		return RunOutput{}, e
	}
	if e = cmd.Start(); e != nil {
		return RunOutput{}, &Failure{"runtime_unavailable", "内置工具 Python 无法启动，请联系管理员"}
	}
	var failure *Failure
	var report Report
	scanner := bufio.NewScanner(stderr)
	scanner.Buffer(make([]byte, 4096), 64<<10)
	for scanner.Scan() {
		var event struct {
			Progress
			Error      string      `json:"error"`
			Message    string      `json:"message"`
			FileResult *FileResult `json:"file_result"`
		}
		if json.Unmarshal(scanner.Bytes(), &event) != nil {
			continue
		}
		if event.Error != "" {
			failure = &Failure{event.Error, event.Message}
			continue
		}
		if event.FileResult != nil {
			report.add(*event.FileResult)
			continue
		}
		switch event.Phase {
		case "scanning", "parsing", "packaging", "finished":
			progress(event.Progress)
		}
	}
	scanErr := scanner.Err()
	if scanErr != nil {
		cancel()
	}
	e = cmd.Wait()
	if failure != nil {
		if scanErr == nil && req.Mode == "single" && report.total() == 1 && report.Success == 0 {
			return RunOutput{Report: &report}, failure
		}
		return RunOutput{}, failure
	}
	if e != nil {
		return RunOutput{}, e
	}
	if scanErr != nil {
		return RunOutput{}, scanErr
	}
	if output.Len() < 4 || !bytes.Equal(output.Bytes()[:4], []byte{'P', 'K', 3, 4}) {
		return RunOutput{}, &Failure{"execution_failed", "工具未返回有效结果，请重试"}
	}
	result := RunOutput{Data: output.Bytes()}
	if req.Mode == "batch" && report.total() > 0 {
		result.Report = &report
	}
	return result, nil
}
