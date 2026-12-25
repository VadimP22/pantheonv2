package auth

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	loginWindow         = 15 * time.Minute
	loginMaxPair        = 5
	loginMaxIP          = 20
	loginLimiterMaxKeys = 4096
)

type loginLimiterKeyKind uint8

const (
	loginKeyIP loginLimiterKeyKind = iota
	loginKeyPair
)

type loginLimiterKey struct {
	kind   loginLimiterKeyKind
	digest [sha256.Size]byte
}

type loginLimitEntry struct {
	failures int
	pending  int
	resetAt  time.Time
}

type loginLimiterRef struct {
	key   loginLimiterKey
	entry *loginLimitEntry
}

type loginReservation struct {
	ip   loginLimiterRef
	pair loginLimiterRef
}

type loginLimiterSpec struct {
	key   loginLimiterKey
	limit int
}

type loginLimiterSnapshot struct {
	exists   bool
	failures int
	pending  int
	resetAt  time.Time
}

type loginLimiter struct {
	mu      sync.Mutex
	now     func() time.Time
	window  time.Duration
	maxPair int
	maxIP   int
	maxKeys int
	entries map[loginLimiterKey]*loginLimitEntry
}

func newLoginLimiter(maxPair, maxIP int, window time.Duration, now func() time.Time) *loginLimiter {
	if now == nil {
		now = time.Now
	}
	return &loginLimiter{
		now:     now,
		window:  window,
		maxPair: maxPair,
		maxIP:   maxIP,
		maxKeys: loginLimiterMaxKeys,
		entries: make(map[loginLimiterKey]*loginLimitEntry),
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

func ipLimiterKey(ip string) loginLimiterKey {
	h := sha256.New()
	h.Write([]byte("ip\x00"))
	var size [8]byte
	binary.BigEndian.PutUint64(size[:], uint64(len(ip)))
	h.Write(size[:])
	h.Write([]byte(ip))
	var digest [sha256.Size]byte
	copy(digest[:], h.Sum(nil))
	return loginLimiterKey{kind: loginKeyIP, digest: digest}
}

func pairLimiterKey(ip, normalizedNickname string) loginLimiterKey {
	h := sha256.New()
	h.Write([]byte("pair\x00"))
	var size [8]byte
	binary.BigEndian.PutUint64(size[:], uint64(len(ip)))
	h.Write(size[:])
	h.Write([]byte(ip))
	binary.BigEndian.PutUint64(size[:], uint64(len(normalizedNickname)))
	h.Write(size[:])
	h.Write([]byte(normalizedNickname))
	var digest [sha256.Size]byte
	copy(digest[:], h.Sum(nil))
	return loginLimiterKey{kind: loginKeyPair, digest: digest}
}

func (l *loginLimiter) specsLocked(ip, nickname string) []loginLimiterSpec {
	normalized := normalizeNickname(nickname)
	specs := make([]loginLimiterSpec, 0, 2)
	if normalized != "" {
		specs = append(specs, loginLimiterSpec{
			key:   pairLimiterKey(ip, normalized),
			limit: l.maxPair,
		})
	}
	if ip != "" {
		specs = append(specs, loginLimiterSpec{
			key:   ipLimiterKey(ip),
			limit: l.maxIP,
		})
	}
	return specs
}

func (l *loginLimiter) sweepExpiredLocked(now time.Time) {
	for key, entry := range l.entries {
		if entry.pending == 0 && !now.Before(entry.resetAt) {
			delete(l.entries, key)
		}
	}
}

func lessLimiterKey(a, b loginLimiterKey) bool {
	if a.kind != b.kind {
		return a.kind < b.kind
	}
	return bytes.Compare(a.digest[:], b.digest[:]) < 0
}

func (l *loginLimiter) evictOldestLocked(protected map[loginLimiterKey]struct{}, includeProtected bool) bool {
	hasIdle := false
	for key, entry := range l.entries {
		if !includeProtected {
			if _, ok := protected[key]; ok {
				continue
			}
		}
		if entry.pending == 0 {
			hasIdle = true
			break
		}
	}

	var chosenKey loginLimiterKey
	var chosenEntry *loginLimitEntry
	found := false
	for key, entry := range l.entries {
		if !includeProtected {
			if _, ok := protected[key]; ok {
				continue
			}
		}
		if hasIdle && entry.pending != 0 {
			continue
		}
		if !found ||
			entry.resetAt.Before(chosenEntry.resetAt) ||
			(entry.resetAt.Equal(chosenEntry.resetAt) && lessLimiterKey(key, chosenKey)) {
			chosenKey = key
			chosenEntry = entry
			found = true
		}
	}
	if !found {
		return false
	}
	delete(l.entries, chosenKey)
	return true
}

func (l *loginLimiter) ensureCapacityLocked(now time.Time, needed int, protected map[loginLimiterKey]struct{}) {
	if l.maxKeys <= 0 {
		return
	}
	l.sweepExpiredLocked(now)
	for len(l.entries)+needed > l.maxKeys && len(l.entries) > 0 {
		if l.evictOldestLocked(protected, false) {
			continue
		}
		if !l.evictOldestLocked(protected, true) {
			return
		}
	}
}

func (l *loginLimiter) snapshotLocked(key loginLimiterKey, now time.Time) loginLimiterSnapshot {
	entry, ok := l.entries[key]
	if !ok {
		return loginLimiterSnapshot{}
	}
	if now.Before(entry.resetAt) {
		return loginLimiterSnapshot{
			exists:   true,
			failures: entry.failures,
			pending:  entry.pending,
			resetAt:  entry.resetAt,
		}
	}
	if entry.pending == 0 {
		return loginLimiterSnapshot{}
	}
	return loginLimiterSnapshot{
		exists:   true,
		failures: 0,
		pending:  entry.pending,
		resetAt:  now.Add(l.window),
	}
}

func (l *loginLimiter) prepareExpiredLocked(specs []loginLimiterSpec, now time.Time) {
	for _, spec := range specs {
		entry, ok := l.entries[spec.key]
		if !ok || now.Before(entry.resetAt) {
			continue
		}
		if entry.pending == 0 {
			delete(l.entries, spec.key)
			continue
		}
		entry.failures = 0
		entry.resetAt = now.Add(l.window)
	}
}

func (l *loginLimiter) reserve(ip, nickname string) (loginReservation, time.Duration, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.sweepExpiredLocked(now)
	specs := l.specsLocked(ip, nickname)
	if len(specs) == 0 {
		return loginReservation{}, 0, false
	}
	l.prepareExpiredLocked(specs, now)

	var retry time.Duration
	blocked := false
	for _, spec := range specs {
		snap := l.snapshotLocked(spec.key, now)
		if !snap.exists || snap.failures+snap.pending < spec.limit {
			continue
		}
		remaining := snap.resetAt.Sub(now)
		if remaining > retry {
			retry = remaining
		}
		blocked = true
	}
	if blocked {
		return loginReservation{}, retry, true
	}

	protected := make(map[loginLimiterKey]struct{}, len(specs))
	missing := 0
	for _, spec := range specs {
		protected[spec.key] = struct{}{}
		if _, ok := l.entries[spec.key]; !ok {
			missing++
		}
	}
	l.ensureCapacityLocked(now, missing, protected)

	reservation := loginReservation{}
	for _, spec := range specs {
		entry, ok := l.entries[spec.key]
		if !ok {
			entry = &loginLimitEntry{resetAt: now.Add(l.window)}
			l.entries[spec.key] = entry
		}
		entry.pending++
		ref := loginLimiterRef{key: spec.key, entry: entry}
		switch spec.key.kind {
		case loginKeyIP:
			reservation.ip = ref
		case loginKeyPair:
			reservation.pair = ref
		}
	}
	return reservation, 0, false
}

func (l *loginLimiter) activeRefLocked(ref loginLimiterRef) *loginLimitEntry {
	if ref.entry == nil {
		return nil
	}
	if l.entries[ref.key] != ref.entry {
		return nil
	}
	return ref.entry
}

func (l *loginLimiter) failRefLocked(ref loginLimiterRef, now time.Time) {
	entry := l.activeRefLocked(ref)
	if entry == nil {
		return
	}
	if entry.pending > 0 {
		entry.pending--
	}
	if !now.Before(entry.resetAt) {
		entry.failures = 0
		entry.resetAt = now.Add(l.window)
	}
	entry.failures++
}

func (l *loginLimiter) fail(reservation loginReservation) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.failRefLocked(reservation.pair, now)
	l.failRefLocked(reservation.ip, now)
}

func (l *loginLimiter) releaseRefLocked(ref loginLimiterRef, now time.Time) {
	entry := l.activeRefLocked(ref)
	if entry == nil {
		return
	}
	if entry.pending > 0 {
		entry.pending--
	}
	if entry.pending == 0 && (entry.failures == 0 || !now.Before(entry.resetAt)) {
		delete(l.entries, ref.key)
	}
}

func (l *loginLimiter) release(reservation loginReservation) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.releaseRefLocked(reservation.pair, now)
	l.releaseRefLocked(reservation.ip, now)
}

func (l *loginLimiter) succeed(reservation loginReservation) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	if entry := l.activeRefLocked(reservation.ip); entry != nil {
		if entry.pending > 0 {
			entry.pending--
		}
		if entry.pending == 0 && (entry.failures == 0 || !now.Before(entry.resetAt)) {
			delete(l.entries, reservation.ip.key)
		}
	}
	if entry := l.activeRefLocked(reservation.pair); entry != nil {
		if entry.pending > 0 {
			entry.pending--
		}
		if entry.pending == 0 {
			delete(l.entries, reservation.pair.key)
		} else {
			entry.failures = 0
			entry.resetAt = now.Add(l.window)
		}
	}
}

func (l *loginLimiter) retryAfter(ip, nickname string) (time.Duration, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.sweepExpiredLocked(now)
	specs := l.specsLocked(ip, nickname)

	var retry time.Duration
	blocked := false
	for _, spec := range specs {
		snap := l.snapshotLocked(spec.key, now)
		if !snap.exists || snap.failures+snap.pending < spec.limit {
			continue
		}
		remaining := snap.resetAt.Sub(now)
		if remaining > retry {
			retry = remaining
		}
		blocked = true
	}
	if !blocked {
		return 0, false
	}
	return retry, true
}

func retryAfterSeconds(d time.Duration) int64 {
	secs := int64((d + time.Second - 1) / time.Second)
	if secs < 1 {
		return 1
	}
	return secs
}
