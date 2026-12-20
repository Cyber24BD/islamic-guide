package app

import (
	"context"

	"islamic-guide/internal/features/calendar"
	"islamic-guide/internal/features/daily"
	"islamic-guide/internal/features/duas"
	"islamic-guide/internal/features/hadith"
	"islamic-guide/internal/features/home"
	"islamic-guide/internal/features/journal"
	"islamic-guide/internal/features/prayer"
	"islamic-guide/internal/features/quran"
	"islamic-guide/internal/features/search"
	"islamic-guide/internal/features/tasbih"
	"islamic-guide/internal/features/widgets"
	"islamic-guide/internal/features/worship"
)

// wire registers every feature module. Feature wiring is added milestone by
// milestone in wire_features.go; core engines (AI, MCP, backup) are wired in
// their own files.
func (rt *Runtime) wire(ctx context.Context) error {
	if err := rt.wireFeatures(ctx); err != nil {
		return err
	}
	if err := rt.wireAI(); err != nil {
		return err
	}
	if err := rt.wireMCP(); err != nil {
		return err
	}
	if err := rt.wireBackup(); err != nil {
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
	tm := tasbih.NewModule(rt.Store, rt.Bus)
	rt.Tasbih = tm.Service()
	if err := rt.Modules.Register(tm); err != nil {
		return err
	}
	wm := worship.NewModule(rt.Store, rt.Bus)
	rt.Worship = wm.Service()
	if err := rt.Modules.Register(wm); err != nil {
		return err
	}
	dm2 := daily.NewModule(rt.Store, rt.Bus, quranPort{svc: rt.Quran}, hadithPort{svc: rt.Hadith})
	dm2.SetScheduler(rt.Scheduler)
	rt.Daily = dm2.Service()
	if err := rt.Modules.Register(dm2); err != nil {
		return err
	}
	jm := journal.NewModule(rt.Store, rt.Bus)
	rt.Journal = jm.Service()
	if err := rt.Modules.Register(jm); err != nil {
		return err
	}
	cm := calendar.NewModule(rt.Store, rt.Bus)
	cm.SetScheduler(rt.Scheduler)
	rt.Calendar = cm.Service()
	if err := rt.Modules.Register(cm); err != nil {
		return err
	}
	hmm := home.NewModule(rt.Store, rt.Bus, home.Deps{
		Quran:    quranPort{svc: rt.Quran},
		Prayer:   prayerPort{svc: rt.Prayer, now: rt.Now},
		Worship:  worshipPort{svc: rt.Worship},
		Calendar: calendarPort{svc: rt.Calendar},
		Daily:    dailyPort{svc: rt.Daily},
	})
	rt.Home = hmm.Service()
	if err := rt.Modules.Register(hmm); err != nil {
		return err
	}
	sm := search.NewModule(rt.Bus,
		quranSearchPort{svc: rt.Quran},
		hadithSearchPort{svc: rt.Hadith},
		duasSearchPort{svc: rt.Duas},
		journalSearchPort{svc: rt.Journal},
	)
	rt.Search = sm.Service()
	if err := rt.Modules.Register(sm); err != nil {
		return err
	}
	wgm := widgets.NewModule(rt.Store, rt.Bus, widgets.Deps{
		Dir:      rt.Paths.Widgets,
		Refresh:  rt.Platform.Widgets.RequestRefresh,
		Quran:    quranPort{svc: rt.Quran},
		Prayer:   prayerPort{svc: rt.Prayer, now: rt.Now},
		Daily:    dailyPort{svc: rt.Daily},
		Calendar: calendarPort{svc: rt.Calendar},
		Worship:  worshipPort{svc: rt.Worship},
		Tasbih:   tasbihPort{svc: rt.Tasbih},
	})
	wgm.SetScheduler(rt.Scheduler)
	rt.Widgets = wgm.Service()
	if err := rt.Modules.Register(wgm); err != nil {
		return err
	}
	return nil
}
