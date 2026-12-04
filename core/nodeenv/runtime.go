package nodeenv

import (
	"context"
	"crawlablite.local/core/entity"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const DefaultRegistry = "https://registry.npmjs.org/"

func DetectRuntime() *entity.NodeRuntime {
	r := &entity.NodeRuntime{Status: "missing"}
	node, e := exec.LookPath("node")
	if e != nil {
		return r
	}
	if real, e := filepath.EvalSymlinks(node); e == nil {
		node = real
	}
	r.Executable = node
	ctx, stop := context.WithTimeout(context.Background(), 8*time.Second)
	defer stop()
	probe := exec.CommandContext(ctx, node, "--version")
	probe.Env = cleanEnv(node, "")
	out, e := commandOutput(probe, 256)
	if e != nil || !regexp.MustCompile(`^v\d+\.\d+\.\d+$`).MatchString(strings.TrimSpace(string(out))) {
		r.Status = "error"
		return r
	}
	r.Version = strings.TrimSpace(string(out))
	r.Status = "ready"
	npm, e := exec.LookPath("npm")
	if e != nil {
		return r
	}
	if real, e := filepath.EvalSymlinks(npm); e == nil {
		npm = real
	}
	probe = exec.CommandContext(ctx, node, npm, "--version")
	probe.Env = cleanEnv(node, "")
	out, e = commandOutput(probe, 256)
	if e == nil && regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(strings.TrimSpace(string(out))) {
		r.NpmExecutable = npm
		r.NpmVersion = strings.TrimSpace(string(out))
	}
	return r
}

// No cluster credentials, NODE_OPTIONS, global npm config or user environment.
func cleanEnv(node, home string) []string {
	env := []string{"PATH=" + filepath.Dir(node) + string(os.PathListSeparator) + "/usr/local/bin:/usr/bin:/bin", "LANG=C.UTF-8", "NO_COLOR=1"}
	if home != "" {
		env = append(env, "HOME="+home, "TMPDIR="+home)
	}
	return env
}
