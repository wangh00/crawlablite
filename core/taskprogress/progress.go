// Package taskprogress implements the optional, execution-scoped v1 telemetry contract.
// It never decides whether a task has succeeded and never stores result records.
package taskprogress

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"reflect"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	MaxBytes           = 4096
	MaxInteger   int64 = 9007199254740991
	MaxPhases          = 64
	MinInterval        = 2 * time.Second
	StaleAfter         = 15 * time.Second
	StalledAfter       = 30 * time.Second
)

var (
	ErrInvalid   = errors.New("invalid progress snapshot")
	ErrTooLarge  = errors.New("progress payload exceeds 4096 bytes")
	ErrConflict  = errors.New("progress sequence or phase conflict")
	ErrRateLimit = errors.New("progress reports must be coalesced")
	phasePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:-]{0,63}$`)
)

type Snapshot struct {
	SchemaVersion int    `json:"schema_version" bson:"schema_version"`
	Sequence      int64  `json:"sequence" bson:"sequence"`
	Phase         string `json:"phase" bson:"phase"`
	PhaseLabel    string `json:"phase_label,omitempty" bson:"phase_label,omitempty"`
	Completed     int64  `json:"completed" bson:"completed"`
	Total         *int64 `json:"total" bson:"total"`
	Unit          string `json:"unit" bson:"unit"`
	Failed        int64  `json:"failed,omitempty" bson:"failed,omitempty"`
	Skipped       int64  `json:"skipped,omitempty" bson:"skipped,omitempty"`
	Message       string `json:"message,omitempty" bson:"message,omitempty"`
}

// ReadObject rejects unknown/duplicate/case-aliased fields and trailing JSON.
// It is also used for the small private worker bootstrap packet.
func ReadObject(r io.Reader, allowed ...string) (map[string]json.RawMessage, error) {
	raw, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return nil, ErrInvalid
	}
	if len(raw) > MaxBytes {
		return nil, ErrTooLarge
	}
	if !utf8.Valid(raw) {
		return nil, ErrInvalid
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	token, err := d.Token()
	if err != nil || token != json.Delim('{') {
		return nil, ErrInvalid
	}
	fields := make(map[string]bool, len(allowed))
	for _, key := range allowed {
		fields[key] = true
	}
	result := map[string]json.RawMessage{}
	for d.More() {
		token, err = d.Token()
		key, ok := token.(string)
		if err != nil || !ok || !fields[key] || result[key] != nil {
			return nil, ErrInvalid
		}
		var value json.RawMessage
		if d.Decode(&value) != nil {
			return nil, ErrInvalid
		}
		result[key] = value
	}
	if token, err = d.Token(); err != nil || token != json.Delim('}') {
		return nil, ErrInvalid
	}
	if _, err = d.Token(); err != io.EOF {
		return nil, ErrInvalid
	}
	return result, nil
}

func Decode(r io.Reader) (Snapshot, error) {
	var snapshot Snapshot
	fields, err := ReadObject(r, "schema_version", "sequence", "phase", "phase_label", "completed", "total", "unit", "failed", "skipped", "message")
	if err != nil {
		return snapshot, err
	}
	for _, key := range []string{"schema_version", "sequence", "phase", "completed", "total", "unit"} {
		if fields[key] == nil {
			return snapshot, ErrInvalid
		}
	}
	for key, raw := range fields {
		if key != "total" && bytes.Equal(raw, []byte("null")) {
			return snapshot, ErrInvalid
		}
	}
	raw, _ := json.Marshal(fields)
	if json.Unmarshal(raw, &snapshot) != nil {
		return snapshot, ErrInvalid
	}
	if fields["phase_label"] != nil && snapshot.PhaseLabel == "" {
		return snapshot, ErrInvalid
	}
	return snapshot, snapshot.Validate()
}

func (s Snapshot) Validate() error {
	validCount := func(n int64) bool { return n >= 0 && n <= MaxInteger }
	if s.SchemaVersion != 1 || s.Sequence < 1 || s.Sequence > MaxInteger || !phasePattern.MatchString(s.Phase) ||
		!validCount(s.Completed) || !validCount(s.Failed) || !validCount(s.Skipped) || s.Failed+s.Skipped > s.Completed ||
		(s.Total != nil && (!validCount(*s.Total) || *s.Total < s.Completed)) {
		return ErrInvalid
	}
	if !utf8.ValidString(s.Unit+s.PhaseLabel+s.Message) || utf8.RuneCountInString(s.Unit) < 1 || utf8.RuneCountInString(s.Unit) > 32 ||
		strings.TrimSpace(s.Unit) != s.Unit || strings.ContainsAny(s.Unit, "\r\n") ||
		utf8.RuneCountInString(s.PhaseLabel) > 64 || utf8.RuneCountInString(s.Message) > 160 {
		return ErrInvalid
	}
	return nil
}

// State has constant-size rate data and at most 63 closed phase IDs, not a
// history entry per report. Only View is exposed to users/SDKs.
type State struct {
	Snapshot       Snapshot  `bson:"snapshot"`
	ReceivedAt     time.Time `bson:"received_ts"`
	PhaseStartedAt time.Time `bson:"phase_started_ts"`
	LastAdvanceAt  time.Time `bson:"last_advance_ts"`
	AnchorAt       time.Time `bson:"anchor_ts"`
	AnchorCount    int64     `bson:"anchor_count"`
	Rate           float64   `bson:"rate"`
	Samples        int       `bson:"samples"`
	ClosedPhases   []string  `bson:"closed_phases"`
}

// Apply returns accepted=false for older or identical retransmissions. New
// snapshots must pass the database CAS as well; this function is not a lock.
func Apply(previous *State, snapshot Snapshot, now time.Time) (*State, bool, error) {
	if err := snapshot.Validate(); err != nil {
		return nil, false, err
	}
	now = now.UTC().Truncate(time.Millisecond)
	if previous != nil {
		if snapshot.Sequence < previous.Snapshot.Sequence {
			return previous, false, nil
		}
		if snapshot.Sequence == previous.Snapshot.Sequence {
			if reflect.DeepEqual(snapshot, previous.Snapshot) {
				return previous, false, nil
			}
			return nil, false, ErrConflict
		}
		if snapshot.Phase == previous.Snapshot.Phase {
			if snapshot.Unit != previous.Snapshot.Unit || snapshot.Completed < previous.Snapshot.Completed ||
				snapshot.Failed < previous.Snapshot.Failed || snapshot.Skipped < previous.Snapshot.Skipped {
				return nil, false, ErrConflict
			}
			if now.Sub(previous.ReceivedAt) < MinInterval {
				return nil, false, ErrRateLimit
			}
			state := *previous
			state.Snapshot, state.ReceivedAt = snapshot, now
			if snapshot.Completed > previous.Snapshot.Completed {
				state.LastAdvanceAt = now
				elapsed := now.Sub(state.AnchorAt).Seconds()
				if now.Sub(previous.LastAdvanceAt) > StalledAfter {
					state.Rate, state.Samples, state.AnchorAt, state.AnchorCount = 0, 0, now, snapshot.Completed
				} else if elapsed >= MinInterval.Seconds() {
					rate := float64(snapshot.Completed-state.AnchorCount) / elapsed
					if state.Samples == 0 {
						state.Rate = rate
					} else {
						state.Rate = .4*rate + .6*state.Rate
					}
					state.Samples++
					state.AnchorAt, state.AnchorCount = now, snapshot.Completed
				}
			}
			return &state, true, nil
		}
		if len(previous.ClosedPhases) >= MaxPhases-1 {
			return nil, false, ErrConflict
		}
		for _, phase := range previous.ClosedPhases {
			if snapshot.Phase == phase {
				return nil, false, ErrConflict
			}
		}
	}
	state := &State{Snapshot: snapshot, ReceivedAt: now, PhaseStartedAt: now, LastAdvanceAt: now, AnchorAt: now, AnchorCount: snapshot.Completed}
	if previous != nil {
		state.ClosedPhases = append(append([]string{}, previous.ClosedPhases...), previous.Snapshot.Phase)
	}
	return state, true, nil
}

type View struct {
	SchemaVersion int        `json:"schema_version"`
	TaskStatus    string     `json:"task_status"`
	Reported      bool       `json:"reported"`
	Snapshot      *Snapshot  `json:"snapshot"`
	ReceivedAt    *time.Time `json:"received_ts"`
	PhasePercent  *float64   `json:"phase_percent"`
	RatePerSecond *float64   `json:"rate_per_second"`
	ETASeconds    *int64     `json:"eta_seconds"`
	Stale         bool       `json:"stale"`
	Stalled       bool       `json:"stalled"`
	Finishing     bool       `json:"finishing"`
}

func Present(state *State, taskStatus string, now time.Time) View {
	view := View{SchemaVersion: 1, TaskStatus: taskStatus}
	if state == nil || state.Snapshot.Validate() != nil || state.ReceivedAt.IsZero() {
		return view
	}
	view.Reported, view.Snapshot, view.ReceivedAt = true, &state.Snapshot, &state.ReceivedAt
	s := state.Snapshot
	running := taskStatus == "running"
	view.Stale = running && now.Sub(state.ReceivedAt) > StaleAfter
	view.Stalled = running && now.Sub(state.LastAdvanceAt) > StalledAfter
	if s.Total != nil && *s.Total > 0 {
		percent := float64(s.Completed) / float64(*s.Total) * 100
		view.PhasePercent = &percent
		view.Finishing = running && s.Completed == *s.Total
	}
	if running && !view.Stale && !view.Stalled && state.Samples >= 2 && state.Rate > 0 && !math.IsInf(state.Rate, 0) && !math.IsNaN(state.Rate) {
		view.RatePerSecond = &state.Rate
		if s.Total != nil && *s.Total > s.Completed {
			eta := math.Ceil(float64(*s.Total-s.Completed) / state.Rate)
			if eta <= 30*24*60*60 {
				seconds := int64(eta)
				view.ETASeconds = &seconds
			}
		}
	}
	return view
}
