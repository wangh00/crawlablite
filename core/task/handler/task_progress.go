package handler

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/apex/log"
	"github.com/spf13/viper"
)

var errProgressUnavailable = errors.New("optional task progress unavailable")

func (r *RunnerV2) prepareProgress() {
	env, e := bootstrapTaskProgress(viper.GetString("api.endpoint"), r.svc.GetNodeConfigService().GetNodeKey(), viper.GetString("grpc.authKey"), r.tid.Hex())
	if e != nil {
		// Never print credentials, transport errors containing URLs, or response bodies.
		log.Warnf("task[%s] optional progress unavailable; execution continues", r.tid.Hex())
		return
	}
	r.progressEnv = env
}

func bootstrapTaskProgress(base, nodeKey, workerKey, taskID string) ([]string, error) {
	u, e := url.Parse(strings.TrimRight(base, "/"))
	if e != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || nodeKey == "" || workerKey == "" {
		return nil, errProgressUnavailable
	}
	var secret [32]byte
	var attempt [16]byte
	if _, e = rand.Read(secret[:]); e != nil {
		return nil, errProgressUnavailable
	}
	if _, e = rand.Read(attempt[:]); e != nil {
		return nil, errProgressUnavailable
	}
	token := hex.EncodeToString(secret[:])
	digest := sha256.Sum256([]byte(token))
	raw, _ := json.Marshal(map[string]string{"task_id": taskID, "node_key": nodeKey, "attempt": hex.EncodeToString(attempt[:]), "token_hash": hex.EncodeToString(digest[:])})
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil // An inherited proxy must not receive cluster credentials.
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	for retry := 0; retry < 2; retry++ {
		req, e := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(base, "/")+"/sync/task-progress/start", bytes.NewReader(raw))
		if e != nil {
			break
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Crawlablite-Worker-Key", workerKey)
		resp, e := client.Do(req)
		if e != nil {
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 16385))
		resp.Body.Close()
		if resp.StatusCode == 404 {
			break
		} // Older Master: no guessed fallback protocol.
		if resp.StatusCode != 200 || readErr != nil || len(body) > 16384 {
			continue
		}
		var packet struct {
			Data struct {
				Versions    []int `json:"schema_versions"`
				MaxBytes    int   `json:"max_snapshot_bytes"`
				MinInterval int   `json:"min_interval_seconds"`
			} `json:"data"`
		}
		if json.Unmarshal(body, &packet) != nil || packet.Data.MaxBytes != 4096 || packet.Data.MinInterval != 2 {
			break
		}
		for _, version := range packet.Data.Versions {
			if version == 1 {
				return []string{"CRAWLABLITE_PROGRESS_URL=" + strings.TrimRight(base, "/") + "/task-progress/" + taskID,
					"CRAWLABLITE_PROGRESS_TOKEN=" + token, "CRAWLABLITE_PROGRESS_SCHEMA_VERSION=1"}, nil
			}
		}
		break
	}
	return nil, errProgressUnavailable
}

// No inherited/global environment entry can redirect this task's capability to
// an unrelated endpoint or reuse another execution's token (also on Windows).
func taskProgressEnvironment(env, trusted []string) []string {
	result := make([]string, 0, len(env)+len(trusted))
	for _, entry := range env {
		key := strings.SplitN(entry, "=", 2)[0]
		if !strings.HasPrefix(strings.ToUpper(key), "CRAWLABLITE_PROGRESS_") {
			result = append(result, entry)
		}
	}
	return append(result, trusted...)
}
