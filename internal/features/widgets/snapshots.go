package widgets

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"islamic-guide/internal/kernel/events"
)

// changedKinds maps a feature change module to the widget kinds that must be
// rebuilt. "*" rebuilds every enabled instance.
var changedKinds = map[string][]string{
	"prayer":   {"prayer_times"},
	"daily":    {"daily_card"},
	"quran":    {"continue_reading"},
	"tasbih":   {"tasbih_quick"},
	"worship":  {"worship_summary"},
	"calendar": {"hijri_date", "prayer_times"},
	"settings": {"*"},
	"content":  {"*"},
}

// Rebuild regenerates and atomically writes the snapshot for one instance.
func (s *Service) Rebuild(id string) (Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rebuildLocked(strings.TrimSpace(id))
}

func (s *Service) rebuildLocked(id string) (Snapshot, error) {
	inst, err := s.getInstance(id)
	if err != nil {
		return Snapshot{}, err
	}
	if !inst.Enabled {
		return Snapshot{}, fmt.Errorf("%w: widget instance is disabled", ErrValidation)
	}
	snap, err := s.buildSnapshot(inst, s.now())
	if err != nil {
		return Snapshot{}, fmt.Errorf("widgets: rebuild %s: %w", inst.ID, err)
	}
	if err := s.files.Write(snap); err != nil {
		return Snapshot{}, err
	}
	if err := s.touchRefreshed(inst.ID, s.stamp()); err != nil {
		return Snapshot{}, err
	}
	s.emitSnapshot(inst, snap)
	return snap, nil
}

func (s *Service) emitSnapshot(inst Instance, snap Snapshot) {
	if s.bus != nil {
		s.bus.Emit(events.WidgetsUpdated, events.WidgetsUpdatedPayload{InstanceID: inst.ID, Kind: inst.Kind})
		s.bus.Emit(events.WidgetsSnapshot, events.WidgetsSnapshotPayload{InstanceID: inst.ID, Snapshot: snap})
	}
	if s.deps.Refresh != nil {
		s.deps.Refresh(inst.Kind)
	}
}

func freshFor(snap Snapshot, inst Instance) bool {
	return snap.InstanceID == inst.ID && snap.Kind == inst.Kind && snap.Version == SnapshotVersion
}

// GetSnapshot returns the stored snapshot, rebuilding it when the file is
// missing, unreadable or from an incompatible version. Stale snapshots are
// returned as-is so hosts can show last-known values with a refresh hint; use
// Refresh to rebuild eagerly.
func (s *Service) GetSnapshot(id string) (Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	inst, err := s.getInstance(strings.TrimSpace(id))
	if err != nil {
		return Snapshot{}, err
	}
	if snap, err := s.files.Read(inst.ID); err == nil && freshFor(snap, inst) {
		return snap, nil
	}
	return s.rebuildLocked(inst.ID)
}

// Refresh rebuilds one instance immediately.
func (s *Service) Refresh(id string) (Snapshot, error) { return s.Rebuild(id) }

// RefreshAll rebuilds every enabled instance.
func (s *Service) RefreshAll() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	list, err := s.listRows()
	if err != nil {
		return err
	}
	var errs []error
	for _, inst := range list {
		if !inst.Enabled {
			continue
		}
		if _, err := s.rebuildLocked(inst.ID); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", inst.ID, err))
		}
	}
	return errors.Join(errs...)
}

// RefreshDue rebuilds only instances whose snapshot is missing or stale at now.
func (s *Service) RefreshDue() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	list, err := s.listRows()
	if err != nil {
		return err
	}
	now := s.now()
	var errs []error
	for _, inst := range list {
		if !inst.Enabled {
			continue
		}
		snap, rerr := s.files.Read(inst.ID)
		if rerr == nil && freshFor(snap, inst) && !snap.Stale(now) {
			continue
		}
		if _, err := s.rebuildLocked(inst.ID); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", inst.ID, err))
		}
	}
	return errors.Join(errs...)
}

func (s *Service) refreshKinds(kinds []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	list, err := s.listRows()
	if err != nil {
		return
	}
	all := contains(kinds, "*")
	for _, inst := range list {
		if !inst.Enabled || (!all && !contains(kinds, inst.Kind)) {
			continue
		}
		_, _ = s.rebuildLocked(inst.ID)
	}
}

func (s *Service) onChanged(name string, payload any) {
	cp, ok := payload.(events.ChangedPayload)
	if !ok || cp.Module == "widgets" {
		return
	}
	kinds, ok := changedKinds[cp.Module]
	if !ok {
		return
	}
	s.refreshKinds(kinds)
}

// Subscribe listens for feature change events and rebuilds affected snapshots.
func (s *Service) Subscribe() {
	if s.bus != nil {
		s.bus.Subscribe(events.Changed, s.onChanged)
	}
}

// RefreshJob is the scheduler job body kept for the module wiring and tests.
func (s *Service) RefreshJob(ctx context.Context) error { return s.RefreshDue() }
