package ratelimit

import (
	"sync"
	"time"
)

// Limiter holds a token bucket per key, in memory.
type Limiter struct {
	burst   func(rate float64) float64
	mu      sync.Mutex
	buckets map[string]*bucket
}

type bucket struct {
	rate   float64
	tokens float64
	at     time.Time
}

// New returns a Limiter whose bucket at a rate, in tokens/s, holds at most
// burst(rate) tokens.
func New(burst func(rate float64) float64) *Limiter {
	return &Limiter{burst: burst, buckets: map[string]*bucket{}}
}

// Take takes n tokens of the bucket of key, which refills at rate tokens/s,
// and reports whether they fit. A request that does not fit takes none, and
// gets the wait until it would.
func (l *Limiter) Take(key string, rate float64, n int, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	b := l.refill(key, rate, now)
	if wait := b.waitFor(n); wait > 0 {
		return false, wait
	}
	b.tokens -= float64(n)
	return true, 0
}

// Check reports, without taking any, whether n tokens of the bucket of key
// are there, and the wait until they would be.
func (l *Limiter) Check(key string, rate float64, n int, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	wait := l.refill(key, rate, now).waitFor(n)
	return wait == 0, wait
}

// Give returns n tokens taken from the bucket of key, for a request that
// failed after Take.
func (l *Limiter) Give(key string, n int) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if b, ok := l.buckets[key]; ok {
		b.tokens = min(b.tokens+float64(n), l.burst(b.rate))
	}
}

// refill returns the bucket of key, created full, with the tokens earned
// since its last use at rate.
func (l *Limiter) refill(key string, rate float64, now time.Time) *bucket {
	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{rate: rate, tokens: l.burst(rate), at: now}
		l.buckets[key] = b
	}
	elapsed := max(now.Sub(b.at).Seconds(), 0)
	b.rate = rate
	b.tokens = min(b.tokens+elapsed*rate, l.burst(rate))
	b.at = now
	return b
}

func (b *bucket) waitFor(n int) time.Duration {
	need := float64(n) - b.tokens
	if need <= 0 {
		return 0
	}
	return time.Duration(need / b.rate * float64(time.Second))
}
