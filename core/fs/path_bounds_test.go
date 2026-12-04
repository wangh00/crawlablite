package fs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCrawlerFileBounds(t *testing.T) {
	root := t.TempDir()
	own, foreign := filepath.Join(root, "own"), filepath.Join(root, "foreign")
	os.MkdirAll(own, 0755)
	os.MkdirAll(foreign, 0755)
	os.WriteFile(filepath.Join(foreign, "secret"), []byte("fixture"), 0644)
	svc := NewFsServiceV2(own)
	for _, p := range []string{"../foreign/secret", "..\\foreign\\secret", "/outside", "C:\\outside"} {
		if e := svc.Save(p, []byte("bad")); e == nil {
			t.Fatal("escaping write accepted", p)
		}
		if _, e := svc.GetFile(p); e == nil {
			t.Fatal("escaping read accepted", p)
		}
		if e := svc.Delete(p); e == nil {
			t.Fatal("escaping delete accepted", p)
		}
	}
	if e := svc.Save("nested/main.py", []byte("ok")); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(foreign, filepath.Join(own, "link")); e != nil {
		t.Log("symlink test unavailable on this OS")
		return
	}
	if e := svc.Save("link/secret", []byte("bad")); e == nil {
		t.Fatal("escaping symlink write accepted")
	}
	if _, e := svc.Export(); e == nil {
		t.Fatal("export followed a symlink")
	}
	b, _ := os.ReadFile(filepath.Join(foreign, "secret"))
	if string(b) != "fixture" {
		t.Fatal("foreign file changed")
	}
}
