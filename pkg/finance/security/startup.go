// Package security checks the instance configuration before the server starts (issue #82).
// The base only warns when the secret key is missing; with real data the finance app refuses
// to start in production mode with a key that anyone could guess.
package security

import (
	"fmt"
	"net"
	"strings"

	"github.com/mayswind/ezbookkeeping/pkg/settings"
)

// MinSecretKeyLength is the shortest secret key accepted in production
// (`openssl rand -hex 32` gives 64 characters).
const MinSecretKeyLength = 32

// knownSecretKeys are values that are public: the base default and the placeholders of
// deploy/.env.example and the docs.
var knownSecretKeys = map[string]bool{
	"ezbookkeeping": true,
	"change-me":     true,
	"changeme":      true,
	"secret":        true,
}

// Finding is one problem in the configuration. Blocking findings stop the server in production.
type Finding struct {
	Blocking bool
	Message  string
}

// Check returns every finding for the configuration, blocking ones first.
func Check(config *settings.Config) []Finding {
	var blocking, warnings []Finding
	block := func(msg string) { blocking = append(blocking, Finding{Blocking: true, Message: msg}) }
	warn := func(msg string) { warnings = append(warnings, Finding{Message: msg}) }

	key := strings.TrimSpace(config.SecretKey)
	switch {
	case config.SecretKeyNoSet || key == "":
		block("security.secret_key (EBK_SECURITY_SECRET_KEY) is not set; it encrypts login tokens and two-factor secrets")
	case knownSecretKeys[strings.ToLower(key)]:
		block("security.secret_key (EBK_SECURITY_SECRET_KEY) is a public default or placeholder; generate one with `openssl rand -hex 32`")
	case len(key) < MinSecretKeyLength:
		block(fmt.Sprintf("security.secret_key (EBK_SECURITY_SECRET_KEY) has %d characters; use at least %d (`openssl rand -hex 32`)", len(key), MinSecretKeyLength))
	}

	if config.MaxFailuresPerIpPerMinute == 0 || config.MaxFailuresPerUserPerMinute == 0 {
		block("login throttling is off (security.max_failures_per_ip_per_minute / max_failures_per_user_per_minute = 0)")
	}

	if config.EnableUserRegister {
		warn("user registration is open (EBK_USER_ENABLE_REGISTER); close it after creating the first user")
	}
	if config.EnableAPIToken && len(config.APITokenAllowedRemoteIPs) == 0 {
		warn("API tokens are enabled for any remote IP (security.enable_api_token without api_token_allowed_remote_ips)")
	}
	if config.EnableMCPServer {
		warn("the MCP server is enabled (mcp.enable_mcp); it gives API token holders access to the data")
	}
	if config.EnableUserForgetPassword && !config.EnableSMTP {
		warn("password reset by e-mail is enabled but SMTP is not configured (auth.enable_forget_password)")
	}
	if !config.EnableTwoFactor {
		warn("two-factor authentication is disabled (auth.enable_two_factor); it is required before any exposure beyond Tailscale")
	}

	if config.Protocol == settings.SCHEME_HTTP && isPublicListenAddr(config.HttpAddr) {
		warn(fmt.Sprintf("the server listens in plain HTTP on %s (server.http_addr), which is not a loopback or private address; terminate TLS in front of it (docs/runbooks/remote-access-tls.md)", config.HttpAddr))
	}

	return append(blocking, warnings...)
}

// cgnat is 100.64.0.0/10, the range Tailscale uses; net.IP.IsPrivate does not cover it.
var _, cgnat, _ = net.ParseCIDR("100.64.0.0/10")

// isPublicListenAddr reports whether addr is a specific address that is neither loopback, private
// nor link-local. An empty or unspecified address (0.0.0.0, ::) is not reported: inside a container
// it is the normal setting and the host decides what is published (deploy/compose.yaml binds 127.0.0.1).
func isPublicListenAddr(addr string) bool {
	addr = strings.Trim(strings.TrimSpace(addr), "[]")
	if addr == "" {
		return false
	}
	if strings.EqualFold(addr, "localhost") {
		return false
	}

	ip := net.ParseIP(addr)
	if ip == nil {
		return true // a host name cannot be proven private
	}
	if ip.IsUnspecified() || ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || cgnat.Contains(ip) {
		return false
	}
	return true
}

// Enforce returns an error listing the blocking findings when the server runs in production mode.
// In development mode nothing blocks, so a local run without a key still works.
func Enforce(config *settings.Config, findings []Finding) error {
	if config.Mode != settings.MODE_PRODUCTION {
		return nil
	}

	var msgs []string
	for _, f := range findings {
		if f.Blocking {
			msgs = append(msgs, f.Message)
		}
	}
	if len(msgs) == 0 {
		return nil
	}

	return fmt.Errorf("unsafe configuration, the server will not start: %s", strings.Join(msgs, "; "))
}
