package projectsync

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"sort"
	"strings"
)

func ParseBundle(raw []byte, id string) (*Bundle, error) {
	if len(raw) > MaxBundleBytes {
		return nil, errors.New("变更包超过 68 MiB")
	}
	z, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil || len(z.File) < 1 || len(z.File) > MaxFiles+1 {
		return nil, errors.New("无效或过大的 ZIP 变更包")
	}
	entries := map[string]*zip.File{}
	for _, f := range z.File {
		if entries[f.Name] != nil || !f.Mode().IsRegular() || f.Flags&1 != 0 {
			return nil, errors.New("变更包包含重复路径、链接、目录或加密内容")
		}
		entries[f.Name] = f
	}
	meta := entries["manifest.json"]
	if meta == nil || meta.UncompressedSize64 > MaxManifestBytes {
		return nil, errors.New("变更包缺少有效 manifest.json")
	}
	b, err := zipRead(meta, MaxManifestBytes)
	if err != nil {
		return nil, err
	}
	var m BundleManifest
	if err = StrictJSON(b, &m); err != nil {
		return nil, err
	}
	if m.Version != Version || m.SpiderID != id || !ReleaseID.MatchString(m.Release) || !hashPattern.MatchString(m.Base) || m.Files == nil || m.Deletes == nil || len(m.Files)+len(m.Deletes) > MaxFiles || len(m.Files)+len(m.Deletes) == 0 {
		return nil, errors.New("变更包版本、爬虫、发布 ID、基线或变更数量无效")
	}
	if err = validateFiles(m.Files); err != nil {
		return nil, err
	}
	data := map[string][]byte{}
	paths := map[string]bool{}
	for _, f := range m.Files {
		entry := entries["files/"+f.Path]
		if entry == nil || entry.UncompressedSize64 != uint64(f.Size) {
			return nil, errors.New("变更包文件缺失或大小不符")
		}
		b, err = zipRead(entry, MaxFileBytes)
		if err != nil {
			return nil, err
		}
		if digest(b) != f.SHA256 {
			return nil, errors.New("变更包文件 SHA256 不匹配")
		}
		data[f.Path] = b
		paths[strings.ToLower(f.Path)] = true
	}
	for _, p := range m.Deletes {
		if err = ValidatePath(p); err != nil {
			return nil, err
		}
		if paths[strings.ToLower(p)] {
			return nil, errors.New("变更包删除列表重复或与上传冲突")
		}
		paths[strings.ToLower(p)] = true
	}
	if len(entries) != len(m.Files)+1 {
		return nil, errors.New("变更包包含清单外的文件")
	}
	return &Bundle{m, digest(raw), data}, nil
}

func zipRead(f *zip.File, max int64) ([]byte, error) {
	if f.UncompressedSize64 > uint64(max) {
		return nil, errors.New("ZIP 条目超过大小上限")
	}
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	b, err := io.ReadAll(io.LimitReader(r, max+1))
	if err != nil || int64(len(b)) > max || uint64(len(b)) != f.UncompressedSize64 {
		return nil, errors.New("ZIP 条目校验失败或超过上限")
	}
	return b, nil
}

func SnapshotZIP(m Manifest, data map[string][]byte) ([]byte, error) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	raw, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	w, err := z.Create("manifest.json")
	if err != nil {
		return nil, err
	}
	if _, err = w.Write(raw); err != nil {
		return nil, err
	}
	for _, f := range m.Files {
		w, err = z.Create("files/" + f.Path)
		if err != nil {
			return nil, err
		}
		if _, err = w.Write(data[f.Path]); err != nil {
			return nil, err
		}
	}
	if err = z.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func Plan(current Manifest, b *Bundle) (Manifest, []Change, error) {
	if b.Base != current.Revision || b.SpiderID != current.SpiderID {
		return Manifest{}, nil, ErrConflict
	}
	before, after := map[string]File{}, map[string]File{}
	for _, f := range current.Files {
		before[f.Path] = f
		after[f.Path] = f
	}
	changes := []Change{}
	for _, p := range b.Deletes {
		f, ok := before[p]
		if !ok {
			return Manifest{}, nil, errors.New("删除的文件在基线中不存在")
		}
		old := f
		changes = append(changes, Change{p, &old, nil})
		delete(after, p)
	}
	for _, f := range b.Files {
		var old *File
		if v, ok := before[f.Path]; ok {
			if v == f {
				return Manifest{}, nil, errors.New("变更包包含未修改的文件")
			}
			copy := v
			old = &copy
		}
		next := f
		changes = append(changes, Change{f.Path, old, &next})
		after[f.Path] = f
	}
	files := make([]File, 0, len(after))
	for _, f := range after {
		files = append(files, f)
	}
	if err := validateFiles(files); err != nil {
		return Manifest{}, nil, err
	}
	// File/directory and case-only replacements require two explicit releases.
	union := append([]File{}, current.Files...)
	for _, f := range b.Files {
		if _, ok := before[f.Path]; !ok {
			union = append(union, f)
		}
	}
	if err := validateFileList(union, false); err != nil {
		return Manifest{}, nil, err
	}
	sort.Slice(changes, func(i, j int) bool { return changes[i].Path < changes[j].Path })
	return makeManifest(current.SpiderID, files), changes, nil
}
