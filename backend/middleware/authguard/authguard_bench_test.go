package authguard

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"backend/lib"
	model "backend/model/auth"
)

var benchAuthGuardResponseSink *httptest.ResponseRecorder

type benchAuthGuardChecker struct {
	user model.User
	err  error
}

func (c benchAuthGuardChecker) Me(string) (model.User, error) {
	if c.err != nil {
		return model.User{}, c.err
	}
	return c.user, nil
}

func benchAuthGuardNewRequest(b *testing.B, method, target, cookieValue string) *http.Request {
	b.Helper()

	req := httptest.NewRequest(method, target, nil)
	if cookieValue != "" {
		req.AddCookie(&http.Cookie{Name: lib.SessionCookieName, Value: cookieValue})
	}
	return req
}

func benchAuthGuardNewHandler(b *testing.B, checker SessionChecker) http.Handler {
	b.Helper()

	return New(checker)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
}

func BenchmarkAuthGuardProtectedAuthorized(b *testing.B) {
	handler := benchAuthGuardNewHandler(b, benchAuthGuardChecker{
		user: model.User{ID: 1, Nickname: "neo"},
	})
	req := benchAuthGuardNewRequest(b, http.MethodGet, "/api/tasks", "valid-token")

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		benchAuthGuardResponseSink = rec
	}
}

func BenchmarkAuthGuardProtectedUnauthorized(b *testing.B) {
	cases := []struct {
		name   string
		cookie string
	}{
		{name: "без cookie", cookie: ""},
		{name: "невалидная cookie", cookie: "bad-token"},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			handler := benchAuthGuardNewHandler(b, benchAuthGuardChecker{err: errUnauthorized})
			req := benchAuthGuardNewRequest(b, http.MethodGet, "/api/tasks", tc.cookie)

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)
				if rec.Code != http.StatusUnauthorized {
					b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusUnauthorized)
				}
				benchAuthGuardResponseSink = rec
			}
		})
	}
}

func BenchmarkAuthGuardPublicRoutes(b *testing.B) {
	cases := []struct {
		name   string
		method string
		target string
	}{
		{name: "вход", method: http.MethodPost, target: "/api/auth/login"},
		{name: "выход", method: http.MethodPost, target: "/api/auth/logout"},
		{name: "проверка сессии", method: http.MethodGet, target: "/api/auth/me"},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			handler := benchAuthGuardNewHandler(b, benchAuthGuardChecker{err: errUnauthorized})
			req := benchAuthGuardNewRequest(b, tc.method, tc.target, "")

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)
				if rec.Code != http.StatusOK {
					b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
				}
				benchAuthGuardResponseSink = rec
			}
		})
	}
}

func BenchmarkAuthGuardOptionsBypass(b *testing.B) {
	handler := benchAuthGuardNewHandler(b, benchAuthGuardChecker{err: errUnauthorized})
	req := benchAuthGuardNewRequest(b, http.MethodOptions, "/api/tasks", "")

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		benchAuthGuardResponseSink = rec
	}
}

func BenchmarkAuthGuardNonAPIBypass(b *testing.B) {
	handler := benchAuthGuardNewHandler(b, benchAuthGuardChecker{err: errUnauthorized})
	req := benchAuthGuardNewRequest(b, http.MethodGet, "/healthz", "")

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		benchAuthGuardResponseSink = rec
	}
}
