// Package app is the composition root. It wires the store, kernel services,
// feature modules, AI engine, MCP and the local server into one Runtime.
package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"islamic-guide/internal/ai"
	"islamic-guide/internal/content"
	"islamic-guide/internal/features/backup"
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
	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/module"
	"islamic-guide/internal/kernel/scheduler"
	"islamic-guide/internal/kernel/secrets"
	"islamic-guide/internal/kernel/store"
	"islamic-guide/internal/kernel/tools"
	"islamic-guide/internal/mcp"
	"islamic-guide/internal/platform"
	"islamic-guide/internal/server"
)

// Config controls runtime startup. Zero values pick safe defaults.
type Config struct {
	DataDir       string
	Port          int
	DisableServer bool
}

// Runtime holds every long-lived engine. Access is safe after Start returns.
type Runtime struct {
	Paths     platform.Paths
	Store     *store.Store
	Secrets   *secrets.Manager
	Bus       *events.Bus
	Content   *content.Registry
	Tools     *tools.Registry
	Modules   *module.Registry
	Scheduler *scheduler.Scheduler
	Server    *server.Server
	Platform  Platform

	// Feature services (set during wireFeatures).
	Quran    *quran.Service
	Hadith   *hadith.Service
	Duas     *duas.Service
	Prayer   *prayer.Service
	Tasbih   *tasbih.Service
	Worship  *worship.Service
	Daily    *daily.Service
	Journal  *journal.Service
	Calendar *calendar.Service
	Home     *home.Service
	Search   *search.Service
	Widgets  *widgets.Service
	AI       *ai.Service
	MCP      *mcp.Service
	Backup   *backup.Service

	closeOnce sync.Once
	closeErr  error
	closed    bool
	mu        sync.RWMutex
	stopHooks []func(ctx context.Context) error
	startedAt time.Time
	nowFn     func() time.Time
}

// Platform bundles the OS capability implementations.
type Platform struct {
	Notifier  platform.Notifier
	Lifecycle platform.Lifecycle
	Compass   platform.Compass
	Haptics   platform.Haptics
	Widgets   platform.Widgets
}

// Start opens the data directory and database, applies migrations and boots the runtime.
func Start(cfg Config) (*Runtime, error) {
	dir := cfg.DataDir
	if strings.TrimSpace(dir) == "" {
		dir = platform.DefaultDataDir()
	}
	paths := platform.ResolvePaths(dir)
	if err := platform.EnsureDirs(paths); err != nil {
		return nil, fmt.Errorf("prepare data dir: %w", err)
	}
	st, err := store.Open(paths.DBPath)
	if err != nil {
		return nil, err
	}
	rt := &Runtime{
		Paths:     paths,
		Store:     st,
		Secrets:   secrets.New(platform.NewSecureStore(), paths.Fallback),
		Bus:       events.NewBus(),
		Tools:     tools.NewRegistry(),
		Modules:   module.NewRegistry(),
		Scheduler: scheduler.New(),
		Platform: Platform{
			Notifier:  platform.NewNotifier(),
			Lifecycle: platform.NewLifecycle(),
			Compass:   platform.NewCompass(),
			Haptics:   platform.NewHaptics(),
			Widgets:   platform.NewWidgets(),
		},
		startedAt: time.Now(),
	}
	rt.Content = content.NewRegistry(st, Version, rt.Bus)
	rt.Server = server.New(server.Options{Port: cfg.Port, Disabled: cfg.DisableServer || !platform.LocalServerSupported(), Version: Version, Name: AppName})
	if cfg.Port == 0 {
		if p, ok, err := st.GetSetting("mcp_port"); err == nil && ok {
			var saved int
			if _, scanErr := fmt.Sscanf(p, "%d", &saved); scanErr == nil && saved >= 1024 && saved <= 65535 {
				rt.Server.SetPort(saved)
			}
		}
	}

	if err := rt.wire(context.Background()); err != nil {
		_ = st.Close()
		return nil, err
	}
	if _, err := rt.Store.Migrate(rt.Modules.Migrations()); err != nil {
		_ = st.Close()
		return nil, fmt.Errorf("apply migrations: %w", err)
	}
	if err := rt.Modules.RegisterTools(rt.Tools); err != nil {
		_ = st.Close()
		return nil, err
	}
	if err := rt.Content.InstallBundled(context.Background()); err != nil {
		_ = st.Close()
		return nil, fmt.Errorf("install bundled content: %w", err)
	}
	if err := rt.Modules.Start(context.Background()); err != nil {
		_ = rt.Close()
		return nil, err
	}
	rt.Scheduler.Start(context.Background())
	return rt, nil
}

// AddStopHook registers a function that runs during Close before the database closes.
func (rt *Runtime) AddStopHook(fn func(ctx context.Context) error) {
	rt.mu.Lock()
	rt.stopHooks = append(rt.stopHooks, fn)
	rt.mu.Unlock()
}

// Close stops engines and closes the store. It is safe to call multiple times.
func (rt *Runtime) Close() error {
	rt.closeOnce.Do(func() {
		rt.mu.Lock()
		rt.closed = true
		hooks := append([]func(context.Context) error(nil), rt.stopHooks...)
		rt.mu.Unlock()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		var errs []error
		for i := len(hooks) - 1; i >= 0; i-- {
			if err := hooks[i](ctx); err != nil {
				errs = append(errs, err)
			}
		}
		rt.Scheduler.Stop()
		if err := rt.Server.Stop(ctx); err != nil && !errors.Is(err, server.ErrDisabled) {
			errs = append(errs, err)
		}
		if err := rt.Modules.Stop(ctx); err != nil {
			errs = append(errs, err)
		}
		if rt.Store != nil {
			if err := rt.Store.Close(); err != nil {
				errs = append(errs, err)
			}
		}
		rt.closeErr = errors.Join(errs...)
	})
	return rt.closeErr
}

// Closed reports whether Close has been called.
func (rt *Runtime) Closed() bool {
	rt.mu.RLock()
	defer rt.mu.RUnlock()
	return rt.closed
}

// DataDir returns the data directory in use.
func (rt *Runtime) DataDir() string { return rt.Paths.DataDir }

// Now returns the current local time (overridable in tests through nowFn).
func (rt *Runtime) Now() time.Time {
	rt.mu.RLock()
	fn := rt.nowFn
	rt.mu.RUnlock()
	if fn != nil {
		return fn()
	}
	return time.Now()
}

// SetNow overrides the runtime clock for tests.
func (rt *Runtime) SetNow(fn func() time.Time) {
	rt.mu.Lock()
	rt.nowFn = fn
	rt.mu.Unlock()
}

// ensureDataDirExists is used by tests and smoke runs.
func (rt *Runtime) ensureDataDirExists() error {
	_, err := os.Stat(rt.Paths.DataDir)
	return err
}
