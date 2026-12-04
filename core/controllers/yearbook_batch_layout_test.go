package controllers

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"crawlablite.local/core/yearbook"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestYearbookRealWorkerConditionalBatchFoldersAndPreview(t *testing.T) {
	python, source := os.Getenv("CRAWLABLITE_TEST_YEARBOOK_PYTHON"), os.Getenv("CRAWLABLITE_TEST_YEARBOOK_XLS")
	if python == "" || source == "" {
		t.Skip("Set isolated Python and encrypted XLS fixture paths")
	}
	good, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	worker, _ := filepath.Abs("../../tools/yearbook/worker.py")
	t.Setenv("CRAWLABLITE_TOOLS_PYTHON", python)
	t.Setenv("CRAWLABLITE_YEARBOOK_WORKER", worker)
	for _, test := range []struct {
		name, status string
		paths        []string
		files        [][]byte
		previewCount int
		outputs      []string
		original     string
	}{
		{"all-success", "finished", []string{"2024/good.xls"}, [][]byte{good}, 1, []string{"解析结果/2024/good.xlsx"}, ""},
		{"partial", "partial", []string{"2024/good.xls", "2024/bad.xlsx"}, [][]byte{good, []byte("broken original")}, 1,
			[]string{"解析结果/2024/成功/good.xlsx"}, "解析结果/2024/失败/bad.xlsx"},
		{"all-failed", "failed", []string{"2024/bad.xlsx"}, [][]byte{[]byte("broken original")}, 0, nil, "解析结果/2024/失败/bad.xlsx"},
		{"mixed-directories", "partial", []string{"A/good.xls", "A/bad.xlsx", "B/good.xls", "A/child/good.xls"},
			[][]byte{good, []byte("broken original"), good, good}, 3,
			[]string{"解析结果/A/成功/good.xlsx", "解析结果/B/good.xlsx", "解析结果/A/child/good.xlsx"}, "解析结果/A/失败/bad.xlsx"},
	} {
		t.Run(test.name, func(t *testing.T) {
			m := yearbook.NewManager(yearbook.RunPython)
			defer m.Close()
			router := yearbookRouter(m)
			body, contentType := yearbookForm("batch", strings.Repeat("f", 32), test.paths, test.files)
			w := yearbookRequest(router, "POST", "/tools/yearbook/jobs", "alice", body, contentType)
			if w.Code != 202 {
				t.Fatal(w.Code, w.Body.String())
			}
			var packet struct{ Data yearbook.View }
			if err := json.Unmarshal(w.Body.Bytes(), &packet); err != nil {
				t.Fatal(err)
			}
			var view yearbook.View
			for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); {
				view, err = m.Get(primitive.ObjectID{1}.Hex(), packet.Data.ID, "")
				if err != nil {
					t.Fatal(err)
				}
				if view.Status != "queued" && view.Status != "running" {
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
			if view.Status != test.status || view.Size == 0 {
				t.Fatal("Wrong batch outcome or missing downloadable report", view)
			}
			url := "/tools/yearbook/jobs/" + packet.Data.ID
			w = yearbookRequest(router, "GET", url+"/download", "alice", nil, "")
			if w.Code != 200 {
				t.Fatal(w.Code, w.Body.String())
			}
			z, err := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
			if err != nil {
				t.Fatal(err)
			}
			entries := map[string][]byte{}
			for _, entry := range z.File {
				stream, err := entry.Open()
				if err != nil {
					t.Fatal(err)
				}
				entries[entry.Name], err = io.ReadAll(stream)
				stream.Close()
				if err != nil {
					t.Fatal(err)
				}
			}
			for _, name := range test.outputs {
				if entries[name] == nil {
					t.Fatal("Original directories changed", name)
				}
			}
			if test.original != "" && !bytes.Equal(entries[test.original], []byte("broken original")) {
				t.Fatal("Missing failed original", test.original)
			}
			csvCount := 0
			for name := range entries {
				if strings.HasSuffix(name, ".csv") {
					csvCount++
				}
			}
			report := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(entries["解析结果/处理清单.csv"]), "\ufeff")))
			rows, err := report.ReadAll()
			if err != nil || csvCount != 1 || len(rows) != len(test.paths)+1 {
				t.Fatal("Expected one combined success/failure report", csvCount, rows, err)
			}
			if entries["解析结果/成功/"] != nil || entries["解析结果/失败/"] != nil {
				t.Fatal("Classification was incorrectly added before the original directories")
			}
			w = yearbookRequest(router, "GET", url+"/preview", "alice", nil, "")
			var preview struct{ Data yearbook.PreviewResult }
			if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &preview) != nil || len(preview.Data.Files) != test.previewCount {
				t.Fatal("Failed originals leaked into preview", w.Code, w.Body.String())
			}
		})
	}
}

func TestYearbookMixedBatchFileReport(t *testing.T) {
	python := os.Getenv("CRAWLABLITE_TEST_YEARBOOK_PYTHON")
	if python == "" {
		t.Skip("Set isolated CRAWLABLITE_TEST_YEARBOOK_PYTHON")
	}
	worker, _ := filepath.Abs("../../tools/yearbook/worker.py")
	t.Setenv("CRAWLABLITE_TOOLS_PYTHON", python)
	t.Setenv("CRAWLABLITE_YEARBOOK_WORKER", worker)
	sheetData := `<sheetData><row r="1"><c r="A1" t="inlineStr"><is><t>UNIT</t></is></c></row><row r="2"><c r="A2" t="inlineStr"><is><t>地区</t></is></c><c r="B2" t="inlineStr"><is><t>数量</t></is></c></row><row r="4"><c r="A4" t="inlineStr"><is><t>甲</t></is></c><c r="B4"><v>10</v></c></row></sheetData>`
	good := yearbookSyntheticBook(t, strings.Replace(sheetData, "UNIT", "单位：个", 1))
	unclear := yearbookSyntheticBook(t, strings.Replace(sheetData, "UNIT", "(unit)", 1))
	paths := []string{"年鉴/普通.xlsx", "年鉴/待核对.xlsx", "年鉴/损坏.xlsx"}
	inputs := [][]byte{good, unclear, []byte("not a workbook")}
	success := 1
	if path := os.Getenv("CRAWLABLITE_TEST_YEARBOOK_XLS"); path != "" {
		encrypted, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		paths = append(paths, "年鉴/默认密码.xls")
		inputs = append(inputs, encrypted)
		success++
	}
	m := yearbook.NewManager(yearbook.RunPython)
	defer m.Close()
	router := yearbookRouter(m)
	body, contentType := yearbookForm("batch", strings.Repeat("1", 32), paths, inputs)
	req := yearbookRequest(router, "POST", "/tools/yearbook/jobs", "alice", body, contentType)
	var reply struct{ Data yearbook.View }
	if req.Code != 202 || json.Unmarshal(req.Body.Bytes(), &reply) != nil || reply.Data.Report != nil {
		t.Fatal("must start without report", req.Code, req.Body.String())
	}
	jobURL := "/tools/yearbook/jobs/" + reply.Data.ID
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); {
		response := yearbookRequest(router, "GET", jobURL, "alice", nil, "")
		if response.Code != 200 || response.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(response.Code, response.Body.String())
		}
		reply.Data = yearbook.View{}
		if err := json.Unmarshal(response.Body.Bytes(), &reply); err != nil {
			t.Fatal(err)
		}
		if reply.Data.Status != "queued" && reply.Data.Status != "running" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	view, report := reply.Data, reply.Data.Report
	if view.Status != "partial" || view.Progress.Failed != 2 || view.Size == 0 || report == nil ||
		report.Review != 1 || report.Failed != 1 || report.Success != success || report.Truncated ||
		len(report.Items) != len(paths) {
		t.Fatalf("incorrect mixed batch status or counts: %+v / %+v", view, report)
	}
	got := map[string]yearbook.FileResult{}
	for _, item := range report.Items {
		got[item.Source] = item
	}
	review := got[paths[1]]
	if review.Status != "review" || review.Code != "unspecified_unit" ||
		len(review.Locations) != 1 || review.Locations[0].Sheet != "数据" || review.Locations[0].Cell != "A1" ||
		got[paths[0]].Status != "success" || got[paths[2]].Status != "failed" {
		t.Fatalf("wrong per-file report: %+v", got)
	}
	if success == 2 && got[paths[3]].Status != "success" {
		t.Fatal("default-password XLS not reported as successful")
	}
	if response := yearbookRequest(router, "GET", jobURL, "bob", nil, ""); response.Code != 404 ||
		strings.Contains(response.Body.String(), paths[1]) {
		t.Fatal("non-owner must not see report", response.Code)
	}
	preview := yearbookRequest(router, "GET", jobURL+"/preview", "alice", nil, "")
	var previewReply struct{ Data yearbook.PreviewResult }
	if preview.Code != 200 || json.Unmarshal(preview.Body.Bytes(), &previewReply) != nil || len(previewReply.Data.Files) != success {
		t.Fatal("preview must only list successful results", preview.Code, preview.Body.String())
	}
	download := yearbookRequest(router, "GET", jobURL+"/download", "alice", nil, "")
	archive, err := zip.NewReader(bytes.NewReader(download.Body.Bytes()), int64(download.Body.Len()))
	if download.Code != 200 || err != nil {
		t.Fatal("partial results and original report must still download", download.Code, err)
	}
	original, err := fs.ReadFile(archive, "解析结果/年鉴/失败/待核对.xlsx")
	if err != nil || !bytes.Equal(original, unclear) {
		t.Fatal("reviewed workbook should remain an unmodified original, not a successful export", err)
	}
	if _, err = fs.ReadFile(archive, "解析结果/处理清单.csv"); err != nil {
		t.Fatal("original CSV contract is missing", err)
	}
	t.Logf("confirmed %d success, 1 review, 1 failure alongside the unchanged downloadable format", success)
}
