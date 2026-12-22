package loginevents

import "testing"

func TestDeviceFamilyWithUnknownParts(t *testing.T) {
	cases := map[string]string{
		"":                             "Aparelho não reconhecido",
		"curl/8.0":                     "Aparelho não reconhecido",
		"curl/8.0 (Windows NT 10.0)":   "Windows",
		"Mozilla/5.0 Firefox/130.0":    "Firefox",
		"Chrome/120.0 (Windows NT 10)": "Chrome em Windows",
	}

	for userAgent, want := range cases {
		if got := DeviceFamily(userAgent); got != want {
			t.Errorf("%q: got %q, want %q", userAgent, got, want)
		}
	}
}
