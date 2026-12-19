package app

import (
	"context"

	"islamic-guide/internal/features/duas"
	"islamic-guide/internal/features/hadith"
	"islamic-guide/internal/features/prayer"
	"islamic-guide/internal/features/quran"
)

// wire registers every feature module. Feature wiring is added milestone by
// milestone in wire_features.go; core engines (AI, MCP, backup) are wired in
// their own files.
func (rt *Runtime) wire(ctx context.Context) error {
	if err := rt.wireFeatures(ctx); err != nil {
		return err
	}
	return nil
}

// wireFeatures is extended as feature packages are implemented.
func (rt *Runtime) wireFeatures(ctx context.Context) error {
	_ = ctx
	qm := quran.NewModule(rt.Store, rt.Bus)
	rt.Quran = qm.Service()
	if err := rt.Modules.Register(qm); err != nil {
		return err
	}
	hm := hadith.NewModule(rt.Store, rt.Bus)
	rt.Hadith = hm.Service()
	if err := rt.Modules.Register(hm); err != nil {
		return err
	}
	dm := duas.NewModule(rt.Store, rt.Bus)
	rt.Duas = dm.Service()
	if err := rt.Modules.Register(dm); err != nil {
		return err
	}
	pm := prayer.NewModule(rt.Store, rt.Bus)
	pm.SetScheduler(rt.Scheduler)
	rt.Prayer = pm.Service()
	if err := rt.Modules.Register(pm); err != nil {
		return err
	}
	return nil
}
