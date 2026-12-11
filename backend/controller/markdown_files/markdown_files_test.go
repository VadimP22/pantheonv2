package markdown_files

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"backend/dto"
	"backend/internal/testdb"
	repo "backend/repository/markdown_files"
	svc "backend/services/markdown_files"
)

// newTestMux собирает реальную проводку (repo -> svc -> контроллер) на in-memory БД.
// Каталог данных — временный каталог теста.
func newTestMux(t *testing.T) *http.ServeMux {
	t.Helper()

	db := testdb.New(t)
	ctrl := New(svc.New(repo.New(db, t.TempDir())))
	mux := http.NewServeMux()
	ctrl.Register(mux)
	return mux
}

// do отправляет запрос через mux и возвращает recorder.
func do(t *testing.T, h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// decode разбирает тело ответа в значение типа T.
func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()

	var v T
	if err := json.NewDecoder(rec.Body).Decode(&v); err != nil {
		t.Fatalf("декодировать тело: %v (body=%q)", err, rec.Body.String())
	}
	return v
}

// itoa переводит id в строку.
func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}

func TestMarkdownCreate(t *testing.T) {
	t.Run("успешное создание", func(t *testing.T) {
		mux := newTestMux(t)

		rec := do(t, mux, http.MethodPost, "/api/markdownfiles", `{"content":"# Заголовок"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusCreated)
		}
		got := decode[dto.MarkdownFileDTO](t, rec)
		if got.ID == 0 || got.Content != "# Заголовок" {
			t.Fatalf("ответ = %+v, ожидается непустой id и совпадающий контент", got)
		}
	})

	t.Run("битый json", func(t *testing.T) {
		mux := newTestMux(t)

		rec := do(t, mux, http.MethodPost, "/api/markdownfiles", `{`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestMarkdownGet(t *testing.T) {
	mux := newTestMux(t)

	created := do(t, mux, http.MethodPost, "/api/markdownfiles", `{"content":"тело"}`)
	id := decode[dto.MarkdownFileDTO](t, created).ID

	t.Run("найден", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/markdownfiles/"+itoa(id), "")
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.MarkdownFileDTO](t, rec)
		if got.Content != "тело" {
			t.Fatalf("content = %q, ожидается тело", got.Content)
		}
	})

	t.Run("не найден", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/markdownfiles/999", "")
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("некорректный id", func(t *testing.T) {
		rec := do(t, mux, http.MethodGet, "/api/markdownfiles/abc", "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestMarkdownUpdate(t *testing.T) {
	mux := newTestMux(t)

	created := do(t, mux, http.MethodPost, "/api/markdownfiles", `{"content":"старое"}`)
	id := decode[dto.MarkdownFileDTO](t, created).ID

	t.Run("успешно", func(t *testing.T) {
		rec := do(t, mux, http.MethodPut, "/api/markdownfiles/"+itoa(id), `{"content":"новое"}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		got := decode[dto.MarkdownFileDTO](t, rec)
		if got.Content != "новое" {
			t.Fatalf("content = %q, ожидается новое", got.Content)
		}
	})

	t.Run("не найден", func(t *testing.T) {
		rec := do(t, mux, http.MethodPut, "/api/markdownfiles/999", `{"content":"x"}`)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusNotFound)
		}
	})
}

func TestWriteServiceError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"не найдено", svc.ErrNotFound, http.StatusNotFound},
		{"невалидный ввод", svc.ErrInvalidInput, http.StatusBadRequest},
		{"непредвиденная", errors.New("boom"), http.StatusInternalServerError},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			writeServiceError(rec, tc.err)

			if rec.Code != tc.want {
				t.Fatalf("статус = %d, ожидается %d", rec.Code, tc.want)
			}
			body := decode[map[string]string](t, rec)
			if _, ok := body["error"]; !ok {
				t.Fatalf("в теле нет ключа error: %v", body)
			}
		})
	}
}
