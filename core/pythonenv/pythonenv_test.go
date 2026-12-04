package pythonenv

import (
	"archive/zip"
	"bytes"
	"context"
	"crawlablite.local/core/entity"
	models "crawlablite.local/core/models/models/v2"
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

func TestPackageAndIndexValidation(t *testing.T) {
	for _, s := range []string{"requests", "requests[socks]>=2.31,<3", "lxml==5.4.0", "typing_extensions; python_version < '3.14'"} {
		if !ValidRequirement(s) {
			t.Fatalf("valid requirement rejected: %s", s)
		}
	}
	for _, s := range []string{"-r requirements.txt", "--index-url https://evil.invalid", "foo @ https://evil.invalid/x.whl", "../private", "requests\n--upgrade", "foo; $(id)", "foo&bar"} {
		if ValidRequirement(s) {
			t.Fatalf("unsafe requirement accepted: %s", s)
		}
	}
	if a, e := ParsePackages("requests\n\nlxml>=5"); e != nil || len(a) != 2 {
		t.Fatal(a, e)
	}
	if _, e := ParsePackages(""); e == nil {
		t.Fatal("empty accepted")
	}
	for _, u := range []string{DefaultIndex, "http://127.0.0.1:1234/simple"} {
		if !ValidIndex(u) {
			t.Fatal(u)
		}
	}
	for _, u := range []string{"file:///private", "https://user:password@example.invalid/simple", "https://example.invalid/simple?token=private", "https://example.invalid/#fragment", "https://a/\n"} {
		if ValidIndex(u) {
			t.Fatal("unsafe index", u)
		}
	}
}

func TestSDKVersionConstraints(t *testing.T) {
	for _, version := range []string{"0.2.0", "0.3.0", SDKVersion} {
		constraints, err := sdkConstraintsForVersion(version)
		if err != nil || !strings.Contains(constraints, "crawlablite-sdk=="+version+"\n") || !strings.Contains(constraints, "grpcio==1.84.0\nprotobuf==7.36.2\n") {
			t.Fatalf("unsupported pin for %s: %q, %v", version, constraints, err)
		}
	}
	for _, version := range []string{"", "0.1.0", "0.2.1", "0.3.1", "0.4.1", "0.3.0\n--upgrade"} {
		if _, err := sdkConstraintsForVersion(version); err == nil {
			t.Fatalf("unverified SDK accepted: %q", version)
		}
	}
}

// Only disposable environments are touched. The release base carries both SDK
// wheels, so this exercises old and new installations without PyPI traffic.
func TestSDKVenvCreateAndLegacyCompatibility(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux offline SDK fixture")
	}
	legacy, _ := filepath.Glob("/opt/crawlablite/wheels/crawlablite_sdk-0.2.0-*.whl")
	if len(legacy) != 1 {
		t.Skip("legacy SDK wheel fixture unavailable")
	}
	base, err := exec.LookPath("python3")
	if err != nil {
		t.Fatal(err)
	}
	previous := viper.Get("python.environments.path")
	viper.Set("python.environments.path", t.TempDir())
	defer viper.Set("python.environments.path", previous)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	id, node := primitive.NewObjectID(), primitive.NewObjectID()
	packet := AgentJob{Environment: models.PythonEnvironmentV2{BasePython: base, NodeId: node, WithSDK: true}, Lease: "sdk-compatibility-fixture"}
	packet.Environment.Id = id
	packet.Job = models.PythonEnvironmentJobV2{EnvironmentId: id, NodeId: node, Kind: "create"}
	packet.Job.Id = primitive.NewObjectID()
	r := Execute(ctx, packet)
	if r.Status != "succeeded" {
		t.Fatalf("new SDK environment: %s\n%s", r.Error, r.Logs)
	}
	assertSDK := func(result AgentResult, version string) {
		t.Helper()
		if result.Status != "succeeded" {
			t.Fatalf("SDK %s: %s\n%s", version, result.Error, result.Logs)
		}
		for _, p := range result.Packages {
			if p.Name == "crawlablite-sdk" && p.Version == version {
				return
			}
		}
		t.Fatalf("SDK %s missing from inventory", version)
	}
	assertSDK(r, SDKVersion)
	index := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("unexpected package index request")
		w.WriteHeader(http.StatusNotFound)
	}))
	defer index.Close()
	packet.Environment.IndexURL = index.URL + "/simple"
	for _, version := range []string{SDKVersion, "0.3.0", "0.2.0"} {
		if version != SDKVersion {
			wheels, _ := filepath.Glob("/opt/crawlablite/wheels/crawlablite_sdk-" + version + "-*.whl")
			if len(wheels) != 1 {
				t.Fatal("legacy SDK wheel unavailable", version)
			}
			out, err := exec.CommandContext(ctx, Python(id), "-I", "-m", "pip", "--isolated", "install", "--no-index", "--no-deps", "--no-cache-dir", "--disable-pip-version-check", wheels[0]).CombinedOutput()
			if err != nil {
				t.Fatalf("legacy fixture preparation: %v\n%s", err, out)
			}
		}
		packet.Job.Id = primitive.NewObjectID()
		packet.Job.Kind = "inspect"
		assertSDK(Execute(ctx, packet), version)
		// Deliberately stale server metadata must not change the real SDK pin.
		packet.Environment.Packages = []entity.PythonPackage{{Name: "crawlablite-sdk", Version: SDKVersion}}
		packet.Job.Id = primitive.NewObjectID()
		packet.Job.Kind = "install"
		packet.Job.Packages = []string{"crawlablite-sdk==" + version}
		assertSDK(Execute(ctx, packet), version)
		if err := CheckReady(id); err != nil {
			t.Fatal(err)
		}
	}
}
func TestRequirementSnapshotAndBoundaries(t *testing.T) {
	root := t.TempDir()
	write := func(p, s string) {
		t.Helper()
		p = filepath.Join(root, p)
		if e := os.MkdirAll(filepath.Dir(p), 0700); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(p, []byte(s), 0600); e != nil {
			t.Fatal(e)
		}
	}
	write("main.py", "raise RuntimeError('must never run')\n")
	write("requirements.txt", "# ignored\nrequests>=2.31\n-r requirements/base.txt\n-c constraints.txt\n")
	write("requirements/base.txt", "typing_extensions; python_version < '3.14'\n")
	write("constraints.txt", "requests<3\n")
	write(".venv/requirements.txt", "ignored\n")
	r, e := ScanRequirements(root, "requirements.txt")
	if e != nil || !r.Installable || r.Entries != 3 || len(r.Files) != 3 || len(r.Digest) != 64 {
		t.Fatalf("%+v %v", r, e)
	}
	old := r.Digest
	write("requirements/base.txt", "typing_extensions==4.16.0\n")
	r, e = ScanRequirements(root, "requirements.txt")
	if e != nil || r.Digest == old {
		t.Fatal("included-file change did not invalidate snapshot", e)
	}
	write("requirements.txt", "--extra-index-url https://private.invalid\nfoo @ https://private.invalid/x.whl\n-e .\nrequests\n")
	r, e = ScanRequirements(root, "requirements.txt")
	if e != nil || r.Installable || len(r.Issues) != 3 || r.Entries != 1 {
		t.Fatal(r, e)
	}
	data, _ := json.Marshal(r)
	if bytes.Contains(data, []byte("private.invalid")) {
		t.Fatal("raw source leaked in report")
	}
	write("requirements.txt", "-r ../outside.txt\n")
	if _, e = ScanRequirements(root, "requirements.txt"); e == nil {
		t.Fatal("outside include accepted")
	}
	write("requirements.txt", "-r requirements.txt\n")
	if _, e = ScanRequirements(root, "requirements.txt"); e == nil {
		t.Fatal("cycle accepted")
	}
	write("requirements.txt", strings.Repeat("x", 262145))
	if _, e = ScanRequirements(root, "requirements.txt"); e == nil {
		t.Fatal("oversize accepted")
	}
	write("requirements.txt", "requests\n")
	paths, e := Discover(root)
	if e != nil || len(paths) != 1 || paths[0] != "requirements.txt" {
		t.Fatal(paths, e)
	}
	outside := filepath.Join(t.TempDir(), "requirements.txt")
	_ = os.WriteFile(outside, []byte("private"), 0600)
	if e = os.Symlink(outside, filepath.Join(root, "linked.txt")); e == nil {
		if _, e = ScanRequirements(root, "linked.txt"); e == nil {
			t.Fatal("symlink accepted")
		}
	}
}
func TestPythonCommandAndEnvironment(t *testing.T) {
	previous := viper.Get("python.environments.path")
	viper.Set("python.environments.path", t.TempDir())
	defer viper.Set("python.environments.path", previous)
	id := primitive.NewObjectID()
	snapshot := &models.PythonEnvironmentSnapshot{Id: id}
	args, e := CommandArgs(`python -u main.py --title "中文 空格"`, snapshot)
	if e != nil || args[0] != Python(id) || len(args) != 5 || args[4] != "中文 空格" {
		t.Fatal(args, e)
	}
	for _, cmd := range []string{"bash run.sh", "poetry run python main.py", "node main.js", ""} {
		if _, e = CommandArgs(cmd, snapshot); e == nil {
			t.Fatal("wrapper accepted", cmd)
		}
	}
	values := TaskEnvironment([]string{"PATH=/one", "PATH=/two", "VIRTUAL_ENV=/wrong", "PYTHONHOME=/wrong", "PYTHONPATH=/wrong", "CRAWLABLITE_TASK_ID=fixture"}, id)
	joined := strings.Join(values, "\n")
	if strings.Contains(joined, "/wrong") || strings.Count(joined, "PATH=") != 1 || !strings.Contains(joined, "CRAWLABLITE_TASK_ID=fixture") || !strings.Contains(joined, "VIRTUAL_ENV="+Dir(id)) {
		t.Fatal(values)
	}
	a, e := Lock(id, false)
	if e != nil {
		t.Fatal(e)
	}
	b, e := Lock(id, false)
	if e != nil {
		a()
		t.Fatal(e)
	}
	if x, e := Lock(id, true); e == nil {
		x()
		t.Fatal("installer acquired active environment")
	}
	a()
	b()
	x, e := Lock(id, true)
	if e != nil {
		t.Fatal(e)
	}
	if y, e := Lock(id, false); e == nil {
		y()
		t.Fatal("task acquired mutating environment")
	}
	x()
}

// Real Linux venv + pip, with a tiny test-owned wheel served on loopback only.
// No PyPI traffic, existing environment changes, crawler or Mongo access.
func TestVenvLifecycleAndIsolation(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux container execution test")
	}
	base, e := exec.LookPath("python3")
	if e != nil {
		t.Fatal(e)
	}
	previous := viper.Get("python.environments.path")
	viper.Set("python.environments.path", t.TempDir())
	defer viper.Set("python.environments.path", previous)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	node := primitive.NewObjectID()
	packet := func(id primitive.ObjectID, kind string) AgentJob {
		env := models.PythonEnvironmentV2{BasePython: base, NodeId: node, IndexURL: DefaultIndex}
		env.Id = id
		j := models.PythonEnvironmentJobV2{EnvironmentId: id, NodeId: node, Kind: kind}
		j.Id = primitive.NewObjectID()
		return AgentJob{Environment: env, Job: j, Lease: "fixture"}
	}
	a, b := primitive.NewObjectID(), primitive.NewObjectID()
	for _, id := range []primitive.ObjectID{a, b} {
		r := Execute(ctx, packet(id, "create"))
		if r.Status != "succeeded" {
			t.Fatalf("create: %s\n%s", r.Error, r.Logs)
		}
		if e = CheckReady(id); e != nil {
			t.Fatal(e)
		}
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for p, s := range map[string]string{"crawlablite_env_fixture_v19/__init__.py": "VALUE='isolated'\n", "crawlablite_env_fixture_v19-1.0.dist-info/METADATA": "Metadata-Version: 2.1\nName: crawlablite-env-fixture-v19\nVersion: 1.0\n", "crawlablite_env_fixture_v19-1.0.dist-info/WHEEL": "Wheel-Version: 1.0\nRoot-Is-Purelib: true\nTag: py3-none-any\n", "crawlablite_env_fixture_v19-1.0.dist-info/RECORD": ""} {
		f, _ := z.Create(p)
		_, _ = f.Write([]byte(s))
	}
	_ = z.Close()
	wheel := buf.Bytes()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".whl") {
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = w.Write(wheel)
			return
		}
		fmt.Fprint(w, `<a href="/crawlablite_env_fixture_v19-1.0-py3-none-any.whl">fixture</a>`)
	}))
	defer server.Close()
	p := packet(a, "install")
	p.Environment.IndexURL = server.URL + "/simple"
	p.Job.RequirementPath = "requirements.txt"
	p.Files = []entity.RequirementFile{{Path: "requirements.txt", Content: "crawlablite-env-fixture-v19==1.0\n"}}
	hold, e := Lock(a, false)
	if e != nil {
		t.Fatal(e)
	}
	if r := Execute(ctx, p); r.Status != "failed" {
		t.Fatal("installed while active")
	}
	hold()
	r := Execute(ctx, p)
	if r.Status != "succeeded" {
		t.Fatalf("install: %s\n%s", r.Error, r.Logs)
	}
	if out, e := exec.Command(Python(a), "-I", "-c", "import crawlablite_env_fixture_v19 as f;print(f.VALUE)").CombinedOutput(); e != nil || strings.TrimSpace(string(out)) != "isolated" {
		t.Fatal(string(out), e)
	}
	if e = exec.Command(Python(b), "-I", "-c", "import crawlablite_env_fixture_v19").Run(); e == nil {
		t.Fatal("package leaked between environments")
	}
	for _, id := range []primitive.ObjectID{a, b} {
		r = Execute(ctx, packet(id, "delete"))
		if r.Status != "succeeded" {
			t.Fatal(r)
		}
		if _, e = os.Stat(Dir(id)); !os.IsNotExist(e) {
			t.Fatal("environment directory retained")
		}
	}
}
