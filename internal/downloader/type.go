package downloader

import (
	"net/http"
	"strings"

	"bgscan-builder/internal/netutil"
)

const (
	defaultAPIBase      = "https://api.github.com"
	defaultDownloadBase = "https://github.com"
)

// Option configures the downloader.
type Option func(*client)

// WithHTTPClient overrides the HTTP client used for network requests.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *client) { c.hc = hc }
}

// WithAPIBaseURL overrides the GitHub API base URL.
// Intended for tests.
func WithAPIBaseURL(base string) Option {
	return func(c *client) { c.apiBase = strings.TrimRight(base, "/") }
}

// WithDownloadBaseURL overrides the GitHub release download base URL.
// Intended for tests.
func WithDownloadBaseURL(base string) Option {
	return func(c *client) { c.downloadBase = strings.TrimRight(base, "/") }
}

// New returns a downloader backed by the shared netutil HTTP client, which
// falls back to public DNS servers when the system resolver fails.
func New(options ...Option) *client {
	c := &client{
		hc:           netutil.DefaultHTTPClient(),
		apiBase:      defaultAPIBase,
		downloadBase: defaultDownloadBase,
	}
	for _, opt := range options {
		opt(c)
	}
	return c
}
