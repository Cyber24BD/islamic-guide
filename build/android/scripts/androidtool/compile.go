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

// cmdCompile cross-compiles the Go host into libwails.so for one Android ABI
// using the NDK toolchain matched to the app's minSdk.
func cmdCompile(args []string) error {
	fs := flag.NewFlagSet("compile", flag.ContinueOnError)
	arch := fs.String("arch", "host", "target architecture: arm64, amd64, or host")
	production := fs.Bool("production", false, "build a production release")
	minSDK := fs.Int("min-sdk", 26, "Android API level passed to the NDK compiler")
	clean := fs.Bool("clean", true, "remove libwails.so for other ABIs before compiling (use -clean=false for fat builds)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	root, err := repoRoot()
	if err != nil {
		return err
	}
	sdk, err := requireSDK()
	if err != nil {
		return err
	}
	ndk, err := findNDK(sdk)
	if err != nil {
		return err
	}

	goarch := strings.ToLower(strings.TrimSpace(*arch))
	if goarch == "" || goarch == "host" {
		goarch = runtime.GOARCH
	}
	switch goarch {
	case "x86_64":
		goarch = "amd64"
	case "aarch64":
		goarch = "arm64"
	}
	cc, cxx, abi, err := compilers(ndk, goarch, *minSDK)
	if err != nil {
		return err
	}

	if !fileExists(filepath.Join(root, "frontend", "dist", "index.html")) {
		return errors.New("frontend/dist is missing: build the frontend before compiling Android (wails3 task android:build does this automatically)")
	}

	jniRoot := filepath.Join(root, "build", "android", "app", "src", "main", "jniLibs")
	if *clean {
		for _, other := range []string{"arm64-v8a", "x86_64"} {
			if other == abi {
				continue
			}
			_ = os.RemoveAll(filepath.Join(jniRoot, other))
		}
	}
	outDir := filepath.Join(jniRoot, abi)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	out := filepath.Join(outDir, "libwails.so")

	buildArgs := []string{"build", "-buildmode=c-shared", "-buildvcs=false"}
	if *production {
		buildArgs = append(buildArgs, "-tags", "production,android,sqlite_fts5", "-trimpath", "-ldflags=-w -s")
	} else {
		buildArgs = append(buildArgs, "-tags", "android,debug,sqlite_fts5", "-gcflags=all=-l")
	}
	buildArgs = append(buildArgs, "-o", out, ".")

	cmd := exec.Command("go", buildArgs...)
	cmd.Dir = root
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	env := withToolEnv(os.Environ())
	env = setEnv(env, "CGO_ENABLED", "1")
	env = setEnv(env, "GOOS", "android")
	env = setEnv(env, "GOARCH", goarch)
	env = setEnv(env, "CC", cc)
	env = setEnv(env, "CXX", cxx)
	cmd.Env = env
	fmt.Printf("Compiling libwails.so for %s (%s)\n", goarch, abi)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("go build failed: %w", err)
	}
	// Go may emit a C header next to the .so; jniLibs only needs the library.
	_ = os.Remove(strings.TrimSuffix(out, ".so") + ".h")
	info, err := os.Stat(out)
	if err != nil {
		return fmt.Errorf("compiled library missing: %w", err)
	}
	fmt.Printf("Built %s (%d bytes)\n", out, info.Size())
	return nil
}
