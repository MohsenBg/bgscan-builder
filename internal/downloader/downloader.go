package downloader

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"bgscan-builder/internal/platform"
)

// client downloads and verifies release assets.
type client struct {
	hc           *http.Client
	apiBase      string
	downloadBase string
}

// DownloadSlipstream downloads the Slipstream client library for the target
// platform and verifies its checksum. version is a release tag or "latest".
func (c *client) DownloadSlipstream(ctx context.Context, info platform.Info, destDir, version string) (string, error) {
	if version == "" {
		version = "latest"
	}

	libname, err := SlipstreamAssetName(info)
	if err != nil {
		return "", err
	}
	asset, err := c.ResolveReleaseAsset(ctx, info, slipstreamRepo, libname, version)
	if err != nil {
		return "", err
	}

	finalBinaryPath, err := c.DownloadFile(ctx, asset.URL, destDir)
	if err != nil {
		return "", err
	}

	// Resolve the tag first so the checksum is read from the same release
	// that provided the asset. Test servers may omit the tag, in which case
	// the requested version label is used instead.
	checksumVersion := asset.Version
	if checksumVersion == "" {
		checksumVersion = version
	}
	hash, err := c.FetchChecksum(ctx, slipstreamRepo, filepath.Base(asset.URL), checksumVersion)
	if err != nil {
		return "", err
	}

	if err := c.VerifyFileChecksum(finalBinaryPath, hash); err != nil {
		return "", err
	}

	return finalBinaryPath, nil
}

// filenameFromURL takes the output filename from the last URL path segment.
func filenameFromURL(urlStr string) string {
	u, err := url.Parse(urlStr)
	if err != nil {
		return "file"
	}

	name := filepath.Base(u.Path)
	if name == "" || name == "/" || name == "." {
		return "file"
	}
	return name
}

// DownloadFile downloads a URL into destDir. There is no timeout: slow
// links keep downloading until cancelled or finished.
func (c *client) DownloadFile(ctx context.Context, urlStr, destDir string) (string, error) {
	filename := filenameFromURL(urlStr)

	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return "", err
	}

	tmpFile, err := os.CreateTemp(destDir, ".tmp-*")
	if err != nil {
		return "", err
	}
	tmpPath := tmpFile.Name()

	defer func() {
		_ = tmpFile.Close()
		_ = os.Remove(tmpPath)
	}()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, urlStr, nil)
	if err != nil {
		return "", err
	}

	resp, err := c.hc.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("bad status: %s", resp.Status)
	}

	// Plain copy: the dependency is small enough to need no progress bar.
	if _, err := io.Copy(tmpFile, resp.Body); err != nil {
		return "", err
	}

	if err := tmpFile.Close(); err != nil {
		return "", err
	}

	finalPath := filepath.Join(destDir, filename)
	if err := os.Rename(tmpPath, finalPath); err != nil {
		return "", err
	}

	return finalPath, nil
}

// VerifyFileChecksum compares a file's SHA-256 hash against expectedHash.
func (c *client) VerifyFileChecksum(path, expectedHash string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()

	h := sha256.New()
	if _, err := io.Copy(h, file); err != nil {
		return err
	}

	actual := fmt.Sprintf("%x", h.Sum(nil))
	if !strings.EqualFold(expectedHash, actual) {
		return fmt.Errorf("checksum mismatch: expected %s got %s for file %s", expectedHash, actual, path)
	}

	return nil
}
