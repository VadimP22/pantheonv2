package auth

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	loginWindow         = 15 * time.Minute
	loginMaxNickname    = 5
	loginMaxIP          = 20
	loginLimiterMaxKeys = 4096
)

type loginLimiterKey struct {
	ip    bool
	value string
}

type loginLimitEntry struct {
	failures int
	resetAt  time.Time
}

type loginLimiter struct {
	mu      sync.Mutex
	now     func() time.Time
	window  time.Duration
	maxNick int
	maxIP   int
	maxKeys int
	entries map[loginLimiterKey]loginLimitEntry
}

func newLoginLimiter(maxNick, maxIP int, window time.Duration, now func() time.Time) *loginLimiter {
	if now == nil {
		now = time.Now
	}
	return &loginLimiter{
		now:     now,
		window:  window,
		maxNick: maxNick,
		maxIP:   maxIP,
		maxKeys: loginLimiterMaxKeys,
		entries: make(map[loginLimiterKey]loginLimitEntry),
	}
}

func normalizeNickname(nickname string) string {
	return strings.ToLower(strings.TrimSpace(nickname))
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (l *loginLimiter) sweepExpiredLocked(now time.Time) {
	for key, entry := range l.entries {
		if !now.Before(entry.resetAt) {
			delete(l.entries, key)
		}
	}
}

func lessLimiterKey(a, b loginLimiterKey) bool {
	if a.ip != b.ip {
		return !a.ip
	}
	return a.value < b.value
}

func (l *loginLimiter) evictOldestLocked() {
	var chosenKey loginLimiterKey
	var chosenEntry loginLimitEntry
	found := false
	for key, entry := range l.entries {
		if !found ||
			entry.resetAt.Before(chosenEntry.resetAt) ||
			(entry.resetAt.Equal(chosenEntry.resetAt) && lessLimiterKey(key, chosenKey)) {
			chosenKey = key
			chosenEntry = entry
			found = true
		}
	}
	if found {
		delete(l.entries, chosenKey)
	}
}

func (l *loginLimiter) ensureCapacityLocked(now time.Time) {
	l.sweepExpiredLocked(now)
	if l.maxKeys <= 0 {
		return
	}
	for len(l.entries) >= l.maxKeys && len(l.entries) > 0 {
		l.evictOldestLocked()
	}
}

func (l *loginLimiter) incrementLocked(key loginLimiterKey, now time.Time) {
	if entry, ok := l.entries[key]; ok && now.Before(entry.resetAt) {
		entry.failures++
		l.entries[key] = entry
		return
	}
	l.ensureCapacityLocked(now)
	l.entries[key] = loginLimitEntry{failures: 1, resetAt: now.Add(l.window)}
}

func (l *loginLimiter) retryAfter(ip, nickname string) (time.Duration, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.sweepExpiredLocked(now)

	var retry time.Duration
	blocked := false
	check := func(key loginLimiterKey, limit int) {
		entry, ok := l.entries[key]
		if !ok || entry.failures < limit {
			return
		}
		remaining := entry.resetAt.Sub(now)
		if remaining > retry {
			retry = remaining
		}
		blocked = true
	}
	if ip != "" {
		check(loginLimiterKey{ip: true, value: ip}, l.maxIP)
	}
	if nickname != "" {
		check(loginLimiterKey{value: nickname}, l.maxNick)
	}
	if !blocked {
		return 0, false
	}
	return retry, true
}

func (l *loginLimiter) recordFailure(ip, nickname string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.sweepExpiredLocked(now)
	if ip != "" {
		l.incrementLocked(loginLimiterKey{ip: true, value: ip}, now)
	}
	if nickname != "" {
		l.incrementLocked(loginLimiterKey{value: nickname}, now)
	}
}

func (l *loginLimiter) resetNickname(nickname string) {
	if nickname == "" {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, loginLimiterKey{value: nickname})
}

func retryAfterSeconds(d time.Duration) int64 {
	secs := int64((d + time.Second - 1) / time.Second)
	if secs < 1 {
		return 1
	}
	return secs
}
