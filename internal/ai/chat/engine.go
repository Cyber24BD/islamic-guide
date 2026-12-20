package chat

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"islamic-guide/internal/ai/guard"
	"islamic-guide/internal/ai/providers"
	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/tools"
)

const (
	defaultMaxSteps = 8
	maxMessageRunes = 8000
)

// ProviderInfo is the resolved runtime configuration of a provider.
type ProviderInfo struct {
	ID           int64
	Name         string
	BaseURL      string
	APIKey       string
	DefaultModel string
	Enabled      bool
}

// Completer is the streaming completion contract used by the chat loop.
type Completer interface {
	ChatStream(ctx context.Context, req providers.ChatRequest, onDelta func(string)) (providers.ChatResponse, error)
}

// Deps configures the chat engine.
type Deps struct {
	Store           *store.Store
	Bus             *events.Bus
	Tools           *tools.Registry
	Guard           *guard.Executor
	Approvals       *ApprovalManager
	SystemPrompt    func(screenContext string) string
	ResolveProvider func(providerID int64) (ProviderInfo, error)
	NewClient       func(info ProviderInfo) (Completer, error)
	Now             func() time.Time
	MaxSteps        int
}

type runHandle struct {
	cancel context.CancelFunc
	done   chan struct{}
}

// Engine runs grounded chat sessions with tools and approvals.
type Engine struct {
	st        *store.Store
	bus       *events.Bus
	reg       *tools.Registry
	guard     *guard.Executor
	approvals *ApprovalManager
	prompt    func(string) string
	resolve   func(int64) (ProviderInfo, error)
	newClient func(ProviderInfo) (Completer, error)
	now       func() time.Time
	maxSteps  int

	mu   sync.Mutex
	runs map[int64]*runHandle
}

// NewEngine creates a chat engine.
func NewEngine(d Deps) *Engine {
	e := &Engine{
		st: d.Store, bus: d.Bus, reg: d.Tools, guard: d.Guard, approvals: d.Approvals,
		prompt: d.SystemPrompt, resolve: d.ResolveProvider, newClient: d.NewClient,
		now: d.Now, maxSteps: d.MaxSteps, runs: map[int64]*runHandle{},
	}
	if e.bus == nil {
		e.bus = events.NewBus()
	}
	if e.approvals == nil {
		e.approvals = NewApprovalManager()
	}
	if e.now == nil {
		e.now = time.Now
	}
	if e.maxSteps <= 0 {
		e.maxSteps = defaultMaxSteps
	}
	if e.newClient == nil {
		e.newClient = func(info ProviderInfo) (Completer, error) {
			return providers.New(info.BaseURL, info.APIKey, providers.Options{Timeout: 120 * time.Second})
		}
	}
	return e
}

// Approvals returns the approval manager (shared with the facade and MCP).
func (e *Engine) Approvals() *ApprovalManager { return e.approvals }

// SystemPrompt returns the rendered system prompt for a screen context.
func (e *Engine) SystemPrompt(screenContext string) string {
	if e.prompt == nil {
		return ""
	}
	return e.prompt(screenContext)
}

// Send validates the request, persists the user message and starts the
// streaming reply in the background. Progress is delivered as bus events.
func (e *Engine) Send(sessionID int64, text, screenContext string) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return fmt.Errorf("%w: message is empty", ErrValidation)
	}
	if utf8.RuneCountInString(text) > maxMessageRunes {
		return fmt.Errorf("%w: message is too long", ErrValidation)
	}
	session, err := e.GetSession(sessionID)
	if err != nil {
		return err
	}
	if e.resolve == nil {
		return errors.New("chat: provider resolver is not configured")
	}
	info, err := e.resolve(session.ProviderID)
	if err != nil {
		return fmt.Errorf("chat: resolve provider: %w", err)
	}
	if !info.Enabled {
		return errors.New("chat: provider is disabled")
	}
	client, err := e.newClient(info)
	if err != nil {
		return fmt.Errorf("chat: provider client: %w", err)
	}
	model := strings.TrimSpace(session.Model)
	if model == "" {
		model = strings.TrimSpace(info.DefaultModel)
	}
	if model == "" {
		return errors.New("chat: no model selected")
	}

	e.mu.Lock()
	if _, busy := e.runs[sessionID]; busy {
		e.mu.Unlock()
		return ErrBusy
	}
	ctx, cancel := context.WithCancel(context.Background())
	handle := &runHandle{cancel: cancel, done: make(chan struct{})}
	e.runs[sessionID] = handle
	e.mu.Unlock()

	cleanup := func() {
		cancel()
		e.mu.Lock()
		if cur, ok := e.runs[sessionID]; ok && cur == handle {
			delete(e.runs, sessionID)
		}
		e.mu.Unlock()
		close(handle.done)
	}

	if _, err := e.AppendMessage(Message{SessionID: sessionID, Role: RoleUser, Content: text, Status: StatusDone}); err != nil {
		cleanup()
		return err
	}
	_ = e.SetSessionTitleIfEmpty(sessionID, text)
	go func() {
		defer cleanup()
		e.runChat(ctx, session, client, model, screenContext)
	}()
	return nil
}

// Stop cancels the running reply of a session and rejects pending approvals.
func (e *Engine) Stop(sessionID int64) error {
	e.mu.Lock()
	handle := e.runs[sessionID]
	e.mu.Unlock()
	if handle != nil {
		handle.cancel()
	}
	e.approvals.CancelSession(sessionID)
	return nil
}

// CancelAll stops every running reply and rejects all pending approvals.
func (e *Engine) CancelAll() {
	e.mu.Lock()
	handles := make([]*runHandle, 0, len(e.runs))
	for _, h := range e.runs {
		handles = append(handles, h)
	}
	e.mu.Unlock()
	for _, h := range handles {
		h.cancel()
	}
	e.approvals.CancelSession(0)
}

// Approve resolves a pending approval request.
func (e *Engine) Approve(requestID string, approved bool) error {
	if !e.approvals.Resolve(requestID, approved) {
		return errors.New("chat: approval request is not pending")
	}
	return nil
}

// PendingApprovals lists pending approvals, optionally for one session.
func (e *Engine) PendingApprovals(sessionID int64) []events.AIApprovalPayload {
	return e.approvals.Pending(sessionID)
}

// CancelAllAndWait cancels every running reply and waits for the goroutines to
// finish or for ctx to expire (used before backup restore closes the database).
func (e *Engine) CancelAllAndWait(ctx context.Context) error {
	e.CancelAll()
	e.mu.Lock()
	handles := make([]*runHandle, 0, len(e.runs))
	for _, h := range e.runs {
		handles = append(handles, h)
	}
	e.mu.Unlock()
	for _, h := range handles {
		select {
		case <-h.done:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

// Active reports whether a session currently has a running reply.
func (e *Engine) Active(sessionID int64) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	_, ok := e.runs[sessionID]
	return ok
}

// Wait blocks until the current run of a session finishes (used by tests).
func (e *Engine) Wait(sessionID int64) {
	e.mu.Lock()
	handle := e.runs[sessionID]
	e.mu.Unlock()
	if handle != nil {
		<-handle.done
	}
}
