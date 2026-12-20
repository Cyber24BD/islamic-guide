package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const maxClientResponseBytes = 8 << 20

type clientResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

// clientTransport is the JSON-RPC transport used to talk to an external MCP server.
type clientTransport interface {
	Call(ctx context.Context, method string, params any) (json.RawMessage, error)
	Notify(ctx context.Context, method string, params any) error
	Close() error
}

// handshake performs initialize + notifications/initialized on a fresh transport.
func handshake(ctx context.Context, tr clientTransport, version, name string) error {
	if _, err := tr.Call(ctx, "initialize", map[string]any{
		"protocolVersion": ProtocolVersion,
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": name, "version": version},
	}); err != nil {
		return fmt.Errorf("initialize: %w", err)
	}
	if err := tr.Notify(ctx, "notifications/initialized", map[string]any{}); err != nil {
		return fmt.Errorf("initialized notification: %w", err)
	}
	return nil
}

// httpTransport posts JSON-RPC 2.0 messages to an external HTTP MCP endpoint.
type httpTransport struct {
	url     string
	headers map[string]string
	hc      *http.Client

	mu        sync.Mutex
	nextID    int64
	sessionID string
}

func newHTTPTransport(baseURL string, headers map[string]string, hc *http.Client) *httpTransport {
	if hc == nil {
		hc = &http.Client{Timeout: 60 * time.Second}
	}
	copied := make(map[string]string, len(headers))
	for k, v := range headers {
		copied[k] = v
	}
	return &httpTransport{url: baseURL, headers: copied, hc: hc}
}

func (t *httpTransport) next() int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.nextID++
	return t.nextID
}

func (t *httpTransport) post(ctx context.Context, payload any) (*http.Response, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	for k, v := range t.headers {
		if strings.EqualFold(k, "host") || strings.EqualFold(k, "content-length") {
			continue
		}
		req.Header.Set(k, v)
	}
	t.mu.Lock()
	session := t.sessionID
	t.mu.Unlock()
	if session != "" {
		req.Header.Set("Mcp-Session-Id", session)
	}
	resp, err := t.hc.Do(req)
	if err != nil {
		return nil, err
	}
	if sid := resp.Header.Get("Mcp-Session-Id"); sid != "" && len(sid) <= 200 {
		t.mu.Lock()
		t.sessionID = sid
		t.mu.Unlock()
	}
	return resp, nil
}

func (t *httpTransport) Call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	id := t.next()
	req := rpcRequest{JSONRPC: "2.0", ID: json.RawMessage(strconv.FormatInt(id, 10)), Method: method, Params: mustJSON(params)}
	resp, err := t.post(ctx, req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxClientResponseBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxClientResponseBytes {
		return nil, errors.New("response is too large")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("http %d: %s", resp.StatusCode, snippet(body))
	}
	var msg *clientResponse
	if strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "text/event-stream") {
		msg, err = findSSEResponse(body, id)
		if err != nil {
			return nil, err
		}
	} else {
		parsed := clientResponse{}
		if err := json.Unmarshal(body, &parsed); err != nil {
			return nil, fmt.Errorf("invalid JSON-RPC response: %w", err)
		}
		msg = &parsed
	}
	if msg.Error != nil {
		return nil, msg.Error
	}
	return msg.Result, nil
}

func (t *httpTransport) Notify(ctx context.Context, method string, params any) error {
	req := map[string]any{"jsonrpc": "2.0", "method": method}
	if params != nil {
		req["params"] = params
	}
	resp, err := t.post(ctx, req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("http %d", resp.StatusCode)
	}
	return nil
}

func (t *httpTransport) Close() error { return nil }

func mustJSON(v any) json.RawMessage {
	if v == nil {
		return nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return b
}

func snippet(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 300 {
		return s[:300]
	}
	return s
}

func findSSEResponse(body []byte, wantID int64) (*clientResponse, error) {
	scanner := bufio.NewScanner(bytes.NewReader(body))
	scanner.Buffer(make([]byte, 0, 64*1024), 2<<20)
	var fallback *clientResponse
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "" || payload == "[DONE]" {
			continue
		}
		var msg clientResponse
		if err := json.Unmarshal([]byte(payload), &msg); err != nil {
			continue
		}
		if id, ok := parseRawID(msg.ID); ok && id == wantID {
			copied := msg
			return &copied, nil
		}
		if fallback == nil && (len(msg.Result) > 0 || msg.Error != nil) {
			copied := msg
			fallback = &copied
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if fallback != nil {
		return fallback, nil
	}
	return nil, errors.New("no matching JSON-RPC response in event stream")
}

func parseRawID(raw json.RawMessage) (int64, bool) {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" {
		return 0, false
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return n, true
	}
	if unquoted, err := strconv.Unquote(s); err == nil {
		if n, err := strconv.ParseInt(unquoted, 10, 64); err == nil {
			return n, true
		}
	}
	return 0, false
}

// Remote tool catalogue ------------------------------------------------------

type remoteTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	Annotations struct {
		ReadOnlyHint bool `json:"readOnlyHint"`
	} `json:"annotations"`
}

func listRemoteTools(ctx context.Context, tr clientTransport) ([]remoteTool, error) {
	raw, err := tr.Call(ctx, "tools/list", map[string]any{})
	if err != nil {
		return nil, err
	}
	var out struct {
		Tools []remoteTool `json:"tools"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("invalid tools/list result: %w", err)
	}
	return out.Tools, nil
}

func callRemoteTool(ctx context.Context, tr clientTransport, toolName string, args map[string]any) (string, error) {
	if args == nil {
		args = map[string]any{}
	}
	raw, err := tr.Call(ctx, "tools/call", map[string]any{"name": toolName, "arguments": args})
	if err != nil {
		return "", err
	}
	var out struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", fmt.Errorf("invalid tools/call result: %w", err)
	}
	parts := []string{}
	for _, c := range out.Content {
		if c.Type == "text" && c.Text != "" {
			parts = append(parts, c.Text)
		}
	}
	text := strings.Join(parts, "\n")
	if out.IsError {
		if text == "" {
			text = "tool returned an error"
		}
		return "", errors.New(text)
	}
	if text == "" {
		text = strings.TrimSpace(string(raw))
	}
	return text, nil
}
