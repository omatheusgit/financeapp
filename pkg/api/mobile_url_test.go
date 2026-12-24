package api

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

func TestConfiguredMobileUrl(t *testing.T) {
	local := "http://localhost:8080/"

	assert.Equal(t, "", configuredMobileUrl(&settings.Config{RootUrl: local}))
	assert.Equal(t, "", configuredMobileUrl(&settings.Config{RootUrl: "http://127.0.0.1:8080/"}))
	assert.Equal(t, "https://money.example/mobile", configuredMobileUrl(&settings.Config{RootUrl: "https://money.example/"}))

	for _, mobileUrl := range []string{"https://pc.tail.ts.net", "https://pc.tail.ts.net/", "https://pc.tail.ts.net/mobile/"} {
		assert.Equal(t, "https://pc.tail.ts.net/mobile", configuredMobileUrl(&settings.Config{RootUrl: local, MobileUrl: mobileUrl}))
	}
}

func TestRequestMobileUrl(t *testing.T) {
	config := &settings.Config{RootUrl: "http://localhost:8080/"}

	assert.Equal(t, "", requestMobileUrl(config, "localhost:8080", false))
	assert.Equal(t, "", requestMobileUrl(config, "[::1]:8080", false))
	assert.Equal(t, "http://192.168.0.10:8081/mobile", requestMobileUrl(config, "192.168.0.10:8081", false))
	assert.Equal(t, "https://pc.tail.ts.net/mobile", requestMobileUrl(config, "pc.tail.ts.net", true))
	assert.Equal(t, "http://host/money/mobile", requestMobileUrl(&settings.Config{RootUrl: "http://localhost/money/"}, "host", false))
}
