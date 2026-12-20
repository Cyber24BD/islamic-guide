package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

func findAvdManager(sdk string) string {
	base := filepath.Join(sdk, "cmdline-tools")
	entries, err := os.ReadDir(base)
	if err == nil {
		var names []string
		for _, e := range entries {
			if e.IsDir() {
				names = append(names, e.Name())
			}
		}
		sort.Slice(names, func(i, j int) bool { return compareVersions(names[i], names[j]) > 0 })
		for _, n := range names {
			if p := sdkBinary(sdk, filepath.Join("cmdline-tools", n, "bin"), "avdmanager"); p != "" {
				return p
			}
		}
	}
	if lp, err := exec.LookPath("avdmanager"); err == nil {
		return lp
	}
	return ""
}

func runTool(path string, env []string, stdin string, args ...string) (string, error) {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" && strings.HasSuffix(strings.ToLower(path), ".bat") {
		// cmd.exe treats characters such as ';' in --package system-images;... as
		// argument separators unless every argument is quoted explicitly.
		quote := func(s string) string {
			return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
		}
		parts := []string{quote(path)}
		for _, a := range args {
			parts = append(parts, quote(a))
		}
		line := strings.Join(parts, " ")
		cmd = exec.Command("cmd.exe", "/d", "/s", "/c", `"`+line+`"`)
	} else {
		cmd = exec.Command(path, args...)
	}
	cmd.Env = env
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// cmdEnsureEmulator starts an Android emulator, creating an AVD from the newest
// installed system image when none exists.
func cmdEnsureEmulator(args []string) error {
	fs := flag.NewFlagSet("ensure-emulator", flag.ContinueOnError)
	avdName := fs.String("avd", "islamic_guide", "AVD name to create when none exists")
	if err := fs.Parse(args); err != nil {
		return err
	}
	sdk, err := requireSDK()
	if err != nil {
		return err
	}
	adb, err := requireADB()
	if err != nil {
		return err
	}
	env := withToolEnv(os.Environ())

	waitBoot := func(serial string) error {
		deadline := time.Now().Add(150 * time.Second)
		for time.Now().Before(deadline) {
			out, _ := exec.Command(adb, "-s", serial, "shell", "getprop", "sys.boot_completed").Output()
			if strings.TrimSpace(string(out)) == "1" {
				return nil
			}
			time.Sleep(time.Second)
		}
		return fmt.Errorf("emulator %s did not finish booting in time", serial)
	}

	if devices, err := adbDevices(adb); err == nil {
		for _, d := range devices {
			if strings.HasPrefix(d.Serial, "emulator-") {
				fmt.Printf("Emulator already running: %s\n", d.Serial)
				return waitBoot(d.Serial)
			}
		}
	}

	emulator := sdkBinary(sdk, "emulator", "emulator")
	if emulator == "" {
		return fmt.Errorf("Android emulator not found under %s/emulator: install the Android SDK emulator package", sdk)
	}

	avd := ""
	{
		cmd := exec.Command(emulator, "-list-avds")
		cmd.Env = env
		out, err := cmd.Output()
		if err == nil {
			lines := []string{}
			for _, line := range strings.Split(string(out), "\n") {
				line = strings.TrimSpace(line)
				if line != "" && !strings.HasPrefix(line, "INFO") && !strings.HasPrefix(line, "WARNING") {
					lines = append(lines, line)
				}
			}
			if len(lines) > 0 {
				avd = lines[len(lines)-1]
			}
		}
	}

	if avd == "" {
		abi := "x86_64"
		if runtime.GOARCH == "arm64" {
			abi = "arm64-v8a"
		}
		imagesRoot := filepath.Join(sdk, "system-images")
		var packages []string
		entries, _ := os.ReadDir(imagesRoot)
		for _, apiDir := range entries {
			if !apiDir.IsDir() || !strings.HasPrefix(apiDir.Name(), "android-") {
				continue
			}
			tags, _ := os.ReadDir(filepath.Join(imagesRoot, apiDir.Name()))
			for _, tag := range tags {
				if !tag.IsDir() {
					continue
				}
				if isDir(filepath.Join(imagesRoot, apiDir.Name(), tag.Name(), abi)) {
					packages = append(packages, fmt.Sprintf("%s;%s;%s", apiDir.Name(), tag.Name(), abi))
				}
			}
		}
		if len(packages) == 0 {
			return fmt.Errorf("no Android system image installed for %s: install one, e.g. sdkmanager \"system-images;android-35;google_apis;%s\"", abi, abi)
		}
		sort.Slice(packages, func(i, j int) bool { return compareVersions(packages[i], packages[j]) < 0 })
		pkg := packages[len(packages)-1]
		avdmanager := findAvdManager(sdk)
		if avdmanager == "" {
			return errors.New("avdmanager not found: install Android SDK cmdline-tools")
		}
		fmt.Printf("Creating AVD %q from %s...\n", *avdName, pkg)
		out, err := runTool(avdmanager, env, "no\n", "create", "avd", "--name", *avdName, "--package", pkg, "--device", "pixel_7", "--force")
		if err != nil {
			return fmt.Errorf("avdmanager create failed: %w\n%s", err, out)
		}
		avd = *avdName
	}

	fmt.Printf("Starting emulator %s...\n", avd)
	cmd := exec.Command(emulator, "-avd", avd, "-no-snapshot-load")
	cmd.Env = env
	// Detach the emulator so it outlives this command.
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start emulator: %w", err)
	}
	_ = cmd.Process.Release()

	waitCtx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	waitCmd := exec.CommandContext(waitCtx, adb, "wait-for-device")
	waitCmd.Env = env
	if err := waitCmd.Run(); err != nil {
		return fmt.Errorf("emulator did not connect to adb: %w", err)
	}

	devices, _ := adbDevices(adb)
	for _, d := range devices {
		if strings.HasPrefix(d.Serial, "emulator-") {
			if err := waitBoot(d.Serial); err != nil {
				return err
			}
			fmt.Printf("Emulator booted: %s\n", d.Serial)
			return nil
		}
	}
	return errors.New("emulator started but no emulator device appeared in adb")
}
