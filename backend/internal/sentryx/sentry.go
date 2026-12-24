// Package sentryx wires Sentry crash / error reporting for the Go API.
// When SENTRY_DSN is empty the helpers are no-ops so local/dev stays quiet.
package sentryx

import (
	"log/slog"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/gofiber/fiber/v2"
)

// Config is the subset of app config needed to initialise Sentry.
type Config struct {
	DSN              string
	Environment      string
	Release          string
	TracesSampleRate float64
}

// Init initialises the global Sentry client. Safe to call with an empty DSN
// (returns nil and leaves Sentry disabled).
func Init(cfg Config, logger *slog.Logger) error {
	if cfg.DSN == "" {
		if logger != nil {
			logger.Info("sentry disabled (SENTRY_DSN empty)")
		}
		return nil
	}
	if cfg.TracesSampleRate < 0 {
		cfg.TracesSampleRate = 0
	}
	if cfg.TracesSampleRate > 1 {
		cfg.TracesSampleRate = 1
	}
	err := sentry.Init(sentry.ClientOptions{
		Dsn:              cfg.DSN,
		Environment:      cfg.Environment,
		Release:          cfg.Release,
		TracesSampleRate: cfg.TracesSampleRate,
		AttachStacktrace: true,
		SendDefaultPII:   false,
	})
	if err != nil {
		return err
	}
	if logger != nil {
		logger.Info("sentry enabled", "environment", cfg.Environment)
	}
	return nil
}

// Flush drains the Sentry transport (call on shutdown).
func Flush() {
	sentry.Flush(2 * time.Second)
}

// Enabled reports whether a DSN was configured and Init succeeded.
func Enabled() bool {
	return sentry.CurrentHub().Client() != nil
}

// CaptureError sends an error to Sentry with optional Fiber request context
// (path, method, request id). Safe when Sentry is disabled.
func CaptureError(c *fiber.Ctx, err error) {
	if err == nil || !Enabled() {
		return
	}
	hub := sentry.CurrentHub().Clone()
	if c != nil {
		hub.ConfigureScope(func(scope *sentry.Scope) {
			scope.SetTag("http.method", c.Method())
			scope.SetTag("http.path", c.Path())
			if rid := c.GetRespHeader("X-Request-Id"); rid != "" {
				scope.SetTag("request_id", rid)
			} else if rid, ok := c.Locals("requestid").(string); ok && rid != "" {
				scope.SetTag("request_id", rid)
			}
			scope.SetContext("request", map[string]interface{}{
				"ip": c.IP(),
			})
		})
	}
	hub.CaptureException(err)
}

// CaptureJobError reports a failure from a background job (no HTTP request),
// tagged with the job name so it groups separately in Sentry.
func CaptureJobError(job string, err error) {
	if err == nil || !Enabled() {
		return
	}
	hub := sentry.CurrentHub().Clone()
	hub.ConfigureScope(func(scope *sentry.Scope) {
		scope.SetTag("job", job)
	})
	hub.CaptureException(err)
}

// FiberRecover is middleware that reports panics to Sentry then re-panics so
// Fiber's own recover middleware can still return a 500 to the client.
// Mount BEFORE fiber's recover.New().
func FiberRecover() fiber.Handler {
	return func(c *fiber.Ctx) (err error) {
		defer func() {
			if r := recover(); r != nil {
				if Enabled() {
					hub := sentry.CurrentHub().Clone()
					hub.ConfigureScope(func(scope *sentry.Scope) {
						scope.SetTag("http.method", c.Method())
						scope.SetTag("http.path", c.Path())
						scope.SetLevel(sentry.LevelFatal)
					})
					hub.RecoverWithContext(c.UserContext(), r)
				}
				panic(r) // let fiber recover turn this into a 500
			}
		}()
		return c.Next()
	}
}
