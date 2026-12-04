package log

import (
	"bytes"
	"crawlablite.local/core/utils"
	"crawlablite.local/trace"
	"errors"
	"github.com/apex/log"
	"github.com/spf13/viper"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type FileLogDriver struct {
	// settings
	logFileName string
	rootPath    string

	// internals
	mu             sync.Mutex
	cache          map[string]*taskLogState
	totalBytes     int64
	usageLoaded    bool
	usageScanned   time.Time
	activeTasks    func() (map[string]bool, error)
	space          func(string) (uint64, error)
	lastSpaceCheck time.Time
	availableBytes uint64
	lastReclaim    time.Time
	stop           chan struct{}
	background     sync.WaitGroup
}

func (d *FileLogDriver) Init() error {
	d.mu.Lock()
	if d.stop == nil {
		d.stop = make(chan struct{})
	}
	d.background.Add(1)
	d.mu.Unlock()
	go func() { defer d.background.Done(); d.cleanup() }()
	return nil
}
func (d *FileLogDriver) Close() error {
	d.mu.Lock()
	if d.stop != nil {
		select {
		case <-d.stop:
		default:
			close(d.stop)
		}
	}
	d.mu.Unlock()
	d.background.Wait()
	return nil
}

func (d *FileLogDriver) WriteLine(id string, line string) error { return d.appendLog(id, line) }
func (d *FileLogDriver) WriteLines(id string, lines []string) error {
	for _, line := range lines {
		if err := d.appendLog(id, line); err != nil {
			return err
		}
	}
	return nil
}
func (d *FileLogDriver) Find(id string, pattern string, skip int, limit int) ([]string, error) {
	if pattern != "" {
		return nil, errors.New("not implemented")
	}
	p, err := d.readWindow(id, skip, limit, false)
	return p.Lines, err
}
func (d *FileLogDriver) Count(id string, pattern string) (int, error) {
	if pattern != "" {
		return 0, errors.New("not implemented")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	st, err := d.loadLocked(id)
	if err != nil {
		return 0, err
	}
	return st.lineCount(), nil
}

func (d *FileLogDriver) Flush() (err error) {
	return nil
}

func (d *FileLogDriver) getLogPath() (logPath string) {
	return viper.GetString("log.path")
}

func (d *FileLogDriver) getBasePath(id string) (filePath string) {
	return filepath.Join(d.getLogPath(), id)
}

func (d *FileLogDriver) getMetadataPath(id string) (filePath string) {
	return filepath.Join(d.getBasePath(id), MetadataName)
}

func (d *FileLogDriver) getLogFilePath(id, fileName string) (filePath string) {
	return filepath.Join(d.getBasePath(id), fileName)
}

func (d *FileLogDriver) getLogFiles(id string) (files []os.FileInfo) {
	// 增加了对返回异常的捕获
	files, err := utils.ListDir(d.getBasePath(id))
	if err != nil {
		trace.PrintError(err)
		return nil
	}
	return
}

func (d *FileLogDriver) initDir(id string) {
	if !utils.Exists(d.getBasePath(id)) {
		if err := os.MkdirAll(d.getBasePath(id), os.FileMode(0770)); err != nil {
			trace.PrintError(err)
		}
	}
}

func (d *FileLogDriver) lineCounter(r io.Reader) (n int, err error) {
	buf := make([]byte, 32*1024)
	count := 0
	lineSep := []byte{'\n'}

	for {
		c, err := r.Read(buf)
		count += bytes.Count(buf[:c], lineSep)

		switch {
		case err == io.EOF:
			return count, nil

		case err != nil:
			return count, err
		}
	}
}

func (d *FileLogDriver) getTtl() time.Duration {
	ttl := viper.GetString("log.ttl")
	if ttl == "" {
		return DefaultLogTtl
	}

	if strings.HasSuffix(ttl, "s") {
		ttl = strings.TrimSuffix(ttl, "s")
		n, err := strconv.Atoi(ttl)
		if err != nil {
			return DefaultLogTtl
		}
		return time.Duration(n) * time.Second
	} else if strings.HasSuffix(ttl, "m") {
		ttl = strings.TrimSuffix(ttl, "m")
		n, err := strconv.Atoi(ttl)
		if err != nil {
			return DefaultLogTtl
		}
		return time.Duration(n) * time.Minute
	} else if strings.HasSuffix(ttl, "h") {
		ttl = strings.TrimSuffix(ttl, "h")
		n, err := strconv.Atoi(ttl)
		if err != nil {
			return DefaultLogTtl
		}
		return time.Duration(n) * time.Hour

	} else if strings.HasSuffix(ttl, "d") {
		ttl = strings.TrimSuffix(ttl, "d")
		n, err := strconv.Atoi(ttl)
		if err != nil {
			return DefaultLogTtl
		}
		return time.Duration(n) * 24 * time.Hour
	} else {
		return DefaultLogTtl
	}
}

func (d *FileLogDriver) cleanup() {
	for {
		d.mu.Lock()
		if err := d.maintainLocked(time.Now(), "", 0); err != nil {
			log.Warnf("task log maintenance: %v", err)
		}
		d.mu.Unlock()
		select {
		case <-d.stopChannel():
			return
		case <-time.After(time.Minute):
		}
	}
}

var logDriver Driver
var logDriverOnce sync.Once
var logDriverErr error

func newFileLogDriver() (driver Driver, err error) {
	// driver
	driver = &FileLogDriver{
		logFileName: "log.txt",
		mu:          sync.Mutex{},
	}

	// init
	if err := driver.Init(); err != nil {
		return nil, err
	}

	return driver, nil
}

func GetFileLogDriver() (Driver, error) {
	logDriverOnce.Do(func() { logDriver, logDriverErr = newFileLogDriver() })
	return logDriver, logDriverErr
}
