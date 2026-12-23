package api

import (
	"net"
	"net/url"
	"strings"

	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

// configuredMobileUrl returns the mobile page address set by the administrator: "mobile_url" first, then a "root_url"
// that another device can reach. It returns an empty string when neither is usable.
func configuredMobileUrl(config *settings.Config) string {
	if config.MobileUrl != "" {
		return strings.TrimSuffix(strings.TrimRight(config.MobileUrl, "/"), "/mobile") + "/mobile"
	}

	rootUrl, err := url.Parse(config.RootUrl)

	if err != nil || isLocalOnlyHost(rootUrl.Hostname()) {
		return ""
	}

	return config.RootUrl + "mobile"
}

// requestMobileUrl builds the mobile page address from the host the browser is using. The scheme comes from the browser,
// because behind a TLS proxy (Tailscale Serve) the server only sees plain HTTP.
func requestMobileUrl(config *settings.Config, host string, secure bool) string {
	requestUrl := &url.URL{Scheme: "http", Host: host}

	if secure {
		requestUrl.Scheme = "https"
	}

	if isLocalOnlyHost(requestUrl.Hostname()) {
		return ""
	}

	path := "/"

	if rootUrl, err := url.Parse(config.RootUrl); err == nil && rootUrl.Path != "" {
		path = rootUrl.Path
	}

	return requestUrl.String() + path + "mobile"
}

// isLocalOnlyHost returns whether the host name only works on the machine itself
func isLocalOnlyHost(host string) bool {
	host = strings.ToLower(host)

	if host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}

	ip := net.ParseIP(host)

	return ip != nil && (ip.IsLoopback() || ip.IsUnspecified())
}
