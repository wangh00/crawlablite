package handler

import (
	"crawlablite.local/core/constants"
	"strings"
	"testing"
)

func TestTaskRuntimeEnvironmentNamespaces(t *testing.T) {
	env := map[string]string{}
	for _, item := range taskRuntimeEnvironment("task-fixture", "master:9666", "fixture-key") {
		p := strings.SplitN(item, "=", 2)
		env[p[0]] = p[1]
	}
	for _, prefix := range []string{"CRAWLABLITE_"} {
		if env[prefix+"TASK_ID"] != "task-fixture" || env[prefix+"GRPC_ADDRESS"] != "master:9666" || env[prefix+"GRPC_AUTH_KEY"] != "fixture-key" {
			t.Fatalf("missing namespace %s", prefix)
		}
	}
	if _, ok := env["CRAWLAB_TASK_ID"]; ok {
		t.Fatal("legacy namespace must not be injected")
	}
	env = map[string]string{}
	for _, item := range taskRuntimeEnvironment("fixture", "", "") {
		p := strings.SplitN(item, "=", 2)
		env[p[0]] = p[1]
	}
	if _, ok := env["CRAWLABLITE_GRPC_ADDRESS"]; ok {
		t.Fatal("empty address should not override defaults")
	}
	if env["CRAWLABLITE_GRPC_AUTH_KEY"] != constants.DefaultGrpcAuthKey {
		t.Fatal("default key compatibility changed")
	}
}
