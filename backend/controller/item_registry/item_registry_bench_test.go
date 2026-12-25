package item_registry

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"backend/internal/benchdb"
	repo "backend/repository/item_registry"
	svc "backend/services/item_registry"
)

var benchItemRegistryResponseBodySink []byte

func benchNewItemRegistryMux(b *testing.B) (*http.ServeMux, *sql.DB) {
	b.Helper()

	db := benchdb.New(b)
	ctrl := New(svc.New(repo.New(db)))
	mux := http.NewServeMux()
	ctrl.Register(mux)
	return mux, db
}

func benchSeedItemRegistry(b *testing.B, db *sql.DB) {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида item_registry: %v", err)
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
		b.Fatalf("зафиксировать сид item_registry: %v", err)
	}
}

func benchItemRegistryDo(b *testing.B, h http.Handler, target string) *httptest.ResponseRecorder {
	b.Helper()

	req := httptest.NewRequest(http.MethodGet, target, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func BenchmarkItemRegistryGet(b *testing.B) {
	mux, db := benchNewItemRegistryMux(b)
	benchSeedItemRegistry(b, db)

	cases := []struct {
		name   string
		target string
		want   int
	}{
		{name: "найдено", target: "/api/loc/ru/minecraft:item_100", want: http.StatusOK},
		{name: "не найдено", target: "/api/loc/ru/minecraft:missing", want: http.StatusNotFound},
		{name: "некорректный ввод", target: "/api/loc/%20/minecraft:item_100", want: http.StatusBadRequest},
	}

	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				rec := benchItemRegistryDo(b, mux, tc.target)
				if rec.Code != tc.want {
					b.Fatalf("статус = %d, ожидается %d (body=%q)", rec.Code, tc.want, rec.Body.String())
				}
				benchItemRegistryResponseBodySink = rec.Body.Bytes()
			}
		})
	}
}
