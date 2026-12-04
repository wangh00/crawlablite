package argumenthints

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestEntryCandidates(t *testing.T) {
	for _, x := range []struct {
		command string
		want    []string
	}{
		{"python -u main.py --limit 5", []string{"main.py"}},
		{`"C:\Python\python.exe" -B "spider dir/main.py"`, []string{"spider dir/main.py"}},
		{"/usr/bin/python3.11 -I -X utf8 -W ignore main.py", []string{"main.py"}},
		{"python3 -OO -Xutf8 -Wignore -m app.entry", []string{"app/entry.py", "app/entry/__main__.py"}},
		{"py -3.11 main.py", []string{"main.py"}},
		{"python -- -script.py", []string{"-script.py"}},
		{"python --check-hash-based-pycs always main.py", []string{"main.py"}},
		{"python --check-hash-based-pycs=always main.py", []string{"main.py"}},
	} {
		got, e := EntryCandidates(x.command)
		if e != nil || !reflect.DeepEqual(got, x.want) {
			t.Fatalf("%q: %v %v; want %v", x.command, got, e, x.want)
		}
	}
	for _, bad := range []string{"", "bash -c 'python main.py'", "node main.py", "./main.py", "python -c 'print(1)'", "python -uc 'print(1)'", "python -V", "python -m ../secret", "python -m", "python -X", "python --", "python --unknown main.py", "python 'main.py", strings.Repeat("a", 4097)} {
		if _, e := EntryCandidates(bad); e == nil {
			t.Fatalf("unsupported command accepted: %q", bad)
		}
	}
}

func TestScanStaticSubprocessAndBoundaries(t *testing.T) {
	python, e := exec.LookPath("python")
	if e != nil {
		python, e = exec.LookPath("python3")
	}
	if e != nil {
		t.Skip("Python stdlib unavailable")
	}
	inspector := os.Getenv("CRAWLABLITE_TEST_INSPECTOR")
	if inspector == "" {
		inspector = "../../tools/inspect_argparse.py"
	}
	inspector, e = filepath.Abs(inspector)
	if e != nil {
		t.Fatal(e)
	}
	base := t.TempDir()
	root := filepath.Join(base, "crawler")
	if e := os.MkdirAll(root, 0700); e != nil {
		t.Fatal(e)
	}
	source := `from pathlib import Path
Path('EXECUTED').write_text('bad')
raise RuntimeError('never execute')
import argparse
p=argparse.ArgumentParser()
p.add_argument('--limit', default=0, type=int, help='最大条数')
`
	if e := os.WriteFile(filepath.Join(root, "main.py"), []byte(source), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.MkdirAll(filepath.Join(root, "app"), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(root, "app", "__main__.py"), []byte(source), 0600); e != nil {
		t.Fatal(e)
	}
	for _, command := range []string{"python -u main.py", "python -m app", "python " + `"` + filepath.ToSlash(filepath.Join(root, "main.py")) + `"`} {
		report, e := Scan(context.Background(), base, root, command, inspector, python)
		if e != nil || report.Status != "ok" || len(report.Arguments) != 1 {
			t.Fatalf("real scanner: %s %+v %v", command, report, e)
		}
		if report.Arguments[0].DefaultText != "0" || report.Arguments[0].Help != "最大条数" || report.ScannedAt.IsZero() || len(report.SourceSHA256) != 64 {
			t.Fatalf("lost declaration or metadata: %+v", report)
		}
	}
	if _, e := os.Stat(filepath.Join(root, "EXECUTED")); !os.IsNotExist(e) {
		t.Fatal("entry executed")
	}
	if e := os.WriteFile(filepath.Join(root, "app.py"), []byte("import argparse\np=argparse.ArgumentParser()\np.add_argument('--wrong-entry')"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(root, "app", "__init__.py"), []byte("raise RuntimeError('package must never be imported')"), 0600); e != nil {
		t.Fatal(e)
	}
	if report, e := Scan(context.Background(), base, root, "python -m app", inspector, python); e != nil || report.Entry != "app/__main__.py" {
		t.Fatal("package precedence or read-only module resolution failed", report, e)
	}
	other := filepath.Join(base, "other.py")
	if e := os.WriteFile(other, []byte(source), 0600); e != nil {
		t.Fatal(e)
	}
	for _, command := range []string{"python ../other.py", "python missing.py", "python " + `"` + filepath.ToSlash(other) + `"`} {
		report, e := Scan(context.Background(), base, root, command, inspector, python)
		if e != nil || report.Status != "unavailable" || len(report.Arguments) != 0 {
			t.Fatalf("outside/missing entry not blocked: %+v %v", report, e)
		}
	}
	if e := os.Symlink(other, filepath.Join(root, "link.py")); e == nil {
		report, e := Scan(context.Background(), base, root, "python link.py", inspector, python)
		if e != nil || report.Status != "unavailable" {
			t.Fatal("symlink accepted", report, e)
		}
	}
	report, e := Scan(context.Background(), base, root, "bash main.py", "absent-inspector", "absent-python")
	if e != nil || report.Status != "unsupported" {
		t.Fatal("unsupported command started inspector", report, e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e = Scan(ctx, base, root, "python main.py", inspector, python); e == nil {
		t.Fatal("cancellation ignored")
	}
	if _, e = Scan(context.Background(), base, root, "python main.py", inspector, "absent-python"); e == nil || strings.Contains(e.Error(), source) {
		t.Fatal("runtime error absent or leaked source", e)
	}
}

func TestBoundedOutput(t *testing.T) {
	b := &boundedBuffer{}
	if _, e := b.Write(make([]byte, 256*1024)); e != nil {
		t.Fatal(e)
	}
	if _, e := b.Write([]byte{1}); e == nil || b.Len() != 256*1024 {
		t.Fatal("unbounded inspector output")
	}
}
