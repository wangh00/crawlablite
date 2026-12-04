package nodeenv

import (
	"crawlablite.local/core/config"
	"errors"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"os"
	"path/filepath"
)

func Lock(id primitive.ObjectID, exclusive bool) (func(), error) {
	if id.IsZero() {
		return nil, errors.New("invalid crawler id")
	}
	root := filepath.Join(filepath.Dir(config.GetConfigPath()), "node-dependency-locks")
	if e := os.MkdirAll(root, 0700); e != nil {
		return nil, e
	}
	fi, e := os.Lstat(root)
	if e != nil || !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("invalid npm lock directory")
	}
	p := filepath.Join(root, id.Hex()+".lock")
	if fi, e := os.Lstat(p); e == nil && (!fi.Mode().IsRegular() || fi.Mode()&os.ModeSymlink != 0) {
		return nil, errors.New("invalid npm lock file")
	}
	f, e := os.OpenFile(p, os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return nil, e
	}
	if e = lockFile(f, exclusive); e != nil {
		f.Close()
		return nil, errors.New("项目正在运行或安装npm依赖，请稍后重试")
	}
	return func() { unlockFile(f); f.Close() }, nil
}
