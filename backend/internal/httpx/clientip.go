package httpx

import (
	"net"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// ClientIP returns the real client IP for rate limiting and login protection.
//
// It must not be spoofable. A client can send its own "X-Forwarded-For: 1.2.3.4"
// header; nginx's $proxy_add_x_forwarded_for then APPENDS the real address,
// so the FIRST entry is attacker-controlled and only the LAST one is trusted.
// Taking the first entry would let a bot pick a fresh fake IP per request and
// walk straight past every IP limit.
//
// Order of trust, only when the TCP peer is our own proxy (private/loopback):
//  1. X-Real-IP (nginx sets it to $remote_addr, overwriting any client value)
//  2. the right-most X-Forwarded-For entry (the one nginx appended)
//
// Otherwise the TCP peer address itself is used.
// Behind Cloudflare, nginx's real_ip module rewrites $remote_addr to the
// visitor's IP first (see infrastructure/nginx/cloudflare-realip.conf).
func ClientIP(c *fiber.Ctx) string {
	peer := c.Context().RemoteIP()
	if peer == nil || !(peer.IsLoopback() || peer.IsPrivate()) {
		if peer == nil {
			return ""
		}
		return peer.String()
	}
	if ip := net.ParseIP(strings.TrimSpace(c.Get("X-Real-IP"))); ip != nil {
		return ip.String()
	}
	if xff := c.Get(fiber.HeaderXForwardedFor); xff != "" {
		parts := strings.Split(xff, ",")
		if ip := net.ParseIP(strings.TrimSpace(parts[len(parts)-1])); ip != nil {
			return ip.String()
		}
	}
	return peer.String()
}
