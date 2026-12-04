// Package projectsync implements bounded, optimistic, idle-only source releases.
// The HTTP controller owns lifecycle/task locks; this package never starts code.
package projectsync

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	projectfs "crawlablite.local/core/fs"
	"golang.org/x/text/unicode/norm"
)

const (
	Version          = 1
	MaxFiles         = 2000
	MaxFileBytes     = 8 << 20
	MaxSourceBytes   = 64 << 20
	MaxBundleBytes   = 68 << 20
	MaxManifestBytes = 8 << 20
	HistoryLimit     = 5
)

var (
	ErrConflict  = errors.New("平台代码已变化，请重新拉取并合并；未覆盖任何文件")
	ErrRecovery  = errors.New("项目存在未完成的发布，请先查看 status 并 recover；任务启动和文件修改已阻止")
	identifier   = regexp.MustCompile(`^[a-f0-9]{24}$`)
	ReleaseID    = regexp.MustCompile(`^[a-f0-9]{32}$`)
	hashPattern  = regexp.MustCompile(`^[a-f0-9]{64}$`)
	reservedName = regexp.MustCompile(`^(COM|LPT)[0-9]$`)
)

type File struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
	Mode   uint32 `json:"mode"`
}

type Manifest struct {
	Version  int    `json:"version"`
	SpiderID string `json:"spider_id"`
	Revision string `json:"revision"`
	Files    []File `json:"files"`
}

type Change struct {
	Path   string `json:"path"`
	Before *File  `json:"before"`
	After  *File  `json:"after"`
}

type BundleManifest struct {
	Version  int      `json:"version"`
	SpiderID string   `json:"spider_id"`
	Release  string   `json:"release_id"`
	Base     string   `json:"base_revision"`
	Files    []File   `json:"files"`
	Deletes  []string `json:"deletes"`
}

type Bundle struct {
	BundleManifest
	Hash string
	Data map[string][]byte
}

// This fixed v1 policy is shared with the standalone client. Excluded content
// stays on its original host and is never backed up, uploaded, or deleted here.
func Excluded(p string) bool {
	parts := strings.Split(strings.ToLower(p), "/")
	for _, s := range parts {
		if strings.HasPrefix(s, ".crawlablite-") || strings.HasPrefix(s, ".env") ||
			strings.HasSuffix(s, ".pem") || strings.HasSuffix(s, ".key") ||
			strings.HasPrefix(s, "id_rsa") || strings.HasPrefix(s, "id_ed25519") {
			return true
		}
		switch s {
		case ".git", ".svn", ".hg", ".venv", "venv", "node_modules", "__pycache__", ".cache", ".pytest_cache", ".mypy_cache", ".idea", ".vscode", "credentials.json":
			return true
		}
	}
	switch parts[0] {
	case "data", "logs", "output", "outputs", "downloads", "results", "artifacts", "dist", "build":
		return true
	}
	last := parts[len(parts)-1]
	return strings.HasSuffix(last, ".pyc") || strings.HasSuffix(last, ".pyo") || strings.HasSuffix(last, ".log")
}

func ValidatePath(p string) error {
	if p == "" || len(p) > 1024 || !utf8.ValidString(p) || norm.NFC.String(p) != p || strings.ContainsAny(p, `\:<>"|?*`) || strings.HasPrefix(p, "/") || Excluded(p) {
		return fmt.Errorf("不支持或被排除的源码路径: %q", p)
	}
	parts := strings.Split(p, "/")
	if len(parts) > 16 {
		return errors.New("源码目录层级过深")
	}
	for _, s := range parts {
		if s == "" || s == "." || s == ".." || len(s) > 255 || strings.TrimRight(s, " .") != s {
			return fmt.Errorf("无效源码路径: %q", p)
		}
		for _, r := range s {
			if unicode.IsControl(r) {
				return errors.New("路径不能包含控制字符")
			}
		}
		stem := strings.ToUpper(strings.SplitN(s, ".", 2)[0])
		if stem == "CON" || stem == "PRN" || stem == "AUX" || stem == "NUL" || reservedName.MatchString(stem) {
			return errors.New("不支持 Windows 保留文件名")
		}
	}
	return nil
}

func validateFiles(files []File) error {
	return validateFileList(files, true)
}

func validateFileList(files []File, limits bool) error {
	if limits && len(files) > MaxFiles {
		return errors.New("源码文件超过 2000 个")
	}
	var total int64
	prefixes, leaves := map[string]string{}, map[string]bool{}
	for _, f := range files {
		if err := ValidatePath(f.Path); err != nil {
			return err
		}
		if !hashPattern.MatchString(f.SHA256) || f.Size < 0 || f.Size > MaxFileBytes || (f.Mode != 0644 && f.Mode != 0755) {
			return errors.New("源码哈希、大小或权限无效")
		}
		total += f.Size
		if limits && total > MaxSourceBytes {
			return errors.New("源码总量超过 64 MiB")
		}
		key := strings.ToLower(f.Path)
		if leaves[key] {
			return errors.New("源码路径重复或大小写冲突")
		}
		leaves[key] = true
		parts := strings.Split(f.Path, "/")
		for i := range parts {
			prefix := strings.Join(parts[:i+1], "/")
			k := strings.ToLower(prefix)
			if old, ok := prefixes[k]; ok && old != prefix {
				return errors.New("目录名称大小写冲突")
			}
			prefixes[k] = prefix
		}
	}
	for leaf := range leaves {
		for p := filepath.ToSlash(filepath.Dir(leaf)); p != "."; p = filepath.ToSlash(filepath.Dir(p)) {
			if leaves[p] {
				return errors.New("文件与目录路径冲突；请分两次发布此类结构变更")
			}
		}
	}
	return nil
}

func digest(b []byte) string { sum := sha256.Sum256(b); return hex.EncodeToString(sum[:]) }

func makeManifest(id string, files []File) Manifest {
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	if files == nil {
		files = []File{}
	}
	h := sha256.New()
	for _, f := range files {
		fmt.Fprintf(h, "%s\x00%s\x00%d\x00%d\n", f.Path, f.SHA256, f.Size, f.Mode)
	}
	return Manifest{Version, id, hex.EncodeToString(h.Sum(nil)), files}
}

func rootPath(workspace, id string) (string, error) {
	if !identifier.MatchString(id) || id == strings.Repeat("0", 24) {
		return "", errors.New("无效爬虫 ID")
	}
	if err := projectfs.CheckProjectClear(workspace, id); err != nil {
		return "", err
	}
	return filepath.Join(workspace, id), nil
}

func readRegular(p string, max int64) ([]byte, os.FileInfo, error) {
	fi, err := os.Lstat(p)
	if err != nil {
		return nil, nil, err
	}
	if !fi.Mode().IsRegular() || fi.Mode()&os.ModeSymlink != 0 || fi.Size() > max {
		return nil, nil, errors.New("源码/发布记录不是普通文件或超过上限")
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(fi, opened) {
		return nil, nil, errors.New("文件在读取期间变化")
	}
	b, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil || int64(len(b)) > max || int64(len(b)) != fi.Size() {
		return nil, nil, errors.New("文件大小在读取期间变化或超过上限")
	}
	return b, fi, nil
}

// Snapshot follows no symlinks. The caller must hold a lifecycle read/write lock.
func Snapshot(workspace, id string, includeData bool) (Manifest, map[string][]byte, error) {
	projectfs.SourceGate.RLock()
	defer projectfs.SourceGate.RUnlock()
	return sourceSnapshot(workspace, id, includeData)
}

func sourceSnapshot(workspace, id string, includeData bool) (Manifest, map[string][]byte, error) {
	root, err := rootPath(workspace, id)
	if err != nil {
		return Manifest{}, nil, err
	}
	files, data := []File{}, map[string][]byte{}
	var total int64
	err = filepath.Walk(root, func(p string, fi os.FileInfo, err error) error {
		if p == root && os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if p == root {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(rel)
		if Excluded(name) {
			if fi.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if err = ValidatePath(name); err != nil {
			return err
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			return errors.New("源码包含符号链接，请改为项目内的普通文件")
		}
		if fi.IsDir() {
			return nil
		}
		b, opened, err := readRegular(p, MaxFileBytes)
		if err != nil {
			return err
		}
		mode := uint32(0644)
		if opened.Mode()&0111 != 0 {
			mode = 0755
		}
		files = append(files, File{name, digest(b), int64(len(b)), mode})
		total += int64(len(b))
		if len(files) > MaxFiles || total > MaxSourceBytes {
			return errors.New("源码超过 2000 个文件或 64 MiB 上限")
		}
		if includeData {
			data[name] = b
		}
		return nil
	})
	if err == nil {
		err = validateFiles(files)
	}
	if err != nil {
		return Manifest{}, nil, err
	}
	return makeManifest(id, files), data, nil
}

// StrictJSON rejects duplicate (including case-folded) object keys at all depths,
// unknown fields, trailing JSON, and ambiguous null top-level payloads.
func StrictJSON(raw []byte, out any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	var walk func() error
	walk = func() error {
		t, err := d.Token()
		if err != nil {
			return err
		}
		if delim, ok := t.(json.Delim); ok {
			switch delim {
			case '{':
				seen := map[string]bool{}
				for d.More() {
					t, err = d.Token()
					if err != nil {
						return err
					}
					key, ok := t.(string)
					if !ok {
						return errors.New("无效 JSON")
					}
					key = strings.Map(func(r rune) rune {
						smallest := r
						for n := unicode.SimpleFold(r); n != r; n = unicode.SimpleFold(n) {
							if n < smallest {
								smallest = n
							}
						}
						return smallest
					}, key)
					if seen[key] {
						return errors.New("JSON 字段重复或大小写冲突")
					}
					seen[key] = true
					if err = walk(); err != nil {
						return err
					}
				}
			case '[':
				for d.More() {
					if err = walk(); err != nil {
						return err
					}
				}
			default:
				return errors.New("无效 JSON")
			}
			_, err = d.Token()
			return err
		}
		return nil
	}
	if len(raw) == 0 || raw[0] != '{' {
		return errors.New("JSON 必须是对象")
	}
	if err := walk(); err != nil {
		return err
	}
	if _, err := d.Token(); err != io.EOF {
		return errors.New("JSON 后含额外内容")
	}
	d = json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	return d.Decode(out)
}
