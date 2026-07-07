package stub

import (
	"io"
)

type Storage struct{}

func NewStorage() *Storage {
	return &Storage{}
}

func (s *Storage) Write(src io.ReadCloser) (l string, err error) {
	return "", nil
}

func (s *Storage) Read(w io.Writer, l string) error {
	return nil
}

func (s *Storage) Exists(l string) (bool, error) {
	return false, nil
}
