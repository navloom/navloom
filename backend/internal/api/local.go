package api

import "net/http"

// LocalOnly rejects unexpected Host and Origin headers. Listening on loopback
// alone would not protect a local model gateway against DNS rebinding.
func LocalOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Host {
		case "127.0.0.1:8080", "localhost:8080":
		default:
			http.Error(w, "Unexpected host", http.StatusForbidden)
			return
		}
		switch r.Header.Get("Origin") {
		case "", "http://127.0.0.1:5173", "http://localhost:5173", "http://127.0.0.1:8080", "http://localhost:8080":
		default:
			http.Error(w, "Unexpected origin", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
