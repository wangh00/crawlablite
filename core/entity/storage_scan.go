package entity

import "time"

// StorageScanReport is advisory; it never selects or changes the actual result sink.
type StorageScanReport struct {
	Version      int                  `json:"version" bson:"version"`
	Status       string               `json:"status" bson:"status"`
	Libraries    []string             `json:"libraries" bson:"libraries"`
	Findings     []StorageScanFinding `json:"findings" bson:"findings"`
	Warnings     []string             `json:"warnings" bson:"warnings"`
	Partial      bool                 `json:"partial" bson:"partial"`
	ScannedFiles int                  `json:"scanned_files" bson:"scanned_files"`
	SkippedFiles int                  `json:"skipped_files" bson:"skipped_files"`
	ScannedAt    time.Time            `json:"scanned_ts" bson:"scanned_ts"`
	Stale        bool                 `json:"stale" bson:"stale"`
}

type StorageScanFinding struct {
	Path      string `json:"path" bson:"path"`
	Line      int    `json:"line" bson:"line"`
	Kind      string `json:"kind" bson:"kind"`
	Library   string `json:"library" bson:"library"`
	Operation string `json:"operation" bson:"operation"`
}
