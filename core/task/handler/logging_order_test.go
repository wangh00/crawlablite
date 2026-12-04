package handler

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestOrderedOutputHelper(t *testing.T) {
	if os.Getenv("CRAWLABLITE_TEST_LOG_HELPER") != "1" {
		return
	}
	for i := 0; i < 7000; i++ {
		fmt.Fprintf(os.Stdout, "OUT_%04d %s\n", i, strings.Repeat("payload", 20))
	}
	fmt.Fprintln(os.Stderr, "TAIL_STDERR_AFTER_FLOOD")
	os.Exit(0)
}
func TestTaskLoggingUsesOneOrderedPipe(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run", "^TestOrderedOutputHelper$")
	cmd.Env = append(os.Environ(), "CRAWLABLITE_TEST_LOG_HELPER=1")
	r := &RunnerV2{cmd: cmd, bufferSize: 64 * 1024}
	r.configureLogging()
	if cmd.Stderr != cmd.Stdout {
		t.Fatal("streams are not merged")
	}
	if e := cmd.Start(); e != nil {
		t.Fatal(e)
	}
	var b bytes.Buffer
	if _, e := io.Copy(&b, r.scannerStdout); e != nil {
		t.Fatal(e)
	}
	if e := cmd.Wait(); e != nil {
		t.Fatal(e)
	}
	if !strings.HasSuffix(b.String(), "TAIL_STDERR_AFTER_FLOOD\n") || strings.LastIndex(b.String(), "OUT_6999") > strings.LastIndex(b.String(), "TAIL_STDERR_AFTER_FLOOD") {
		t.Fatal("final stderr was reordered before buffered stdout")
	}
}
