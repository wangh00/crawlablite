package log

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/spf13/viper"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const stateName = "log.state.json"
const metadataReserve int64 = 1024
const cacheLimit = 128
const responseBytes = 512 * 1024

type logLimits struct {
	task, total, segment, minFree int64
	parts                         int
}

func limits() logLimits {
	task := viper.GetInt64("log.maxTaskBytes")
	if task < 256 {
		task = 50 * 1024 * 1024
	}
	if task > 1024*1024*1024 {
		task = 1024 * 1024 * 1024
	}
	total := viper.GetInt64("log.maxTotalBytes")
	if total < 256 {
		total = 1024 * 1024 * 1024
	}
	seg := viper.GetInt64("log.segmentBytes")
	if seg <= 0 {
		seg = 10 * 1024 * 1024
	}
	if seg > task/2 {
		seg = task / 5
	}
	if seg < 1 {
		seg = 1
	}
	parts := int(task / seg)
	if parts > 64 {
		parts = 64
		seg = task / int64(parts)
	}
	if parts < 2 {
		parts = 2
		seg = task / 2
	}
	free := viper.GetInt64("log.minFreeBytes")
	if free == 0 {
		free = 512 * 1024 * 1024
	}
	if free < 0 {
		free = 0
	}
	return logLimits{task: task, total: total, segment: seg, minFree: free, parts: parts}
}

type logSegment struct {
	Name     string
	Bytes    int64
	Lines    int
	Modified time.Time
}
type logMetadata struct {
	Rotated        bool   `json:"rotated"`
	Generation     uint64 `json:"generation"`
	DroppedBytes   int64  `json:"dropped_bytes"`
	OversizedLines bool   `json:"oversized_lines"`
	WritePaused    bool   `json:"write_paused"`
	PauseReason    string `json:"pause_reason,omitempty"`
	ClearedReason  string `json:"cleared_reason,omitempty"`
	NextSequence   uint64 `json:"next_sequence"`
}
type taskLogState struct {
	logMetadata
	Segments      []logSegment
	LastUse       time.Time
	LegacyCapped  bool
	SavedMetadata string
	LastPersist   time.Time
}

func (s *taskLogState) lineCount() int {
	n := 0
	for _, f := range s.Segments {
		n += f.Lines
	}
	return n
}
func (s *taskLogState) size() int64 {
	var n int64
	for _, f := range s.Segments {
		n += f.Bytes
	}
	return n
}
func (d *FileLogDriver) stopChannel() <-chan struct{} {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.stop == nil {
		d.stop = make(chan struct{})
	}
	return d.stop
}
func (d *FileLogDriver) SetActiveTasksProvider(fn func() (map[string]bool, error)) {
	d.mu.Lock()
	d.activeTasks = fn
	d.mu.Unlock()
}
func validTaskLogID(id string) bool {
	if len(id) != 24 {
		return false
	}
	for _, c := range id {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
func (d *FileLogDriver) safeBase(id string, create bool) (string, error) {
	if !validTaskLogID(id) {
		return "", errors.New("invalid task log id")
	}
	root, err := filepath.Abs(d.getLogPath())
	if err != nil || d.getLogPath() == "" {
		return "", errors.New("invalid task log root")
	}
	if create {
		if err = os.MkdirAll(root, 0750); err != nil {
			return "", err
		}
	}
	if st, e := os.Lstat(root); e == nil {
		if !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("task log root must be a real directory")
		}
	} else if !os.IsNotExist(e) {
		return "", e
	}
	if d.rootPath != root {
		d.rootPath = root
		d.cache = nil
		d.usageLoaded = false
		d.totalBytes = 0
		d.lastSpaceCheck = time.Time{}
		d.lastReclaim = time.Time{}
	}
	base := filepath.Join(root, id)
	if st, e := os.Lstat(base); e == nil {
		if !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("task log directory must not be a link or file")
		}
	} else if !os.IsNotExist(e) {
		return "", e
	} else if create {
		if e = os.Mkdir(base, 0750); e != nil && !os.IsExist(e) {
			return "", e
		}
	}
	return base, nil
}
func logSequence(name string) (uint64, bool) {
	if name == "log.txt" {
		return 0, true
	}
	if !strings.HasPrefix(name, "log.") || !strings.HasSuffix(name, ".txt") {
		return 0, false
	}
	middle := strings.TrimSuffix(strings.TrimPrefix(name, "log."), ".txt")
	if len(middle) == 0 || len(middle) > 20 {
		return 0, false
	}
	n, e := strconv.ParseUint(middle, 10, 64)
	return n, e == nil && n > 0
}
func ownedLogFile(name string) bool {
	_, ok := logSequence(name)
	return ok || name == stateName || name == "log.limit" || name == MetadataName
}
func regularLog(path string) (os.FileInfo, error) {
	st, e := os.Lstat(path)
	if e != nil {
		return nil, e
	}
	if !st.Mode().IsRegular() {
		return nil, errors.New("task log file must be regular, not a link")
	}
	return st, nil
}
func countFile(path string) (int, error) {
	f, e := os.Open(path)
	if e != nil {
		return 0, e
	}
	defer f.Close()
	b := make([]byte, 64*1024)
	n := 0
	for {
		m, e := f.Read(b)
		n += bytes.Count(b[:m], []byte{'\n'})
		if e == io.EOF {
			return n, nil
		}
		if e != nil {
			return n, e
		}
	}
}
func (d *FileLogDriver) loadLocked(id string) (*taskLogState, error) {
	base, err := d.safeBase(id, false)
	if err != nil {
		return nil, err
	}
	if d.cache == nil {
		d.cache = map[string]*taskLogState{}
	}
	if s := d.cache[id]; s != nil {
		s.LastUse = time.Now()
		return s, nil
	}
	s := &taskLogState{LastUse: time.Now()}
	s.NextSequence = 1
	entries, err := os.ReadDir(base)
	if os.IsNotExist(err) {
		err = nil
	}
	if err != nil {
		return nil, err
	}
	if st, e := regularLog(filepath.Join(base, stateName)); e == nil && st.Size() <= 16*1024 {
		if b, e := os.ReadFile(filepath.Join(base, stateName)); e == nil {
			if json.Unmarshal(b, &s.logMetadata) == nil {
				s.SavedMetadata = string(b)
			}
		}
	}
	if s.NextSequence == 0 {
		s.NextSequence = 1
	}
	for _, entry := range entries {
		seq, ok := logSequence(entry.Name())
		if !ok {
			continue
		}
		p := filepath.Join(base, entry.Name())
		st, e := regularLog(p)
		if e != nil {
			return nil, e
		}
		lines, e := countFile(p)
		if e != nil {
			return nil, e
		}
		s.Segments = append(s.Segments, logSegment{entry.Name(), st.Size(), lines, st.ModTime()})
		if seq >= s.NextSequence {
			s.NextSequence = seq + 1
		}
	}
	sort.Slice(s.Segments, func(i, j int) bool {
		a, _ := logSequence(s.Segments[i].Name)
		b, _ := logSequence(s.Segments[j].Name)
		if a == 0 {
			return false
		}
		if b == 0 {
			return true
		}
		return a < b
	})
	if _, e := regularLog(filepath.Join(base, "log.limit")); e == nil {
		s.LegacyCapped = true
		s.Rotated = true
	}
	if len(d.cache) >= cacheLimit {
		var oldest string
		var stamp time.Time
		for k, v := range d.cache {
			if oldest == "" || v.LastUse.Before(stamp) {
				oldest = k
				stamp = v.LastUse
			}
		}
		delete(d.cache, oldest)
	}
	d.cache[id] = s
	return s, nil
}
func (d *FileLogDriver) persistLocked(id string, s *taskLogState) error {
	b, e := json.Marshal(s.logMetadata)
	if e != nil {
		return e
	}
	if string(b) == s.SavedMetadata {
		return nil
	}
	if s.WritePaused && !s.LastPersist.IsZero() && time.Since(s.LastPersist) < time.Second {
		return nil
	}
	base, e := d.safeBase(id, true)
	if e != nil {
		return e
	}
	p := filepath.Join(base, stateName)
	var old int64
	if st, e := regularLog(p); e == nil {
		old = st.Size()
	} else if !os.IsNotExist(e) {
		return e
	}
	// Metadata is bounded and must not itself break the global byte budget.
	if d.usageLoaded && d.totalBytes+int64(len(b))-old > limits().total {
		return nil
	}
	tmp, e := os.CreateTemp(base, ".log-state-")
	if e != nil {
		return e
	}
	name := tmp.Name()
	defer os.Remove(name)
	if e = tmp.Chmod(0600); e == nil {
		_, e = tmp.Write(b)
	}
	ce := tmp.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return e
	}
	if e = os.Rename(name, p); e != nil {
		return e
	}
	if d.usageLoaded {
		d.totalBytes += int64(len(b)) - old
		delta := int64(len(b)) - old
		if delta > 0 {
			if d.availableBytes >= uint64(delta) {
				d.availableBytes -= uint64(delta)
			} else {
				d.availableBytes = 0
			}
		}
	}
	s.SavedMetadata = string(b)
	s.LastPersist = time.Now()
	return nil
}
func tailUTF8(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if len(s) <= n {
		return s
	}
	s = s[len(s)-n:]
	for len(s) > 0 && !utf8.RuneStart(s[0]) {
		s = s[1:]
	}
	return s
}
func logRecord(line string, max int64) (string, bool) {
	line = strings.ToValidUTF8(line, "�")
	capLine := int64(64 * 1024)
	if max < capLine {
		capLine = max
	}
	if int64(len(line)+1) <= capLine {
		return line + "\n", false
	}
	marker := "[crawlablite: long line tail] "
	if int64(len(marker)+1) >= capLine {
		marker = "..."
	}
	return marker + tailUTF8(line, int(capLine)-len(marker)-1) + "\n", true
}
func (d *FileLogDriver) removeSegmentLocked(base string, s *taskLogState, index int) error {
	f := s.Segments[index]
	p := filepath.Join(base, f.Name)
	if _, e := regularLog(p); e != nil && !os.IsNotExist(e) {
		return e
	}
	if e := os.Remove(p); e != nil && !os.IsNotExist(e) {
		return e
	}
	d.totalBytes -= f.Bytes
	if d.totalBytes < 0 {
		d.usageLoaded = false
		d.totalBytes = 0
	}
	s.DroppedBytes += f.Bytes
	s.Rotated = true
	s.Generation++
	s.Segments = append(s.Segments[:index], s.Segments[index+1:]...)
	return nil
}

// A pre-upgrade log.txt can be much larger than a new segment. Compact its tail
// once, streaming through a bounded buffer; normal rotation only renames files.
func (d *FileLogDriver) compactLegacyLocked(base string, s *taskLogState, keep int64) error {
	i := len(s.Segments) - 1
	if i < 0 || s.Segments[i].Name != "log.txt" || s.Segments[i].Bytes <= keep {
		return nil
	}
	old := s.Segments[i]
	f, e := os.Open(filepath.Join(base, old.Name))
	if e != nil {
		return e
	}
	defer f.Close()
	start := old.Bytes - keep
	probe := make([]byte, 4)
	n, _ := f.ReadAt(probe, start)
	for n > 0 && !utf8.RuneStart(probe[0]) {
		start++
		probe = probe[1:n]
		n--
	}
	if _, e = f.Seek(start, io.SeekStart); e != nil {
		return e
	}
	tmp, e := os.CreateTemp(base, ".rolling-tail-")
	if e != nil {
		return e
	}
	name := tmp.Name()
	defer os.Remove(name)
	if e = tmp.Chmod(0600); e == nil {
		_, e = io.CopyBuffer(tmp, io.LimitReader(f, old.Bytes-start), make([]byte, 64*1024))
	}
	ce := tmp.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return e
	}
	_ = f.Close()
	if e = os.Rename(name, filepath.Join(base, old.Name)); e != nil {
		return e
	}
	st, e := os.Stat(filepath.Join(base, old.Name))
	if e != nil {
		return e
	}
	lines, e := countFile(filepath.Join(base, old.Name))
	if e != nil {
		return e
	}
	s.Segments[i] = logSegment{old.Name, st.Size(), lines, st.ModTime()}
	d.totalBytes -= old.Bytes - st.Size()
	s.DroppedBytes += old.Bytes - st.Size()
	s.Rotated = true
	s.Generation++
	return nil
}
func (d *FileLogDriver) rotateLocked(base string, s *taskLogState, l logLimits) error {
	for len(s.Segments) >= l.parts {
		if e := d.removeSegmentLocked(base, s, 0); e != nil {
			return e
		}
	}
	if len(s.Segments) > 0 && s.Segments[len(s.Segments)-1].Name == "log.txt" {
		i := len(s.Segments) - 1
		name := fmt.Sprintf("log.%020d.txt", s.NextSequence)
		s.NextSequence++
		if _, e := os.Lstat(filepath.Join(base, name)); !os.IsNotExist(e) {
			return errors.New("log rotation target already exists")
		}
		if e := os.Rename(filepath.Join(base, "log.txt"), filepath.Join(base, name)); e != nil {
			return e
		}
		s.Segments[i].Name = name
		s.Generation++
	}
	return nil
}
func (d *FileLogDriver) appendLog(id, line string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	base, e := d.safeBase(id, true)
	if e != nil {
		return e
	}
	l := limits()
	now := time.Now()
	if !d.usageLoaded || now.Sub(d.usageScanned) > time.Minute {
		if e = d.scanUsageLocked(now); e != nil {
			return e
		}
	}
	s, e := d.loadLocked(id)
	if e != nil {
		return e
	}
	record, clipped := logRecord(line, l.segment)
	if clipped {
		s.OversizedLines = true
		s.Rotated = true
	}
	if len(s.Segments) > 0 {
		cur := s.Segments[len(s.Segments)-1]
		if cur.Name == "log.txt" && cur.Bytes+int64(len(record)) > l.segment {
			if cur.Bytes > l.segment {
				reason, err := d.pressureLocked(now, id, l.task-l.segment+int64(len(record))+metadataReserve)
				if err != nil {
					return err
				}
				if reason != "" {
					s.WritePaused = true
					s.PauseReason = reason
					s.Rotated = true
					s.DroppedBytes += int64(len(record))
					_ = d.persistLocked(id, s)
					return nil
				}
				if e = d.compactLegacyLocked(base, s, l.task-l.segment); e != nil {
					return e
				}
			}
			if e = d.rotateLocked(base, s, l); e != nil {
				return e
			}
		}
	}
	for s.size()+int64(len(record)) > l.task && len(s.Segments) > 0 {
		if e = d.removeSegmentLocked(base, s, 0); e != nil {
			return e
		}
	}
	reserve := int64(len(record)) + metadataReserve
	reason, e := d.pressureLocked(now, id, reserve)
	if e != nil {
		return e
	}
	// When no completed log can be reclaimed, the noisy task may evict its own
	// oldest archives. Never remove another active task's current log.
	for reason != "" && len(s.Segments) > 0 && s.Segments[0].Name != "log.txt" {
		if e = d.removeSegmentLocked(base, s, 0); e != nil {
			return e
		}
		d.lastSpaceCheck = time.Time{}
		reason, e = d.pressureLocked(now, id, reserve)
		if e != nil {
			return e
		}
	}
	if reason != "" {
		s.WritePaused = true
		s.PauseReason = reason
		s.Rotated = true
		s.DroppedBytes += int64(len(record))
		_ = d.persistLocked(id, s)
		return nil
	}
	resumed := s.WritePaused || s.LegacyCapped
	s.WritePaused = false
	s.PauseReason = ""
	s.ClearedReason = ""
	if s.LegacyCapped {
		p := filepath.Join(base, "log.limit")
		if st, e := regularLog(p); e == nil {
			if os.Remove(p) == nil {
				d.totalBytes -= st.Size()
			}
		}
		s.LegacyCapped = false
	}
	// The metadata and UI report gaps; do not silently append an oversized extra
	// resume marker beyond the byte budget.
	if resumed {
		s.Rotated = true
		s.Generation++
	}
	p := filepath.Join(base, "log.txt")
	if _, e = regularLog(p); e != nil && !os.IsNotExist(e) {
		return e
	}
	f, e := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if e != nil {
		return e
	}
	n, e := io.WriteString(f, record)
	ce := f.Close()
	d.totalBytes += int64(n)
	if d.availableBytes >= uint64(n) {
		d.availableBytes -= uint64(n)
	} else {
		d.availableBytes = 0
	}
	if len(s.Segments) == 0 || s.Segments[len(s.Segments)-1].Name != "log.txt" {
		s.Segments = append(s.Segments, logSegment{Name: "log.txt"})
	}
	cur := &s.Segments[len(s.Segments)-1]
	cur.Bytes += int64(n)
	cur.Lines += strings.Count(record[:n], "\n")
	cur.Modified = now
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	_ = d.persistLocked(id, s)
	return nil
}

// Kept separate so read/maintenance can share newline counting without an
// unbounded ReadString allocation for a pre-upgrade oversized line.
func readBoundedLine(r *bufio.Reader, displayLimit int) (string, error) {
	var out []byte
	clipped := false
	for {
		part, e := r.ReadSlice('\n')
		if len(part) > 0 {
			out = append(out, part...)
			if len(out) > displayLimit {
				out = []byte(tailUTF8(string(out), displayLimit))
				clipped = true
			}
		}
		if e == bufio.ErrBufferFull {
			continue
		}
		if clipped {
			prefix := "... "
			out = []byte(prefix + tailUTF8(string(out), displayLimit-len(prefix)))
		}
		return strings.TrimSuffix(strings.ToValidUTF8(string(out), "�"), "\n"), e
	}
}
