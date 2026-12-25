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

func benchAuthLimiterFillMap(b *testing.B, l *loginLimiter, baseNow time.Time, nicknameFailures int) {
	b.Helper()

	for i := 0; i < 510; i++ {
		l.entries[loginLimiterKey{value: fmt.Sprintf("bg-%d", i)}] = loginLimitEntry{
			failures: 1,
			resetAt:  baseNow.Add(loginWindow + time.Duration(i)*time.Second),
		}
	}
	l.entries[loginLimiterKey{ip: true, value: "192.0.2.1"}] = loginLimitEntry{
		failures: 1,
		resetAt:  baseNow.Add(loginWindow),
	}
	l.entries[loginLimiterKey{value: "admin"}] = loginLimitEntry{
		failures: nicknameFailures,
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
	l.entries[loginLimiterKey{ip: true, value: "192.0.2.1"}] = loginLimitEntry{
		failures: 1,
		resetAt:  baseNow.Add(2 * loginWindow),
	}
	for i := 0; i < 4095; i++ {
		l.entries[loginLimiterKey{value: fmt.Sprintf("bg-%d", i)}] = loginLimitEntry{
			failures: 1,
			resetAt:  baseNow.Add(time.Duration(i+1) * time.Second),
		}
	}
	if len(l.entries) != loginLimiterMaxKeys {
		b.Fatalf("записей лимитера = %d, ожидается %d", len(l.entries), loginLimiterMaxKeys)
	}
}

func BenchmarkAuthLimiterRecordFailure(b *testing.B) {
	baseNow := benchAuthLimiterBaseNow()
	l := newLoginLimiter(5, 20, loginWindow, benchAuthLimiterFixedClock(baseNow))
	benchAuthLimiterFillMap(b, l, baseNow, 1)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		l.recordFailure("192.0.2.1", "admin")
		if len(l.entries) != 512 {
			b.Fatalf("записей лимитера = %d, ожидается 512", len(l.entries))
		}
		benchAuthLimiterEntriesSink = len(l.entries)
	}
}

func BenchmarkAuthLimiterRetryAfter(b *testing.B) {
	b.Run("разрешено", func(b *testing.B) {
		baseNow := benchAuthLimiterBaseNow()
		l := newLoginLimiter(5, 20, loginWindow, benchAuthLimiterFixedClock(baseNow))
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
		l := newLoginLimiter(5, 20, loginWindow, benchAuthLimiterFixedClock(baseNow))
		benchAuthLimiterFillMap(b, l, baseNow, 5)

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
	l := newLoginLimiter(5, 20, loginWindow, benchAuthLimiterFixedClock(baseNow))
	benchAuthLimiterFillCapacity(b, l, baseNow)
	nicknames := make([]string, b.N)
	for i := 0; i < b.N; i++ {
		nicknames[i] = fmt.Sprintf("evict-%d", i+1)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		l.recordFailure("192.0.2.1", nicknames[i])
		if len(l.entries) != loginLimiterMaxKeys {
			b.Fatalf("записей лимитера = %d, ожидается %d", len(l.entries), loginLimiterMaxKeys)
		}
		benchAuthLimiterEntriesSink = len(l.entries)
	}
}
