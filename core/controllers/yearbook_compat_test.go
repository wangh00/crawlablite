package controllers

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"crawlablite.local/core/yearbook"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestYearbookEncryptedXLSHTTPDownloadAndPreview(t *testing.T) {
	python := os.Getenv("CRAWLABLITE_TEST_YEARBOOK_PYTHON")
	source := os.Getenv("CRAWLABLITE_TEST_YEARBOOK_XLS")
	if python == "" || source == "" {
		t.Skip("Set isolated CRAWLABLITE_TEST_YEARBOOK_PYTHON and CRAWLABLITE_TEST_YEARBOOK_XLS")
	}
	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(data)) != "a27812fd42090ee7ed2820b759e33fdb0f9cfa3f383945112c19bde4f81fef13" {
		t.Fatal("Encrypted fixture changed; revalidate rather than guessing its expected content")
	}
	worker, _ := filepath.Abs("../../tools/yearbook/worker.py")
	t.Setenv("CRAWLABLITE_TOOLS_PYTHON", python)
	t.Setenv("CRAWLABLITE_YEARBOOK_WORKER", worker)
	m := yearbook.NewManager(yearbook.RunPython)
	defer m.Close()
	router := yearbookRouter(m)
	body, contentType := yearbookForm("single", strings.Repeat("e", 32), []string{filepath.Base(source)}, [][]byte{data})
	w := yearbookRequest(router, "POST", "/tools/yearbook/jobs", "alice", body, contentType)
	if w.Code != 202 {
		t.Fatal(w.Code, w.Body.String())
	}
	var created struct{ Data yearbook.View }
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	finished := false
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); {
		view, err := m.Get(primitive.ObjectID{1}.Hex(), created.Data.ID, "")
		if err != nil || view.Status == "failed" {
			t.Fatal(err, view.Error)
		}
		if view.Status == "finished" {
			finished = true
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !finished {
		t.Fatal("Encrypted workbook conversion did not finish")
	}
	url := "/tools/yearbook/jobs/" + created.Data.ID
	download := yearbookRequest(router, "GET", url+"/download", "alice", nil, "")
	if download.Code != 200 || !bytes.HasPrefix(download.Body.Bytes(), []byte("PK")) {
		t.Fatal("XLSX download failed", download.Code, download.Body.String())
	}
	w = yearbookRequest(router, "GET", url+"/preview?file=0&sheet=0&page=1&page_size=50&column_page=1", "alice", nil, "")
	var preview struct{ Data yearbook.PreviewResult }
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if err := json.Unmarshal(w.Body.Bytes(), &preview); err != nil {
		t.Fatal(err)
	}
	p := preview.Data
	if len(p.Sheets) != 1 || p.Sheets[0].Name != "1" || p.TotalRows != 32 || p.TotalColumns != 12 {
		t.Fatal("Hidden marker or dimensions incorrect", p)
	}
	if len(p.Rows) != 32 || len(p.Columns) != 12 || p.Rows[0].Cells[2] != "33570060" {
		t.Fatal("Numeric text lost in actual download preview", p)
	}
	if !strings.Contains(p.Columns[3].Header, " → ") || !strings.HasSuffix(p.Columns[3].Header, "(个)") || !strings.Contains(p.Columns[5].Header, "Share- holding") {
		t.Fatal("Hierarchy, source hyphen or units changed", p.Columns)
	}
	after := yearbookRequest(router, "GET", url+"/download", "alice", nil, "")
	if after.Code != 200 || !bytes.Equal(download.Body.Bytes(), after.Body.Bytes()) {
		t.Fatal("Preview mutated exported workbook")
	}
	t.Log("Encrypted XLS -> HTTP upload -> real Python worker -> XLSX download -> exact 12-column, 32-row preview passed")
}
