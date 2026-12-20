// Package ai is the AI facade: provider management, chat sessions, the grounded
// tool loop, approvals and audit/undo. It is plain Go and never imports Wails.
package ai

import (
	"context"
	"errors"
	"strings"
	"time"

	"islamic-guide/internal/ai/chat"
	"islamic-guide/internal/ai/guard"
	"islamic-guide/internal/ai/prompts"
	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/ports"
	"islamic-guide/internal/kernel/secrets"
	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/tools"
)

type chatProviderInfo = chat.ProviderInfo

// Deps configures the AI service.
type Deps struct {
	Store    *store.Store
	Secrets  *secrets.Manager
	Bus      *events.Bus
	Tools    *tools.Registry
	Guard    *guard.Executor
	Calendar ports.Calendar
	Now      func() time.Time
}

// Service is the AI facade used by the app runtime and Wails shell.
type Service struct {
	st      *store.Store
	sec     *secrets.Manager
	bus     *events.Bus
	grd     *guard.Executor
	eng     *chat.Engine
	builder *prompts.Builder
	now     func() time.Time
}

// NewService creates the AI service, wiring the chat engine and KeyRoute preset.
func NewService(d Deps) *Service {
	now := d.Now
	if now == nil {
		now = time.Now
	}
	bus := d.Bus
	if bus == nil {
		bus = events.NewBus()
	}
	builder := prompts.NewBuilder(d.Store, d.Calendar, now)
	s := &Service{st: d.Store, sec: d.Secrets, bus: bus, grd: d.Guard, builder: builder, now: now}
	s.eng = chat.NewEngine(chat.Deps{
		Store:           d.Store,
		Bus:             bus,
		Tools:           d.Tools,
		Guard:           d.Guard,
		SystemPrompt:    builder.System,
		ResolveProvider: s.providerInfo,
		Now:             now,
	})
	_ = s.EnsureKeyRoutePreset()
	return s
}

func (s *Service) stamp() string { return s.now().UTC().Format(time.RFC3339) }

// Engine exposes the chat engine to wiring and tests.
func (s *Service) Engine() *chat.Engine { return s.eng }

// Guard exposes the audit executor.
func (s *Service) Guard() *guard.Executor { return s.grd }

// SystemPrompt renders the Bangla system prompt for a screen context.
func (s *Service) SystemPrompt(screenContext string) string {
	return s.builder.System(screenContext)
}

// SetClock overrides the clock for the engine and prompt builder.
func (s *Service) SetClock(fn func() time.Time) {
	if fn == nil {
		return
	}
	s.now = fn
	s.builder.SetClock(fn)
}

// Sessions ------------------------------------------------------------------

// CreateSession creates a chat session.
func (s *Service) CreateSession(in chat.SessionInput) (chat.Session, error) {
	sess, err := s.eng.CreateSession(in)
	if err == nil {
		s.bus.Changed("ai", "session-created", sess.ID)
	}
	return sess, err
}

// ListSessions lists chat sessions newest first.
func (s *Service) ListSessions(limit int) ([]chat.Session, error) {
	return s.eng.ListSessions(limit)
}

// GetSession returns a session with all messages.
func (s *Service) GetSession(id int64) (chat.SessionDetail, error) {
	return s.eng.SessionDetail(id)
}

// RenameSession updates a session title.
func (s *Service) RenameSession(id int64, title string) error {
	if err := s.eng.RenameSession(id, title); err != nil {
		return err
	}
	s.bus.Changed("ai", "session-renamed", id)
	return nil
}

// DeleteSession removes a session and stops any active reply.
func (s *Service) DeleteSession(id int64) error {
	if err := s.eng.DeleteSession(id); err != nil {
		return err
	}
	s.bus.Changed("ai", "session-deleted", id)
	return nil
}

// SetSessionOptions updates provider, model and auto-approve for a session.
func (s *Service) SetSessionOptions(id, providerID int64, model string, autoApprove bool) (chat.Session, error) {
	sess, err := s.eng.SetSessionOptions(id, providerID, model, autoApprove)
	if err == nil {
		s.bus.Changed("ai", "session-updated", id)
	}
	return sess, err
}

// SetSessionAutoApprove toggles auto-approve for write tools.
func (s *Service) SetSessionAutoApprove(id int64, auto bool) (chat.Session, error) {
	sess, err := s.eng.SetSessionAutoApprove(id, auto)
	if err == nil {
		s.bus.Changed("ai", "session-updated", id)
	}
	return sess, err
}

// Send starts a streaming reply for the session.
func (s *Service) Send(sessionID int64, text, screenContext string) error {
	return s.eng.Send(sessionID, text, screenContext)
}

// Stop cancels the running reply of a session.
func (s *Service) Stop(sessionID int64) error { return s.eng.Stop(sessionID) }

// Approve resolves a pending approval request.
func (s *Service) Approve(requestID string, approved bool) error {
	return s.eng.Approve(requestID, approved)
}

// PendingApprovals lists pending approvals for a session (0 = all).
func (s *Service) PendingApprovals(sessionID int64) []events.AIApprovalPayload {
	return s.eng.PendingApprovals(sessionID)
}

// Active reports whether a session has a running reply.
func (s *Service) Active(sessionID int64) bool { return s.eng.Active(sessionID) }

// Wait blocks until the current run of a session finishes (tests).
func (s *Service) Wait(sessionID int64) { s.eng.Wait(sessionID) }

// CancelAll stops every running reply and rejects all pending approvals.
func (s *Service) CancelAll() { s.eng.CancelAll() }

// CancelAllAndWait cancels active replies and waits for them to stop.
func (s *Service) CancelAllAndWait(ctx context.Context) error { return s.eng.CancelAllAndWait(ctx) }

// Audit ---------------------------------------------------------------------

// ListAudit returns the newest audit rows first.
func (s *Service) ListAudit(limit, offset int) ([]store.AuditRow, error) {
	if s.grd == nil {
		return nil, errors.New("ai: audit is not configured")
	}
	return s.grd.List(limit, offset)
}

// GetAudit returns one audit row.
func (s *Service) GetAudit(id int64) (*store.AuditRow, error) {
	if s.grd == nil {
		return nil, errors.New("ai: audit is not configured")
	}
	return s.grd.Get(id)
}

// UndoAudit reverses an applied audited action.
func (s *Service) UndoAudit(id int64) error {
	if s.grd == nil {
		return errors.New("ai: audit is not configured")
	}
	err := s.grd.Undo(context.Background(), id)
	if err == nil {
		s.bus.Changed("audit", "undone", id)
	}
	return err
}

// ToolNameLabel returns a short Bangla label for a tool name (used by UI helpers).
func ToolNameLabel(name string) string {
	if i := strings.IndexByte(name, '_'); i > 0 {
		return name[:i]
	}
	return name
}
