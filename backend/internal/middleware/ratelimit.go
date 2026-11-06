package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/NicolasReiner/Connect/backend/internal/domain"
)

type window struct {
	count int
	reset time.Time
}

// RateLimit implements a small in-memory fixed-window limiter keyed by user ID
// or client IP. It is intentionally simple; a shared store is a later ADR.
func RateLimit(limit int, windowLength time.Duration, message string) func(http.Handler) http.Handler {
	limiter := &fixedWindow{entries: make(map[string]*window), limit: limit, length: windowLength}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := clientKey(r)
			if !limiter.allow(key, time.Now()) {
				writeError(w, r, http.StatusTooManyRequests, domain.CodeRateLimited, message)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

type fixedWindow struct {
	mu      sync.Mutex
	entries map[string]*window
	limit   int
	length  time.Duration
}

func (f *fixedWindow) allow(key string, now time.Time) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	entry, ok := f.entries[key]
	if !ok || now.After(entry.reset) {
		f.entries[key] = &window{count: 1, reset: now.Add(f.length)}
		return true
	}
	if entry.count >= f.limit {
		return false
	}
	entry.count++
	return true
}

func clientKey(r *http.Request) string {
	if userID, ok := UserID(r.Context()); ok {
		return "user:" + userID.String()
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return "ip:" + host
}
