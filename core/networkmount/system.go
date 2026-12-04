package networkmount

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type SystemDriver struct{}

func (SystemDriver) Capability() error {
	if runtime.GOOS != "linux" {
		return fail("unsupported", "网络挂载目前仅支持 Linux 执行节点")
	}
	for _, name := range []string{"mount.cifs", "mount", "umount", "nsenter", "python3"} {
		if _, e := exec.LookPath(name); e != nil {
			return fail("unsupported", "镜像缺少挂载工具，请更新包含 cifs-utils 的镜像")
		}
	}
	if _, e := os.Stat("/run/crawlablite-host-netns"); e != nil {
		return fail("unsupported", "宿主机网络命名空间尚未映射，请按部署说明重建启用挂载的容器")
	}
	b, e := os.ReadFile("/proc/self/status")
	if e != nil {
		return fail("unsupported", "无法检测容器挂载能力")
	}
	capable := false
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "CapEff:") {
			n, e := strconv.ParseUint(strings.TrimSpace(strings.TrimPrefix(line, "CapEff:")), 16, 64)
			capable = e == nil && n&(1<<21) != 0 && n&(1<<2) != 0
		}
	}
	if !capable {
		return fail("unsupported", "容器尚未启用挂载能力，请按部署说明初始化后重建一次容器")
	}
	b, e = os.ReadFile("/proc/filesystems")
	if e != nil || !strings.Contains(string(b), "cifs") {
		return fail("unsupported", "宿主机尚未启用 CIFS 内核支持，请先执行挂载初始化脚本")
	}
	return nil
}
func ParseMountInfo(reader io.Reader) ([]MountInfo, error) {
	rows := []MountInfo{}
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	unescape := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)
	for scanner.Scan() {
		parts := strings.SplitN(scanner.Text(), " - ", 2)
		if len(parts) != 2 {
			return nil, fail("inspect_failed", "无法解析实际挂载信息")
		}
		left, right := strings.Fields(parts[0]), strings.Fields(parts[1])
		if len(left) < 6 || len(right) < 3 {
			return nil, fail("inspect_failed", "无法解析实际挂载信息")
		}
		id, e := strconv.Atoi(left[0])
		if e != nil || id <= 0 {
			return nil, fail("inspect_failed", "无法解析实际挂载标识")
		}
		r := MountInfo{ID: id, Target: unescape.Replace(left[4]), Source: unescape.Replace(right[1]), Root: unescape.Replace(left[3]), FSType: right[0]}
		for _, opt := range strings.Split(left[5], ",") {
			if opt == "ro" {
				r.ReadOnly = true
			}
		}
		for _, opt := range left[6:] {
			if strings.HasPrefix(opt, "shared:") {
				r.Shared = true
			}
			if strings.HasPrefix(opt, "master:") {
				r.Slave = true
			}
		}
		rows = append(rows, r)
	}
	if scanner.Err() != nil {
		return nil, fail("inspect_failed", "无法读取实际挂载信息")
	}
	return rows, nil
}

// Consumers only inspect the Docker-provided read-only/slave root. They need
// neither mount capability, the host network namespace, nor NAS credentials.
func (d SystemDriver) PrepareConsumer(ctx context.Context, root string) error {
	if runtime.GOOS != "linux" {
		return fail("unsupported", "共享挂载仅支持 Linux Docker 节点")
	}
	rows, e := d.Mounts()
	if e != nil {
		return e
	}
	for _, row := range rows {
		if row.Target == root && row.ReadOnly && row.Slave && !row.Shared && row.FSType != "cifs" {
			return nil
		}
	}
	return fail("unavailable", "Worker 未配置只读根目录和单向挂载传播，请按本机启动配置重建")
}
func (SystemDriver) Mounts() ([]MountInfo, error) {
	f, e := os.Open("/proc/self/mountinfo")
	if e != nil {
		return nil, fail("inspect_failed", "无法读取实际挂载信息")
	}
	defer f.Close()
	return ParseMountInfo(f)
}

type boundedOutput struct {
	mu     sync.Mutex
	buffer bytes.Buffer
}

func (b *boundedOutput) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := len(p)
	left := 8192 - b.buffer.Len()
	if left > 0 {
		if left > n {
			left = n
		}
		b.buffer.Write(p[:left])
	}
	return n, nil
}
func (b *boundedOutput) String() string { b.mu.Lock(); defer b.mu.Unlock(); return b.buffer.String() }

// Bound latency AND the number of helpers waiting in uninterruptible NAS I/O.
var commandSlots = make(chan struct{}, 4)
var uncertainCommands atomic.Int64

// An expired syscall may still be waiting in kernel I/O. Do not let a second
// mutation or a new task race a late mount/unmount after the HTTP response.
func (SystemDriver) Pending() bool { return uncertainCommands.Load() != 0 }

func command(ctx context.Context, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	select {
	case commandSlots <- struct{}{}:
	case <-ctx.Done():
		return "", fail("timeout", "系统仍在等待 NAS 操作返回，请稍后刷新检查")
	}
	cmd := exec.CommandContext(ctx, name, args...)
	configureProcess(cmd)
	cmd.WaitDelay = 2 * time.Second
	cmd.Env = []string{"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin", "LANG=C.UTF-8", "LC_ALL=C.UTF-8"}
	out := &boundedOutput{}
	cmd.Stdout = out
	cmd.Stderr = out
	if e := cmd.Start(); e != nil {
		<-commandSlots
		return out.String(), e
	}
	done := make(chan error, 1)
	var state atomic.Int32 // 0: running, 1: timed out but alive, 2: reaped
	go func() {
		e := cmd.Wait()
		if state.Swap(2) == 1 {
			uncertainCommands.Add(-1)
		}
		<-commandSlots
		done <- e
	}()
	select {
	case e := <-done:
		if ctx.Err() == nil {
			return out.String(), e
		}
	case <-ctx.Done():
	}
	uncertainCommands.Add(1)
	if !state.CompareAndSwap(0, 1) {
		uncertainCommands.Add(-1)
	}
	return out.String(), fail("timeout", "NAS 操作超时；请刷新检查实际挂载状态，不要连续重复提交")
}

// Never return mount stderr: it can contain server-supplied strings or account
// information. Only a small, stable diagnostic code crosses the HTTP boundary.
func commandError(out string, e error) error {
	if e == nil {
		return nil
	}
	if ErrorCode(e) == "timeout" {
		return e
	}
	s := strings.ToLower(out)
	switch {
	case strings.Contains(s, "permission denied"), strings.Contains(s, "logon failure"), strings.Contains(s, "error(13)"):
		return fail("needs_auth", "共享访问被拒绝，请检查 NAS 账号和目录读写权限")
	case strings.Contains(s, "operation not permitted"):
		return fail("unavailable", "容器挂载被系统拒绝，请检查挂载能力与安全配置")
	case strings.Contains(s, "unable to apply new capability set"):
		return fail("unavailable", "SMB 挂载工具缺少所需能力，请按部署说明重建启用挂载的容器")
	case strings.Contains(s, "busy"):
		return fail("busy", "目录正在被使用，无法卸载；请先停止访问该目录的程序")
	case strings.Contains(s, "no route"), strings.Contains(s, "host is down"), strings.Contains(s, "network is unreachable"), strings.Contains(s, "connection refused"), strings.Contains(s, "could not resolve"):
		return fail("network_failed", "无法连接 NAS，请检查地址、网络和 SMB 服务")
	case strings.Contains(s, "error(2)"), strings.Contains(s, "no such file"):
		return fail("not_found", "共享目录不存在或路径无法访问，请检查原路径")
	default:
		return fail("operation_failed", "挂载操作失败，请检查 NAS 路径、SMB 协议和系统挂载配置")
	}
}
func (d SystemDriver) Prepare(ctx context.Context, root, work string) error {
	rows, e := d.Mounts()
	if e != nil {
		return e
	}
	shared := false
	for _, r := range rows {
		if r.Target == root && r.Shared && r.FSType != "cifs" {
			shared = true
		}
	}
	if !shared {
		return fail("unavailable", "统一挂载目录未配置共享传播，请按部署说明初始化后重建一次容器")
	}
	view := filepath.Join(work, "view")
	if e = os.MkdirAll(view, 0700); e != nil {
		return fail("state_failed", "无法准备本机挂载工作目录")
	}
	bound := false
	for _, r := range rows {
		if r.Target == view {
			bound = true
		}
	}
	if !bound {
		out, e := command(ctx, "mount", "--bind", root, view)
		if e != nil {
			return commandError(out, e)
		}
	}
	for _, args := range [][]string{{"--make-rprivate", view}, {"-o", "remount,bind,rw", view}, {"-o", "remount,bind,ro", root}} {
		out, e := command(ctx, "mount", args...)
		if e != nil {
			return commandError(out, e)
		}
	}
	return nil
}
func (SystemDriver) Mount(ctx context.Context, source, target, credential string, readOnly bool) error {
	parts := strings.Split(source[2:], "/")
	// A verification must establish a fresh server connection, not inherit a
	// different mount's authenticated socket when testing changed credentials.
	opts := "credentials=" + credential + ",iocharset=utf8,nosuid,nodev,noexec,nosharesock"
	// Resolve in the container, but establish the CIFS transport in the stable
	// host network namespace so it survives removal of the container network.
	resolveCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	ips, e := net.DefaultResolver.LookupIP(resolveCtx, "ip4", parts[0])
	if e != nil || len(ips) == 0 {
		return fail("network_failed", "无法解析 NAS 地址，请检查主机名或使用局域网 IP")
	}
	opts += ",ip=" + ips[0].String()
	if readOnly {
		opts += ",ro"
	} else {
		opts += ",rw"
	}
	// Pass the full UNC to mount.cifs: the helper derives prefixpath from it.
	// Passing only //host/share can override an explicit prefixpath option.
	out, e := command(ctx, "nsenter", "--net=/run/crawlablite-host-netns", "--", "mount.cifs", source, target, "-o", opts)
	return commandError(out, e)
}
func (SystemDriver) Unmount(ctx context.Context, target string) error {
	out, e := command(ctx, "umount", "--", target)
	return commandError(out, e)
}
func (SystemDriver) Move(ctx context.Context, from, to string) error {
	out, e := command(ctx, "mount", "--move", from, to)
	return commandError(out, e)
}
func (SystemDriver) Bind(ctx context.Context, from, to string) error {
	out, e := command(ctx, "mount", "--bind", from, to)
	if e != nil {
		return commandError(out, e)
	}
	out, e = command(ctx, "mount", "--make-private", to)
	return commandError(out, e)
}

const probeScript = `import os,sys,uuid,signal
target,write=sys.argv[1:]
probe=None
def stop(*_): raise TimeoutError()
signal.signal(signal.SIGTERM,stop)
try:
    with os.scandir(target) as entries: next(entries,None)
    if write=='1':
        probe=os.path.join(target,'.crawlablite-write-test-'+uuid.uuid4().hex)
        fd=os.open(probe,os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600)
        with os.fdopen(fd,'wb') as f:
            f.write(b'crawlablite mount write check\n');f.flush();os.fsync(f.fileno())
        os.unlink(probe);probe=None
    print('ok')
except Exception:
    print('probe_failed');sys.exit(1)
finally:
    if probe:
        try: os.unlink(probe)
        except Exception: print('cleanup_failed:'+os.path.basename(probe))
`

func (SystemDriver) Probe(ctx context.Context, target string, write bool) error {
	w := "0"
	if write {
		w = "1"
	}
	out, e := command(ctx, "python3", "-I", "-c", probeScript, target, w)
	if e == nil {
		return nil
	}
	if ErrorCode(e) == "timeout" {
		return e
	}
	if strings.Contains(out, "cleanup_failed:") {
		return fail("probe_failed", "验证失败，测试文件可能尚未清理；请检查 NAS 中 .crawlablite-write-test- 开头的文件")
	}
	if write {
		return fail("probe_failed", "目录读写验证失败，请检查 NAS 权限；没有修改已有业务文件")
	}
	return fail("probe_failed", "目录读取验证失败，请检查 NAS 连接和访问权限")
}

var defaultOnce sync.Once
var defaultManager *Manager

func Default() *Manager {
	defaultOnce.Do(func() {
		root := os.Getenv("CRAWLABLITE_MOUNTS_ROOT")
		if root == "" {
			root = "/mnt/storage"
		}
		state := os.Getenv("CRAWLABLITE_MOUNTS_STATE")
		if state == "" {
			state = "/var/lib/crawlablite-mount-state"
		}
		enabled := os.Getenv("CRAWLABLITE_MOUNTS_ENABLED") == "1"
		runtimeDir := os.Getenv("CRAWLABLITE_MOUNTS_RUNTIME")
		if runtimeDir == "" {
			runtimeDir = "/var/lib/crawlablite-mount-runtime"
		}
		defaultManager = New(Options{Enabled: enabled, Root: root, StateDir: state, WorkDir: "/run/crawlablite-mounts", RuntimeDir: runtimeDir, Consumer: os.Getenv("CRAWLABLITE_MOUNTS_ROLE") == "consumer"}, SystemDriver{})
	})
	return defaultManager
}
