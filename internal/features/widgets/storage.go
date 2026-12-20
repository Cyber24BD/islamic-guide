package widgets

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// SnapshotStore reads and atomically writes snapshot JSON files.
type SnapshotStore struct {
	dir string
}

// NewSnapshotStore creates a snapshot store rooted at dir.
func NewSnapshotStore(dir string) *SnapshotStore {
	return &SnapshotStore{dir: strings.TrimSpace(dir)}
}

// Dir returns the snapshot directory.
func (s *SnapshotStore) Dir() string { return s.dir }

func safeID(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}
	for _, r := range id {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			continue
		}
		return false
	}
	return true
}

// Path returns the snapshot file path for an instance id.
func (s *SnapshotStore) Path(id string) string {
	return filepath.Join(s.dir, id+".json")
}

// Write atomically replaces the snapshot file for snap.InstanceID. The JSON is
// written to a temp file in the same directory, synced, then renamed over the
// target so a crash never leaves a half-written snapshot.
func (s *SnapshotStore) Write(snap Snapshot) error {
	if s.dir == "" {
		return errors.New("widgets: snapshot directory is not configured")
	}
	if !safeID(snap.InstanceID) {
		return fmt.Errorf("%w: invalid instance id %q", ErrValidation, snap.InstanceID)
	}
	raw, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return fmt.Errorf("widgets: encode snapshot: %w", err)
	}
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return fmt.Errorf("widgets: create snapshot dir: %w", err)
	}
	tmp, err := os.CreateTemp(s.dir, snap.InstanceID+".*.tmp")
	if err != nil {
		return fmt.Errorf("widgets: create snapshot temp: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		cleanup()
		return fmt.Errorf("widgets: chmod snapshot temp: %w", err)
	}
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		cleanup()
		return fmt.Errorf("widgets: write snapshot: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		cleanup()
		return fmt.Errorf("widgets: sync snapshot: %w", err)
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return fmt.Errorf("widgets: close snapshot: %w", err)
	}
	target := s.Path(snap.InstanceID)
	if err := os.Rename(tmpName, target); err != nil {
		cleanup()
		return fmt.Errorf("widgets: replace snapshot: %w", err)
	}
	return nil
}

// Read loads the snapshot file for an instance id.
func (s *SnapshotStore) Read(id string) (Snapshot, error) {
	if !safeID(id) {
		return Snapshot{}, fmt.Errorf("%w: invalid instance id %q", ErrValidation, id)
	}
	raw, err := os.ReadFile(s.Path(id))
	if err != nil {
		return Snapshot{}, err
	}
	var snap Snapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return Snapshot{}, fmt.Errorf("widgets: decode snapshot: %w", err)
	}
	return snap, nil
}

// Remove deletes the snapshot file for an instance id. Missing files are ignored.
func (s *SnapshotStore) Remove(id string) error {
	if !safeID(id) {
		return fmt.Errorf("%w: invalid instance id %q", ErrValidation, id)
	}
	err := os.Remove(s.Path(id))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
