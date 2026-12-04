package projectsync

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/url"
	"os"
	"strings"
)

// WorkspaceZIP is a directly extractable workspace, unlike the internal ZIP
// protocol used by the CLI pull implementation. The binding contains no token.
func WorkspaceZIP(m Manifest, data map[string][]byte, baseURL string) ([]byte, error) {
	baseURL = strings.TrimRight(baseURL, "/")
	u, err := url.Parse(baseURL)
	if err != nil || len(baseURL) > 2048 || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" || strings.ContainsAny(baseURL, "\r\n\x00\\") {
		return nil, errors.New("请提供不含凭据、查询参数的有效平台 API 地址")
	}
	binding := struct {
		Version  int      `json:"version"`
		BaseURL  string   `json:"base_url"`
		Manifest Manifest `json:"manifest"`
	}{Version, baseURL, m}
	raw, err := json.MarshalIndent(binding, "", "  ")
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	w, err := z.Create(".crawlablite-sync.json")
	if err != nil {
		return nil, err
	}
	if _, err = w.Write(raw); err != nil {
		return nil, err
	}
	for _, f := range m.Files {
		header := &zip.FileHeader{Name: f.Path, Method: zip.Deflate}
		header.SetMode(os.FileMode(f.Mode))
		w, err = z.CreateHeader(header)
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

// ParseFilesUpload accepts a bounded, ordered, in-memory browser change set.
// No MultipartForm/temporary file extraction, ZIP library, or browser crypto
// capability is required. The HTTP layer owns total-size/read-deadline limits.
func ParseFilesUpload(reader io.Reader, boundary, id string) (*Bundle, error) {
	r := multipart.NewReader(reader, boundary)
	part, err := r.NextPart()
	if err != nil || part.FormName() != "manifest" || part.FileName() != "" {
		return nil, errors.New("网页变更包必须以 manifest 字段开头")
	}
	raw, err := io.ReadAll(io.LimitReader(part, MaxManifestBytes+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > MaxManifestBytes {
		return nil, errors.New("网页变更清单超过大小上限")
	}
	var m BundleManifest
	if err = StrictJSON(raw, &m); err != nil {
		return nil, err
	}
	bundle, err := validatedBrowserBundle(m, id)
	if err != nil {
		return nil, err
	}
	bundle.Data = map[string][]byte{}
	for i, f := range m.Files {
		part, err = r.NextPart()
		if err != nil {
			return nil, err
		}
		if part.FormName() != fmt.Sprintf("file_%d", i) {
			return nil, errors.New("网页变更文件顺序或字段不匹配")
		}
		b, err := io.ReadAll(io.LimitReader(part, f.Size+1))
		if err != nil {
			return nil, err
		}
		if int64(len(b)) != f.Size || digest(b) != f.SHA256 {
			return nil, errors.New("本地文件已变化或 SHA256/大小不匹配，请重新选择文件夹")
		}
		bundle.Data[f.Path] = b
	}
	if _, err = r.NextPart(); err != io.EOF {
		if err != nil {
			return nil, err
		}
		return nil, errors.New("网页变更包含清单外的字段或文件")
	}
	// Multipart epilogues are still part of the upload deadline and size limit.
	if _, err = io.Copy(io.Discard, reader); err != nil {
		return nil, err
	}
	return bundle, nil
}

// Preview sends hashes/paths only; source bytes stay local until confirmation.
// This bundle is accepted ONLY by the read-only preview route, never Publish.
func ParseManifestPreview(raw []byte, id string) (*Bundle, error) {
	if len(raw) > MaxManifestBytes {
		return nil, errors.New("网页变更清单超过大小上限")
	}
	var m BundleManifest
	if err := StrictJSON(raw, &m); err != nil {
		return nil, err
	}
	return validatedBrowserBundle(m, id)
}

func validatedBrowserBundle(m BundleManifest, id string) (*Bundle, error) {
	if m.Version != Version || m.SpiderID != id || !ReleaseID.MatchString(m.Release) || !hashPattern.MatchString(m.Base) || m.Files == nil || m.Deletes == nil || len(m.Files)+len(m.Deletes) == 0 || len(m.Files)+len(m.Deletes) > MaxFiles {
		return nil, errors.New("网页变更清单版本、目标、发布 ID、基线或数量无效")
	}
	if err := validateFiles(m.Files); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, f := range m.Files {
		seen[strings.ToLower(f.Path)] = true
	}
	for _, p := range m.Deletes {
		if err := ValidatePath(p); err != nil {
			return nil, err
		}
		key := strings.ToLower(p)
		if seen[key] {
			return nil, errors.New("删除清单重复或与上传冲突")
		}
		seen[key] = true
	}
	canonical, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	// Every byte is bound by an independently verified SHA256 in the canonical
	// manifest. The ID does not depend on random multipart boundary strings.
	return &Bundle{m, digest(append([]byte("browser-files-v1\x00"), canonical...)), nil}, nil
}
