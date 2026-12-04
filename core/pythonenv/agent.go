package pythonenv

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/spf13/viper"
	"io"
	"net/http"
	"strings"
	"time"
)

// One serial executor per registered node. Jobs are claimed by Master, never by
// scanning arbitrary host projects or invoking user-supplied shell commands.
func RunAgent(ctx context.Context, nodeKey string) {
	runtime, e := DetectRuntime()
	if e != nil {
		return
	}
	random := make([]byte, 16)
	if _, e = rand.Read(random); e != nil {
		return
	}
	agentId := hex.EncodeToString(random)
	client := &http.Client{Timeout: 25 * time.Second}
	staleResult := errors.New("stale operation acknowledgement")
	base := strings.TrimRight(viper.GetString("api.endpoint"), "/") + "/sync/python-environments"
	call := func(callCtx context.Context, path string, payload any, target any) error {
		body, e := json.Marshal(payload)
		if e != nil {
			return e
		}
		req, e := http.NewRequestWithContext(callCtx, http.MethodPost, base+path, bytes.NewReader(body))
		if e != nil {
			return e
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Crawlablite-Worker-Key", viper.GetString("grpc.authKey"))
		resp, e := client.Do(req)
		if e != nil {
			return e
		}
		defer resp.Body.Close()
		data, e := io.ReadAll(io.LimitReader(resp.Body, 3*1024*1024))
		if e != nil {
			return e
		}
		if resp.StatusCode != 200 {
			if path == "/result" && resp.StatusCode == http.StatusConflict {
				return staleResult
			}
			return errors.New("environment node channel unavailable")
		}
		var envelope struct {
			Data json.RawMessage `json:"data"`
		}
		if e = json.Unmarshal(data, &envelope); e != nil {
			return e
		}
		if target != nil && len(envelope.Data) > 0 {
			return json.Unmarshal(envelope.Data, target)
		}
		return nil
	}
	wait := func() bool {
		select {
		case <-ctx.Done():
			return false
		case <-time.After(3 * time.Second):
			return true
		}
	}
	for ctx.Err() == nil {
		var packet *AgentJob
		if e = call(ctx, "/poll", map[string]any{"node_key": nodeKey, "agent_id": agentId, "runtime": runtime}, &packet); e == nil && packet != nil {
			jobCtx, cancel := context.WithTimeout(ctx, 15*time.Minute)
			result := ExecuteWithProgress(jobCtx, *packet, func(reportCtx context.Context, snapshot ProgressSnapshot) error {
				return call(reportCtx, "/progress", AgentProgress{NodeKey: nodeKey, JobId: packet.Job.Id.Hex(), Lease: packet.Lease, ProgressSnapshot: snapshot}, nil)
			})
			cancel()
			result.NodeKey = nodeKey
			// Retain a completed result across temporary API outages. Never blindly
			// repeat an installation whose HTTP acknowledgement was lost.
			for ctx.Err() == nil {
				if e := call(ctx, "/result", result, nil); e == nil || errors.Is(e, staleResult) {
					break
				}
				if !wait() {
					return
				}
			}
		}
		if !wait() {
			return
		}
	}
}
