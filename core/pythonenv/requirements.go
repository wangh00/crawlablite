package pythonenv

import (
	"crawlablite.local/core/entity"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// No Python/project execution and no network during discovery or scanning.
func checkedFile(root, rel string) (string, error) {
	root, e := filepath.Abs(root)
	if e != nil {
		return "", e
	}
	if filepath.IsAbs(rel) || strings.ContainsAny(rel, ":\x00\\") {
		return "", errors.New("requirements路径必须在当前爬虫内")
	}
	path := filepath.Join(root, filepath.FromSlash(rel))
	r, e := filepath.Rel(root, path)
	if e != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		return "", errors.New("requirements路径越界")
	}
	fi, e := os.Lstat(root)
	if e != nil {
		return "", e
	}
	if fi.Mode()&os.ModeSymlink != 0 || !fi.IsDir() {
		return "", errors.New("爬虫目录不能是符号链接")
	}
	p := root
	for _, part := range strings.Split(r, string(filepath.Separator)) {
		p = filepath.Join(p, part)
		fi, e = os.Lstat(p)
		if e != nil {
			return "", e
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("requirements不接受符号链接")
		}
	}
	if !fi.Mode().IsRegular() || fi.Size() > 262144 {
		return "", errors.New("requirements文件必须是256KiB内的普通文件")
	}
	return path, nil
}
func Discover(root string) ([]string, error) {
	if _, e := checkedFile(root, "."); e != nil { // checkedFile requires a file; validate root separately below.
		fi, err := os.Lstat(root)
		if err != nil {
			return nil, err
		}
		if !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
			return nil, errors.New("invalid crawler directory")
		}
	}
	paths := []string{}
	visited := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		visited++
		if visited > 5000 {
			return errors.New("扫描超过5000个目录项，请缩小项目")
		}
		if d.Type()&os.ModeSymlink != 0 {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".venv", "venv", "env", "node_modules", "__pycache__", ".cache":
				if path != root {
					return filepath.SkipDir
				}
			}
			return nil
		}
		name := strings.ToLower(d.Name())
		if strings.HasPrefix(name, "requirements") && strings.HasSuffix(name, ".txt") {
			rel, _ := filepath.Rel(root, path)
			paths = append(paths, filepath.ToSlash(rel))
			if len(paths) > 50 {
				return errors.New("requirements文件超过50个")
			}
		}
		return nil
	})
	sort.Strings(paths)
	return paths, err
}
func ScanRequirements(root, entry string) (entity.RequirementReport, error) {
	report := entity.RequirementReport{Path: entry, Issues: []entity.RequirementIssue{}, Files: []entity.RequirementFile{}}
	seen, visiting := map[string]bool{}, map[string]bool{}
	rawHashes := map[string]string{}
	total := 0
	var read func(string) error
	read = func(rel string) error {
		rel = filepath.ToSlash(filepath.Clean(filepath.FromSlash(rel)))
		if visiting[rel] {
			return errors.New("requirements循环引用")
		}
		if seen[rel] {
			return nil
		}
		if len(seen) >= 32 {
			return errors.New("requirements引用超过32个文件")
		}
		path, e := checkedFile(root, rel)
		if e != nil {
			return e
		}
		f, e := os.Open(path)
		if e != nil {
			return e
		}
		data, e := io.ReadAll(io.LimitReader(f, 262145))
		f.Close()
		if len(data) > 262144 {
			return errors.New("requirements file changed or exceeds 256KiB")
		}
		if e != nil {
			return e
		}
		total += len(data)
		if total > 1048576 {
			return errors.New("requirements总内容超过1MiB")
		}
		seen[rel] = true
		visiting[rel] = true
		h := sha256.Sum256(data)
		rawHashes[rel] = hex.EncodeToString(h[:])
		var normalized []string
		lines := strings.Split(strings.ReplaceAll(strings.TrimPrefix(string(data), "\ufeff"), "\r\n", "\n"), "\n")
		pending := ""
		for i, line := range lines {
			line = strings.TrimSpace(line)
			if strings.HasSuffix(line, "\\") {
				pending += strings.TrimSuffix(line, "\\") + " "
				continue
			}
			line = pending + line
			pending = ""
			quote := rune(0)
			for j, c := range line {
				if (c == '\'' || c == '"') && (quote == 0 || quote == c) {
					if quote == 0 {
						quote = c
					} else {
						quote = 0
					}
				}
				if c == '#' && quote == 0 {
					line = line[:j]
					break
				}
			}
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			kind, target := "", ""
			for _, p := range []string{"-r ", "-c ", "--requirement ", "--constraint ", "--requirement=", "--constraint="} {
				if strings.HasPrefix(line, p) {
					target = strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, p)), "\"'")
					kind = "-r"
					if strings.HasPrefix(p, "-c") || strings.HasPrefix(p, "--constraint") {
						kind = "-c"
					}
					break
				}
			}
			if kind != "" {
				if filepath.IsAbs(target) || strings.ContainsAny(target, ":\\\x00\r\n\t ") {
					return errors.New("unsupported requirement include path")
				}
				child := filepath.ToSlash(filepath.Clean(filepath.Join(filepath.Dir(rel), target)))
				if target == "" {
					return errors.New("requirements引用路径为空")
				}
				if e := read(child); e != nil {
					return e
				}
				relative, _ := filepath.Rel(filepath.Dir(rel), child)
				normalized = append(normalized, kind+" "+filepath.ToSlash(relative))
				continue
			}
			if !ValidRequirement(line) {
				report.Issues = append(report.Issues, entity.RequirementIssue{Path: rel, Line: i + 1, Code: "unsupported_requirement_or_pip_option"})
				continue
			}
			report.Entries++
			if report.Entries > 2000 {
				return errors.New("依赖声明超过2000条")
			}
			normalized = append(normalized, line)
		}
		if pending != "" {
			report.Issues = append(report.Issues, entity.RequirementIssue{Path: rel, Line: len(lines), Code: "unfinished_continuation"})
		}
		visiting[rel] = false
		report.Files = append(report.Files, entity.RequirementFile{Path: rel, Content: strings.Join(normalized, "\n") + "\n"})
		return nil
	}
	if e := read(entry); e != nil {
		return report, e
	}
	sort.Slice(report.Files, func(i, j int) bool { return report.Files[i].Path < report.Files[j].Path })
	h := sha256.New()
	h.Write([]byte(entry + "\x00"))
	for _, f := range report.Files {
		h.Write([]byte(f.Path + "\x00" + rawHashes[f.Path] + "\x00"))
	}
	report.Digest = hex.EncodeToString(h.Sum(nil))
	report.Installable = len(report.Issues) == 0
	return report, nil
}
