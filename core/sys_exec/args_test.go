package sys_exec

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestSplitCommand(t *testing.T) {
	cases := []struct {
		input string
		want  []string
	}{
		{`python main.py --name "中文 名称"`, []string{"python", "main.py", "--name", "中文 名称"}},
		{`python main.py --value ''`, []string{"python", "main.py", "--value", ""}},
		{`python main.py 'a; rm -rf /'`, []string{"python", "main.py", "a; rm -rf /"}},
		{`python main.py C:\projects\file.py`, []string{"python", "main.py", `C:\projects\file.py`}},
		{`python main.py --x "a\"b"`, []string{"python", "main.py", "--x", `a"b`}},
	}
	for _, c := range cases {
		got, err := SplitCommand(c.input)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Fatalf("%q: %v %v", c.input, got, err)
		}
	}
	for _, input := range []string{"", `python "oops`, "python\x00main.py"} {
		if _, err := SplitCommand(input); err == nil {
			t.Fatalf("expected error: %q", input)
		}
	}
}
func TestBuildCmdNeverUsesImplicitShell(t *testing.T) {
	cmd, err := BuildCmd(`python main.py && echo example`)
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Args[2] != "&&" {
		t.Fatal(cmd.Args)
	}
}

func TestValidateArguments(t *testing.T) {
	if err := ValidateArguments([]string{"中文 空格", ""}); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"a\x00b"}, make([]string, 257), {strings.Repeat("a", 65537)}} {
		if err := ValidateArguments(args); err == nil {
			t.Fatal("invalid vector accepted")
		}
	}
}
func TestProcessArgumentBoundaries(t *testing.T) {
	cmd, err := BuildCmd(strconv.Quote(os.Args[0]) + " -test.run=TestArgumentHelper --")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"中文 空格", "a; echo example", ""}
	cmd.Args = append(cmd.Args, want...)
	cmd.Env = append(os.Environ(), "CRAWLABLITE_ARG_HELPER=1")
	output, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(output, &got); err != nil {
		t.Fatal(err, string(output))
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
}
func TestArgumentHelper(t *testing.T) {
	if os.Getenv("CRAWLABLITE_ARG_HELPER") != "1" {
		return
	}
	for i, arg := range os.Args {
		if arg == "--" {
			data, _ := json.Marshal(os.Args[i+1:])
			fmt.Println(string(data))
			os.Exit(0)
		}
	}
	os.Exit(1)
}
