package controllers

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"crawlablite.local/core/constants"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/user"
	"crawlablite.local/core/yearbook"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ResponseRecorder has no socket. Only tests permit its unsupported deadline;
// real httptest servers still delegate to the actual HTTP connection.
type yearbookTestDeadlineWriter struct{ gin.ResponseWriter }

func (w *yearbookTestDeadlineWriter) SetReadDeadline(deadline time.Time) error {
	err := http.NewResponseController(w.ResponseWriter).SetReadDeadline(deadline)
	if errors.Is(err, http.ErrNotSupported) {
		return nil
	}
	return err
}

func yearbookRouter(m *yearbook.Manager, uploadTimeout ...time.Duration) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) { c.Writer = &yearbookTestDeadlineWriter{c.Writer} })
	g := r.Group("/", func(c *gin.Context) {
		if c.GetHeader("X-User") != "" {
			n := int64(1)
			if c.GetHeader("X-User") == "bob" {
				n = 2
			}
			c.Set(constants.UserContextKey, &models.UserV2{BaseModelV2: models.BaseModelV2[models.UserV2]{Id: primitive.ObjectID{byte(n)}}, Role: "normal"})
			if c.GetHeader("X-API") != "" {
				c.Set(user.AccessTokenContextKey, &models.TokenV2{Kind: "api", Scope: "full"})
			}
		}
		c.Next()
	}, PlatformMutationGuard())
	if len(uploadTimeout) == 0 {
		registerYearbookHandlers(g, m)
	} else {
		registerYearbookHandlersWithUploadTimeout(g, m, uploadTimeout[0])
	}
	return r
}
func yearbookForm(mode, id string, paths []string, files [][]byte) (*bytes.Buffer, string) {
	b := &bytes.Buffer{}
	w := multipart.NewWriter(b)
	metadata, _ := json.Marshal(map[string]any{"mode": mode, "numbered": true, "request_id": id, "paths": paths})
	w.WriteField("manifest", string(metadata))
	for i, data := range files {
		p, _ := w.CreateFormFile("files", fmt.Sprintf("input%d.xlsx", i))
		p.Write(data)
	}
	w.Close()
	return b, w.FormDataContentType()
}
func yearbookRequest(r http.Handler, method, url, owner string, body io.Reader, contentType string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, url, body)
	req.Header.Set("X-User", owner)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}
func TestYearbookHTTPIdentityUploadAndDownload(t *testing.T) {
	m := yearbook.NewManager(func(ctx context.Context, r yearbook.Request, emit func(yearbook.Progress)) (yearbook.RunOutput, error) {
		if r.Files[0].Name != "目录/中文.xlsx" || !bytes.HasPrefix(r.Files[0].Data, []byte("PK")) {
			return yearbook.RunOutput{}, fmt.Errorf("bad input")
		}
		emit(yearbook.Progress{Phase: "finished", Total: 1, Completed: 1, Success: 1})
		return yearbook.RunOutput{Data: []byte("PK\x03\x04fixture")}, nil
	})
	defer m.Close()
	router := yearbookRouter(m)
	if w := yearbookRequest(router, "GET", "/tools/yearbook", "", nil, ""); w.Code != 401 {
		t.Fatal("anonymous admitted", w.Code)
	}
	req := httptest.NewRequest("GET", "/tools/yearbook", nil)
	req.Header.Set("X-User", "alice")
	req.Header.Set("X-API", "yes")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != 403 {
		t.Fatal("API credential tool scope expanded")
	}
	data, ct := yearbookForm("single", strings.Repeat("a", 32), []string{"目录/中文.xlsx"}, [][]byte{[]byte("PK\x03\x04file")})
	w = yearbookRequest(router, "POST", "/tools/yearbook/jobs", "alice", data, ct)
	if w.Code != 202 {
		t.Fatal(w.Code, w.Body.String())
	}
	var packet struct {
		Data yearbook.View `json:"data"`
	}
	json.Unmarshal(w.Body.Bytes(), &packet)
	id := packet.Data.ID
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		v, _ := m.Get(primitive.ObjectID{1}.Hex(), id, "")
		if v.Status == "finished" {
			break
		}
		time.Sleep(time.Millisecond)
	}
	for _, url := range []string{"/tools/yearbook/jobs/" + id, "/tools/yearbook/jobs/" + id + "/download"} {
		if got := yearbookRequest(router, "GET", url, "bob", nil, ""); got.Code != 404 {
			t.Fatal("cross-user leak", url, got.Code)
		}
	}
	if got := yearbookRequest(router, "GET", "/tools/yearbook/jobs/"+id+"/preview", "bob", nil, ""); got.Code != 404 {
		t.Fatal("cross-user preview", got.Code)
	}
	apiReq := httptest.NewRequest("GET", "/tools/yearbook/jobs/"+id+"/preview", nil)
	apiReq.Header.Set("X-User", "alice")
	apiReq.Header.Set("X-API", "yes")
	apiRes := httptest.NewRecorder()
	router.ServeHTTP(apiRes, apiReq)
	if apiRes.Code != 403 {
		t.Fatal("API token gained preview scope", apiRes.Code)
	}
	w = yearbookRequest(router, "GET", "/tools/yearbook/jobs/"+id+"/download", "alice", nil, "")
	if w.Code != 200 || w.Body.String() != "PK\x03\x04fixture" || w.Header().Get("Cache-Control") != "no-store" || !strings.Contains(w.Header().Get("Content-Type"), "spreadsheetml") {
		t.Fatal("bad download", w.Code, w.Header())
	}
	if w = yearbookRequest(router, "DELETE", "/tools/yearbook/jobs/"+id, "alice", nil, ""); w.Code != 200 {
		t.Fatal(w.Code)
	}
	if w = yearbookRequest(router, "GET", "/tools/yearbook/jobs/"+id+"/download", "alice", nil, ""); w.Code != 409 {
		t.Fatal("cleared output still accessible")
	}
}
func TestYearbookHTTPRejectsMalformedInputsWithoutTempFiles(t *testing.T) {
	m := yearbook.NewManager(func(ctx context.Context, r yearbook.Request, emit func(yearbook.Progress)) (yearbook.RunOutput, error) {
		return yearbook.RunOutput{}, nil
	})
	defer m.Close()
	router := yearbookRouter(m)
	for _, name := range []string{"../secret.xlsx", "/root/file.xlsx", "C:/file.xlsx", "dir\\file.xlsx", "a//b.xlsx"} {
		body, ct := yearbookForm("single", strings.Repeat("a", 32), []string{name}, [][]byte{[]byte("PKfile")})
		w := yearbookRequest(router, "POST", "/tools/yearbook/jobs", "alice", body, ct)
		if w.Code != 400 {
			t.Fatal(name, w.Code)
		}
	}
	for _, name := range []string{"fake.xls", "fake.xlsx", "data.csv"} {
		body, ct := yearbookForm("single", strings.Repeat("a", 32), []string{name}, [][]byte{[]byte("HTML")})
		if w := yearbookRequest(router, "POST", "/tools/yearbook/jobs", "alice", body, ct); w.Code != 415 {
			t.Fatal("fake accepted", name, w.Code)
		}
	}
	body, ct := yearbookForm("single", strings.Repeat("a", 32), []string{"one.xlsx", "two.xlsx"}, [][]byte{[]byte("PK1"), []byte("PK2")})
	if w := yearbookRequest(router, "POST", "/tools/yearbook/jobs", "alice", body, ct); w.Code != 400 {
		t.Fatal("multiple single files accepted")
	}
	for _, path := range []string{"a/b.xlsx", "年鉴/2020/表格.xlsx"} {
		if !yearbookSafePath(path) {
			t.Fatal("valid folder path rejected")
		}
	}
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv("TEMP", tmp)
	body, ct = yearbookForm("batch", strings.Repeat("b", 32), []string{"input.xlsx"}, [][]byte{[]byte("PKinput")})
	req := httptest.NewRequest("POST", "/tools/yearbook/jobs", body)
	req.Header.Set("X-User", "alice")
	req.Header.Set("Content-Type", ct)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	entries, _ := os.ReadDir(tmp)
	if len(entries) != 0 {
		t.Fatal("upload spilled to disk")
	}
	if req.MultipartForm != nil && len(req.MultipartForm.File) > 0 {
		t.Fatal("ParseMultipartForm was used")
	}
}

func TestYearbookDisconnectedUploadDoesNotCreateJob(t *testing.T) {
	m := yearbook.NewManager(func(ctx context.Context, r yearbook.Request, emit func(yearbook.Progress)) (yearbook.RunOutput, error) {
		t.Error("disconnected upload started worker")
		return yearbook.RunOutput{}, nil
	})
	defer m.Close()
	id := strings.Repeat("d", 32)
	body, ct := yearbookForm("single", id, []string{"input.xlsx"}, [][]byte{[]byte("PKinput")})
	req := httptest.NewRequest("POST", "/tools/yearbook/jobs", body)
	ctx, cancel := context.WithCancel(req.Context())
	cancel()
	req = req.WithContext(ctx)
	req.Header.Set("X-User", "alice")
	req.Header.Set("Content-Type", ct)
	yearbookRouter(m).ServeHTTP(httptest.NewRecorder(), req)
	if _, err := m.Get(primitive.ObjectID{1}.Hex(), "", id); err == nil {
		t.Fatal("disconnected upload created a job")
	}
}

func yearbookSyntheticBook(t *testing.T, sheetData string) []byte {
	t.Helper()
	var source bytes.Buffer
	z := zip.NewWriter(&source)
	resources := map[string]string{
		"[Content_Types].xml":        `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>`,
		"_rels/.rels":                `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`,
		"xl/workbook.xml":            `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="数据" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`,
		"xl/worksheets/sheet1.xml":   `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">` + sheetData + `</worksheet>`,
	}
	for n, data := range resources {
		f, e := z.Create(n)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = f.Write([]byte(data)); e != nil {
			t.Fatal(e)
		}
	}
	if e := z.Close(); e != nil {
		t.Fatal(e)
	}
	return source.Bytes()
}

func TestYearbookRealWorkerHTTPEndToEnd(t *testing.T) {
	python := os.Getenv("CRAWLABLITE_TEST_YEARBOOK_PYTHON")
	if python == "" {
		t.Skip("Set CRAWLABLITE_TEST_YEARBOOK_PYTHON to the isolated test interpreter")
	}
	script, _ := filepath.Abs("../../tools/yearbook/worker.py")
	t.Setenv("CRAWLABLITE_TOOLS_PYTHON", python)
	t.Setenv("CRAWLABLITE_YEARBOOK_WORKER", script)
	source := yearbookSyntheticBook(t, `<sheetData><row r="1"><c r="A1" t="inlineStr"><is><t>指标</t></is></c><c r="B1" t="inlineStr"><is><t>数量</t></is></c></row><row r="3"><c r="A3" t="inlineStr"><is><t>甲</t></is></c><c r="B3"><v>0</v></c></row></sheetData>`)
	m := yearbook.NewManager(yearbook.RunPython)
	defer m.Close()
	router := yearbookRouter(m)
	body, ct := yearbookForm("single", strings.Repeat("c", 32), []string{"样例.xlsx"}, [][]byte{source})
	w := yearbookRequest(router, "POST", "/tools/yearbook/jobs", "alice", body, ct)
	if w.Code != 202 {
		t.Fatal(w.Code, w.Body.String())
	}
	var packet struct{ Data yearbook.View }
	json.Unmarshal(w.Body.Bytes(), &packet)
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		v, _ := m.Get(primitive.ObjectID{1}.Hex(), packet.Data.ID, "")
		if v.Status == "failed" {
			t.Fatal(v.Error)
		}
		if v.Status == "finished" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	w = yearbookRequest(router, "GET", "/tools/yearbook/jobs/"+packet.Data.ID+"/download", "alice", nil, "")
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	out, e := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
	if e != nil {
		t.Fatal(e)
	}
	for _, entry := range out.File {
		if entry.Name == "xl/worksheets/sheet1.xml" {
			f, _ := entry.Open()
			data, _ := io.ReadAll(f)
			f.Close()
			if !bytes.Contains(data, []byte("甲")) || !bytes.Contains(data, []byte("<v>0</v>")) {
				t.Fatal("values lost")
			}
		}
	}
	for _, suffix := range []string{"/preview", "/preview?file=0&sheet=0&page=1&page_size=50&column_page=1"} {
		w = yearbookRequest(router, "GET", "/tools/yearbook/jobs/"+packet.Data.ID+suffix, "alice", nil, "")
		if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("preview failed", w.Code, w.Body.String())
		}
		if strings.Contains(suffix, "file=") && !strings.Contains(w.Body.String(), "甲") {
			t.Fatal("preview lost actual exported values", w.Body.String())
		}
	}
	for _, query := range []string{"?file=../secret", "?file=0&file=1", "?file=0&page=0", "?file=0&sheet=99", "?path=/root/secret", "?file=0&page_size=10000"} {
		w = yearbookRequest(router, "GET", "/tools/yearbook/jobs/"+packet.Data.ID+"/preview"+query, "alice", nil, "")
		if w.Code != 400 {
			t.Fatal("invalid preview parameter accepted", query, w.Code, w.Body.String())
		}
	}
}
