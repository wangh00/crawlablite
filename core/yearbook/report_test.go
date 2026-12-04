package yearbook

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestYearbookReportBudgetDoesNotLoseCounts(t *testing.T) {
	var report Report
	for i := 0; i < maxReportRecords; i++ {
		report.add(FileResult{Status: "review", Source: strings.Repeat("年", 512), Message: strings.Repeat("表", 600)})
	}
	if report.Review != maxReportRecords || !report.Truncated || len(report.Items) == 0 ||
		len(report.Items) >= maxReportRecords || report.held > maxReportHeld {
		t.Fatal("oversize report did not keep exact counts and cap display memory")
	}
}

func TestYearbookReportPublishedOnlyForCompleteBatchAndDiscardedOnCancel(t *testing.T) {
	for _, complete := range []bool{true, false} {
		m := NewManager(func(_ context.Context, _ Request, emit func(Progress)) (RunOutput, error) {
			emit(Progress{Phase: "finished", Total: 2, Completed: 2, Success: 1, Failed: 1})
			r := &Report{}
			r.add(FileResult{Status: "success", Source: "good.xlsx"})
			if complete {
				r.add(FileResult{Status: "review", Source: "review.xlsx"})
			}
			return RunOutput{Data: []byte("PK\x03\x04zip"), Report: r}, nil
		})
		req := request(1)
		req.Mode = "batch"
		start, e := m.Submit("alice", req)
		if e != nil || start.Report != nil {
			t.Fatal(start, e)
		}
		done := waitJob(t, m, "alice", start.ID, func(v View) bool { return v.Status == "partial" })
		if (done.Report != nil) != complete {
			t.Fatal("unexpected report for complete =", complete)
		}
		if _, e = m.Get("bob", done.ID, ""); !errors.Is(e, ErrNotFound) {
			t.Fatal("non-owner saw report")
		}
		if e = m.Cancel("alice", start.ID); e != nil {
			t.Fatal(e)
		}
		cancelled, _ := m.Get("alice", start.ID, "")
		m.mu.Lock()
		held := m.used
		m.mu.Unlock()
		if cancelled.Report != nil || held != 0 {
			t.Fatal("cancelled report was retained")
		}
		m.Close()
	}
}
