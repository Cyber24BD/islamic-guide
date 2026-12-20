package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

// ---------------------------------------------------------------------------
// Repository / toolchain discovery
// ---------------------------------------------------------------------------

func repoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("could not find the Islamic Guide repository root (go.mod)")
		}
		dir = parent
	}
}

func androidDir() (string, error) {
	root, err := repoRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "build", "android"), nil
}

func isDir(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

func firstDir(candidates ...string) string {
	for _, c := range candidates {
		if c != "" && isDir(c) {
			return c
		}
	}
	return ""
}

func findSDK() string {
	if v := os.Getenv("ANDROID_HOME"); v != "" && isDir(v) {
		return v
	}
	if v := os.Getenv("ANDROID_SDK_ROOT"); v != "" && isDir(v) {
		return v
	}
	home, _ := os.UserHomeDir()
	var candidates []string
	switch runtime.GOOS {
	case "windows":
		local := os.Getenv("LOCALAPPDATA")
		candidates = []string{
			filepath.Join(local, "Android", "Sdk"),
			filepath.Join(home, "AppData", "Local", "Android", "Sdk"),
			`C:\Android\Sdk`,
		}
	case "darwin":
		candidates = []string{
			filepath.Join(home, "Library", "Android", "sdk"),
		}
	default:
		candidates = []string{
			filepath.Join(home, "Android", "Sdk"),
			filepath.Join(home, "Android", "sdk"),
			"/usr/lib/android-sdk",
		}
	}
	return firstDir(candidates...)
}

func requireSDK() (string, error) {
	sdk := findSDK()
	if sdk == "" {
		return "", errors.New("Android SDK not found: set ANDROID_HOME (or ANDROID_SDK_ROOT)")
	}
	return sdk, nil
}

func versionParts(s string) []int {
	re := regexp.MustCompile(`\d+`)
	var out []int
	for _, m := range re.FindAllString(s, -1) {
		n, _ := strconv.Atoi(m)
		out = append(out, n)
	}
	return out
}

func compareVersions(a, b string) int {
	pa, pb := versionParts(a), versionParts(b)
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x = pa[i]
		}
		if i < len(pb) {
			y = pb[i]
		}
		if x < y {
			return -1
		}
		if x > y {
			return 1
		}
	}
	return 0
}

func newestSubdir(parent string, preferRe string) string {
	entries, err := os.ReadDir(parent)
	if err != nil {
		return ""
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if preferRe != "" && !regexp.MustCompile(preferRe).MatchString(e.Name()) {
			continue
		}
		names = append(names, e.Name())
	}
	if len(names) == 0 {
		return ""
	}
	sort.Slice(names, func(i, j int) bool { return compareVersions(names[i], names[j]) < 0 })
	return filepath.Join(parent, names[len(names)-1])
}

func findNDK(sdk string) (string, error) {
	if v := os.Getenv("ANDROID_NDK_HOME"); v != "" {
		if isDir(v) {
			return v, nil
		}
		return "", fmt.Errorf("ANDROID_NDK_HOME does not exist: %s", v)
	}
	if v := os.Getenv("ANDROID_NDK_ROOT"); v != "" && isDir(v) {
		return v, nil
	}
	if sdk != "" {
		if dir := newestSubdir(filepath.Join(sdk, "ndk"), ""); dir != "" {
			return dir, nil
		}
	}
	return "", errors.New("Android NDK not found: install an NDK (for example ndk;26.3.11579264) or set ANDROID_NDK_HOME")
}

func ndkHostTag() string {
	switch runtime.GOOS {
	case "windows":
		return "windows-x86_64"
	case "darwin":
		return "darwin-x86_64"
	default:
		return "linux-x86_64"
	}
}

func compilers(ndk, goarch string, minSDK int) (cc, cxx string, abi string, err error) {
	bin := filepath.Join(ndk, "toolchains", "llvm", "prebuilt", ndkHostTag(), "bin")
	var triple string
	switch goarch {
	case "arm64":
		triple = "aarch64-linux-android"
		abi = "arm64-v8a"
	case "amd64":
		triple = "x86_64-linux-android"
		abi = "x86_64"
	default:
		return "", "", "", fmt.Errorf("unsupported Android Go architecture %q (use arm64 or amd64)", goarch)
	}
	suffix := ""
	if runtime.GOOS == "windows" {
		suffix = ".cmd"
	}
	cc = filepath.Join(bin, fmt.Sprintf("%s%d-clang%s", triple, minSDK, suffix))
	cxx = filepath.Join(bin, fmt.Sprintf("%s%d-clang++%s", triple, minSDK, suffix))
	if !fileExists(cc) {
		return "", "", "", fmt.Errorf("NDK compiler not found: %s", cc)
	}
	return cc, cxx, abi, nil
}

func javaHome() string {
	if v := os.Getenv("JAVA_HOME"); v != "" && isDir(v) {
		return v
	}
	if p, err := exec.LookPath("java"); err == nil {
		bin := filepath.Dir(p)
		home := filepath.Dir(bin)
		if isDir(filepath.Join(home, "bin")) {
			return home
		}
	}
	// Common local installs: Android Studio's bundled JBR and a jdk21 folder
	// next to the Android SDK.
	var candidates []string
	if pf := os.Getenv("ProgramFiles"); pf != "" {
		candidates = append(candidates, filepath.Join(pf, "Android", "Android Studio", "jbr"))
	}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		candidates = append(candidates, filepath.Join(local, "Programs", "Android Studio", "jbr"))
	}
	if sdk := findSDK(); sdk != "" {
		candidates = append(candidates, filepath.Join(filepath.Dir(sdk), "jdk21"))
	}
	candidates = append(candidates, `C:\Android\jdk21`)
	for _, c := range candidates {
		if isDir(filepath.Join(c, "bin")) {
			return c
		}
		if sub := newestSubdir(c, `^jdk`); sub != "" && isDir(filepath.Join(sub, "bin")) {
			return sub
		}
	}
	return ""
}

func withToolEnv(base []string) []string {
	env := append([]string{}, base...)
	set := func(key, val string) {
		if val == "" {
			return
		}
		prefix := strings.ToUpper(key) + "="
		replaced := false
		for i, kv := range env {
			if strings.HasPrefix(strings.ToUpper(kv), prefix) {
				env[i] = key + "=" + val
				replaced = true
				break
			}
		}
		if !replaced {
			env = append(env, key+"="+val)
		}
	}
	if sdk := findSDK(); sdk != "" {
		set("ANDROID_HOME", sdk)
		set("ANDROID_SDK_ROOT", sdk)
	}
	if jh := javaHome(); jh != "" {
		set("JAVA_HOME", jh)
		pathKey := "PATH"
		if runtime.GOOS == "windows" {
			// Windows env keys are case-insensitive; keep the existing key.
			for _, kv := range env {
				if strings.HasPrefix(strings.ToUpper(kv), "PATH=") {
					pathKey = kv[:strings.Index(kv, "=")]
					break
				}
			}
		}
		javaBin := filepath.Join(jh, "bin")
		for i, kv := range env {
			if strings.HasPrefix(strings.ToUpper(kv), strings.ToUpper(pathKey)+"=") {
				env[i] = kv + string(os.PathListSeparator) + javaBin
				break
			}
		}
	}
	return env
}

func setEnv(env []string, key, val string) []string {
	prefix := strings.ToUpper(key) + "="
	for i, kv := range env {
		if strings.HasPrefix(strings.ToUpper(kv), prefix) {
			env[i] = key + "=" + val
			return env
		}
	}
	return append(env, key+"="+val)
}

func adbPath(sdk string) string {
	exe := "adb"
	if runtime.GOOS == "windows" {
		exe = "adb.exe"
	}
	return filepath.Join(sdk, "platform-tools", exe)
}

func requireADB() (string, error) {
	sdk, err := requireSDK()
	if err != nil {
		return "", err
	}
	p := adbPath(sdk)
	if !fileExists(p) {
		if lp, err := exec.LookPath("adb"); err == nil {
			return lp, nil
		}
		return "", fmt.Errorf("adb not found at %s: install Android SDK platform-tools", p)
	}
	return p, nil
}

func sdkBinary(sdk, rel, name string) string {
	if runtime.GOOS == "windows" {
		p := filepath.Join(sdk, rel, name+".exe")
		if fileExists(p) {
			return p
		}
		p = filepath.Join(sdk, rel, name+".bat")
		if fileExists(p) {
			return p
		}
	}
	p := filepath.Join(sdk, rel, name)
	if fileExists(p) {
		return p
	}
	return ""
}
