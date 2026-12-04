package storagecheck

import (
	"context"
	"encoding/json"
	"crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestValidateRoot(t *testing.T) {
	workspace := t.TempDir()
	root := filepath.Join(workspace, "spider")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateRoot(workspace, root); err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateRoot(workspace, t.TempDir()); err == nil {
		t.Fatal("outside root accepted")
	}
	file := filepath.Join(root, "main.py")
	_ = os.WriteFile(file, []byte("pass"), 0600)
	if _, err := ValidateRoot(workspace, file); err == nil {
		t.Fatal("file root accepted")
	}
}

func TestValidateRootSymlink(t *testing.T) {
	workspace, outside := t.TempDir(), t.TempDir()
	link := filepath.Join(workspace, "link")
	if err := os.Symlink(outside, link); err != nil {
		t.Skip("symlink unavailable")
	}
	if _, err := ValidateRoot(workspace, link); err == nil {
		t.Fatal("outside symlink accepted")
	}
}

func TestBoundedOutput(t *testing.T) {
	b := &boundedBuffer{limit: 4}
	if _, err := b.Write([]byte("1234")); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Write([]byte("5")); err != ErrOutputLimit {
		t.Fatal("output limit not enforced")
	}
}

func TestAnnotationAndSpiderCollection(t *testing.T) {
	for _, v := range []string{"auto", "self_managed", "not_self_managed"} {
		if !ValidAnnotation(v) {
			t.Fatalf("rejected %s", v)
		}
	}
	if ValidAnnotation("mysql") {
		t.Fatal("actual storage mode accepted as advisory annotation")
	}
	if service.GetCollectionNameByInstance(models.SpiderV2{}) != "spiders" {
		t.Fatal("spider collection tag moved")
	}
}

func TestStaticInspectionSubprocess(t *testing.T) {
	python, err := exec.LookPath("python")
	if err != nil {
		python, err = exec.LookPath("python3")
	}
	if err != nil {
		t.Skip("Python unavailable")
	}
	workspace := t.TempDir()
	root := filepath.Join(workspace, "spider")
	_ = os.Mkdir(root, 0700)
	_ = os.WriteFile(filepath.Join(root, "main.py"), []byte("import pymysql\nconn=pymysql.connect()\nconn.cursor().execute('INSERT INTO rows VALUES(1)')\nraise RuntimeError('NEVER EXECUTE')"), 0600)
	// A crawler file named after a stdlib module must not execute in the inspector.
	_ = os.WriteFile(filepath.Join(root, "json.py"), []byte("raise RuntimeError('DO NOT IMPORT CRAWLER JSON')"), 0600)
	inspector, err := filepath.Abs("../../tools/inspect_storage.py")
	if err != nil {
		t.Fatal(err)
	}
	report, err := Scan(context.Background(), workspace, root, inspector, python)
	if err != nil {
		t.Fatal(err)
	}
	if report.Status != "write_detected" || report.ScannedAt.IsZero() {
		t.Fatalf("invalid report: %+v", report)
	}
	data, err := json.Marshal(report)
	if err != nil || len(data) > MaxOutputBytes {
		t.Fatal("invalid serialized report")
	}
}

func TestScanCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	root := t.TempDir()
	if _, err := Scan(ctx, root, root, "../../tools/inspect_storage.py", "python"); err == nil {
		t.Fatal("cancelled scan succeeded")
	}
}
