// Package database provides the PostgreSQL connection pool (pgx) and a small
// embedded SQL migration runner. The pool is shared across all repositories.
package database

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DB wraps the primary pgx pool (all writes, and reads that must see the
// latest data) plus optional read replicas (see replica.go).
type DB struct {
	Pool *pgxpool.Pool

	replicas []*replica
	next     atomic.Uint64 // round-robin cursor over healthy replicas
	stop     context.CancelFunc
}

// Connect opens a pgx pool against the given DSN and verifies connectivity.
func Connect(ctx context.Context, dsn string) (*DB, error) {
	pool, err := openPool(ctx, dsn)
	if err != nil {
		return nil, err
	}
	return &DB{Pool: pool}, nil
}

func openPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse db config: %w", err)
	}

	// Per-process pool size. With N API servers behind the load balancer the
	// total is N x DB_MAX_CONNS, which must stay below Postgres max_connections
	// (default 100). Default 20 suits up to ~4 servers.
	cfg.MaxConns = 20
	if v, err := strconv.Atoi(os.Getenv("DB_MAX_CONNS")); err == nil && v > 0 {
		cfg.MaxConns = int32(v)
	}
	cfg.MinConns = 2
	cfg.MaxConnLifetime = time.Hour
	cfg.MaxConnIdleTime = 30 * time.Minute
	cfg.HealthCheckPeriod = time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping db: %w", err)
	}
	return pool, nil
}

// Close releases all pooled connections (primary and replicas).
func (db *DB) Close() {
	if db == nil {
		return
	}
	if db.stop != nil {
		db.stop()
	}
	for _, r := range db.replicas {
		r.pool.Close()
	}
	if db.Pool != nil {
		db.Pool.Close()
	}
}

// Health runs a lightweight query to confirm the database is reachable.
func (db *DB) Health(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return db.Pool.Ping(ctx)
}
