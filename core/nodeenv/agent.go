package nodeenv

import (
	"bytes"
	"context"
	"crawlablite.local/core/pythonenv"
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

func RunAgent(ctx context.Context, nodeKey string) {
	runtime := DetectRuntime()
	random := make([]byte, 16)
	if _, e := rand.Read(random); e != nil {
		return
	}
	agent := hex.EncodeToString(random)
	client := &http.Client{Timeout: 25 * time.Second}
	base := strings.TrimRight(viper.GetString("api.endpoint"), "/") + "/sync/node-dependencies"
	stale := errors.New("stale npm acknowledgement")
	call := func(ctx context.Context, path string, payload, target any) error {
		b, e := json.Marshal(payload)
		if e != nil {
			return e
		}
		req, e := http.NewRequestWithContext(ctx, http.MethodPost, base+path, bytes.NewReader(b))
		if e != nil {
			return e
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Crawlablite-Worker-Key", viper.GetString("grpc.authKey"))
		response, e := client.Do(req)
		if e != nil {
			return e
		}
		defer response.Body.Close()
		data, e := io.ReadAll(io.LimitReader(response.Body, 3*1024*1024))
		if e != nil {
			return e
		}
		if response.StatusCode == 409 && path == "/result" {
			return stale
		}
		if response.StatusCode != 200 {
			return errors.New("npm node channel unavailable")
		}
		var out struct {
			Data json.RawMessage `json:"data"`
		}
		if e = json.Unmarshal(data, &out); e != nil {
			return e
		}
		if target != nil && len(out.Data) > 0 {
			return json.Unmarshal(out.Data, target)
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
		if e := call(ctx, "/poll", map[string]any{"node_key": nodeKey, "agent_id": agent, "runtime": runtime}, &packet); e == nil && packet != nil {
			jobCtx, cancel := context.WithTimeout(ctx, 15*time.Minute)
			result := Execute(jobCtx, *packet, runtime, func(ctx context.Context, p pythonenv.ProgressSnapshot) error {
				return call(ctx, "/progress", pythonenv.AgentProgress{NodeKey: nodeKey, JobId: packet.Job.Id.Hex(), Lease: packet.Lease, ProgressSnapshot: p}, nil)
			})
			cancel()
			result.NodeKey = nodeKey
			// A lost acknowledgement never reruns npm automatically.
			for ctx.Err() == nil {
				if e := call(ctx, "/result", result, nil); e == nil || errors.Is(e, stale) {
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
