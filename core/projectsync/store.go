package projectsync

import (
	projectfs "crawlablite.local/core/fs"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

type Record struct {
	Version    int      `json:"version"`
	SpiderID   string   `json:"spider_id"`
	Release    string   `json:"release_id"`
	BundleHash string   `json:"bundle_sha256"`
	Base       string   `json:"base_revision"`
	Result     string   `json:"result_revision"`
	Status     string   `json:"status"`
	Kind       string   `json:"kind"`
	RollbackOf string   `json:"rollback_of,omitempty"`
	Actor      string   `json:"actor"`
	Created    string   `json:"created_at"`
	Changes    []Change `json:"changes"`
	Warning    string   `json:"warning,omitempty"`
}

type Store struct {
	Workspace, ID string
	afterWrite    func(int) error // Test-only fault boundary; never set by production.
}

func historyRoot(workspace, id string, create bool) (string, error) {
	if workspace == "" || !identifier.MatchString(id) || id == strings.Repeat("0", 24) {
		return "", errors.New("未配置有效工作区或爬虫 ID")
	}
	base, err := filepath.Abs(workspace)
	if err != nil {
		return "", err
	}
	if base == filepath.VolumeName(base)+string(os.PathSeparator) {
		return "", errors.New("工作区不能是文件系统根目录")
	}
	fi, err := os.Lstat(base)
	if os.IsNotExist(err) && !create {
		return "", nil
	}
	if err != nil || !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("工作区必须是普通目录")
	}
	p := base
	for _, name := range []string{".crawlablite-project-sync", id} {
		p = filepath.Join(p, name)
		if create {
			if err = os.Mkdir(p, 0700); err != nil && !os.IsExist(err) {
				return "", err
			}
		}
		fi, err = os.Lstat(p)
		if os.IsNotExist(err) && !create {
			return "", nil
		}
		if err != nil || !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("发布记录目录异常；禁止跟随链接")
		}
	}
	return p, nil
}

func (s Store) History() ([]Record, error) {
	root, err := historyRoot(s.Workspace, s.ID, false)
	if err != nil || root == "" {
		return []Record{}, err
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	if len(entries) > 64 {
		return nil, errors.New("发布记录过多，请管理员检查记录目录")
	}
	out := []Record{}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".prepare-") {
			continue
		}
		if !ReleaseID.MatchString(entry.Name()) || !entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
			return nil, ErrRecovery
		}
		raw, _, e := readRegular(filepath.Join(root, entry.Name(), "record.json"), MaxManifestBytes)
		if e != nil {
			return nil, ErrRecovery
		}
		var r Record
		if e = StrictJSON(raw, &r); e != nil || r.Version != Version || r.SpiderID != s.ID || r.Release != entry.Name() || !hashPattern.MatchString(r.Base) || !hashPattern.MatchString(r.Result) || !hashPattern.MatchString(r.BundleHash) || len(r.Changes) == 0 || len(r.Changes) > MaxFiles {
			return nil, ErrRecovery
		}
		paths := map[string]bool{}
		for _, c := range r.Changes {
			if ValidatePath(c.Path) != nil || paths[c.Path] || (c.Before == nil && c.After == nil) {
				return nil, ErrRecovery
			}
			paths[c.Path] = true
			for _, f := range []*File{c.Before, c.After} {
				if f != nil && (f.Path != c.Path || validateFiles([]File{*f}) != nil) {
					return nil, ErrRecovery
				}
			}
		}
		switch r.Status {
		case "prepared", "applying", "succeeded", "reverted", "recovery_required":
		default:
			return nil, ErrRecovery
		}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Created == out[j].Created {
			return out[i].Release > out[j].Release
		}
		return out[i].Created > out[j].Created
	})
	return out, nil
}

// CheckReady is deliberately cheap and also used by dispatch after a restart.
// A crash can leave an "applying" journal; no task may run mixed source code.
func CheckReady(workspace, id string) error {
	if workspace == "" {
		return nil
	} // No historical state in legacy unconfigured tests.
	history, err := (Store{Workspace: workspace, ID: id}).History()
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, r := range history {
		if r.Status != "succeeded" && r.Status != "reverted" {
			return ErrRecovery
		}
	}
	return nil
}

func (s Store) Find(id string) (*Record, error) {
	if !ReleaseID.MatchString(id) {
		return nil, errors.New("无效发布 ID")
	}
	h, err := s.History()
	if err != nil {
		return nil, err
	}
	for _, r := range h {
		if r.Release == id {
			return &r, nil
		}
	}
	return nil, nil
}

func ensureDir(root, rel string) (string, error) {
	p := root
	fi, err := os.Lstat(p)
	if err != nil || !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("目录不可用或包含链接")
	}
	if rel == "." || rel == "" {
		return root, nil
	}
	for _, part := range strings.Split(filepath.ToSlash(rel), "/") {
		if part == "" || part == "." || part == ".." {
			return "", errors.New("目录越界")
		}
		p = filepath.Join(p, part)
		if err = os.Mkdir(p, 0755); err != nil && !os.IsExist(err) {
			return "", err
		}
		fi, err = os.Lstat(p)
		if err != nil || !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("目录包含链接或同名文件")
		}
	}
	return p, nil
}

func syncDir(p string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	f, err := os.Open(p)
	if err != nil {
		return err
	}
	defer f.Close()
	return f.Sync()
}

func atomicWrite(p string, b []byte, mode os.FileMode) error {
	if fi, e := os.Lstat(p); e == nil && !fi.Mode().IsRegular() {
		return errors.New("目标不是普通文件")
	} else if e != nil && !os.IsNotExist(e) {
		return e
	}
	f, err := os.CreateTemp(filepath.Dir(p), ".crawlablite-txn-")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if err = f.Chmod(mode); err == nil {
		_, err = f.Write(b)
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err = os.Rename(name, p); err != nil {
		return err
	}
	return syncDir(filepath.Dir(p))
}

func writeRecord(root string, r *Record) error {
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	if len(b) > MaxManifestBytes {
		return errors.New("发布日志超过 8 MiB，请缩小本次变更范围")
	}
	return atomicWrite(filepath.Join(root, "record.json"), b, 0600)
}

func (s Store) Preview(b *Bundle) (Manifest, []Change, error) {
	if err := CheckReady(s.Workspace, s.ID); err != nil {
		return Manifest{}, nil, err
	}
	m, _, err := Snapshot(s.Workspace, s.ID, false)
	if err != nil {
		return Manifest{}, nil, err
	}
	return Plan(m, b)
}

func (s Store) Publish(b *Bundle, actor string) (*Record, error) {
	return s.publish(b, actor, "publish", "")
}

func (s Store) publish(b *Bundle, actor, kind, rollbackOf string) (*Record, error) {
	// Preview bundles intentionally contain metadata only. They must never be
	// mistaken for complete publication payloads, even by an internal caller.
	if b == nil || b.Data == nil || b.Version != Version || !hashPattern.MatchString(b.Hash) || len(b.Data) != len(b.Files) {
		return nil, errors.New("发布缺少完整的源码内容，未修改文件")
	}
	if err := validateFiles(b.Files); err != nil {
		return nil, err
	}
	for _, f := range b.Files {
		data, ok := b.Data[f.Path]
		if !ok || int64(len(data)) != f.Size || digest(data) != f.SHA256 {
			return nil, errors.New("发布源码大小或 SHA256 未通过校验，未修改文件")
		}
	}
	projectfs.SourceGate.Lock()
	defer projectfs.SourceGate.Unlock()
	if err := s.cleanPreparations(); err != nil {
		return nil, err
	}
	old, err := s.Find(b.Release)
	if err != nil {
		return nil, err
	}
	if old != nil {
		if old.BundleHash != b.Hash {
			return nil, errors.New("发布 ID 已被不同内容使用")
		}
		if old.Status == "succeeded" {
			return old, nil
		}
		return nil, ErrRecovery
	}
	if err = CheckReady(s.Workspace, s.ID); err != nil {
		return nil, err
	}
	current, data, err := sourceSnapshot(s.Workspace, s.ID, true)
	if err != nil {
		return nil, err
	}
	next, changes, err := Plan(current, b)
	if err != nil {
		return nil, err
	}
	root, err := rootPath(s.Workspace, s.ID)
	if err != nil {
		return nil, err
	}
	if _, err = os.Stat(root); os.IsNotExist(err) {
		if err = os.Mkdir(root, 0755); err != nil {
			return nil, err
		}
	}
	history, err := historyRoot(s.Workspace, s.ID, true)
	if err != nil {
		return nil, err
	}
	tmp, err := os.MkdirTemp(history, ".prepare-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp) // A derived, same-parent staging directory only.
	for _, c := range changes {
		if c.Before != nil {
			parent, err := ensureDir(tmp, filepath.Join("before", filepath.Dir(c.Path)))
			if err != nil {
				return nil, err
			}
			if err = atomicWrite(filepath.Join(parent, filepath.Base(c.Path)), data[c.Path], 0600); err != nil {
				return nil, err
			}
		}
	}
	r := &Record{Version: Version, SpiderID: s.ID, Release: b.Release, BundleHash: b.Hash, Base: current.Revision, Result: next.Revision, Status: "prepared", Kind: kind, RollbackOf: rollbackOf, Actor: actor, Created: time.Now().UTC().Format(time.RFC3339Nano), Changes: changes}
	if err = writeRecord(tmp, r); err != nil {
		return nil, err
	}
	releaseDir := filepath.Join(history, b.Release)
	if err = os.Rename(tmp, releaseDir); err != nil {
		return nil, err
	}
	if err = syncDir(history); err != nil {
		return nil, err
	}
	r.Status = "applying"
	if err = writeRecord(releaseDir, r); err != nil {
		return nil, err
	}
	// Detect out-of-band edits before the first source write, too. Platform writes
	// are serialized by the gate; filesystem/SSH edits remain outside our contract.
	verified, _, err := sourceSnapshot(s.Workspace, s.ID, false)
	if err == nil && verified.Revision != current.Revision {
		err = ErrConflict
	}
	if err == nil {
		for i, c := range changes {
			if err = applyFile(root, c.Path, c.After, b.Data[c.Path]); err != nil {
				break
			}
			if s.afterWrite != nil {
				if err = s.afterWrite(i + 1); err != nil {
					break
				}
			}
		}
	}
	if err == nil {
		verified, _, err = sourceSnapshot(s.Workspace, s.ID, false)
		if err == nil && verified.Revision != next.Revision {
			err = errors.New("发布后源码校验不一致")
		}
	}
	if err == nil {
		r.Status = "succeeded"
		err = writeRecord(releaseDir, r)
	}
	if err != nil {
		cause := err
		if restoreErr := s.restore(r, releaseDir); restoreErr != nil {
			r.Status = "recovery_required"
			_ = writeRecord(releaseDir, r)
			return nil, fmt.Errorf("%w；自动恢复未完成，请 recover", ErrRecovery)
		}
		r.Status = "reverted"
		if e := writeRecord(releaseDir, r); e != nil {
			return nil, ErrRecovery
		}
		_ = s.prune()
		return nil, fmt.Errorf("发布未完成，已恢复原文件: %w", cause)
	}
	if err = s.prune(); err != nil {
		r.Warning = "发布成功，但旧备份清理失败；请检查磁盘空间"
		_ = writeRecord(releaseDir, r)
	}
	return r, nil
}

func applyFile(root, p string, f *File, data []byte) error {
	if err := ValidatePath(p); err != nil {
		return err
	}
	parent, err := ensureDir(root, filepath.Dir(filepath.FromSlash(p)))
	if err != nil {
		return err
	}
	target := filepath.Join(parent, filepath.Base(p))
	if f != nil {
		return atomicWrite(target, data, os.FileMode(f.Mode))
	}
	fi, err := os.Lstat(target)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() {
		return errors.New("拒绝删除非普通文件")
	}
	if err = os.Remove(target); err != nil {
		return err
	}
	if err = syncDir(parent); err != nil {
		return err
	}
	// Empty source directories have no execution meaning. Never recurse/delete
	// a directory with runtime/excluded content in it.
	for p := parent; p != root && p != filepath.Dir(p); p = filepath.Dir(p) {
		if os.Remove(p) != nil {
			break
		}
	}
	return nil
}

func (s Store) restore(r *Record, releaseDir string) error {
	root, err := rootPath(s.Workspace, s.ID)
	if err != nil {
		return err
	}
	backups := map[string][]byte{}
	// Verify every backup and all touched current files before restoring anything.
	for _, c := range r.Changes {
		if c.Before != nil {
			p := filepath.Join(releaseDir, "before", filepath.FromSlash(c.Path))
			if err = rejectParentLinks(releaseDir, p); err != nil {
				return err
			}
			b, _, e := readRegular(p, MaxFileBytes)
			if e != nil || digest(b) != c.Before.SHA256 {
				return errors.New("备份校验失败，未强行恢复")
			}
			backups[c.Path] = b
		}
		p := filepath.Join(root, filepath.FromSlash(c.Path))
		if err = rejectParentLinks(root, p); err != nil {
			return err
		}
		b, fi, e := readRegular(p, MaxFileBytes)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return e
		}
		mode := uint32(0644)
		if fi.Mode()&0111 != 0 {
			mode = 0755
		}
		matches := func(f *File) bool {
			return f != nil && f.SHA256 == digest(b) && f.Size == int64(len(b)) && f.Mode == mode
		}
		if !matches(c.Before) && !matches(c.After) {
			return errors.New("发布期间文件被外部修改，拒绝覆盖，请人工核对")
		}
	}
	for i := len(r.Changes) - 1; i >= 0; i-- {
		c := r.Changes[i]
		if err = applyFile(root, c.Path, c.Before, backups[c.Path]); err != nil {
			return err
		}
	}
	m, _, err := sourceSnapshot(s.Workspace, s.ID, false)
	if err != nil {
		return err
	}
	if m.Revision != r.Base {
		return errors.New("恢复后仍有外部修改，请人工核对")
	}
	return nil
}

func rejectParentLinks(root, target string) error {
	rel, err := filepath.Rel(root, filepath.Dir(target))
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return errors.New("路径越界")
	}
	p := root
	for _, part := range strings.Split(rel, string(os.PathSeparator)) {
		if part == "." {
			continue
		}
		p = filepath.Join(p, part)
		fi, e := os.Lstat(p)
		if os.IsNotExist(e) {
			return nil
		}
		if e != nil || !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
			return errors.New("路径父级含链接或非目录")
		}
	}
	return nil
}

func (s Store) Recover(id string) (*Record, error) {
	projectfs.SourceGate.Lock()
	defer projectfs.SourceGate.Unlock()
	if err := s.cleanPreparations(); err != nil {
		return nil, err
	}
	r, err := s.Find(id)
	if err != nil || r == nil {
		if err == nil {
			err = errors.New("发布记录不存在")
		}
		return nil, err
	}
	if r.Status == "succeeded" || r.Status == "reverted" {
		return r, nil
	}
	history, err := historyRoot(s.Workspace, s.ID, false)
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(history, id)
	if err = s.restore(r, dir); err != nil {
		return nil, err
	}
	r.Status = "reverted"
	if err = writeRecord(dir, r); err != nil {
		return nil, err
	}
	_ = s.prune()
	return r, nil
}

func (s Store) Rollback(id, expected, operation, actor string) (*Record, error) {
	if !ReleaseID.MatchString(operation) || !hashPattern.MatchString(expected) {
		return nil, errors.New("回滚参数无效")
	}
	r, err := s.Find(id)
	if err != nil || r == nil {
		if err == nil {
			err = errors.New("备份不存在或超出最近 5 次保留范围")
		}
		return nil, err
	}
	if r.Status != "succeeded" || expected != r.Result {
		return nil, ErrConflict
	}
	meta := BundleManifest{Version: Version, SpiderID: s.ID, Release: operation, Base: expected, Files: []File{}, Deletes: []string{}}
	data := map[string][]byte{}
	history, err := historyRoot(s.Workspace, s.ID, false)
	if err != nil {
		return nil, err
	}
	for _, c := range r.Changes {
		if c.Before == nil {
			meta.Deletes = append(meta.Deletes, c.Path)
		} else {
			p := filepath.Join(history, id, "before", filepath.FromSlash(c.Path))
			if err = rejectParentLinks(history, p); err != nil {
				return nil, err
			}
			b, _, e := readRegular(p, MaxFileBytes)
			if e != nil || digest(b) != c.Before.SHA256 {
				return nil, errors.New("备份校验失败")
			}
			data[c.Path] = b
			meta.Files = append(meta.Files, *c.Before)
		}
	}
	raw, _ := json.Marshal(meta)
	return s.publish(&Bundle{meta, digest(raw), data}, actor, "rollback", id)
}

func (s Store) prune() error {
	h, err := s.History()
	if err != nil {
		return err
	}
	root, err := historyRoot(s.Workspace, s.ID, false)
	if err != nil {
		return err
	}
	for i, r := range h {
		if i >= HistoryLimit && (r.Status == "succeeded" || r.Status == "reverted") {
			p := filepath.Join(root, r.Release)
			if filepath.Dir(p) != root || !ReleaseID.MatchString(filepath.Base(p)) {
				return errors.New("备份目录越界")
			}
			if err = os.RemoveAll(p); err != nil {
				return err
			}
		}
	}
	return nil
}

// Before the staging directory is renamed to its release ID, no source write
// is possible. A process exit during backup can leave only these safe orphans.
// Called exclusively under the lifecycle and filesystem write locks.
func (s Store) cleanPreparations() error {
	root, err := historyRoot(s.Workspace, s.ID, false)
	if err != nil || root == "" {
		return err
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	if len(entries) > 256 {
		return errors.New("暂存记录异常过多，请管理员检查")
	}
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), ".prepare-") {
			continue
		}
		if !entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
			return ErrRecovery
		}
		p := filepath.Join(root, entry.Name())
		if filepath.Dir(p) != root {
			return errors.New("暂存目录越界")
		}
		if err = os.RemoveAll(p); err != nil {
			return err
		}
	}
	return syncDir(root)
}
