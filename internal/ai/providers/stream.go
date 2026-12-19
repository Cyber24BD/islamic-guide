package providers

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

type completionChunk struct {
	Choices []struct {
		Index        int             `json:"index"`
		FinishReason string          `json:"finish_reason"`
		Delta        deltaPayload    `json:"delta"`
		Message      *messagePayload `json:"message"`
	} `json:"choices"`
	Usage *Usage `json:"usage"`
	Error any    `json:"error"`
}

type deltaPayload struct {
	Role      string          `json:"role"`
	Content   string          `json:"content"`
	ToolCalls []toolCallDelta `json:"tool_calls"`
}

type messagePayload struct {
	Role      string          `json:"role"`
	Content   string          `json:"content"`
	ToolCalls []toolCallDelta `json:"tool_calls"`
}

type toolCallDelta struct {
	Index    int    `json:"index"`
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type accumulator struct {
	content strings.Builder
	calls   map[int]*ToolCall
	order   []int
	finish  string
	usage   Usage
	onDelta func(string)
}

func newAccumulator(onDelta func(string)) *accumulator {
	return &accumulator{calls: map[int]*ToolCall{}, onDelta: onDelta}
}

func (a *accumulator) addDelta(choice int, reason string, d deltaPayload) {
	if reason != "" {
		a.finish = reason
	}
	if d.Content != "" {
		a.content.WriteString(d.Content)
		if a.onDelta != nil {
			a.onDelta(d.Content)
		}
	}
	for _, tc := range d.ToolCalls {
		idx := tc.Index
		cur, ok := a.calls[idx]
		if !ok {
			cur = &ToolCall{Type: "function"}
			a.calls[idx] = cur
			a.order = append(a.order, idx)
		}
		if tc.ID != "" {
			cur.ID = tc.ID
		}
		if tc.Type != "" {
			cur.Type = tc.Type
		}
		if tc.Function.Name != "" {
			cur.Function.Name += tc.Function.Name
		}
		if tc.Function.Arguments != "" {
			cur.Function.Arguments += tc.Function.Arguments
		}
	}
}

func (a *accumulator) addMessage(m messagePayload) {
	if m.Content != "" {
		a.content.WriteString(m.Content)
		if a.onDelta != nil {
			a.onDelta(m.Content)
		}
	}
	for i, tc := range m.ToolCalls {
		idx := tc.Index
		if idx == 0 && i > 0 {
			idx = i
		}
		call := ToolCall{ID: tc.ID, Type: tc.Type}
		if call.Type == "" {
			call.Type = "function"
		}
		call.Function.Name = tc.Function.Name
		call.Function.Arguments = tc.Function.Arguments
		a.calls[idx] = &call
		a.order = append(a.order, idx)
	}
}

func (a *accumulator) result() ChatResponse {
	res := ChatResponse{Content: a.content.String(), FinishReason: a.finish, Usage: a.usage}
	seen := map[int]bool{}
	for _, idx := range a.order {
		if seen[idx] {
			continue
		}
		seen[idx] = true
		call := *a.calls[idx]
		if call.ID == "" {
			call.ID = "call_" + itoa(idx)
		}
		res.ToolCalls = append(res.ToolCalls, call)
	}
	return res
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

// Chat performs a non-streaming completion.
func (c *Client) Chat(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	req.Stream = false
	httpReq, err := c.newRequest(ctx, http.MethodPost, "/chat/completions", req)
	if err != nil {
		return ChatResponse{}, err
	}
	_, data, err := c.do(httpReq)
	if err != nil {
		return ChatResponse{}, err
	}
	return parseChatJSON(data)
}

// ChatStream performs a streaming completion, calling onDelta for each text
// fragment. Providers that reply with a plain JSON body are also accepted.
func (c *Client) ChatStream(ctx context.Context, req ChatRequest, onDelta func(string)) (ChatResponse, error) {
	req.Stream = true
	httpReq, err := c.newRequest(ctx, http.MethodPost, "/chat/completions", req)
	if err != nil {
		return ChatResponse{}, err
	}
	httpReq.Header.Set("Accept", "text/event-stream, application/json")
	resp, err := c.http.Do(httpReq)
	if err != nil {
		return ChatResponse{}, normalizeTransportError(ctx, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return ChatResponse{}, statusError(resp.StatusCode, body)
	}
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if strings.Contains(ct, "application/json") && !strings.Contains(ct, "event-stream") {
		data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
		if err != nil {
			return ChatResponse{}, normalizeTransportError(ctx, err)
		}
		res, perr := parseChatJSON(data)
		if perr != nil {
			return ChatResponse{}, perr
		}
		if onDelta != nil && res.Content != "" {
			onDelta(res.Content)
		}
		return res, nil
	}
	return parseSSE(ctx, resp.Body, onDelta)
}

func parseSSE(ctx context.Context, body io.Reader, onDelta func(string)) (ChatResponse, error) {
	acc := newAccumulator(onDelta)
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 0, 64*1024), 2<<20)
	sawData := false
	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return acc.result(), normalizeTransportError(ctx, err)
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		sawData = true
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "[DONE]" {
			break
		}
		chunk, err := decodeChunk([]byte(payload))
		if err != nil {
			return acc.result(), err
		}
		if msg := errorMessageFromBody([]byte(payload)); msg != "" && len(chunk.Choices) == 0 {
			return acc.result(), &Error{Code: CodeServer, Message: msg}
		}
		if chunk.Usage != nil {
			acc.usage = *chunk.Usage
		}
		for _, ch := range chunk.Choices {
			if ch.Message != nil {
				acc.addMessage(*ch.Message)
				continue
			}
			acc.addDelta(ch.Index, ch.FinishReason, ch.Delta)
		}
	}
	if err := scanner.Err(); err != nil {
		return acc.result(), normalizeTransportError(ctx, err)
	}
	if !sawData {
		return acc.result(), &Error{Code: CodeInvalidResponse, Message: "provider returned no stream data"}
	}
	return acc.result(), nil
}

func decodeChunk(data []byte) (completionChunk, error) {
	var chunk completionChunk
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&chunk); err != nil {
		return chunk, &Error{Code: CodeInvalidResponse, Message: "cannot parse stream chunk", Cause: err}
	}
	return chunk, nil
}

func parseChatJSON(data []byte) (ChatResponse, error) {
	var raw struct {
		Choices []struct {
			FinishReason string          `json:"finish_reason"`
			Message      *messagePayload `json:"message"`
		} `json:"choices"`
		Usage *Usage `json:"usage"`
		Error any    `json:"error"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return ChatResponse{}, &Error{Code: CodeInvalidResponse, Message: "cannot parse provider response", Cause: err}
	}
	if msg := errorMessageFromBody(data); msg != "" && len(raw.Choices) == 0 {
		return ChatResponse{}, &Error{Code: CodeServer, Message: msg}
	}
	if len(raw.Choices) == 0 {
		return ChatResponse{}, &Error{Code: CodeInvalidResponse, Message: "provider returned no choices"}
	}
	acc := newAccumulator(nil)
	ch := raw.Choices[0]
	acc.finish = ch.FinishReason
	if raw.Usage != nil {
		acc.usage = *raw.Usage
	}
	if ch.Message != nil {
		acc.addMessage(*ch.Message)
	} else {
		return ChatResponse{}, &Error{Code: CodeInvalidResponse, Message: "provider response has no message"}
	}
	return acc.result(), nil
}
