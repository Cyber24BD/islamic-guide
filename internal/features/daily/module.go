package daily

import (
	"context"
	"embed"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/ports"
	"islamic-guide/internal/kernel/scheduler"
	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/tools"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// Module is the kernel module adapter for the daily feature.
type Module struct {
	svc *Service
	sch *scheduler.Scheduler
}

// NewModule creates the daily module.
func NewModule(st *store.Store, bus *events.Bus, quran ports.Quran, hadith ports.HadithReader) *Module {
	return &Module{svc: NewService(st, bus, quran, hadith)}
}

// Service returns the feature service.
func (m *Module) Service() *Service { return m.svc }

// SetScheduler attaches the runtime scheduler for the daily reminder job.
func (m *Module) SetScheduler(s *scheduler.Scheduler) { m.sch = s }

// Name implements module.Module.
func (m *Module) Name() string { return "daily" }

// Migrations implements module.Module.
func (m *Module) Migrations() []store.Migration {
	return store.MigrationsFromFS("daily", migrationFS, "migrations")
}

// RegisterTools implements module.Module.
func (m *Module) RegisterTools(r *tools.Registry) { registerTools(r, m.svc) }

// Start registers the daily reminder poll job.
func (m *Module) Start(ctx context.Context) error {
	if m.sch != nil {
		m.sch.Add(scheduler.Job{
			Name:     "daily_reminder",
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
