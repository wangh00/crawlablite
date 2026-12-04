package networkmount

import (
	"net"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var aliasPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,47}$`)
var hostPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9.-]{0,252}$`)

func ValidAlias(s string) bool { return aliasPattern.MatchString(s) }
func cleanText(s string, max int) bool {
	return len(s) <= max && utf8.ValidString(s) && !strings.ContainsFunc(s, unicode.IsControl)
}

// NormalizeSource accepts UNC and //host/share[/subdirectory], not arbitrary
// mount options, URLs, credentials, traversal, ports or local filesystem paths.
func NormalizeSource(value string) (string, error) {
	s := strings.ReplaceAll(strings.TrimSpace(value), `\`, "/")
	if len(s) > 700 || !strings.HasPrefix(s, "//") || !cleanText(s, 700) {
		return "", fail("invalid", "请填写 SMB 共享路径，例如 \\\\192.168.110.10\\shared")
	}
	parts := strings.Split(strings.TrimSuffix(s[2:], "/"), "/")
	if len(parts) < 2 || !hostPattern.MatchString(parts[0]) || strings.Contains(parts[0], "..") {
		return "", fail("invalid", "无效的共享服务器地址")
	}
	if ip := net.ParseIP(parts[0]); ip == nil && strings.Trim(parts[0], "0123456789.") == "" {
		return "", fail("invalid", "无效的 IP 地址")
	}
	for _, p := range parts[1:] {
		if p == "" || p == "." || p == ".." || strings.TrimSpace(p) != p || strings.ContainsAny(p, ",;?*:\"<>|%") {
			return "", fail("invalid", "共享名称或子目录无效；不允许路径跳转或挂载选项")
		}
	}
	parts[0] = strings.ToLower(parts[0])
	return "//" + strings.Join(parts, "/"), nil
}
func publicSource(s string) string { return strings.ReplaceAll(s, "/", `\`) }
func sameSource(a, b string) bool {
	x, e := NormalizeSource(a)
	if e != nil {
		return false
	}
	y, e := NormalizeSource(b)
	if e != nil {
		return false
	}
	xs, ys := strings.Split(x[2:], "/"), strings.Split(y[2:], "/")
	return len(xs) == len(ys) && strings.EqualFold(xs[0], ys[0]) && strings.EqualFold(xs[1], ys[1]) && strings.Join(xs[2:], "/") == strings.Join(ys[2:], "/")
}
func validateInput(in Input) (Input, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Alias = strings.TrimSpace(in.Alias)
	in.Key = strings.TrimSpace(in.Key)
	if in.Key == "" {
		in.Key = in.Alias
	}
	if !ValidAlias(in.Key) {
		return in, fail("invalid", "挂载标识须为小写字母、数字、下划线或连字符，最多48位")
	}
	in.Username = strings.TrimSpace(in.Username)
	in.Domain = strings.TrimSpace(in.Domain)
	if !cleanText(in.Name, 100) || !ValidAlias(in.Alias) {
		return in, fail("invalid", "请填写挂载目录名（小写字母、数字、下划线或连字符，最多48位）")
	}
	var e error
	in.Source, e = NormalizeSource(in.Source)
	if e != nil {
		return in, e
	}
	if !cleanText(in.Username, 256) || !cleanText(in.Domain, 256) || (in.Password != nil && !cleanText(*in.Password, 2048)) {
		return in, fail("invalid", "账号、密码或域格式无效，不允许换行或控制字符")
	}
	if in.ReadOnly && in.TestWrite {
		return in, fail("invalid", "只读挂载不能进行写入验证")
	}
	return in, nil
}
func directAlias(root, target string) (string, bool) {
	r, e := filepath.Rel(filepath.Clean(root), filepath.Clean(target))
	if e != nil || !ValidAlias(r) || filepath.Dir(r) != "." {
		return "", false
	}
	return r, true
}
func mountSource(info MountInfo) string {
	s := info.Source
	if info.Root != "" && info.Root != "/" {
		s = strings.TrimSuffix(s, "/") + "/" + strings.TrimPrefix(path.Clean(info.Root), "/")
	}
	return s
}
