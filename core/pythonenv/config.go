package pythonenv

import (
	"crawlablite.local/core/config"
	"crawlablite.local/core/entity"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/sys_exec"
	"errors"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const DefaultIndex = "https://pypi.org/simple"
const SDKVersion = "0.4.0"
const SDKConstraints = "crawlablite-sdk==" + SDKVersion + "\ngrpcio==1.84.0\nprotobuf==7.36.2\n"

// Existing environments are not upgraded by a platform release or an unrelated
// package installation. Preserve their verified SDK pin until explicitly replaced.
func sdkConstraintsForVersion(version string) (string, error) {
	switch version {
	case SDKVersion:
		return SDKConstraints, nil
	case "0.2.0":
		return "crawlablite-sdk==0.2.0\ngrpcio==1.84.0\nprotobuf==7.36.2\n", nil
	case "0.3.0":
		return "crawlablite-sdk==0.3.0\ngrpcio==1.84.0\nprotobuf==7.36.2\n", nil
	default:
		return "", errors.New("平台SDK依赖缺失或版本冲突，请修复后刷新库列表")
	}
}

var requirementPattern = regexp.MustCompile(`(?i)^[a-z0-9][a-z0-9._-]*(\[[a-z0-9_,.-]+\])?(\s*\(?\s*(===|~=|==|!=|<=|>=|<|>)\s*[a-z0-9.*+!_-]+(\s*,\s*(===|~=|==|!=|<=|>=|<|>)\s*[a-z0-9.*+!_-]+)*\s*\)?)?(\s*;\s*[a-z0-9_ .<>!=~'"()|&+*-]+)?$`)

func Root() string {
	if p := viper.GetString("python.environments.path"); p != "" {
		return p
	}
	return filepath.Join(filepath.Dir(config.GetConfigPath()), "python-environments")
}
func Dir(id primitive.ObjectID) string    { return filepath.Join(Root(), id.Hex()) }
func Python(id primitive.ObjectID) string { return filepath.Join(Dir(id), "bin", "python") }
func ValidIndex(value string) bool {
	u, e := url.Parse(value)
	return e == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" && u.User == nil && u.RawQuery == "" && u.Fragment == "" && len(value) <= 500 && !strings.ContainsAny(value, "\r\n\x00")
}
func ValidRequirement(value string) bool {
	return len(value) <= 500 && requirementPattern.MatchString(value)
}
func ParsePackages(value string) ([]string, error) {
	value = strings.ReplaceAll(value, "\r\n", "\n")
	var out []string
	for _, line := range strings.Split(value, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if !ValidRequirement(line) {
			return nil, errors.New("每行填写一个包名或版本约束；不接受URL、路径和pip选项")
		}
		out = append(out, line)
	}
	if len(out) == 0 || len(out) > 50 {
		return nil, errors.New("一次安装1..50个包")
	}
	return out, nil
}
func CommandArgs(command string, env *models.PythonEnvironmentSnapshot) ([]string, error) {
	args, e := sys_exec.SplitCommand(command)
	if e != nil {
		return nil, e
	}
	if env == nil {
		return args, nil
	}
	if len(args) == 0 || !regexp.MustCompile(`^python(?:3(?:\.\d+)?)?(?:\.exe)?$`).MatchString(filepath.Base(args[0])) {
		return nil, errors.New("选择Python环境后，请使用 python / python3 启动命令，不支持shell、conda或poetry包装命令")
	}
	args[0] = Python(env.Id)
	return args, nil
}
func TaskEnvironment(env []string, id primitive.ObjectID) []string {
	out := make([]string, 0, len(env)+3)
	path := os.Getenv("PATH")
	for _, v := range env {
		key, _, _ := strings.Cut(v, "=")
		switch key {
		case "PATH":
			_, path, _ = strings.Cut(v, "=")
		case "VIRTUAL_ENV", "PYTHONHOME", "PYTHONPATH", "PYTHONNOUSERSITE":
		default:
			out = append(out, v)
		}
	}
	return append(out, "VIRTUAL_ENV="+Dir(id), "PATH="+filepath.Join(Dir(id), "bin")+string(os.PathListSeparator)+path, "PYTHONNOUSERSITE=1")
}

type AgentJob struct {
	Job         models.PythonEnvironmentJobV2 `json:"job"`
	Environment models.PythonEnvironmentV2    `json:"environment"`
	Lease       string                        `json:"lease"`
	Files       []entity.RequirementFile      `json:"files"`
}
