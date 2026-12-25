package security

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type spyHandler struct {
	called           bool
	method           string
	path             string
	query            string
	body             string
	readErr          error
	cacheControlSeen string
	securitySeen     map[string]string
	status           int
	responseHeaders  map[string]string
	responseBody     string
}

func (s *spyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.called = true
	s.method = r.Method
	s.path = r.URL.Path
	s.query = r.URL.RawQuery
	s.cacheControlSeen = w.Header().Get("Cache-Control")
	s.securitySeen = map[string]string{
		"X-Content-Type-Options":  w.Header().Get("X-Content-Type-Options"),
		"X-Frame-Options":         w.Header().Get("X-Frame-Options"),
		"Content-Security-Policy": w.Header().Get("Content-Security-Policy"),
		"Referrer-Policy":         w.Header().Get("Referrer-Policy"),
	}
	if r.Body != nil {
		data, err := io.ReadAll(r.Body)
		s.body = string(data)
		s.readErr = err
	}
	for name, value := range s.responseHeaders {
		w.Header().Set(name, value)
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

func assertSecurityHeaders(t *testing.T, rec *httptest.ResponseRecorder, wantNoStore bool) {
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
		t.Fatalf("Cache-Control = %q, не ожидается no-store для не-API пути", cacheControl)
	}
}

func assertErrorResponse(t *testing.T, rec *httptest.ResponseRecorder, spy *spyHandler, status int, message string) {
	t.Helper()
	if spy.called {
		t.Fatal("внутренний обработчик вызван при отказе")
	}
	if rec.Code != status {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, status)
	}
	assertSecurityHeaders(t, rec, true)
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
		t.Fatalf("Content-Type = %q, ожидается JSON", got)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("тело не JSON: %v (%q)", err, rec.Body.String())
	}
	if body["error"] != message {
		t.Fatalf("error = %q, ожидается %q", body["error"], message)
	}
}

func TestSecurityHeadersAllResponses(t *testing.T) {
	t.Run("успешный API ответ получает заголовки и no-store", func(t *testing.T) {
		spy := &spyHandler{status: http.StatusCreated, responseHeaders: map[string]string{"X-Response": "ok"}, responseBody: "created"}
		h := New(spy)
		req := httptest.NewRequest(http.MethodGet, "/api/tasks", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusCreated)
		}
		if got := rec.Header().Get("X-Response"); got != "ok" {
			t.Fatalf("X-Response = %q, ожидается ok", got)
		}
		if got := rec.Body.String(); got != "created" {
			t.Fatalf("тело = %q, ожидается created", got)
		}
		assertSecurityHeaders(t, rec, true)
		if spy.cacheControlSeen != "no-store" {
			t.Fatalf("внутренний обработчик увидел Cache-Control %q, ожидается no-store", spy.cacheControlSeen)
		}
		for name, value := range spy.securitySeen {
			if value == "" {
				t.Fatalf("внутренний обработчик не увидел заголовок %s", name)
			}
		}
	})

	t.Run("не-API сохраняет immutable Cache-Control", func(t *testing.T) {
		const cacheControl = "public, max-age=31536000, immutable"
		spy := &spyHandler{responseHeaders: map[string]string{"Cache-Control": cacheControl}}
		h := New(spy)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/assets/app.js", nil))

		assertSecurityHeaders(t, rec, false)
		if got := rec.Header().Get("Cache-Control"); got != cacheControl {
			t.Fatalf("Cache-Control = %q, ожидается %q", got, cacheControl)
		}
		if spy.cacheControlSeen != "" {
			t.Fatalf("security выставил Cache-Control %q до не-API обработчика", spy.cacheControlSeen)
		}
	})

	t.Run("не-API сохраняет no-cache", func(t *testing.T) {
		spy := &spyHandler{responseHeaders: map[string]string{"Cache-Control": "no-cache"}}
		h := New(spy)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

		assertSecurityHeaders(t, rec, false)
		if got := rec.Header().Get("Cache-Control"); got != "no-cache" {
			t.Fatalf("Cache-Control = %q, ожидается no-cache", got)
		}
	})

	t.Run("OPTIONS получает заголовки и no-store", func(t *testing.T) {
		spy := &spyHandler{}
		h := New(spy)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodOptions, "/api/tasks", nil))

		if !spy.called {
			t.Fatal("OPTIONS не дошел до обработчика")
		}
		assertSecurityHeaders(t, rec, true)
	})
}

func TestSecurityNonAPIPassThrough(t *testing.T) {
	spy := &spyHandler{
		status:          http.StatusAccepted,
		responseHeaders: map[string]string{"X-Response": "ok"},
		responseBody:    "passed",
	}
	h := New(spy)
	req := httptest.NewRequest(http.MethodPost, "/projects/42?tab=tasks", strings.NewReader("payload"))
	req.Header.Set("Origin", "https://evil.example")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	req.Header.Set("Content-Type", "text/plain")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusAccepted)
	}
	if got := rec.Header().Get("X-Response"); got != "ok" {
		t.Fatalf("X-Response = %q, ожидается ok", got)
	}
	if got := rec.Body.String(); got != "passed" {
		t.Fatalf("тело = %q, ожидается passed", got)
	}
	if !spy.called || spy.method != http.MethodPost || spy.path != "/projects/42" || spy.query != "tab=tasks" || spy.body != "payload" {
		t.Fatalf("внутренний обработчик получил method=%q path=%q query=%q body=%q", spy.method, spy.path, spy.query, spy.body)
	}
	assertSecurityHeaders(t, rec, false)
	if spy.cacheControlSeen != "" {
		t.Fatalf("Cache-Control на не-API = %q, ожидается пусто", spy.cacheControlSeen)
	}
}

func TestSecurityOptionsBypass(t *testing.T) {
	spy := &spyHandler{}
	h := New(spy)
	req := httptest.NewRequest(http.MethodOptions, "/api/tasks", strings.NewReader("payload"))
	req.Header.Set("Origin", "https://evil.example")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if !spy.called {
		t.Fatal("OPTIONS /api не дошел до обработчика")
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
	}
	assertSecurityHeaders(t, rec, true)
}

func TestSecuritySafeMethodsBypass(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		t.Run("безопасный метод "+method, func(t *testing.T) {
			spy := &spyHandler{}
			h := New(spy)
			req := httptest.NewRequest(method, "/api/tasks", strings.NewReader("payload"))
			req.Header.Set("Origin", "https://evil.example")
			req.Header.Set("Sec-Fetch-Site", "cross-site")
			req.Header.Set("Content-Type", "text/plain")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if !spy.called {
				t.Fatalf("%s /api не дошел до обработчика", method)
			}
			if spy.body != "payload" {
				t.Fatalf("тело = %q, ожидается payload", spy.body)
			}
			assertSecurityHeaders(t, rec, true)
		})
	}
}

func TestSecurityOriginValidation(t *testing.T) {
	tests := []struct {
		name      string
		host      string
		origins   []string
		fetchSite []string
		wantAllow bool
	}{
		{name: "http без порта", host: "example.com", origins: []string{"http://example.com"}, wantAllow: true},
		{name: "http верхняя граница порта", host: "example.com:65535", origins: []string{"http://example.com:65535"}, wantAllow: true},
		{name: "http порт 80 в Origin", host: "example.com", origins: []string{"http://example.com:80"}, wantAllow: true},
		{name: "http порт 80 в Host", host: "example.com:80", origins: []string{"http://example.com"}, wantAllow: true},
		{name: "http оба порта 80", host: "example.com:80", origins: []string{"http://example.com:80"}, wantAllow: true},
		{name: "https без порта", host: "example.com", origins: []string{"https://example.com"}, wantAllow: true},
		{name: "https порт 443 в Origin", host: "example.com", origins: []string{"https://example.com:443"}, wantAllow: true},
		{name: "https порт 443 в Host", host: "example.com:443", origins: []string{"https://example.com"}, wantAllow: true},
		{name: "https оба порта 443", host: "example.com:443", origins: []string{"https://example.com:443"}, wantAllow: true},
		{name: "регистр хоста и схемы", host: "EXAMPLE.COM", origins: []string{"HTTPS://Example.Com"}, wantAllow: true},
		{name: "OWS вокруг Origin", host: "example.com", origins: []string{"  http://example.com\t"}, wantAllow: true},
		{name: "IPv6 без порта", host: "[::1]", origins: []string{"http://[::1]"}, wantAllow: true},
		{name: "IPv6 с портом", host: "[::1]:8080", origins: []string{"http://[::1]:8080"}, wantAllow: true},
		{name: "чужой хост", host: "example.com", origins: []string{"https://evil.example"}, wantAllow: false},
		{name: "нестандартный порт Origin при Host без порта", host: "example.com", origins: []string{"https://example.com:8443"}, wantAllow: false},
		{name: "несовпадение портов", host: "example.com:80", origins: []string{"https://example.com:443"}, wantAllow: false},
		{name: "http Origin при Host 443", host: "example.com:443", origins: []string{"http://example.com"}, wantAllow: false},
		{name: "https порт 80 в Origin при Host без порта", host: "example.com", origins: []string{"https://example.com:80"}, wantAllow: false},
		{name: "IPv6 несовпадение портов", host: "[::1]:8080", origins: []string{"http://[::1]:8081"}, wantAllow: false},
		{name: "IPv6 необрамленный Host", host: "::1", origins: []string{"http://[::1]"}, wantAllow: false},
		{name: "null", host: "example.com", origins: []string{"null"}, wantAllow: false},
		{name: "NULL", host: "example.com", origins: []string{"NULL"}, wantAllow: false},
		{name: "пустой Origin", host: "example.com", origins: []string{""}, wantAllow: false},
		{name: "пробельный Origin", host: "example.com", origins: []string{"   "}, wantAllow: false},
		{name: "несколько Origin", host: "example.com", origins: []string{"http://example.com", "http://example.com"}, wantAllow: false},
		{name: "битый URL", host: "example.com", origins: []string{"://bad"}, wantAllow: false},
		{name: "некорректный порт URL", host: "example.com", origins: []string{"http://example.com:abc"}, wantAllow: false},
		{name: "trailing colon в Origin", host: "example.com", origins: []string{"http://example.com:"}, wantAllow: false},
		{name: "ftp схема", host: "example.com", origins: []string{"ftp://example.com"}, wantAllow: false},
		{name: "file схема", host: "example.com", origins: []string{"file://example.com"}, wantAllow: false},
		{name: "data opaque", host: "example.com", origins: []string{"data:text/html,hi"}, wantAllow: false},
		{name: "mailto opaque", host: "example.com", origins: []string{"mailto:a@b"}, wantAllow: false},
		{name: "http opaque", host: "example.com", origins: []string{"http:example.com"}, wantAllow: false},
		{name: "пустой хост", host: "example.com", origins: []string{"http://"}, wantAllow: false},
		{name: "путь в Origin", host: "example.com", origins: []string{"http://example.com/path"}, wantAllow: false},
		{name: "пустой query в Origin", host: "example.com", origins: []string{"http://example.com?"}, wantAllow: false},
		{name: "пустой fragment в Origin", host: "example.com", origins: []string{"http://example.com#"}, wantAllow: false},
		{name: "query в Origin", host: "example.com", origins: []string{"http://example.com?x=1"}, wantAllow: false},
		{name: "fragment в Origin", host: "example.com", origins: []string{"http://example.com#frag"}, wantAllow: false},
		{name: "порт Origin 99999", host: "example.com", origins: []string{"http://example.com:99999"}, wantAllow: false},
		{name: "порт Origin 0", host: "example.com", origins: []string{"http://example.com:0"}, wantAllow: false},
		{name: "порт Host 99999", host: "example.com:99999", origins: []string{"http://example.com"}, wantAllow: false},
		{name: "порт Host 0", host: "example.com:0", origins: []string{"http://example.com"}, wantAllow: false},
		{name: "userinfo в Origin", host: "example.com", origins: []string{"http://user@example.com"}, wantAllow: false},
		{name: "пустой r.Host", host: "", origins: []string{"http://example.com"}, wantAllow: false},
		{name: "Host с пустым портом", host: "example.com:", origins: []string{"http://example.com"}, wantAllow: false},
		{name: "Host с нечисловым портом", host: "example.com:abc", origins: []string{"http://example.com"}, wantAllow: false},
		{name: "Host с лишним портом", host: "example.com:80:90", origins: []string{"http://example.com"}, wantAllow: false},
		{name: "Host с битой скобкой", host: "[::1", origins: []string{"http://[::1]"}, wantAllow: false},
		{name: "валидный Sec-Fetch-Site не спасает плохой Origin", host: "example.com", origins: []string{"https://evil.example"}, fetchSite: []string{"same-origin"}, wantAllow: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			spy := &spyHandler{status: http.StatusNoContent}
			h := New(spy)
			req := httptest.NewRequest(http.MethodPost, "/api/tasks", strings.NewReader("{}"))
			req.Header.Set("Content-Type", "application/json")
			req.Host = tc.host
			for _, origin := range tc.origins {
				req.Header.Add("Origin", origin)
			}
			for _, site := range tc.fetchSite {
				req.Header.Add("Sec-Fetch-Site", site)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if tc.wantAllow {
				if !spy.called || rec.Code != http.StatusNoContent {
					t.Fatalf("запрос отклонён: статус %d, called=%v, тело %q", rec.Code, spy.called, rec.Body.String())
				}
				assertSecurityHeaders(t, rec, true)
				return
			}
			assertErrorResponse(t, rec, spy, http.StatusForbidden, "недопустимый источник запроса")
		})
	}
}

func TestSecurityFetchSiteValidation(t *testing.T) {
	tests := []struct {
		name      string
		origins   []string
		fetchSite []string
		wantAllow bool
	}{
		{name: "заголовки отсутствуют", wantAllow: true},
		{name: "same-origin", fetchSite: []string{"same-origin"}, wantAllow: true},
		{name: "none", fetchSite: []string{"none"}, wantAllow: true},
		{name: "Same-Origin", fetchSite: []string{"Same-Origin"}, wantAllow: true},
		{name: "NONE", fetchSite: []string{"NONE"}, wantAllow: true},
		{name: "OWS вокруг same-origin", fetchSite: []string{" same-origin "}, wantAllow: true},
		{name: "same-site", fetchSite: []string{"same-site"}, wantAllow: false},
		{name: "cross-site", fetchSite: []string{"cross-site"}, wantAllow: false},
		{name: "неизвестное значение", fetchSite: []string{"other"}, wantAllow: false},
		{name: "пустое значение", fetchSite: []string{""}, wantAllow: false},
		{name: "пробельное значение", fetchSite: []string{"  "}, wantAllow: false},
		{name: "несколько значений", fetchSite: []string{"same-origin", "none"}, wantAllow: false},
		{name: "валидный Origin важнее cross-site", origins: []string{"http://example.com"}, fetchSite: []string{"cross-site"}, wantAllow: true},
		{name: "плохой Origin важнее same-origin", origins: []string{"https://evil.example"}, fetchSite: []string{"same-origin"}, wantAllow: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			spy := &spyHandler{status: http.StatusNoContent}
			h := New(spy)
			req := httptest.NewRequest(http.MethodPost, "/api/tasks", strings.NewReader("{}"))
			req.Header.Set("Content-Type", "application/json")
			req.Host = "example.com"
			for _, origin := range tc.origins {
				req.Header.Add("Origin", origin)
			}
			for _, site := range tc.fetchSite {
				req.Header.Add("Sec-Fetch-Site", site)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if tc.wantAllow {
				if !spy.called || rec.Code != http.StatusNoContent {
					t.Fatalf("запрос отклонён: статус %d, called=%v, тело %q", rec.Code, spy.called, rec.Body.String())
				}
				assertSecurityHeaders(t, rec, true)
				return
			}
			assertErrorResponse(t, rec, spy, http.StatusForbidden, "недопустимый источник запроса")
		})
	}
}

func TestSecurityContentTypeValidation(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		t.Run("метод "+method+" с JSON телом проходит", func(t *testing.T) {
			spy := &spyHandler{status: http.StatusNoContent}
			h := New(spy)
			req := httptest.NewRequest(method, "/api/tasks", strings.NewReader("payload"))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if !spy.called || rec.Code != http.StatusNoContent {
				t.Fatalf("запрос не дошел: статус %d, called=%v", rec.Code, spy.called)
			}
			if spy.readErr != nil || spy.body != "payload" {
				t.Fatalf("обработчик получил тело %q (err=%v), ожидается payload", spy.body, spy.readErr)
			}
			assertSecurityHeaders(t, rec, true)
		})

		t.Run("метод "+method+" с телом без Content-Type отклоняется", func(t *testing.T) {
			spy := &spyHandler{status: http.StatusNoContent}
			h := New(spy)
			req := httptest.NewRequest(method, "/api/tasks", strings.NewReader("payload"))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			assertErrorResponse(t, rec, spy, http.StatusUnsupportedMediaType, "требуется Content-Type application/json")
		})
	}

	type pointerCL struct {
		set   bool
		value int64
	}
	tests := []struct {
		name             string
		body             string
		contentLength    pointerCL
		transferEncoding []string
		contentTypes     []string
		wantAllow        bool
	}{
		{name: "без тела и без Content-Type", body: "", wantAllow: true},
		{name: "пустое тело и без Content-Type", body: "", contentLength: pointerCL{set: true, value: 0}, wantAllow: true},
		{name: "тело и без Content-Type", body: "payload", wantAllow: false},
		{name: "application/json", body: "{}", contentTypes: []string{"application/json"}, wantAllow: true},
		{name: "APPLICATION/JSON", body: "{}", contentTypes: []string{"APPLICATION/JSON"}, wantAllow: true},
		{name: "application/json с charset", body: "{}", contentTypes: []string{"application/json; charset=utf-8"}, wantAllow: true},
		{name: "OWS вокруг Content-Type", body: "{}", contentTypes: []string{" application/json "}, wantAllow: true},
		{name: "text/plain", body: "{}", contentTypes: []string{"text/plain"}, wantAllow: false},
		{name: "application/problem+json", body: "{}", contentTypes: []string{"application/problem+json"}, wantAllow: false},
		{name: "application/json-patch+json", body: "{}", contentTypes: []string{"application/json-patch+json"}, wantAllow: false},
		{name: "пустой Content-Type", body: "{}", contentTypes: []string{""}, wantAllow: false},
		{name: "пробельный Content-Type", body: "{}", contentTypes: []string{"   "}, wantAllow: false},
		{name: "несколько Content-Type", body: "{}", contentTypes: []string{"application/json", "application/json"}, wantAllow: false},
		{name: "битый Content-Type", body: "{}", contentTypes: []string{"not a media type"}, wantAllow: false},
		{name: "ContentLength -1 без Content-Type", body: "payload", contentLength: pointerCL{set: true, value: -1}, wantAllow: false},
		{name: "ContentLength -1 с JSON", body: "payload", contentLength: pointerCL{set: true, value: -1}, contentTypes: []string{"application/json"}, wantAllow: true},
		{name: "chunked без Content-Type", body: "payload", contentLength: pointerCL{set: true, value: 0}, transferEncoding: []string{"chunked"}, wantAllow: false},
		{name: "chunked с JSON", body: "payload", contentLength: pointerCL{set: true, value: 0}, transferEncoding: []string{"chunked"}, contentTypes: []string{"application/json"}, wantAllow: true},
		{name: "chunked пустое тело без Content-Type", body: "", contentLength: pointerCL{set: true, value: 0}, transferEncoding: []string{"chunked"}, wantAllow: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			spy := &spyHandler{status: http.StatusNoContent}
			h := New(spy)
			req := httptest.NewRequest(http.MethodPost, "/api/tasks", strings.NewReader(tc.body))
			if tc.contentLength.set {
				req.ContentLength = tc.contentLength.value
			}
			if tc.transferEncoding != nil {
				req.TransferEncoding = tc.transferEncoding
			}
			for _, contentType := range tc.contentTypes {
				req.Header.Add("Content-Type", contentType)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if tc.wantAllow {
				if !spy.called || rec.Code != http.StatusNoContent {
					t.Fatalf("запрос отклонён: статус %d, called=%v, тело %q", rec.Code, spy.called, rec.Body.String())
				}
				if spy.readErr != nil || spy.body != tc.body {
					t.Fatalf("обработчик получил тело %q (err=%v), ожидается %q", spy.body, spy.readErr, tc.body)
				}
				assertSecurityHeaders(t, rec, true)
				return
			}
			assertErrorResponse(t, rec, spy, http.StatusUnsupportedMediaType, "требуется Content-Type application/json")
		})
	}
}

func TestSecurityCheckOrder(t *testing.T) {
	spy := &spyHandler{}
	h := New(spy)
	req := httptest.NewRequest(http.MethodPost, "/api/tasks", strings.NewReader("payload"))
	req.Header.Set("Origin", "https://evil.example")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	assertErrorResponse(t, rec, spy, http.StatusForbidden, "недопустимый источник запроса")
}
