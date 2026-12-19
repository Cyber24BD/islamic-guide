// Package secrets stores API keys and tokens. Values never touch the database:
// the DB stores only key references. The OS secure store is tried first, then a
// 0600 fallback file under the data dir.
package secrets

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"islamic-guide/internal/platform"
)

// ServiceName is the keyring service namespace for all app secrets.
const ServiceName = "islamic-guide"

var keyRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_.:/-]{0,80}$`)

// Keys builds the conventional key references used by the app.
func AIProviderKey(providerID int64) string {
	return "ai_provider_" + itoa(providerID)
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// Store is the secret store contract.
type Store interface {
	Set(key, value string) error
	Get(key string) (string, error)
	Delete(key string) error
	Has(key string) bool
}

// Manager implements Store over a platform.SecureStore with a fallback file.
type Manager struct {
	secure   platform.SecureStore
	path     string
	mu       sync.Mutex
	fallback map[string]string
	loaded   bool
}

// New creates a secret manager. path is the fallback file (0600) location.
func New(secure platform.SecureStore, path string) *Manager {
	return &Manager{secure: secure, path: path, fallback: map[string]string{}}
}

func (m *Manager) loadLocked() error {
	if m.loaded {
		return nil
	}
	m.loaded = true
	data, err := os.ReadFile(m.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	// Fallback file is a JSON map of key -> base64-free plain string with 0600 perms.
	if err := json.Unmarshal(data, &m.fallback); err != nil {
		return err
	}
	return nil
}

func (m *Manager) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(m.path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(m.fallback, "", "  ")
	if err != nil {
		return err
	}
	tmp := m.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	_ = os.Chmod(tmp, 0o600)
	return os.Rename(tmp, m.path)
}

func validKey(key string) (string, error) {
	key = strings.TrimSpace(key)
	if !keyRe.MatchString(key) {
		return "", errors.New("invalid secret key")
	}
	return key, nil
}

// Set stores a secret.
func (m *Manager) Set(key, value string) error {
	k, err := validKey(key)
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.secure != nil {
		if err := m.secure.Set(ServiceName, k, value); err == nil {
			// Remove any stale fallback copy so lookups stay consistent.
			if err := m.loadLocked(); err == nil {
				if _, ok := m.fallback[k]; ok {
					delete(m.fallback, k)
					_ = m.saveLocked()
				}
			}
			return nil
		}
	}
	if err := m.loadLocked(); err != nil {
		return err
	}
	m.fallback[k] = value
	return m.saveLocked()
}

// Get returns the secret or "" when absent.
func (m *Manager) Get(key string) (string, error) {
	k, err := validKey(key)
	if err != nil {
		return "", err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.secure != nil {
		if v, err := m.secure.Get(ServiceName, k); err == nil && v != "" {
			return v, nil
		}
	}
	if err := m.loadLocked(); err != nil {
		return "", err
	}
	return m.fallback[k], nil
}

// Delete removes a secret from both stores.
func (m *Manager) Delete(key string) error {
	k, err := validKey(key)
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.secure != nil {
		_ = m.secure.Delete(ServiceName, k)
	}
	if err := m.loadLocked(); err != nil {
		return err
	}
	if _, ok := m.fallback[k]; ok {
		delete(m.fallback, k)
		return m.saveLocked()
	}
	return nil
}

// Has reports whether a non-empty secret exists.
func (m *Manager) Has(key string) bool {
	v, err := m.Get(key)
	return err == nil && v != ""
}
