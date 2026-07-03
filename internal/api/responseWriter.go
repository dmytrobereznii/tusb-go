package api

import (
	"net/http"
)

func writeErrorResponse(w http.ResponseWriter, status int) {
	w.WriteHeader(status)
}
