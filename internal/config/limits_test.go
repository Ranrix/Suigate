package config

import (
	"strings"
	"testing"
)

func TestValidateNonNegative(t *testing.T) {
	if err := validateNonNegative(map[string]int{"a": 0, "b": 5}); err != nil {
		t.Errorf("zero and positive values should be valid: %v", err)
	}
	if err := validateNonNegative(nil); err != nil {
		t.Errorf("empty set should be valid: %v", err)
	}

	err := validateNonNegative(map[string]int{
		"server.max_stream_seconds": -1,
		"upstream.dial_timeout_ms":  -5,
	})
	if err == nil {
		t.Fatal("negative values should be rejected")
	}
	// After sorting, the first failing field is deterministic
	if !strings.Contains(err.Error(), "server.max_stream_seconds") {
		t.Errorf("error should name the specific field, got: %v", err)
	}
}
