package yearbook

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func previewTestWorkbook(t *testing.T, rows, cols int) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	resources := map[string]string{
		"xl/workbook.xml":            `<workbook xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="主表" r:id="rId1"/><sheet name="附表" r:id="rId2"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships><Relationship Id="rId1" Target="worksheets/sheet1.xml"/><Relationship Id="rId2" Target="worksheets/sheet2.xml"/></Relationships>`,
	}
	text := func(v string) string { var x bytes.Buffer; xml.EscapeText(&x, []byte(v)); return x.String() }
	for sheet := 1; sheet <= 2; sheet++ {
		rc, cc := rows, cols
		if sheet == 2 {
			rc, cc = 2, 2
		}
		var body strings.Builder
		fmt.Fprintf(&body, `<worksheet><dimension ref="A1:%s%d"/><sheetData><row r="1">`, previewLetter(cc), rc+1)
		for c := 1; c <= cc; c++ {
			name := "字段" + strconv.Itoa(c)
			if c <= 2 {
				name = "人数(人)"
			}
			fmt.Fprintf(&body, `<c r="%s1" t="inlineStr"><is><t>%s</t></is></c>`, previewLetter(c), name)
		}
		body.WriteString(`</row>`)
		for r := 1; r <= rc; r++ {
			fmt.Fprintf(&body, `<row r="%d">`, r+1)
			for c := 1; c <= cc; c++ {
				ref := fmt.Sprintf("%s%d", previewLetter(c), r+1)
				if r == 1 && c == 2 {
					fmt.Fprintf(&body, `<c r="%s"><v>0</v></c>`, ref)
					continue
				}
				if r == 1 && c == 4 {
					fmt.Fprintf(&body, `<c r="%s" t="b"><v>0</v></c>`, ref)
					continue
				}
				if r == 1 && c == 5 {
					fmt.Fprintf(&body, `<c r="%s"/>`, ref)
					continue
				}
				value := fmt.Sprintf("r%dc%d", r, c)
				if r == 1 && c == 1 {
					value = `<img src=x onerror=alert(1)>`
				}
				if r == 1 && c == 3 {
					value = "=1+1"
				}
				fmt.Fprintf(&body, `<c r="%s" t="inlineStr"><is><t>%s</t></is></c>`, ref, text(value))
			}
			body.WriteString(`</row>`)
		}
		body.WriteString(`</sheetData></worksheet>`)
		resources[fmt.Sprintf("xl/worksheets/sheet%d.xml", sheet)] = body.String()
	}
	for name, value := range resources {
		f, e := z.Create(name)
		if e != nil {
			t.Fatal(e)
		}
		f.Write([]byte(value))
	}
	if e := z.Close(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func previewManager(t *testing.T, data []byte, mode string) (*Manager, View) {
	t.Helper()
	m := NewManager(func(ctx context.Context, r Request, emit func(Progress)) (RunOutput, error) {
		emit(Progress{Phase: "finished", Total: 1, Completed: 1, Success: 1})
		return RunOutput{Data: data}, nil
	})
	t.Cleanup(m.Close)
	req := request(1)
	req.Mode = mode
	v, e := m.Submit("alice", req)
	if e != nil {
		t.Fatal(e)
	}
	v = waitJob(t, m, "alice", v.ID, func(v View) bool { return v.Status == "finished" })
	return m, v
}
func TestYearbookPreviewSingleSheetsRowsColumnsAndExactValues(t *testing.T) {
	data := previewTestWorkbook(t, 125, 55)
	m, v := previewManager(t, data, "single")
	ctx := context.Background()
	listed, e := m.Preview(ctx, "alice", v.ID, PreviewRequest{})
	if e != nil || len(listed.Files) != 1 {
		t.Fatal(listed, e)
	}
	file := 0
	q := PreviewRequest{File: &file, Page: 1, PageSize: 50, ColumnPage: 1}
	p, e := m.Preview(ctx, "alice", v.ID, q)
	if e != nil {
		t.Fatal(e)
	}
	if len(p.Sheets) != 2 || p.Sheets[0].Name != "主表" || p.TotalRows != 125 || p.TotalColumns != 55 || len(p.Rows) != 50 || len(p.Columns) != 50 {
		t.Fatal("metadata or pagination changed", p)
	}
	if p.Columns[0].Header != "人数(人)" || p.Columns[1].Header != "人数(人)" {
		t.Fatal("duplicate headers were renamed")
	}
	want := []string{`<img src=x onerror=alert(1)>`, "0", "=1+1", "FALSE", ""}
	for i, s := range want {
		if p.Rows[0].Cells[i] != s {
			t.Fatal(i, p.Rows[0].Cells)
		}
	}
	q.Page = 3
	q.ColumnPage = 2
	p, e = m.Preview(ctx, "alice", v.ID, q)
	if e != nil || len(p.Rows) != 25 || len(p.Columns) != 5 || p.Columns[0].Letter != "AY" || p.Columns[4].Letter != "BC" || p.Rows[0].Number != 102 || p.Rows[0].Cells[4] != "r101c55" {
		t.Fatal("last row/column page", p, e)
	}
	q.Sheet = 1
	q.Page = 1
	q.ColumnPage = 1
	p, e = m.Preview(ctx, "alice", v.ID, q)
	if e != nil || p.TotalRows != 2 || p.TotalColumns != 2 {
		t.Fatal("worksheet switch", p, e)
	}
	after, _, e := m.Download("alice", v.ID)
	if e != nil || !bytes.Equal(after, data) {
		t.Fatal("preview mutated download")
	}
}
func TestYearbookPreviewBatchOwnershipCancellationExpiryAndNoDisk(t *testing.T) {
	workbook := previewTestWorkbook(t, 3, 3)
	for _, method := range []uint16{zip.Store, zip.Deflate} {
		t.Run(fmt.Sprint(method), func(t *testing.T) {
			var b bytes.Buffer
			z := zip.NewWriter(&b)
			for _, name := range []string{"解析结果/2020/A.xlsx", "解析结果/2021/B.xlsx", "解析结果/处理清单.csv"} {
				f, e := z.CreateHeader(&zip.FileHeader{Name: name, Method: method})
				if e != nil {
					t.Fatal(e)
				}
				if strings.HasSuffix(name, "xlsx") {
					f.Write(workbook)
				} else {
					f.Write([]byte("report"))
				}
			}
			z.Close()
			m, v := previewManager(t, b.Bytes(), "batch")
			ctx := context.Background()
			p, e := m.Preview(ctx, "alice", v.ID, PreviewRequest{})
			if e != nil || len(p.Files) != 2 || p.Files[1].Name != "2021/B.xlsx" {
				t.Fatal(p, e)
			}
			tmp := t.TempDir()
			t.Setenv("TEMP", tmp)
			t.Setenv("TMPDIR", tmp)
			file := 1
			q := PreviewRequest{File: &file, Page: 1, PageSize: 50, ColumnPage: 1}
			p, e = m.Preview(ctx, "alice", v.ID, q)
			if e != nil || p.File.ID != 1 || p.TotalRows != 3 {
				t.Fatal(p, e)
			}
			if entries, _ := os.ReadDir(tmp); len(entries) != 0 {
				t.Fatal("preview wrote files")
			}
			for _, owner := range []string{"bob", "admin", ""} {
				if _, e = m.Preview(ctx, owner, v.ID, q); !errors.Is(e, ErrNotFound) {
					t.Fatal("cross-user preview", owner, e)
				}
			}
			cancelled, cancel := context.WithCancel(ctx)
			cancel()
			if _, e = m.Preview(cancelled, "alice", v.ID, q); e != nil && !errors.Is(e, context.Canceled) {
				t.Fatal(e)
			}
			m.mu.Lock()
			expired := time.Now().Add(-time.Second)
			m.jobs[v.ID].view.ExpiresAt = &expired
			m.mu.Unlock()
			if _, e = m.Preview(ctx, "alice", v.ID, q); !errors.Is(e, ErrNotFound) {
				t.Fatal("expired preview survived", e)
			}
		})
	}
}
func TestYearbookPreviewInvalidParametersDataAndTextBounds(t *testing.T) {
	if c, r, e := previewCoordinate("B75001"); e != nil || c != 2 || r != 75001 {
		t.Fatal("expanded panel row was rejected", c, r, e)
	}
	m, v := previewManager(t, previewTestWorkbook(t, 3, 3), "single")
	ctx := context.Background()
	file := 0
	for _, q := range []PreviewRequest{{File: &file, Page: 0, PageSize: 50, ColumnPage: 1}, {File: &file, Page: 2, PageSize: 50, ColumnPage: 1}, {File: &file, Sheet: 2, Page: 1, PageSize: 50, ColumnPage: 1}, {File: &file, Page: 1, PageSize: 101, ColumnPage: 1}, {File: &file, Page: 1, PageSize: 50, ColumnPage: 2}} {
		if _, e := m.Preview(ctx, "alice", v.ID, q); !errors.Is(e, ErrPreviewRequest) {
			t.Fatal(q, e)
		}
	}
	budget := 3000
	cut := false
	value := previewText(strings.Repeat("中", 1001), &budget, &cut)
	if !cut || len([]rune(value)) != 1001 || budget != 2000 {
		t.Fatal("Unicode text limit")
	}
	budget = 0
	cut = false
	if previewText("long", &budget, &cut) != "…" || !cut {
		t.Fatal("page text budget")
	}
	bad, bv := previewManager(t, []byte("PK\x03\x04broken"), "single")
	q := PreviewRequest{File: &file, Page: 1, PageSize: 50, ColumnPage: 1}
	if _, e := bad.Preview(ctx, "alice", bv.ID, q); !errors.Is(e, ErrPreviewData) {
		t.Fatal("corrupt result accepted", e)
	}
}

func TestYearbookPreviewConditionalBatchFoldersExcludeFailedOriginals(t *testing.T) {
	book := previewTestWorkbook(t, 2, 2)
	archive := func(names []string, comments map[string]string) []byte {
		var output bytes.Buffer
		z := zip.NewWriter(&output)
		for _, name := range names {
			entry, err := z.CreateHeader(&zip.FileHeader{Name: name, Comment: comments[name], Method: zip.Store})
			if err != nil {
				t.Fatal(err)
			}
			if strings.HasSuffix(name, ".xlsx") {
				entry.Write(book)
			}
		}
		if err := z.Close(); err != nil {
			t.Fatal(err)
		}
		return output.Bytes()
	}
	partial := archive([]string{"解析结果/A/成功/", "解析结果/A/失败/", "解析结果/A/成功/good.xlsx",
		"解析结果/A/失败/review.xlsx", "解析结果/B/good.xlsx", "解析结果/C/失败/original-folder.xlsx", "解析结果/处理清单.csv"},
		map[string]string{"解析结果/A/成功/good.xlsx": successEntryComment, "解析结果/A/失败/review.xlsx": originalEntryComment,
			"解析结果/B/good.xlsx": successEntryComment, "解析结果/C/失败/original-folder.xlsx": successEntryComment})
	files, err := previewFiles(partial, View{Mode: "batch", Progress: Progress{Success: 1, Failed: 1}})
	if err != nil || len(files) != 3 || files[0].Name != "A/成功/good.xlsx" || files[1].Name != "B/good.xlsx" || files[2].Name != "C/失败/original-folder.xlsx" {
		t.Fatal("Failed originals entered the preview list", files, err)
	}
	allFailed := archive([]string{"解析结果/A/成功/", "解析结果/A/失败/", "解析结果/A/失败/review.xlsx", "解析结果/处理清单.csv"},
		map[string]string{"解析结果/A/失败/review.xlsx": originalEntryComment})
	files, err = previewFiles(allFailed, View{Mode: "batch", Progress: Progress{Failed: 1}})
	if err != nil || len(files) != 0 {
		t.Fatal("All-failed report should have an empty preview list", files, err)
	}
	allSuccess := archive([]string{"解析结果/失败/original-folder.xlsx", "解析结果/处理清单.csv"}, nil)
	files, err = previewFiles(allSuccess, View{Mode: "batch", Progress: Progress{Success: 1}})
	if err != nil || len(files) != 1 || files[0].Name != "失败/original-folder.xlsx" {
		t.Fatal("A real source folder named 失败 was hidden", files, err)
	}
	files, err = previewFiles(allSuccess, View{Mode: "batch", Progress: Progress{Success: 1, Failed: 1}})
	if err != nil || len(files) != 1 {
		t.Fatal("Legacy partial results without entry metadata were rejected", files, err)
	}
	names := []string{"解析结果/处理清单.csv"}
	comments := map[string]string{}
	for index := 0; index < MaxFiles; index++ {
		base := fmt.Sprintf("解析结果/%d/", index)
		name := base + "失败/original.xlsx"
		names = append(names, base+"成功/", base+"失败/", name)
		comments[name] = originalEntryComment
	}
	if _, err = previewFiles(archive(names, comments), View{Mode: "batch", Progress: Progress{Failed: MaxFiles}}); err != nil {
		t.Fatal("Maximum supported originals and report entries rejected", err)
	}
}
