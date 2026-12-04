package fs

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var projectDirectoryID = regexp.MustCompile(`^[a-f0-9]{24}$`)

// CheckProjectClear is read-only. Only an independently owned crawler directory
// is accepted, never a caller-supplied relative path or a shared Git checkout.
func CheckProjectClear(workspace, id string) error {
	_, err := projectClearRoot(workspace, id)
	return err
}

func projectClearRoot(workspace, id string) (string, error) {
	if workspace == "" || !projectDirectoryID.MatchString(id) || id == strings.Repeat("0", 24) {
		return "", errors.New("未配置有效的项目目录")
	}
	base, err := filepath.Abs(workspace)
	if err != nil || base == filepath.VolumeName(base)+string(os.PathSeparator) {
		return "", errors.New("禁止清空工作区根目录")
	}
	if info, e := os.Lstat(base); e != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("工作区必须是实际的本地目录")
	}
	root := filepath.Join(base, id)
	rel, err := filepath.Rel(base, root)
	if err != nil || rel != id {
		return "", errors.New("项目目录越界")
	}
	if info, e := os.Lstat(root); e == nil {
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("项目根目录不能是文件或符号链接")
		}
	} else if !os.IsNotExist(e) {
		return "", errors.New("无法检查项目目录")
	}
	if err = checkProjectMounts(root); err != nil {
		return "", err
	}
	return root, nil
}

// ClearProjectFiles preserves the root itself, includes hidden entries, and
// unlinks symlinks rather than following them. No backup or recycle bin is kept.
// The controller must hold the lifecycle gate and verify tasks/npm are idle.
func ClearProjectFiles(workspace, id string) error {
	SourceGate.Lock()
	defer SourceGate.Unlock()
	root, err := projectClearRoot(workspace, id)
	if err != nil {
		return err
	}
	entries, err := os.ReadDir(root)
	if os.IsNotExist(err) {
		return os.Mkdir(root, 0755)
	}
	if err != nil {
		return errors.New("无法读取项目目录，未执行清空")
	}
	for _, entry := range entries {
		path := filepath.Join(root, entry.Name())
		rel, e := filepath.Rel(root, path)
		if e != nil || rel == "." || rel != entry.Name() || filepath.IsAbs(rel) {
			return errors.New("项目目录内容异常，已停止清空；请刷新检查")
		}
		if e = os.RemoveAll(path); e != nil {
			return errors.New("清空未完成，部分文件可能已删除；请刷新目录并检查文件权限")
		}
	}
	return nil
}
