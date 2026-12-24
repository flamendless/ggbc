package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/flamendless/ggbc/internal/config"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/port"
)

type Local struct {
	root string
}

func NewLocal(cfg config.StorageConfig) (*Local, error) {
	if err := os.MkdirAll(cfg.LocalPath, 0o750); err != nil {
		return nil, err
	}
	return &Local{root: cfg.LocalPath}, nil
}

var _ port.FileStorage = (*Local)(nil)

func (l *Local) Save(ctx context.Context, lessonID, filename string, r io.Reader, size int64) (*port.StoredFile, error) {
	dir := filepath.Join(l.root, lessonID)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, err
	}
	filename = filepath.Base(filename)
	if filename == "" || filename == "." || filename == ".." {
		return nil, fmt.Errorf("invalid filename")
	}
	path := filepath.Join(dir, filename)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	n, err := io.Copy(f, r)
	if err != nil {
		return nil, err
	}
	mt := enums.MimeTypeFromExtension(filepath.Ext(filename))
	return &port.StoredFile{
		Path:             path,
		OriginalFilename: filename,
		MimeType:         mt,
		Size:             n,
	}, nil
}

func (l *Local) Open(ctx context.Context, path string) (io.ReadCloser, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	root, err := filepath.Abs(l.root)
	if err != nil {
		return nil, err
	}
	if !isPathWithinRoot(root, abs) {
		return nil, fmt.Errorf("path outside storage root")
	}
	return os.Open(abs)
}

func isPathWithinRoot(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func (l *Local) Delete(ctx context.Context, path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	root, err := filepath.Abs(l.root)
	if err != nil {
		return err
	}
	if !isPathWithinRoot(root, abs) {
		return fmt.Errorf("path outside storage root")
	}
	return os.Remove(abs)
}
