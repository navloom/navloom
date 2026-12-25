package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/navloom/navloom/backend/internal/model"
)

type failingProvider struct{}

func (failingProvider) Stream(_ context.Context, _ string, emit func(string) error) error {
	_ = emit("partial")
	return errors.New("secret upstream error")
}

func TestChatStream(t *testing.T) {
	h := NewHandler(model.Mock{}, model.Info{Mode: "mock", Name: "Demo"})
	req := httptest.NewRequest(http.MethodPost, "/api/chat", strings.NewReader(`{"prompt":"hello"}`))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != 200 || res.Header().Get("Content-Type") != "application/x-ndjson" {
		t.Fatalf("unexpected response: %d, %v", res.Code, res.Header())
	}
	if !strings.Contains(res.Body.String(), `"type":"delta","text":"hello"`) || !strings.HasSuffix(res.Body.String(), "{\"type\":\"done\"}\n") {
		t.Fatalf("unexpected body: %s", res.Body.String())
	}
}

func TestInvalidChat(t *testing.T) {
	h := NewHandler(model.Mock{}, model.Info{})
	for _, body := range []string{`{}`, `{"prompt":" "}`, `{"prompt":"hello","model":"custom"}`, `{"prompt":"hello"}{}`, `{"prompt":"` + strings.Repeat("x", 32000) + `"}`} {
		req := httptest.NewRequest(http.MethodPost, "/api/chat", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		h.ServeHTTP(res, req)
		if res.Code != 400 {
			t.Fatalf("status = %d; want 400", res.Code)
		}
	}
}

func TestChatFailureDoesNotExposeProviderError(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/chat", strings.NewReader(`{"prompt":"hello"}`))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	NewHandler(failingProvider{}, model.Info{}).ServeHTTP(res, req)
	if !strings.Contains(res.Body.String(), `"type":"error"`) || strings.Contains(res.Body.String(), "secret") || strings.Contains(res.Body.String(), `"type":"done"`) {
		t.Fatalf("unexpected error stream: %s", res.Body.String())
	}
}

func TestChatRejectsNonJSON(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/chat", strings.NewReader("prompt=hello"))
	res := httptest.NewRecorder()
	NewHandler(model.Mock{}, model.Info{}).ServeHTTP(res, req)
	if res.Code != 415 {
		t.Fatalf("status = %d; want 415", res.Code)
	}
}
