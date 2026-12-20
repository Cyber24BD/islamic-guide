package shell

import "embed"

// runMobile hands the embedded frontend to the Android host. On Android the
// MainActivity in build/android starts the c-shared library and Wails'
// JNI entry point runs main, so the shared runtime disables the loopback
// server (LocalServerSupported is false there).
func runMobile(assets embed.FS) error {
	return runAndroidHost(assets)
}
