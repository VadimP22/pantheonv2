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
