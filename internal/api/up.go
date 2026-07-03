package api

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/google/uuid"
)

func HandleDownload() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		location := r.PathValue("location")
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Location", location)
		w.WriteHeader(http.StatusOK)

		f, err := os.Open(fmt.Sprintf("storage/tmp/%s", location))
		if err != nil {
			log.Fatal(err) // TODO: handler 404
		}

		err = streamToResponse(w, f)
		if err != nil {
			log.Fatal(err) //TODO: handle 500
		}
	}
}

func streamToResponse(dst http.ResponseWriter, src *os.File) (err error) {
	defer func() {
		if cerr := src.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()

	_, err = io.Copy(dst, src)

	return err
}

func HandleUpload() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		location := uuid.New().String()
		path := fmt.Sprintf("storage/tmp/%s", location)

		dst, err := os.Create(path)
		if err != nil {
			log.Fatal(err)
		}

		err = streamToDisk(dst, r.Body)
		if err != nil {
			log.Fatal(err)
		}

		w.Header().Set("Location", location)
		w.Header().Set("Tus-Resumable", "1.0.0")
		w.WriteHeader(http.StatusCreated)
	}
}

func streamToDisk(dst *os.File, src io.ReadCloser) (err error) {
	defer func() {
		if cerr := dst.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()

	_, err = io.Copy(dst, src)

	return err
}
