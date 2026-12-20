package backup

import (
	"context"
	"time"

	"islamic-guide/internal/kernel/scheduler"
	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/tools"
)

// Module is the kernel module adapter for the backup feature.
type Module struct {
	svc *Service
	sch *scheduler.Scheduler
}

// NewModule creates the backup module for the given service.
func NewModule(svc *Service) *Module { return &Module{svc: svc} }

// Service returns the backup service.
func (m *Module) Service() *Service { return m.svc }

// SetScheduler attaches the runtime scheduler for the daily backup job.
func (m *Module) SetScheduler(s *scheduler.Scheduler) { m.sch = s }

// Name implements module.Module.
func (m *Module) Name() string { return "backup" }

// Migrations implements module.Module (backup_runs lives in the core schema).
func (m *Module) Migrations() []store.Migration { return nil }

// RegisterTools implements module.Module.
func (m *Module) RegisterTools(r *tools.Registry) { registerTools(r, m.svc) }

// Start registers the automatic backup poll job. The scheduler's first tick
// right after start acts as the startup stale check.
func (m *Module) Start(ctx context.Context) error {
	if m.sch != nil {
		m.sch.Add(scheduler.Job{
			Name:     "backup_auto",
			Interval: time.Minute,
			Run: func(ctx context.Context) error {
				_, err := m.svc.CheckAutoBackup(ctx)
				return err
			},
		})
	}
	return nil
}

// Stop implements module.Module.
func (m *Module) Stop(ctx context.Context) error { return nil }
