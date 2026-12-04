package controllers

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

func GetIntegrationContext(c *gin.Context) {
	u := GetUserFromContextV2(c)
	out := gin.H{"username": u.Username, "role": u.Role, "auth_kind": "session", "scope": "account", "version": viper.GetString("version")}
	if token := contextAccessToken(c); token != nil {
		out["auth_kind"] = token.Kind
		out["scope"] = token.Scope
		out["spider_ids"] = token.SpiderIDs
		out["expires_at"] = token.ExpiresAt
		out["name"] = token.Name
	}
	c.Header("Cache-Control", "no-store")
	HandleSuccessWithData(c, out)
}

type skillBundleSpec struct {
	name, env, config string
	files             []string
}

// Fixed public resources only: never archive an entire configured directory.
func skillBundle(name string) (skillBundleSpec, bool) {
	switch name {
	case "crawlablite-control":
		return skillBundleSpec{name, "CRAWLABLITE_SKILL_PATH", "integrations.skillPath", []string{"SKILL.md", "scripts/client.py"}}, true
	case "crawlablite-adapt":
		return skillBundleSpec{name, "CRAWLABLITE_ADAPT_SKILL_PATH", "integrations.adaptSkillPath", []string{
			"SKILL.md", "agents/openai.yaml", "references/adaptation-guide.md",
			"references/progress-adaptation.md", "references/mount-adaptation.md", "references/task-progress-v1.schema.json",
		}}, true
	default:
		return skillBundleSpec{}, false
	}
}

func buildSkillBundle(root string, skill skillBundleSpec) ([]byte, error) {
	info, e := os.Lstat(root)
	if e != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("Skill package unavailable")
	}
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	defer archive.Close()
	for _, name := range skill.files {
		// Check parent directories too, not just the final file. This rejects a
		// linked scripts/references directory pointing at unrelated resources.
		parent := root
		parts := strings.Split(name, "/")
		for _, part := range parts[:len(parts)-1] {
			parent = filepath.Join(parent, part)
			info, e := os.Lstat(parent)
			if e != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
				return nil, errors.New("Skill package unavailable")
			}
		}
		p := filepath.Join(root, filepath.FromSlash(name))
		info, e := os.Lstat(p)
		if e != nil || !info.Mode().IsRegular() || info.Size() == 0 || info.Size() > 256*1024 {
			return nil, errors.New("Skill package unavailable")
		}
		file, e := os.Open(p)
		if e != nil {
			return nil, e
		}
		opened, e := file.Stat()
		if e != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
			file.Close()
			return nil, errors.New("Skill resource changed")
		}
		b, e := io.ReadAll(io.LimitReader(file, 256*1024+1))
		file.Close()
		if e != nil || len(b) == 0 || len(b) > 256*1024 {
			return nil, errors.New("Skill resource too large")
		}
		entry, e := archive.Create(skill.name + "/" + name)
		if e != nil {
			return nil, e
		}
		if _, e = entry.Write(b); e != nil {
			return nil, e
		}
	}
	if e := archive.Close(); e != nil {
		return nil, e
	}
	return buffer.Bytes(), nil
}
func GetSkillDownload(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	// Keep the original no-query control download compatible with old clients.
	name := "crawlablite-control"
	if values, exists := c.Request.URL.Query()["name"]; exists {
		if len(values) != 1 || values[0] == "" {
			HandleErrorBadRequest(c, errors.New("请选择有效的 Skill"))
			return
		}
		name = values[0]
	}
	skill, ok := skillBundle(name)
	if !ok {
		HandleErrorBadRequest(c, errors.New("不支持的 Skill"))
		return
	}
	root := os.Getenv(skill.env)
	if root == "" {
		root = viper.GetString(skill.config)
	}
	if root == "" {
		root = filepath.Join("..", "skills", skill.name)
	}
	data, e := buildSkillBundle(root, skill)
	if e != nil {
		HandleErrorInternalServerError(c, errors.New("Skill包暂不可用，请检查部署文件"))
		return
	}
	c.Header("Content-Disposition", `attachment; filename="`+skill.name+`.zip"`)
	c.Data(200, "application/zip", data)
}
