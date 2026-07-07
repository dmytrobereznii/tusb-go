package storage

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/dmytrobereznii/tusb-go/internal/api"
	"github.com/google/uuid"
)

type Storage struct{}

func NewStorage() *Storage {
	return &Storage{}
}

func (storage *Storage) Write(src io.ReadCloser) (l string, err error) {
	l = uuid.New().String()
	path := getPath(l)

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

func (storage *Storage) Read(w io.Writer, l string) error {
	f, err := os.Open(getPath(l))
	if err != nil {
		return err
	}

	err = stream(w, f)
	if err != nil {
		return err
	}

	return nil
}

func (storage *Storage) Exists(l string) (bool, error) {
	path := getPath(l)

	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return false, api.FileNotFound
	} else if err != nil {
		return false, err
	}

	return true, nil
}

func getPath(l string) string {
	return fmt.Sprintf("storage/tmp/%s", l)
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
