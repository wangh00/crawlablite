package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	models "crawlablite.local/core/models/models/v2"
)

func TestProgressRunnerBootstrapAndReservedEnvironment(t *testing.T) {
	var packet map[string]string
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path != "/api/sync/task-progress/start" || r.Header.Get("X-Crawlablite-Worker-Key") != "fixture-key" {
			t.Error("wrong bootstrap route/auth")
		}
		var current map[string]string
		json.NewDecoder(r.Body).Decode(&current)
		if calls == 1 {
			packet = current
			w.WriteHeader(503)
			return
		}
		if current["attempt"] != packet["attempt"] || current["token_hash"] != packet["token_hash"] {
			t.Error("retry replaced execution identity")
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"data":{"schema_versions":[1],"max_snapshot_bytes":4096,"min_interval_seconds":2}}`))
	}))
	defer server.Close()
	env, e := bootstrapTaskProgress(server.URL+"/api", "fixture-node", "fixture-key", "012345678901234567890123")
	if e != nil || len(env) != 3 || calls != 2 {
		t.Fatal("bootstrap failed", e)
	}
	values := map[string]string{}
	for _, entry := range env {
		p := strings.SplitN(entry, "=", 2)
		values[p[0]] = p[1]
	}
	digest := sha256.Sum256([]byte(values["CRAWLABLITE_PROGRESS_TOKEN"]))
	if hex.EncodeToString(digest[:]) != packet["token_hash"] || len(packet["attempt"]) != 32 || packet["token"] != "" {
		t.Fatal("plaintext capability persisted or wrong digest")
	}
	if values["CRAWLABLITE_PROGRESS_URL"] != server.URL+"/api/task-progress/012345678901234567890123" {
		t.Fatal("untrusted report target")
	}
	inherited := []string{"PATH=fixture", "CRAWLABLITE_PROGRESS_URL=http://unrelated.invalid/", "crawlablite_progress_token=old", "CRAWLABLITE_PROGRESS_UNKNOWN=spoof"}
	got := taskProgressEnvironment(inherited, env)
	if len(got) != 4 || got[0] != "PATH=fixture" {
		t.Fatal("reserved env not replaced", got)
	}
	if got = taskProgressEnvironment(inherited, nil); len(got) != 1 {
		t.Fatal("old platform inherited stale capability")
	}
}

func TestProgressRunnerOldMasterAndRedirectDoNotEnable(t *testing.T) {
	for _, code := range []int{404, 302} {
		calls := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls++
			w.Header().Set("Location", "http://unrelated.invalid/")
			w.WriteHeader(code)
		}))
		env, e := bootstrapTaskProgress(server.URL, "node", "key", "012345678901234567890123")
		server.Close()
		if e == nil || len(env) > 0 || calls > 2 {
			t.Fatal("unsupported master enabled or redirected")
		}
	}
	for _, base := range []string{"file:///tmp", "http://user:secret@localhost", "http://localhost/?secret=1"} {
		if _, e := bootstrapTaskProgress(base, "node", "key", "id"); e == nil {
			t.Fatal("invalid endpoint accepted")
		}
	}
}

func TestProgressRunnerStateUpdateDoesNotReplaceMetadata(t *testing.T) {
	update := taskRunnerStateUpdate(&models.TaskV2{Status: "finished", Pid: 123})
	if len(update) != 1 || update["$set"] == nil {
		t.Fatal("task state is not a partial update")
	}
	raw, _ := json.Marshal(update)
	for _, field := range []string{"task_progress", "result_sink", "execution_claimed", "cmd"} {
		if strings.Contains(string(raw), field) {
			t.Fatal("lifecycle overwrites concurrent metadata", field)
		}
	}
}
