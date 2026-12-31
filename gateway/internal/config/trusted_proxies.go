package config

import (
	"fmt"
	"net"
	"strings"
)

// validateTrustedProxies checks that each entry in server.trusted_proxies is a valid IP or CIDR.
//
// Why validate at startup: the list is eventually passed to gin's SetTrustedProxies.
// An invalid entry (e.g. 10.0.0.0/33) discovered only in buildEngine causes a
// startup panic; catching it during config validation yields an error that
// names the offending index and value.
//
// Why this setting matters: gin trusts all proxies by default, so any client can
// send X-Forwarded-For: 1.2.3.4 to spoof c.ClientIP(), polluting access logs and
// any future IP-based risk control or rate limiting. The gateway should trust
// no one by default; list LB / Ingress ranges here only when deployed behind them.
func validateTrustedProxies(list []string) error {
	for i, p := range list {
		if strings.Contains(p, "/") {
			if _, _, err := net.ParseCIDR(p); err != nil {
				return fmt.Errorf("server.trusted_proxies[%d] = %q is not a valid CIDR: %w", i, p, err)
			}
			continue
		}
		if net.ParseIP(p) == nil {
			return fmt.Errorf("server.trusted_proxies[%d] = %q is not a valid IP or CIDR", i, p)
		}
	}
	return nil
}
