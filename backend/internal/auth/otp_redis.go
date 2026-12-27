package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/redis/go-redis/v9"
)

// Redis-backed OTP storage.
//
// With several API servers behind the load balancer, "send code" may hit
// server A and "verify code" server B. Keeping challenges in Redis lets any
// server verify. Codes are stored as SHA-256 hashes, never in plain text.

// UseRedis switches the store to Redis. nil keeps the in-memory store.
func (s *OTPStore) UseRedis(rdb *redis.Client) *OTPStore {
	if rdb != nil {
		s.rdb = rdb
	}
	return s
}

const otpPrefix = "zolido:otp:"

func otpKey(dest string) string      { return otpPrefix + "code:" + dest }
func otpTriesKey(dest string) string { return otpPrefix + "tries:" + dest }
func otpSentKey(dest string) string  { return otpPrefix + "sent:" + dest }
func verifiedKey(dest string) string { return otpPrefix + "verified:" + dest }

func hashCode(dest, code string) string {
	sum := sha256.Sum256([]byte(dest + "|" + code))
	return hex.EncodeToString(sum[:])
}

func rctx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), time.Second)
}

func (s *OTPStore) rSet(key, val string, ttl time.Duration) {
	ctx, cancel := rctx()
	defer cancel()
	_ = s.rdb.Set(ctx, key, val, ttl).Err()
}

func (s *OTPStore) rDel(keys ...string) {
	ctx, cancel := rctx()
	defer cancel()
	_ = s.rdb.Del(ctx, keys...).Err()
}

func (s *OTPStore) rExists(key string) bool {
	ctx, cancel := rctx()
	defer cancel()
	n, err := s.rdb.Exists(ctx, key).Result()
	return err == nil && n > 0
}

func (s *OTPStore) rPut(dest, code string) {
	ctx, cancel := rctx()
	defer cancel()
	pipe := s.rdb.TxPipeline()
	pipe.Set(ctx, otpKey(dest), hashCode(dest, code), s.ttl)
	pipe.Del(ctx, otpTriesKey(dest))
	pipe.Set(ctx, otpSentKey(dest), "1", s.sendCooldown)
	_, _ = pipe.Exec(ctx)
}

func (s *OTPStore) rCooldown(dest string) time.Duration {
	ctx, cancel := rctx()
	defer cancel()
	d, err := s.rdb.PTTL(ctx, otpSentKey(dest)).Result()
	if err != nil || d < 0 {
		return 0
	}
	return d
}

// rVerify enforces the same 5-wrong-attempts cap as the memory store and
// consumes the challenge on success.
func (s *OTPStore) rVerify(dest, code string) bool {
	ctx, cancel := rctx()
	defer cancel()
	want, err := s.rdb.Get(ctx, otpKey(dest)).Result()
	if err != nil {
		return false // missing / expired / Redis down
	}
	tries, _ := s.rdb.Get(ctx, otpTriesKey(dest)).Int()
	if tries >= 5 {
		return false
	}
	if want != hashCode(dest, code) {
		n, _ := s.rdb.Incr(ctx, otpTriesKey(dest)).Result()
		if n == 1 {
			_ = s.rdb.Expire(ctx, otpTriesKey(dest), s.ttl).Err()
		}
		return false
	}
	_ = s.rdb.Del(ctx, otpKey(dest), otpTriesKey(dest)).Err()
	return true
}
