package user

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

var jwtKeyLock sync.Mutex

func privateJWTSecret() (string, error) {
	jwtKeyLock.Lock()
	defer jwtKeyLock.Unlock()
	path := os.Getenv("CRAWLABLITE_AUTH_JWT_KEY_FILE")
	if path == "" {
		home, e := os.UserHomeDir()
		if e != nil {
			return "", e
		}
		path = filepath.Join(home, ".crawlablite", "api-jwt.key")
	}
	if !filepath.IsAbs(path) {
		return "", errors.New("JWT key path must be absolute")
	}
	b, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		if e = os.MkdirAll(filepath.Dir(path), 0700); e != nil {
			return "", e
		}
		b = make([]byte, 32)
		if _, e = rand.Read(b); e != nil {
			return "", e
		}
		f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if os.IsExist(e) {
			b, e = os.ReadFile(path)
		} else if e == nil {
			_, e = f.Write(b)
			if e == nil {
				e = f.Sync()
			}
			if closeErr := f.Close(); e == nil {
				e = closeErr
			}
		}
		if e != nil {
			return "", e
		}
	}
	if e != nil || len(b) != 32 {
		return "", errors.New("JWT signing key unavailable; restore data/metadata/api-jwt.key")
	}
	return hex.EncodeToString(b), nil
}
