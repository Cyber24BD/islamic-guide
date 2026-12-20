package widgets

import (
	"context"
	"embed"
	"log"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/scheduler"
	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/tools"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// Module is the kernel module adapter for the widgets feature.
type Module struct {
	svc *Service
	sch *scheduler.Scheduler
}

// NewModule creates the widgets module.
func NewModule(st *store.Store, bus *events.Bus, deps Deps) *Module {
	return &Module{svc: NewService(st, bus, deps)}
}

// Service returns the feature service.
func (m *Module) Service() *Service { return m.svc }

// SetScheduler attaches the runtime scheduler for the periodic refresh job.
func (m *Module) SetScheduler(s *scheduler.Scheduler) { m.sch = s }

// Name implements module.Module.
func (m *Module) Name() string { return "widgets" }

// Migrations implements module.Module.
func (m *Module) Migrations() []store.Migration {
	return store.MigrationsFromFS("widgets", migrationFS, "migrations")
}

// RegisterTools implements module.Module.
func (m *Module) RegisterTools(r *tools.Registry) {
	registerReadTools(r, m.svc)
	registerWriteTools(r, m.svc)
}

// Start subscribes to feature changes, rebuilds snapshots at app start and
// registers the refresh job that handles prayer-time and date rollovers.
func (m *Module) Start(ctx context.Context) error {
	_ = ctx
	m.svc.Subscribe()
	if err := m.svc.RefreshAll(); err != nil {
		log.Printf("widgets: initial refresh: %v", err)
	}
	if m.sch != nil {
		m.sch.Add(scheduler.Job{Name: "widgets_refresh", Interval: 30 * time.Second, Run: m.svc.RefreshJob})
	}
	return nil
}

// Stop implements module.Module.
func (m *Module) Stop(ctx context.Context) error { return nil }
