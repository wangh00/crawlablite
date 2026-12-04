package pythonenv

import (
	"bytes"
	"context"
	"crawlablite.local/core/entity"
	models "crawlablite.local/core/models/models/v2"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestSDKUpgradeValidation(t *testing.T) {
	if !ValidPhase("preflighting") {
		t.Fatal("SDK preflight phase is not reportable")
	}
	for _, from := range []string{"0.2.0", "0.3.0", SDKVersion} {
		if err := ValidateSDKUpgrade(from, SDKVersion); err != nil {
			t.Fatal(err)
		}
	}
	for _, pair := range [][2]string{{"", SDKVersion}, {"0.5.0", SDKVersion}, {"0.2.0", "0.3.0"}, {"0.2.0", "0.4.0\n--upgrade"}} {
		if ValidateSDKUpgrade(pair[0], pair[1]) == nil {
			t.Fatal("unsupported upgrade accepted", pair)
		}
	}
	if SDKVersionFromPackages([]entity.PythonPackage{{Name: "Crawlablite_SDK", Version: "0.2.0"}}) != "0.2.0" {
		t.Fatal("normalized SDK package name not found")
	}
	p := AgentJob{Job: models.PythonEnvironmentJobV2{Kind: "upgrade-sdk", ExpectedSDKVersion: "0.2.0", TargetSDKVersion: SDKVersion}}
	p.Environment.Id = primitive.NewObjectID()
	p.Environment.NodeId = primitive.NewObjectID()
	p.Job.Id = primitive.NewObjectID()
	p.Job.EnvironmentId = p.Environment.Id
	p.Job.NodeId = p.Environment.NodeId
	if result := Execute(context.Background(), p); result.Status != "failed" || !strings.Contains(result.Error, "未预装") {
		t.Fatal("non-SDK environment accepted", result.Error)
	}
}

// Real venvs and offline wheels only. No production mounts, databases or PyPI.
func TestSDKUpgradeOfflineRuntime(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux SDK upgrade fixture")
	}
	if _, err := sdkUpgradeWheel(); err != nil {
		t.Skip("bundled SDK wheel fixture unavailable")
	}
	base, err := exec.LookPath("python3")
	if err != nil {
		t.Fatal(err)
	}
	previous := viper.Get("python.environments.path")
	viper.Set("python.environments.path", t.TempDir())
	defer viper.Set("python.environments.path", previous)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	eid, node := primitive.NewObjectID(), primitive.NewObjectID()
	p := AgentJob{Environment: models.PythonEnvironmentV2{WithSDK: true, BasePython: base, NodeId: node}, Lease: "sdk-upgrade-fixture"}
	p.Environment.Id = eid
	p.Job = models.PythonEnvironmentJobV2{EnvironmentId: eid, NodeId: node, Kind: "create"}
	p.Job.Id = primitive.NewObjectID()
	r := Execute(ctx, p)
	if r.Status != "succeeded" {
		t.Fatalf("create: %s\n%s", r.Error, r.Logs)
	}
	command := func(args ...string) []byte {
		t.Helper()
		out, err := exec.CommandContext(ctx, Python(eid), append([]string{"-I", "-B"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("fixture command: %v\n%s", err, out)
		}
		return out
	}
	legacy := func(version string) {
		t.Helper()
		wheels, _ := filepath.Glob("/opt/crawlablite/wheels/crawlablite_sdk-" + version + "-*.whl")
		if len(wheels) != 1 {
			t.Fatal("legacy fixture missing", version)
		}
		command("-m", "pip", "--isolated", "install", "--no-index", "--no-deps", "--force-reinstall", "--no-cache-dir", wheels[0])
	}
	version := func() string {
		return strings.TrimSpace(string(command("-c", "import importlib.metadata as m; print(m.version('crawlablite-sdk'))")))
	}
	upgrade := func(expected string) AgentResult {
		p.Job.Id = primitive.NewObjectID()
		p.Job.Kind = "upgrade-sdk"
		p.Job.ExpectedSDKVersion = expected
		p.Job.TargetSDKVersion = SDKVersion
		return Execute(ctx, p)
	}
	legacy("0.2.0")
	// An unrelated crawler module and venv configuration must survive byte-identically.
	sentinel := filepath.Join(Dir(eid), "crawler-dependency-fixture.txt")
	if err = os.WriteFile(sentinel, []byte("keep this project dependency\n"), 0600); err != nil {
		t.Fatal(err)
	}
	configBefore, _ := os.ReadFile(filepath.Join(Dir(eid), "pyvenv.cfg"))
	before := string(command("-c", "import json,importlib.metadata as m; print(json.dumps(sorted((d.metadata['Name'],d.version) for d in m.distributions() if d.metadata['Name']!='crawlablite-sdk')))"))
	unlock, err := Lock(eid, false)
	if err != nil {
		t.Fatal(err)
	}
	r = upgrade("0.2.0")
	unlock()
	if r.Status != "failed" || version() != "0.2.0" {
		t.Fatal("active environment was modified", r.Error)
	}
	r = upgrade("0.2.0")
	if r.Status != "succeeded" || SDKVersionFromPackages(r.Packages) != SDKVersion || version() != SDKVersion {
		t.Fatalf("upgrade: %s\n%s", r.Error, r.Logs)
	}
	if !strings.Contains(r.Logs, "--no-index --no-deps --force-reinstall") {
		t.Fatal("upgrade was not offline and SDK-only")
	}
	after := string(command("-c", "import json,importlib.metadata as m; print(json.dumps(sorted((d.metadata['Name'],d.version) for d in m.distributions() if d.metadata['Name']!='crawlablite-sdk')))"))
	configAfter, _ := os.ReadFile(filepath.Join(Dir(eid), "pyvenv.cfg"))
	sentinelAfter, _ := os.ReadFile(sentinel)
	if before != after || !bytes.Equal(configBefore, configAfter) || string(sentinelAfter) != "keep this project dependency\n" {
		t.Fatal("unrelated packages or environment configuration changed")
	}
	if err = CheckReady(eid); err != nil {
		t.Fatal(err)
	}
	// The ordinary install path now preserves the newly selected SDK pin.
	p.Job.Kind = "install"
	p.Job.Packages = []string{"crawlablite-sdk==" + SDKVersion}
	p.Job.Id = primitive.NewObjectID()
	p.Environment.IndexURL = "http://127.0.0.1:1/simple"
	r = Execute(ctx, p)
	if r.Status != "succeeded" || SDKVersionFromPackages(r.Packages) != SDKVersion {
		t.Fatalf("new pin not preserved: %s\n%s", r.Error, r.Logs)
	}
	legacy("0.3.0")
	r = upgrade("0.2.0")
	if r.Status != "failed" || version() != "0.3.0" {
		t.Fatal("stale expected version replaced actual SDK", r.Error)
	}
	if err = CheckReady(eid); err != nil {
		t.Fatal("preflight failure removed ready marker", err)
	}
	r = upgrade("0.3.0")
	if r.Status != "succeeded" {
		t.Fatalf("0.3 upgrade: %s\n%s", r.Error, r.Logs)
	}
	// A failed pip replacement clears readiness, but can be retried in place.
	legacy("0.2.0")
	python := Python(eid)
	original := python + ".sdk-fixture-original"
	if err = os.Rename(python, original); err != nil {
		t.Fatal(err)
	}
	wrapper := "#!/bin/sh\ncase \" $* \" in *\" --force-reinstall \"*) echo 'fixture interrupted SDK installation' >&2; exit 9;; esac\nexec \"$0.sdk-fixture-original\" \"$@\"\n"
	if err = os.WriteFile(python, []byte(wrapper), 0755); err != nil {
		t.Fatal(err)
	}
	r = upgrade("0.2.0")
	if r.Status != "failed" || !strings.Contains(r.Error, "无需删除环境") {
		t.Fatalf("failure not repairable: %s\n%s", r.Error, r.Logs)
	}
	if CheckReady(eid) == nil {
		t.Fatal("failed upgrade left environment ready")
	}
	if err = os.Rename(original, python); err != nil {
		t.Fatal(err)
	}
	r = upgrade("0.2.0")
	if r.Status != "succeeded" || version() != SDKVersion {
		t.Fatalf("retry: %s\n%s", r.Error, r.Logs)
	}
	// SDK metadata may be absent after interruption; the dedicated retry repairs it.
	command("-m", "pip", "--isolated", "uninstall", "--yes", "crawlablite-sdk")
	r = upgrade("0.2.0")
	if r.Status != "succeeded" || version() != SDKVersion {
		t.Fatalf("missing SDK repair: %s\n%s", r.Error, r.Logs)
	}
	if !reflect.DeepEqual(configAfter, configBefore) {
		t.Fatal("venv configuration changed")
	}
}
