package model

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// OpenAI implements the widely supported chat-completions streaming protocol.
// It does not depend on any proprietary SDK or specific model vendor.
type OpenAI struct {
	endpoint string
	model    string
	apiKey   string
	client   *http.Client
}

func NewOpenAI(baseURL, model, apiKey string) (*OpenAI, error) {
	u, err := url.Parse(baseURL)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("invalid NAVLOOM_MODEL_BASE_URL")
	}
	ip := net.ParseIP(u.Hostname())
	if u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || (ip != nil && ip.IsLoopback()))) {
		return nil, errors.New("model URL must use HTTPS unless it is loopback HTTP")
	}
	if strings.TrimSpace(model) == "" {
		return nil, errors.New("NAVLOOM_MODEL is required in live mode")
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/chat/completions"
	return &OpenAI{
		endpoint: u.String(),
		model:    model,
		apiKey:   apiKey,
		client: &http.Client{
			Timeout: 90 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

func (p *OpenAI) Stream(ctx context.Context, prompt string, emit func(string) error) error {
	payload, err := json.Marshal(map[string]any{
		"model": p.model, "stream": true, "max_tokens": 1024,
		"messages": []map[string]string{{"role": "user", "content": prompt}},
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.endpoint, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	if p.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+p.apiKey)
	}
	res, err := p.client.Do(req)
	if err != nil {
		return errors.New("model request failed")
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return errors.New("model provider returned an error")
	}
	if !strings.HasPrefix(strings.ToLower(res.Header.Get("Content-Type")), "text/event-stream") {
		return errors.New("model provider did not return an event stream")
	}
	return readEvents(res.Body, emit)
}

// SSE frames may contain multiple data lines. An empty line dispatches a frame.
func readEvents(body io.Reader, emit func(string) error) error {
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 4096), 256*1024)
	var data strings.Builder
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			if data.Len() == 0 {
				continue
			}
			value := strings.TrimSuffix(data.String(), "\n")
			data.Reset()
			if value == "[DONE]" {
				return nil
			}
			var chunk struct {
				Error   json.RawMessage `json:"error"`
				Choices []struct {
					Delta struct {
						Content string `json:"content"`
					} `json:"delta"`
				} `json:"choices"`
			}
			if err := json.Unmarshal([]byte(value), &chunk); err != nil {
				return errors.New("invalid model event")
			}
			if len(chunk.Error) > 0 && string(chunk.Error) != "null" {
				return errors.New("model provider returned an error event")
			}
			for _, choice := range chunk.Choices {
				if choice.Delta.Content != "" {
					if err := emit(choice.Delta.Content); err != nil {
						return err
					}
				}
			}
		} else if strings.HasPrefix(line, "data:") {
			part := strings.TrimPrefix(strings.TrimPrefix(line, "data:"), " ")
			if data.Len()+len(part)+1 > 256*1024 {
				return errors.New("model event too large")
			}
			data.WriteString(part)
			data.WriteByte('\n')
		}
	}
	if err := scanner.Err(); err != nil {
		return errors.New("model stream interrupted")
	}
	return errors.New("model stream ended before completion")
}
