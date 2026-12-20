package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// cmdAssemble runs the Gradle wrapper for an APK/AAB build and copies the
// resulting artifact to bin/<app-name>.<ext>.
func cmdAssemble(args []string) error {
	fs := flag.NewFlagSet("assemble", flag.ContinueOnError)
	variant := fs.String("variant", "release", "debug or release")
	kind := fs.String("type", "apk", "apk or aab")
	appName := fs.String("app-name", "islamic-guide", "output artifact base name")
	binDir := fs.String("bin-dir", "bin", "output directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *variant != "debug" && *variant != "release" {
		return fmt.Errorf("invalid variant %q (use debug or release)", *variant)
	}
	if *kind != "apk" && *kind != "aab" {
		return fmt.Errorf("invalid type %q (use apk or aab)", *kind)
	}

	root, err := repoRoot()
	if err != nil {
		return err
	}
	adir := filepath.Join(root, "build", "android")
	if _, err := requireSDK(); err != nil {
		return err
	}
	if javaHome() == "" {
		return errors.New("Java not found: install JDK 21 and set JAVA_HOME (or put java on PATH)")
	}

	libs, _ := filepath.Glob(filepath.Join(adir, "app", "src", "main", "jniLibs", "*", "libwails.so"))
	if len(libs) == 0 {
		return errors.New("no libwails.so found in build/android/app/src/main/jniLibs: run compile first")
	}

	var taskName, artifactRel string
	variantTitle := *variant
	if variantTitle != "" {
		variantTitle = strings.ToUpper(variantTitle[:1]) + variantTitle[1:]
	}
	switch *kind {
	case "apk":
		taskName = "assemble" + variantTitle
		artifactRel = filepath.Join("app", "build", "outputs", "apk", *variant, fmt.Sprintf("app-%s.apk", *variant))
	case "aab":
		taskName = "bundle" + variantTitle
		artifactRel = filepath.Join("app", "build", "outputs", "bundle", *variant, fmt.Sprintf("app-%s.aab", *variant))
	}

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "gradlew.bat", taskName)
	} else {
		cmd = exec.Command("sh", "./gradlew", taskName)
	}
	cmd.Dir = adir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	cmd.Env = withToolEnv(os.Environ())
	fmt.Printf("Running Gradle %s...\n", taskName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("gradle %s failed: %w", taskName, err)
	}

	artifact := filepath.Join(adir, artifactRel)
	if !fileExists(artifact) {
		return fmt.Errorf("Gradle succeeded but the artifact was not found: %s", artifact)
	}
	outDir := *binDir
	if !filepath.IsAbs(outDir) {
		outDir = filepath.Join(root, outDir)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	ext := "." + *kind
	dest := filepath.Join(outDir, *appName+ext)
	if err := copyFile(artifact, dest); err != nil {
		return err
	}
	info, _ := os.Stat(dest)
	fmt.Printf("%s created: %s (%d bytes)\n", strings.ToUpper(*kind), dest, info.Size())
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	_ = os.Remove(dst)
	return os.Rename(tmp, dst)
}
