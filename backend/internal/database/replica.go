package database

import (
	"context"
	"log/slog"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Read replicas
//
// Postgres streaming replication keeps one or more read-only copies of the
// primary database. Writes always go to the primary (DB.Pool). Heavy public
// reads (storefront listing, product page, sitemap) can use DB.Reader(),
// which picks a healthy replica round-robin and falls back to the primary
// when no replica is configured, reachable, or caught up.
//
// Replicas lag the primary by a little (usually milliseconds). Anything a
// user must see right after writing it (their cart, orders, seller desk,
// admin screens, checkout) stays on the primary.

type replica struct {
	url     string // redacted, for logs
	pool    *pgxpool.Pool
	healthy atomic.Bool
}

// lagQuery returns replay lag in seconds. When the replica has replayed
// everything it received the lag is 0, even if the primary has been idle
// (pg_last_xact_replay_timestamp alone would look "old" on a quiet site).
const lagQuery = `
SELECT CASE
  WHEN NOT pg_is_in_recovery() THEN 0
  WHEN pg_last_wal_receive_lsn() = pg_last_wal_replay_lsn() THEN 0
  ELSE COALESCE(EXTRACT(EPOCH FROM now() - pg_last_xact_replay_timestamp()), 0)
END`

// AttachReplicas connects every DSN in a comma-separated list as a read
// replica and starts a health/lag monitor. Bad replicas are logged and
// skipped; the app always keeps working on the primary.
func (db *DB) AttachReplicas(ctx context.Context, dsnList string, maxLag time.Duration, logger *slog.Logger) {
	if db == nil || strings.TrimSpace(dsnList) == "" {
		return
	}
	if maxLag <= 0 {
		maxLag = 10 * time.Second
	}
	for _, dsn := range strings.Split(dsnList, ",") {
		dsn = strings.TrimSpace(dsn)
		if dsn == "" {
			continue
		}
		pool, err := openPool(ctx, dsn)
		if err != nil {
			logger.Warn("read replica unavailable; skipping", "replica", redact(dsn), "error", err)
			continue
		}
		r := &replica{url: redact(dsn), pool: pool}
		db.replicas = append(db.replicas, r)
	}
	if len(db.replicas) == 0 {
		return
	}

	monCtx, cancel := context.WithCancel(context.Background())
	db.stop = cancel
	check := func() {
		for _, r := range db.replicas {
			cctx, c := context.WithTimeout(monCtx, 3*time.Second)
			var lag float64
			err := r.pool.QueryRow(cctx, lagQuery).Scan(&lag)
			c()
			ok := err == nil && lag <= maxLag.Seconds()
			if was := r.healthy.Swap(ok); was != ok {
				if ok {
					logger.Info("read replica in rotation", "replica", r.url, "lag_seconds", lag)
				} else {
					logger.Warn("read replica out of rotation; reads go to primary",
						"replica", r.url, "lag_seconds", lag, "error", err)
				}
			}
		}
	}
	check()
	go func() {
		t := time.NewTicker(5 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-monCtx.Done():
				return
			case <-t.C:
				check()
			}
		}
	}()
	logger.Info("read replicas attached", "count", len(db.replicas))
}

// Reader returns a pool for read-only queries that tolerate a few seconds of
// staleness: a healthy replica (round-robin) or the primary as fallback.
func (db *DB) Reader() *pgxpool.Pool {
	n := len(db.replicas)
	if n == 0 {
		return db.Pool
	}
	start := db.next.Add(1)
	for i := 0; i < n; i++ {
		r := db.replicas[(start+uint64(i))%uint64(n)]
		if r.healthy.Load() {
			return r.pool
		}
	}
	return db.Pool
}

// redact hides the password in a postgres URL for logging.
func redact(dsn string) string {
	at := strings.LastIndex(dsn, "@")
	scheme := strings.Index(dsn, "://")
	if at < 0 || scheme < 0 || at < scheme {
		return dsn
	}
	return dsn[:scheme+3] + "***" + dsn[at:]
}
