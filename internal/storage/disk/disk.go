package disk

import (
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/dmytrobereznii/tusb-go/internal/api"
	"github.com/google/uuid"
)

type Storage struct {
	root string
}

func NewStorage(root string) *Storage {
	return &Storage{
		root: filepath.Clean(root),
	}
}

func (s *Storage) Write(src io.ReadCloser) (l string, err error) {
	l = uuid.New().String()
	path := s.getPath(l)

	dst, err := os.Create(path)
	if err != nil {
		return "", err
	}

	err = streamToFile(dst, src)
	if err != nil {
		return "", err
	}

	return l, nil
}

func (s *Storage) Read(w io.Writer, l string) error {
	f, err := os.Open(s.getPath(l))
	if err != nil {
		return err
	}

	err = stream(w, f)
	if err != nil {
		return err
	}

	return nil
}

func (s *Storage) Exists(l string) (bool, error) {
	path := s.getPath(l)

	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return false, api.FileNotFound
	} else if err != nil {
		return false, err
	}

	return true, nil
}

func (s *Storage) getPath(l string) string {
	return filepath.Join(s.root, l)
}

func streamToFile(dst io.WriteCloser, src io.ReadCloser) (err error) {
	defer func() {
		if closeErr := dst.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()

	err = stream(dst, src)
	if err != nil {
		return err
	}

	return nil
}

func stream(dst io.Writer, src io.ReadCloser) (err error) {
	defer func() {
		if closeErr := src.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()

	_, err = io.Copy(dst, src)

	return err
}
