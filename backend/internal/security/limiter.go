package security

import (
	"sync"
	"time"
)

type attempt struct {
	count   int
	resetAt time.Time
}

type LoginLimiter struct {
	mu       sync.Mutex
	attempts map[string]attempt
	limit    int
	window   time.Duration
}

func NewLoginLimiter(limit int, window time.Duration) *LoginLimiter {
	return &LoginLimiter{attempts: make(map[string]attempt), limit: limit, window: window}
}

func (l *LoginLimiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	entry, ok := l.attempts[key]
	if !ok || time.Now().After(entry.resetAt) {
		delete(l.attempts, key)
		return true
	}
	return entry.count < l.limit
}

func (l *LoginLimiter) Failure(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	entry, ok := l.attempts[key]
	if !ok || time.Now().After(entry.resetAt) {
		entry = attempt{resetAt: time.Now().Add(l.window)}
	}
	entry.count++
	l.attempts[key] = entry
}

func (l *LoginLimiter) Success(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, key)
}
