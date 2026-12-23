package auth

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

type limiterClock struct {
	now time.Time
}

func (c *limiterClock) Now() time.Time {
	return c.now
}

func TestLoginLimiterNicknameThreshold(t *testing.T) {
	clock := &limiterClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	l := newLoginLimiter(5, 20, 15*time.Minute, clock.Now)

	for i := 0; i < 4; i++ {
		l.recordFailure("", "neo")
	}
	if retry, blocked := l.retryAfter("", "neo"); blocked || retry != 0 {
		t.Fatalf("до порога blocked=%v retry=%v, ожидается false/0", blocked, retry)
	}

	l.recordFailure("", "neo")
	retry, blocked := l.retryAfter("", "neo")
	if !blocked {
		t.Fatal("после 5 неудач никнейм neo не заблокирован")
	}
	if retry <= 0 || retry > 15*time.Minute {
		t.Fatalf("retry = %v, ожидается в пределах окна", retry)
	}
	if _, blocked := l.retryAfter("", "trinity"); blocked {
		t.Fatal("другой никнейм ошибочно заблокирован")
	}
}

func TestLoginLimiterIPThreshold(t *testing.T) {
	clock := &limiterClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	l := newLoginLimiter(100, 20, 15*time.Minute, clock.Now)

	for i := 0; i < 20; i++ {
		l.recordFailure("203.0.113.5", fmt.Sprintf("user%d", i))
	}
	if _, blocked := l.retryAfter("203.0.113.5", "fresh"); !blocked {
		t.Fatal("после 20 неудач IP не заблокирован")
	}
	if _, blocked := l.retryAfter("203.0.113.6", "fresh"); blocked {
		t.Fatal("другой IP ошибочно заблокирован")
	}
}

func TestLoginLimiterNormalization(t *testing.T) {
	if got := normalizeNickname(" Admin "); got != "admin" {
		t.Fatalf("normalizeNickname = %q, ожидается admin", got)
	}

	clock := &limiterClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	l := newLoginLimiter(5, 20, 15*time.Minute, clock.Now)

	for _, nickname := range []string{" Admin ", "admin", "ADMIN", "  aDmIn  "} {
		l.recordFailure("", normalizeNickname(nickname))
	}
	if _, blocked := l.retryAfter("", "admin"); blocked {
		t.Fatal("4 неудачи ошибочно заблокировали никнейм")
	}
	l.recordFailure("", normalizeNickname(" adMin"))
	if _, blocked := l.retryAfter("", "admin"); !blocked {
		t.Fatal("неудачи по разным регистрам не суммировались")
	}
}

func TestLoginLimiterSuccessResetsNicknameOnly(t *testing.T) {
	clock := &limiterClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	l := newLoginLimiter(2, 2, 15*time.Minute, clock.Now)

	l.recordFailure("198.51.100.1", "neo")
	l.recordFailure("198.51.100.1", "neo")
	l.resetNickname("neo")

	if _, blocked := l.retryAfter("198.51.100.2", "neo"); blocked {
		t.Fatal("успешный вход не сбросил счётчик никнейма")
	}
	if _, blocked := l.retryAfter("198.51.100.1", "other"); !blocked {
		t.Fatal("сброс никнейма ошибочно сбросил счётчик IP")
	}
}

func TestLoginLimiterWindowExpiry(t *testing.T) {
	clock := &limiterClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	l := newLoginLimiter(2, 20, 15*time.Minute, clock.Now)

	l.recordFailure("", "neo")
	l.recordFailure("", "neo")
	if _, blocked := l.retryAfter("", "neo"); !blocked {
		t.Fatal("ожидалась блокировка до истечения окна")
	}

	clock.now = clock.now.Add(15 * time.Minute)
	if _, blocked := l.retryAfter("", "neo"); blocked {
		t.Fatal("после истечения окна никнейм остался заблокирован")
	}
	if len(l.entries) != 0 {
		t.Fatalf("записей после sweep = %d, ожидается 0", len(l.entries))
	}
}

func TestLoginLimiterManyKeysBounded(t *testing.T) {
	clock := &limiterClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	l := newLoginLimiter(100, 100, 15*time.Minute, clock.Now)
	l.maxKeys = 4

	for i := 0; i < 6; i++ {
		l.recordFailure("", fmt.Sprintf("n%d", i))
		if len(l.entries) > l.maxKeys {
			t.Fatalf("после вставки %d размер карты = %d, ожидается не больше %d", i, len(l.entries), l.maxKeys)
		}
	}

	for _, evicted := range []string{"n0", "n1"} {
		if _, ok := l.entries[loginLimiterKey{value: evicted}]; ok {
			t.Fatalf("запись %q не вытеснена по детерминированному правилу", evicted)
		}
	}
	for _, kept := range []string{"n2", "n3", "n4", "n5"} {
		if _, ok := l.entries[loginLimiterKey{value: kept}]; !ok {
			t.Fatalf("запись %q отсутствует в карте", kept)
		}
	}
}

func TestLoginLimiterConcurrent(t *testing.T) {
	clock := &limiterClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	l := newLoginLimiter(5, 20, 15*time.Minute, clock.Now)
	l.maxKeys = 8

	const workers = 16
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			nickname := fmt.Sprintf("u%d", i)
			ip := fmt.Sprintf("10.0.0.%d", i)
			l.retryAfter(ip, nickname)
			l.recordFailure(ip, nickname)
			l.retryAfter(ip, nickname)
			l.resetNickname(nickname)
			l.recordFailure(ip, nickname)
		}(i)
	}
	wg.Wait()

	if len(l.entries) > l.maxKeys {
		t.Fatalf("размер карты = %d, ожидается не больше %d", len(l.entries), l.maxKeys)
	}
}

func TestRetryAfterSeconds(t *testing.T) {
	tests := []struct {
		name string
		in   time.Duration
		want int64
	}{
		{"ноль", 0, 1},
		{"наносекунда", time.Nanosecond, 1},
		{"секунда", time.Second, 1},
		{"секунда с хвостом", time.Second + time.Nanosecond, 2},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := retryAfterSeconds(tc.in); got != tc.want {
				t.Fatalf("retryAfterSeconds(%v) = %d, ожидается %d", tc.in, got, tc.want)
			}
		})
	}
}
