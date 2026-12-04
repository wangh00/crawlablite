package log

import (
	"bytes"
	"fmt"
	"github.com/spf13/viper"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestTaskLogCapAndPaging(t *testing.T) {
	root := t.TempDir()
	viper.Set("log.path", root)
	viper.Set("log.maxTaskBytes", 2048)
	viper.Set("log.segmentBytes", 512)
	defer viper.Set("log.maxTaskBytes", nil)
	defer viper.Set("log.segmentBytes", nil)
	d := &FileLogDriver{logFileName: "log.txt", mu: sync.Mutex{}}
	id := "00112233445566778899aabb"
	for i := 0; i < 100; i++ {
		if e := d.WriteLine(id, fmt.Sprintf("line-%03d %s", i, strings.Repeat("中文", 12))); e != nil {
			t.Fatal(e)
		}
	}
	var output bytes.Buffer
	if e := d.StreamSnapshot(id, &output); e != nil {
		t.Fatal(e)
	}
	if output.Len() > 2048 || !strings.Contains(output.String(), "line-099") || strings.Contains(output.String(), "line-000") {
		t.Fatal("latest log window not retained")
	}
	page, e := d.ReadPage(id, 1, 10, true)
	if e != nil || !page.Meta.Rotated || page.Total < 1 {
		t.Fatal(page, e)
	}
	if e = d.WriteLine(id, "latest-after-limit"); e != nil {
		t.Fatal(e)
	}
	lines, e := d.Find(id, "", 0, 2000)
	if e != nil || !strings.Contains(strings.Join(lines, "\n"), "latest-after-limit") {
		t.Fatal("logging stopped after rotation", e)
	}
	if _, e = os.Stat(filepath.Join(root, id, "log.limit")); !os.IsNotExist(e) {
		t.Fatal("legacy stop marker was created")
	}
}
