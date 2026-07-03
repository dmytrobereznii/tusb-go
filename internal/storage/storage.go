package storage

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/google/uuid"
)

var (
	FileNotFound = errors.New("file not found")
)

func Write(src io.ReadCloser) (string, error) {
	l := uuid.New().String()
	path := fmt.Sprintf("storage/tmp/%s", l)

	dst, err := os.Create(path)
	if err != nil {
		return "", err
	}

	err = stream(dst, src)
	if err != nil {
		return "", err
	}

	return l, nil
}

func Read(w io.Writer, l string) error {
	f, err := os.Open(fmt.Sprintf("storage/tmp/%s", l))
	if err != nil {
		return err
	}

	err = stream(w, f)
	if err != nil {
		return err
	}

	return nil
}

func Exists(l string) error {
	path := fmt.Sprintf("storage/tmp/%s", l)

	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return FileNotFound
	} else if err != nil {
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
