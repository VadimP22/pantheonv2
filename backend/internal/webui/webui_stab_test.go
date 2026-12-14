//go:build !ui

package webui

import (
	"embed"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWebUIStabReturnsAPINoTag(t *testing.T) {
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	rec := httptest.NewRecorder()
	NewUIHandler(api, embed.FS{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("stab returned %d, want %d", rec.Code, http.StatusNoContent)
	}
}
