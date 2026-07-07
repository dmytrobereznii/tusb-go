package api

import (
	"net/http"
)

func (h *Handler) HandleUpload(w http.ResponseWriter, r *http.Request) {
	l, err := h.storage.Write(r.Body)
	if err != nil {
		writeErrorResponse(w, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Location", l)
	w.WriteHeader(http.StatusCreated)
}
