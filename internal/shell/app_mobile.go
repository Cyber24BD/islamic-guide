package shell

import "embed"

// runMobile is the Android entrypoint placeholder. The full Android host wiring
// (MainActivity + c-shared library) lives in build/android and is completed in M22.
func runMobile(_ embed.FS) error {
	return runAndroidHost()
}
