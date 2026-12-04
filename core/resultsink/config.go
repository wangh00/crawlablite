package resultsink

import (
	models "crawlablite.local/core/models/models/v2"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

var identifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,62}$`)

func ValidateIdentifier(s string) error {
	if !identifier.MatchString(s) {
		return errors.New("SQL table/schema must be 1-63 ASCII letters, digits or underscores, starting with a letter or underscore")
	}
	return nil
}
func ValidateConfig(ds *models.ResultDataSourceV2) error {
	ds.Name = strings.TrimSpace(ds.Name)
	ds.Host = strings.TrimSpace(ds.Host)
	if ds.Name == "" || len(ds.Name) > 120 {
		return errors.New("data source name is required (max 120 characters)")
	}
	if ds.Type != "mysql" && ds.Type != "postgresql" {
		return errors.New("only MySQL and PostgreSQL external result sinks are supported")
	}
	if ds.ConnectType == "" {
		ds.ConnectType = "standard"
	}
	if ds.ConnectType != "standard" {
		return errors.New("only host/port connections are supported")
	}
	if ds.Host == "" || strings.ContainsAny(ds.Host, "/\\\x00\r\n ") {
		return errors.New("a database host/IP is required, without a URL or port")
	}
	if ds.Port == 0 {
		if ds.Type == "mysql" {
			ds.Port = 3306
		} else {
			ds.Port = 5432
		}
	}
	if ds.Port < 1 || ds.Port > 65535 {
		return errors.New("database port must be 1-65535")
	}
	if ds.Database == "" || len(ds.Database) > 128 || strings.ContainsAny(ds.Database, "\x00\r\n/?\\") {
		return errors.New("an existing target database name is required")
	}
	if ds.Username == "" || strings.ContainsRune(ds.Username, '\x00') {
		return errors.New("database username is required")
	}
	if ds.Schema == "" {
		ds.Schema = "public"
	}
	if ds.Type == "postgresql" {
		if err := ValidateIdentifier(ds.Schema); err != nil {
			return err
		}
	}
	if ds.TLSMode == "" {
		ds.TLSMode = "disable"
	}
	if ds.Type == "mysql" && ds.TLSMode != "disable" && ds.TLSMode != "verify-full" {
		return errors.New("MySQL TLS mode must be disable or verify-full")
	}
	if ds.Type == "postgresql" && ds.TLSMode != "disable" && ds.TLSMode != "require" && ds.TLSMode != "verify-ca" && ds.TLSMode != "verify-full" {
		return errors.New("invalid PostgreSQL sslmode")
	}
	return nil
}
func Address(ds *models.ResultDataSourceV2) string {
	return net.JoinHostPort(ds.Host, strconv.Itoa(ds.Port))
}

// Error strings from drivers can include credentials/DSNs. Only classify errors exposed to clients/logs.
func PublicError(err error) error {
	if err == nil {
		return nil
	}
	return errors.New("database operation failed; check host/port, credentials, TLS, database/schema, table layout and SELECT/INSERT/CREATE permissions")
}

var keyMu sync.Mutex

func keyPath() (string, error) {
	if p := os.Getenv("CRAWLABLITE_RESULT_SECRET_KEY_FILE"); p != "" {
		if !filepath.IsAbs(p) {
			return "", errors.New("result secret key path must be absolute")
		}
		return p, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".crawlablite", "result-sink.key"), nil
}
func secretKey(create bool) ([]byte, error) {
	keyMu.Lock()
	defer keyMu.Unlock()
	path, err := keyPath()
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) && create {
		if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return nil, err
		}
		b = make([]byte, 32)
		if _, err = rand.Read(b); err != nil {
			return nil, err
		}
		f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if errors.Is(e, os.ErrExist) {
			b, err = os.ReadFile(path)
		} else if e != nil {
			return nil, e
		} else {
			_, err = f.Write(b)
			if err == nil {
				err = f.Sync()
			}
			if e = f.Close(); err == nil {
				err = e
			}
		}
	}
	if err != nil {
		return nil, errors.New("result credential key unavailable; restore the master metadata volume/key")
	}
	if len(b) != 32 {
		return nil, errors.New("invalid result credential key")
	}
	return b, nil
}
func EncryptPassword(password string) (string, error) {
	key, err := secretKey(true)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return "", err
	}
	return "v1:" + base64.StdEncoding.EncodeToString(gcm.Seal(nonce, nonce, []byte(password), []byte("crawlablite-result-password-v1"))), nil
}
func DecryptPassword(value string) (string, error) {
	if !strings.HasPrefix(value, "v1:") {
		return "", errors.New("invalid result credential ciphertext")
	}
	key, err := secretKey(false)
	if err != nil {
		return "", err
	}
	block, _ := aes.NewCipher(key)
	gcm, _ := cipher.NewGCM(block)
	b, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(value, "v1:"))
	if err != nil || len(b) < gcm.NonceSize() {
		return "", errors.New("invalid result credential ciphertext")
	}
	plain, err := gcm.Open(nil, b[:gcm.NonceSize()], b[gcm.NonceSize():], []byte("crawlablite-result-password-v1"))
	if err != nil {
		return "", fmt.Errorf("result credential decryption failed")
	}
	return string(plain), nil
}
