package api

import (
	"os"
	"regexp"
	"testing"
)

// A log call must never print a credential. This guards the fields that carry
// one-time secrets or passwords from reaching a log message (issue #179).
func TestLogCallsDoNotPrintCredentials(t *testing.T) {
	files := []string{"authorizations.go", "twofactor_authorizations.go", "users.go"}
	secret := regexp.MustCompile(`\b(RecoveryCode|Password|Passcode|NewPassword|OldPassword|recoveryCode|password|passcode|newPassword|oldPassword)\b\s*[,)]`)
	stringLiteral := regexp.MustCompile(`"(\\.|[^"\\])*"`)
	logCall := regexp.MustCompile(`log\.(Debug|Info|Warn|Error)f?\(`)

	for _, name := range files {
		content, err := os.ReadFile(name)

		if err != nil {
			t.Fatalf("cannot read %s: %s", name, err)
		}

		for i, line := range splitLines(string(content)) {
			// the words inside the message text are not arguments, so only look outside string literals
			if logCall.MatchString(line) && secret.MatchString(stringLiteral.ReplaceAllString(line, `""`)) {
				t.Errorf("%s:%d logs a credential field: %s", name, i+1, line)
			}
		}
	}
}

func splitLines(s string) []string {
	lines := []string{}
	start := 0

	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}

	return append(lines, s[start:])
}
