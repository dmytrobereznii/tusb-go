package api

import (
	"errors"
	"io"
)

type Storage interface {
	Write(src io.ReadCloser) (l string, err error)
	Read(w io.Writer, l string) error
	Exists(l string) (bool, error)
}

var (
	FileNotFound = errors.New("file not found")
)

type Handler struct {
	storage Storage
	//mux     *http.ServeMux
}

func NewHandler(storage Storage) *Handler {
	return &Handler{
		storage: storage,
		//mux:     http.NewServeMux(),
	}
}
