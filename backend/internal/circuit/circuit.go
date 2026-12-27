// Package circuit is a small circuit breaker for calls to outside services
// (Shiprocket, Razorpay, SMS gateway).
//
// Problem it solves: when a partner API is down or very slow, every customer
// request that touches it waits for the full timeout (20 s), piling up
// connections until our own API stops responding. A breaker notices repeated
// failures and "opens": for a short cool-down further calls fail instantly
// ("service temporarily unavailable") instead of hanging. After the cool-down
// one trial call is let through; if it works the breaker closes again.
//
//	closed ──(N failures in a row)──► open ──(cool-down passes)──► half-open
//	   ▲                                                              │
//	   └────────────(trial call succeeds)─────────────────────────────┘
//	                (trial fails → open again)
package circuit

import (
	"errors"
	"net/http"
	"sync"
	"time"
)

// ErrOpen is returned while the breaker is open.
var ErrOpen = errors.New("service temporarily unavailable (circuit open)")

type state int

const (
	closed state = iota
	open
	halfOpen
)

// Breaker trips after Threshold consecutive failures and stays open for
// Cooldown. The zero value is not usable; call New.
type Breaker struct {
	name      string
	threshold int
	cooldown  time.Duration

	mu        sync.Mutex
	st        state
	failures  int
	openedAt  time.Time
	trialBusy bool
}

// New builds a breaker. Typical values: threshold 5, cooldown 30s.
func New(name string, threshold int, cooldown time.Duration) *Breaker {
	if threshold <= 0 {
		threshold = 5
	}
	if cooldown <= 0 {
		cooldown = 30 * time.Second
	}
	return &Breaker{name: name, threshold: threshold, cooldown: cooldown}
}

// Name returns the breaker's label.
func (b *Breaker) Name() string { return b.name }

// allow decides whether a call may go out right now.
func (b *Breaker) allow() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch b.st {
	case closed:
		return nil
	case open:
		if time.Since(b.openedAt) < b.cooldown {
			return ErrOpen
		}
		b.st = halfOpen
		b.trialBusy = true
		return nil
	default: // halfOpen: only one trial call at a time
		if b.trialBusy {
			return ErrOpen
		}
		b.trialBusy = true
		return nil
	}
}

// record reports the result of a call that was allowed.
func (b *Breaker) record(ok bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if ok {
		b.st, b.failures, b.trialBusy = closed, 0, false
		return
	}
	b.failures++
	if b.st == halfOpen || b.failures >= b.threshold {
		b.st, b.openedAt, b.trialBusy = open, time.Now(), false
	}
}

// Do runs fn through the breaker. fn's error counts as a failure.
func (b *Breaker) Do(fn func() error) error {
	if err := b.allow(); err != nil {
		return err
	}
	err := fn()
	b.record(err == nil)
	return err
}

// Transport wraps an http.RoundTripper so every request goes through the
// breaker. Network errors, timeouts and HTTP 5xx / 429 count as failures; 4xx
// (our own bad request, wrong password...) does not, because the partner is
// healthy.
func (b *Breaker) Transport(base http.RoundTripper) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	return &breakerTransport{b: b, base: base}
}

type breakerTransport struct {
	b    *Breaker
	base http.RoundTripper
}

func (t *breakerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := t.b.allow(); err != nil {
		return nil, err
	}
	resp, err := t.base.RoundTrip(req)
	if err != nil {
		// A cancelled request (user closed the page) says nothing about the partner.
		if req.Context().Err() != nil {
			t.b.release()
			return nil, err
		}
		t.b.record(false)
		return nil, err
	}
	t.b.record(resp.StatusCode < 500 && resp.StatusCode != http.StatusTooManyRequests)
	return resp, nil
}

// release gives back a half-open trial slot without counting a result.
func (b *Breaker) release() {
	b.mu.Lock()
	b.trialBusy = false
	if b.st == halfOpen {
		b.st = open
	}
	b.mu.Unlock()
}
