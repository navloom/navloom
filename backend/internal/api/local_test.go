package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLocalOnly(t *testing.T) {
	handler := LocalOnly(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, tc := range []struct {
		host, origin string
		want         int
	}{
		{"127.0.0.1:8080", "", 204},
		{"127.0.0.1:8080", "http://127.0.0.1:5173", 204},
		{"localhost:8080", "http://localhost:5173", 204},
		{"attacker.example:8080", "", 403},
		{"127.0.0.1:8080", "https://attacker.example", 403},
	} {
		req := httptest.NewRequest(http.MethodPost, "http://"+tc.host+"/api/chat", nil)
		req.Header.Set("Origin", tc.origin)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != tc.want {
			t.Errorf("host %q origin %q: status %d, want %d", tc.host, tc.origin, res.Code, tc.want)
		}
	}
}
