package log

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/spf13/viper"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"
)

// The isolated Linux test container has a 512MiB tmpfs. Normal file tests
// deliberately bypass the production free-space floor; pressure tests inject
// their own free-space probe and thresholds. Application defaults are unchanged.
func TestMain(m *testing.M) { viper.SetDefault("log.minFreeBytes", int64(-1)); os.Exit(m.Run()) }

func rollingFixture(t *testing.T) *FileLogDriver {
	t.Helper()
	keys := []string{"log.path", "log.maxTaskBytes", "log.segmentBytes", "log.maxTotalBytes", "log.minFreeBytes", "log.ttl"}
	for _, k := range keys {
		key := k
		v := viper.Get(key)
		t.Cleanup(func() { viper.Set(key, v) })
	}
	viper.Set("log.path", t.TempDir())
	viper.Set("log.maxTaskBytes", 4096)
	viper.Set("log.segmentBytes", 1024)
	viper.Set("log.maxTotalBytes", 1024*1024)
	viper.Set("log.minFreeBytes", 1024)
	viper.Set("log.ttl", "30d")
	return &FileLogDriver{logFileName: "log.txt", space: func(string) (uint64, error) { return 1 << 40, nil }}
}
func taskID(i int) string { return fmt.Sprintf("%024x", i) }
func writeNumbered(t *testing.T, d *FileLogDriver, id string, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		if e := d.WriteLine(id, fmt.Sprintf("record-%04d %s", i, strings.Repeat("中文", 20))); e != nil {
			t.Fatal(e)
		}
	}
}
func TestRollingLatestRestartAndSnapshot(t *testing.T) {
	d := rollingFixture(t)
	id := taskID(1)
	writeNumbered(t, d, id, 150)
	var b bytes.Buffer
	if e := d.StreamSnapshot(id, &b); e != nil {
		t.Fatal(e)
	}
	if b.Len() > 4096 || !strings.Contains(b.String(), "record-0149") || strings.Contains(b.String(), "record-0000") {
		t.Fatal(b.Len(), b.String())
	}
	p, e := d.ReadPage(id, 999999, 7, true)
	if e != nil || !p.Meta.Rotated || p.Page != (p.Total+6)/7 || len(p.Lines) == 0 {
		t.Fatal(p, e)
	}
	d2 := &FileLogDriver{logFileName: "log.txt", space: d.space}
	p2, e := d2.ReadPage(id, 1, 7, true)
	if e != nil || strings.Join(p.Lines, "\n") != strings.Join(p2.Lines, "\n") || !p2.Meta.Rotated {
		t.Fatal(p2, e)
	}
	if e = d2.WriteLine(id, "NEW_AFTER_RESTART"); e != nil {
		t.Fatal(e)
	}
	p, e = d2.ReadPage(id, 1, 2000, true)
	if e != nil || !strings.Contains(strings.Join(p.Lines, "\n"), "NEW_AFTER_RESTART") {
		t.Fatal(e, p)
	}
	rs, _, e := d2.openSnapshot(id)
	if e != nil {
		t.Fatal(e)
	}
	defer closeReaders(rs)
	writeNumbered(t, d2, id, 100)
	var pinned bytes.Buffer
	for _, r := range rs {
		if _, e := pinned.ReadFrom(io.NewSectionReader(r.File, 0, r.Size)); e != nil {
			t.Fatal(e)
		}
	}
	if !strings.Contains(pinned.String(), "NEW_AFTER_RESTART") {
		t.Fatal("snapshot changed after rotation")
	}
}
func TestRollingUTF8LongLineAndBoundedPage(t *testing.T) {
	d := rollingFixture(t)
	id := taskID(2)
	if e := d.WriteLine(id, strings.Repeat("汉", 100000)+"LATEST_ERROR"); e != nil {
		t.Fatal(e)
	}
	p, e := d.ReadPage(id, 1, 1000, true)
	if e != nil || !p.Meta.LinesClipped || !utf8.ValidString(strings.Join(p.Lines, "\n")) || !strings.Contains(strings.Join(p.Lines, "\n"), "LATEST_ERROR") {
		t.Fatal(p, e)
	}
	if len(strings.Join(p.Lines, "\n")) > responseBytes {
		t.Fatal("page response exceeded byte budget")
	}
	var full bytes.Buffer
	if e = d.StreamSnapshot(id, &full); e != nil || full.Len() > 4096 || !strings.Contains(full.String(), "LATEST_ERROR") {
		t.Fatal(e, full.Len())
	}
}
func TestRollingLegacyCapResumes(t *testing.T) {
	d := rollingFixture(t)
	id := taskID(3)
	base, e := d.safeBase(id, true)
	if e != nil {
		t.Fatal(e)
	}
	old := strings.Repeat("old-data\n", 500)
	if e = os.WriteFile(filepath.Join(base, "log.txt"), []byte(old), 0600); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(base, "log.limit"), []byte("old cap"), 0600); e != nil {
		t.Fatal(e)
	}
	p, e := d.ReadPage(id, 1, 5, true)
	if e != nil || !p.Meta.LegacyCapped {
		t.Fatal(e, p)
	}
	if e = d.WriteLine(id, "RESUMED_NEW_OUTPUT"); e != nil {
		t.Fatal(e)
	}
	p, e = d.ReadPage(id, 1, 2000, true)
	if e != nil || !strings.Contains(strings.Join(p.Lines, "\n"), "RESUMED_NEW_OUTPUT") || p.Meta.LegacyCapped || p.Meta.RetainedBytes > 4096 {
		t.Fatal(e, p)
	}
	if _, e = os.Stat(filepath.Join(base, "log.limit")); !os.IsNotExist(e) {
		t.Fatal("legacy cap marker remained")
	}
}
func TestRollingQuotaEvictsOnlyCompletedAndPressureResumes(t *testing.T) {
	d := rollingFixture(t)
	old, active, next := taskID(4), taskID(5), taskID(6)
	writeNumbered(t, d, old, 40)
	writeNumbered(t, d, active, 40)
	stamp := time.Now().Add(-time.Hour)
	for _, id := range []string{old} {
		entries, _ := os.ReadDir(filepath.Join(d.getLogPath(), id))
		for _, f := range entries {
			p := filepath.Join(d.getLogPath(), id, f.Name())
			_ = os.Chtimes(p, stamp, stamp)
		}
	}
	d.SetActiveTasksProvider(func() (map[string]bool, error) { return map[string]bool{active: true, next: true}, nil })
	viper.Set("log.maxTotalBytes", 7*1024)
	if e := d.WriteLine(next, "CURRENT_NEW_TASK"); e != nil {
		t.Fatal(e)
	}
	p, e := d.ReadPage(old, 1, 20, false)
	if e != nil || p.Meta.ClearedReason != "quota" || p.Meta.Available {
		t.Fatal(p, e)
	}
	p, e = d.ReadPage(active, 1, 20, true)
	if e != nil || !p.Meta.Available {
		t.Fatal("active task log removed", e)
	}
	d.space = func(string) (uint64, error) { return 0, nil }
	d.lastSpaceCheck = time.Time{}
	if e = d.WriteLine(next, "SKIPPED_LOW_DISK"); e != nil {
		t.Fatal(e)
	}
	p, e = d.ReadPage(next, 1, 20, true)
	if e != nil || !p.Meta.WritePaused || p.Meta.PauseReason != "disk" {
		t.Fatal(p, e)
	}
	d.space = func(string) (uint64, error) { return 1 << 40, nil }
	d.lastSpaceCheck = time.Time{}
	if e = d.WriteLine(next, "AFTER_SPACE_RECOVERY"); e != nil {
		t.Fatal(e)
	}
	p, e = d.ReadPage(next, 1, 20, true)
	if e != nil || p.Meta.WritePaused || !strings.Contains(strings.Join(p.Lines, "\n"), "AFTER_SPACE_RECOVERY") {
		t.Fatal(p, e)
	}
}
func TestRollingTTLAndDatabaseOutageSafety(t *testing.T) {
	d := rollingFixture(t)
	active, done := taskID(7), taskID(8)
	for _, id := range []string{active, done} {
		if e := d.WriteLine(id, "preserved payload"); e != nil {
			t.Fatal(e)
		}
		past := time.Now().Add(-40 * 24 * time.Hour)
		p := filepath.Join(d.getLogPath(), id, "log.txt")
		_ = os.Chtimes(p, past, past)
	}
	keep := filepath.Join(d.getLogPath(), done, "unrelated.txt")
	_ = os.WriteFile(keep, []byte("never delete"), 0600)
	d.SetActiveTasksProvider(func() (map[string]bool, error) { return nil, errors.New("database offline") })
	d.mu.Lock()
	e := d.maintainLocked(time.Now(), "", 0)
	d.mu.Unlock()
	if e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(filepath.Join(d.getLogPath(), done, "log.txt")); e != nil {
		t.Fatal("unknown task status was treated as completed")
	}
	d.SetActiveTasksProvider(func() (map[string]bool, error) { return map[string]bool{active: true}, nil })
	d.mu.Lock()
	e = d.maintainLocked(time.Now(), "", 0)
	d.mu.Unlock()
	if e != nil {
		t.Fatal(e)
	}
	for _, p := range []string{filepath.Join(d.getLogPath(), active, "log.txt"), keep} {
		if _, e = os.Stat(p); e != nil {
			t.Fatal(p, e)
		}
	}
	if _, e = os.Stat(filepath.Join(d.getLogPath(), done, "log.txt")); !os.IsNotExist(e) {
		t.Fatal("expired completed log was not removed")
	}
}
func TestRollingRejectsUnsafePathsAndConcurrentPaging(t *testing.T) {
	d := rollingFixture(t)
	for _, id := range []string{"../outside", strings.Repeat("z", 24), "/tmp/"} {
		if e := d.WriteLine(id, "bad"); e == nil {
			t.Fatal("unsafe ID accepted")
		}
	}
	id := taskID(9)
	if e := d.WriteLine(id, "start"); e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 200)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				if e := d.WriteLine(id, fmt.Sprintf("w%d-%d", i, j)); e != nil {
					errs <- e
				}
				if _, e := d.ReadPage(id, 1, 10, true); e != nil {
					errs <- e
				}
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Fatal(e)
	}
	p, e := d.ReadPage(id, 1, 99999, true)
	if e != nil || p.Size != 2000 || p.Meta.RetainedBytes > 4096 {
		t.Fatal(p, e)
	}
}
func TestRollingCacheIsBounded(t *testing.T) {
	d := rollingFixture(t)
	for i := 0; i < cacheLimit+50; i++ {
		if _, e := d.ReadPage(taskID(1000+i), 1, 10, false); e != nil {
			t.Fatal(e)
		}
	}
	if len(d.cache) > cacheLimit {
		t.Fatal("unbounded task metadata cache")
	}
}

func TestRollingQuotaDoesNotRewriteEmptyTombstones(t *testing.T) {
	d := rollingFixture(t)
	id := taskID(8000)
	if e := d.WriteLine(id, "old"); e != nil {
		t.Fatal(e)
	}
	d.mu.Lock()
	rows, e := d.directoriesLocked()
	if e == nil {
		e = d.clearDirectoryLocked(rows[0], "quota")
	}
	d.mu.Unlock()
	if e != nil {
		t.Fatal(e)
	}
	d.mu.Lock()
	rows, e = d.directoriesLocked()
	if e == nil {
		e = d.clearDirectoryLocked(rows[0], "quota")
	}
	d.mu.Unlock()
	if e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(filepath.Join(d.getLogPath(), id, stateName)); !os.IsNotExist(e) {
		t.Fatal("empty quota tombstone kept being recreated")
	}
}
