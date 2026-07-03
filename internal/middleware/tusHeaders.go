package middleware

import "net/http"

func WithTusHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Tus-Resumable", "1.0.0")
		next.ServeHTTP(w, r)
	})
}
