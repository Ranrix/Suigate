package config

import (
	"strings"
	"testing"
)

// withTrustedProxies inserts trusted_proxies under the server section of testYAML.
func withTrustedProxies(list string) string {
	return strings.Replace(
		testYAML("localhost:6379", ""),
		"server:\n  port: 8080\n",
		"server:\n  port: 8080\n  trusted_proxies: "+list+"\n",
		1,
	)
}

func TestLoadAcceptsTrustedProxies(t *testing.T) {
	path := writeFile(t, "config.yaml", withTrustedProxies(`["10.0.0.0/8", "192.168.1.1", "fd00::/8"]`))

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if got := len(cfg.Server.TrustedProxies); got != 3 {
		t.Errorf("expected 3 trusted proxies, got %d", got)
	}
}

func TestLoadDefaultsToNoTrustedProxies(t *testing.T) {
	path := writeFile(t, "config.yaml", testYAML("localhost:6379", ""))

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if len(cfg.Server.TrustedProxies) != 0 {
		t.Errorf("no proxies should be trusted when unset, got %v", cfg.Server.TrustedProxies)
	}
}

func TestLoadRejectsInvalidTrustedProxy(t *testing.T) {
	for _, bad := range []string{
		`["10.0.0.0/33"]`,     // mask out of range
		`["not-an-ip"]`,       // not an IP at all
		`["10.0.0.1", "x/8"]`, // one entry is invalid
		`[""]`,                // empty string
	} {
		path := writeFile(t, "config.yaml", withTrustedProxies(bad))
		_, err := Load(path)
		if err == nil {
			t.Errorf("%s should be rejected", bad)
			continue
		}
		if !strings.Contains(err.Error(), "trusted_proxies") {
			t.Errorf("%s: error should mention trusted_proxies, got: %v", bad, err)
		}
	}
}
