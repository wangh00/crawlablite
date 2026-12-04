package controllers

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"crawlablite.local/core/yearbook"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestYearbookContinuationWorkerHTTPEndToEnd(t *testing.T) {
	python := os.Getenv("CRAWLABLITE_TEST_YEARBOOK_PYTHON")
	if python == "" {
		t.Skip("Set CRAWLABLITE_TEST_YEARBOOK_PYTHON to the isolated interpreter")
	}
	script, _ := filepath.Abs("../../tools/yearbook/worker.py")
	t.Setenv("CRAWLABLITE_TOOLS_PYTHON", python)
	t.Setenv("CRAWLABLITE_YEARBOOK_WORKER", script)
	dir := os.Getenv("CRAWLABLITE_TEST_YEARBOOK_CONTINUATIONS_DIR")
	if dir == "" {
		dir, _ = filepath.Abs("../../artifacts/yearbook-continuations-analysis-20261118")
	}
	manifest, err := os.ReadFile("../../tools/fixtures/yearbook-continuations.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures []struct {
		Name, SHA256     string
		Records, Columns int
	}
	if err = json.Unmarshal(manifest, &fixtures); err != nil {
		t.Fatal(err)
	}
	for index, fixture := range fixtures {
		t.Run(fixture.Name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(dir, fixture.Name))
			if os.IsNotExist(err) {
				data, err = os.ReadFile(filepath.Join(dir, "mixed-layout-0446", fixture.Name))
			}
			if os.IsNotExist(err) {
				t.Skip("Continuation fixture unavailable")
			}
			if err != nil {
				t.Fatal(err)
			}
			hash := sha256.Sum256(data)
			if hex.EncodeToString(hash[:]) != fixture.SHA256 {
				t.Fatal("Continuation fixture changed")
			}
			m := yearbook.NewManager(yearbook.RunPython)
			defer m.Close()
			router := yearbookRouter(m)
			body, ct := yearbookForm("single", strings.Repeat("c", 32), []string{"renamed.xls"}, [][]byte{data})
			w := yearbookRequest(router, "POST", "/tools/yearbook/jobs", "alice", body, ct)
			if w.Code != 202 {
				t.Fatal(w.Code, w.Body.String())
			}
			var packet struct{ Data yearbook.View }
			if err := json.Unmarshal(w.Body.Bytes(), &packet); err != nil {
				t.Fatal(err)
			}
			deadline := time.Now().Add(20 * time.Second)
			for {
				view, _ := m.Get(primitive.ObjectID{1}.Hex(), packet.Data.ID, "")
				if view.Status == "failed" || time.Now().After(deadline) {
					t.Fatal("Continuation worker did not complete", view.Error)
				}
				if view.Status == "finished" {
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
			url := "/tools/yearbook/jobs/" + packet.Data.ID
			w = yearbookRequest(router, "GET", url+"/preview?file=0&sheet=0&page=1&page_size=50&column_page=1", "alice", nil, "")
			var preview struct{ Data yearbook.PreviewResult }
			if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &preview) != nil || preview.Data.TotalRows != fixture.Records || preview.Data.TotalColumns != fixture.Columns {
				t.Fatal("Actual continuation preview differs", w.Code, w.Body.String())
			}
			if fixture.Columns > 50 {
				w = yearbookRequest(router, "GET", url+"/preview?file=0&sheet=0&page=1&page_size=50&column_page=2", "alice", nil, "")
				if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &preview) != nil || len(preview.Data.Columns) != fixture.Columns-50 {
					t.Fatal("Wide continuation preview failed", w.Body.String())
				}
			}
			w = yearbookRequest(router, "GET", url+"/download", "alice", nil, "")
			book, err := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
			if w.Code != 200 || err != nil {
				t.Fatal("Invalid continuation export", err)
			}
			if index == 3 {
				found := false
				for _, entry := range book.File {
					if entry.Name == "xl/worksheets/sheet2.xml" {
						r, _ := entry.Open()
						text, _ := io.ReadAll(r)
						r.Close()
						found = bytes.Contains(text, []byte("临津县")) && bytes.Contains(text, []byte("BN73"))
					}
				}
				if !found {
					t.Fatal("Original conflicting name was not retained in the visible audit sheet")
				}
			}
		})
	}
}
