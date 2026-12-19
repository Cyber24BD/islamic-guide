package app

import (
	"context"

	"islamic-guide/internal/ai"
	"islamic-guide/internal/ai/guard"
)

// wireAI creates the audit executor and the AI service over the wired tool
// registry. Guard specs and undo handlers live in wire_ai_specs.go.
func (rt *Runtime) wireAI() error {
	grd := guard.New(rt.Store, rt.Tools, rt.Bus)
	grd.SetClock(rt.Now)
	rt.AI = ai.NewService(ai.Deps{
		Store:    rt.Store,
		Secrets:  rt.Secrets,
		Bus:      rt.Bus,
		Tools:    rt.Tools,
		Guard:    grd,
		Calendar: calendarPort{svc: rt.Calendar},
		Now:      rt.Now,
	})
	rt.registerAIGuardSpecs(grd)
	rt.AddStopHook(func(ctx context.Context) error {
		rt.AI.CancelAll()
		return nil
	})
	return nil
}
