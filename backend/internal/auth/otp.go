package auth

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// OTPSender delivers a one-time code to a phone number. The default
// development implementation logs the code and accepts a fixed dev code, so the
// full mobile-login flow works without a real SMS gateway. A production SMS
// adapter can implement this interface and be swapped in at wiring time.
type OTPSender interface {
	// Send delivers the code to the phone (best-effort; returns an error only on
	// hard failures). Implementations must not block the request for long.
	Send(ctx context.Context, phone, code string) error
	// Name identifies the active sender (for diagnostics).
	Name() string
}

// DevOTPCode is the fixed code accepted in development so testers can log in
// with any phone number using 123456. Replace the sender in production.
const DevOTPCode = "123456"

// logOTPSender is the development sender: it logs the code instead of sending
// an SMS. Combined with the dev store below, any phone can verify with 123456.
type logOTPSender struct{ logger *slog.Logger }

// NewLogOTPSender builds the development OTP sender.
func NewLogOTPSender(logger *slog.Logger) OTPSender {
	if logger == nil {
		logger = slog.Default()
	}
	return &logOTPSender{logger: logger}
}

func (s *logOTPSender) Send(_ context.Context, phone, code string) error {
	s.logger.Info("OTP (development)", "phone", phone, "code", code)
	return nil
}

func (s *logOTPSender) Name() string { return "log" }

// otpEntry is a stored challenge for a phone number.
type otpEntry struct {
	code      string
	expiresAt time.Time
	attempts  int
}

// OTPStore keeps issued OTP challenges. This in-memory implementation is fine
// for a single-instance dev/staging deployment; a Redis-backed store can
// replace it for horizontal scaling (the interface is intentionally small).
type OTPStore struct {
	mu           sync.Mutex
	m            map[string]otpEntry
	lastSent     map[string]time.Time
	ttl          time.Duration
	sendCooldown time.Duration
	allowDevCode bool // only true when SMS_PROVIDER=log (never in real SMS mode)
	// rdb, when set (UseRedis), keeps challenges in Redis so every API server
	// behind the load balancer can verify a code sent by any other server.
	rdb *redis.Client
}

// NewOTPStore builds an in-memory OTP store with the given challenge TTL.
// The fixed DevOTPCode bypass is OFF by default — call AllowDevCode(true) only
// for the development "log" SMS sender so production logins cannot be bypassed.
func NewOTPStore(ttl time.Duration) *OTPStore {
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	return &OTPStore{
		m:            make(map[string]otpEntry),
		lastSent:     make(map[string]time.Time),
		ttl:          ttl,
		sendCooldown: 45 * time.Second,
	}
}

// AllowDevCode enables or disables acceptance of DevOTPCode ("123456").
// Must stay false whenever a real SMS gateway is active.
func (s *OTPStore) AllowDevCode(allow bool) *OTPStore {
	s.mu.Lock()
	s.allowDevCode = allow
	s.mu.Unlock()
	return s
}

// Put stores a code for a phone, replacing any previous challenge, and records
// the send time used by CanSend / send cooldown.
func (s *OTPStore) Put(phone, code string) {
	if s.rdb != nil {
		s.rPut(phone, code)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[phone] = otpEntry{code: code, expiresAt: time.Now().Add(s.ttl)}
	s.lastSent[phone] = time.Now()
}

// CanSend reports whether a new OTP may be issued for key (phone/email).
// Enforces a short per-destination cooldown to blunt SMS/email bombing.
func (s *OTPStore) CanSend(key string) bool {
	if s.rdb != nil {
		return s.rCooldown(key) == 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if t, ok := s.lastSent[key]; ok && time.Since(t) < s.sendCooldown {
		return false
	}
	return true
}

// SendCooldownRemaining returns how long the caller must wait before another
// send is allowed for key. Zero means a send is allowed now.
func (s *OTPStore) SendCooldownRemaining(key string) time.Duration {
	if s.rdb != nil {
		return s.rCooldown(key)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.lastSent[key]
	if !ok {
		return 0
	}
	left := s.sendCooldown - time.Since(t)
	if left < 0 {
		return 0
	}
	return left
}

// Verify checks a submitted code. It enforces expiry and a small attempt cap,
// and consumes the challenge on success. When AllowDevCode(true) is set (log
// SMS provider only), the fixed DevOTPCode is accepted even without a
// challenge so local testing stays friction-free.
func (s *OTPStore) Verify(phone, code string) bool {
	s.mu.Lock()
	dev := s.allowDevCode
	s.mu.Unlock()
	if s.rdb != nil {
		if dev && code == DevOTPCode {
			s.rDel(otpKey(phone))
			return true
		}
		return s.rVerify(phone, code)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.allowDevCode && code == DevOTPCode {
		delete(s.m, phone)
		return true
	}
	e, ok := s.m[phone]
	if !ok || time.Now().After(e.expiresAt) || e.attempts >= 5 {
		return false
	}
	if e.code != code {
		e.attempts++
		s.m[phone] = e
		return false
	}
	delete(s.m, phone)
	return true
}

// MarkVerified records that a key (e.g. an email or phone) successfully passed
// verification, keeping the marker for the store's TTL. Used to bridge a
// two-phase flow: verify the code first, then complete registration.
func (s *OTPStore) MarkVerified(key string) {
	if s.rdb != nil {
		s.rSet(verifiedKey(key), "1", s.ttl)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m["verified:"+key] = otpEntry{code: "1", expiresAt: time.Now().Add(s.ttl)}
}

// IsVerified reports whether a key was recently marked verified (within TTL). It
// does not consume the marker so both email and phone can be checked at submit.
func (s *OTPStore) IsVerified(key string) bool {
	if s.rdb != nil {
		return s.rExists(verifiedKey(key))
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.m["verified:"+key]
	return ok && time.Now().Before(e.expiresAt)
}

// ClearVerified removes a verification marker (called after successful signup).
func (s *OTPStore) ClearVerified(key string) {
	if s.rdb != nil {
		s.rDel(verifiedKey(key))
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, "verified:"+key)
}
