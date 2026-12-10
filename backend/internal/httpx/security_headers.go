package httpx

import "github.com/gofiber/fiber/v2"

// SecurityHeaders adds defence-in-depth response headers on every API response.
// These do not replace a reverse-proxy / WAF, but close common browser-side gaps
// (clickjacking, MIME sniffing, referrer leakage) when the API is hit directly.
func SecurityHeaders() fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-Frame-Options", "DENY")
		c.Set("Referrer-Policy", "no-referrer")
		c.Set("X-XSS-Protection", "0") // modern browsers; rely on CSP elsewhere
		c.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		// HSTS only makes sense over HTTPS — set by nginx in production.
		return c.Next()
	}
}
