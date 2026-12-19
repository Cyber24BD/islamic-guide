//go:build !android

package platform

import "github.com/zalando/go-keyring"

// keyringStore uses the OS credential store (Windows Credential Manager, macOS
// Keychain, Secret Service on Linux).
type keyringStore struct{}

// NewSecureStore returns the desktop OS-backed secure store.
func NewSecureStore() SecureStore { return keyringStore{} }

func (keyringStore) Set(service, key, value string) error {
	if err := keyring.Set(service, key, value); err != nil {
		return ErrUnavailable{Reason: err.Error()}
	}
	return nil
}

func (keyringStore) Get(service, key string) (string, error) {
	v, err := keyring.Get(service, key)
	if err != nil {
		if err == keyring.ErrNotFound {
			return "", nil
		}
		return "", ErrUnavailable{Reason: err.Error()}
	}
	return v, nil
}

func (keyringStore) Delete(service, key string) error {
	if err := keyring.Delete(service, key); err != nil && err != keyring.ErrNotFound {
		return ErrUnavailable{Reason: err.Error()}
	}
	return nil
}
