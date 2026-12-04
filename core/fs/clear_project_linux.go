//go:build linux

package fs

import (
	"bufio"
	"errors"
	"io"
	"os"
	"strings"
)

func checkProjectMounts(root string) error {
	f, err := os.Open("/proc/self/mountinfo")
	if err != nil {
		return errors.New("无法检查项目内的挂载点，未执行清空")
	}
	defer f.Close()
	return projectMountsFrom(root, f)
}

func projectMountsFrom(root string, reader io.Reader) error {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	unescape := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)
	for scanner.Scan() {
		parts := strings.SplitN(scanner.Text(), " - ", 2)
		fields := strings.Fields(parts[0])
		if len(parts) != 2 || len(fields) < 6 {
			return errors.New("挂载信息异常，未执行清空")
		}
		target := unescape.Replace(fields[4])
		if target == root || strings.HasPrefix(target, root+"/") {
			return errors.New("项目目录包含挂载点，请先移出或卸载，避免删除外部共享文件")
		}
	}
	if scanner.Err() != nil {
		return errors.New("无法读取挂载信息，未执行清空")
	}
	return nil
}
