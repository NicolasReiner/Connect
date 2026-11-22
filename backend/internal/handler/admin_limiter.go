package handler

import (
	"sync"
	"time"
)

// loginLimiter is a small per-key fixed-window limiter for the admin login.
// It is intentionally in-memory: the admin surface is small and the API
// deployment is single-instance in the MVP.
type loginLimiter struct {
	mu      sync.Mutex
	entries map[string]loginAttempt
	limit   int
	window  time.Duration
}

type loginAttempt struct {
	count int
	reset time.Time
}

func newLoginLimiter(limit int, window time.Duration) *loginLimiter {
	if limit < 1 {
		limit = 1
	}
	if window <= 0 {
		window = time.Minute
	}
	return &loginLimiter{
		entries: make(map[string]loginAttempt),
		limit:   limit,
		window:  window,
	}
}

// allow records one attempt and reports whether it is within the limit.
func (l *loginLimiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	entry, ok := l.entries[key]
	if !ok || !now.Before(entry.reset) {
		l.entries[key] = loginAttempt{count: 1, reset: now.Add(l.window)}
		l.prune(now)
		return true
	}
	if entry.count >= l.limit {
		return false
	}
	entry.count++
	l.entries[key] = entry
	return true
}

// reset clears the counter after a successful login.
func (l *loginLimiter) reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, key)
}

// prune drops expired entries so an attacker cannot grow the map without
// bound. It runs at most once per new window.
func (l *loginLimiter) prune(now time.Time) {
	if len(l.entries) < 1024 {
		return
	}
	for key, entry := range l.entries {
		if !now.Before(entry.reset) {
			delete(l.entries, key)
		}
	}
}
