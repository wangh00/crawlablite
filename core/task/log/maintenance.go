package log

import (
	"os"
	"path/filepath"
	"sort"
	"time"
)

type logDirectory struct {
	ID     string
	Bytes  int64
	Latest time.Time
	Files  []string
}

func (d *FileLogDriver) directoriesLocked() ([]logDirectory, error) {
	root := d.getLogPath()
	if root == "" {
		return nil, nil
	}
	entries, e := os.ReadDir(root)
	if os.IsNotExist(e) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	var dirs []logDirectory
	for _, entry := range entries {
		if !entry.IsDir() || !validTaskLogID(entry.Name()) {
			continue
		}
		base, e := d.safeBase(entry.Name(), false)
		if e != nil {
			continue
		}
		files, e := os.ReadDir(base)
		if e != nil {
			continue
		}
		item := logDirectory{ID: entry.Name()}
		safe := true
		for _, f := range files {
			if !ownedLogFile(f.Name()) {
				continue
			}
			st, e := regularLog(filepath.Join(base, f.Name()))
			if e != nil {
				safe = false
				break
			}
			item.Bytes += st.Size()
			item.Files = append(item.Files, f.Name())
			if _, isData := logSequence(f.Name()); isData && st.ModTime().After(item.Latest) {
				item.Latest = st.ModTime()
			}
		}
		if !safe {
			continue
		}
		if item.Latest.IsZero() {
			if st, e := os.Stat(base); e == nil {
				item.Latest = st.ModTime()
			}
		}
		if len(item.Files) > 0 {
			dirs = append(dirs, item)
		}
	}
	sort.Slice(dirs, func(i, j int) bool {
		if dirs[i].Latest.Equal(dirs[j].Latest) {
			return dirs[i].ID < dirs[j].ID
		}
		return dirs[i].Latest.Before(dirs[j].Latest)
	})
	return dirs, nil
}
func (d *FileLogDriver) scanUsageLocked(now time.Time) error {
	rows, e := d.directoriesLocked()
	if e != nil {
		return e
	}
	d.totalBytes = 0
	for _, row := range rows {
		d.totalBytes += row.Bytes
	}
	d.usageLoaded = true
	d.usageScanned = now
	return nil
}
func (d *FileLogDriver) freeLocked(now time.Time, force bool) (uint64, error) {
	if !force && !d.lastSpaceCheck.IsZero() && now.Sub(d.lastSpaceCheck) < time.Second {
		return d.availableBytes, nil
	}
	fn := d.space
	if fn == nil {
		fn = freeLogBytes
	}
	n, e := fn(d.getLogPath())
	if e == nil {
		d.availableBytes = n
		d.lastSpaceCheck = now
	}
	return n, e
}

// Deletes only driver-owned regular files under a validated task-ID directory.
// There is deliberately no recursive deletion and no database/result mutation.
func (d *FileLogDriver) clearDirectoryLocked(row logDirectory, reason string) error {
	base, e := d.safeBase(row.ID, false)
	if e != nil {
		return e
	}
	for _, name := range row.Files {
		p := filepath.Join(base, name)
		st, e := regularLog(p)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return e
		}
		if e = os.Remove(p); e != nil {
			return e
		}
		d.totalBytes -= st.Size()
	}
	delete(d.cache, row.ID)
	if d.totalBytes < 0 {
		d.usageLoaded = false
		d.totalBytes = 0
	}
	hasPayload := false
	for _, name := range row.Files {
		if _, ok := logSequence(name); ok {
			hasPayload = true
			break
		}
	}
	if reason == "expired" || !hasPayload {
		_ = os.Remove(base)
		return nil
	}
	// A small tombstone explains quota/low-disk eviction until the normal TTL.
	s := &taskLogState{logMetadata: logMetadata{Rotated: true, ClearedReason: reason, NextSequence: 1}, LastUse: time.Now()}
	return d.persistLocked(row.ID, s)
}
func (d *FileLogDriver) maintainLocked(now time.Time, protect string, reserve int64) error {
	root := d.getLogPath()
	if root == "" {
		return nil
	}
	if e := os.MkdirAll(root, 0750); e != nil {
		return e
	}
	rows, e := d.directoriesLocked()
	if e != nil {
		return e
	}
	d.totalBytes = 0
	for _, row := range rows {
		d.totalBytes += row.Bytes
	}
	d.usageLoaded = true
	d.usageScanned = now
	// Unknown status is never interpreted as completed. Database outages must not
	// make the cleaner delete a running task's logs.
	if d.activeTasks == nil {
		return nil
	}
	active, e := d.activeTasks()
	if e != nil {
		return nil
	}
	ttl := d.getTtl()
	if ttl <= 0 {
		ttl = DefaultLogTtl
	}
	l := limits()
	for _, row := range rows {
		if row.ID == protect || active[row.ID] {
			continue
		}
		reason := ""
		if now.After(row.Latest.Add(ttl)) {
			reason = "expired"
		} else if d.totalBytes+reserve > l.total {
			reason = "quota"
		} else if free, e := d.freeLocked(now, true); e == nil && int64(free) < l.minFree+reserve {
			reason = "disk"
		}
		if reason == "" {
			continue
		}
		if e = d.clearDirectoryLocked(row, reason); e != nil {
			return e
		}
		d.lastSpaceCheck = time.Time{}
	}
	return nil
}
func (d *FileLogDriver) pressureLocked(now time.Time, id string, reserve int64) (string, error) {
	l := limits()
	free, e := d.freeLocked(now, false)
	low := e != nil || int64(free) < l.minFree+reserve
	full := d.totalBytes+reserve > l.total
	if low || full {
		if d.lastReclaim.IsZero() || now.Sub(d.lastReclaim) >= 5*time.Second {
			if e = d.maintainLocked(now, id, reserve); e != nil {
				return "", e
			}
			d.lastReclaim = now
		}
		free, e = d.freeLocked(now, true)
		if e != nil {
			return "disk_unavailable", nil
		}
		if int64(free) < l.minFree+reserve {
			return "disk", nil
		}
		if d.totalBytes+reserve > l.total {
			return "quota", nil
		}
	}
	return "", nil
}
