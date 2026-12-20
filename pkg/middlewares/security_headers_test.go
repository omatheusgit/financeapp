package middlewares

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

func doRequest(config *settings.Config, withTLS bool, forwardedProto string) http.Header {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(SecurityHeaders(config))
	router.GET("/", func(c *gin.Context) { c.String(200, "ok") })

	req := httptest.NewRequest(http.MethodGet, "/", nil)

	if withTLS {
		req.TLS = &tls.ConnectionState{}
	}

	if forwardedProto != "" {
		req.Header.Set("X-Forwarded-Proto", forwardedProto)
	}

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	return w.Header()
}

func TestSecurityHeaders_Enforce(t *testing.T) {
	h := doRequest(&settings.Config{Protocol: settings.SCHEME_HTTP, ContentSecurityPolicy: settings.ContentSecurityPolicyEnforce}, false, "https")

	assert.Equal(t, "nosniff", h.Get("X-Content-Type-Options"))
	assert.Equal(t, "DENY", h.Get("X-Frame-Options"))
	assert.Equal(t, "strict-origin-when-cross-origin", h.Get("Referrer-Policy"))
	assert.Contains(t, h.Get("Permissions-Policy"), "camera=()")
	assert.Contains(t, h.Get("Permissions-Policy"), "microphone=()")
	assert.Contains(t, h.Get("Permissions-Policy"), "geolocation=(self)")
	assert.Equal(t, "same-origin", h.Get("Cross-Origin-Opener-Policy"))
	assert.Empty(t, h.Get("Strict-Transport-Security"), "X-Forwarded-Proto must not enable HSTS")
	assert.Empty(t, h.Get("Content-Security-Policy-Report-Only"))

	csp := h.Get("Content-Security-Policy")

	for _, d := range []string{"default-src 'self'", "script-src 'self'", "style-src 'self' 'unsafe-inline'", "img-src 'self' data: blob:",
		"font-src 'self' data:", "connect-src 'self'", "worker-src 'self' blob:", "manifest-src 'self'", "object-src 'none'",
		"base-uri 'self'", "form-action 'self'", "frame-ancestors 'none'"} {
		assert.Contains(t, csp, d)
	}

	assert.NotContains(t, csp, "unsafe-eval")
}

func TestSecurityHeaders_HSTSOnlyOnHTTPS(t *testing.T) {
	assert.Equal(t, hstsHeaderValue, doRequest(&settings.Config{Protocol: settings.SCHEME_HTTP, ContentSecurityPolicy: "enforce"}, true, "").Get("Strict-Transport-Security"))
	assert.Equal(t, hstsHeaderValue, doRequest(&settings.Config{Protocol: settings.SCHEME_HTTPS, ContentSecurityPolicy: "enforce"}, false, "").Get("Strict-Transport-Security"))
	assert.Empty(t, doRequest(&settings.Config{Protocol: settings.SCHEME_HTTP, ContentSecurityPolicy: "enforce"}, false, "").Get("Strict-Transport-Security"))
}

func TestSecurityHeaders_Modes(t *testing.T) {
	h := doRequest(&settings.Config{ContentSecurityPolicy: settings.ContentSecurityPolicyReportOnly}, false, "")
	assert.Empty(t, h.Get("Content-Security-Policy"))
	assert.NotEmpty(t, h.Get("Content-Security-Policy-Report-Only"))
	assert.Equal(t, "nosniff", h.Get("X-Content-Type-Options"))

	h = doRequest(&settings.Config{ContentSecurityPolicy: settings.ContentSecurityPolicyOff}, false, "")
	assert.Empty(t, h.Get("Content-Security-Policy"))
	assert.Empty(t, h.Get("Content-Security-Policy-Report-Only"))
	assert.Equal(t, "DENY", h.Get("X-Frame-Options"))
}

func TestBuildContentSecurityPolicy_MapHosts(t *testing.T) {
	osm := BuildContentSecurityPolicy(&settings.Config{MapProvider: settings.OpenStreetMapProvider})
	assert.Contains(t, osm, "img-src 'self' data: blob: https://*.tile.openstreetmap.org")

	proxied := BuildContentSecurityPolicy(&settings.Config{MapProvider: settings.OpenStreetMapProvider, EnableMapDataFetchProxy: true, SupportMapDataFetchProxy: true})
	assert.NotContains(t, proxied, "openstreetmap")

	assert.NotContains(t, BuildContentSecurityPolicy(&settings.Config{}), "https:")

	google := BuildContentSecurityPolicy(&settings.Config{MapProvider: settings.GoogleMapProvider})
	assert.Contains(t, google, "script-src 'self' https://maps.googleapis.com")

	custom := BuildContentSecurityPolicy(&settings.Config{MapProvider: settings.CustomProvider, CustomMapTileServerTileLayerUrl: "https://{s}.tiles.example.com/{z}/{x}/{y}.png", CustomMapTileServerAnnotationLayerUrl: "javascript:alert(1)"})
	assert.True(t, strings.Contains(custom, "https://*.tiles.example.com"))
	assert.NotContains(t, custom, "javascript")
}
