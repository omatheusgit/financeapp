package loginevents

import (
	"net"
	"strings"
)

const unknownFamily = "Outro"

// BrowserFamily returns a coarse browser name from a user agent string.
func BrowserFamily(userAgent string) string {
	ua := userAgent

	switch {
	case ua == "":
		return "Desconhecido"
	case strings.Contains(ua, "Edg/") || strings.Contains(ua, "EdgA/") || strings.Contains(ua, "EdgiOS/"):
		return "Edge"
	case strings.Contains(ua, "OPR/") || strings.Contains(ua, "Opera"):
		return "Opera"
	case strings.Contains(ua, "Firefox/") || strings.Contains(ua, "FxiOS/"):
		return "Firefox"
	case strings.Contains(ua, "Chrome/") || strings.Contains(ua, "CriOS/"):
		return "Chrome"
	case strings.Contains(ua, "Safari/"):
		return "Safari"
	case strings.Contains(ua, "okhttp") || strings.Contains(ua, "Dart/"):
		return "App"
	default:
		return unknownFamily
	}
}

// SystemFamily returns a coarse operating system name from a user agent string.
func SystemFamily(userAgent string) string {
	ua := userAgent

	switch {
	case strings.Contains(ua, "Android"):
		return "Android"
	case strings.Contains(ua, "iPhone") || strings.Contains(ua, "iPad") || strings.Contains(ua, "iPod"):
		return "iOS"
	case strings.Contains(ua, "Windows"):
		return "Windows"
	case strings.Contains(ua, "Mac OS X") || strings.Contains(ua, "Macintosh"):
		return "macOS"
	case strings.Contains(ua, "CrOS"):
		return "ChromeOS"
	case strings.Contains(ua, "Linux") || strings.Contains(ua, "X11"):
		return "Linux"
	default:
		return unknownFamily
	}
}

// DeviceFamily is the readable "browser em sistema" name shown in the notice.
func DeviceFamily(userAgent string) string {
	browser, system := BrowserFamily(userAgent), SystemFamily(userAgent)

	if browser == unknownFamily && system == unknownFamily {
		return "aparelho desconhecido"
	}

	if browser == unknownFamily {
		browser = "navegador desconhecido"
	}

	if system == unknownFamily {
		system = "sistema desconhecido"
	}

	return browser + " em " + system
}

// IPPrefix returns the network prefix used to compare addresses: /24 for IPv4 and /64 for IPv6.
// A value that is not an IP address is returned trimmed, so it still compares by equality.
func IPPrefix(clientIp string) string {
	ip := net.ParseIP(strings.TrimSpace(clientIp))
	if ip == nil {
		return strings.TrimSpace(clientIp)
	}

	if v4 := ip.To4(); v4 != nil {
		return v4.Mask(net.CIDRMask(24, 32)).String() + "/24"
	}

	return ip.Mask(net.CIDRMask(64, 128)).String() + "/64"
}

// SameDevice reports whether two logins come from the same device: same browser and system family
// and same network prefix.
func SameDevice(ipA, uaA, ipB, uaB string) bool {
	return IPPrefix(ipA) == IPPrefix(ipB) && DeviceFamily(uaA) == DeviceFamily(uaB)
}

// IsNewDevice decides whether a login is from a new device. With no previous login (first login of
// the user) it is never new.
func IsNewDevice(previous []*Event, clientIp, userAgent string) bool {
	if len(previous) == 0 {
		return false
	}

	for _, p := range previous {
		if SameDevice(p.ClientIp, p.UserAgent, clientIp, userAgent) {
			return false
		}
	}

	return true
}
