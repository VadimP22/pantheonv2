package auth

import (
	"fmt"
	"sort"
	"strings"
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

func reserveOK(t *testing.T, l *loginLimiter, ip, nickname string) loginReservation {
	t.Helper()

	reservation, retry, blocked := l.reserve(ip, nickname)
	if blocked {
		t.Fatalf("reserve(%q, %q) заблокирован с retry=%v", ip, nickname, retry)
	}
	return reservation
}

func TestLoginLimiterPairThreshold(t *testing.T) {
	clock := &limiterClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	l := newLoginLimiter(5, 20, 15*time.Minute, clock.Now)
	ip := "203.0.113.5"

	for i := 0; i < 4; i++ {
		r := reserveOK(t, l, ip, "neo")
		l.fail(r)
	}
	if retry, blocked := l.retryAfter(ip, "neo"); blocked || retry != 0 {
		t.Fatalf("до порога blocked=%v retry=%v, ожидается false/0", blocked, retry)
	}

	pending := reserveOK(t, l, ip, "neo")
	if retry, blocked := l.retryAfter(ip, "neo"); !blocked || retry <= 0 {
		t.Fatalf("с pending blocked=%v retry=%v, ожидается блокировка", blocked, retry)
	}
	if _, _, blocked := l.reserve(ip, "neo"); !blocked {
		t.Fatal("pending не учтён в пороге пары")
	}
	if _, _, blocked := l.reserve(ip, "other"); blocked {
		t.Fatal("другой никнейм с того же IP ошибочно заблокирован")
	}
	if _, _, blocked := l.reserve("203.0.113.6", "neo"); blocked {
		t.Fatal("другой IP с тем же никнеймом ошибочно заблокирован")
	}

	l.fail(pending)
	if _, _, blocked := l.reserve(ip, "neo"); !blocked {
		t.Fatal("после 5 неудач пара не заблокирована")
	}
}

func TestLoginLimiterIPThreshold(t *testing.T) {
	clock := &limiterClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	l := newLoginLimiter(100, 20, 15*time.Minute, clock.Now)
	ip := "203.0.113.5"

	for i := 0; i < 20; i++ {
		r := reserveOK(t, l, ip, fmt.Sprintf("user%d", i))
		l.fail(r)
	}
	if _, blocked := l.retryAfter(ip, "fresh"); !blocked {
		t.Fatal("после 20 неудач IP не заблокирован")
	}
	if _, _, blocked := l.reserve(ip, "fresh"); !blocked {
		t.Fatal("reserve после 20 неудач IP не заблокирован")
	}
	if _, _, blocked := l.reserve("203.0.113.6", "fresh"); blocked {
		t.Fatal("другой IP ошибочно заблокирован")
	}
}

func TestLoginLimiterNormalization(t *testing.T) {
	if got := normalizeNickname(" Admin "); got != "admin" {
		t.Fatalf("normalizeNickname = %q, ожидается admin", got)
	}

	clock := &limiterClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	l := newLoginLimiter(2, 100, 15*time.Minute, clock.Now)
	ip := "198.51.100.1"

	keyA := pairLimiterKey(ip, normalizeNickname(" Admin "))
	keyB := pairLimiterKey(ip, normalizeNickname("admin"))
	if keyA != keyB {
		t.Fatal("нормализованные варианты никнейма дали разные ключи")
	}
	if keyA == pairLimiterKey("198.51.100.2", normalizeNickname("admin")) {
		t.Fatal("разные IP дали одинаковый ключ пары")
	}

	for _, nickname := range []string{" Admin ", "admin"} {
		r := reserveOK(t, l, ip, nickname)
		l.fail(r)
	}
	if _, _, blocked := l.reserve(ip, "ADMIN"); !blocked {
		t.Fatal("неудачи по разным регистрам не суммировались")
	}
	if _, _, blocked := l.reserve("198.51.100.2", "admin"); blocked {
		t.Fatal("другой IP ошибочно заблокирован из-за пары")
	}
}

func TestLoginLimiterPendingReservation(t *testing.T) {
	clock := &limiterClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	l := newLoginLimiter(2, 20, 15*time.Minute, clock.Now)
	ip := "203.0.113.10"

	r1 := reserveOK(t, l, ip, "neo")
	l.fail(r1)
	r2 := reserveOK(t, l, ip, "neo")

	if _, _, blocked := l.reserve(ip, "neo"); !blocked {
		t.Fatal("вторая pending-резервация не учтена в пороге")
	}
	l.release(r2)
	probe := reserveOK(t, l, ip, "neo")
	l.release(probe)

	r3 := reserveOK(t, l, ip, "neo")
	l.fail(r3)
	if _, _, blocked := l.reserve(ip, "neo"); !blocked {
		t.Fatal("fail не преобразовал pending в failure")
	}
}

func TestLoginLimiterSuccessResetsPairOnly(t *testing.T) {
	clock := &limiterClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	l := newLoginLimiter(2, 3, 15*time.Minute, clock.Now)
	ip := "198.51.100.1"

	r1 := reserveOK(t, l, ip, "neo")
	l.fail(r1)
	r2 := reserveOK(t, l, ip, "neo")
	l.succeed(r2)

	if _, blocked := l.retryAfter(ip, "neo"); blocked {
		t.Fatal("успешный вход не сбросил счётчик пары")
	}
	probe := reserveOK(t, l, ip, "neo")
	l.release(probe)

	r3 := reserveOK(t, l, ip, "other")
	l.fail(r3)
	r4 := reserveOK(t, l, ip, "third")
	l.fail(r4)
	if _, _, blocked := l.reserve(ip, "fourth"); !blocked {
		t.Fatal("успех ошибочно сбросил счётчик IP")
	}
}

func TestLoginLimiterSuccessKeepsOtherPending(t *testing.T) {
	clock := &limiterClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	l := newLoginLimiter(2, 20, 15*time.Minute, clock.Now)
	ip := "198.51.100.9"

	r1 := reserveOK(t, l, ip, "neo")
	r2 := reserveOK(t, l, ip, "neo")
	l.succeed(r1)

	if _, blocked := l.retryAfter(ip, "neo"); blocked {
		t.Fatal("успех не сбросил failures пары")
	}
	r3 := reserveOK(t, l, ip, "neo")
	if _, _, blocked := l.reserve(ip, "neo"); !blocked {
		t.Fatal("pending другой параллельной попытки не учтён после успеха")
	}
	l.release(r2)
	l.release(r3)
}

func TestLoginLimiterWindowExpiry(t *testing.T) {
	base := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	clock := &limiterClock{now: base}
	l := newLoginLimiter(2, 20, 15*time.Minute, clock.Now)
	ip := "203.0.113.20"

	for i := 0; i < 2; i++ {
		r := reserveOK(t, l, ip, "neo")
		l.fail(r)
	}
	if _, blocked := l.retryAfter(ip, "neo"); !blocked {
		t.Fatal("ожидалась блокировка до истечения окна")
	}

	clock.now = base.Add(15 * time.Minute)
	if _, blocked := l.retryAfter(ip, "neo"); blocked {
		t.Fatal("после истечения окна пара осталась заблокирована")
	}
	if len(l.entries) != 0 {
		t.Fatalf("записей после sweep = %d, ожидается 0", len(l.entries))
	}
}

func TestLoginLimiterExpiredPending(t *testing.T) {
	base := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	clock := &limiterClock{now: base}
	l := newLoginLimiter(1, 20, 15*time.Minute, clock.Now)
	ip := "203.0.113.21"

	r := reserveOK(t, l, ip, "neo")
	clock.now = base.Add(15 * time.Minute)

	retry, blocked := l.retryAfter(ip, "neo")
	if !blocked {
		t.Fatal("истёкшая pending-резервация не учтена retryAfter")
	}
	if retry != 15*time.Minute {
		t.Fatalf("retry = %v, ожидается 15m", retry)
	}
	if len(l.entries) != 2 {
		t.Fatalf("записей с pending = %d, ожидается 2", len(l.entries))
	}
	if _, _, blocked := l.reserve(ip, "neo"); !blocked {
		t.Fatal("reserve не согласован с retryAfter для истёкшего pending")
	}
	l.release(r)
	if len(l.entries) != 0 {
		t.Fatalf("после release записей = %d, ожидается 0", len(l.entries))
	}
}

func TestLoginLimiterExpiredPendingResetsFailures(t *testing.T) {
	base := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	clock := &limiterClock{now: base}
	l := newLoginLimiter(2, 20, 15*time.Minute, clock.Now)
	ip := "203.0.113.22"

	r1 := reserveOK(t, l, ip, "neo")
	l.fail(r1)
	r2 := reserveOK(t, l, ip, "neo")
	clock.now = base.Add(15 * time.Minute)

	if _, blocked := l.retryAfter(ip, "neo"); blocked {
		t.Fatal("истёкшие failures не сброшены при сохранении pending")
	}
	r3 := reserveOK(t, l, ip, "neo")
	if _, _, blocked := l.reserve(ip, "neo"); !blocked {
		t.Fatal("pending после нового окна не учтён")
	}
	l.release(r2)
	l.release(r3)
}

func TestLoginLimiterRetryAfterUsesMax(t *testing.T) {
	base := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	clock := &limiterClock{now: base}
	l := newLoginLimiter(1, 1, 15*time.Minute, clock.Now)
	ip := "203.0.113.30"

	l.entries[ipLimiterKey(ip)] = &loginLimitEntry{failures: 1, resetAt: base.Add(15 * time.Minute)}
	l.entries[pairLimiterKey(ip, "neo")] = &loginLimitEntry{failures: 1, resetAt: base.Add(20 * time.Minute)}

	retry, blocked := l.retryAfter(ip, "neo")
	if !blocked {
		t.Fatal("ожидалась блокировка обоих бакетов")
	}
	if retry != 20*time.Minute {
		t.Fatalf("retry = %v, ожидается 20m", retry)
	}
}

func TestLoginLimiterManyKeysBounded(t *testing.T) {
	clock := &limiterClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	l := newLoginLimiter(100, 100, 15*time.Minute, clock.Now)
	l.maxKeys = 4

	allKeys := make([]loginLimiterKey, 0, 6)
	for i := 0; i < 6; i++ {
		nickname := fmt.Sprintf("n%d", i)
		r := reserveOK(t, l, "", nickname)
		l.fail(r)
		allKeys = append(allKeys, pairLimiterKey("", normalizeNickname(nickname)))
		if len(l.entries) > l.maxKeys {
			t.Fatalf("после вставки %d размер карты = %d, ожидается не больше %d", i, len(l.entries), l.maxKeys)
		}
	}

	sort.Slice(allKeys, func(i, j int) bool {
		return lessLimiterKey(allKeys[i], allKeys[j])
	})
	for _, evicted := range allKeys[:2] {
		if _, ok := l.entries[evicted]; ok {
			t.Fatal("запись не вытеснена по детерминированному правилу")
		}
	}
	for _, kept := range allKeys[2:] {
		if _, ok := l.entries[kept]; !ok {
			t.Fatal("запись отсутствует в карте")
		}
	}
}

func TestLoginLimiterProtectsReservationKeysOnEviction(t *testing.T) {
	clock := &limiterClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	l := newLoginLimiter(100, 100, 15*time.Minute, clock.Now)
	l.maxKeys = 2

	r1 := reserveOK(t, l, "203.0.113.40", "first")
	l.fail(r1)
	if len(l.entries) != 2 {
		t.Fatalf("размер карты = %d, ожидается 2", len(l.entries))
	}

	r2 := reserveOK(t, l, "203.0.113.41", "second")
	if len(l.entries) != 2 {
		t.Fatalf("размер карты после резервации = %d, ожидается 2", len(l.entries))
	}
	if _, ok := l.entries[pairLimiterKey("203.0.113.41", "second")]; !ok {
		t.Fatal("pair-ключ текущей резервации вытеснен")
	}
	if _, ok := l.entries[ipLimiterKey("203.0.113.41")]; !ok {
		t.Fatal("IP-ключ текущей резервации вытеснен")
	}
	l.release(r2)
}

func TestLoginLimiterHashesLargeNickname(t *testing.T) {
	clock := &limiterClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	l := newLoginLimiter(1, 20, 15*time.Minute, clock.Now)
	ip := "203.0.113.77"
	huge := strings.Repeat("я", 5000)

	r := reserveOK(t, l, ip, huge)
	l.fail(r)

	if len(l.entries) != 2 {
		t.Fatalf("размер карты = %d, ожидается 2", len(l.entries))
	}
	pairKey := pairLimiterKey(ip, normalizeNickname(huge))
	ipKey := ipLimiterKey(ip)
	pairEntry, ok := l.entries[pairKey]
	if !ok || pairEntry.failures != 1 {
		t.Fatalf("pair-запись по хешированному ключу: entry=%+v ok=%v", pairEntry, ok)
	}
	ipEntry, ok := l.entries[ipKey]
	if !ok || ipEntry.failures != 1 {
		t.Fatalf("IP-запись по хешированному ключу: entry=%+v ok=%v", ipEntry, ok)
	}
	for key := range l.entries {
		rendered := fmt.Sprintf("%v", key)
		if strings.Contains(rendered, "я") {
			t.Fatalf("в ключе лимитера остался сырой никнейм: %q", rendered)
		}
	}
	if _, _, blocked := l.reserve(ip, huge); !blocked {
		t.Fatal("после неудачи с длинным никнеймом пара не заблокирована")
	}
	if _, blocked := l.retryAfter(ip, huge); !blocked {
		t.Fatal("retryAfter не согласован с reserve для длинного никнейма")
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
			r, _, blocked := l.reserve(ip, nickname)
			if blocked {
				return
			}
			l.retryAfter(ip, nickname)
			switch i % 3 {
			case 0:
				l.fail(r)
			case 1:
				l.release(r)
			default:
				l.succeed(r)
			}
			l.retryAfter(ip, nickname)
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
