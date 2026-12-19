package journal

import (
	"context"
	"embed"
	"fmt"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/tools"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// Module is the kernel module adapter for the journal feature.
type Module struct {
	svc *Service
	st  *store.Store
}

// NewModule creates the journal module.
func NewModule(st *store.Store, bus *events.Bus) *Module {
	return &Module{svc: NewService(st, bus), st: st}
}

// Service returns the feature service.
func (m *Module) Service() *Service { return m.svc }

// Name implements module.Module.
func (m *Module) Name() string { return "journal" }

// Migrations implements module.Module.
func (m *Module) Migrations() []store.Migration {
	return store.MigrationsFromFS("journal", migrationFS, "migrations")
}

// RegisterTools implements module.Module.
func (m *Module) RegisterTools(r *tools.Registry) { registerTools(r, m.svc) }

// Start prepares the journal FTS index.
func (m *Module) Start(ctx context.Context) error {
	if err := m.st.EnsureFTSExternal("fts_journal", "journal_entries", "id", "title, body"); err != nil {
		return fmt.Errorf("journal: %w", err)
	}
	if err := m.st.SyncFTS("fts_journal", "journal_entries"); err != nil {
		return fmt.Errorf("journal: %w", err)
	}
	return nil
}

// Stop implements module.Module.
func (m *Module) Stop(ctx context.Context) error { return nil }
