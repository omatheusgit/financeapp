package middlewares

import (
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

const hstsHeaderValue = "max-age=31536000"

// permissionsPolicy disables powerful browser features the app never uses. Geolocation is kept for the
// "record where this transaction happened" feature (navigator.geolocation in the transaction editor).
const permissionsPolicy = "camera=(), microphone=(), geolocation=(self), payment=(), usb=(), serial=(), bluetooth=(), interest-cohort=()"

// Hosts the browser talks to directly for each preset map provider (only when the server map proxy is not used).
var mapProviderHosts = map[string]mapSources{
	settings.OpenStreetMapProvider:                  {img: []string{"https://*.tile.openstreetmap.org"}},
	settings.OpenStreetMapHumanitarianStyleProvider: {img: []string{"https://*.tile.openstreetmap.fr"}},
	settings.OpenTopoMapProvider:                    {img: []string{"https://*.tile.opentopomap.org"}},
	settings.OPNVKarteMapProvider:                   {img: []string{"https://tileserver.memomaps.de"}},
	settings.CyclOSMMapProvider:                     {img: []string{"https://*.tile-cyclosm.openstreetmap.fr"}},
	settings.CartoDBMapProvider:                     {img: []string{"https://*.basemaps.cartocdn.com"}},
	settings.TomTomMapProvider:                      {img: []string{"https://*.api.tomtom.com"}},
	settings.TianDiTuProvider:                       {img: []string{"https://*.tianditu.gov.cn"}},
	// These providers load their own JavaScript SDK from the provider, which then fetches tiles and data.
	settings.GoogleMapProvider: {
		script:  []string{"https://maps.googleapis.com"},
		img:     []string{"https://maps.googleapis.com", "https://maps.gstatic.com", "https://*.googleapis.com", "https://*.ggpht.com"},
		connect: []string{"https://maps.googleapis.com"},
	},
	settings.BaiduMapProvider: {
		script:  []string{"https://api.map.baidu.com", "https://*.bdimg.com"},
		img:     []string{"https://*.baidu.com", "https://*.bdimg.com", "https://*.bcebos.com"},
		connect: []string{"https://api.map.baidu.com"},
	},
	settings.AmapProvider: {
		script:  []string{"https://webapi.amap.com", "https://*.amap.com"},
		img:     []string{"https://*.amap.com", "https://*.autonavi.com"},
		connect: []string{"https://*.amap.com"},
	},
}

type mapSources struct {
	script  []string
	img     []string
	connect []string
}

// SecurityHeaders returns a gin middleware which sets browser security headers on every response.
// The Content-Security-Policy is controlled by config.ContentSecurityPolicy (enforce, report_only or off).
func SecurityHeaders(config *settings.Config) gin.HandlerFunc {
	csp := BuildContentSecurityPolicy(config)
	cspHeader := "Content-Security-Policy"

	if config.ContentSecurityPolicy == settings.ContentSecurityPolicyReportOnly {
		cspHeader = "Content-Security-Policy-Report-Only"
	}

	httpsServer := config.Protocol == settings.SCHEME_HTTPS

	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Permissions-Policy", permissionsPolicy)
		h.Set("Cross-Origin-Opener-Policy", "same-origin")

		// Only trust the connection itself: X-Forwarded-Proto can be forged by clients.
		if httpsServer || c.Request.TLS != nil {
			h.Set("Strict-Transport-Security", hstsHeaderValue)
		}

		if config.ContentSecurityPolicy != settings.ContentSecurityPolicyOff {
			h.Set(cspHeader, csp)
		}

		c.Next()
	}
}

// BuildContentSecurityPolicy builds the policy string, adding map provider hosts only when the browser loads them directly.
func BuildContentSecurityPolicy(config *settings.Config) string {
	scriptSrc := []string{"'self'"}
	imgSrc := []string{"'self'", "data:", "blob:"}
	connectSrc := []string{"'self'"}

	if config.MapProvider != "" && !(config.EnableMapDataFetchProxy && config.SupportMapDataFetchProxy) {
		var sources mapSources

		if config.MapProvider == settings.CustomProvider {
			sources.img = append(customMapHosts(config.CustomMapTileServerTileLayerUrl), customMapHosts(config.CustomMapTileServerAnnotationLayerUrl)...)
		} else {
			sources = mapProviderHosts[config.MapProvider]
		}

		scriptSrc = appendUnique(scriptSrc, sources.script...)
		imgSrc = appendUnique(imgSrc, sources.img...)
		connectSrc = appendUnique(connectSrc, sources.connect...)
	}

	directives := []string{
		"default-src 'self'",
		"script-src " + strings.Join(scriptSrc, " "),
		"style-src 'self' 'unsafe-inline'",
		"img-src " + strings.Join(imgSrc, " "),
		"font-src 'self' data:",
		"connect-src " + strings.Join(connectSrc, " "),
		"worker-src 'self' blob:",
		"manifest-src 'self'",
		"object-src 'none'",
		"base-uri 'self'",
		"form-action 'self'",
		"frame-ancestors 'none'",
	}

	return strings.Join(directives, "; ")
}

// customMapHosts extracts the scheme and host of a custom tile url template ({s} subdomain becomes a wildcard).
func customMapHosts(tileUrl string) []string {
	if tileUrl == "" {
		return nil
	}

	wildcard := strings.Contains(tileUrl, "{s}")
	parsed, err := url.Parse(strings.ReplaceAll(tileUrl, "{s}", "sub"))

	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil
	}

	host := parsed.Host

	if wildcard && strings.HasPrefix(host, "sub.") {
		host = "*." + strings.TrimPrefix(host, "sub.")
	}

	return []string{parsed.Scheme + "://" + host}
}

func appendUnique(list []string, items ...string) []string {
	seen := make(map[string]bool, len(list))

	for _, v := range list {
		seen[v] = true
	}

	for _, v := range items {
		if !seen[v] {
			seen[v] = true
			list = append(list, v)
		}
	}

	return list
}
