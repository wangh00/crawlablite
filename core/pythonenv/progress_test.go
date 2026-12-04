package pythonenv

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"
)

func TestProgressBoundedTailAndUTF8(t *testing.T) {
	b := &boundedLog{phase: "starting"}
	p := bytes.Repeat([]byte("甲乙丙"), LogLimit)
	if n, e := b.Write(p); e != nil || n != len(p) {
		t.Fatal(n, e)
	}
	s := b.Snapshot()
	if len(s.Logs) > LogLimit || !utf8.ValidString(s.Logs) || !s.LogTruncated || s.LogOffset != int64(len(p)) {
		t.Fatal("invalid bounded snapshot", len(s.Logs), s.LogOffset)
	}
	last := b.offset
	b.Write([]byte("\xff\xfe\xe4"))
	b.Write([]byte("\xb8\xad"))
	s = b.Snapshot()
	if !utf8.ValidString(s.Logs) || !strings.HasSuffix(s.Logs, "中") || s.LogOffset != last+5 {
		t.Fatal("split UTF8 or offset lost")
	}
	b = &boundedLog{}
	b.Write([]byte{0xe4})
	if b.String() != "" {
		t.Fatal("incomplete rune exposed")
	}
	b.Write([]byte{0xb8, 0xad})
	if b.String() != "中" {
		t.Fatal("read destroyed pending UTF8")
	}
	b.Write([]byte{0xff})
	if b.String() != "中" {
		t.Fatal("invalid UTF8 was not sanitized")
	}
}

func TestProgressNonBlockingWriteAndCancellation(t *testing.T) {
	b := &boundedLog{phase: "starting"}
	entered := make(chan struct{})
	stop := startProgressReporter(context.Background(), b, func(ctx context.Context, s ProgressSnapshot) error { close(entered); <-ctx.Done(); return ctx.Err() })
	<-entered
	written := make(chan struct{})
	go func() {
		for i := 0; i < 500; i++ {
			b.Write(bytes.Repeat([]byte("x"), 8192))
		}
		close(written)
	}()
	select {
	case <-written:
	case <-time.After(time.Second):
		t.Fatal("stdout blocked on network")
	}
	done := make(chan struct{})
	go func() { stop(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("reporter did not join on cancellation")
	}
	s := b.Snapshot()
	if len(s.Logs) != LogLimit || s.LogOffset != 500*8192 {
		t.Fatal("concurrent log corruption")
	}
}

func TestProgressLiveHeartbeatAndPhase(t *testing.T) {
	b := &boundedLog{phase: "starting"}
	reports := make(chan ProgressSnapshot, 20)
	var mu sync.Mutex
	var previous int64
	stop := startProgressReporter(context.Background(), b, func(ctx context.Context, s ProgressSnapshot) error {
		mu.Lock()
		if s.Sequence <= previous {
			t.Error("non-monotonic sequence")
		}
		previous = s.Sequence
		mu.Unlock()
		reports <- s
		return errors.New("fixture unavailable; latest snapshot must be retried, not the operation")
	})
	defer stop()
	next := func() ProgressSnapshot {
		t.Helper()
		select {
		case s := <-reports:
			return s
		case <-time.After(4 * time.Second):
			t.Fatal("missing live report")
			return ProgressSnapshot{}
		}
	}
	if s := next(); s.Phase != "starting" {
		t.Fatal(s)
	}
	b.Write([]byte("Collecting fixture while process is still running\n"))
	b.SetPhase("installing")
	if s := next(); s.Phase != "installing" || !strings.Contains(s.Logs, "Collecting") {
		t.Fatal(s)
	}
	// A heartbeat must continue without new stdout, so a quiet pip is distinguishable from a lost node.
	if s := next(); s.Phase != "installing" || s.LogOffset == 0 {
		t.Fatal(s)
	}
	for _, phase := range []string{"starting", "creating", "installing", "checking", "inventory", "deleting"} {
		if !ValidPhase(phase) {
			t.Fatal(phase)
		}
	}
	for _, phase := range []string{"", "finished", "shell", "completed"} {
		if ValidPhase(phase) {
			t.Fatal("terminal/unknown phase accepted", phase)
		}
	}
}
