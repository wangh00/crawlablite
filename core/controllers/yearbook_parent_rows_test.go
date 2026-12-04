package controllers

import (
	"archive/zip"
	"bytes"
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

func TestYearbookSummaryParentWorkerHTTPAndPreview(t *testing.T) {
	python := os.Getenv("CRAWLABLITE_TEST_YEARBOOK_PYTHON")
	if python == "" {
		t.Skip("Set CRAWLABLITE_TEST_YEARBOOK_PYTHON to the isolated interpreter")
	}
	worker, _ := filepath.Abs("../../tools/yearbook/worker.py")
	t.Setenv("CRAWLABLITE_TOOLS_PYTHON", python)
	t.Setenv("CRAWLABLITE_YEARBOOK_WORKER", worker)
	var input bytes.Buffer
	z := zip.NewWriter(&input)
	parts := map[string]string{
		"[Content_Types].xml":        `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>`,
		"_rels/.rels":                `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`,
		"xl/workbook.xml":            `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="数据" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`,
		"xl/worksheets/sheet1.xml":   `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r="1"><c r="A1" t="inlineStr"><is><t>地区</t></is></c><c r="B1" t="inlineStr"><is><t>数量</t></is></c></row><row r="2"><c r="A2" t="inlineStr"><is><t>石家庄市</t></is></c><c r="B2" t="inlineStr"><is><t>999.00</t></is></c></row><row r="3"><c r="A3" t="inlineStr"><is><t xml:space="preserve">  长安区</t></is></c><c r="B3" t="inlineStr"><is><t>10.00</t></is></c></row><row r="4"><c r="A4" t="inlineStr"><is><t xml:space="preserve">  桥西区</t></is></c><c r="B4" t="inlineStr"><is><t>20.00</t></is></c></row><row r="5"><c r="A5" t="inlineStr"><is><t>独立市</t></is></c><c r="B5" t="inlineStr"><is><t>7.00</t></is></c></row></sheetData></worksheet>`,
	}
	for name, text := range parts {
		entry, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	m := yearbook.NewManager(yearbook.RunPython)
	defer m.Close()
	router := yearbookRouter(m)
	body, contentType := yearbookForm("single", strings.Repeat("e", 32), []string{"父级汇总.xlsx"}, [][]byte{input.Bytes()})
	w := yearbookRequest(router, "POST", "/tools/yearbook/jobs", "alice", body, contentType)
	if w.Code != 202 {
		t.Fatal(w.Code, w.Body.String())
	}
	var packet struct{ Data yearbook.View }
	if err := json.Unmarshal(w.Body.Bytes(), &packet); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(15 * time.Second); ; {
		view, err := m.Get(primitive.ObjectID{1}.Hex(), packet.Data.ID, "")
		if err != nil || view.Status == "failed" || time.Now().After(deadline) {
			t.Fatal("Summary worker failed", err, view.Error)
		}
		if view.Status == "finished" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	url := "/tools/yearbook/jobs/" + packet.Data.ID
	w = yearbookRequest(router, "GET", url+"/preview?file=0&sheet=0&page=1&page_size=50&column_page=1", "alice", nil, "")
	var preview struct{ Data yearbook.PreviewResult }
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &preview) != nil || preview.Data.TotalRows != 4 || preview.Data.TotalColumns != 2 || len(preview.Data.Rows) != 4 {
		t.Fatal(w.Code, w.Body.String())
	}
	expected := [][]string{{"石家庄市", "999.00"}, {"石家庄市 → 长安区", "10.00"}, {"石家庄市 → 桥西区", "20.00"}, {"独立市", "7.00"}}
	for i, row := range preview.Data.Rows {
		if len(row.Cells) != 2 || row.Cells[0] != expected[i][0] || row.Cells[1] != expected[i][1] {
			t.Fatal("Summary/child values or lineage changed", row)
		}
	}
	w = yearbookRequest(router, "GET", url+"/download", "alice", nil, "")
	book, err := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
	if w.Code != 200 || err != nil {
		t.Fatal("Invalid summary download", err)
	}
	found := false
	for _, entry := range book.File {
		if entry.Name == "xl/worksheets/sheet1.xml" {
			r, _ := entry.Open()
			text, _ := io.ReadAll(r)
			r.Close()
			found = bytes.Contains(text, []byte("999.00")) && bytes.Contains(text, []byte("石家庄市 → 长安区"))
		}
	}
	if !found {
		t.Fatal("Downloaded workbook lost the original summary or parent path")
	}
}
