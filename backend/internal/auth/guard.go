package auth

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"

	"github.com/zolido/backend/internal/httpx"
)

// LoginGuard protects sign-in (password and OTP) against guessing, without
// locking real users out.
//
// Only FAILED attempts are counted; a successful sign-in clears them. Four
// independent counters, each in a 15-minute window:
//
//	pair    same account + same IP     5 fails  -> that IP waits 15 min for that account
//	account same account, any IP      10 fails  -> account goes into "protected" mode
//	                                               for 30 min: only networks that
//	                                               signed in to it before may try
//	ip      same IP, any account      30 fails  -> that IP is blocked 30 min
//	global  all accounts, all IPs      (Attack)  -> site-wide "under attack" mode for
//	                                               15 min: stricter pair/ip limits
//
// Why protected mode instead of a hard account lock: a hard lock lets an
// attacker lock ANY customer out just by typing wrong passwords for them.
// Protected mode stops guessing from new IPs (botnets, VPS fleets rotating
// IPs) while the real owner, on a network they used before, still signs in.
// Forgot-password always keeps working.
//
// Counters live in Redis so every API server behind the load balancer sees
// the same numbers; without Redis they live in process memory.
type LoginGuard struct {
	kv     guardStore
	logger *slog.Logger
	// thresholds (exported via NewLoginGuard defaults; tweak here)
	window, pairLock, accountLock, ipLock, attackFor time.Duration
	pairMax, accountMax, ipMax, attackPerMinute      int
}

// NewLoginGuard builds a guard. rdb may be nil (in-memory fallback).
func NewLoginGuard(rdb *redis.Client, logger *slog.Logger) *LoginGuard {
	var kv guardStore = newMemStore()
	if rdb != nil {
		kv = &redisStore{rdb: rdb}
	}
	return &LoginGuard{
		kv: kv, logger: logger,
		window:          15 * time.Minute,
		pairLock:        15 * time.Minute,
		accountLock:     30 * time.Minute,
		ipLock:          30 * time.Minute,
		attackFor:       15 * time.Minute,
		pairMax:         5,
		accountMax:      10,
		ipMax:           30,
		attackPerMinute: 300, // failed sign-ins per minute, whole site
	}
}

func norm(account string) string { return strings.ToLower(strings.TrimSpace(account)) }

const gp = "zolido:lg:"

// Check returns an error when this attempt must be refused before even
// looking at the password. portal separates customer/seller/admin accounts.
func (g *LoginGuard) Check(ctx context.Context, portal, account, ip string) error {
	if g == nil {
		return nil
	}
	acc := portal + ":" + norm(account)
	if d := g.kv.ttl(ctx, gp+"lock:ip:"+ip); d > 0 {
		return tooMany(d)
	}
	if d := g.kv.ttl(ctx, gp+"lock:pair:"+acc+"|"+ip); d > 0 {
		return tooMany(d)
	}
	if d := g.kv.ttl(ctx, gp+"lock:acc:"+acc); d > 0 && !g.kv.exists(ctx, gp+"known:"+acc+"|"+ip) {
		return httpx.NewError(fiber.StatusTooManyRequests, "account_protected",
			fmt.Sprintf("Too many failed sign-in attempts on this account. For your safety, try again in %d minute(s) or reset your password.", minutes(d)))
	}
	return nil
}

// Fail records a wrong password / wrong code.
func (g *LoginGuard) Fail(ctx context.Context, portal, account, ip string) {
	if g == nil {
		return
	}
	acc := portal + ":" + norm(account)
	pairMax, ipMax := g.pairMax, g.ipMax
	if g.kv.exists(ctx, gp+"attack") {
		pairMax, ipMax = 3, 10
	}
	if n := g.kv.incr(ctx, gp+"f:pair:"+acc+"|"+ip, g.window); n >= int64(pairMax) {
		g.kv.set(ctx, gp+"lock:pair:"+acc+"|"+ip, g.pairLock)
		g.kv.del(ctx, gp+"f:pair:"+acc+"|"+ip)
	}
	if n := g.kv.incr(ctx, gp+"f:acc:"+acc, g.window); n >= int64(g.accountMax) {
		if !g.kv.exists(ctx, gp+"lock:acc:"+acc) {
			g.logger.Warn("login guard: account protected (many failed sign-ins)", "account", acc)
		}
		g.kv.set(ctx, gp+"lock:acc:"+acc, g.accountLock)
		g.kv.del(ctx, gp+"f:acc:"+acc)
	}
	if n := g.kv.incr(ctx, gp+"f:ip:"+ip, g.window); n >= int64(ipMax) {
		g.logger.Warn("login guard: IP blocked (many failed sign-ins)", "ip", ip)
		g.kv.set(ctx, gp+"lock:ip:"+ip, g.ipLock)
		g.kv.del(ctx, gp+"f:ip:"+ip)
	}
	minute := time.Now().UTC().Format("200601021504")
	if n := g.kv.incr(ctx, gp+"f:global:"+minute, 2*time.Minute); n == int64(g.attackPerMinute) {
		g.logger.Error("login guard: UNDER ATTACK mode on (site-wide failed sign-ins spiking)", "per_minute", n)
		g.kv.set(ctx, gp+"attack", g.attackFor)
	}
}

// Success clears this account's failure counters and remembers the IP as a
// known network for the account (30 days), so protected mode never blocks
// the owner on a network they use.
func (g *LoginGuard) Success(ctx context.Context, portal, account, ip string) {
	if g == nil {
		return
	}
	acc := portal + ":" + norm(account)
	g.kv.del(ctx, gp+"f:pair:"+acc+"|"+ip, gp+"f:acc:"+acc)
	g.kv.set(ctx, gp+"known:"+acc+"|"+ip, 30*24*time.Hour)
}

// Allow is a plain counter (e.g. OTP sends per phone per hour). It returns
// false once max is reached within window.
func (g *LoginGuard) Allow(ctx context.Context, key string, max int, window time.Duration) bool {
	if g == nil {
		return true
	}
	return g.kv.incr(ctx, gp+"c:"+key, window) <= int64(max)
}

func minutes(d time.Duration) int { return int(d/time.Minute) + 1 }

func tooMany(d time.Duration) error {
	return httpx.NewError(fiber.StatusTooManyRequests, "too_many_attempts",
		fmt.Sprintf("Too many failed sign-in attempts. Please try again in %d minute(s).", minutes(d)))
}

// ---- storage ----------------------------------------------------------------

type guardStore interface {
	incr(ctx context.Context, key string, window time.Duration) int64
	set(ctx context.Context, key string, ttl time.Duration)
	ttl(ctx context.Context, key string) time.Duration
	exists(ctx context.Context, key string) bool
	del(ctx context.Context, keys ...string)
}

type redisStore struct{ rdb *redis.Client }

func short(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), 500*time.Millisecond)
}

func (s *redisStore) incr(ctx context.Context, key string, window time.Duration) int64 {
	ctx, cancel := short(ctx)
	defer cancel()
	n, err := s.rdb.Incr(ctx, key).Result()
	if err != nil {
		return 0 // fail open: a Redis blip must not lock users out
	}
	// First hit starts the window. (Works on every Redis version; EXPIRE NX
	// would need Redis 7.)
	if n == 1 {
		_ = s.rdb.Expire(ctx, key, window).Err()
	}
	return n
}
func (s *redisStore) set(ctx context.Context, key string, ttl time.Duration) {
	ctx, cancel := short(ctx)
	defer cancel()
	_ = s.rdb.Set(ctx, key, "1", ttl).Err()
}
func (s *redisStore) ttl(ctx context.Context, key string) time.Duration {
	ctx, cancel := short(ctx)
	defer cancel()
	d, err := s.rdb.PTTL(ctx, key).Result()
	if err != nil || d < 0 {
		return 0
	}
	return d
}
func (s *redisStore) exists(ctx context.Context, key string) bool {
	ctx, cancel := short(ctx)
	defer cancel()
	n, err := s.rdb.Exists(ctx, key).Result()
	return err == nil && n > 0
}
func (s *redisStore) del(ctx context.Context, keys ...string) {
	ctx, cancel := short(ctx)
	defer cancel()
	_ = s.rdb.Del(ctx, keys...).Err()
}

// memStore: single-process fallback when Redis is not configured.
type memStore struct {
	mu sync.Mutex
	m  map[string]memItem
}
type memItem struct {
	n   int64
	exp time.Time
}

func newMemStore() *memStore { return &memStore{m: map[string]memItem{}} }

func (s *memStore) get(key string, now time.Time) (memItem, bool) {
	it, ok := s.m[key]
	if ok && now.After(it.exp) {
		delete(s.m, key)
		return memItem{}, false
	}
	return it, ok
}
func (s *memStore) sweep(now time.Time) {
	if len(s.m) < 20000 {
		return
	}
	for k, it := range s.m {
		if now.After(it.exp) {
			delete(s.m, k)
		}
	}
}
func (s *memStore) incr(_ context.Context, key string, window time.Duration) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	s.sweep(now)
	it, ok := s.get(key, now)
	if !ok {
		it = memItem{exp: now.Add(window)}
	}
	it.n++
	s.m[key] = it
	return it.n
}
func (s *memStore) set(_ context.Context, key string, ttl time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[key] = memItem{n: 1, exp: time.Now().Add(ttl)}
}
func (s *memStore) ttl(_ context.Context, key string) time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	if it, ok := s.get(key, now); ok {
		return it.exp.Sub(now)
	}
	return 0
}
func (s *memStore) exists(ctx context.Context, key string) bool { return s.ttl(ctx, key) > 0 }
func (s *memStore) del(_ context.Context, keys ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, k := range keys {
		delete(s.m, k)
	}
}
