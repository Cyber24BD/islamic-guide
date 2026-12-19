package quran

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

// Module is the kernel module adapter for the Quran feature.
type Module struct {
	svc *Service
	st  *store.Store
	bus *events.Bus
}

// NewModule creates the Quran module.
func NewModule(st *store.Store, bus *events.Bus) *Module {
	return &Module{svc: NewService(st, bus), st: st, bus: bus}
}

// Service returns the feature service.
func (m *Module) Service() *Service { return m.svc }

// Name implements module.Module.
func (m *Module) Name() string { return "quran" }

// Migrations implements module.Module.
func (m *Module) Migrations() []store.Migration {
	return store.MigrationsFromFS("quran", migrationFS, "migrations")
}

// RegisterTools implements module.Module.
func (m *Module) RegisterTools(r *tools.Registry) { registerTools(r, m.svc) }

// Start creates the FTS indexes (when compiled in) and keeps them in sync.
func (m *Module) Start(ctx context.Context) error {
	if err := m.st.EnsureFTSExternal("fts_ayahs", "ayahs", "rowid", "text_ar_norm"); err != nil {
		return fmt.Errorf("quran: %w", err)
	}
	if err := m.st.EnsureFTSExternal("fts_quran_translations", "quran_translations", "rowid", "text_norm"); err != nil {
		return fmt.Errorf("quran: %w", err)
	}
	if err := m.st.SyncFTS("fts_ayahs", "ayahs"); err != nil {
		return fmt.Errorf("quran: %w", err)
	}
	if err := m.st.SyncFTS("fts_quran_translations", "quran_translations"); err != nil {
		return fmt.Errorf("quran: %w", err)
	}
	return nil
}

// Stop implements module.Module.
func (m *Module) Stop(ctx context.Context) error { return nil }
