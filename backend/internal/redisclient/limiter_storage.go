package redisclient

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// LimiterStorage implements fiber.Storage on Redis so every API server behind
// the load balancer shares the same rate-limit counters. Keys are prefixed so
// a Reset only touches limiter data.
type LimiterStorage struct {
	rdb *redis.Client
}

const limiterPrefix = "zolido:rl:"

// LimiterStorage returns a fiber.Storage, or nil when Redis is unavailable
// (callers then keep the per-process in-memory store).
func (c *Client) LimiterStorage() *LimiterStorage {
	if c == nil || c.rdb == nil {
		return nil
	}
	return &LimiterStorage{rdb: c.rdb}
}

func opCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 500*time.Millisecond)
}

// Get returns nil (no error) for a missing key, as fiber.Storage requires.
func (s *LimiterStorage) Get(key string) ([]byte, error) {
	ctx, cancel := opCtx()
	defer cancel()
	b, err := s.rdb.Get(ctx, limiterPrefix+key).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		// Fail open: a Redis blip must not lock every user out.
		return nil, nil
	}
	return b, nil
}

func (s *LimiterStorage) Set(key string, val []byte, exp time.Duration) error {
	ctx, cancel := opCtx()
	defer cancel()
	_ = s.rdb.Set(ctx, limiterPrefix+key, val, exp).Err() // fail open
	return nil
}

func (s *LimiterStorage) Delete(key string) error {
	ctx, cancel := opCtx()
	defer cancel()
	return s.rdb.Del(ctx, limiterPrefix+key).Err()
}

// Reset deletes all limiter keys.
func (s *LimiterStorage) Reset() error {
	ctx := context.Background()
	iter := s.rdb.Scan(ctx, 0, limiterPrefix+"*", 200).Iterator()
	for iter.Next(ctx) {
		_ = s.rdb.Del(ctx, iter.Val()).Err()
	}
	return iter.Err()
}

// Close is a no-op; the shared client is closed by the app.
func (s *LimiterStorage) Close() error { return nil }
