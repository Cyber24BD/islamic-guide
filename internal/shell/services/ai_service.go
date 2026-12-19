package services

import (
	"islamic-guide/internal/ai"
	"islamic-guide/internal/ai/chat"
	"islamic-guide/internal/app"
	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
)

// AIService is the Wails-bound facade for the grounded AI assistant, provider
// settings and the audit trail.
type AIService struct{ rt *app.Runtime }

// NewAIService creates the AI facade.
func NewAIService(rt *app.Runtime) *AIService { return &AIService{rt: rt} }

// Providers -----------------------------------------------------------------

// ListProviders returns all configured AI providers.
func (s *AIService) ListProviders() ([]ai.Provider, error) {
	return s.rt.AI.ListProviders()
}

// GetProvider returns one provider by id.
func (s *AIService) GetProvider(id int64) (ai.Provider, error) {
	return s.rt.AI.GetProvider(id)
}

// CreateProvider adds a provider; the API key is stored outside the database.
func (s *AIService) CreateProvider(in ai.ProviderInput) (ai.Provider, error) {
	return s.rt.AI.CreateProvider(in)
}

// UpdateProvider edits a provider. An empty apiKey keeps the stored secret.
func (s *AIService) UpdateProvider(id int64, in ai.ProviderInput) (ai.Provider, error) {
	return s.rt.AI.UpdateProvider(id, in)
}

// DeleteProvider removes a provider, its cached models and its secret.
func (s *AIService) DeleteProvider(id int64) error {
	return s.rt.AI.DeleteProvider(id)
}

// SetProviderKey stores or clears a provider API key.
func (s *AIService) SetProviderKey(id int64, key string) (ai.Provider, error) {
	return s.rt.AI.SetProviderKey(id, key)
}

// SetDefaultModel updates the provider default model.
func (s *AIService) SetDefaultModel(id int64, model string) (ai.Provider, error) {
	return s.rt.AI.SetDefaultModel(id, model)
}

// ListModels returns cached models for a provider.
func (s *AIService) ListModels(id int64) ([]ai.Model, error) {
	return s.rt.AI.ListModels(id)
}

// FetchModels refreshes the model list from GET /models.
func (s *AIService) FetchModels(id int64) ([]ai.Model, error) {
	return s.rt.AI.FetchModels(id)
}

// TestProvider checks connectivity to the provider.
func (s *AIService) TestProvider(id int64) (ai.ConnectionTest, error) {
	return s.rt.AI.TestProvider(id)
}

// SystemPrompt renders the grounded Bangla system prompt for a screen context.
func (s *AIService) SystemPrompt(screenContext string) string {
	return s.rt.AI.SystemPrompt(screenContext)
}

// Sessions ------------------------------------------------------------------

// CreateSession creates a chat session.
func (s *AIService) CreateSession(in chat.SessionInput) (chat.Session, error) {
	return s.rt.AI.CreateSession(in)
}

// ListSessions lists chat sessions newest first.
func (s *AIService) ListSessions(limit int) ([]chat.Session, error) {
	return s.rt.AI.ListSessions(limit)
}

// GetSession returns a session with all of its messages.
func (s *AIService) GetSession(id int64) (chat.SessionDetail, error) {
	return s.rt.AI.GetSession(id)
}

// RenameSession updates a session title.
func (s *AIService) RenameSession(id int64, title string) error {
	return s.rt.AI.RenameSession(id, title)
}

// DeleteSession removes a session.
func (s *AIService) DeleteSession(id int64) error {
	return s.rt.AI.DeleteSession(id)
}

// SetSessionOptions updates provider, model and auto-approve for a session.
func (s *AIService) SetSessionOptions(id, providerID int64, model string, autoApprove bool) (chat.Session, error) {
	return s.rt.AI.SetSessionOptions(id, providerID, model, autoApprove)
}

// SetSessionAutoApprove toggles auto-approve for write tools (deletes still ask).
func (s *AIService) SetSessionAutoApprove(id int64, auto bool) (chat.Session, error) {
	return s.rt.AI.SetSessionAutoApprove(id, auto)
}

// Send persists the user message and starts a streaming reply.
func (s *AIService) Send(sessionID int64, text, screenContext string) error {
	return s.rt.AI.Send(sessionID, text, screenContext)
}

// Stop cancels the running reply of a session and rejects pending approvals.
func (s *AIService) Stop(sessionID int64) error {
	return s.rt.AI.Stop(sessionID)
}

// Approve resolves a pending approval request.
func (s *AIService) Approve(requestID string, approved bool) error {
	return s.rt.AI.Approve(requestID, approved)
}

// PendingApprovals lists pending tool approvals for a session (0 = all).
func (s *AIService) PendingApprovals(sessionID int64) []events.AIApprovalPayload {
	return s.rt.AI.PendingApprovals(sessionID)
}

// Active reports whether a session currently has a running reply.
func (s *AIService) Active(sessionID int64) bool {
	return s.rt.AI.Active(sessionID)
}

// Audit ---------------------------------------------------------------------

// ListAudit returns the newest audit rows first.
func (s *AIService) ListAudit(limit, offset int) ([]store.AuditRow, error) {
	return s.rt.AI.ListAudit(limit, offset)
}

// GetAudit returns one audit row.
func (s *AIService) GetAudit(id int64) (*store.AuditRow, error) {
	return s.rt.AI.GetAudit(id)
}

// UndoAudit reverses an applied audited action.
func (s *AIService) UndoAudit(id int64) error {
	return s.rt.AI.UndoAudit(id)
}
