//go:build !android

package shell

import "errors"

func runAndroidHost() error {
	return errors.New("android host is only available in android builds")
}
