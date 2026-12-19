//go:build android

package shell

import "errors"

// runAndroidHost is implemented by the Android host bridge in M22.
func runAndroidHost() error {
	return errors.New("android host bridge not built")
}
