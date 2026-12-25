package auth

import (
	"fmt"
	"testing"
	"time"
)

var (
	benchAuthLimiterRetrySink   time.Duration
	benchAuthLimiterBlockedSink bool
	benchAuthLimiterEntriesSink int
)

func benchAuthLimiterBaseNow() time.Time {
	return time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
}

func benchAuthLimiterFixedClock(now time.Time) func() time.Time {
	return func() time.Time {
		return now
	}
}

func benchAuthLimiterFillMap(b *testing.B, l *loginLimiter, baseNow time.Time, pairFailures int) {
	b.Helper()

	const ip = "192.0.2.1"
	for i := 0; i < 510; i++ {
		key := pairLimiterKey(ip, normalizeNickname(fmt.Sprintf("bg-%d", i)))
		l.entries[key] = &loginLimitEntry{
			failures: 1,
			resetAt:  baseNow.Add(loginWindow + time.Duration(i)*time.Second),
		}
	}
	l.entries[ipLimiterKey(ip)] = &loginLimitEntry{
		failures: 1,
		resetAt:  baseNow.Add(loginWindow),
	}
	l.entries[pairLimiterKey(ip, normalizeNickname("admin"))] = &loginLimitEntry{
		failures: pairFailures,
		resetAt:  baseNow.Add(loginWindow),
	}
	if len(l.entries) != 512 {
		b.Fatalf("записей лимитера = %d, ожидается 512", len(l.entries))
	}
}

func benchAuthLimiterFillCapacity(b *testing.B, l *loginLimiter, baseNow time.Time) {
	b.Helper()

	if l.maxKeys != loginLimiterMaxKeys {
		b.Fatalf("maxKeys = %d, ожидается %d", l.maxKeys, loginLimiterMaxKeys)
	}
	const ip = "192.0.2.1"
	l.entries[ipLimiterKey(ip)] = &loginLimitEntry{
		failures: 1,
		resetAt:  baseNow.Add(2 * loginWindow),
	}
	for i := 0; i < loginLimiterMaxKeys-1; i++ {
		key := pairLimiterKey(ip, normalizeNickname(fmt.Sprintf("bg-%d", i)))
		l.entries[key] = &loginLimitEntry{
			failures: 1,
			resetAt:  baseNow.Add(time.Duration(i+1) * time.Second),
		}
	}
	if len(l.entries) != loginLimiterMaxKeys {
		b.Fatalf("записей лимитера = %d, ожидается %d", len(l.entries), loginLimiterMaxKeys)
	}
}

func BenchmarkAuthLimiterReserveRelease(b *testing.B) {
	baseNow := benchAuthLimiterBaseNow()
	l := newLoginLimiter(loginMaxPair, loginMaxIP, loginWindow, benchAuthLimiterFixedClock(baseNow))
	benchAuthLimiterFillMap(b, l, baseNow, 1)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		reservation, retry, blocked := l.reserve("192.0.2.1", "admin")
		if blocked || retry != 0 {
			b.Fatalf("reserve = (%v, %v), ожидается (0, false)", retry, blocked)
		}
		l.release(reservation)
		if len(l.entries) != 512 {
			b.Fatalf("записей лимитера = %d, ожидается 512", len(l.entries))
		}
		benchAuthLimiterEntriesSink = len(l.entries)
	}
}

func BenchmarkAuthLimiterRetryAfter(b *testing.B) {
	b.Run("разрешено", func(b *testing.B) {
		baseNow := benchAuthLimiterBaseNow()
		l := newLoginLimiter(loginMaxPair, loginMaxIP, loginWindow, benchAuthLimiterFixedClock(baseNow))
		benchAuthLimiterFillMap(b, l, baseNow, 1)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			retry, blocked := l.retryAfter("192.0.2.1", "admin")
			if blocked || retry != 0 {
				b.Fatalf("retryAfter = (%v, %v), ожидается (0, false)", retry, blocked)
			}
			benchAuthLimiterRetrySink = retry
			benchAuthLimiterBlockedSink = blocked
		}
	})

	b.Run("заблокировано", func(b *testing.B) {
		baseNow := benchAuthLimiterBaseNow()
		l := newLoginLimiter(loginMaxPair, loginMaxIP, loginWindow, benchAuthLimiterFixedClock(baseNow))
		benchAuthLimiterFillMap(b, l, baseNow, loginMaxPair)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			retry, blocked := l.retryAfter("192.0.2.1", "admin")
			if !blocked || retry <= 0 {
				b.Fatalf("retryAfter = (%v, %v), ожидается блокировка", retry, blocked)
			}
			benchAuthLimiterRetrySink = retry
			benchAuthLimiterBlockedSink = blocked
		}
	})
}

func BenchmarkAuthLimiterEviction(b *testing.B) {
	baseNow := benchAuthLimiterBaseNow()
	l := newLoginLimiter(loginMaxPair, loginMaxIP, loginWindow, benchAuthLimiterFixedClock(baseNow))
	benchAuthLimiterFillCapacity(b, l, baseNow)
	nicknames := make([]string, b.N)
	ips := make([]string, b.N)
	for i := 0; i < b.N; i++ {
		nicknames[i] = fmt.Sprintf("evict-%d", i+1)
		ips[i] = fmt.Sprintf("192.0.2.%d", i+2)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		reservation, retry, blocked := l.reserve(ips[i], nicknames[i])
		if blocked || retry != 0 {
			b.Fatalf("reserve = (%v, %v), ожидается (0, false)", retry, blocked)
		}
		l.fail(reservation)
		if len(l.entries) != loginLimiterMaxKeys {
			b.Fatalf("записей лимитера = %d, ожидается %d", len(l.entries), loginLimiterMaxKeys)
		}
		benchAuthLimiterEntriesSink = len(l.entries)
	}
}
