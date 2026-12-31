package logsafe

import (
	"strings"
	"testing"
)

func TestRedactQuery(t *testing.T) {
	got := RedactQuery("page=2&password=hidden&api_key=hidden&captchaCode=12345&status=active")
	if strings.Contains(got, "hidden") || strings.Contains(got, "12345") {
		t.Fatalf("sensitive values leaked: %q", got)
	}
	for _, want := range []string{"page=2", "status=active", "%5BREDACTED%5D"} {
		if !strings.Contains(got, want) {
			t.Fatalf("redacted query %q is missing %q", got, want)
		}
	}
}

func TestRedactQueryRejectsMalformedInput(t *testing.T) {
	got := RedactQuery("password=%zz")
	if got != "[REDACTED_INVALID_QUERY]" {
		t.Fatalf("malformed query = %q", got)
	}
}

func TestRedactSecrets(t *testing.T) {
	got := RedactSecrets("dial failed with secret-value and another-secret", "secret-value", "another-secret")
	if strings.Contains(got, "secret-value") || strings.Contains(got, "another-secret") {
		t.Fatalf("secret leaked in diagnostic: %q", got)
	}
	if !strings.Contains(got, "[REDACTED]") {
		t.Fatalf("redaction marker missing: %q", got)
	}
}
