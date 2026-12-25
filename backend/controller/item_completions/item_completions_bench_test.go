package item_completions

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"backend/internal/benchdb"
	repo "backend/repository/item_registry"
	svc "backend/services/item_completions"
)

var benchItemCompletionsResponseBodySink []byte

func benchNewItemCompletionsMux(b *testing.B) (*http.ServeMux, *sql.DB) {
	b.Helper()

	db := benchdb.New(b)
	ctrl := New(svc.New(repo.New(db)))
	mux := http.NewServeMux()
	ctrl.Register(mux)
	return mux, db
}

func benchSeedItemCompletions(b *testing.B, db *sql.DB) {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида item_completions: %v", err)
	}
	defer tx.Rollback()

	for i := 0; i < 200; i++ {
		itemID := fmt.Sprintf("minecraft:item_%03d", i)
		if _, err := tx.Exec(
			"INSERT INTO item_localizations (lang, item_id, item_name) VALUES (?, ?, ?)",
			"ru", itemID, fmt.Sprintf("Русский предмет %03d", i),
		); err != nil {
			b.Fatalf("вставить ru-локализацию %d: %v", i, err)
		}
		if _, err := tx.Exec(
			"INSERT INTO item_localizations (lang, item_id, item_name) VALUES (?, ?, ?)",
			"en", itemID, fmt.Sprintf("English item %03d", i),
		); err != nil {
			b.Fatalf("вставить en-локализацию %d: %v", i, err)
		}
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид item_completions: %v", err)
	}
}

func benchItemCompletionsDo(b *testing.B, h http.Handler, body string) *httptest.ResponseRecorder {
	b.Helper()

	req := httptest.NewRequest(http.MethodPost, "/api/itemcompletions", strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func BenchmarkItemCompletionsPost(b *testing.B) {
	mux, db := benchNewItemCompletionsMux(b)
	benchSeedItemCompletions(b, db)

	cases := []struct {
		name string
		body string
		want int
	}{
		{name: "по имени", body: `{"query":"предмет","limit":10}`, want: http.StatusOK},
		{name: "по идентификатору", body: `{"query":"minecraft:item","limit":10}`, want: http.StatusOK},
		{name: "без совпадений", body: `{"query":"zzzz","limit":10}`, want: http.StatusOK},
		{name: "некорректный ввод", body: `{"query":"","limit":10}`, want: http.StatusBadRequest},
		{name: "некорректный JSON", body: `{`, want: http.StatusBadRequest},
	}

	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				rec := benchItemCompletionsDo(b, mux, tc.body)
				if rec.Code != tc.want {
					b.Fatalf("статус = %d, ожидается %d (body=%q)", rec.Code, tc.want, rec.Body.String())
				}
				benchItemCompletionsResponseBodySink = rec.Body.Bytes()
			}
		})
	}
}
