package lib

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestParseListQuery(t *testing.T) {
	tests := []struct {
		name         string
		defaultPage  int
		defaultSize  int
		maxSize      int
		rawQuery     string
		wantPage     int
		wantPageSize int
		wantErr      bool
	}{
		{
			name:        "значения по умолчанию",
			defaultPage: DefaultPage, defaultSize: DefaultPageSize, maxSize: MaxPageSize,
			wantPage: DefaultPage, wantPageSize: DefaultPageSize,
		},
		{
			name:        "только page",
			defaultPage: DefaultPage, defaultSize: DefaultPageSize, maxSize: MaxPageSize,
			rawQuery: "page=2",
			wantPage: 2, wantPageSize: DefaultPageSize,
		},
		{
			name:        "только page_size",
			defaultPage: DefaultPage, defaultSize: DefaultPageSize, maxSize: MaxPageSize,
			rawQuery: "page_size=10",
			wantPage: DefaultPage, wantPageSize: 10,
		},
		{
			name:        "page_size равен максимуму",
			defaultPage: DefaultPage, defaultSize: DefaultPageSize, maxSize: MaxPageSize,
			rawQuery: "page=3&page_size=100",
			wantPage: 3, wantPageSize: 100,
		},
		{
			name:        "page_size больше максимума",
			defaultPage: DefaultPage, defaultSize: DefaultPageSize, maxSize: MaxPageSize,
			rawQuery: "page_size=101", wantErr: true,
		},
		{
			name:        "page равен нулю",
			defaultPage: DefaultPage, defaultSize: DefaultPageSize, maxSize: MaxPageSize,
			rawQuery: "page=0", wantErr: true,
		},
		{
			name:        "page отрицательный",
			defaultPage: DefaultPage, defaultSize: DefaultPageSize, maxSize: MaxPageSize,
			rawQuery: "page=-1", wantErr: true,
		},
		{
			name:        "page не число",
			defaultPage: DefaultPage, defaultSize: DefaultPageSize, maxSize: MaxPageSize,
			rawQuery: "page=abc", wantErr: true,
		},
		{
			name:        "page_size равен нулю",
			defaultPage: DefaultPage, defaultSize: DefaultPageSize, maxSize: MaxPageSize,
			rawQuery: "page_size=0", wantErr: true,
		},
		{
			name:        "page_size отрицательный",
			defaultPage: DefaultPage, defaultSize: DefaultPageSize, maxSize: MaxPageSize,
			rawQuery: "page_size=-1", wantErr: true,
		},
		{
			name:        "page_size не число",
			defaultPage: DefaultPage, defaultSize: DefaultPageSize, maxSize: MaxPageSize,
			rawQuery: "page_size=abc", wantErr: true,
		},
		{
			name:        "пустые значения параметров",
			defaultPage: DefaultPage, defaultSize: DefaultPageSize, maxSize: MaxPageSize,
			rawQuery: "page=&page_size=",
			wantPage: DefaultPage, wantPageSize: DefaultPageSize,
		},
		{
			name:        "кастомные значения по умолчанию",
			defaultPage: 2, defaultSize: 10, maxSize: 50,
			wantPage: 2, wantPageSize: 10,
		},
		{
			name:        "кастомный page_size равен максимуму",
			defaultPage: 2, defaultSize: 10, maxSize: 50,
			rawQuery: "page_size=50",
			wantPage: 2, wantPageSize: 50,
		},
		{
			name:        "кастомный page_size больше максимума",
			defaultPage: 2, defaultSize: 10, maxSize: 50,
			rawQuery: "page_size=51", wantErr: true,
		},
		{
			name:        "page без верхней границы",
			defaultPage: DefaultPage, defaultSize: DefaultPageSize, maxSize: MaxPageSize,
			rawQuery: "page=999",
			wantPage: 999, wantPageSize: DefaultPageSize,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			target := "/api/items"
			if tc.rawQuery != "" {
				target += "?" + tc.rawQuery
			}
			r := httptest.NewRequest(http.MethodGet, target, nil)

			page, pageSize, err := ParseListQuery(r, tc.defaultPage, tc.defaultSize, tc.maxSize)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ожидалась ошибка, получено page=%d page_size=%d", page, pageSize)
				}
				return
			}
			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if page != tc.wantPage || pageSize != tc.wantPageSize {
				t.Fatalf("получено page=%d page_size=%d, ожидается %d и %d",
					page, pageSize, tc.wantPage, tc.wantPageSize)
			}
		})
	}
}

func TestParseID(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    int64
		wantErr bool
	}{
		{name: "корректный id", raw: "42", want: 42},
		{name: "ноль", raw: "0", wantErr: true},
		{name: "отрицательный", raw: "-3", wantErr: true},
		{name: "не число", raw: "abc", wantErr: true},
		{name: "пустое значение", raw: "", wantErr: true},
		{name: "переполнение int64", raw: "9223372036854775808", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/api/items", nil)
			r.SetPathValue("id", tc.raw)

			id, err := ParseID(r, "id")
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ожидалась ошибка, получен id=%d", id)
				}
				return
			}
			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if id != tc.want {
				t.Fatalf("id = %d, ожидается %d", id, tc.want)
			}
		})
	}
}

func TestWriteJSON(t *testing.T) {
	t.Run("объект с указанным статусом", func(t *testing.T) {
		rec := httptest.NewRecorder()
		WriteJSON(rec, http.StatusCreated, struct {
			Name string `json:"name"`
		}{Name: "x"})

		if rec.Code != http.StatusCreated {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusCreated)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
			t.Fatalf("Content-Type = %q, ожидается application/json", ct)
		}
		if got, want := rec.Body.String(), "{\"name\":\"x\"}\n"; got != want {
			t.Fatalf("тело = %q, ожидается %q", got, want)
		}
	})

	t.Run("nil значение", func(t *testing.T) {
		rec := httptest.NewRecorder()
		WriteJSON(rec, http.StatusOK, nil)

		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		if got, want := rec.Body.String(), "null\n"; got != want {
			t.Fatalf("тело = %q, ожидается %q", got, want)
		}
	})
}

func TestWriteError(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteError(rec, http.StatusBadRequest, errors.New("boom"))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("Content-Type = %q, ожидается application/json", ct)
	}
	if got, want := rec.Body.String(), "{\"error\":\"boom\"}\n"; got != want {
		t.Fatalf("тело = %q, ожидается %q", got, want)
	}
}

func TestDecodeJSON(t *testing.T) {
	type payload struct {
		Name  string `json:"name"`
		Count int    `json:"count"`
	}

	t.Run("корректное тело", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodPost, "/api/items", strings.NewReader(`{"name":"x","count":2}`))

		var got payload
		if err := DecodeJSON(r, &got); err != nil {
			t.Fatalf("неожиданная ошибка: %v", err)
		}
		if got.Name != "x" || got.Count != 2 {
			t.Fatalf("декодировано %+v, ожидается {Name:x Count:2}", got)
		}
	})

	t.Run("битый json", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodPost, "/api/items", strings.NewReader(`{`))

		var got payload
		err := DecodeJSON(r, &got)
		if err == nil {
			t.Fatal("ожидалась ошибка")
		}
		if !strings.Contains(err.Error(), "invalid json body") {
			t.Fatalf("ошибка = %q, ожидается упоминание invalid json body", err.Error())
		}
	})

	t.Run("пустое тело", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodPost, "/api/items", strings.NewReader(""))

		var got payload
		err := DecodeJSON(r, &got)
		if err == nil {
			t.Fatal("ожидалась ошибка")
		}
		if !strings.Contains(err.Error(), "invalid json body") {
			t.Fatalf("ошибка = %q, ожидается упоминание invalid json body", err.Error())
		}
	})
}
