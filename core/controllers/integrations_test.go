package controllers

import (
	"archive/zip"
	"bytes"
	"io"
	"net/http/httptest"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func skillFixture(t *testing.T, name string) (string, skillBundleSpec) {
	t.Helper()
	skill, ok := skillBundle(name)
	if !ok {
		t.Fatal("unknown fixture skill")
	}
	root := t.TempDir()
	for _, file := range append(append([]string{}, skill.files...), "secrets.env", "unexpected.py") {
		p := filepath.Join(root, filepath.FromSlash(file))
		if e := os.MkdirAll(filepath.Dir(p), 0700); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(p, []byte("fixture: "+file), 0600); e != nil {
			t.Fatal(e)
		}
	}
	return root, skill
}

func readSkillZIP(t *testing.T, blob []byte) map[string][]byte {
	t.Helper()
	z, e := zip.NewReader(bytes.NewReader(blob), int64(len(blob)))
	if e != nil {
		t.Fatal(e)
	}
	out := map[string][]byte{}
	for _, entry := range z.File {
		if _, duplicate := out[entry.Name]; duplicate {
			t.Fatal("duplicate ZIP entry")
		}
		f, e := entry.Open()
		if e != nil {
			t.Fatal(e)
		}
		data, e := io.ReadAll(f)
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		out[entry.Name] = data
	}
	return out
}

func TestSkillDownloadPackages(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, name := range []string{"crawlablite-control", "crawlablite-adapt"} {
		root, skill := skillFixture(t, name)
		t.Setenv(skill.env, root)
	}
	r := gin.New()
	r.GET("/integrations/skill", GetSkillDownload)
	for _, name := range []string{"", "crawlablite-control", "crawlablite-adapt"} {
		t.Run("download-"+name, func(t *testing.T) {
			query, expected := "", name
			if name == "" {
				expected = "crawlablite-control"
			} else {
				query = "?name=" + url.QueryEscape(name)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest("GET", "/integrations/skill"+query, nil))
			if w.Code != 200 || w.Header().Get("Content-Type") != "application/zip" ||
				w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("X-Content-Type-Options") != "nosniff" ||
				w.Header().Get("Content-Disposition") != `attachment; filename="`+expected+`.zip"` {
				t.Fatalf("invalid download response: %d %v", w.Code, w.Header())
			}
			skill, _ := skillBundle(expected)
			files := readSkillZIP(t, w.Body.Bytes())
			if len(files) != len(skill.files) {
				t.Fatal("unexpected archive resources")
			}
			for _, file := range skill.files {
				if string(files[expected+"/"+file]) != "fixture: "+file {
					t.Fatal("resource content mismatch", file)
				}
			}
		})
	}
	for _, query := range []string{"name=", "name=../../secrets", "name=%2Fetc%2Fpasswd", "name=crawlablite-adapt%00", "name=Crawlablite-Control", "name=other", "name=crawlablite-adapt&name=crawlablite-control"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", "/integrations/skill?"+query, nil))
		if w.Code != 400 || strings.Contains(w.Header().Get("Content-Type"), "zip") || w.Header().Get("Content-Disposition") != "" {
			t.Fatal("invalid skill selector accepted", query, w.Code)
		}
	}
	// A partial package must fail before any ZIP bytes or attachment header.
	root := os.Getenv("CRAWLABLITE_ADAPT_SKILL_PATH")
	if e := os.Remove(filepath.Join(root, "references", "progress-adaptation.md")); e != nil {
		t.Fatal(e)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/integrations/skill?name=crawlablite-adapt", nil))
	if w.Code != 500 || w.Header().Get("Content-Disposition") != "" || strings.Contains(w.Body.String(), root) {
		t.Fatal("incomplete package or internal path exposed")
	}
}

func TestSkillBundleRejectsInvalidResources(t *testing.T) {
	for _, kind := range []string{"missing", "empty", "oversized", "directory", "symlink-file", "symlink-parent", "symlink-root"} {
		t.Run(kind, func(t *testing.T) {
			root, skill := skillFixture(t, "crawlablite-control")
			file := filepath.Join(root, "scripts", "client.py")
			if e := os.Remove(file); e != nil {
				t.Fatal(e)
			}
			switch kind {
			case "empty":
				if e := os.WriteFile(file, nil, 0600); e != nil {
					t.Fatal(e)
				}
			case "oversized":
				if e := os.WriteFile(file, bytes.Repeat([]byte("x"), 256*1024+1), 0600); e != nil {
					t.Fatal(e)
				}
			case "directory":
				if e := os.Mkdir(file, 0700); e != nil {
					t.Fatal(e)
				}
			case "symlink-file", "symlink-parent", "symlink-root":
				other, _ := skillFixture(t, "crawlablite-control")
				target, link := filepath.Join(other, "SKILL.md"), file
				if kind == "symlink-parent" {
					if e := os.Remove(filepath.Dir(file)); e != nil {
						t.Fatal(e)
					}
					target, link = filepath.Join(other, "scripts"), filepath.Dir(file)
				} else if kind == "symlink-root" {
					target, link = other, filepath.Join(t.TempDir(), "linked-root")
					root = link
				}
				if e := os.Symlink(target, link); e != nil {
					t.Skip("symlinks unavailable on this host: ", e)
				}
			}
			if _, e := buildSkillBundle(root, skill); e == nil {
				t.Fatal("unsafe resource accepted", kind)
			}
		})
	}
}

func TestSkillBundlesMatchRepositoryReferences(t *testing.T) {
	linkPattern := regexp.MustCompile(`\]\(([^)#]+)(?:#[^)]*)?\)`)
	for _, name := range []string{"crawlablite-adapt", "crawlablite-control"} {
		skill, _ := skillBundle(name)
		root := filepath.Join("..", "..", "skills", name)
		blob, e := buildSkillBundle(root, skill)
		if e != nil {
			t.Fatal(e)
		}
		files := readSkillZIP(t, blob)
		for _, file := range skill.files {
			entry := name + "/" + file
			original, e := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
			if e != nil || !bytes.Equal(files[entry], original) {
				t.Fatal("repository package mismatch", entry, e)
			}
			if !strings.HasSuffix(file, ".md") {
				continue
			}
			for _, match := range linkPattern.FindAllSubmatch(original, -1) {
				target := string(match[1])
				if strings.Contains(target, ":") {
					continue
				}
				linked := path.Clean(path.Join(path.Dir(entry), target))
				if _, exists := files[linked]; !exists {
					t.Fatal("missing referenced document", linked)
				}
			}
		}
		if len(files) != len(skill.files) {
			t.Fatal("unlisted files packaged")
		}
	}
}
