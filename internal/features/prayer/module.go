package prayer

import (
	"context"
	"embed"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/scheduler"
	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/tools"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// Module is the kernel module adapter for the prayer feature.
type Module struct {
	svc *Service
	bus *events.Bus
	sch *scheduler.Scheduler
}

// NewModule creates the prayer module.
func NewModule(st *store.Store, bus *events.Bus) *Module {
	return &Module{svc: NewService(st, bus), bus: bus}
}

// Service returns the feature service.
func (m *Module) Service() *Service { return m.svc }

// SetScheduler attaches the runtime scheduler so reminders can be polled.
func (m *Module) SetScheduler(s *scheduler.Scheduler) { m.sch = s }

// Name implements module.Module.
func (m *Module) Name() string { return "prayer" }

// Migrations implements module.Module.
func (m *Module) Migrations() []store.Migration {
	return store.MigrationsFromFS("prayer", migrationFS, "migrations")
}

// RegisterTools implements module.Module.
func (m *Module) RegisterTools(r *tools.Registry) { registerTools(r, m.svc) }

// Start registers the per-minute reminder scan job.
func (m *Module) Start(ctx context.Context) error {
	if m.sch != nil {
		m.sch.Add(scheduler.Job{
			Name:     "prayer_reminders",
			Interval: 30 * time.Second,
			Run: func(ctx context.Context) error {
				m.svc.EmitDue(time.Now())
				return nil
			},
		})
	}
	return nil
}

// Stop implements module.Module.
func (m *Module) Stop(ctx context.Context) error { return nil }
