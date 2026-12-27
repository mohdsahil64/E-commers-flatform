package httpx

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

// limiterStorage is shared by every limiter. When set to the Redis storage
// (SetLimiterStorage, called at startup) all API servers behind the load
// balancer count against the SAME numbers; otherwise each process counts on
// its own (fine for a single server / local dev).
var limiterStorage fiber.Storage

// SetLimiterStorage sets the shared counter store. Call before routes are
// registered. nil keeps the in-memory default.
func SetLimiterStorage(s fiber.Storage) { limiterStorage = s }

// LimiterStorage returns the shared store (nil = in-memory) for packages that
// build their own limiter.Config. Such limiters must use their own key
// prefix (e.g. "upload:", "staff-mail:").
func LimiterStorage() fiber.Storage { return limiterStorage }

// limiterSeq gives every limiter its own key namespace. With one shared Redis
// store, two limiters keyed "ip:1.2.3.4" would otherwise add to the same
// counter. Routes are registered in the same order on every server (same
// binary), so the numbering matches across the load-balanced fleet.
var limiterSeq atomic.Int64

func nextPrefix() string { return "l" + strconv.FormatInt(limiterSeq.Add(1), 10) + ":" }

func limited(message string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		return Fail(c, fiber.StatusTooManyRequests, "rate_limited", message)
	}
}

// IPLimiter returns a rate limiter keyed by the real client IP.
// max is the number of requests allowed per window.
func IPLimiter(max int, window time.Duration, message string) fiber.Handler {
	return IPLimiterSkip(max, window, message, nil)
}

// IPLimiterSkip is IPLimiter with a skip function: requests for which skip
// returns true are not counted (used to keep token refresh out of the strict
// login bucket).
func IPLimiterSkip(max int, window time.Duration, message string, skip func(*fiber.Ctx) bool) fiber.Handler {
	if message == "" {
		message = "Too many requests. Please try again shortly."
	}
	prefix := nextPrefix()
	return limiter.New(limiter.Config{
		Next:       skip,
		Max:        max,
		Expiration: window,
		Storage:    limiterStorage,
		KeyGenerator: func(c *fiber.Ctx) string {
			return prefix + "ip:" + ClientIP(c)
		},
		LimitReached: limited(message),
	})
}

// KeyLimiter returns a rate limiter keyed by an arbitrary function
// (e.g. authenticated user id), falling back to the client IP.
func KeyLimiter(max int, window time.Duration, key func(*fiber.Ctx) string, message string) fiber.Handler {
	if message == "" {
		message = "Too many requests. Please try again shortly."
	}
	prefix := nextPrefix()
	return limiter.New(limiter.Config{
		Max:        max,
		Expiration: window,
		Storage:    limiterStorage,
		KeyGenerator: func(c *fiber.Ctx) string {
			if key != nil {
				if k := key(c); k != "" {
					return prefix + k
				}
			}
			return prefix + "ip:" + ClientIP(c)
		},
		LimitReached: limited(message),
	})
}

// SessionKey identifies the caller of a signed-in portal BEFORE the auth
// middleware runs: a hash of the bearer token when present, else the IP.
//
// Why: many real users share one public IP (Jio/Airtel mobile networks put
// thousands of phones behind the same address, offices share Wi-Fi). Counting
// per signed-in session means one heavy user can't block their neighbours.
// A bot sending random fake tokens gains nothing: each fake token is rejected
// by the JWT check right after, and nginx's per-IP limit still applies.
func SessionKey(c *fiber.Ctx) string {
	h := c.Get(fiber.HeaderAuthorization)
	if tok, ok := strings.CutPrefix(h, "Bearer "); ok && len(tok) > 20 {
		sum := sha256.Sum256([]byte(tok))
		return "s:" + hex.EncodeToString(sum[:12])
	}
	return "ip:" + ClientIP(c)
}
