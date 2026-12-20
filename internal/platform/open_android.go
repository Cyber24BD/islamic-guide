//go:build android

package platform

// OpenFolderSupported is false on Android; the UI hides the open-folder action.
func OpenFolderSupported() bool { return false }

// OpenFolder is unavailable on Android; files live in the app sandbox.
func OpenFolder(path string) error {
	return ErrUnavailable{Reason: "opening folders is not supported on Android"}
}
