package user

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPrivateJWTSecret(t *testing.T) {
	path := filepath.Join(t.TempDir(), "metadata", "api-jwt.key")
	t.Setenv("CRAWLABLITE_AUTH_JWT_KEY_FILE", path)
	a, e := privateJWTSecret()
	if e != nil || len(a) != 64 || a == "crawlab" {
		t.Fatal("invalid private signing key")
	}
	b, e := privateJWTSecret()
	if e != nil || a != b {
		t.Fatal("secret not persistent")
	}
	if e = os.WriteFile(path, []byte("bad"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = privateJWTSecret(); e == nil {
		t.Fatal("bad key silently replaced")
	}
}
