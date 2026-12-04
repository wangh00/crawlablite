package resultsink

import (
	models "crawlablite.local/core/models/models/v2"
	"encoding/json"
	"errors"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func configFixture() *models.ResultDataSourceV2 {
	return &models.ResultDataSourceV2{Name: "fixture", Type: "mysql", Host: "192.0.2.32", Database: "fixture", Username: "writer"}
}
func TestConfigDefaultsAndSupportedTypes(t *testing.T) {
	for _, typ := range []string{"mysql", "postgresql"} {
		d := configFixture()
		d.Type = typ
		if err := ValidateConfig(d); err != nil {
			t.Fatal(err)
		}
		if d.Port == 0 || d.TLSMode != "disable" || d.ConnectType != "standard" {
			t.Fatal("defaults missing")
		}
	}
	d := configFixture()
	d.Type = "mongo"
	if ValidateConfig(d) == nil {
		t.Fatal("unsupported external source accepted")
	}
}
func TestConfigRejectsInjectedIdentifiersAndURLs(t *testing.T) {
	for _, s := range []string{"", "bad; DROP TABLE x", "db.rows", "x`", "9table", strings.Repeat("a", 64)} {
		if ValidateIdentifier(s) == nil {
			t.Fatalf("accepted identifier %q", s)
		}
	}
	for _, s := range []string{"db?allowAllFiles=true", "db/other", "db\x00"} {
		d := configFixture()
		d.Database = s
		if ValidateConfig(d) == nil {
			t.Fatal("DSN injection accepted")
		}
	}
}
func TestCredentialEncryptionAndSerialization(t *testing.T) {
	path := filepath.Join(t.TempDir(), "key")
	t.Setenv("CRAWLABLITE_RESULT_SECRET_KEY_FILE", path)
	const secret = "fixture-secret@x"
	a, e := EncryptPassword(secret)
	if e != nil {
		t.Fatal(e)
	}
	b, e := EncryptPassword(secret)
	if e != nil || a == b || strings.Contains(a, secret) {
		t.Fatal("nonce/ciphertext invalid")
	}
	p, e := DecryptPassword(a)
	if e != nil || p != secret {
		t.Fatal("roundtrip failed")
	}
	ds := configFixture()
	ds.Password = secret
	ds.EncryptedPassword = a
	raw, _ := json.Marshal(ds)
	if strings.Contains(string(raw), secret) || strings.Contains(string(raw), "encrypted_password") || strings.Contains(string(raw), "password") {
		t.Fatal("API leaked credentials")
	}
	if e = os.WriteFile(path, make([]byte, 32), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = DecryptPassword(a); e == nil {
		t.Fatal("wrong key accepted")
	}
	if e = os.Remove(path); e != nil {
		t.Fatal(e)
	}
	if _, e = DecryptPassword(a); e == nil {
		t.Fatal("missing key silently regenerated")
	}
	if e = PublicError(errors.New("fixture password=" + secret)); strings.Contains(e.Error(), secret) {
		t.Fatal("error leaks secret")
	}
}
func TestTaskSnapshotSurvivesSpiderSinkChanges(t *testing.T) {
	id := primitive.NewObjectID()
	s := &models.SpiderV2{ColName: "new", DataSourceId: primitive.NewObjectID()}
	task := &models.TaskV2{ResultSink: &models.ResultSinkSnapshot{ColName: "old", DataSourceId: id}}
	got := TaskSnapshot(task, s)
	if got.ColName != "old" || got.DataSourceId != id {
		t.Fatal("historical destination changed")
	}
	if TaskSnapshot(&models.TaskV2{}, s).ColName != "new" {
		t.Fatal("legacy fallback missing")
	}
}
