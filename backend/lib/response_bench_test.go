package lib

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type benchResponsePayload struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

var (
	benchResponseBodySink          []byte
	benchResponseDecodePayloadSink benchResponsePayload
	benchResponseDecodeErrorSink   error
	benchResponseIDValueSink       int64
	benchResponseIDErrorSink       error
	benchResponsePageSink          int
	benchResponsePageSizeSink      int
	benchResponseQueryErrorSink    error
)

func BenchmarkResponseWriteJSON(b *testing.B) {
	payload := benchResponsePayload{Name: "x", Count: 2}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		WriteJSON(rec, http.StatusOK, payload)
		if rec.Code != http.StatusOK {
			b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		benchResponseBodySink = rec.Body.Bytes()
	}
}

func BenchmarkResponseWriteError(b *testing.B) {
	err := errors.New("boom")

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		WriteError(rec, http.StatusBadRequest, err)
		if rec.Code != http.StatusBadRequest {
			b.Fatalf("статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
		}
		benchResponseBodySink = rec.Body.Bytes()
	}
}

func BenchmarkResponseDecodeJSON(b *testing.B) {
	cases := []struct {
		name      string
		body      string
		wantErr   bool
		wantName  string
		wantCount int
	}{
		{name: "корректное тело", body: `{"name":"x","count":2}`, wantName: "x", wantCount: 2},
		{name: "некорректное тело", body: `{`, wantErr: true},
		{name: "хвостовое значение", body: `{"name":"x"}{"name":"y"}`, wantErr: true},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				r := httptest.NewRequest(http.MethodPost, "/api/items", strings.NewReader(tc.body))
				var got benchResponsePayload
				err := DecodeJSON(r, &got)
				if tc.wantErr {
					if !errors.Is(err, errInvalidJSONBody) {
						b.Fatalf("ошибка = %v, ожидается %v", err, errInvalidJSONBody)
					}
					benchResponseDecodeErrorSink = err
					continue
				}
				if err != nil {
					b.Fatalf("DecodeJSON: %v", err)
				}
				if got.Name != tc.wantName || got.Count != tc.wantCount {
					b.Fatalf("декодировано %+v, ожидается Name=%q Count=%d", got, tc.wantName, tc.wantCount)
				}
				benchResponseDecodePayloadSink = got
			}
		})
	}
}

func BenchmarkResponseParseID(b *testing.B) {
	validReq := httptest.NewRequest(http.MethodGet, "/api/items/12345", nil)
	validReq.SetPathValue("id", "12345")
	invalidReq := httptest.NewRequest(http.MethodGet, "/api/items/abc", nil)
	invalidReq.SetPathValue("id", "abc")

	cases := []struct {
		name    string
		req     *http.Request
		wantErr bool
	}{
		{name: "корректный id", req: validReq},
		{name: "некорректный id", req: invalidReq, wantErr: true},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				id, err := ParseID(tc.req, "id")
				if tc.wantErr {
					if !errors.Is(err, errInvalidID) {
						b.Fatalf("ошибка = %v, ожидается %v", err, errInvalidID)
					}
					benchResponseIDErrorSink = err
					continue
				}
				if err != nil {
					b.Fatalf("ParseID: %v", err)
				}
				if id != 12345 {
					b.Fatalf("id = %d, ожидается 12345", id)
				}
				benchResponseIDValueSink = id
			}
		})
	}
}

func BenchmarkResponseParseListQuery(b *testing.B) {
	defaultReq := httptest.NewRequest(http.MethodGet, "/api/items", nil)
	queryReq := httptest.NewRequest(http.MethodGet, "/api/items?page=3&page_size=25", nil)
	invalidReq := httptest.NewRequest(http.MethodGet, "/api/items?page_size=101", nil)

	cases := []struct {
		name     string
		req      *http.Request
		wantErr  error
		wantPage int
		wantSize int
	}{
		{name: "параметры по умолчанию", req: defaultReq, wantPage: DefaultPage, wantSize: DefaultPageSize},
		{name: "параметры запроса", req: queryReq, wantPage: 3, wantSize: 25},
		{name: "некорректный размер страницы", req: invalidReq, wantErr: errInvalidPageSize},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				page, pageSize, err := ParseListQuery(tc.req, DefaultPage, DefaultPageSize, MaxPageSize)
				if tc.wantErr != nil {
					if !errors.Is(err, tc.wantErr) {
						b.Fatalf("ошибка = %v, ожидается %v", err, tc.wantErr)
					}
					benchResponseQueryErrorSink = err
					continue
				}
				if err != nil {
					b.Fatalf("ParseListQuery: %v", err)
				}
				if page != tc.wantPage || pageSize != tc.wantSize {
					b.Fatalf("page=%d page_size=%d, ожидается %d и %d", page, pageSize, tc.wantPage, tc.wantSize)
				}
				benchResponsePageSink = page
				benchResponsePageSizeSink = pageSize
			}
		})
	}
}
