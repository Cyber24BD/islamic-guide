package main

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// cmdCheckDeps reports whether the Android build toolchain is complete.
func cmdCheckDeps() error {
	fmt.Println("Checking Android development dependencies...")
	var missing []string
	ok := func(format string, a ...any) { fmt.Printf("✓ "+format+"\n", a...) }
	bad := func(msg string) {
		missing = append(missing, msg)
		fmt.Println("✗ " + msg)
	}

	if out, err := exec.Command("go", "version").Output(); err == nil {
		ok("%s", strings.TrimSpace(string(out)))
	} else {
		bad("Go is not installed or not on PATH (https://go.dev/dl/)")
	}
	sdk := findSDK()
	if sdk == "" {
		bad("Android SDK not found: install it and set ANDROID_HOME (or ANDROID_SDK_ROOT)")
	} else {
		ok("Android SDK: %s", sdk)
		if ndk, err := findNDK(sdk); err != nil {
			bad(err.Error())
		} else {
			ok("Android NDK: %s", ndk)
			if cc, _, _, err := compilers(ndk, "arm64", 26); err == nil {
				ok("NDK compiler: %s", cc)
			} else {
				bad(err.Error())
			}
		}
		if fileExists(adbPath(sdk)) {
			ok("adb: %s", adbPath(sdk))
		} else if lp, err := exec.LookPath("adb"); err == nil {
			ok("adb: %s", lp)
		} else {
			bad("adb not found: install SDK platform-tools")
		}
		if emu := sdkBinary(sdk, "emulator", "emulator"); emu != "" {
			ok("Android emulator: %s", emu)
		} else {
			fmt.Println("⚠ Android emulator not found (optional; install the SDK emulator package)")
		}
		if findAvdManager(sdk) != "" {
			ok("avdmanager available")
		} else {
			fmt.Println("⚠ avdmanager not found (optional; install SDK cmdline-tools)")
		}
	}
	if jh := javaHome(); jh != "" {
		ok("JAVA_HOME: %s", jh)
	} else {
		bad("Java not found: install JDK 21 and set JAVA_HOME")
	}
	if len(missing) > 0 {
		fmt.Println("\nMissing dependencies:")
		for _, m := range missing {
			fmt.Println("  - " + m)
		}
		return errors.New("Android development dependencies are incomplete")
	}
	fmt.Println("\nAll required Android development dependencies are present.")
	return nil
}
