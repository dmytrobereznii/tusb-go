package api

import (
	"errors"
	"log"
	"net/http"

	"github.com/dmytrobereznii/tusb-go/internal/storage"
)

func HandleDownload() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := r.PathValue("location")

		err := storage.Exists(l)
		if errors.Is(err, storage.FileNotFound) {
			writeErrorResponse(w, http.StatusNotFound)
			return
		} else if err != nil {
			writeErrorResponse(w, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/octet-stream")
		w.WriteHeader(http.StatusOK)

		err = storage.Read(w, l)
		if err != nil {
			log.Fatal(err)
		}
	}
}
