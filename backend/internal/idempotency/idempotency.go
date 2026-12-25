// Package idempotency makes risky POST endpoints (checkout, payment start) safe
// to retry.
//
// Problem: a customer double-taps "Place order", or their phone loses signal
// right after the request left and the app retries. Without protection the
// server could create two orders or two payment sessions.
//
// The client sends a random "Idempotency-Key" header (one key per checkout
// attempt). The first request with that key is processed normally and its
// response is stored. Any repeat with the same key gets the SAME stored
// response back ("Idempotent-Replay: true") without running the handler again.
//
//   - same key, request still running  -> 409 (try again in a moment)
//   - same key, different request body -> 422 (key reuse is a client bug)
//   - 5xx result                       -> not stored, so a retry may run again
//   - no header                        -> request runs as before (old clients keep working)
//
// State lives in Postgres (table idempotency_keys), so it works across several
// API servers and survives restarts. Rows expire after 24 hours.
package idempotency

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"sync/atomic"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/zolido/backend/internal/auth"
	"github.com/zolido/backend/internal/httpx"
)

const (
	headerKey    = "Idempotency-Key"
	minKeyLen    = 8
	maxKeyLen    = 128
	stuckAfter   = 2 * time.Minute // a "processing" row older than this is abandoned (crashed server)
	keepFor      = 24 * time.Hour
	cleanupEvery = 500 // run the expiry sweep roughly every N guarded requests
)

var (
	pool    *pgxpool.Pool
	counter atomic.Uint64
)

// SetPool enables the guard. Call once at startup, before routes are served.
// Without it Guard is a no-op.
func SetPool(p *pgxpool.Pool) { pool = p }

// Guard returns the middleware. Put it AFTER the auth middleware (it scopes
// keys per signed-in user) and before the handler.
func Guard() fiber.Handler {
	return func(c *fiber.Ctx) error {
		key := c.Get(headerKey)
		if pool == nil || key == "" {
			return c.Next()
		}
		if len(key) < minKeyLen || len(key) > maxKeyLen {
			return httpx.BadRequest("invalid_idempotency_key", "Idempotency-Key must be 8-128 characters")
		}
		p := auth.From(c)
		if p == nil || p.UserID == "" {
			return c.Next()
		}

		ctx := context.Background()
		id := hash(p.UserID + "|" + c.Method() + "|" + c.Path() + "|" + key)
		reqHash := hash(string(c.Body()))

		if counter.Add(1)%cleanupEvery == 0 {
			go sweep()
		}

		// Claim the key. If a stuck row exists, take it over.
		var claimed bool
		err := pool.QueryRow(ctx, `
			INSERT INTO idempotency_keys (id, user_id, request_hash, state)
			VALUES ($1, $2, $3, 'processing')
			ON CONFLICT (id) DO UPDATE
			   SET request_hash = EXCLUDED.request_hash, state = 'processing', created_at = now(),
			       status_code = NULL, body = NULL, content_type = NULL
			 WHERE idempotency_keys.state = 'processing'
			   AND idempotency_keys.created_at < now() - make_interval(secs => $4)
			RETURNING true`, id, p.UserID, reqHash, int(stuckAfter.Seconds())).Scan(&claimed)
		if err != nil && err != pgx.ErrNoRows {
			return c.Next() // storage problem: never block checkout because of it
		}
		if claimed {
			return run(c, ctx, id)
		}

		// Key already used: replay, or explain.
		var (
			state, storedReq, ctype string
			status                  *int
			body                    []byte
		)
		err = pool.QueryRow(ctx, `
			SELECT state, request_hash, status_code, body, coalesce(content_type,'')
			FROM idempotency_keys WHERE id = $1`, id).Scan(&state, &storedReq, &status, &body, &ctype)
		if err != nil {
			return c.Next()
		}
		if storedReq != reqHash {
			return httpx.NewError(fiber.StatusUnprocessableEntity, "idempotency_key_reused",
				"This Idempotency-Key was already used with a different request")
		}
		if state != "done" || status == nil {
			return httpx.NewError(fiber.StatusConflict, "request_in_progress",
				"The same request is still being processed. Please wait a moment.")
		}
		c.Set("Idempotent-Replay", "true")
		if ctype != "" {
			c.Set(fiber.HeaderContentType, ctype)
		}
		return c.Status(*status).Send(body)
	}
}

// run executes the real handler and stores its outcome.
func run(c *fiber.Ctx, ctx context.Context, id string) error {
	err := c.Next()

	status := c.Response().StatusCode()
	if err != nil {
		// The error handler turns it into a response later; work out the status.
		if ae, ok := err.(*httpx.AppError); ok {
			status = ae.Status
		} else if fe, ok := err.(*fiber.Error); ok {
			status = fe.Code
		} else {
			status = fiber.StatusInternalServerError
		}
	}
	if status >= 500 || (err != nil && status == 0) {
		// Server-side failure: let the client retry with the same key.
		_, _ = pool.Exec(ctx, `DELETE FROM idempotency_keys WHERE id = $1`, id)
		return err
	}
	if err != nil {
		// 4xx raised as an error (no stored body yet): not worth replaying
		// verbatim; free the key so a corrected request can reuse it.
		_, _ = pool.Exec(ctx, `DELETE FROM idempotency_keys WHERE id = $1`, id)
		return err
	}
	_, _ = pool.Exec(ctx, `
		UPDATE idempotency_keys
		   SET state = 'done', status_code = $2, body = $3, content_type = $4
		 WHERE id = $1`,
		id, status, append([]byte(nil), c.Response().Body()...),
		string(c.Response().Header.ContentType()))
	return nil
}

func sweep() {
	_, _ = pool.Exec(context.Background(),
		`DELETE FROM idempotency_keys WHERE created_at < now() - make_interval(secs => $1)`,
		int(keepFor.Seconds()))
}

func hash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
