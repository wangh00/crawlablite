package pythonenv

import (
	"bytes"
	"context"
	"sync"
	"time"
)

const LogLimit = 64 * 1024

// Shared by bounded, read-only Node dependency installation consoles.
type BoundedLog = boundedLog

func StartProgressReporter(ctx context.Context, b *BoundedLog, publish func(context.Context, ProgressSnapshot) error) func() {
	return startProgressReporter(ctx, b, publish)
}

// A bounded snapshot, not an append-only RPC stream. A missed update can be
// recovered by the next snapshot without running pip again.
type ProgressSnapshot struct {
	Sequence     int64  `json:"sequence"`
	Logs         string `json:"logs"`
	LogOffset    int64  `json:"log_offset"`
	LogTruncated bool   `json:"log_truncated"`
	Phase        string `json:"phase"`
}
type AgentProgress struct {
	NodeKey string `json:"node_key"`
	JobId   string `json:"job_id"`
	Lease   string `json:"lease"`
	ProgressSnapshot
}

func ValidPhase(phase string) bool {
	switch phase {
	case "starting", "creating", "preflighting", "installing", "checking", "inventory", "deleting":
		return true
	}
	return false
}

type boundedLog struct {
	mu      sync.Mutex
	data    []byte
	offset  int64
	phase   string
	changed chan struct{}
}

func (b *boundedLog) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := len(p)
	b.offset += int64(n)
	// Retain only the tail, even for a single oversized Write.
	if n >= LogLimit {
		b.data = append(b.data[:0], p[n-LogLimit:]...)
	} else {
		b.data = append(b.data, p...)
		if len(b.data) > LogLimit {
			b.data = append([]byte{}, b.data[len(b.data)-LogLimit:]...)
		}
	}
	return n, nil
}
func (b *boundedLog) Snapshot() ProgressSnapshot {
	b.mu.Lock()
	defer b.mu.Unlock()
	// Pipe writes can split a UTF-8 codepoint, and the tail can start mid-rune.
	// Keep raw bytes between writes; only sanitize the read-only JSON snapshot.
	data := bytes.ToValidUTF8(b.data, []byte{})
	return ProgressSnapshot{Logs: string(data), LogOffset: b.offset, LogTruncated: b.offset > LogLimit, Phase: b.phase}
}
func (b *boundedLog) String() string { return b.Snapshot().Logs }
func (b *boundedLog) SetPhase(phase string) {
	b.mu.Lock()
	b.phase = phase
	ch := b.changed
	b.mu.Unlock()
	if ch != nil {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

// stdout/stderr never wait on network I/O. Stop joins the reporter before the
// final acknowledgement, and cancelling a job cancels any in-flight report.
func startProgressReporter(ctx context.Context, b *boundedLog, publish func(context.Context, ProgressSnapshot) error) func() {
	if publish == nil {
		return func() {}
	}
	ctx, cancel := context.WithCancel(ctx)
	b.mu.Lock()
	b.changed = make(chan struct{}, 1)
	changed := b.changed
	b.mu.Unlock()
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		var sequence int64
		for {
			if ctx.Err() != nil {
				return
			}
			snapshot := b.Snapshot()
			sequence++
			snapshot.Sequence = sequence
			requestCtx, stop := context.WithTimeout(ctx, 3*time.Second)
			_ = publish(requestCtx, snapshot)
			stop()
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			case <-changed:
			}
		}
	}()
	return func() { cancel(); <-done }
}
