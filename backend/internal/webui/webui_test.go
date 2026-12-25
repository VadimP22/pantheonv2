//go:build ui

package webui

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"backend/middleware/security"
)

type fakeAPI struct {
	got  string
	code int
}

func (f *fakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.got = r.URL.Path
	w.WriteHeader(f.code)
}

func newTestHandler(t *testing.T, files fstest.MapFS, stubAPI bool) (http.Handler, *fakeAPI) {
	t.Helper()
	api := &fakeAPI{code: http.StatusNoContent}
	var fsys fs.FS = files
	if stubAPI {
		fsys = fstest.MapFS{}
	}
	return NewUIHandler(api, fsys), api
}

func TestWebUIServeHTTP(t *testing.T) {
	type cse struct {
		name            string
		method          string
		url             string
		files           fstest.MapFS
		wantCode        int
		wantDoctype     bool
		wantNoDoctype   bool
		wantContentType string
		wantCache       string
		wantAPIPath     string
		wantAllow       string
		wantLength      string
		wantBody        string
		headEmptyBody   bool
	}
	cases := []cse{
		{name: "корень отдаёт index", method: http.MethodGet, url: "/", files: distFiles(), wantCode: 200, wantDoctype: true, wantContentType: "text/html", wantCache: "no-cache"},
		{name: "js ассет отдаётся с immutable", method: http.MethodGet, url: "/assets/app.js", files: distFiles(), wantCode: 200, wantContentType: "text/javascript", wantCache: "public, max-age=31536000, immutable"},
		{name: "favicon svg отдаётся без кэша", method: http.MethodGet, url: "/favicon.svg", files: distFiles(), wantCode: 200, wantContentType: "image/svg+xml", wantCache: "no-cache"},
		{name: "api путь уходит в api, не index", method: http.MethodGet, url: "/api/stockpiles", files: distFiles(), wantCode: 204, wantNoDoctype: true, wantAPIPath: "/api/stockpiles"},
		{name: "неизвестный api путь даёт 404 api, не index", method: http.MethodGet, url: "/api/nope", files: distFiles(), wantCode: 404, wantNoDoctype: true},
		{name: "глубокая ссылка складов падает на index", method: http.MethodGet, url: "/stockpiles/abc", files: distFiles(), wantCode: 200, wantDoctype: true},
		{name: "недостающий ассет падает на index", method: http.MethodGet, url: "/assets/missing.js", files: distFiles(), wantCode: 200, wantDoctype: true},
		{name: "query строка не ломает корень", method: http.MethodGet, url: "/?page=2", files: distFiles(), wantCode: 200, wantDoctype: true},
		{name: "обратный слэш падает на index", method: http.MethodGet, url: "/assets\\x.js", files: distFiles(), wantCode: 200, wantDoctype: true},
		{name: "каталог отдаёт index", method: http.MethodGet, url: "/adm/", files: dirFiles(), wantCode: 200, wantDoctype: true},
		{name: "HEAD по корню без тела", method: http.MethodHead, url: "/", files: distFiles(), wantCode: 200, wantContentType: "text/html", headEmptyBody: true},
		{name: "неподдерживаемый метод на корне — 405", method: http.MethodPost, url: "/", files: distFiles(), wantCode: http.StatusMethodNotAllowed, wantAllow: "GET, HEAD", wantBody: "метод не поддерживается", wantContentType: "text/plain"},
		{name: "неподдерживаемый метод на глубокой ссылке — 405", method: http.MethodPut, url: "/stockpiles/abc", files: distFiles(), wantCode: http.StatusMethodNotAllowed, wantAllow: "GET, HEAD", wantBody: "метод не поддерживается"},
		{name: "неподдерживаемый метод на ассете — 405", method: http.MethodPost, url: "/assets/app.js", files: distFiles(), wantCode: http.StatusMethodNotAllowed, wantAllow: "GET, HEAD", wantBody: "метод не поддерживается"},
		{name: "неподдерживаемый метод вне api — 405", method: http.MethodOptions, url: "/", files: distFiles(), wantCode: http.StatusMethodNotAllowed, wantAllow: "GET, HEAD", wantBody: "метод не поддерживается"},
		{name: "запрос в api уходит в api", method: http.MethodPost, url: "/api/stockpiles", files: distFiles(), wantCode: 204, wantNoDoctype: true, wantAPIPath: "/api/stockpiles"},
		{name: "запрос без тела по ассету", method: http.MethodHead, url: "/assets/app.js", files: distFiles(), wantCode: 200, wantContentType: "text/javascript", wantCache: "public, max-age=31536000, immutable", wantLength: strconv.Itoa(len("console.log(1)")), headEmptyBody: true},
		{name: "нет index.html в fsys — 500", method: http.MethodGet, url: "/", files: noIndexFiles(), wantCode: 500, wantContentType: "text/plain"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h, api := newTestHandler(t, c.files, false)
			if c.wantCode == 404 {
				api.code = http.StatusNotFound
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(c.method, c.url, nil))
			if rec.Code != c.wantCode {
				t.Fatalf("code %d, want %d", rec.Code, c.wantCode)
			}
			if c.wantContentType != "" && !strings.HasPrefix(rec.Header().Get("Content-Type"), c.wantContentType) {
				t.Fatalf("content-type %q, want prefix %q", rec.Header().Get("Content-Type"), c.wantContentType)
			}
			if c.wantCache != "" && rec.Header().Get("Cache-Control") != c.wantCache {
				t.Fatalf("cache-control %q, want %q", rec.Header().Get("Cache-Control"), c.wantCache)
			}
			if c.wantAllow != "" && rec.Header().Get("Allow") != c.wantAllow {
				t.Fatalf("allow %q, want %q", rec.Header().Get("Allow"), c.wantAllow)
			}
			if c.wantLength != "" && rec.Header().Get("Content-Length") != c.wantLength {
				t.Fatalf("content-length %q, want %q", rec.Header().Get("Content-Length"), c.wantLength)
			}
			if c.wantAPIPath != "" && api.got != c.wantAPIPath {
				t.Fatalf("api получил путь %q, want %q", api.got, c.wantAPIPath)
			}
			if c.wantBody != "" && strings.TrimSpace(rec.Body.String()) != c.wantBody {
				t.Fatalf("body %q, want %q", rec.Body.String(), c.wantBody)
			}
			bodyHasDoctype := strings.Contains(rec.Body.String(), "<!doctype")
			if c.wantDoctype && !bodyHasDoctype {
				t.Fatalf("body без doctype: %q", rec.Body.String())
			}
			if c.wantNoDoctype && bodyHasDoctype {
				t.Fatalf("api путь отдал index.html")
			}
			if c.headEmptyBody && rec.Body.Len() != 0 {
				t.Fatalf("HEAD отдал тело длиной %d", rec.Body.Len())
			}
			if c.method == http.MethodHead && c.wantContentType == "text/html" {
				if rec.Header().Get("Content-Length") != strconv.Itoa(len(indexDoctype())) {
					t.Fatalf("HEAD без Content-Length index")
				}
			}
		})
	}
}

func TestWebUINoTagStubPassedThrough(t *testing.T) {
	api := &fakeAPI{code: http.StatusNoContent}
	rec := httptest.NewRecorder()
	h := NewUIHandler(api, fstest.MapFS{})
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/stockpiles", nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("stab code %d, want %d", rec.Code, http.StatusNoContent)
	}
	if api.got != "/api/stockpiles" {
		t.Fatalf("stab api получил путь %q", api.got)
	}
}

func indexDoctype() []byte {
	return []byte("<!doctype html><html><body id=\"root\"></body></html>")
}

func distFiles() fstest.MapFS {
	return fstest.MapFS{
		"dist/index.html":    {Data: indexDoctype()},
		"dist/assets/app.js": {Data: []byte("console.log(1)")},
		"dist/favicon.svg":   {Data: []byte("<svg></svg>")},
	}
}

func dirFiles() fstest.MapFS {
	return fstest.MapFS{
		"dist/index.html": {Data: indexDoctype()},
		"dist/adm":        {Mode: fs.ModeDir},
	}
}

func noIndexFiles() fstest.MapFS {
	return fstest.MapFS{
		"dist/assets/app.js": {Data: []byte("console.log(1)")},
	}
}

func assertWebUISecurityHeaders(t *testing.T, rec *httptest.ResponseRecorder) {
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
}

func TestWebUISecurityHeadersWithMiddleware(t *testing.T) {
	t.Run("index сохраняет no-cache", func(t *testing.T) {
		h := security.New(NewUIHandler(&fakeAPI{code: http.StatusNoContent}, distFiles()))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		if !strings.Contains(rec.Body.String(), "<!doctype") {
			t.Fatalf("тело не содержит index.html: %q", rec.Body.String())
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-cache" {
			t.Fatalf("Cache-Control = %q, ожидается no-cache", got)
		}
		assertWebUISecurityHeaders(t, rec)
	})

	t.Run("assets сохраняют immutable", func(t *testing.T) {
		h := security.New(NewUIHandler(&fakeAPI{code: http.StatusNoContent}, distFiles()))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/assets/app.js", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		if got := rec.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
			t.Fatalf("Cache-Control = %q, ожидается public, max-age=31536000, immutable", got)
		}
		assertWebUISecurityHeaders(t, rec)
	})

	t.Run("favicon сохраняет no-cache", func(t *testing.T) {
		h := security.New(NewUIHandler(&fakeAPI{code: http.StatusNoContent}, distFiles()))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/favicon.svg", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-cache" {
			t.Fatalf("Cache-Control = %q, ожидается no-cache", got)
		}
		assertWebUISecurityHeaders(t, rec)
	})

	t.Run("POST на не-API путь сохраняет 405 и получает заголовки", func(t *testing.T) {
		h := security.New(NewUIHandler(&fakeAPI{code: http.StatusNoContent}, distFiles()))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", nil))

		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusMethodNotAllowed)
		}
		if got := rec.Header().Get("Allow"); got != "GET, HEAD" {
			t.Fatalf("Allow = %q, ожидается GET, HEAD", got)
		}
		if rec.Header().Get("Cache-Control") == "no-store" {
			t.Fatal("не-API ответ получил Cache-Control: no-store")
		}
		assertWebUISecurityHeaders(t, rec)
	})
}
