package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSourceSyncKeepsNodeDependenciesNodeLocal(t *testing.T) {
	root := t.TempDir()
	for _, p := range []string{"main.js", "package.json", "node_modules/pkg/index.js", "nested/node_modules/native.node", ".crawlablite-npm-stage-fixture/package.json", "nested/script.js"} {
		path := filepath.Join(root, filepath.FromSlash(p))
		os.MkdirAll(filepath.Dir(path), 0700)
		os.WriteFile(path, []byte("fixture"), 0600)
	}
	files, e := ScanSourceDirectory(root)
	if e != nil {
		t.Fatal(e)
	}
	for _, p := range []string{"main.js", "package.json", "nested/script.js"} {
		if _, ok := files[filepath.FromSlash(p)]; !ok {
			t.Fatal("source omitted", p)
		}
	}
	for _, p := range []string{"node_modules", "node_modules/pkg/index.js", "nested/node_modules", ".crawlablite-npm-stage-fixture"} {
		if _, ok := files[filepath.FromSlash(p)]; ok {
			t.Fatal("node-local dependency synchronized/deleted", p)
		}
	}
	all, e := ScanDirectory(root)
	if e != nil || len(all) <= len(files) {
		t.Fatal("generic scanner changed", e)
	}
}
