//go:build !ui

package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWrapHandlerWithoutUIPassesThrough(t *testing.T) {
	var gotMethod, gotPath, gotQuery, gotHeader, gotBody string
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		gotHeader = r.Header.Get("X-Test")
		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("прочитать тело запроса: %v", err)
		}
		gotBody = string(data)
		w.Header().Set("X-Response", "ok")
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte("passed"))
	})

	h := wrapHandler(inner)
	req := httptest.NewRequest(http.MethodPost, "/projects/42?tab=tasks", strings.NewReader("payload"))
	req.Header.Set("X-Test", "value")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusAccepted)
	}
	if got := rec.Header().Get("X-Response"); got != "ok" {
		t.Fatalf("X-Response = %q, ожидается ok", got)
	}
	if got := rec.Body.String(); got != "passed" {
		t.Fatalf("тело ответа = %q, ожидается passed", got)
	}
	if gotMethod != http.MethodPost {
		t.Fatalf("метод = %q, ожидается %q", gotMethod, http.MethodPost)
	}
	if gotPath != "/projects/42" {
		t.Fatalf("путь = %q, ожидается /projects/42", gotPath)
	}
	if gotQuery != "tab=tasks" {
		t.Fatalf("query = %q, ожидается tab=tasks", gotQuery)
	}
	if gotHeader != "value" {
		t.Fatalf("X-Test = %q, ожидается value", gotHeader)
	}
	if gotBody != "payload" {
		t.Fatalf("тело запроса = %q, ожидается payload", gotBody)
	}
}

type notagSpy struct {
	called         bool
	method         string
	path           string
	query          string
	headerValue    string
	body           string
	status         int
	responseHeader string
	responseBody   string
}

func (s *notagSpy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.called = true
	s.method = r.Method
	s.path = r.URL.Path
	s.query = r.URL.RawQuery
	s.headerValue = r.Header.Get("X-Test")
	data, err := io.ReadAll(r.Body)
	if err != nil {
		s.body = "read error: " + err.Error()
	} else {
		s.body = string(data)
	}
	if s.responseHeader != "" {
		w.Header().Set("X-Response", s.responseHeader)
	}
	status := s.status
	if status == 0 {
		status = http.StatusOK
	}
	w.WriteHeader(status)
	if s.responseBody != "" {
		_, _ = w.Write([]byte(s.responseBody))
	}
}

func doNotagReq(h http.Handler, method, target, body string, headers map[string][]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	for name, values := range headers {
		for _, value := range values {
			req.Header.Add(name, value)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func assertNotagSecurityHeaders(t *testing.T, rec *httptest.ResponseRecorder, wantNoStore bool) {
	t.Helper()
	want := map[string]string{
		"X-Content-Type-Options":  "nosniff",
		"X-Frame-Options":         "DENY",
		"Content-Security-Policy": "frame-ancestors 'none'",
		"Referrer-Policy":         "no-referrer",
	}
	for name, value := range want {
		if got := rec.Header().Get(name); got != value {
			t.Fatalf("заголовок %s = %q, ожидается %q", name, got, value)
		}
	}
	cacheControl := rec.Header().Get("Cache-Control")
	if wantNoStore {
		if cacheControl != "no-store" {
			t.Fatalf("Cache-Control = %q, ожидается no-store", cacheControl)
		}
	} else if cacheControl == "no-store" {
		t.Fatalf("Cache-Control = %q, не ожидается no-store", cacheControl)
	}
}

func assertNotagRejected(t *testing.T, rec *httptest.ResponseRecorder, spy *notagSpy, status int, message string) {
	t.Helper()
	if spy.called {
		t.Fatal("внутренний обработчик вызван при отказе")
	}
	if rec.Code != status {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, status)
	}
	assertNotagSecurityHeaders(t, rec, true)
	if !strings.Contains(rec.Body.String(), message) {
		t.Fatalf("тело %q не содержит %q", rec.Body.String(), message)
	}
}

func TestWrapHandlerWithoutUISecurity(t *testing.T) {
	t.Run("не-API путь проходит без проверок", func(t *testing.T) {
		spy := &notagSpy{status: http.StatusAccepted, responseHeader: "ok", responseBody: "passed"}
		h := wrapHandler(spy)
		rec := doNotagReq(h, http.MethodPost, "/projects/42?tab=tasks", "payload", map[string][]string{
			"Origin":         {"https://evil.example"},
			"Sec-Fetch-Site": {"cross-site"},
			"Content-Type":   {"text/plain"},
			"X-Test":         {"value"},
		})

		if rec.Code != http.StatusAccepted {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusAccepted)
		}
		if got := rec.Header().Get("X-Response"); got != "ok" {
			t.Fatalf("X-Response = %q, ожидается ok", got)
		}
		if got := rec.Body.String(); got != "passed" {
			t.Fatalf("тело = %q, ожидается passed", got)
		}
		if !spy.called || spy.method != http.MethodPost || spy.path != "/projects/42" || spy.query != "tab=tasks" ||
			spy.body != "payload" || spy.headerValue != "value" {
			t.Fatalf("обработчик получил method=%q path=%q query=%q body=%q X-Test=%q",
				spy.method, spy.path, spy.query, spy.body, spy.headerValue)
		}
		assertNotagSecurityHeaders(t, rec, false)
	})

	t.Run("API с плохим Origin отклоняется", func(t *testing.T) {
		spy := &notagSpy{}
		h := wrapHandler(spy)
		rec := doNotagReq(h, http.MethodPost, "/api/tasks", "{}", map[string][]string{
			"Content-Type": {"application/json"},
			"Origin":       {"https://evil.example"},
		})
		assertNotagRejected(t, rec, spy, http.StatusForbidden, "недопустимый источник запроса")
	})

	t.Run("API с телом без Content-Type отклоняется", func(t *testing.T) {
		spy := &notagSpy{}
		h := wrapHandler(spy)
		rec := doNotagReq(h, http.MethodPost, "/api/tasks", "{}", nil)
		assertNotagRejected(t, rec, spy, http.StatusUnsupportedMediaType, "требуется Content-Type application/json")
	})

	t.Run("API с валидным JSON проходит", func(t *testing.T) {
		spy := &notagSpy{status: http.StatusCreated, responseHeader: "created", responseBody: "done"}
		h := wrapHandler(spy)
		rec := doNotagReq(h, http.MethodPost, "/api/tasks", "{}", map[string][]string{
			"Content-Type": {"application/json; charset=utf-8"},
			"Origin":       {"http://example.com"},
		})

		if !spy.called || rec.Code != http.StatusCreated {
			t.Fatalf("запрос не дошел: статус %d, called=%v", rec.Code, spy.called)
		}
		if spy.body != "{}" {
			t.Fatalf("тело запроса = %q, ожидается {}", spy.body)
		}
		if got := rec.Header().Get("X-Response"); got != "created" {
			t.Fatalf("X-Response = %q, ожидается created", got)
		}
		if got := rec.Body.String(); got != "done" {
			t.Fatalf("тело ответа = %q, ожидается done", got)
		}
		assertNotagSecurityHeaders(t, rec, true)
	})

	t.Run("Sec-Fetch-Site cross-site отклоняется", func(t *testing.T) {
		spy := &notagSpy{}
		h := wrapHandler(spy)
		rec := doNotagReq(h, http.MethodPost, "/api/tasks", "{}", map[string][]string{
			"Content-Type":   {"application/json"},
			"Sec-Fetch-Site": {"cross-site"},
		})
		assertNotagRejected(t, rec, spy, http.StatusForbidden, "недопустимый источник запроса")
	})

	t.Run("Sec-Fetch-Site same-origin пропускается", func(t *testing.T) {
		spy := &notagSpy{status: http.StatusCreated}
		h := wrapHandler(spy)
		rec := doNotagReq(h, http.MethodPost, "/api/tasks", "{}", map[string][]string{
			"Content-Type":   {"application/json"},
			"Sec-Fetch-Site": {"same-origin"},
		})
		if !spy.called || rec.Code != http.StatusCreated {
			t.Fatalf("запрос не дошел: статус %d, called=%v", rec.Code, spy.called)
		}
		assertNotagSecurityHeaders(t, rec, true)
	})

	t.Run("OPTIONS проходит без проверок", func(t *testing.T) {
		spy := &notagSpy{status: http.StatusNoContent}
		h := wrapHandler(spy)
		rec := doNotagReq(h, http.MethodOptions, "/api/tasks", "payload", map[string][]string{
			"Origin": {"https://evil.example"},
		})
		if !spy.called {
			t.Fatal("OPTIONS не дошел до обработчика")
		}
		assertNotagSecurityHeaders(t, rec, true)
	})

	t.Run("GET и HEAD проходят без проверок", func(t *testing.T) {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			spy := &notagSpy{status: http.StatusNoContent}
			h := wrapHandler(spy)
			rec := doNotagReq(h, method, "/api/tasks", "payload", map[string][]string{
				"Origin":         {"https://evil.example"},
				"Sec-Fetch-Site": {"cross-site"},
				"Content-Type":   {"text/plain"},
			})
			if !spy.called {
				t.Fatalf("%s не дошел до обработчика", method)
			}
			assertNotagSecurityHeaders(t, rec, true)
		}
	})

	t.Run("небезопасные методы проверяют Origin", func(t *testing.T) {
		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
			spy := &notagSpy{}
			h := wrapHandler(spy)
			rec := doNotagReq(h, method, "/api/tasks/1", "{}", map[string][]string{
				"Content-Type": {"application/json"},
				"Origin":       {"https://evil.example"},
			})
			assertNotagRejected(t, rec, spy, http.StatusForbidden, "недопустимый источник запроса")
		}
	})
}
