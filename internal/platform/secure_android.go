//go:build android

package platform

// androidSecureStore delegates to the Android Keystore bridge exposed by the Wails
// mobile host. The host bridge installs the callbacks at startup; when absent, the
// implementation reports unavailable so kernel/secrets uses its 0600 fallback file.
type androidSecureStore struct{}

// Android Keystore callbacks installed by the host bridge.
var (
	AndroidSecureSet    func(service, key, value string) error
	AndroidSecureGet    func(service, key string) (string, error)
	AndroidSecureDelete func(service, key string) error
)

// NewSecureStore returns the Android Keystore-backed secure store.
func NewSecureStore() SecureStore { return androidSecureStore{} }

func (androidSecureStore) Set(service, key, value string) error {
	if AndroidSecureSet == nil {
		return ErrUnavailable{Reason: "keystore bridge not installed"}
	}
	return AndroidSecureSet(service, key, value)
}

func (androidSecureStore) Get(service, key string) (string, error) {
	if AndroidSecureGet == nil {
		return "", ErrUnavailable{Reason: "keystore bridge not installed"}
	}
	return AndroidSecureGet(service, key)
}

func (androidSecureStore) Delete(service, key string) error {
	if AndroidSecureDelete == nil {
		return ErrUnavailable{Reason: "keystore bridge not installed"}
	}
	return AndroidSecureDelete(service, key)
}
