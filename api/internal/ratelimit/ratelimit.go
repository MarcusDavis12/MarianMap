// Package ratelimit spaces out outgoing requests so the ingest CLI stays
// polite to the sites it calls (Miracle Hunter and Nominatim).
package ratelimit

import (
	"context"
	"sync"
	"time"
)

// Limiter lets at most one caller through per interval. The first call to
// Wait returns immediately; each later call blocks until interval has passed
// since the previous one was let through. The zero value never blocks.
// A Limiter is safe for concurrent use.
type Limiter struct {
	interval time.Duration

	mu   sync.Mutex
	next time.Time // earliest time the next caller may proceed

	// now and sleep are replaceable in tests; see NewWithClock.
	now   func() time.Time
	sleep func(context.Context, time.Duration) error
}

// New returns a Limiter that allows one request per interval.
func New(interval time.Duration) *Limiter {
	return NewWithClock(interval, time.Now, sleepCtx)
}

// NewWithClock is New with the clock and sleep function supplied by the
// caller, so tests can check spacing without real time passing.
func NewWithClock(interval time.Duration, now func() time.Time, sleep func(context.Context, time.Duration) error) *Limiter {
	return &Limiter{interval: interval, now: now, sleep: sleep}
}

// Interval reports the minimum spacing between requests.
func (l *Limiter) Interval() time.Duration { return l.interval }

// SetInterval changes the spacing, for example to honour a robots.txt
// Crawl-delay that is longer than the configured one.
func (l *Limiter) SetInterval(d time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.interval = d
}

// Wait blocks until the caller may make its request, or ctx is done.
func (l *Limiter) Wait(ctx context.Context) error {
	if l == nil || l.now == nil {
		return ctx.Err()
	}
	l.mu.Lock()
	now := l.now()
	start := l.next
	if start.Before(now) {
		start = now
	}
	l.next = start.Add(l.interval)
	l.mu.Unlock()

	if d := start.Sub(now); d > 0 {
		return l.sleep(ctx, d)
	}
	return ctx.Err()
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
