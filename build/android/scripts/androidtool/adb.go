package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

func cmdADB(args []string) error {
	adb, err := requireADB()
	if err != nil {
		return err
	}
	cmd := exec.Command(adb, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	cmd.Env = withToolEnv(os.Environ())
	return cmd.Run()
}

type adbDevice struct {
	Serial string
	State  string
}

func adbDevices(adb string) ([]adbDevice, error) {
	out, err := exec.Command(adb, "devices").Output()
	if err != nil {
		return nil, err
	}
	var devices []adbDevice
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "List of devices") || strings.HasPrefix(line, "*") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[1] == "device" {
			devices = append(devices, adbDevice{Serial: fields[0], State: fields[1]})
		}
	}
	return devices, nil
}

// cmdRunAPK installs (in place, keeping app data) and launches an APK on an
// emulator or physical device.
func cmdRunAPK(args []string) error {
	fs := flag.NewFlagSet("run-apk", flag.ContinueOnError)
	apk := fs.String("apk", "", "path to the APK")
	appName := fs.String("app-name", "islamic-guide", "APK base name when -apk is empty")
	binDir := fs.String("bin-dir", "bin", "bin directory")
	appID := fs.String("app-id", "com.islamicguide.app", "Android application ID")
	activity := fs.String("activity", "com.wails.app.MainActivity", "fully-qualified launcher activity")
	device := fs.String("device", "", "target device serial (defaults to DEVICE_ID or first matching device)")
	physical := fs.Bool("physical", false, "only use a physical (non-emulator) device")
	emulatorOnly := fs.Bool("emulator", false, "only use an emulator")
	if err := fs.Parse(args); err != nil {
		return err
	}
	root, err := repoRoot()
	if err != nil {
		return err
	}
	adb, err := requireADB()
	if err != nil {
		return err
	}
	apkPath := *apk
	if apkPath == "" {
		apkPath = filepath.Join(root, *binDir, *appName+".apk")
	} else if !filepath.IsAbs(apkPath) {
		apkPath = filepath.Join(root, apkPath)
	}
	if !fileExists(apkPath) {
		return fmt.Errorf("APK not found: %s", apkPath)
	}

	serial := strings.TrimSpace(*device)
	if serial == "" {
		serial = strings.TrimSpace(os.Getenv("DEVICE_ID"))
	}
	if serial == "" {
		devices, err := adbDevices(adb)
		if err != nil {
			return fmt.Errorf("adb devices failed: %w", err)
		}
		var candidates []string
		for _, d := range devices {
			isEmu := strings.HasPrefix(d.Serial, "emulator-")
			if *physical && isEmu {
				continue
			}
			if *emulatorOnly && !isEmu {
				continue
			}
			candidates = append(candidates, d.Serial)
		}
		if len(candidates) == 0 {
			if *physical {
				return errors.New("no connected physical Android device found (pass DEVICE_ID=<serial> or connect a device)")
			}
			if *emulatorOnly {
				return errors.New("no running Android emulator found (run android:ensure-emulator first)")
			}
			return errors.New("no connected Android device or emulator found")
		}
		if len(candidates) > 1 && !*physical && !*emulatorOnly {
			// Prefer an emulator when several are attached.
			for _, c := range candidates {
				if strings.HasPrefix(c, "emulator-") {
					serial = c
					break
				}
			}
		}
		if serial == "" {
			serial = candidates[0]
		}
	}

	run := func(name string, a ...string) error {
		cmd := exec.Command(adb, append([]string{"-s", serial}, a...)...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin
		cmd.Env = withToolEnv(os.Environ())
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("adb %s failed: %w", name, err)
		}
		return nil
	}
	// Update in place so app data (database, settings, secrets) survives
	// reinstalling a debug/release build over an existing install.
	if err := run("install", "install", "-r", apkPath); err != nil {
		return err
	}
	if err := run("start", "shell", "am", "start", "-n", *appID+"/"+*activity); err != nil {
		return err
	}
	fmt.Printf("Launched %s/%s on %s\n", *appID, *activity, serial)
	return nil
}

func cmdLogs(args []string) error {
	fs := flag.NewFlagSet("logs", flag.ContinueOnError)
	pattern := fs.String("filter", `Wails|islamic-guide|islamicguide`, "regular expression to filter logcat lines")
	all := fs.Bool("all", false, "show all logcat lines")
	device := fs.String("device", "", "device serial")
	if err := fs.Parse(args); err != nil {
		return err
	}
	adb, err := requireADB()
	if err != nil {
		return err
	}
	var re *regexp.Regexp
	if !*all {
		re, err = regexp.Compile("(?i)" + *pattern)
		if err != nil {
			return fmt.Errorf("invalid filter: %w", err)
		}
	}
	adbArgs := []string{}
	serial := *device
	if serial == "" {
		serial = os.Getenv("DEVICE_ID")
	}
	if serial == "" {
		if devices, err := adbDevices(adb); err == nil && len(devices) > 0 {
			serial = devices[0].Serial
		}
	}
	if serial != "" {
		adbArgs = append(adbArgs, "-s", serial)
	}
	adbArgs = append(adbArgs, "logcat", "-v", "time")
	cmd := exec.Command(adb, adbArgs...)
	cmd.Env = withToolEnv(os.Environ())
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		if re == nil || re.MatchString(line) {
			fmt.Println(line)
		}
	}
	return cmd.Wait()
}
