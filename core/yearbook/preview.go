package yearbook

// Preview reads only the immutable, already-exported XLSX/ZIP. It never reruns
// the parser, extracts files, evaluates formulas, or changes the download bytes.
import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"io"
	"path"
	"strconv"
	"strings"
	"unicode/utf8"
)

var ErrPreviewRequest = errors.New("无效的预览文件、工作表或页码")
var ErrPreviewData = errors.New("结果暂时无法预览，请重试或下载文件查看")
var previewSlots = make(chan struct{}, 1)

const previewColumnSize = 50
const previewXMLLimit = 128 << 20
const successEntryComment = "crawlablite-yearbook:success:v1"
const originalEntryComment = "crawlablite-yearbook:original:v1"

// Up to 500 payloads, two local category directories per bounded scan item,
// and one combined report. Scan/progress limits permit at most 1500 items.
const previewMaxBatchEntries = MaxFiles + 2*1500 + 1

// Horizontal panels can expand the number of output rows beyond source rows.
const previewMaxRows = 150001

type PreviewRequest struct {
	File                              *int
	Sheet, Page, PageSize, ColumnPage int
}
type PreviewFile struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Size uint64 `json:"size"`
}
type PreviewSheet struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Rows    int    `json:"rows"` // Data rows; exported header is Excel row 1.
	Columns int    `json:"columns"`
	entry   *zip.File
}
type PreviewColumn struct {
	Number int    `json:"number"`
	Letter string `json:"letter"`
	Header string `json:"header"`
}
type PreviewRow struct {
	Number int      `json:"number"`
	Cells  []string `json:"cells"`
}
type PreviewResult struct {
	Files          []PreviewFile   `json:"files,omitempty"`
	File           *PreviewFile    `json:"file,omitempty"`
	Sheets         []PreviewSheet  `json:"sheets,omitempty"`
	Sheet          int             `json:"sheet"`
	Page           int             `json:"page"`
	PageSize       int             `json:"page_size"`
	ColumnPage     int             `json:"column_page"`
	ColumnPageSize int             `json:"column_page_size"`
	Columns        []PreviewColumn `json:"columns,omitempty"`
	Rows           []PreviewRow    `json:"rows"`
	TotalRows      int             `json:"total_rows"`
	TotalColumns   int             `json:"total_columns"`
	Truncated      bool            `json:"truncated"`
}
type resultFile struct {
	PreviewFile
	entry *zip.File
}
type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(p)
}

func previewFiles(data []byte, view View) ([]resultFile, error) {
	if view.Mode == "single" {
		return []resultFile{{PreviewFile: PreviewFile{ID: 0, Name: view.Filename, Size: uint64(len(data))}}}, nil
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(z.File) > previewMaxBatchEntries {
		return nil, ErrPreviewData
	}
	files := make([]resultFile, 0)
	typed := false
	for _, f := range z.File {
		if f.Comment == successEntryComment || f.Comment == originalEntryComment {
			typed = true
			break
		}
	}
	for _, f := range z.File {
		if f.FileInfo().IsDir() || !strings.HasSuffix(strings.ToLower(f.Name), ".xlsx") {
			continue
		}
		// Entry metadata distinguishes outputs from originals without guessing
		// user directory names or adding a second manifest/report file.
		if typed && f.Comment != successEntryComment {
			continue
		}
		if f.UncompressedSize64 > MaxOutput || !utf8.ValidString(f.Name) {
			return nil, ErrPreviewData
		}
		files = append(files, resultFile{PreviewFile{ID: len(files), Name: strings.TrimPrefix(f.Name, "解析结果/"), Size: f.UncompressedSize64}, f})
	}
	return files, nil
}

func (m *Manager) Preview(ctx context.Context, owner, id string, q PreviewRequest) (PreviewResult, error) {
	var result PreviewResult
	if ctx.Err() != nil {
		return result, ctx.Err()
	}
	select {
	case previewSlots <- struct{}{}:
		defer func() { <-previewSlots }()
	case <-ctx.Done():
		return result, ctx.Err()
	}
	data, view, err := m.Download(owner, id)
	if err != nil {
		return result, err
	}
	files, err := previewFiles(data, view)
	if err != nil {
		return result, err
	}
	if q.File == nil {
		result.Files = make([]PreviewFile, 0, len(files))
		for _, f := range files {
			result.Files = append(result.Files, f.PreviewFile)
		}
		return result, nil
	}
	if *q.File < 0 || *q.File >= len(files) || q.Sheet < 0 || q.Sheet >= 64 || q.Page < 1 || q.Page > previewMaxRows || q.PageSize < 1 || q.PageSize > 100 || q.ColumnPage < 1 || q.ColumnPage > 21 {
		return result, ErrPreviewRequest
	}
	f := files[*q.File]
	result.File = &f.PreviewFile
	var source io.ReaderAt = bytes.NewReader(data)
	if f.entry != nil {
		if f.entry.Method == zip.Store {
			offset, e := f.entry.DataOffset()
			if e != nil {
				return result, ErrPreviewData
			}
			source = io.NewSectionReader(source, offset, int64(f.Size))
		} else {
			r, e := f.entry.Open()
			if e != nil {
				return result, ErrPreviewData
			}
			payload, e := io.ReadAll(io.LimitReader(contextReader{ctx, r}, MaxOutput+1))
			r.Close()
			if e != nil || len(payload) > MaxOutput {
				return result, ErrPreviewData
			}
			source = bytes.NewReader(payload)
		}
	}
	z, err := zip.NewReader(source, int64(f.Size))
	if err != nil || len(z.File) > 256 {
		return result, ErrPreviewData
	}
	entries := make(map[string]*zip.File)
	var expanded uint64
	for _, e := range z.File {
		if e.UncompressedSize64 > previewXMLLimit || expanded > previewXMLLimit-e.UncompressedSize64 || entries[e.Name] != nil {
			return result, ErrPreviewData
		}
		expanded += e.UncompressedSize64
		entries[e.Name] = e
	}
	result.Sheets, err = previewSheets(ctx, entries)
	if err != nil {
		if ctx.Err() != nil {
			return result, ctx.Err()
		}
		return result, err
	}
	if q.Sheet >= len(result.Sheets) {
		return result, ErrPreviewRequest
	}
	sheet := result.Sheets[q.Sheet]
	if (q.Page-1) > sheet.Rows/q.PageSize || (sheet.Rows > 0 && (q.Page-1)*q.PageSize >= sheet.Rows) || (q.ColumnPage-1)*previewColumnSize >= sheet.Columns {
		return result, ErrPreviewRequest
	}
	result.Sheet = q.Sheet
	result.Page = q.Page
	result.PageSize = q.PageSize
	result.ColumnPage = q.ColumnPage
	result.ColumnPageSize = previewColumnSize
	result.TotalRows = sheet.Rows
	result.TotalColumns = sheet.Columns
	err = previewRows(ctx, sheet, q, &result)
	if err != nil && ctx.Err() != nil {
		return result, ctx.Err()
	}
	return result, err
}

func decodePreviewXML(ctx context.Context, f *zip.File, out any) error {
	if f == nil || f.UncompressedSize64 > 64<<10 {
		return ErrPreviewData
	}
	r, err := f.Open()
	if err != nil {
		return ErrPreviewData
	}
	defer r.Close()
	if xml.NewDecoder(contextReader{ctx, io.LimitReader(r, 64<<10)}).Decode(out) != nil {
		return ErrPreviewData
	}
	return nil
}
func previewSheets(ctx context.Context, entries map[string]*zip.File) ([]PreviewSheet, error) {
	var book struct {
		Sheets []struct {
			Name string `xml:"name,attr"`
			ID   string `xml:"id,attr"`
		} `xml:"sheets>sheet"`
	}
	var rels struct {
		Items []struct {
			ID     string `xml:"Id,attr"`
			Target string `xml:"Target,attr"`
			Mode   string `xml:"TargetMode,attr"`
		} `xml:"Relationship"`
	}
	if decodePreviewXML(ctx, entries["xl/workbook.xml"], &book) != nil || decodePreviewXML(ctx, entries["xl/_rels/workbook.xml.rels"], &rels) != nil || len(book.Sheets) < 1 || len(book.Sheets) > 64 {
		return nil, ErrPreviewData
	}
	paths := map[string]string{}
	for _, r := range rels.Items {
		if r.Mode != "" || strings.Contains(r.Target, ":") || strings.Contains(r.Target, "\\") {
			continue
		}
		target := path.Clean(path.Join("xl", r.Target))
		if strings.HasPrefix(target, "xl/worksheets/") {
			paths[r.ID] = target
		}
	}
	sheets := make([]PreviewSheet, 0, len(book.Sheets))
	for i, s := range book.Sheets {
		f := entries[paths[s.ID]]
		if f == nil {
			return nil, ErrPreviewData
		}
		rows, cols, err := previewDimension(ctx, f)
		if err != nil {
			return nil, err
		}
		sheets = append(sheets, PreviewSheet{ID: i, Name: s.Name, Rows: rows - 1, Columns: cols, entry: f})
	}
	return sheets, nil
}
func previewCoordinate(value string) (col, row int, err error) {
	i := 0
	for i < len(value) && value[i] >= 'A' && value[i] <= 'Z' {
		col = col*26 + int(value[i]-'A') + 1
		i++
		if col > 1024 {
			return 0, 0, ErrPreviewData
		}
	}
	if i == 0 || i == len(value) {
		return 0, 0, ErrPreviewData
	}
	row, err = strconv.Atoi(value[i:])
	if err != nil || row < 1 || row > previewMaxRows {
		return 0, 0, ErrPreviewData
	}
	return col, row, nil
}
func previewDimension(ctx context.Context, f *zip.File) (int, int, error) {
	r, err := f.Open()
	if err != nil {
		return 0, 0, ErrPreviewData
	}
	defer r.Close()
	d := xml.NewDecoder(contextReader{ctx, io.LimitReader(r, 64<<10)})
	for {
		t, e := d.Token()
		if e != nil {
			return 0, 0, ErrPreviewData
		}
		s, ok := t.(xml.StartElement)
		if !ok {
			continue
		}
		if s.Name.Local == "sheetData" {
			return 0, 0, ErrPreviewData
		}
		if s.Name.Local == "dimension" {
			for _, a := range s.Attr {
				if a.Name.Local == "ref" {
					end := a.Value
					if parts := strings.Split(end, ":"); len(parts) == 2 {
						end = parts[1]
					}
					c, n, e := previewCoordinate(end)
					return n, c, e
				}
			}
		}
	}
}
func previewLetter(number int) string {
	var out string
	for number > 0 {
		number--
		out = string(rune('A'+number%26)) + out
		number /= 26
	}
	return out
}
func previewValue(t, v, inline string) string {
	switch t {
	case "inlineStr":
		return inline
	case "b":
		if v == "1" {
			return "TRUE"
		}
		return "FALSE"
	default:
		return v
	}
}
func previewText(text string, budget *int, truncated *bool) string {
	limit := 1000
	if *budget < limit {
		limit = *budget
	}
	n := 0
	for i := range text {
		if n == limit {
			*budget -= n
			*truncated = true
			return text[:i] + "…"
		}
		n++
	}
	*budget -= n
	return text
}
func previewRowCells(d *xml.Decoder, start xml.StartElement, first, count, number int, budget *int, truncated *bool) ([]string, error) {
	cells := make([]string, count)
	for {
		t, err := d.Token()
		if err != nil {
			return nil, ErrPreviewData
		}
		switch v := t.(type) {
		case xml.StartElement:
			if v.Name.Local != "c" {
				if d.Skip() != nil {
					return nil, ErrPreviewData
				}
				continue
			}
			var cell struct {
				Ref     string  `xml:"r,attr"`
				Type    string  `xml:"t,attr"`
				Value   string  `xml:"v"`
				Inline  string  `xml:"is>t"`
				Formula *string `xml:"f"`
			}
			if d.DecodeElement(&cell, &v) != nil {
				return nil, ErrPreviewData
			}
			col, row, e := previewCoordinate(cell.Ref)
			if e != nil || row != number || cell.Formula != nil || cell.Type == "s" {
				return nil, ErrPreviewData
			}
			if col > first && col <= first+count {
				cells[col-first-1] = previewText(previewValue(cell.Type, cell.Value, cell.Inline), budget, truncated)
			}
		case xml.EndElement:
			if v.Name == start.Name {
				return cells, nil
			}
		}
	}
}
func previewRows(ctx context.Context, sheet PreviewSheet, q PreviewRequest, out *PreviewResult) error {
	r, err := sheet.entry.Open()
	if err != nil {
		return ErrPreviewData
	}
	defer r.Close()
	d := xml.NewDecoder(contextReader{ctx, io.LimitReader(r, previewXMLLimit+1)})
	first := (q.ColumnPage - 1) * previewColumnSize
	count := min(previewColumnSize, sheet.Columns-first)
	headers := make([]string, count)
	out.Rows = make([]PreviewRow, 0, q.PageSize)
	budget := 200000
	startRow := (q.Page-1)*q.PageSize + 2
	endRow := min(startRow+q.PageSize-1, sheet.Rows+1)
	for {
		t, e := d.Token()
		if e == io.EOF {
			break
		}
		if e != nil {
			return ErrPreviewData
		}
		s, ok := t.(xml.StartElement)
		if !ok || s.Name.Local != "row" {
			continue
		}
		number := 0
		for _, a := range s.Attr {
			if a.Name.Local == "r" {
				number, _ = strconv.Atoi(a.Value)
			}
		}
		if number < 1 || number > sheet.Rows+1 {
			return ErrPreviewData
		}
		if number > 1 && number < startRow {
			if d.Skip() != nil {
				return ErrPreviewData
			}
			continue
		}
		if number > endRow && number > 1 {
			break
		}
		values, e := previewRowCells(d, s, first, count, number, &budget, &out.Truncated)
		if e != nil {
			return e
		}
		if number == 1 {
			headers = values
		} else {
			out.Rows = append(out.Rows, PreviewRow{Number: number, Cells: values})
		}
	}
	for i, h := range headers {
		out.Columns = append(out.Columns, PreviewColumn{Number: first + i + 1, Letter: previewLetter(first + i + 1), Header: h})
	}
	return nil
}
