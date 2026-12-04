package nodeenv

import (
	"crawlablite.local/core/entity"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

func ValidRegistry(value string) bool {
	u, e := url.Parse(value)
	return e == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" && u.User == nil && u.RawQuery == "" && u.Fragment == "" && len(value) <= 500 && !strings.ContainsAny(value, "\r\n\x00")
}

// Strict project-relative paths and no symlink traversal, including existing ancestors.
func ProjectPath(root, rel string) (string, error) {
	if filepath.IsAbs(rel) || strings.HasPrefix(rel, "/") || filepath.VolumeName(rel) != "" || strings.ContainsAny(rel, ":\\\x00\r\n") {
		return "", errors.New("npm路径必须在当前爬虫内")
	}
	clean := filepath.Clean(filepath.FromSlash(rel))
	if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", errors.New("npm路径越界")
	}
	base, e := filepath.Abs(root)
	if e != nil {
		return "", e
	}
	current := base
	for _, part := range append([]string{""}, strings.Split(clean, string(filepath.Separator))...) {
		if part != "" && part != "." {
			current = filepath.Join(current, part)
		}
		fi, e := os.Lstat(current)
		if os.IsNotExist(e) {
			break
		}
		if e != nil {
			return "", e
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("npm路径不接受符号链接")
		}
	}
	return filepath.Join(base, clean), nil
}

func Discover(root string) ([]string, error) {
	if _, e := ProjectPath(root, "."); e != nil {
		return nil, e
	}
	files := []string{}
	count := 0
	e := filepath.WalkDir(root, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		count++
		if count > 5000 {
			return errors.New("扫描超过5000个目录项")
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if d.IsDir() {
			if path != root && (d.Name() == "node_modules" || d.Name() == ".git" || d.Name() == ".venv" || d.Name() == "venv" || d.Name() == "__pycache__" || strings.HasPrefix(d.Name(), ".crawlablite-npm-")) {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() == "package.json" {
			rel, _ := filepath.Rel(root, path)
			files = append(files, filepath.ToSlash(rel))
			if len(files) > 50 {
				return errors.New("package.json超过50个")
			}
		}
		return nil
	})
	sort.Strings(files)
	return files, e
}

func readManifest(root, rel string, limit int64) ([]byte, error) {
	p, e := ProjectPath(root, rel)
	if e != nil {
		return nil, e
	}
	fi, e := os.Stat(p)
	if e != nil {
		return nil, e
	}
	if !fi.Mode().IsRegular() || fi.Size() > limit {
		return nil, errors.New("npm清单过大或不是普通文件")
	}
	f, e := os.Open(p)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, limit+1))
	if int64(len(b)) > limit {
		return nil, errors.New("npm清单超过限制")
	}
	return b, e
}

var packageName = regexp.MustCompile(`^(?:@[a-zA-Z0-9_.-]+/)?[a-zA-Z0-9_.-]+$`)
var packageVersion = regexp.MustCompile(`^[a-zA-Z0-9*^~<>=|+_.! -]{1,200}$`)

func Scan(root, entry string) (entity.NodeManifest, error) {
	r := entity.NodeManifest{Path: entry, Command: "install", Issues: []string{}, Files: []entity.RequirementFile{}}
	if filepath.ToSlash(filepath.Clean(filepath.FromSlash(entry))) != entry || filepath.Base(entry) != "package.json" {
		return r, errors.New("请选择项目内package.json")
	}
	b, e := readManifest(root, entry, 256*1024)
	if e != nil {
		return r, e
	}
	var pkg map[string]json.RawMessage
	if e = json.Unmarshal(b, &pkg); e != nil || pkg == nil {
		return r, errors.New("package.json不是有效JSON对象")
	}
	if raw := pkg["workspaces"]; len(raw) > 0 && string(raw) != "null" {
		r.Issues = append(r.Issues, "workspaces_not_supported")
	}
	if raw := pkg["packageManager"]; len(raw) > 0 {
		var manager string
		if json.Unmarshal(raw, &manager) != nil || !strings.HasPrefix(manager, "npm@") {
			r.Issues = append(r.Issues, "npm_only")
		}
	}
	for _, key := range []string{"dependencies", "devDependencies", "optionalDependencies", "peerDependencies"} {
		if len(pkg[key]) == 0 {
			continue
		}
		var deps map[string]string
		if json.Unmarshal(pkg[key], &deps) != nil {
			r.Issues = append(r.Issues, "invalid_dependencies")
			continue
		}
		if key != "peerDependencies" {
			r.Entries += len(deps)
		}
		for name, version := range deps {
			if !packageName.MatchString(name) || !packageVersion.MatchString(version) {
				r.Issues = append(r.Issues, "registry_packages_only")
				break
			}
		}
	}
	if r.Entries > 2000 {
		r.Issues = append(r.Issues, "too_many_dependencies")
	}
	// Overrides can hide file/git/URL dependencies; keep this first implementation explicit.
	if len(pkg["overrides"]) > 0 && string(pkg["overrides"]) != "{}" {
		r.Issues = append(r.Issues, "overrides_not_supported")
	}
	r.Files = append(r.Files, entity.RequirementFile{Path: entry, Content: string(b)})
	for _, name := range []string{"npm-shrinkwrap.json", "package-lock.json"} {
		rel := filepath.ToSlash(filepath.Join(filepath.Dir(entry), name))
		p, e := ProjectPath(root, rel)
		if e != nil {
			return r, e
		}
		if _, e = os.Lstat(p); os.IsNotExist(e) {
			continue
		} else if e != nil {
			return r, e
		}
		lock, e := readManifest(root, rel, 1024*1024)
		if e != nil {
			return r, e
		}
		var data map[string]any
		if json.Unmarshal(lock, &data) != nil || data == nil {
			return r, errors.New("npm锁文件不是有效JSON对象")
		}
		v, _ := data["lockfileVersion"].(float64)
		if v != 1 && v != 2 && v != 3 {
			r.Issues = append(r.Issues, "unsupported_lock_version")
		}
		var check func(any)
		check = func(value any) {
			switch x := value.(type) {
			case map[string]any:
				for k, v := range x {
					if k == "version" {
						if s, ok := v.(string); ok && (strings.Contains(s, ":") || strings.HasPrefix(s, "../") || strings.HasPrefix(s, "/") || strings.HasPrefix(s, "~/")) {
							r.Issues = append(r.Issues, "registry_packages_only")
						}
					}
					if k == "resolved" {
						s, ok := v.(string)
						u, e := url.Parse(s)
						if !ok || e != nil || u.Scheme != "https" && u.Scheme != "http" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
							r.Issues = append(r.Issues, "registry_packages_only")
						}
					}
					if k == "link" && v == true {
						r.Issues = append(r.Issues, "registry_packages_only")
					}
					check(v)
				}
			case []any:
				for _, v := range x {
					check(v)
				}
			}
		}
		check(data)
		r.LockFile = rel
		r.Command = "ci"
		r.Files = append(r.Files, entity.RequirementFile{Path: rel, Content: string(lock)})
		break
	}
	r.Digest = digestFiles(r.Files)
	unique := map[string]bool{}
	issues := []string{}
	for _, s := range r.Issues {
		if !unique[s] {
			issues = append(issues, s)
			unique[s] = true
		}
	}
	r.Issues = issues
	r.Installable = len(r.Issues) == 0
	return r, nil
}

func digestFiles(files []entity.RequirementFile) string {
	h := sha256.New()
	for _, f := range files {
		h.Write([]byte(f.Path))
		h.Write([]byte{0})
		h.Write([]byte(f.Content))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}
