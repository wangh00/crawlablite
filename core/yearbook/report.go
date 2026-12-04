package yearbook

import "encoding/json"

// Report metadata is kept within the job's existing in-memory lifetime.
const maxReportHeld = 1 << 20
const maxReportRecords = 1500 // 500 uploaded items + at most 1000 archive entries.

type FileLocation struct {
	Sheet string `json:"sheet"`
	Cell  string `json:"cell,omitempty"`
}

type FileResult struct {
	Source    string         `json:"source"`
	Status    string         `json:"status"`
	Code      string         `json:"code,omitempty"`
	Message   string         `json:"message,omitempty"`
	Locations []FileLocation `json:"locations,omitempty"`
}

type Report struct {
	Items     []FileResult `json:"items"`
	Success   int          `json:"success"`
	Review    int          `json:"review"`
	Failed    int          `json:"failed"`
	Truncated bool         `json:"truncated,omitempty"`
	held      int
}

func (r *Report) total() int { return r.Success + r.Review + r.Failed }

func (r *Report) add(item FileResult) {
	if r.total() >= maxReportRecords {
		r.Truncated = true
		return
	}
	switch item.Status {
	case "success":
		r.Success++
	case "review":
		r.Review++
	case "failed":
		r.Failed++
	default:
		return
	}
	// Allow totals to stay exact even when the browser list exceeds its budget.
	// The worker sends issues before successful rows; the downloadable CSV is complete.
	encoded, _ := json.Marshal(item)
	cost := len(encoded) + 256 + 64*len(item.Locations)
	if r.held+cost > maxReportHeld {
		r.Truncated = true
		return
	}
	r.held += cost
	r.Items = append(r.Items, item)
}
