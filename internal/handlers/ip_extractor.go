package handlers

import (
	"net"
	"net/http"
	"strings"
)

// ExtractClientIP extracts the client IP address from the HTTP request
// Priority: X-Forwarded-For header > RemoteAddr
// Returns empty string if extraction fails
func ExtractClientIP(r *http.Request) string {
	// Try X-Forwarded-For header first (proxy/load balancer support)
	xff := r.Header.Get("X-Forwarded-For")
	if xff != "" {
		// X-Forwarded-For may contain multiple IPs (client, proxy1, proxy2, ...)
		// Take the first one (original client)
		ips := strings.Split(xff, ",")
		if len(ips) > 0 {
			ip := strings.TrimSpace(ips[0])
			if parsedIP := net.ParseIP(ip); parsedIP != nil {
				return parsedIP.String()
			}
		}
	}

	// Fallback to RemoteAddr
	remoteAddr := r.RemoteAddr
	if remoteAddr == "" {
		return ""
	}

	// RemoteAddr includes port (e.g., "192.168.1.1:12345")
	// Strip port using SplitHostPort
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		// If SplitHostPort fails, treat as IP without port
		host = remoteAddr
	}

	// Normalize IP using net.ParseIP (handles IPv4/IPv6)
	parsedIP := net.ParseIP(host)
	if parsedIP == nil {
		return ""
	}

	return parsedIP.String()
}
