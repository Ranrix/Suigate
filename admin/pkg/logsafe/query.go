package logsafe

import (
	"net/url"
	"strings"
)

// RedactQuery removes sensitive query values before a request is written to logs.
func RedactQuery(raw string) string {
	if raw == "" {
		return ""
	}
	values, err := url.ParseQuery(raw)
	if err != nil {
		return "[REDACTED_INVALID_QUERY]"
	}
	for key := range values {
		if isSensitiveKey(key) {
			values[key] = []string{"[REDACTED]"}
		}
	}
	return values.Encode()
}

func isSensitiveKey(key string) bool {
	normalized := strings.NewReplacer("_", "", "-", "", ".", "").Replace(strings.ToLower(key))
	for _, marker := range []string{
		"password", "passwd", "pwd", "secret", "token", "credential", "authorization", "apikey", "captcha",
	} {
		if strings.Contains(normalized, marker) {
			return true
		}
	}
	return false
}

// RedactSecrets removes known secret values from a diagnostic string.
func RedactSecrets(text string, secrets ...string) string {
	for _, secret := range secrets {
		if secret != "" {
			text = strings.ReplaceAll(text, secret, "[REDACTED]")
		}
	}
	return text
}
