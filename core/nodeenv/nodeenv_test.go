package nodeenv

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	models "crawlablite.local/core/models/models/v2"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func put(t *testing.T, root, path, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(path))
	if e := os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(p, []byte(content), 0600); e != nil {
		t.Fatal(e)
	}
}

func TestNodeManifestSnapshotsAndLimits(t *testing.T) {
	root := t.TempDir()
	put(t, root, "main.js", "throw Error('must not run')")
	put(t, root, "package.json", `{"dependencies":{"axios":"^1.0.0"},"scripts":{"postinstall":"must-not-run"}}`)
	put(t, root, "nested/package.json", `{"devDependencies":{"typescript":"~5.0.0"}}`)
	put(t, root, "node_modules/ignored/package.json", `{}`)
	put(t, root, ".crawlablite-npm-stage-ignored/package.json", `{}`)
	paths, e := Discover(root)
	if e != nil || len(paths) != 2 {
		t.Fatal(paths, e)
	}
	r, e := Scan(root, "package.json")
	if e != nil || !r.Installable || r.Command != "install" || r.Entries != 1 || len(r.Files) != 1 || len(r.Digest) != 64 {
		t.Fatal(r, e)
	}
	put(t, root, "package-lock.json", `{"lockfileVersion":3,"packages":{"node_modules/axios":{"version":"1.0.0","resolved":"https://registry.npmjs.org/axios/-/axios-1.0.0.tgz"}}}`)
	locked, e := Scan(root, "package.json")
	if e != nil || !locked.Installable || locked.Command != "ci" || locked.LockFile != "package-lock.json" || len(locked.Files) != 2 || locked.Digest == r.Digest {
		t.Fatal(locked, e)
	}
	put(t, root, "package-lock.json", `{"lockfileVersion":3,"packages":{}}`+"\n")
	changed, _ := Scan(root, "package.json")
	if changed.Digest == locked.Digest {
		t.Fatal("lock bytes were not frozen")
	}
	for _, p := range []string{"../package.json", "/package.json", "nested/../../package.json", "a:package.json", "a\\package.json", "a\npackage.json"} {
		if _, e := Scan(root, p); e == nil {
			t.Fatal("unsafe path", p)
		}
	}
	put(t, root, "package-lock.json", strings.Repeat("x", 1024*1024+1))
	if _, e := Scan(root, "package.json"); e == nil {
		t.Fatal("oversize lock accepted")
	}
}

func TestNodeUnsupportedDeclarationsAndRegistry(t *testing.T) {
	for _, p := range []string{DefaultRegistry, "https://registry.example.invalid/npm/", "http://127.0.0.1:1234/"} {
		if !ValidRegistry(p) {
			t.Fatal(p)
		}
	}
	for _, p := range []string{"file:///root", "https://a:b@example.invalid/", "https://example.invalid/?token=secret", "https://example.invalid/#x", "https://example.invalid/\n"} {
		if ValidRegistry(p) {
			t.Fatal(p)
		}
	}
	root := t.TempDir()
	for _, pkg := range []string{`{"workspaces":["packages/*"]}`, `{"packageManager":"pnpm@9.0.0"}`, `{"dependencies":{"x":"file:../private"}}`, `{"dependencies":{"x":"https://example.invalid/x.tgz"}}`, `{"dependencies":{"x":"git+ssh://example.invalid/repo"}}`, `{"dependencies":{"x":"npm:other@1"}}`, `{"overrides":{"x":"1.0.0"}}`, `{"dependencies":{"x":{}}}`} {
		put(t, root, "package.json", pkg)
		r, e := Scan(root, "package.json")
		if e != nil || r.Installable || len(r.Issues) == 0 {
			t.Fatal(pkg, r, e)
		}
	}
	put(t, root, "package.json", `{}`)
	for _, lock := range []string{`{"lockfileVersion":3,"packages":{"x":{"link":true}}}`, `{"lockfileVersion":1,"dependencies":{"x":{"version":"file:../private"}}}`, `{"lockfileVersion":3,"packages":{"x":{"resolved":"file:///private"}}}`, `{"lockfileVersion":3,"packages":{"x":{"resolved":"https://a:b@example.invalid/x"}}}`} {
		put(t, root, "package-lock.json", lock)
		r, e := Scan(root, "package.json")
		if e != nil || r.Installable {
			t.Fatal(lock, r, e)
		}
	}
}

func TestNodePathsRejectLinksAndLockConflicts(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	put(t, outside, "package.json", `{}`)
	if e := os.Symlink(outside, filepath.Join(root, "linked")); e == nil {
		if _, e = Scan(root, "linked/package.json"); e == nil {
			t.Fatal("followed link")
		}
	}
	viper.Set("metadata", t.TempDir())
	defer viper.Set("metadata", nil)
	id := primitive.NewObjectID()
	a, e := Lock(id, false)
	if e != nil {
		t.Fatal(e)
	}
	b, e := Lock(id, false)
	if e != nil {
		t.Fatal(e)
	}
	if unlock, e := Lock(id, true); e == nil {
		unlock()
		t.Fatal("install overlaps task")
	}
	a()
	b()
	x, e := Lock(id, true)
	if e != nil {
		t.Fatal(e)
	}
	if unlock, e := Lock(id, false); e == nil {
		unlock()
		t.Fatal("task overlaps install")
	}
	x()
}

func TestNodeOutputAndEnvironmentAreBounded(t *testing.T) {
	b := &limitedOutput{limit: 5}
	if _, e := b.Write([]byte("123456789")); e == nil || b.String() != "12345" {
		t.Fatal("unbounded probe output")
	}
	t.Setenv("CRAWLABLITE_GRPC_AUTHKEY", "must-not-inherit")
	t.Setenv("NODE_OPTIONS", "must-not-inherit")
	t.Setenv("npm_config_registry", "must-not-inherit")
	joined := strings.Join(cleanEnv("/usr/local/bin/node", "/tmp/fixture"), "\n")
	if strings.Contains(joined, "must-not-inherit") || strings.Contains(joined, "NODE_OPTIONS") {
		t.Fatal("process credentials inherited")
	}
}

func TestNodeRealNpmInstallAndCi(t *testing.T) {
	if runtime.GOOS != "linux" || os.Getenv("CRAWLABLITE_TEST_NPM_RUNTIME") != "1" {
		t.Skip("isolated Linux/npm fixture disabled")
	}
	r := DetectRuntime()
	if r.Status != "ready" || r.NpmVersion == "" {
		t.Fatal("real image lacks Node/npm", r)
	}
	workspace := t.TempDir()
	viper.Set("workspace", workspace)
	viper.Set("metadata", t.TempDir())
	viper.Set("node.master", "Y")
	defer func() { viper.Set("workspace", nil); viper.Set("metadata", nil); viper.Set("node.master", nil) }()
	id := primitive.NewObjectID()
	root := filepath.Join(workspace, id.Hex())
	marker := filepath.Join(t.TempDir(), "MUST_NOT_RUN")
	const name = "crawlablite-node-fixture-v27"
	payload := map[string]string{"package/package.json": fmt.Sprintf(`{"name":%q,"version":"1.0.0","main":"index.js","scripts":{"postinstall":%q}}`, name, "node -e \"require('fs').writeFileSync('"+marker+"','bad')\""), "package/index.js": "module.exports = 'NODE_FIXTURE_OK';\n"}
	var tarball bytes.Buffer
	gz := gzip.NewWriter(&tarball)
	tw := tar.NewWriter(gz)
	for p, s := range payload {
		if e := tw.WriteHeader(&tar.Header{Name: p, Mode: 0644, Size: int64(len(s))}); e != nil {
			t.Fatal(e)
		}
		tw.Write([]byte(s))
	}
	tw.Close()
	gz.Close()
	hash := sha512.Sum512(tarball.Bytes())
	integrity := "sha512-" + base64.StdEncoding.EncodeToString(hash[:])
	var registry *httptest.Server
	registry = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if strings.HasSuffix(q.URL.Path, ".tgz") {
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Write(tarball.Bytes())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"name": name, "dist-tags": map[string]string{"latest": "1.0.0"}, "versions": map[string]any{"1.0.0": map[string]any{"name": name, "version": "1.0.0", "dist": map[string]string{"tarball": registry.URL + "/" + name + "/-/fixture.tgz", "integrity": integrity}}}})
	}))
	defer registry.Close()
	put(t, root, "package.json", fmt.Sprintf(`{"name":"fixture-project","version":"1.0.0","dependencies":{%q:"1.0.0"},"scripts":{"postinstall":%q}}`, name, "node -e \"require('fs').writeFileSync('"+marker+"','bad')\""))
	put(t, root, ".npmrc", "global=true\nregistry=http://127.0.0.1:1/\nnode-options=--require /invalid-fixture\n")
	put(t, root, "main.js", "throw Error('crawler must not run during installation')")
	t.Setenv("NODE_OPTIONS", "--require /invalid-fixture")
	t.Setenv("CRAWLABLITE_GRPC_AUTHKEY", "fixture-secret-not-for-npm")
	install := func(source string) AgentResult {
		t.Helper()
		report, e := Scan(root, "package.json")
		if e != nil || !report.Installable {
			t.Fatal(report, e)
		}
		job := models.NodeDependencyJobV2{SpiderId: id, RequirementPath: report.Path, Digest: report.Digest, Registry: source, Command: report.Command}
		job.Id = primitive.NewObjectID()
		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
		defer cancel()
		return Execute(ctx, AgentJob{Job: job, Files: report.Files, Lease: "fixture"}, r, nil)
	}
	result := install(registry.URL)
	if result.Status != "succeeded" || len(result.Packages) != 1 || result.Packages[0].Name != name {
		t.Fatal(result.Status, result.Error, result.Logs)
	}
	if _, e := os.Stat(marker); !os.IsNotExist(e) {
		t.Fatal("install script executed")
	}
	probe := exec.Command(r.Executable, "-e", "console.log(require('./node_modules/"+name+"'))")
	probe.Dir = root
	probe.Env = cleanEnv(r.Executable, "")
	out, e := probe.Output()
	if e != nil || strings.TrimSpace(string(out)) != "NODE_FIXTURE_OK" {
		t.Fatal(string(out), e)
	}
	before, _ := os.ReadFile(filepath.Join(root, "node_modules", name, "index.js"))
	failed := install("http://127.0.0.1:1/")
	if failed.Status != "failed" {
		t.Fatal("network failure accepted")
	}
	after, _ := os.ReadFile(filepath.Join(root, "node_modules", name, "index.js"))
	if !bytes.Equal(before, after) {
		t.Fatal("failed install replaced old modules")
	}
	lock := map[string]any{"name": "fixture-project", "version": "1.0.0", "lockfileVersion": 3, "packages": map[string]any{"": map[string]any{"name": "fixture-project", "version": "1.0.0", "dependencies": map[string]string{name: "1.0.0"}}, "node_modules/" + name: map[string]any{"version": "1.0.0", "resolved": registry.URL + "/" + name + "/-/fixture.tgz", "integrity": integrity}}}
	data, _ := json.Marshal(lock)
	put(t, root, "package-lock.json", string(data))
	result = install(registry.URL)
	if result.Status != "succeeded" || !strings.Contains(result.Logs, "npm ci") {
		t.Fatal(result.Status, result.Error, result.Logs)
	}
	if _, e = os.Stat(marker); !os.IsNotExist(e) {
		t.Fatal("ci executed lifecycle script")
	}
	entries, _ := os.ReadDir(root)
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".crawlablite-npm-") {
			t.Fatal("staging/cache/backup leak", entry.Name())
		}
	}
}
