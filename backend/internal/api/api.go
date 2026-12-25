// Package api exposes Navloom's HTTP endpoints.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/navloom/navloom/backend/internal/model"
)

// NewHandler constructs the HTTP API without binding a network listener.
func NewHandler(provider model.Provider, info model.Info) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, struct {
			Status string `json:"status"`
		}{Status: "ok"})
	})
	mux.HandleFunc("GET /api/model", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, info)
	})
	// Bound simultaneous inference requests even during local development.
	slots := make(chan struct{}, 2)
	mux.HandleFunc("POST /api/chat", func(w http.ResponseWriter, r *http.Request) {
		contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || contentType != "application/json" {
			http.Error(w, "Expected application/json", http.StatusUnsupportedMediaType)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 32*1024)
		defer r.Body.Close()
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		var input struct {
			Prompt string `json:"prompt"`
		}
		if err := decoder.Decode(&input); err != nil {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}
		input.Prompt = strings.TrimSpace(input.Prompt)
		if input.Prompt == "" || len(input.Prompt) > 16000 {
			http.Error(w, "Prompt must contain between 1 and 16000 bytes", http.StatusBadRequest)
			return
		}
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "Streaming unavailable", http.StatusInternalServerError)
			return
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			http.Error(w, "Model is busy", http.StatusTooManyRequests)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
		defer cancel()
		w.Header().Set("Content-Type", "application/x-ndjson")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		flusher.Flush()
		encoder := json.NewEncoder(w)
		type event struct {
			Type string `json:"type"`
			Text string `json:"text,omitempty"`
		}
		send := func(e event) error {
			if err := encoder.Encode(e); err != nil {
				return err
			}
			flusher.Flush()
			return nil
		}
		var outputBytes int
		err = provider.Stream(ctx, input.Prompt, func(text string) error {
			outputBytes += len(text)
			if outputBytes > 64*1024 {
				return errors.New("model output exceeds limit")
			}
			return send(event{Type: "delta", Text: text})
		})
		if ctx.Err() != nil && r.Context().Err() != nil {
			return
		}
		if err != nil {
			_ = send(event{Type: "error", Text: "Model response failed or exceeded a limit."})
			return
		}
		_ = send(event{Type: "done"})
	})
	return mux
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_ = json.NewEncoder(w).Encode(value)
}
