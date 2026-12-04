package pythonenv

import (
	"errors"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"os"
	"path/filepath"
)

func Lock(id primitive.ObjectID, exclusive bool) (func(), error) {
	if id.IsZero() {
		return nil, errors.New("invalid environment id")
	}
	root, e := filepath.Abs(Root())
	if e != nil {
		return nil, e
	}
	if e = os.MkdirAll(filepath.Join(root, "locks"), 0700); e != nil {
		return nil, e
	}
	for _, p := range []string{root, filepath.Join(root, "locks")} {
		fi, e := os.Lstat(p)
		if e != nil {
			return nil, e
		}
		if fi.Mode()&os.ModeSymlink != 0 || !fi.IsDir() {
			return nil, errors.New("environment storage must not be a symlink")
		}
	}
	f, e := os.OpenFile(filepath.Join(root, "locks", id.Hex()+".lock"), os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return nil, e
	}
	if e = lockFile(f, exclusive); e != nil {
		f.Close()
		return nil, errors.New("环境正在被任务或安装操作使用，请稍后重试")
	}
	return func() { unlockFile(f); f.Close() }, nil
}
