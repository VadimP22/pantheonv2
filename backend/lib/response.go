package lib

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"strconv"
)

const (
	DefaultPage      = 1
	DefaultPageSize  = 6
	MaxPageSize      = 100
	maxJSONBodyBytes = 4 << 20
)

var (
	errInvalidJSONBody = errors.New("некорректное тело запроса")
	errInvalidID       = errors.New("некорректный идентификатор")
	errInvalidPage     = errors.New("некорректная страница")
	errInvalidPageSize = errors.New("некорректный размер страницы")
)

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func WriteError(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

func DecodeJSON(r *http.Request, v any) error {
	body := http.MaxBytesReader(nil, r.Body, maxJSONBodyBytes)
	dec := json.NewDecoder(body)
	if err := dec.Decode(v); err != nil {
		return errInvalidJSONBody
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return errInvalidJSONBody
	}
	return nil
}

func ParseID(r *http.Request, name string) (int64, error) {
	s := r.PathValue(name)
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil || id < 1 {
		return 0, errInvalidID
	}
	return id, nil
}

func ParseListQuery(r *http.Request, defaultPage, defaultPageSize, maxPageSize int) (page, pageSize int, err error) {
	page = defaultPage
	pageSize = defaultPageSize

	if v := r.URL.Query().Get("page"); v != "" {
		n, e := strconv.Atoi(v)
		if e != nil || n < 1 {
			return 0, 0, errInvalidPage
		}
		page = n
	}
	if v := r.URL.Query().Get("page_size"); v != "" {
		n, e := strconv.Atoi(v)
		if e != nil || n < 1 || n > maxPageSize {
			return 0, 0, errInvalidPageSize
		}
		pageSize = n
	}
	if page < 1 {
		return 0, 0, errInvalidPage
	}
	if pageSize < 1 || pageSize > maxPageSize {
		return 0, 0, errInvalidPageSize
	}
	if page-1 > math.MaxInt/pageSize {
		return 0, 0, errInvalidPage
	}
	return page, pageSize, nil
}
