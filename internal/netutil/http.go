package netutil

import (
	"net/http"
	"sync"
)

// DefaultResolver is shared by all network operations. Use SetServers to
// reconfigure its fallbacks.
var DefaultResolver = NewResolver()

var (
	httpClientOnce sync.Once
	httpClient     *http.Client
)

// DefaultHTTPClient returns the shared HTTP client, whose transport resolves
// through DefaultResolver.
func DefaultHTTPClient() *http.Client {
	httpClientOnce.Do(func() {
		httpClient = &http.Client{Transport: HTTPTransport(DefaultResolver)}
	})
	return httpClient
}

// HTTPTransport clones http.DefaultTransport with resolution through r.
func HTTPTransport(r *Resolver) *http.Transport {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.DialContext = r.DialContext
	return tr
}
