// Package lib содержит общие HTTP-хелперы и константы для контроллеров.
package lib

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

// Константы пагинации по умолчанию.
const (
	DefaultPage     = 1
	DefaultPageSize = 6
	MaxPageSize     = 100
)

// WriteJSON записывает тело в формате JSON с заданным статусом.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError записывает ошибку в виде {"error":"..."}.
func WriteError(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

// DecodeJSON декодирует тело запроса; пустое тело считается ошибкой (EOF).
func DecodeJSON(r *http.Request, v any) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return fmt.Errorf("invalid json body: %w", err)
	}
	return nil
}

// ParseID извлекает и валидирует id из path-переменной с заданным именем.
func ParseID(r *http.Request, name string) (int64, error) {
	s := r.PathValue(name)
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil || id < 1 {
		return 0, fmt.Errorf("invalid %s: %q", name, s)
	}
	return id, nil
}

// ParseListQuery разбирает параметры пагинации page и page_size из query-строки.
func ParseListQuery(r *http.Request, defaultPage, defaultPageSize, maxPageSize int) (page, pageSize int, err error) {
	page = defaultPage
	pageSize = defaultPageSize

	if v := r.URL.Query().Get("page"); v != "" {
		n, e := strconv.Atoi(v)
		if e != nil || n < 1 {
			return 0, 0, fmt.Errorf("invalid page: %q", v)
		}
		page = n
	}
	if v := r.URL.Query().Get("page_size"); v != "" {
		n, e := strconv.Atoi(v)
		if e != nil || n < 1 || n > maxPageSize {
			return 0, 0, fmt.Errorf("invalid page_size: %q", v)
		}
		pageSize = n
	}
	return page, pageSize, nil
}
