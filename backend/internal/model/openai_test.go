package model

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOpenAIStream(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer test-key" {
			t.Error("invalid request path or authorization")
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["model"] != "test-model" || body["stream"] != true {
			t.Error("invalid provider payload")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Hel\"}}]}\n\ndata: {\"choices\":[{\"delta\":{\"content\":\"lo\"}}]}\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()
	p, err := NewOpenAI(server.URL+"/v1", "test-model", "test-key")
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	err = p.Stream(context.Background(), "Say hello", func(s string) error {
		out.WriteString(s)
		return nil
	})
	if err != nil || out.String() != "Hello" {
		t.Fatalf("out = %q, err = %v", out.String(), err)
	}
}

func TestRejectsInsecureProviderURL(t *testing.T) {
	if _, err := NewOpenAI("http://example.com/v1", "test", "secret"); err == nil {
		t.Fatal("expected insecure provider URL to fail")
	}
}

func TestIncompleteProviderStream(t *testing.T) {
	err := readEvents(strings.NewReader("data: {\"choices\":[]}\n\n"), func(string) error { return nil })
	if err == nil {
		t.Fatal("expected truncated stream error")
	}
}
