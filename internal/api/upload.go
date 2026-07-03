package api

import (
	"net/http"

	"github.com/dmytrobereznii/tusb-go/internal/storage"
)

func HandleUpload() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l, err := storage.Write(r.Body)
		if err != nil {
			writeErrorResponse(w, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Location", l)
		w.WriteHeader(http.StatusCreated)
	}
}
