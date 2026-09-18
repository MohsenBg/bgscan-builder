package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"bgscan-builder/internal/downloader"
	"bgscan-builder/internal/platform"
	"bgscan-builder/internal/ui"
)

// processSlipstream downloads the Slipstream library for target into
// assetsDir/slipstream-client under a stable filename. version is a release
// tag or "latest".
func processSlipstream(ctx context.Context, u *ui.UI, target platform.Info, assetsDir, version string) error {
	if version == "" {
		version = "latest"
	}

	slipDir := filepath.Join(assetsDir, "slipstream-client")
	if err := os.MkdirAll(slipDir, 0o755); err != nil {
		return fmt.Errorf("failed to prepare slipstream folder: %w", err)
	}

	name, err := downloader.SlipstreamFileName(target)
	if err != nil {
		return err
	}

	tmpPath, err := downloader.New().DownloadSlipstream(ctx, target, slipDir, version)
	if err != nil {
		return fmt.Errorf("slipstream download failed: %w", err)
	}

	finalPath := filepath.Join(slipDir, name)
	if tmpPath != finalPath {
		_ = os.Remove(finalPath) // Rename won't overwrite; the old file is stale anyway.
		if err := os.Rename(tmpPath, finalPath); err != nil {
			return fmt.Errorf("slipstream rename failed: %w", err)
		}
	}

	u.Success(fmt.Sprintf("Slipstream %s staged (%s)", version, name))
	return nil
}
