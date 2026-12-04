package storagecheck

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"crawlablite.local/core/entity"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const MaxOutputBytes = 128 * 1024

var scanSlots = make(chan struct{}, 2)

var ErrOutputLimit = errors.New("static storage inspection output limit exceeded")

type boundedBuffer struct {
	bytes.Buffer
	limit int
}

func (b *boundedBuffer) Write(p []byte) (int, error) {
	if b.Len()+len(p) > b.limit {
		return 0, ErrOutputLimit
	}
	return b.Buffer.Write(p)
}

func ValidateRoot(workspace, root string) (string, error) {
	base, err := filepath.EvalSymlinks(workspace)
	if err != nil {
		return "", err
	}
	base, err = filepath.Abs(base)
	if err != nil {
		return "", err
	}
	target, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	target, err = filepath.Abs(target)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(base, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", errors.New("storage scan root is outside workspace")
	}
	info, err := os.Stat(target)
	if err != nil || !info.IsDir() {
		return "", errors.New("storage scan root must be a directory")
	}
	return target, nil
}

func ValidAnnotation(value string) bool {
	return value == "auto" || value == "self_managed" || value == "not_self_managed"
}

// Scan invokes only the trusted inspector, in isolated Python mode, never the crawler.
func Scan(ctx context.Context, workspace, root, inspector, python string) (*entity.StorageScanReport, error) {
	root, err := ValidateRoot(workspace, root)
	if err != nil {
		return nil, err
	}
	if python == "" {
		python = "python3"
		if _, err := exec.LookPath(python); err != nil {
			python = "python"
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	select {
	case scanSlots <- struct{}{}:
		defer func() { <-scanSlots }()
	case <-ctx.Done():
		return nil, errors.New("storage scanner busy or request cancelled")
	}
	cmd := exec.CommandContext(ctx, python, "-I", "-B", "-X", "utf8", inspector, root)
	output := &boundedBuffer{limit: MaxOutputBytes}
	cmd.Stdout = output
	// Never return source snippets, subprocess diagnostics or secrets to clients.
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, errors.New("static storage inspection timed out or was cancelled")
		}
		return nil, errors.New("static storage inspection failed; check inspector configuration")
	}
	var report entity.StorageScanReport
	if err := json.Unmarshal(output.Bytes(), &report); err != nil {
		return nil, errors.New("invalid storage inspector response")
	}
	switch report.Status {
	case "not_detected", "dependency_only", "suspected", "write_detected":
	default:
		return nil, errors.New("invalid storage inspection status")
	}
	report.ScannedAt = time.Now().UTC()
	return &report, nil
}
