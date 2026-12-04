package taskprogress

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

func count(n int64) *int64 { return &n }
func sample(seq, completed int64) Snapshot {
	return Snapshot{SchemaVersion: 1, Sequence: seq, Phase: "detail", Completed: completed, Total: count(100), Unit: "url"}
}

func TestProgressStrictDecodeAndContractExamples(t *testing.T) {
	base := `{"schema_version":1,"sequence":1,"phase":"detail","completed":0,"total":null,"unit":"页"}`
	if _, e := Decode(strings.NewReader(base)); e != nil {
		t.Fatal(e)
	}
	for _, raw := range []string{
		`[]`, `null`, base + ` {}`, base + ` true`, strings.Replace(base, `"sequence":1`, `"sequence":1,"sequence":2`, 1),
		strings.Replace(base, `"sequence":1`, `"Sequence":1`, 1), strings.Replace(base, `"sequence":1`, `"sequence":true`, 1),
		strings.Replace(base, `"sequence":1`, `"sequence":9007199254740992`, 1), strings.Replace(base, `"sequence":1`, `"sequence":1.5`, 1),
		strings.Replace(base, `"total":null,`, ``, 1), strings.Replace(base, `"unit":"页"`, `"unit":null`, 1),
		strings.Replace(base, `"unit":"页"`, `"unit":" "`, 1), strings.Replace(base, `"unit":"页"`, `"unit":"a\nb"`, 1),
		strings.Replace(base, `"sequence":1`, `"sequence":0`, 1), strings.Replace(base, `"completed":0`, `"completed":-1`, 1),
		strings.Replace(base, `"completed":0`, `"completed":1,"failed":2`, 1), strings.Replace(base, `"total":null`, `"total":0,"completed":1`, 1),
		strings.Replace(base, `"total":null`, `"total":null,"task_id":"another"`, 1),
		strings.Replace(base, `"total":null`, `"total":null,"message":null`, 1),
		strings.Replace(base, `"total":null`, `"total":null,"phase_label":""`, 1),
		strings.Replace(base, `"phase":"detail"`, `"phase":"../detail"`, 1),
		strings.Replace(base, `"total":null`, `"total":null,"message":"`+strings.Repeat("中", 161)+`"`, 1),
		base + string([]byte{0xff}),
	} {
		if _, e := Decode(strings.NewReader(raw)); e == nil {
			t.Errorf("accepted invalid snapshot: %s", raw)
		}
	}
	if _, e := Decode(strings.NewReader(base + strings.Repeat(" ", MaxBytes))); !errors.Is(e, ErrTooLarge) {
		t.Fatal("missing byte limit", e)
	}
	raw, e := os.ReadFile("../../skills/crawlablite-adapt/references/task-progress-v1.schema.json")
	if e != nil {
		t.Fatal(e)
	}
	var schema struct {
		Examples []json.RawMessage `json:"examples"`
	}
	if e = json.Unmarshal(raw, &schema); e != nil {
		t.Fatal(e)
	}
	for _, example := range schema.Examples {
		if _, e = Decode(strings.NewReader(string(example))); e != nil {
			t.Fatal("contract example diverged", e)
		}
	}
}

func TestProgressOrderingPhasesAndRateLimit(t *testing.T) {
	now := time.Date(2026, 10, 22, 0, 0, 0, 0, time.UTC)
	s := sample(10, 10)
	state, accepted, e := Apply(nil, s, now)
	if e != nil || !accepted {
		t.Fatal(e)
	}
	if _, accepted, e = Apply(state, s, now); e != nil || accepted {
		t.Fatal("duplicate not idempotent", e)
	}
	if _, accepted, e = Apply(state, sample(9, 99), now); e != nil || accepted {
		t.Fatal("old report accepted", e)
	}
	if _, _, e = Apply(state, sample(10, 11), now); !errors.Is(e, ErrConflict) {
		t.Fatal("same sequence mutated", e)
	}
	if _, _, e = Apply(state, sample(11, 11), now.Add(time.Second)); !errors.Is(e, ErrRateLimit) {
		t.Fatal("no report throttling", e)
	}
	if _, _, e = Apply(state, sample(11, 9), now.Add(2*time.Second)); !errors.Is(e, ErrConflict) {
		t.Fatal("count regressed", e)
	}
	s = sample(11, 11)
	s.Unit = "page"
	if _, _, e = Apply(state, s, now.Add(2*time.Second)); !errors.Is(e, ErrConflict) {
		t.Fatal("unit changed", e)
	}
	s = sample(11, 0)
	s.Phase = "write"
	s.Unit = "条"
	s.Total = nil
	next, _, e := Apply(state, s, now.Add(time.Second))
	if e != nil || next.Snapshot.Completed != 0 || next.Samples != 0 {
		t.Fatal("phase did not reset", e)
	}
	if _, _, e = Apply(next, sample(12, 12), now.Add(4*time.Second)); !errors.Is(e, ErrConflict) {
		t.Fatal("closed phase reopened", e)
	}
}

func TestProgressEstimationAndTerminalAuthority(t *testing.T) {
	now := time.Date(2026, 10, 22, 0, 0, 0, 0, time.UTC)
	s := sample(1, 0)
	s.Total = count(10)
	state, _, _ := Apply(nil, s, now)
	if view := Present(state, "running", now); view.ETASeconds != nil {
		t.Fatal("ETA without samples")
	}
	s.Sequence = 2
	s.Completed = 2
	state, _, _ = Apply(state, s, now.Add(2*time.Second))
	if view := Present(state, "running", now.Add(2*time.Second)); view.ETASeconds != nil {
		t.Fatal("ETA from one sample")
	}
	s.Sequence = 3
	s.Completed = 4
	state, _, _ = Apply(state, s, now.Add(4*time.Second))
	view := Present(state, "running", now.Add(4*time.Second))
	if view.ETASeconds == nil || *view.ETASeconds != 6 || view.PhasePercent == nil || *view.PhasePercent != 40 {
		t.Fatalf("bad estimate: %+v", view)
	}
	if view = Present(state, "running", now.Add(20*time.Second)); !view.Stale || view.ETASeconds != nil {
		t.Fatal("stale estimate retained")
	}
	for _, status := range []string{"finished", "cancelled", "error", "abnormal"} {
		view = Present(state, status, now.Add(4*time.Second))
		if view.TaskStatus != status || view.ETASeconds != nil || *view.PhasePercent != 40 {
			t.Fatal("terminal state fabricated completion")
		}
	}
	s.Sequence = 4
	s.Completed = 10
	state, _, _ = Apply(state, s, now.Add(6*time.Second))
	view = Present(state, "running", now.Add(6*time.Second))
	if !view.Finishing || view.TaskStatus != "running" || view.ETASeconds != nil {
		t.Fatal("progress changed task success")
	}
	s = sample(5, 0)
	s.Phase = "discover"
	s.Total = nil
	state, _, _ = Apply(state, s, now.Add(8*time.Second))
	view = Present(state, "running", now.Add(8*time.Second))
	if view.PhasePercent != nil || view.ETASeconds != nil {
		t.Fatal("unknown total has percent")
	}
	s.Sequence = 6
	s.Total = count(0)
	state, _, _ = Apply(state, s, now.Add(10*time.Second))
	view = Present(state, "running", now.Add(10*time.Second))
	if view.PhasePercent != nil || view.Finishing || view.ETASeconds != nil {
		t.Fatal("zero total completion fabricated")
	}
	if view = Present(nil, "finished", now); view.Reported || view.Snapshot != nil || view.PhasePercent != nil {
		t.Fatal("legacy task fabricated progress")
	}
	if view = Present(&State{}, "finished", now); view.Reported || view.Snapshot != nil {
		t.Fatal("old or malformed storage reinterpreted as v1 progress")
	}
}

func TestProgressStallRecoveryAndBoundedStorage(t *testing.T) {
	now := time.Date(2026, 10, 22, 0, 0, 0, 0, time.UTC)
	state, _, _ := Apply(nil, sample(1, 0), now)
	for i := int64(2); i <= 4; i++ {
		state, _, _ = Apply(state, sample(i, i), now.Add(time.Duration(i)*2*time.Second))
	}
	s := sample(5, 4)
	state, _, _ = Apply(state, s, now.Add(40*time.Second))
	view := Present(state, "running", now.Add(40*time.Second))
	if !view.Stalled || view.Stale || view.ETASeconds != nil {
		t.Fatal("heartbeat invented movement")
	}
	s.Sequence = 6
	s.Completed = 5
	state, _, _ = Apply(state, s, now.Add(42*time.Second))
	if state.Samples != 0 || Present(state, "running", now.Add(42*time.Second)).ETASeconds != nil {
		t.Fatal("old rate reused after stall")
	}
	for i := int64(7); i < 1007; i++ {
		s = sample(i, i)
		s.Total = nil
		state, _, _ = Apply(state, s, now.Add(time.Duration(i)*2*time.Second+time.Hour))
	}
	raw, e := bson.Marshal(state)
	if e != nil || len(raw) > 1500 || len(state.ClosedPhases) != 0 {
		t.Fatal("report history grew", len(raw), e)
	}
	for phase := 1; phase < MaxPhases; phase++ {
		s.Sequence++
		s.Phase = fmt.Sprintf("phase-%d", phase)
		s.Completed = 0
		state, _, e = Apply(state, s, now.Add(time.Duration(phase)*time.Second+24*time.Hour))
		if e != nil {
			t.Fatal(e)
		}
	}
	s.Sequence++
	s.Phase = "too-many"
	if _, _, e = Apply(state, s, now.Add(48*time.Hour)); !errors.Is(e, ErrConflict) {
		t.Fatal("phase storage unbounded", e)
	}
}
