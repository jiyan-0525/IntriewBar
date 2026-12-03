package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type Store interface {
	SavePDF(docID string, r io.Reader) (string, error)
	OpenPDF(path string) (io.ReadCloser, error)
}

type LocalStore struct {
	baseDir string
}

func NewLocalStore(baseDir string) (*LocalStore, error) {
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return nil, fmt.Errorf("create upload dir: %w", err)
	}
	return &LocalStore{baseDir: baseDir}, nil
}

func (s *LocalStore) SavePDF(docID string, r io.Reader) (string, error) {
	dest := filepath.Join(s.baseDir, docID+".pdf")
	tmp := dest + ".tmp"

	f, err := os.Create(tmp)
	if err != nil {
		return "", fmt.Errorf("create temp file: %w", err)
	}
	defer func() {
		_ = f.Close()
		_ = os.Remove(tmp)
	}()

	if _, err := io.Copy(f, r); err != nil {
		return "", fmt.Errorf("write pdf: %w", err)
	}
	if err := f.Close(); err != nil {
		return "", fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmp, dest); err != nil {
		return "", fmt.Errorf("rename pdf: %w", err)
	}
	return dest, nil
}

func (s *LocalStore) OpenPDF(path string) (io.ReadCloser, error) {
	return os.Open(path)
}
