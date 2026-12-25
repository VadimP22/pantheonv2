package announcements

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"backend/dto"
	"backend/internal/benchdb"
	model "backend/model/announcements"
	annrepo "backend/repository/announcements"
	markrepo "backend/repository/markdown_files"
	svc "backend/services/announcements"
)

var (
	benchAnnouncementsRecorderSink    *httptest.ResponseRecorder
	benchAnnouncementsDeletedIDSink   int64
	benchAnnouncementsDTOSink         dto.AnnouncementDTO
	benchAnnouncementsDTOListSink     []dto.AnnouncementDTO
	benchAnnouncementsCreateModelSink model.CreateAnnouncementInput
	benchAnnouncementsUpdateModelSink model.UpdateAnnouncementInput
)

type benchAnnouncementsSeedResult struct {
	announcementIDs []int64
	markdownIDs     []int64
}

func benchAnnouncementsNewMux(b *testing.B) (*http.ServeMux, *sql.DB, string) {
	b.Helper()

	db := benchdb.New(b)
	dir := b.TempDir()
	markdownRepo := markrepo.New(db, dir)
	controller := New(svc.New(annrepo.New(db), markdownRepo))
	mux := http.NewServeMux()
	controller.Register(mux)
	return mux, db, dir
}

func benchAnnouncementsHash(b *testing.B, content string) string {
	b.Helper()

	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

func benchAnnouncementsContent(b *testing.B, index int) string {
	b.Helper()

	return strings.Repeat("Текст объявления для бенчмарка. ", 20) + strconv.Itoa(index)
}

func benchAnnouncementsDo(b *testing.B, mux *http.ServeMux, method, target string, body []byte) *httptest.ResponseRecorder {
	b.Helper()

	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}
	req := httptest.NewRequest(method, target, bodyReader)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func benchAnnouncementsTargets(b *testing.B, ids []int64) []string {
	b.Helper()

	targets := make([]string, len(ids))
	for i, id := range ids {
		targets[i] = "/api/announcements/" + strconv.FormatInt(id, 10)
	}
	return targets
}

func benchAnnouncementsSeed(b *testing.B, db *sql.DB, dir string, count int) benchAnnouncementsSeedResult {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида объявлений: %v", err)
	}
	defer tx.Rollback()

	result := benchAnnouncementsSeedResult{
		announcementIDs: make([]int64, 0, count),
		markdownIDs:     make([]int64, 0, count),
	}
	for i := 0; i < count; i++ {
		content := benchAnnouncementsContent(b, i)
		fileHash := benchAnnouncementsHash(b, content)
		if err := os.WriteFile(filepath.Join(dir, fileHash+".md"), []byte(content), 0o644); err != nil {
			b.Fatalf("записать markdown-файл сида %d: %v", i, err)
		}
		mdRes, err := tx.Exec("INSERT INTO markdown_files (file_hash) VALUES (?)", fileHash)
		if err != nil {
			b.Fatalf("вставить markdown-файл сида %d: %v", i, err)
		}
		markdownID, err := mdRes.LastInsertId()
		if err != nil {
			b.Fatalf("id markdown-файла сида %d: %v", i, err)
		}
		annRes, err := tx.Exec(
			"INSERT INTO announcements (markdown_file_id, title, description) VALUES (?, ?, ?)",
			markdownID,
			"Объявление "+strconv.Itoa(i),
			"Описание объявления "+strconv.Itoa(i),
		)
		if err != nil {
			b.Fatalf("вставить объявление сида %d: %v", i, err)
		}
		announcementID, err := annRes.LastInsertId()
		if err != nil {
			b.Fatalf("id объявления сида %d: %v", i, err)
		}
		result.markdownIDs = append(result.markdownIDs, markdownID)
		result.announcementIDs = append(result.announcementIDs, announcementID)
	}
	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид объявлений: %v", err)
	}
	return result
}

func BenchmarkAnnouncementsList(b *testing.B) {
	mux, db, dir := benchAnnouncementsNewMux(b)
	benchAnnouncementsSeed(b, db, dir, 200)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := benchAnnouncementsDo(b, mux, http.MethodGet, "/api/announcements", nil)
		if rec.Code != http.StatusOK {
			b.Fatalf("список объявлений: статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		benchAnnouncementsRecorderSink = rec
	}
}

func BenchmarkAnnouncementsGetByID(b *testing.B) {
	mux, db, dir := benchAnnouncementsNewMux(b)
	seed := benchAnnouncementsSeed(b, db, dir, 200)
	targets := benchAnnouncementsTargets(b, seed.announcementIDs)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := benchAnnouncementsDo(b, mux, http.MethodGet, targets[i%len(targets)], nil)
		if rec.Code != http.StatusOK {
			b.Fatalf("получить объявление: статус = %d, ожидается %d", rec.Code, http.StatusOK)
		}
		benchAnnouncementsRecorderSink = rec
	}
}

func BenchmarkAnnouncementsCreate(b *testing.B) {
	b.Run("по markdown_file_id", func(b *testing.B) {
		mux, db, dir := benchAnnouncementsNewMux(b)
		seed := benchAnnouncementsSeed(b, db, dir, 200)
		body := []byte(`{"title":"Объявление бенчмарка","description":"Описание бенчмарка","markdown_file_id":` + strconv.FormatInt(seed.markdownIDs[0], 10) + `}`)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rec := benchAnnouncementsDo(b, mux, http.MethodPost, "/api/announcements", body)
			if rec.Code != http.StatusCreated {
				b.Fatalf("создать объявление по markdown_file_id: статус = %d, ожидается %d", rec.Code, http.StatusCreated)
			}
			benchAnnouncementsRecorderSink = rec
		}
	})

	b.Run("с новым содержимым", func(b *testing.B) {
		mux, db, dir := benchAnnouncementsNewMux(b)
		benchAnnouncementsSeed(b, db, dir, 200)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			body := []byte(`{"title":"Объявление бенчмарка","description":"Описание бенчмарка","content":"` + benchAnnouncementsContent(b, 1000+i) + `"}`)
			rec := benchAnnouncementsDo(b, mux, http.MethodPost, "/api/announcements", body)
			if rec.Code != http.StatusCreated {
				b.Fatalf("создать объявление с новым содержимым: статус = %d, ожидается %d", rec.Code, http.StatusCreated)
			}
			benchAnnouncementsRecorderSink = rec
		}
	})

	b.Run("с существующим содержимым", func(b *testing.B) {
		mux, db, dir := benchAnnouncementsNewMux(b)
		benchAnnouncementsSeed(b, db, dir, 200)
		content := benchAnnouncementsContent(b, 0)
		body := []byte(`{"title":"Объявление бенчмарка","description":"Описание бенчмарка","content":"` + content + `"}`)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rec := benchAnnouncementsDo(b, mux, http.MethodPost, "/api/announcements", body)
			if rec.Code != http.StatusCreated {
				b.Fatalf("создать объявление с существующим содержимым: статус = %d, ожидается %d", rec.Code, http.StatusCreated)
			}
			benchAnnouncementsRecorderSink = rec
		}
	})
}

func BenchmarkAnnouncementsUpdate(b *testing.B) {
	b.Run("заголовок и описание", func(b *testing.B) {
		mux, db, dir := benchAnnouncementsNewMux(b)
		seed := benchAnnouncementsSeed(b, db, dir, 3)
		target := "/api/announcements/" + strconv.FormatInt(seed.announcementIDs[0], 10)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			body := []byte(`{"title":"Заголовок бенчмарка ` + strconv.Itoa(i) + `","description":"Описание бенчмарка ` + strconv.Itoa(i) + `"}`)
			rec := benchAnnouncementsDo(b, mux, http.MethodPut, target, body)
			if rec.Code != http.StatusOK {
				b.Fatalf("обновить заголовок и описание: статус = %d, ожидается %d", rec.Code, http.StatusOK)
			}
			benchAnnouncementsRecorderSink = rec
		}
	})

	b.Run("содержимое", func(b *testing.B) {
		mux, db, dir := benchAnnouncementsNewMux(b)
		seed := benchAnnouncementsSeed(b, db, dir, 3)
		target := "/api/announcements/" + strconv.FormatInt(seed.announcementIDs[0], 10)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			body := []byte(`{"content":"` + benchAnnouncementsContent(b, 1000+i) + `"}`)
			rec := benchAnnouncementsDo(b, mux, http.MethodPut, target, body)
			if rec.Code != http.StatusOK {
				b.Fatalf("обновить содержимое объявления: статус = %d, ожидается %d", rec.Code, http.StatusOK)
			}
			benchAnnouncementsRecorderSink = rec
		}
	})

	b.Run("markdown_file_id", func(b *testing.B) {
		mux, db, dir := benchAnnouncementsNewMux(b)
		seed := benchAnnouncementsSeed(b, db, dir, 3)
		target := "/api/announcements/" + strconv.FormatInt(seed.announcementIDs[2], 10)
		body0 := []byte(`{"markdown_file_id":` + strconv.FormatInt(seed.markdownIDs[0], 10) + `}`)
		body1 := []byte(`{"markdown_file_id":` + strconv.FormatInt(seed.markdownIDs[1], 10) + `}`)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			body := body0
			if i%2 == 1 {
				body = body1
			}
			rec := benchAnnouncementsDo(b, mux, http.MethodPut, target, body)
			if rec.Code != http.StatusOK {
				b.Fatalf("обновить markdown_file_id: статус = %d, ожидается %d", rec.Code, http.StatusOK)
			}
			benchAnnouncementsRecorderSink = rec
		}
	})
}

func BenchmarkAnnouncementsDelete(b *testing.B) {
	mux, db, dir := benchAnnouncementsNewMux(b)
	seed := benchAnnouncementsSeed(b, db, dir, b.N)
	targets := benchAnnouncementsTargets(b, seed.announcementIDs)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := benchAnnouncementsDo(b, mux, http.MethodDelete, targets[i], nil)
		if rec.Code != http.StatusNoContent {
			b.Fatalf("удалить объявление: статус = %d, ожидается %d", rec.Code, http.StatusNoContent)
		}
		benchAnnouncementsRecorderSink = rec
		benchAnnouncementsDeletedIDSink = seed.announcementIDs[i]
	}
}

func BenchmarkAnnouncementsCreateErrors(b *testing.B) {
	cases := []struct {
		name       string
		target     string
		body       []byte
		wantStatus int
	}{
		{"битый json", "/api/announcements", []byte(`{`), http.StatusBadRequest},
		{"оба поля", "/api/announcements", []byte(`{"title":"Новость","content":"текст","markdown_file_id":1}`), http.StatusBadRequest},
		{"ни одного поля", "/api/announcements", []byte(`{"title":"Новость"}`), http.StatusBadRequest},
		{"пустой заголовок", "/api/announcements", []byte(`{"title":"   ","content":"текст"}`), http.StatusBadRequest},
		{"неизвестный markdown_file_id", "/api/announcements", []byte(`{"title":"Новость","markdown_file_id":999999}`), http.StatusBadRequest},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			mux, _, _ := benchAnnouncementsNewMux(b)

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				rec := benchAnnouncementsDo(b, mux, http.MethodPost, tc.target, tc.body)
				if rec.Code != tc.wantStatus {
					b.Fatalf("создать объявление с ошибкой: статус = %d, ожидается %d", rec.Code, tc.wantStatus)
				}
				benchAnnouncementsRecorderSink = rec
			}
		})
	}
}

func BenchmarkAnnouncementsGetErrors(b *testing.B) {
	cases := []struct {
		name       string
		target     string
		wantStatus int
	}{
		{"некорректный id", "/api/announcements/abc", http.StatusBadRequest},
		{"не найдено", "/api/announcements/999999", http.StatusNotFound},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			mux, _, _ := benchAnnouncementsNewMux(b)

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				rec := benchAnnouncementsDo(b, mux, http.MethodGet, tc.target, nil)
				if rec.Code != tc.wantStatus {
					b.Fatalf("получить объявление с ошибкой: статус = %d, ожидается %d", rec.Code, tc.wantStatus)
				}
				benchAnnouncementsRecorderSink = rec
			}
		})
	}
}

func BenchmarkAnnouncementsUpdateErrors(b *testing.B) {
	cases := []struct {
		name       string
		target     string
		body       []byte
		wantStatus int
	}{
		{"некорректный id", "/api/announcements/abc", []byte(`{"title":"x"}`), http.StatusBadRequest},
		{"битый json", "/api/announcements/1", []byte(`{`), http.StatusBadRequest},
		{"оба поля", "/api/announcements/1", []byte(`{"content":"x","markdown_file_id":1}`), http.StatusBadRequest},
		{"пустое тело", "/api/announcements/1", []byte(`{}`), http.StatusBadRequest},
		{"пустой заголовок", "/api/announcements/1", []byte(`{"title":"   "}`), http.StatusBadRequest},
		{"не найдено", "/api/announcements/999999", []byte(`{"title":"x"}`), http.StatusNotFound},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			mux, _, _ := benchAnnouncementsNewMux(b)

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				rec := benchAnnouncementsDo(b, mux, http.MethodPut, tc.target, tc.body)
				if rec.Code != tc.wantStatus {
					b.Fatalf("обновить объявление с ошибкой: статус = %d, ожидается %d", rec.Code, tc.wantStatus)
				}
				benchAnnouncementsRecorderSink = rec
			}
		})
	}

	b.Run("неизвестный markdown_file_id", func(b *testing.B) {
		mux, db, dir := benchAnnouncementsNewMux(b)
		seed := benchAnnouncementsSeed(b, db, dir, 3)
		target := "/api/announcements/" + strconv.FormatInt(seed.announcementIDs[0], 10)
		body := []byte(`{"markdown_file_id":999999}`)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rec := benchAnnouncementsDo(b, mux, http.MethodPut, target, body)
			if rec.Code != http.StatusBadRequest {
				b.Fatalf("обновить объявление с неизвестным markdown_file_id: статус = %d, ожидается %d", rec.Code, http.StatusBadRequest)
			}
			benchAnnouncementsRecorderSink = rec
		}
	})
}

func BenchmarkAnnouncementsDeleteErrors(b *testing.B) {
	cases := []struct {
		name       string
		target     string
		wantStatus int
	}{
		{"некорректный id", "/api/announcements/abc", http.StatusBadRequest},
		{"не найдено", "/api/announcements/999999", http.StatusNotFound},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			mux, _, _ := benchAnnouncementsNewMux(b)

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				rec := benchAnnouncementsDo(b, mux, http.MethodDelete, tc.target, nil)
				if rec.Code != tc.wantStatus {
					b.Fatalf("удалить объявление с ошибкой: статус = %d, ожидается %d", rec.Code, tc.wantStatus)
				}
				benchAnnouncementsRecorderSink = rec
			}
		})
	}
}

func BenchmarkAnnouncementsToDTO(b *testing.B) {
	m := model.Announcement{
		ID:             42,
		MarkdownFileID: 7,
		Title:          "Заголовок",
		Description:    "Описание",
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchAnnouncementsDTOSink = toDTO(m)
	}
}

func BenchmarkAnnouncementsToDTOListWithContent(b *testing.B) {
	contents := make([]string, 200)
	items := make([]svc.AnnouncementWithContent, 200)
	for i := range items {
		contents[i] = benchAnnouncementsContent(b, 1000+i)
		items[i] = svc.AnnouncementWithContent{
			Announcement: model.Announcement{
				ID:             int64(i + 1),
				MarkdownFileID: int64(i + 1),
				Title:          "Заголовок",
				Description:    "Описание",
			},
			Content: &contents[i],
		}
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchAnnouncementsDTOListSink = toDTOListWithContent(items)
	}
}

func BenchmarkAnnouncementsToCreateModel(b *testing.B) {
	mdID := int64(7)
	b.Run("с markdown_file_id", func(b *testing.B) {
		in := dto.CreateAnnouncementInputDTO{
			Title:          "Заголовок",
			Description:    "Описание",
			MarkdownFileID: &mdID,
		}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			benchAnnouncementsCreateModelSink = toCreateModel(in)
		}
	})

	b.Run("без markdown_file_id", func(b *testing.B) {
		in := dto.CreateAnnouncementInputDTO{
			Title:       "Заголовок",
			Description: "Описание",
		}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			benchAnnouncementsCreateModelSink = toCreateModel(in)
		}
	})
}

func BenchmarkAnnouncementsToUpdateModel(b *testing.B) {
	title := "Заголовок"
	description := "Описание"
	mdID := int64(7)
	content := benchAnnouncementsContent(b, 1000)
	in := dto.UpdateAnnouncementInputDTO{
		Title:          &title,
		Description:    &description,
		MarkdownFileID: &mdID,
		Content:        &content,
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchAnnouncementsUpdateModelSink = toUpdateModel(in)
	}
}
