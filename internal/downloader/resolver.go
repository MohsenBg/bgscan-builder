package downloader

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"slices"
	"strings"

	"bgscan-builder/internal/platform"
)

type release struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

// ReleaseAsset is a release file resolved for a target platform.
type ReleaseAsset struct {
	Version string // release tag, e.g. v2.9.1
	Name    string // asset filename, e.g. bgscan-linux-64.zip
	URL     string // browser download URL
}

// SlipstreamFileName is the stable local filename for the library, so
// consumers always load the same path regardless of platform or version.
func SlipstreamFileName(info platform.Info) (string, error) {
	switch info.OS {
	case platform.Linux, platform.Android:
		return "libslipstream-client.so", nil
	case platform.MacOS:
		return "libslipstream-client.dylib", nil
	case platform.Windows:
		return "libslipstream-client.dll", nil
	}
	return "", fmt.Errorf("no slipstream library for %s-%s", info.OS, info.Arch)
}

// SlipstreamAssetName is the exact library filename published by
// slipstream-rust for the target.
func SlipstreamAssetName(info platform.Info) (string, error) {
	switch info.OS {
	case platform.Linux:
		switch info.Arch {
		case platform.AMD64:
			return "libslipstream-client-linux-64.so", nil
		case platform.AMD32:
			return "libslipstream-client-linux-32.so", nil
		case platform.ARM64:
			return "libslipstream-client-linux-arm64.so", nil
		case platform.ARM32:
			return "libslipstream-client-linux-arm32-v7a.so", nil
		}
	case platform.Android:
		switch info.Arch {
		case platform.ARM64:
			return "libslipstream-client-android-arm64-v8a.so", nil
		case platform.ARM32:
			return "libslipstream-client-android-armeabi-v7a.so", nil
		case platform.AMD64:
			return "libslipstream-client-android-x86_64.so", nil
		case platform.AMD32:
			return "libslipstream-client-android-x86.so", nil
		}
	case platform.MacOS:
		switch info.Arch {
		case platform.ARM64:
			return "libslipstream-client-macos-arm64.dylib", nil
		case platform.AMD64:
			return "libslipstream-client-macos-64.dylib", nil
		}
	case platform.Windows:
		switch info.Arch {
		case platform.AMD64:
			return "libslipstream-client-windows-amd64.dll", nil
		case platform.ARM64:
			return "libslipstream-client-windows-arm64.dll", nil
		}
	}
	return "", fmt.Errorf("no slipstream library for %s-%s", info.OS, info.Arch)
}

// ResolveReleaseAsset finds the release asset matching the target platform.
// An empty or "latest" version resolves the latest release.
func (c *client) ResolveReleaseAsset(
	ctx context.Context,
	info platform.Info,
	repoURL string,
	binaryName string,
	version string,
) (ReleaseAsset, error) {
	links, tag, err := c.fetchAssets(ctx, repoURL, version)
	if err != nil {
		return ReleaseAsset{}, err
	}

	// Slipstream libraries match by exact filename: token matching cannot
	// tell android x86 and x86_64 apart.
	if strings.Contains(strings.ToLower(binaryName), "slipstream") {
		if exact, err := SlipstreamAssetName(info); err == nil {
			for _, link := range links {
				if strings.EqualFold(filepath.Base(link), exact) {
					return ReleaseAsset{
						Version: tag,
						Name:    filepath.Base(link),
						URL:     link,
					}, nil
				}
			}
			return ReleaseAsset{}, fmt.Errorf("no matching asset for %s-%s", info.OS, info.Arch)
		}
	}

	osToken := strings.ToLower(info.OS.String())
	archTokens := info.Arch.Tokens()
	binName := strings.ToLower(binaryName)

	for _, link := range links {
		l := strings.ToLower(link)
		if !strings.Contains(l, binName) {
			continue
		}

		osTokens := []string{osToken}
		if osToken == platform.MacOS.String() {
			osTokens = append(osTokens, "darwin")
		}

		if !matchTokens(l, osTokens) {
			continue
		}

		if matchTokens(l, archTokens) {
			return ReleaseAsset{
				Version: tag,
				Name:    filepath.Base(link),
				URL:     link,
			}, nil
		}
	}

	return ReleaseAsset{}, fmt.Errorf("no matching asset for %s-%s", info.OS, info.Arch)
}

func matchTokens(text string, tokens []string) bool {
	parts := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return r == '-' || r == '_' || r == '.' || r == '/'
	})

	for _, part := range parts {
		// Legacy ARM v5/v6 assets must never match.
		if part == "v5" || part == "v6" || part == "armv5" || part == "armv6" {
			return false
		}

		if slices.Contains(tokens, part) {
			return true
		}
	}

	return false
}

// fetchAssets lists a release's download URLs and its tag.
func (c *client) fetchAssets(ctx context.Context, repoURL, version string) ([]string, string, error) {
	cleanRepo := strings.Trim(repoURL, "/")

	var url string
	if version == "" || strings.EqualFold(version, "latest") {
		url = fmt.Sprintf("%s/repos/%s/releases/latest", c.apiBase, cleanRepo)
	} else {
		url = fmt.Sprintf("%s/repos/%s/releases/tags/%s", c.apiBase, cleanRepo, version)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, "", err
	}

	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, "", &statusError{Code: resp.StatusCode, Status: resp.Status}
	}

	var r release
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, "", err
	}

	out := make([]string, 0, len(r.Assets))
	for _, a := range r.Assets {
		// Skip signature sidecars.
		if strings.HasSuffix(a.BrowserDownloadURL, ".dgst") {
			continue
		}
		out = append(out, a.BrowserDownloadURL)
	}

	return out, r.TagName, nil
}
