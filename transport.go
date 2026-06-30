package hybridb

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const sdkVersion = "0.1.0"

var retryableStatuses = map[int]bool{429: true, 500: true, 502: true, 503: true, 504: true}

type apiEnvelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Error   *apiError       `json:"error"`
}

type apiError struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details"`
}

type transport struct {
	baseURL    string
	apiKey     string
	client     *http.Client
	maxRetries int
}

func newTransport(cfg Config) *transport {
	return &transport{
		baseURL:    cfg.BaseURL,
		apiKey:     cfg.APIKey,
		maxRetries: cfg.MaxRetries,
		client:     &http.Client{Timeout: time.Duration(cfg.Timeout) * time.Second},
	}
}

func (t *transport) get(ctx context.Context, path string, out any) error {
	return t.do(ctx, http.MethodGet, path, nil, out, true, 1)
}

func (t *transport) getPublic(ctx context.Context, path string, out any) error {
	return t.do(ctx, http.MethodGet, path, nil, out, false, 1)
}

func (t *transport) post(ctx context.Context, path string, body any, out any) error {
	return t.do(ctx, http.MethodPost, path, body, out, true, 1)
}

func (t *transport) do(ctx context.Context, method, path string, body any, out any, auth bool, attempt int) error {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("hybridb: marshal request: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, t.baseURL+path, bodyReader)
	if err != nil {
		return fmt.Errorf("hybridb: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-SDK-Version", sdkVersion)
	if auth {
		req.Header.Set("Authorization", "Bearer "+t.apiKey)
	}

	resp, err := t.client.Do(req)
	if err != nil {
		return &HybriDBError{Code: "CONNECTION_ERROR", Message: err.Error()}
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent {
		return nil
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return &HybriDBError{Code: "READ_ERROR", Message: err.Error()}
	}

	if retryableStatuses[resp.StatusCode] && attempt < t.maxRetries {
		delay := time.Duration(attempt*500) * time.Millisecond
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
		return t.do(ctx, method, path, body, out, auth, attempt+1)
	}

	var envelope apiEnvelope
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return &HybriDBError{Code: "PARSE_ERROR", Status: resp.StatusCode, Message: "unexpected response body"}
	}

	if !envelope.Success {
		e := &HybriDBError{Status: resp.StatusCode, Code: "UNKNOWN_ERROR", Message: "hybriDB request failed"}
		if envelope.Error != nil {
			e.Code = envelope.Error.Code
			e.Message = envelope.Error.Message
			e.Details = envelope.Error.Details
		}
		return e
	}

	if out != nil && len(envelope.Data) > 0 {
		if err := json.Unmarshal(envelope.Data, out); err != nil {
			return &HybriDBError{Code: "PARSE_ERROR", Message: fmt.Sprintf("unmarshal response: %v", err)}
		}
	}
	return nil
}
