package site

import (
	"net"
	"strings"
)

// normalizeHost accepts lowercase DNS names, optionally with a port or a
// trailing dot; SNI may carry either. Anything else is rejected.
func normalizeHost(raw string) (string, bool) {
	host := strings.TrimSpace(raw)
	if withoutPort, _, err := net.SplitHostPort(host); err == nil {
		host = withoutPort
	}
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	if host == "" || len(host) > 253 {
		return "", false
	}
	for _, label := range strings.Split(host, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return "", false
		}
		for _, r := range label {
			switch {
			case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-':
			default:
				return "", false
			}
		}
	}
	return host, true
}
