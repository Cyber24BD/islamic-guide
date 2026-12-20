//go:build !android

package shell

import (
	"embed"
	"errors"
)

func runAndroidHost(_ embed.FS) error {
	return errors.New("android host is only available in android builds")
}
