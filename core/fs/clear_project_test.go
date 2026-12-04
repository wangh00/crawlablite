package fs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const clearFixtureID = "000000000000000000000001"

func TestClearProjectFilesScope(t *testing.T) {
	workspace := t.TempDir()
	root := filepath.Join(workspace, clearFixtureID)
	for _, name := range []string{"main.py", ".env", "pending_luwen.json", ".git/config", "node_modules/pkg/index.js", "nested/keep.txt"} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("fixture"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	outside := filepath.Join(workspace, "another-project.txt")
	if err := os.WriteFile(outside, []byte("preserve"), 0644); err != nil {
		t.Fatal(err)
	}
	before, _ := os.Stat(root)
	if err := ClearProjectFiles(workspace, clearFixtureID); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(root)
	if err != nil || !after.IsDir() || !os.SameFile(before, after) {
		t.Fatal("root was replaced", err)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Fatal("hidden/project files remain", err)
	}
	if data, _ := os.ReadFile(outside); string(data) != "preserve" {
		t.Fatal("sibling changed")
	}
	if err := ClearProjectFiles(workspace, clearFixtureID); err != nil {
		t.Fatal("empty clear is not idempotent", err)
	}
}

func TestClearProjectFilesMissingAndInvalidRoot(t *testing.T) {
	workspace := t.TempDir()
	if err := CheckProjectClear(workspace, clearFixtureID); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(workspace, clearFixtureID)
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatal("policy created a directory")
	}
	if err := ClearProjectFiles(workspace, clearFixtureID); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"", ".", "..", "../outside", strings.Repeat("0", 24), "/root", clearFixtureID + "/.."} {
		if err := ClearProjectFiles(workspace, id); err == nil {
			t.Fatal("unsafe id accepted", id)
		}
	}
	for _, base := range []string{"", filepath.VolumeName(workspace) + string(os.PathSeparator), filepath.Join(workspace, "missing")} {
		if err := ClearProjectFiles(base, clearFixtureID); err == nil {
			t.Fatal("unsafe workspace", base)
		}
	}
}

func TestClearProjectFilesDoesNotFollowSymlinks(t *testing.T) {
	workspace, external := t.TempDir(), t.TempDir()
	root := filepath.Join(workspace, clearFixtureID)
	os.Mkdir(root, 0755)
	secret := filepath.Join(external, "nas-fixture.txt")
	os.WriteFile(secret, []byte("do not touch"), 0644)
	if err := os.Symlink(external, filepath.Join(root, "nas-link")); err != nil {
		t.Skip("symlinks unavailable", err)
	}
	if err := ClearProjectFiles(workspace, clearFixtureID); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(secret); string(data) != "do not touch" {
		t.Fatal("external target changed")
	}
	if err := os.Remove(root); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(external, root); err != nil {
		t.Fatal(err)
	}
	if err := ClearProjectFiles(workspace, clearFixtureID); err == nil {
		t.Fatal("symlink root accepted")
	}
	if data, _ := os.ReadFile(secret); string(data) != "do not touch" {
		t.Fatal("symlink root target changed")
	}
}
