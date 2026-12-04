package fs

import (
	"crawlablite.local/core/entity"
	"crawlablite.local/core/interfaces"
	"crawlablite.local/core/utils"
	"crawlablite.local/trace"
	"fmt"
	"github.com/google/uuid"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type ServiceV2 struct {
	// settings
	rootPath  string
	skipNames []string
}

func (svc *ServiceV2) List(path string) (files []interfaces.FsFileInfo, err error) {
	SourceGate.RLock()
	defer SourceGate.RUnlock()
	// Normalize the provided path
	normPath := filepath.Clean(path)
	if normPath == "." {
		normPath = ""
	}
	fullPath, err := svc.safePath(normPath)
	if err != nil {
		return nil, err
	}

	// Temporary map to hold directory information and their children
	dirMap := make(map[string]*entity.FsFileInfo)

	// Use filepath.Walk to recursively traverse directories
	err = filepath.Walk(fullPath, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(svc.rootPath, p)
		if err != nil {
			return err
		}

		fi := &entity.FsFileInfo{
			Name:      info.Name(),
			Path:      filepath.ToSlash(relPath),
			FullPath:  p,
			Extension: filepath.Ext(p),
			IsDir:     info.IsDir(),
			FileSize:  info.Size(),
			ModTime:   info.ModTime(),
			Mode:      info.Mode(),
			Children:  nil,
		}

		// Skip files/folders matching the pattern
		if strings.HasPrefix(fi.Name, ".crawlablite-npm-") {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		for _, name := range svc.skipNames {
			if fi.Name == name {
				if info.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
		}

		if info.IsDir() {
			dirMap[p] = fi
		}

		if parentDir := filepath.Dir(p); parentDir != p && dirMap[parentDir] != nil {
			dirMap[parentDir].Children = append(dirMap[parentDir].Children, fi)
		}

		return nil
	})

	if rootInfo, ok := dirMap[fullPath]; ok {
		for _, info := range rootInfo.GetChildren() {
			files = append(files, info)
		}
	}

	return files, err
}

func (svc *ServiceV2) GetFile(path string) (data []byte, err error) {
	SourceGate.RLock()
	defer SourceGate.RUnlock()
	full, e := svc.safePath(path)
	if e != nil {
		return nil, e
	}
	return os.ReadFile(full)
}

func (svc *ServiceV2) GetFileInfo(path string) (file interfaces.FsFileInfo, err error) {
	SourceGate.RLock()
	defer SourceGate.RUnlock()
	full, e := svc.safePath(path)
	if e != nil {
		return nil, e
	}
	f, err := os.Stat(full)
	if err != nil {
		return nil, err
	}
	return &entity.FsFileInfo{
		Name:      f.Name(),
		Path:      path,
		FullPath:  full,
		Extension: filepath.Ext(path),
		IsDir:     f.IsDir(),
		FileSize:  f.Size(),
		ModTime:   f.ModTime(),
		Mode:      f.Mode(),
		Children:  nil,
	}, nil
}

func (svc *ServiceV2) Save(path string, data []byte) (err error) {
	SourceGate.Lock()
	defer SourceGate.Unlock()
	full, e := svc.safePath(path)
	if e != nil {
		return e
	}
	// Create directories if not exist
	dir := filepath.Dir(full)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	// Write file
	return os.WriteFile(full, data, 0644)
}

func (svc *ServiceV2) CreateDir(path string) (err error) {
	SourceGate.Lock()
	defer SourceGate.Unlock()
	full, e := svc.safePath(path)
	if e != nil {
		return e
	}
	return os.MkdirAll(full, 0755)
}

func (svc *ServiceV2) Rename(path, newPath string) (err error) {
	SourceGate.Lock()
	defer SourceGate.Unlock()
	oldPath, e := svc.safePath(path)
	if e != nil {
		return e
	}
	newFullPath, e := svc.safePath(newPath)
	if e != nil {
		return e
	}
	return os.Rename(oldPath, newFullPath)
}

func (svc *ServiceV2) Delete(path string) (err error) {
	SourceGate.Lock()
	defer SourceGate.Unlock()
	fullPath, e := svc.safePath(path)
	if e != nil {
		return e
	}
	return os.RemoveAll(fullPath)
}

func (svc *ServiceV2) Copy(path, newPath string) (err error) {
	SourceGate.Lock()
	defer SourceGate.Unlock()
	srcPath, e := svc.safePath(path)
	if e != nil {
		return e
	}
	destPath, e := svc.safePath(newPath)
	if e != nil {
		return e
	}
	if e = rejectCopyLinks(srcPath); e != nil {
		return e
	}

	// Get source info
	srcInfo, err := os.Stat(srcPath)
	if err != nil {
		return err
	}

	// If source is file, copy it
	if !srcInfo.IsDir() {
		srcFile, err := os.Open(srcPath)
		if err != nil {
			return err
		}
		defer srcFile.Close()

		destFile, err := os.Create(destPath)
		if err != nil {
			return err
		}
		defer destFile.Close()

		_, err = io.Copy(destFile, srcFile)

		return err
	} else {
		// If source is directory, copy it recursively
		return utils.CopyDir(srcPath, destPath)
	}
}

func (svc *ServiceV2) Export() (resultPath string, err error) {
	SourceGate.RLock()
	defer SourceGate.RUnlock()
	if e := rejectCopyLinks(svc.rootPath); e != nil {
		return "", e
	}
	zipFilePath := filepath.Join(os.TempDir(), uuid.New().String()+".zip")
	if err := utils.ZipDirectory(svc.rootPath, zipFilePath); err != nil {
		return "", trace.TraceError(err)
	}

	return zipFilePath, nil
}

func NewFsServiceV2(path string) (svc interfaces.FsServiceV2) {
	return &ServiceV2{
		rootPath:  path,
		skipNames: []string{".git", "node_modules"},
	}
}

func (svc *ServiceV2) safePath(value string) (string, error) {
	if value == "/" || value == "~" {
		value = "."
	}
	if strings.HasPrefix(value, "/") || (len(value) > 0 && value[0] == 92) || filepath.IsAbs(value) || filepath.VolumeName(value) != "" || strings.Contains(value, ":") || strings.ContainsRune(value, 0) {
		return "", fmt.Errorf("file path must stay inside this crawler")
	}
	value = strings.ReplaceAll(value, "\\", "/")
	clean := filepath.Clean(value)
	if clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("file path escapes crawler root")
	}
	base, e := filepath.Abs(svc.rootPath)
	if e != nil {
		return "", e
	}
	if info, e := os.Lstat(base); e == nil && info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("crawler root cannot be a symlink")
	}
	target := filepath.Join(base, clean)
	rel, e := filepath.Rel(base, target)
	if e != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("file path escapes crawler root")
	}
	current := base
	for _, part := range strings.Split(rel, string(os.PathSeparator)) {
		current = filepath.Join(current, part)
		info, e := os.Lstat(current)
		if os.IsNotExist(e) {
			break
		}
		if e != nil {
			return "", e
		}
		if info.Mode()&os.ModeSymlink != 0 {
			actual, e := filepath.EvalSymlinks(current)
			if e != nil {
				return "", e
			}
			relative, e := filepath.Rel(base, actual)
			if e != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(os.PathSeparator)) {
				return "", fmt.Errorf("symlink escapes crawler root")
			}
		}
	}
	return target, nil
}
func rejectCopyLinks(root string) error {
	return filepath.Walk(root, func(p string, info os.FileInfo, e error) error {
		if e != nil {
			return e
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("copy/export cannot include symlinks")
		}
		return nil
	})
}

func (svc *ServiceV2) ResolvePath(path string) (string, error) { return svc.safePath(path) }
