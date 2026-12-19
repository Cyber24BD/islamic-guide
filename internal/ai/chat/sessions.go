// Package chat implements the AI chat engine: persisted sessions and messages,
// the streaming tool loop, approval gating for mutating tools and citation capture.
package chat

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"islamic-guide/internal/ai/providers"
	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
)

var (
	// ErrSessionNotFound marks a missing chat session.
	ErrSessionNotFound = errors.New("chat: session not found")
	// ErrBusy marks a session that already has a running reply.
	ErrBusy = errors.New("chat: session is busy")
	// ErrValidation marks invalid chat input.
	ErrValidation = errors.New("chat: validation error")
)

// Roles and message statuses stored in ai_chat_messages.
const (
	RoleUser      = "user"
	RoleAssistant = "assistant"
	RoleTool      = "tool"

	StatusDone      = "done"
	StatusStreaming = "streaming"
	StatusStopped   = "stopped"
	StatusError     = "error"

	ApprovalNone     = "none"
	ApprovalPending  = "pending"
	ApprovalApproved = "approved"
	ApprovalRejected = "rejected"
)

// Session is an AI chat session row.
type Session struct {
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	ProviderID   int64  `json:"providerId"`
	Model        string `json:"model"`
	AutoApprove  bool   `json:"autoApprove"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
	MessageCount int    `json:"messageCount"`
}

// Message is one persisted chat message, tool call or tool result.
type Message struct {
	ID             int64                `json:"id"`
	SessionID      int64                `json:"sessionId"`
	Role           string               `json:"role"`
	Content        string               `json:"content"`
	ToolCallID     string               `json:"toolCallId,omitempty"`
	ToolName       string               `json:"toolName,omitempty"`
	ToolArgs       string               `json:"toolArgs,omitempty"`
	ToolResult     string               `json:"toolResult,omitempty"`
	ToolCalls      []providers.ToolCall `json:"toolCalls,omitempty"`
	ApprovalStatus string               `json:"approvalStatus,omitempty"`
	Status         string               `json:"status,omitempty"`
	Citations      []events.AICitation  `json:"citations,omitempty"`
	CreatedAt      string               `json:"createdAt"`
}

// SessionDetail is a session with its ordered messages.
type SessionDetail struct {
	Session
	Messages []Message `json:"messages"`
}

// SessionInput is the payload for creating or updating a session.
type SessionInput struct {
	Title       string `json:"title"`
	ProviderID  int64  `json:"providerId"`
	Model       string `json:"model"`
	AutoApprove bool   `json:"autoApprove"`
}

func (e *Engine) stamp() string { return e.now().UTC().Format(time.RFC3339) }

// CreateSession inserts a new chat session.
func (e *Engine) CreateSession(in SessionInput) (Session, error) {
	title := strings.TrimSpace(in.Title)
	if utf8.RuneCountInString(title) > 120 {
		return Session{}, fmt.Errorf("%w: title is too long", ErrValidation)
	}
	if strings.TrimSpace(in.Model) == "" {
		in.Model = ""
	}
	now := e.stamp()
	res, err := e.st.DB().Exec(`INSERT INTO ai_chat_sessions(title, provider_id, model, auto_approve, created_at, updated_at) VALUES(?,?,?,?,?,?)`,
		title, in.ProviderID, strings.TrimSpace(in.Model), boolInt(in.AutoApprove), now, now)
	if err != nil {
		return Session{}, err
	}
	id, _ := res.LastInsertId()
	return Session{ID: id, Title: title, ProviderID: in.ProviderID, Model: strings.TrimSpace(in.Model), AutoApprove: in.AutoApprove, CreatedAt: now, UpdatedAt: now}, nil
}

// ListSessions returns sessions newest first with message counts.
func (e *Engine) ListSessions(limit int) ([]Session, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	rows, err := e.st.DB().Query(`SELECT s.id, s.title, s.provider_id, s.model, s.auto_approve, s.created_at, s.updated_at,
		(SELECT COUNT(*) FROM ai_chat_messages m WHERE m.session_id = s.id)
		FROM ai_chat_sessions s ORDER BY s.updated_at DESC, s.id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Session{}
	for rows.Next() {
		s, err := scanSession(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func scanSession(sc interface{ Scan(...any) error }) (Session, error) {
	var s Session
	var auto int
	err := sc.Scan(&s.ID, &s.Title, &s.ProviderID, &s.Model, &auto, &s.CreatedAt, &s.UpdatedAt, &s.MessageCount)
	if err != nil {
		return Session{}, err
	}
	s.AutoApprove = auto != 0
	return s, nil
}

// GetSession returns one session.
func (e *Engine) GetSession(id int64) (Session, error) {
	row := e.st.DB().QueryRow(`SELECT s.id, s.title, s.provider_id, s.model, s.auto_approve, s.created_at, s.updated_at,
		(SELECT COUNT(*) FROM ai_chat_messages m WHERE m.session_id = s.id) FROM ai_chat_sessions s WHERE s.id=?`, id)
	s, err := scanSession(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Session{}, ErrSessionNotFound
	}
	return s, err
}

// SessionDetail returns a session with all messages in order.
func (e *Engine) SessionDetail(id int64) (SessionDetail, error) {
	s, err := e.GetSession(id)
	if err != nil {
		return SessionDetail{}, err
	}
	msgs, err := e.listMessages(id)
	if err != nil {
		return SessionDetail{}, err
	}
	return SessionDetail{Session: s, Messages: msgs}, nil
}

// ListMessages returns the messages of a session in chronological order.
func (e *Engine) ListMessages(sessionID int64) ([]Message, error) { return e.listMessages(sessionID) }

func (e *Engine) listMessages(sessionID int64) ([]Message, error) {
	rows, err := e.st.DB().Query(`SELECT id, session_id, role, content, tool_call_id, tool_name, tool_args_json, tool_result_json, tool_calls_json, approval_status, status, citations_json, created_at
		FROM ai_chat_messages WHERE session_id=? ORDER BY id`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Message{}
	for rows.Next() {
		m, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func scanMessage(sc interface{ Scan(...any) error }) (Message, error) {
	var m Message
	var callsJSON, citesJSON string
	err := sc.Scan(&m.ID, &m.SessionID, &m.Role, &m.Content, &m.ToolCallID, &m.ToolName, &m.ToolArgs, &m.ToolResult, &callsJSON, &m.ApprovalStatus, &m.Status, &citesJSON, &m.CreatedAt)
	if err != nil {
		return Message{}, err
	}
	if callsJSON != "" && callsJSON != "[]" {
		_ = json.Unmarshal([]byte(callsJSON), &m.ToolCalls)
	}
	if citesJSON != "" && citesJSON != "[]" {
		_ = json.Unmarshal([]byte(citesJSON), &m.Citations)
	}
	return m, nil
}

// RenameSession updates a session title and refreshed updated_at.
func (e *Engine) RenameSession(id int64, title string) error {
	title = strings.TrimSpace(title)
	if title == "" || utf8.RuneCountInString(title) > 120 {
		return fmt.Errorf("%w: title must be 1-120 characters", ErrValidation)
	}
	res, err := e.st.DB().Exec(`UPDATE ai_chat_sessions SET title=?, updated_at=? WHERE id=?`, title, e.stamp(), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrSessionNotFound
	}
	return nil
}

// DeleteSession removes a session and its messages.
func (e *Engine) DeleteSession(id int64) error {
	if _, err := e.GetSession(id); err != nil {
		return err
	}
	e.Stop(id)
	_, err := e.st.DB().Exec(`DELETE FROM ai_chat_sessions WHERE id=?`, id)
	return err
}

// SetSessionOptions updates provider, model and auto-approve for a session.
func (e *Engine) SetSessionOptions(id, providerID int64, model string, autoApprove bool) (Session, error) {
	model = strings.TrimSpace(model)
	if utf8.RuneCountInString(model) > 120 {
		return Session{}, fmt.Errorf("%w: model is too long", ErrValidation)
	}
	res, err := e.st.DB().Exec(`UPDATE ai_chat_sessions SET provider_id=?, model=?, auto_approve=?, updated_at=? WHERE id=?`,
		providerID, model, boolInt(autoApprove), e.stamp(), id)
	if err != nil {
		return Session{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Session{}, ErrSessionNotFound
	}
	return e.GetSession(id)
}

// SetSessionAutoApprove toggles auto-approve for write tools (delete still asks).
func (e *Engine) SetSessionAutoApprove(id int64, auto bool) (Session, error) {
	res, err := e.st.DB().Exec(`UPDATE ai_chat_sessions SET auto_approve=?, updated_at=? WHERE id=?`, boolInt(auto), e.stamp(), id)
	if err != nil {
		return Session{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Session{}, ErrSessionNotFound
	}
	return e.GetSession(id)
}

// SetSessionTitleIfEmpty fills a default title from the first user message.
func (e *Engine) SetSessionTitleIfEmpty(id int64, text string) error {
	title := deriveTitle(text)
	if title == "" {
		return nil
	}
	_, err := e.st.DB().Exec(`UPDATE ai_chat_sessions SET title=?, updated_at=? WHERE id=? AND TRIM(title)=''`, title, e.stamp(), id)
	return err
}

func deriveTitle(text string) string {
	line := strings.TrimSpace(strings.SplitN(strings.TrimSpace(text), "\n", 2)[0])
	if line == "" {
		return ""
	}
	runes := []rune(line)
	if len(runes) > 48 {
		return string(runes[:48]) + "…"
	}
	return line
}

// AppendMessage persists a message and returns it with its new ID.
func (e *Engine) AppendMessage(m Message) (Message, error) {
	if m.Role == "" {
		return Message{}, fmt.Errorf("%w: role is required", ErrValidation)
	}
	if m.ApprovalStatus == "" {
		m.ApprovalStatus = ApprovalNone
	}
	if m.Status == "" {
		m.Status = StatusDone
	}
	if m.CreatedAt == "" {
		m.CreatedAt = e.stamp()
	}
	calls := "[]"
	if len(m.ToolCalls) > 0 {
		if b, err := json.Marshal(m.ToolCalls); err == nil {
			calls = string(b)
		}
	}
	cites := "[]"
	if len(m.Citations) > 0 {
		if b, err := json.Marshal(m.Citations); err == nil {
			cites = string(b)
		}
	}
	res, err := e.st.DB().Exec(`INSERT INTO ai_chat_messages(session_id, role, content, tool_call_id, tool_name, tool_args_json, tool_result_json, tool_calls_json, approval_status, status, citations_json, created_at)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`,
		m.SessionID, m.Role, m.Content, m.ToolCallID, m.ToolName, m.ToolArgs, m.ToolResult, calls, m.ApprovalStatus, m.Status, cites, m.CreatedAt)
	if err != nil {
		return Message{}, err
	}
	m.ID, _ = res.LastInsertId()
	_, _ = e.st.DB().Exec(`UPDATE ai_chat_sessions SET updated_at=? WHERE id=?`, e.stamp(), m.SessionID)
	return m, nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// providerHistory converts persisted messages into provider chat messages.
func providerHistory(msgs []Message) []providers.Message {
	out := make([]providers.Message, 0, len(msgs))
	for _, m := range msgs {
		switch m.Role {
		case RoleUser:
			if strings.TrimSpace(m.Content) != "" {
				out = append(out, providers.Message{Role: "user", Content: m.Content})
			}
		case RoleAssistant:
			if strings.TrimSpace(m.Content) == "" && len(m.ToolCalls) == 0 {
				continue
			}
			out = append(out, providers.Message{Role: "assistant", Content: m.Content, ToolCalls: m.ToolCalls})
		case RoleTool:
			content := m.ToolResult
			if strings.TrimSpace(content) == "" {
				content = `{"ok":false,"error":"no result"}`
			}
			out = append(out, providers.Message{Role: "tool", ToolCallID: m.ToolCallID, Name: m.ToolName, Content: content})
		}
	}
	return out
}

// ensure store import is used for compile-time clarity of the DB contract.
var _ = store.AuditRow{}
