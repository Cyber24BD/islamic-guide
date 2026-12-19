package providers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newMockProvider(t *testing.T, handler http.HandlerFunc) (*Client, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c, err := New(srv.URL+"/v1/", "sk-test", Options{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	return c, srv
}

func TestClientValidatesBaseURL(t *testing.T) {
	for _, bad := range []string{"", "ftp://x", "not a url", "http://"} {
		if _, err := New(bad, "", Options{}); err == nil {
			t.Errorf("New(%q) should fail", bad)
		} else if CodeOf(err) != CodeBadRequest {
			t.Errorf("New(%q) code = %s", bad, CodeOf(err))
		}
	}
	c, err := New(" http://127.0.0.1:11435/v1/// ", "", Options{})
	if err != nil || c.BaseURL() != "http://127.0.0.1:11435/v1" {
		t.Fatalf("base URL normalize: %v %v", c, err)
	}
}

func TestListModels(t *testing.T) {
	var gotAuth string
	c, _ := newMockProvider(t, func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		if r.URL.Path != "/v1/models" || r.Method != http.MethodGet {
			w.WriteHeader(404)
			return
		}
		_, _ = w.Write([]byte(`{"data":[
			{"id":"gpt-4o-mini","display_name":"GPT-4o mini","context_length":128000},
			{"id":"text-embedding-3-small"},
			{"id":"auto","capabilities":{"tools":true}},
			{"id":"gpt-4o-mini"}
		]}`))
	})
	models, err := c.ListModels(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Bearer sk-test" {
		t.Fatalf("authorization header = %q", gotAuth)
	}
	if len(models) != 3 {
		t.Fatalf("models = %+v", models)
	}
	if models[0].ID != "auto" || !models[0].SupportsTools {
		t.Fatalf("auto model = %+v", models[0])
	}
	if models[1].ID != "gpt-4o-mini" || models[1].DisplayName != "GPT-4o mini" || models[1].ContextLimit != 128000 {
		t.Fatalf("gpt model = %+v", models[1])
	}
	if models[2].ID != "text-embedding-3-small" || models[2].SupportsTools {
		t.Fatalf("embedding model = %+v", models[2])
	}
}

func TestChatNonStreaming(t *testing.T) {
	c, _ := newMockProvider(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			w.WriteHeader(404)
			return
		}
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req["stream"] == true {
			t.Error("non-stream chat must not request stream")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"tool_calls","message":{"role":"assistant","content":"একটু অপেক্ষা করুন","tool_calls":[
			{"id":"call_1","type":"function","function":{"name":"quran_search","arguments":"{\"query\":\"রহমান\"}"}}
		]}}],"usage":{"prompt_tokens":10,"completion_tokens":5,"total_tokens":15}}`))
	})
	res, err := c.Chat(context.Background(), ChatRequest{
		Model: "auto", Messages: []Message{{Role: "user", Content: "সালাম"}},
		Tools:      []Tool{{Type: "function", Function: ToolSpec{Name: "quran_search", Parameters: map[string]any{"type": "object"}}}},
		ToolChoice: "auto",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Content != "একটু অপেক্ষা করুন" || res.FinishReason != "tool_calls" || res.Usage.TotalTokens != 15 {
		t.Fatalf("response = %+v", res)
	}
	if len(res.ToolCalls) != 1 || res.ToolCalls[0].ID != "call_1" || res.ToolCalls[0].Function.Name != "quran_search" {
		t.Fatalf("tool calls = %+v", res.ToolCalls)
	}
	if !strings.Contains(res.ToolCalls[0].Function.Arguments, "রহমান") {
		t.Fatalf("arguments = %q", res.ToolCalls[0].Function.Arguments)
	}
}

func TestChatStreamWithContentAndToolCalls(t *testing.T) {
	c, _ := newMockProvider(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		chunks := []string{
			`{"choices":[{"index":0,"delta":{"role":"assistant","content":"আস-সালামু "}}]}`,
			`{"choices":[{"index":0,"delta":{"content":"আলাইকুম"}}]}`,
			`{"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"call_a","type":"function","function":{"name":"quran_","arguments":"{\"query\":"}}]}}]}`,
			`{"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"function":{"name":"search","arguments":"\"রহমান\"}"}}]}}]}`,
			`{"choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}]}`,
			`{"choices":[],"usage":{"prompt_tokens":7,"completion_tokens":9,"total_tokens":16}}`,
		}
		for _, ch := range chunks {
			fmt.Fprintf(w, "data: %s\n\n", ch)
			if flusher != nil {
				flusher.Flush()
			}
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	})
	var deltas []string
	res, err := c.ChatStream(context.Background(), ChatRequest{Model: "auto", Messages: []Message{{Role: "user", Content: "hi"}}}, func(d string) {
		deltas = append(deltas, d)
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Content != "আস-সালামু আলাইকুম" || strings.Join(deltas, "|") != "আস-সালামু |আলাইকুম" {
		t.Fatalf("content=%q deltas=%v", res.Content, deltas)
	}
	if len(res.ToolCalls) != 1 || res.ToolCalls[0].ID != "call_a" || res.ToolCalls[0].Function.Name != "quran_search" {
		t.Fatalf("tool calls = %+v", res.ToolCalls)
	}
	if res.ToolCalls[0].Function.Arguments != `{"query":"রহমান"}` {
		t.Fatalf("args = %q", res.ToolCalls[0].Function.Arguments)
	}
	if res.FinishReason != "tool_calls" || res.Usage.TotalTokens != 16 {
		t.Fatalf("finish=%q usage=%+v", res.FinishReason, res.Usage)
	}
}

func TestChatStreamAcceptsPlainJSON(t *testing.T) {
	c, _ := newMockProvider(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"ঠিক আছে"}}]}`))
	})
	var got string
	res, err := c.ChatStream(context.Background(), ChatRequest{Model: "auto"}, func(d string) { got += d })
	if err != nil || res.Content != "ঠিক আছে" || got != "ঠিক আছে" {
		t.Fatalf("res=%+v err=%v got=%q", res, err, got)
	}
}

func TestErrorNormalization(t *testing.T) {
	cases := []struct {
		status int
		body   string
		code   ErrorCode
	}{
		{401, `{"error":{"message":"bad key"}}`, CodeAuth},
		{403, `{"error":"forbidden"}`, CodeAuth},
		{404, `{"detail":"no model"}`, CodeNotFound},
		{429, `{"error":{"message":"slow down"}}`, CodeRateLimit},
		{400, `{"error":{"message":"bad body"}}`, CodeBadRequest},
		{500, `{"error":{"message":"boom"}}`, CodeServer},
	}
	for _, tc := range cases {
		c, _ := newMockProvider(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.status)
			_, _ = w.Write([]byte(tc.body))
		})
		_, err := c.Chat(context.Background(), ChatRequest{})
		if err == nil || CodeOf(err) != tc.code {
			t.Errorf("status %d -> code %s (err %v), want %s", tc.status, CodeOf(err), err, tc.code)
		}
		if MessageBn(CodeOf(err)) == "" {
			t.Errorf("status %d has no Bangla hint", tc.status)
		}
	}
}

func TestTimeoutCancellationAndBadJSON(t *testing.T) {
	c, _ := newMockProvider(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(300 * time.Millisecond):
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	_, err := c.Chat(ctx, ChatRequest{})
	if err == nil || (CodeOf(err) != CodeTimeout && CodeOf(err) != CodeCancelled) {
		t.Fatalf("timeout err = %v code=%s", err, CodeOf(err))
	}
	if MessageBn(CodeTimeout) == "" || MessageBn(CodeNetwork) == "" || MessageBn(CodeRateLimit) == "" {
		t.Fatal("missing Bangla error hints")
	}

	bad, _ := newMockProvider(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`not-json`))
	})
	if _, err := bad.Chat(context.Background(), ChatRequest{}); CodeOf(err) != CodeInvalidResponse {
		t.Fatalf("bad json code = %s (%v)", CodeOf(err), err)
	}
	if _, err := bad.ChatStream(context.Background(), ChatRequest{}, nil); CodeOf(err) != CodeInvalidResponse {
		t.Fatalf("bad stream json code = %s (%v)", CodeOf(err), err)
	}
	if !errors.Is(&Error{Code: CodeNetwork, Cause: context.Canceled}, context.Canceled) {
		t.Fatal("Error.Unwrap should expose cause")
	}
}

func TestChatStreamCancellationStops(t *testing.T) {
	started := make(chan struct{})
	c, _ := newMockProvider(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		fmt.Fprint(w, "data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":\"এক\"}}]}\n\n")
		if flusher != nil {
			flusher.Flush()
		}
		close(started)
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	})
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		<-started
		cancel()
	}()
	_, err := c.ChatStream(ctx, ChatRequest{Model: "auto"}, nil)
	if err == nil || CodeOf(err) != CodeCancelled {
		t.Fatalf("stream cancel err = %v code=%s", err, CodeOf(err))
	}
}
