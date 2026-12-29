//go:build !windows

package clash

import (
	"context"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// NewHTTPClient builds an HTTP client supporting both http:// and Unix Domain Sockets (unix://...).
func NewHTTPClient(rawBase string, timeout time.Duration) (*http.Client, string) {
	base := strings.TrimRight(strings.TrimSpace(rawBase), "/")
	if strings.HasPrefix(base, "unix://") {
		sockPath := strings.TrimPrefix(base, "unix://")
		d := &net.Dialer{Timeout: timeout}
		tr := &http.Transport{
			DisableKeepAlives: true,
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return d.DialContext(ctx, "unix", sockPath)
			},
		}
		return &http.Client{Transport: tr, Timeout: timeout}, "http://localhost"
	}
	return &http.Client{Timeout: timeout}, base
}

func discoverRuntimeSockets() []string {
	globs := []string{
		"/tmp/verge/*.sock",
		"/tmp/verge-mihomo*.sock",
		"/tmp/mihomo*.sock",
		"/tmp/sparkle*.sock",
		"/tmp/clash*.sock",
		"/tmp/flclash*.sock",
		"/var/tmp/verge*.sock",
	}
	if xdg := strings.TrimSpace(os.Getenv("XDG_RUNTIME_DIR")); xdg != "" {
		globs = append(globs,
			filepath.Join(xdg, "verge*.sock"),
			filepath.Join(xdg, "mihomo*.sock"),
			filepath.Join(xdg, "clash*.sock"),
			filepath.Join(xdg, "sparkle*.sock"),
		)
	}
	var out []string
	for _, g := range globs {
		matches, _ := filepath.Glob(g)
		for _, m := range matches {
			out = append(out, "unix://"+m)
		}
	}
	return out
}
