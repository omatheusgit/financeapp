package security

import (
	"strings"
	"testing"

	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

// goodKey is long enough and not a known value; built at run time so it never looks like a real secret.
var goodKey = strings.Repeat("ab", 32)

// safe is the configuration deploy/compose.yaml produces with a proper deploy/.env.
func safe() *settings.Config {
	return &settings.Config{
		Mode:                        settings.MODE_PRODUCTION,
		SecretKey:                   goodKey,
		MaxFailuresPerIpPerMinute:   5,
		MaxFailuresPerUserPerMinute: 5,
		EnableTwoFactor:             true,
	}
}

func TestCheck(t *testing.T) {
	cases := []struct {
		name     string
		change   func(*settings.Config)
		blocking bool
		contains string
	}{
		{"safe deploy", func(*settings.Config) {}, false, ""},
		{"key not set", func(c *settings.Config) { c.SecretKeyNoSet, c.SecretKey = true, "ezbookkeeping" }, true, "not set"},
		{"empty key", func(c *settings.Config) { c.SecretKey = "  " }, true, "not set"},
		{"base default", func(c *settings.Config) { c.SecretKey = "ezbookkeeping" }, true, "placeholder"},
		{"env example placeholder", func(c *settings.Config) { c.SecretKey = "change-me" }, true, "placeholder"},
		{"placeholder in capitals", func(c *settings.Config) { c.SecretKey = "CHANGE-ME" }, true, "placeholder"},
		{"short key", func(c *settings.Config) { c.SecretKey = "abc123abc123abc123abc123abc12" }, true, "29 characters"},
		{"no ip throttling", func(c *settings.Config) { c.MaxFailuresPerIpPerMinute = 0 }, true, "throttling"},
		{"no user throttling", func(c *settings.Config) { c.MaxFailuresPerUserPerMinute = 0 }, true, "throttling"},
		{"registration open", func(c *settings.Config) { c.EnableUserRegister = true }, false, "registration"},
		{"api token for any ip", func(c *settings.Config) { c.EnableAPIToken = true }, false, "API tokens"},
		{"mcp on", func(c *settings.Config) { c.EnableMCPServer = true }, false, "MCP"},
		{"reset without smtp", func(c *settings.Config) { c.EnableUserForgetPassword = true }, false, "SMTP"},
		{"http on a public address", func(c *settings.Config) { c.Protocol, c.HttpAddr = settings.SCHEME_HTTP, "203.0.113.7" }, false, "plain HTTP"},
		{"http on a host name", func(c *settings.Config) { c.Protocol, c.HttpAddr = settings.SCHEME_HTTP, "app.example.com" }, false, "plain HTTP"},
		{"2fa off", func(c *settings.Config) { c.EnableTwoFactor = false }, false, "two-factor"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			config := safe()
			tc.change(config)
			findings := Check(config)

			if tc.contains == "" {
				if len(findings) != 0 {
					t.Fatalf("findings %+v, want none", findings)
				}
				return
			}
			if len(findings) != 1 {
				t.Fatalf("findings %+v, want exactly one", findings)
			}
			if findings[0].Blocking != tc.blocking || !strings.Contains(findings[0].Message, tc.contains) {
				t.Fatalf("finding %+v, want blocking=%v containing %q", findings[0], tc.blocking, tc.contains)
			}
		})
	}
}

func TestEnforce(t *testing.T) {
	unsafe := safe()
	unsafe.SecretKey = "change-me"
	unsafe.EnableUserRegister = true

	if err := Enforce(unsafe, Check(unsafe)); err == nil || !strings.Contains(err.Error(), "placeholder") {
		t.Fatalf("production with a placeholder key: err %v, want refusal", err)
	}
	if err := Enforce(safe(), Check(safe())); err != nil {
		t.Fatalf("safe production config refused: %v", err)
	}

	warnOnly := safe()
	warnOnly.EnableUserRegister = true
	if err := Enforce(warnOnly, Check(warnOnly)); err != nil {
		t.Fatalf("warnings must not stop the server: %v", err)
	}

	dev := safe()
	dev.Mode = settings.MODE_DEVELOPMENT
	dev.SecretKeyNoSet = true
	if err := Enforce(dev, Check(dev)); err != nil {
		t.Fatalf("development mode must not block: %v", err)
	}
}

func TestCheckPlainHTTPAddresses(t *testing.T) {
	for _, tc := range []struct {
		name     string
		protocol settings.Scheme
		addr     string
		warns    bool
	}{
		{"loopback", settings.SCHEME_HTTP, "127.0.0.1", false},
		{"localhost", settings.SCHEME_HTTP, "localhost", false},
		{"ipv6 loopback", settings.SCHEME_HTTP, "::1", false},
		{"private 192.168", settings.SCHEME_HTTP, "192.168.1.10", false},
		{"private 10", settings.SCHEME_HTTP, "10.0.0.5", false},
		{"tailscale range", settings.SCHEME_HTTP, "100.101.102.103", false},
		{"unspecified (container default)", settings.SCHEME_HTTP, "0.0.0.0", false},
		{"empty", settings.SCHEME_HTTP, "", false},
		{"public ip", settings.SCHEME_HTTP, "198.51.100.20", true},
		{"public ipv6", settings.SCHEME_HTTP, "2001:db8::1", true},
		{"public ip over https", settings.SCHEME_HTTPS, "198.51.100.20", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config := safe()
			config.Protocol, config.HttpAddr = tc.protocol, tc.addr
			findings := Check(config)
			if tc.warns {
				if len(findings) != 1 || findings[0].Blocking || !strings.Contains(findings[0].Message, "plain HTTP") {
					t.Fatalf("findings %+v, want one non-blocking plain HTTP warning", findings)
				}
			} else if len(findings) != 0 {
				t.Fatalf("findings %+v, want none", findings)
			}
		})
	}
}
