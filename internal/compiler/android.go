package compiler

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// GetNDKPath resolves the Android NDK root from ndkDir or the NDK_DIR env var.
func GetNDKPath(ndkDir string) (string, error) {
	if ndkDir == "" {
		ndkDir = os.Getenv("NDK_DIR")
	}

	if ndkDir == "" {
		return "", fmt.Errorf("missing Android NDK path: pass -ndk-dir or export NDK_DIR")
	}

	if _, err := os.Stat(ndkDir); errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("error Android NDK path %q does not exist", ndkDir)
	}

	return ndkDir, nil
}

// GetAndroidCompilerPath locates the NDK's prebuilt Clang binary for the
// target arch. apiLevel is the Android API level (e.g. 21).
func GetAndroidCompilerPath(ndkDir string, arch string, apiLevel int) (string, error) {
	var hostTag string
	var ext string

	switch runtime.GOOS {
	case "windows":
		hostTag = "windows-x86_64"
		ext = ".cmd"
	case "darwin":
		hostTag = "darwin-x86_64"
		ext = ""
	case "linux":
		hostTag = "linux-x86_64"
		ext = ""
	default:
		return "", fmt.Errorf("unsupported host operating system: %s", runtime.GOOS)
	}

	var binaryName string
	switch arch {
	case "arm64":
		binaryName = fmt.Sprintf("aarch64-linux-android%d-clang%s", apiLevel, ext)
	case "arm", "arm32":
		binaryName = fmt.Sprintf("armv7a-linux-androideabi%d-clang%s", apiLevel, ext)
	case "386", "amd32":
		binaryName = fmt.Sprintf("i686-linux-android%d-clang%s", apiLevel, ext)
	case "amd64":
		binaryName = fmt.Sprintf("x86_64-linux-android%d-clang%s", apiLevel, ext)
	default:
		return "", fmt.Errorf("unsupported target architecture: %s", arch)
	}

	compilerPath := filepath.Join(ndkDir, "toolchains", "llvm", "prebuilt", hostTag, "bin", binaryName)

	if _, err := os.Stat(compilerPath); errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("android compiler not found at %s", compilerPath)
	}

	return compilerPath, nil
}
