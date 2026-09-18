package downloader

import (
	"context"
	"testing"

	"bgscan-builder/internal/platform"
)

var slipstreamAssets = []string{
	"libslipstream-client-android-arm64-v8a.so",
	"libslipstream-client-android-armeabi-v7a.so",
	"libslipstream-client-android-x86.so",
	"libslipstream-client-android-x86_64.so",
	"libslipstream-client-linux-32.so",
	"libslipstream-client-linux-64.so",
	"libslipstream-client-linux-arm32-v7a.so",
	"libslipstream-client-linux-arm64.so",
	"libslipstream-client-macos-64.dylib",
	"libslipstream-client-macos-arm64.dylib",
	"libslipstream-client-windows-amd64.dll",
	"libslipstream-client-windows-arm64.dll",
}

func TestSlipstreamAssetName_Mapping(t *testing.T) {
	cases := []struct {
		info platform.Info
		want string
	}{
		{platform.Info{OS: platform.Linux, Arch: platform.AMD64}, "libslipstream-client-linux-64.so"},
		{platform.Info{OS: platform.Linux, Arch: platform.AMD32}, "libslipstream-client-linux-32.so"},
		{platform.Info{OS: platform.Linux, Arch: platform.ARM64}, "libslipstream-client-linux-arm64.so"},
		{platform.Info{OS: platform.Linux, Arch: platform.ARM32}, "libslipstream-client-linux-arm32-v7a.so"},
		{platform.Info{OS: platform.Android, Arch: platform.ARM64}, "libslipstream-client-android-arm64-v8a.so"},
		{platform.Info{OS: platform.Android, Arch: platform.ARM32}, "libslipstream-client-android-armeabi-v7a.so"},
		{platform.Info{OS: platform.Android, Arch: platform.AMD64}, "libslipstream-client-android-x86_64.so"},
		{platform.Info{OS: platform.Android, Arch: platform.AMD32}, "libslipstream-client-android-x86.so"},
		{platform.Info{OS: platform.MacOS, Arch: platform.ARM64}, "libslipstream-client-macos-arm64.dylib"},
		{platform.Info{OS: platform.MacOS, Arch: platform.AMD64}, "libslipstream-client-macos-64.dylib"},
		{platform.Info{OS: platform.Windows, Arch: platform.AMD64}, "libslipstream-client-windows-amd64.dll"},
		{platform.Info{OS: platform.Windows, Arch: platform.ARM64}, "libslipstream-client-windows-arm64.dll"},
	}
	for _, tc := range cases {
		got, err := SlipstreamAssetName(tc.info)
		if err != nil {
			t.Fatalf("SlipstreamAssetName(%s): %v", tc.info, err)
		}
		if got != tc.want {
			t.Errorf("SlipstreamAssetName(%s) = %q, want %q", tc.info, got, tc.want)
		}
	}
}

func TestSlipstreamFileName_Stable(t *testing.T) {
	cases := []struct {
		info platform.Info
		want string
	}{
		{platform.Info{OS: platform.Linux, Arch: platform.AMD64}, "libslipstream-client.so"},
		{platform.Info{OS: platform.Linux, Arch: platform.ARM32}, "libslipstream-client.so"},
		{platform.Info{OS: platform.Android, Arch: platform.ARM64}, "libslipstream-client.so"},
		{platform.Info{OS: platform.Android, Arch: platform.AMD32}, "libslipstream-client.so"},
		{platform.Info{OS: platform.MacOS, Arch: platform.ARM64}, "libslipstream-client.dylib"},
		{platform.Info{OS: platform.MacOS, Arch: platform.AMD64}, "libslipstream-client.dylib"},
		{platform.Info{OS: platform.Windows, Arch: platform.AMD64}, "libslipstream-client.dll"},
		{platform.Info{OS: platform.Windows, Arch: platform.ARM64}, "libslipstream-client.dll"},
	}
	for _, tc := range cases {
		got, err := SlipstreamFileName(tc.info)
		if err != nil {
			t.Fatalf("SlipstreamFileName(%s): %v", tc.info, err)
		}
		if got != tc.want {
			t.Errorf("SlipstreamFileName(%s) = %q, want %q", tc.info, got, tc.want)
		}
	}

	if _, err := SlipstreamFileName(platform.Info{OS: platform.UnknownOS, Arch: platform.UnknownArch}); err == nil {
		t.Fatal("expected error for unknown platform")
	}
}

func TestResolveReleaseAsset_SlipstreamExactMatch(t *testing.T) {
	_, srv := newAPI(t, func(f *apiFixture) {
		f.assets = append([]string(nil), slipstreamAssets...)
	})
	dl := testClient(srv)

	// Android x86 vs x86_64 must not cross-match.
	for _, tc := range []struct {
		info platform.Info
		want string
	}{
		{platform.Info{OS: platform.Android, Arch: platform.AMD64}, "libslipstream-client-android-x86_64.so"},
		{platform.Info{OS: platform.Android, Arch: platform.AMD32}, "libslipstream-client-android-x86.so"},
		{platform.Info{OS: platform.Linux, Arch: platform.AMD64}, "libslipstream-client-linux-64.so"},
		{platform.Info{OS: platform.Windows, Arch: platform.AMD64}, "libslipstream-client-windows-amd64.dll"},
	} {
		asset, err := dl.ResolveReleaseAsset(context.Background(), tc.info, testRepo, "libslipstream-client", "v0.1.2")
		if err != nil {
			t.Fatalf("ResolveReleaseAsset(%s): %v", tc.info, err)
		}
		if asset.Name != tc.want {
			t.Errorf("ResolveReleaseAsset(%s) = %q, want %q", tc.info, asset.Name, tc.want)
		}
	}
}
