package widgets

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"

	"islamic-guide/internal/kernel/events"
	"islamic-guide/internal/kernel/store"
)

// Service implements widget instance management and snapshot rebuilding.
type Service struct {
	st    *store.Store
	bus   *events.Bus
	deps  Deps
	files *SnapshotStore
	now   func() time.Time
	mu    sync.Mutex
}

// NewService creates the widgets service.
func NewService(st *store.Store, bus *events.Bus, deps Deps) *Service {
	return &Service{st: st, bus: bus, deps: deps, files: NewSnapshotStore(deps.Dir), now: time.Now}
}

// SetClock overrides the clock for tests.
func (s *Service) SetClock(fn func() time.Time) {
	if fn != nil {
		s.now = fn
	}
}

func (s *Service) stamp() string { return s.now().UTC().Format(time.RFC3339) }

// SnapshotDir returns the directory where snapshot files are written.
func (s *Service) SnapshotDir() string { return s.files.Dir() }

func (s *Service) location() *time.Location {
	tz := "Asia/Dhaka"
	if s.st != nil {
		tz = s.st.GetSettingDefault("timezone", tz)
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return time.UTC
	}
	return loc
}

func contains(list []string, v string) bool {
	for _, item := range list {
		if item == v {
			return true
		}
	}
	return false
}

// ListKinds returns every widget kind that can be added, in stable order.
func (s *Service) ListKinds() []KindInfo { return listKinds() }

// ListInstances returns every configured widget instance.
func (s *Service) ListInstances() ([]Instance, error) { return s.listRows() }

// GetInstance returns one widget instance by id.
func (s *Service) GetInstance(id string) (Instance, error) {
	return s.getInstance(strings.TrimSpace(id))
}

func (s *Service) newID() (string, error) {
	for i := 0; i < 5; i++ {
		var buf [4]byte
		if _, err := rand.Read(buf[:]); err != nil {
			return "", fmt.Errorf("widgets: generate id: %w", err)
		}
		id := "w_" + hex.EncodeToString(buf[:])
		if _, err := s.getInstance(id); err == ErrNotFound {
			return id, nil
		}
	}
	return "", fmt.Errorf("widgets: could not allocate a unique instance id")
}

// Add creates a widget instance and writes its first snapshot.
func (s *Service) Add(in AddInput) (Instance, error) {
	spec, ok := kindByID(strings.TrimSpace(in.Kind))
	if !ok {
		return Instance{}, fmt.Errorf("%w: unknown kind %q", ErrValidation, in.Kind)
	}
	size := strings.TrimSpace(in.Size)
	if size == "" {
		size = spec.info.DefaultSize
	}
	if !contains(Sizes, size) {
		return Instance{}, fmt.Errorf("%w: size must be S, M or L", ErrValidation)
	}
	theme := strings.TrimSpace(in.Theme)
	if theme == "" {
		theme = "system"
	}
	if !contains(Themes, theme) {
		return Instance{}, fmt.Errorf("%w: theme must be system, light or dark", ErrValidation)
	}
	opts, err := normalizeOptions(spec.info, in.Options)
	if err != nil {
		return Instance{}, err
	}
	id, err := s.newID()
	if err != nil {
		return Instance{}, err
	}
	stamp := s.stamp()
	inst := Instance{
		ID: id, Kind: spec.info.ID, Options: opts, Size: size, Theme: theme,
		Position: in.Position, Enabled: true, CreatedAt: stamp, UpdatedAt: stamp,
	}
	if err := s.insertRow(inst); err != nil {
		return Instance{}, err
	}
	s.notifyChanged("added")
	if _, err := s.Rebuild(id); err != nil {
		return inst, err
	}
	return s.getInstance(id)
}

// Configure patches a widget instance and rebuilds its snapshot.
func (s *Service) Configure(id string, in ConfigureInput) (Instance, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	inst, err := s.getInstance(strings.TrimSpace(id))
	if err != nil {
		return Instance{}, err
	}
	spec, ok := kindByID(inst.Kind)
	if !ok {
		return Instance{}, fmt.Errorf("%w: unknown kind %q", ErrValidation, inst.Kind)
	}
	if sz := strings.TrimSpace(in.Size); sz != "" {
		if !contains(Sizes, sz) {
			return Instance{}, fmt.Errorf("%w: size must be S, M or L", ErrValidation)
		}
		inst.Size = sz
	}
	if th := strings.TrimSpace(in.Theme); th != "" {
		if !contains(Themes, th) {
			return Instance{}, fmt.Errorf("%w: theme must be system, light or dark", ErrValidation)
		}
		inst.Theme = th
	}
	if in.Options != nil {
		merged := make(map[string]any, len(inst.Options)+len(in.Options))
		for k, v := range inst.Options {
			merged[k] = v
		}
		for k, v := range in.Options {
			merged[k] = v
		}
		opts, err := normalizeOptions(spec.info, merged)
		if err != nil {
			return Instance{}, err
		}
		inst.Options = opts
	}
	if in.Position != nil {
		inst.Position = in.Position
	}
	if in.Enabled != nil {
		inst.Enabled = *in.Enabled
	}
	inst.UpdatedAt = s.stamp()
	if err := s.updateRow(inst); err != nil {
		return Instance{}, err
	}
	s.notifyChanged("updated")
	if inst.Enabled {
		if _, err := s.rebuildLocked(inst.ID); err != nil {
			return inst, err
		}
	} else {
		_ = s.files.Remove(inst.ID)
	}
	return s.getInstance(inst.ID)
}

// Remove deletes a widget instance and its snapshot file.
func (s *Service) Remove(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	inst, err := s.getInstance(strings.TrimSpace(id))
	if err != nil {
		return err
	}
	if err := s.deleteRow(inst.ID); err != nil {
		return err
	}
	if err := s.files.Remove(inst.ID); err != nil {
		return err
	}
	s.notifyChanged("removed")
	if s.bus != nil {
		s.bus.Emit(events.WidgetsUpdated, events.WidgetsUpdatedPayload{InstanceID: inst.ID, Kind: inst.Kind, Removed: true})
	}
	return nil
}

func (s *Service) notifyChanged(action string) {
	if s.bus != nil {
		s.bus.Emit(events.Changed, events.ChangedPayload{Module: "widgets", Action: action})
	}
}
