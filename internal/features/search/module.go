package search

import (
	"context"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/ports"
	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/tools"
)

// Module is the kernel module adapter for global search.
type Module struct {
	svc *Service
}

// NewModule creates the search module.
func NewModule(bus *events.Bus, searchers ...ports.Searcher) *Module {
	return &Module{svc: NewService(bus, searchers...)}
}

// Service returns the feature service.
func (m *Module) Service() *Service { return m.svc }

// Name implements module.Module.
func (m *Module) Name() string { return "search" }

// Migrations implements module.Module (search owns no tables).
func (m *Module) Migrations() []store.Migration { return nil }

// RegisterTools implements module.Module.
func (m *Module) RegisterTools(r *tools.Registry) {
	r.MustRegister(tools.Tool{
		Name: "search_global", Module: "search", Kind: tools.KindRead,
		Description: "Search across Quran, hadith, duas and journal entries at once, returning grouped results with references.",
		Schema: tools.Obj(map[string]any{
			"query": tools.PStrRange("Search text (Bangla or Arabic)", 1, 200),
			"limit": tools.PInt("Maximum hits per group (default 5, max 20)", tools.Num(1), tools.Num(20)),
		}, "query"),
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			return m.svc.Global(tools.StringArg(args, "query"), int(tools.IntArg(args, "limit", 5)))
		},
	})
}

// Start implements module.Module.
func (m *Module) Start(ctx context.Context) error { return nil }

// Stop implements module.Module.
func (m *Module) Stop(ctx context.Context) error { return nil }
