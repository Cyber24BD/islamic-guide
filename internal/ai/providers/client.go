// Package providers implements an OpenAI-compatible HTTP client with
// non-streaming and SSE streaming chat completions, model listing and
// normalized error codes.
package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

const maxResponseBytes = 8 << 20

// Options tunes the shared HTTP client.
type Options struct {
	Timeout    time.Duration
	HTTPClient *http.Client
}

// Client talks to one OpenAI-compatible provider.
type Client struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

// New creates a provider client. baseURL is normalized by trimming trailing slashes.
func New(baseURL, apiKey string, opts Options) (*Client, error) {
	trimmed := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if _, err := validateBaseURL(trimmed); err != nil {
		return nil, err
	}
	hc := opts.HTTPClient
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 120 * time.Second
	}
	if hc == nil {
		hc = &http.Client{Timeout: timeout}
	}
	return &Client{baseURL: trimmed, apiKey: strings.TrimSpace(apiKey), http: hc}, nil
}

// BaseURL returns the normalized base URL.
func (c *Client) BaseURL() string { return c.baseURL }

func (c *Client) newRequest(ctx context.Context, method, path string, body any) (*http.Request, error) {
	var rdr io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, &Error{Code: CodeBadRequest, Message: "encode request: " + err.Error(), Cause: err}
		}
		rdr = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, rdr)
	if err != nil {
		return nil, &Error{Code: CodeBadRequest, Message: "build request: " + err.Error(), Cause: err}
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	return req, nil
}

func (c *Client) do(req *http.Request) (*http.Response, []byte, error) {
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, nil, normalizeTransportError(req.Context(), err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return nil, nil, normalizeTransportError(req.Context(), err)
	}
	if len(data) > maxResponseBytes {
		return nil, nil, &Error{Code: CodeInvalidResponse, Message: "provider response is too large"}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, nil, statusError(resp.StatusCode, data)
	}
	return resp, data, nil
}

// ListModels calls GET /models and normalizes the model list.
func (c *Client) ListModels(ctx context.Context) ([]Model, error) {
	req, err := c.newRequest(ctx, http.MethodGet, "/models", nil)
	if err != nil {
		return nil, err
	}
	_, data, err := c.do(req)
	if err != nil {
		return nil, err
	}
	return parseModels(data)
}

func parseModels(data []byte) ([]Model, error) {
	var payload struct {
		Data []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		// Some providers return a bare array.
		var bare []map[string]any
		if err2 := json.Unmarshal(data, &bare); err2 != nil {
			return nil, &Error{Code: CodeInvalidResponse, Message: "cannot parse model list", Cause: err}
		}
		payload.Data = bare
	}
	out := make([]Model, 0, len(payload.Data))
	seen := map[string]bool{}
	for _, m := range payload.Data {
		id := firstString(m, "id", "model", "name")
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		display := firstString(m, "display_name", "displayName", "name")
		if display == "" {
			display = id
		}
		limit := firstInt(m, "context_length", "context_window", "max_context_length", "max_context_tokens")
		model := Model{ID: id, DisplayName: display, SupportsTools: supportsTools(m, id), ContextLimit: limit}
		out = append(out, model)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func firstString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if s, ok := m[k].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func firstInt(m map[string]any, keys ...string) int {
	for _, k := range keys {
		if v, ok := m[k].(float64); ok && v > 0 {
			return int(v)
		}
	}
	return 0
}

func supportsTools(m map[string]any, id string) bool {
	for _, k := range []string{"supports_tools", "supportsTools", "tool_calling", "tools"} {
		if b, ok := m[k].(bool); ok {
			return b
		}
	}
	if caps, ok := m["capabilities"].(map[string]any); ok {
		for _, k := range []string{"tools", "tool_calling", "function_calling"} {
			if b, ok := caps[k].(bool); ok {
				return b
			}
		}
	}
	lower := strings.ToLower(id)
	for _, bad := range []string{"embed", "whisper", "tts", "audio", "image", "dall-e", "moderation", "rerank"} {
		if strings.Contains(lower, bad) {
			return false
		}
	}
	return true
}

func errorMessageFromBody(body []byte) string {
	var payload struct {
		Error  any    `json:"error"`
		Detail string `json:"detail"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return ""
	}
	switch e := payload.Error.(type) {
	case string:
		if strings.TrimSpace(e) != "" {
			return strings.TrimSpace(e)
		}
	case map[string]any:
		if msg, ok := e["message"].(string); ok && strings.TrimSpace(msg) != "" {
			return strings.TrimSpace(msg)
		}
	}
	return strings.TrimSpace(payload.Detail)
}
