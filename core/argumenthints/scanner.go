package argumenthints

import (
	"bytes"
	"context"
	"crawlablite.local/core/sys_exec"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

type Warning struct {
	Code string `json:"code"`
	Path string `json:"path,omitempty"`
	Line int    `json:"line,omitempty"`
}
type Argument struct {
	Names         []string `json:"names"`
	Dest          string   `json:"dest"`
	Positional    bool     `json:"positional"`
	Required      *bool    `json:"required"`
	Help          string   `json:"help"`
	HelpState     string   `json:"help_state"`
	DefaultKind   string   `json:"default_kind"`
	DefaultText   string   `json:"default_text"`
	TypeName      string   `json:"type_name"`
	Action        string   `json:"action"`
	NargsText     string   `json:"nargs_text"`
	ChoicesText   string   `json:"choices_text"`
	ChoicesState  string   `json:"choices_state"`
	Group         string   `json:"group"`
	GroupRequired bool     `json:"group_required"`
	Parser        string   `json:"parser"`
	Path          string   `json:"path"`
	Line          int      `json:"line"`
	Notes         []string `json:"notes"`
}
type Report struct {
	Version      int        `json:"version"`
	Status       string     `json:"status"`
	Entry        string     `json:"entry"`
	Arguments    []Argument `json:"arguments"`
	Warnings     []Warning  `json:"warnings"`
	Partial      bool       `json:"partial"`
	SourceSHA256 string     `json:"source_sha256"`
	ScannedAt    time.Time  `json:"scanned_ts"`
}

func unavailable(code, status string) *Report {
	return &Report{Version: 1, Status: status, Arguments: []Argument{}, Warnings: []Warning{{Code: code}}, Partial: true, ScannedAt: time.Now().UTC()}
}

var interpreter = regexp.MustCompile(`^(python([0-9]+(\.[0-9]+)*)?|py)(\.exe)?$`)
var moduleName = regexp.MustCompile(`^[A-Za-z_][A-Za-z_0-9]*(\.[A-Za-z_][A-Za-z_0-9]*)*$`)
var simpleOption = regexp.MustCompile(`^-[bBdEiIOPqRsSuUv]+$`)
var launcherVersion = regexp.MustCompile(`^-[23](\.[0-9]+)?$`)

// Resolve only Python file/module entrypoints. Never run --help or interpret a shell.
func EntryCandidates(command string) ([]string, error) {
	if len(command) > 4096 {
		return nil, errors.New("command exceeds inspection limit")
	}
	words, e := sys_exec.SplitCommand(command)
	if e != nil {
		return nil, e
	}
	if !interpreter.MatchString(strings.ToLower(filepath.Base(strings.ReplaceAll(words[0], "\\", "/")))) {
		return nil, errors.New("not a Python entrypoint")
	}
	for i := 1; i < len(words); i++ {
		word := words[i]
		switch word {
		case "-c", "--help", "-h", "--version", "-V":
			return nil, errors.New("no static file entrypoint")
		case "-m":
			if i+1 >= len(words) || !moduleName.MatchString(words[i+1]) {
				return nil, errors.New("invalid local module")
			}
			path := strings.ReplaceAll(words[i+1], ".", "/")
			return []string{path + ".py", path + "/__main__.py"}, nil
		case "-W", "-X", "--check-hash-based-pycs":
			i++
			if i >= len(words) {
				return nil, errors.New("missing interpreter option value")
			}
			continue
		case "--":
			if i+1 >= len(words) {
				return nil, errors.New("missing entrypoint")
			}
			i++
			word = words[i]
		default:
			if strings.HasPrefix(word, "-") {
				if !simpleOption.MatchString(word) && !launcherVersion.MatchString(word) && !strings.HasPrefix(word, "-X") && !strings.HasPrefix(word, "-W") && !strings.HasPrefix(word, "--check-hash-based-pycs=") {
					return nil, errors.New("unsupported interpreter option")
				}
				continue
			}
		}
		if !strings.HasSuffix(strings.ToLower(word), ".py") {
			return nil, errors.New("not a Python source file")
		}
		return []string{strings.ReplaceAll(word, "\\", "/")}, nil
	}
	return nil, errors.New("missing entrypoint")
}

func contained(base, target string) (string, error) {
	rel, e := filepath.Rel(base, target)
	if e != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", errors.New("inspection path is outside crawler workspace")
	}
	// Reject symlinks even if they point to another crawler inside the workspace.
	current := base
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		current = filepath.Join(current, part)
		info, e := os.Lstat(current)
		if e != nil {
			return "", e
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("inspection does not follow symlinks")
		}
	}
	return rel, nil
}

type boundedBuffer struct{ bytes.Buffer }

func (b *boundedBuffer) Write(p []byte) (int, error) {
	if b.Len()+len(p) > 256*1024 {
		return 0, errors.New("argument hint output limit exceeded")
	}
	return b.Buffer.Write(p)
}

var slots = make(chan struct{}, 2)

func Scan(parent context.Context, workspace, root, command, inspector, python string) (*Report, error) {
	candidates, e := EntryCandidates(command)
	if e != nil {
		return unavailable("unsupported_command", "unsupported"), nil
	}
	base, e := filepath.Abs(workspace)
	if e != nil {
		return nil, e
	}
	root, e = filepath.Abs(root)
	if e != nil {
		return nil, e
	}
	if _, e = contained(base, root); e != nil {
		return unavailable("entry_unavailable", "unavailable"), nil
	}
	if len(candidates) == 2 {
		// A regular package takes precedence over a same-named .py module.
		// Only inspect its __main__; never import/execute __init__ to resolve it.
		init := filepath.Join(root, filepath.Dir(filepath.FromSlash(candidates[1])), "__init__.py")
		if info, e := os.Lstat(init); e == nil && (info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0) {
			candidates = candidates[1:]
		}
	}
	entry := ""
	for _, candidate := range candidates {
		full := filepath.FromSlash(candidate)
		if !filepath.IsAbs(full) {
			full = filepath.Join(root, full)
		}
		rel, x := contained(root, full)
		if x != nil {
			continue
		}
		info, x := os.Lstat(full)
		if x == nil && info.Mode().IsRegular() {
			entry = filepath.ToSlash(rel)
			break
		}
	}
	if entry == "" {
		return unavailable("entry_unavailable", "unavailable"), nil
	}
	if python == "" {
		python = "python"
		if runtime.GOOS != "windows" {
			python = "python3"
			if _, e := exec.LookPath(python); e != nil {
				python = "python"
			}
		}
	}
	inspector, e = filepath.Abs(inspector)
	if e != nil {
		return nil, e
	}
	ctx, cancel := context.WithTimeout(parent, 6*time.Second)
	defer cancel()
	select {
	case slots <- struct{}{}:
		defer func() { <-slots }()
	case <-ctx.Done():
		return nil, errors.New("参数识别繁忙或请求已取消，请重试")
	}
	cmd := exec.CommandContext(ctx, python, "-I", "-S", "-B", "-X", "utf8", inspector, base, root, entry)
	// Use a trusted working directory, never a crawler's import/search directory.
	cmd.Dir = filepath.Dir(inspector)
	output := &boundedBuffer{}
	cmd.Stdout = output
	if e = cmd.Run(); e != nil {
		return nil, errors.New("静态参数识别失败或超时，请检查服务端识别器配置；不会执行爬虫")
	}
	var report Report
	if e = json.Unmarshal(output.Bytes(), &report); e != nil || report.Version != 1 || len(report.Arguments) > 100 {
		return nil, errors.New("invalid argument hint inspector response")
	}
	switch report.Status {
	case "ok", "partial", "not_detected", "unavailable":
	default:
		return nil, errors.New("invalid argument hint status")
	}
	report.ScannedAt = time.Now().UTC()
	return &report, nil
}
