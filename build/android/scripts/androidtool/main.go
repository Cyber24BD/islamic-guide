// Command androidtool provides cross-platform Android build, packaging, and
// device helpers for Islamic Guide. The Android Taskfile delegates to this tool
// so the same commands work on Windows, Linux, and macOS without a Unix shell.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cmd := os.Args[1]
	args := os.Args[2:]
	var err error
	switch cmd {
	case "compile":
		err = cmdCompile(args)
	case "assemble":
		err = cmdAssemble(args)
	case "run-apk":
		err = cmdRunAPK(args)
	case "adb":
		err = cmdADB(args)
	case "ensure-emulator":
		err = cmdEnsureEmulator(args)
	case "logs":
		err = cmdLogs(args)
	case "studio":
		err = cmdStudio(args)
	case "check-deps":
		err = cmdCheckDeps()
	case "clean":
		err = cmdClean(args)
	case "-h", "--help", "help":
		usage()
		return
	default:
		err = fmt.Errorf("unknown command %q", cmd)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "androidtool:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `Usage: androidtool <command> [flags]

Commands:
  compile           Compile the Go shared library (libwails.so) with the NDK
  assemble          Run Gradle to build an APK or AAB and copy it to bin/
  ensure-emulator   Start an Android emulator, creating an AVD if needed
  run-apk           Install and launch an APK on an emulator or device
  adb               Run adb with the remaining arguments
  check-deps        Check that Go, JDK, Android SDK, NDK, adb and emulator are installed
  logs              Stream logcat filtered to Islamic Guide/Wails
  studio            Open build/android in Android Studio
  clean             Remove Android build outputs`)
}

func cmdStudio(args []string) error {
	adir, err := androidDir()
	if err != nil {
		return err
	}
	var candidates []string
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		local := os.Getenv("LOCALAPPDATA")
		candidates = []string{
			filepath.Join(local, "Programs", "Android Studio", "bin", "studio64.exe"),
			`C:\Program Files\Android\Android Studio\bin\studio64.exe`,
		}
	case "darwin":
		candidates = []string{"/Applications/Android Studio.app"}
	default:
		candidates = []string{"/usr/bin/android-studio", filepath.Join(home, "android-studio", "bin", "studio")}
	}
	if lp, err := exec.LookPath("studio"); err == nil {
		candidates = append([]string{lp}, candidates...)
	}
	if runtime.GOOS == "windows" {
		if lp, err := exec.LookPath("studio64.exe"); err == nil {
			candidates = append([]string{lp}, candidates...)
		}
	}
	for _, c := range candidates {
		if !fileExists(c) && !isDir(c) {
			continue
		}
		var cmd *exec.Cmd
		if runtime.GOOS == "darwin" && strings.HasSuffix(c, ".app") {
			cmd = exec.Command("open", "-a", c, adir)
		} else {
			cmd = exec.Command(c, adir)
		}
		if err := cmd.Start(); err != nil {
			return err
		}
		fmt.Println("Opened Android Studio")
		return nil
	}
	return errors.New("Android Studio not found: install it from https://developer.android.com/studio, then open build/android")
}

func cmdClean(args []string) error {
	fs := flag.NewFlagSet("clean", flag.ContinueOnError)
	appName := fs.String("app-name", "islamic-guide", "output artifact base name")
	if err := fs.Parse(args); err != nil {
		return err
	}
	root, err := repoRoot()
	if err != nil {
		return err
	}
	adir := filepath.Join(root, "build", "android")
	targets := []string{
		filepath.Join(adir, "app", "build"),
		filepath.Join(adir, ".gradle"),
		filepath.Join(root, "bin", *appName+".apk"),
		filepath.Join(root, "bin", *appName+".aab"),
	}
	libs, _ := filepath.Glob(filepath.Join(adir, "app", "src", "main", "jniLibs", "*", "libwails.so"))
	targets = append(targets, libs...)
	for _, t := range targets {
		if err := os.RemoveAll(t); err != nil {
			return err
		}
		fmt.Println("Removed", t)
	}
	return nil
}
