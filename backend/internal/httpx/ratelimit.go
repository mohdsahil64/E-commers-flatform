package httpx

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

// IPLimiter returns a Fiber rate limiter keyed by client IP.
// max is the number of requests allowed per window.
func IPLimiter(max int, window time.Duration, message string) fiber.Handler {
	if message == "" {
		message = "Too many requests. Please try again shortly."
	}
	return limiter.New(limiter.Config{
		Max:        max,
		Expiration: window,
		KeyGenerator: func(c *fiber.Ctx) string {
			return "ip:" + c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return Fail(c, fiber.StatusTooManyRequests, "rate_limited", message)
		},
	})
}

// KeyLimiter returns a Fiber rate limiter keyed by an arbitrary function
// (e.g. authenticated user id, or "ip:"+c.IP() as fallback).
func KeyLimiter(max int, window time.Duration, key func(*fiber.Ctx) string, message string) fiber.Handler {
	if message == "" {
		message = "Too many requests. Please try again shortly."
	}
	return limiter.New(limiter.Config{
		Max:        max,
		Expiration: window,
		KeyGenerator: func(c *fiber.Ctx) string {
			if key != nil {
				if k := key(c); k != "" {
					return k
				}
			}
			return "ip:" + c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return Fail(c, fiber.StatusTooManyRequests, "rate_limited", message)
		},
	})
}
