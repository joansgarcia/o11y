package core

import (
	"sync"
	"time"
)

// The sign-in limits: each IP and each email get so many attempts per
// signInWindow, which starts at the first attempt.
const (
	signInWindow   = 15 * time.Minute
	signInPerIP    = 10
	signInPerEmail = 5
)

// windowLimiter counts attempts per key in fixed windows, so a key never
// gets more than its limit within one window.
type windowLimiter struct {
	window time.Duration

	mu      sync.Mutex
	windows map[string]attemptWindow
	// swept is when the ended windows were last deleted.
	swept time.Time
}

type attemptWindow struct {
	start time.Time
	count int
}

func newWindowLimiter(window time.Duration) *windowLimiter {
	return &windowLimiter{window: window, windows: map[string]attemptWindow{}}
}

// take counts an attempt against every key of limits, a map of key to its
// limit, unless one of them reached its limit: then it counts none and
// returns the wait until every key has room.
func (l *windowLimiter) take(limits map[string]int, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.sweep(now)
	var wait time.Duration
	for key, limit := range limits {
		if w, ok := l.current(key, now); ok && w.count >= limit {
			wait = max(wait, w.start.Add(l.window).Sub(now))
		}
	}
	if wait > 0 {
		return false, wait
	}
	for key := range limits {
		w, ok := l.current(key, now)
		if !ok {
			w = attemptWindow{start: now}
		}
		w.count++
		l.windows[key] = w
	}
	return true, 0
}

// current returns the window of key, and false if it has none or it ended.
func (l *windowLimiter) current(key string, now time.Time) (attemptWindow, bool) {
	w, ok := l.windows[key]
	return w, ok && now.Before(w.start.Add(l.window))
}

// sweep deletes the ended windows at most once a window, so memory does not
// grow with every key seen and an attempt does not scan every key.
func (l *windowLimiter) sweep(now time.Time) {
	if now.Sub(l.swept) < l.window {
		return
	}
	for key := range l.windows {
		if _, ok := l.current(key, now); !ok {
			delete(l.windows, key)
		}
	}
	l.swept = now
}
