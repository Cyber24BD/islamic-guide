//go:build !android

package platform

import (
	"errors"
	"os/exec"
	"runtime"
)

// OpenFolderSupported reports whether the OS has a file manager the app can open.
func OpenFolderSupported() bool { return true }

// OpenFolder opens a directory in the OS file manager.
func OpenFolder(path string) error {
	if path == "" {
		return errors.New("folder path is empty")
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", path)
	case "darwin":
		cmd = exec.Command("open", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
