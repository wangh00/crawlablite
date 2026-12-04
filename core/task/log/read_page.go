package log

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type LogPage struct {
	Lines []string    `json:"-"`
	Page  int         `json:"page"`
	Size  int         `json:"size"`
	Total int         `json:"total"`
	Meta  LogPageMeta `json:"log_meta"`
}
type LogPageMeta struct {
	Rotated          bool   `json:"rotated"`
	Generation       uint64 `json:"generation"`
	RetainedBytes    int64  `json:"retained_bytes"`
	MaxTaskBytes     int64  `json:"max_task_bytes"`
	MaxTotalBytes    int64  `json:"max_total_bytes"`
	RetentionSeconds int64  `json:"retention_seconds"`
	WritePaused      bool   `json:"write_paused"`
	PauseReason      string `json:"pause_reason,omitempty"`
	ClearedReason    string `json:"cleared_reason,omitempty"`
	LinesClipped     bool   `json:"lines_clipped"`
	LegacyCapped     bool   `json:"legacy_capped"`
	Available        bool   `json:"available"`
}
type logReader struct {
	File  *os.File
	Size  int64
	Lines int
}

func (d *FileLogDriver) openSnapshot(id string) ([]logReader, LogPageMeta, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	s, e := d.loadLocked(id)
	if e != nil {
		return nil, LogPageMeta{}, e
	}
	l := limits()
	meta := LogPageMeta{Rotated: s.Rotated, Generation: s.Generation, RetainedBytes: s.size(), MaxTaskBytes: l.task, MaxTotalBytes: l.total, RetentionSeconds: int64(d.getTtl().Seconds()), WritePaused: s.WritePaused, PauseReason: s.PauseReason, ClearedReason: s.ClearedReason, LinesClipped: s.OversizedLines, LegacyCapped: s.LegacyCapped, Available: s.size() > 0}
	base, e := d.safeBase(id, false)
	if e != nil {
		return nil, meta, e
	}
	var readers []logReader
	for _, seg := range s.Segments {
		if _, e = regularLog(filepath.Join(base, seg.Name)); e != nil {
			closeReaders(readers)
			return nil, meta, e
		}
		f, e := openLogSnapshot(filepath.Join(base, seg.Name))
		if e != nil {
			closeReaders(readers)
			return nil, meta, e
		}
		readers = append(readers, logReader{f, seg.Bytes, seg.Lines})
	}
	return readers, meta, nil
}
func closeReaders(readers []logReader) {
	for _, r := range readers {
		_ = r.File.Close()
	}
}
func (d *FileLogDriver) ReadPage(id string, page, size int, tail bool) (LogPage, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 1000
	}
	if size > 2000 {
		size = 2000
	}
	maxInt := int(^uint(0) >> 1)
	if page-1 > maxInt/size {
		page = maxInt / size
	}
	out, e := d.readWindow(id, (page-1)*size, size, tail)
	return out, e
}
func (d *FileLogDriver) readWindow(id string, skip, size int, tail bool) (LogPage, error) {
	if skip < 0 {
		skip = 0
	}
	if size < 1 {
		size = 1000
	}
	if size > 50000 {
		size = 50000
	}
	rs, meta, e := d.openSnapshot(id)
	if e != nil {
		return LogPage{}, e
	}
	defer closeReaders(rs)
	total := 0
	for _, r := range rs {
		total += r.Lines
	}
	maxPage := (total + size - 1) / size
	if maxPage < 1 {
		maxPage = 1
	}
	page := skip/size + 1
	if tail || page > maxPage {
		page = maxPage
		skip = (page - 1) * size
	}
	out := LogPage{Page: page, Size: size, Total: total, Meta: meta, Lines: []string{}}
	perLine := responseBytes / size
	if perLine > 16*1024 {
		perLine = 16 * 1024
	}
	if perLine < 32 {
		perLine = 32
	}
	remaining := size
	for _, r := range rs {
		if skip >= r.Lines {
			skip -= r.Lines
			continue
		}
		rd := bufio.NewReaderSize(io.NewSectionReader(r.File, 0, r.Size), 64*1024)
		for n := 0; n < r.Lines && remaining > 0; n++ {
			if skip > 0 {
				for {
					_, e := rd.ReadSlice('\n')
					if e == bufio.ErrBufferFull {
						continue
					}
					if e != nil && e != io.EOF {
						return out, e
					}
					break
				}
				skip--
				continue
			}
			line, e := readBoundedLine(rd, perLine)
			if e != nil && e != io.EOF {
				return out, e
			}
			if strings.HasPrefix(line, "... ") {
				out.Meta.LinesClipped = true
			}
			out.Lines = append(out.Lines, line)
			remaining--
		}
		if remaining == 0 {
			break
		}
	}
	return out, nil
}

// Opens bounded, immutable-size file sections under the mutex, then streams
// outside it. A slow download cannot block all task writers or read new bytes.
func (d *FileLogDriver) StreamSnapshot(id string, w io.Writer) error {
	rs, _, e := d.openSnapshot(id)
	if e != nil {
		return e
	}
	defer closeReaders(rs)
	buffer := make([]byte, 64*1024)
	for _, r := range rs {
		if _, e = io.CopyBuffer(w, io.NewSectionReader(r.File, 0, r.Size), buffer); e != nil {
			return e
		}
	}
	return nil
}

type snapshotStream struct {
	io.Reader
	files []logReader
}

func (s *snapshotStream) Close() error { closeReaders(s.files); return nil }
func (d *FileLogDriver) OpenSnapshot(id string) (io.ReadCloser, error) {
	files, _, err := d.openSnapshot(id)
	if err != nil {
		return nil, err
	}
	readers := make([]io.Reader, 0, len(files))
	for _, f := range files {
		readers = append(readers, io.NewSectionReader(f.File, 0, f.Size))
	}
	return &snapshotStream{Reader: io.MultiReader(readers...), files: files}, nil
}
