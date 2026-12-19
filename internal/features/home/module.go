package home

import (
	"context"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/scheduler"
	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/tools"
)

// Module is the kernel module adapter for the Home aggregate feature.
type Module struct {
	svc *Service
	sch *scheduler.Scheduler
}

// NewModule creates the Home module.
func NewModule(st *store.Store, bus *events.Bus, deps Deps) *Module {
	return &Module{svc: NewService(st, bus, deps)}
}

// Service returns the feature service.
func (m *Module) Service() *Service { return m.svc }

// SetScheduler attaches the scheduler (reserved for widget/rollover hooks).
func (m *Module) SetScheduler(s *scheduler.Scheduler) { m.sch = s }

// Name implements module.Module.
func (m *Module) Name() string { return "home" }

// Migrations implements module.Module (Home owns no tables).
func (m *Module) Migrations() []store.Migration { return nil }

// RegisterTools implements module.Module.
func (m *Module) RegisterTools(r *tools.Registry) {
	r.MustRegister(tools.Tool{
		Name: "home_dashboard", Module: "home", Kind: tools.KindRead,
		Description: "Get the Home dashboard snapshot: greeting, Hijri and Bangla date, prayer times and next prayer, daily ayah and hadith, last Quran read and worship summary.",
		Schema:      tools.Obj(map[string]any{}),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return m.svc.Dashboard()
		},
	})
}

// Start implements module.Module.
func (m *Module) Start(ctx context.Context) error { return nil }

// Stop implements module.Module.
func (m *Module) Stop(ctx context.Context) error { return nil }
