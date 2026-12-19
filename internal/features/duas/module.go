package duas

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

// Module is the kernel module adapter for the duas feature.
type Module struct {
	svc *Service
	st  *store.Store
	bus *events.Bus
}

// NewModule creates the duas module.
func NewModule(st *store.Store, bus *events.Bus) *Module {
	return &Module{svc: NewService(st, bus), st: st, bus: bus}
}

// Service returns the feature service.
func (m *Module) Service() *Service { return m.svc }

// Name implements module.Module.
func (m *Module) Name() string { return "duas" }

// Migrations implements module.Module.
func (m *Module) Migrations() []store.Migration {
	return store.MigrationsFromFS("duas", migrationFS, "migrations")
}

// RegisterTools implements module.Module.
func (m *Module) RegisterTools(r *tools.Registry) { registerTools(r, m.svc) }

// Start prepares the FTS index over duas.
func (m *Module) Start(ctx context.Context) error {
	if err := m.st.EnsureFTSExternal("fts_duas", "duas", "rowid", "title_bn, meaning_bn, transliteration_bn"); err != nil {
		return fmt.Errorf("duas: %w", err)
	}
	if err := m.st.SyncFTS("fts_duas", "duas"); err != nil {
		return fmt.Errorf("duas: %w", err)
	}
	return nil
}

// Stop implements module.Module.
func (m *Module) Stop(ctx context.Context) error { return nil }
