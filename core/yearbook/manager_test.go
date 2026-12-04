package yearbook

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"
)

func request(n int) Request {
	return Request{Mode: "single", Numbered: true, RequestID: fmt.Sprintf("%032x", n), Files: []Input{{Name: "input.xlsx", Data: []byte("fixture")}}}
}
func waitJob(t *testing.T, m *Manager, owner, id string, predicate func(View) bool) View {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		v, e := m.Get(owner, id, "")
		if e != nil {
			t.Fatal(e)
		}
		if predicate(v) {
			return v
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("job did not reach expected state")
	return View{}
}
func TestYearbookManagerOwnershipIdempotencyAndRelease(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	m := NewManager(func(ctx context.Context, r Request, emit func(Progress)) (RunOutput, error) {
		calls.Add(1)
		close(started)
		select {
		case <-release:
		case <-ctx.Done():
			return RunOutput{}, ctx.Err()
		}
		emit(Progress{Phase: "finished", Total: 1, Completed: 1, Success: 1})
		return RunOutput{Data: []byte("PK\x03\x04result")}, nil
	})
	defer m.Close()
	v, e := m.Submit("alice", request(1))
	if e != nil {
		t.Fatal(e)
	}
	<-started
	again, e := m.Submit("alice", request(1))
	if e != nil || again.ID != v.ID {
		t.Fatal("duplicate submission")
	}
	changed := request(1)
	changed.Files[0].Data = []byte("different")
	if _, e = m.Submit("alice", changed); !errors.Is(e, ErrConflict) {
		t.Fatal("request ID conflict not detected")
	}
	if _, e = m.Submit("alice", request(2)); e == nil {
		t.Fatal("two active jobs for one owner")
	}
	if _, e = m.Get("bob", v.ID, ""); !errors.Is(e, ErrNotFound) {
		t.Fatal("metadata leak")
	}
	if _, _, e = m.Download("admin", v.ID); !errors.Is(e, ErrNotFound) {
		t.Fatal("admin must not bypass upload ownership")
	}
	if e = m.Cancel("bob", v.ID); !errors.Is(e, ErrNotFound) {
		t.Fatal("other user cancelled job")
	}
	close(release)
	done := waitJob(t, m, "alice", v.ID, func(v View) bool { return v.Status == "finished" })
	if done.Progress.Success != 1 || calls.Load() != 1 {
		t.Fatal(done, calls.Load())
	}
	data, _, e := m.Download("alice", v.ID)
	if e != nil || string(data) != "PK\x03\x04result" {
		t.Fatal("missing result", e)
	}
	if e = m.Cancel("alice", v.ID); e != nil {
		t.Fatal(e)
	}
	m.mu.Lock()
	used := m.used
	m.mu.Unlock()
	if used != 0 {
		t.Fatal("result memory not released", used)
	}
}
func TestYearbookManagerSerialQueueCancelAndBound(t *testing.T) {
	started, release := make(chan string, 4), make(chan struct{})
	m := NewManager(func(ctx context.Context, r Request, emit func(Progress)) (RunOutput, error) {
		started <- r.RequestID
		select {
		case <-ctx.Done():
			<-release
			return RunOutput{}, ctx.Err()
		case <-release:
			return RunOutput{}, errors.New("fixture")
		}
	})
	defer m.Close()
	one, _ := m.Submit("one", request(1))
	<-started
	two, e := m.Submit("two", request(2))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = m.Submit("three", request(3)); e != nil {
		t.Fatal(e)
	}
	if _, e = m.Submit("four", request(4)); !errors.Is(e, ErrBusy) {
		t.Fatal("queue not bounded")
	}
	select {
	case <-started:
		t.Fatal("runner executed concurrently")
	default:
	}
	if e = m.Cancel("one", one.ID); e != nil {
		t.Fatal(e)
	}
	m.mu.Lock()
	cost := m.used
	m.mu.Unlock()
	if e = m.Cancel("one", one.ID); e != nil {
		t.Fatal(e)
	}
	m.mu.Lock()
	if m.used != cost {
		t.Fatal("double cancel released running memory early")
	}
	m.mu.Unlock()
	if e = m.Cancel("two", two.ID); e != nil {
		t.Fatal(e)
	}
	close(release)
	waitJob(t, m, "three", func() string {
		m.mu.Lock()
		defer m.mu.Unlock()
		for id, j := range m.jobs {
			if j.owner == "three" {
				return id
			}
		}
		return ""
	}(), func(v View) bool { return v.Status == "failed" })
	select {
	case id := <-started:
		if id == request(2).RequestID {
			t.Fatal("cancelled queued job executed")
		}
	default:
	}
}
func TestYearbookManagerExpiryPartialAndInputValidation(t *testing.T) {
	m := NewManager(func(ctx context.Context, r Request, emit func(Progress)) (RunOutput, error) {
		emit(Progress{Phase: "finished", Total: 2, Completed: 2, Success: 1, Failed: 1})
		return RunOutput{Data: []byte("PK\x03\x04zip")}, nil
	})
	defer m.Close()
	if _, e := m.Submit("owner", Request{}); e == nil {
		t.Fatal("invalid request admitted")
	}
	v, e := m.Submit("owner", request(1))
	if e != nil {
		t.Fatal(e)
	}
	waitJob(t, m, "owner", v.ID, func(v View) bool { return v.Status == "partial" })
	m.mu.Lock()
	old := time.Now().Add(-time.Second)
	m.jobs[v.ID].view.ExpiresAt = &old
	m.mu.Unlock()
	if _, e = m.Get("owner", v.ID, ""); !errors.Is(e, ErrNotFound) {
		t.Fatal("expired output accessible")
	}
	m.mu.Lock()
	if m.used != 0 {
		t.Fatal("expiry leaked memory")
	}
	m.used = MaxHeld
	m.mu.Unlock()
	if _, e = m.Submit("other", request(2)); !errors.Is(e, ErrBusy) {
		t.Fatal("memory cap not enforced")
	}
}
