package announcements

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"backend/dto"
	markmodel "backend/model/markdown_files"
)

func TestAnnouncementsUpdateContent(t *testing.T) {
	t.Run("title description и content", func(t *testing.T) {
		mux, db, dir := newTestMuxWithDir(t)
		createRec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"Старое","description":"Старое описание","content":"старый"}`)
		if createRec.Code != http.StatusCreated {
			t.Fatalf("статус создания = %d (body=%q)", createRec.Code, createRec.Body.String())
		}
		created := decode[dto.AnnouncementDTO](t, createRec)

		updateRec := do(t, mux, http.MethodPut, "/api/announcements/"+itoa(created.ID), `{"title":"Новое","description":"Новое описание","content":"# Новый markdown"}`)
		if updateRec.Code != http.StatusOK {
			t.Fatalf("статус обновления = %d (body=%q)", updateRec.Code, updateRec.Body.String())
		}
		updated := decode[dto.AnnouncementDTO](t, updateRec)
		if updated.ID != created.ID || updated.Title != "Новое" || updated.Description != "Новое описание" {
			t.Fatalf("updated = %+v", updated)
		}
		if updated.MarkdownFileID == created.MarkdownFileID || updated.MarkdownFileID <= 0 {
			t.Fatalf("MarkdownFileID = %d, ожидается новый id вместо %d", updated.MarkdownFileID, created.MarkdownFileID)
		}
		if updated.Content != nil {
			t.Fatalf("PUT вернул content = %q", *updated.Content)
		}

		mdRec := do(t, mux, http.MethodGet, "/api/markdownfiles/"+itoa(updated.MarkdownFileID), "")
		if mdRec.Code != http.StatusOK {
			t.Fatalf("статус markdown = %d", mdRec.Code)
		}
		md := decode[dto.MarkdownFileDTO](t, mdRec)
		if md.Content != "# Новый markdown" {
			t.Fatalf("markdown = %+v", md)
		}
		listRec := do(t, mux, http.MethodGet, "/api/announcements", "")
		if listRec.Code != http.StatusOK {
			t.Fatalf("статус списка = %d", listRec.Code)
		}
		items := decode[[]dto.AnnouncementDTO](t, listRec)
		if len(items) != 1 || items[0].Content == nil || *items[0].Content != "# Новый markdown" {
			t.Fatalf("items = %+v", items)
		}
		if countRows(t, db, "markdown_files") != 1 {
			t.Fatalf("markdown_files = %d, ожидается 1", countRows(t, db, "markdown_files"))
		}
		if _, err := os.Stat(filepath.Join(dir, sha256Hex("старый")+".md")); !os.IsNotExist(err) {
			t.Fatalf("старый файл не удалён: %v", err)
		}
		if _, err := os.Stat(filepath.Join(dir, sha256Hex("# Новый markdown")+".md")); err != nil {
			t.Fatalf("новый файл отсутствует: %v", err)
		}
	})

	t.Run("только content", func(t *testing.T) {
		mux, _, _ := newTestMuxWithDir(t)
		createRec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"Заголовок","description":"Описание","content":"старый"}`)
		if createRec.Code != http.StatusCreated {
			t.Fatalf("статус создания = %d", createRec.Code)
		}
		created := decode[dto.AnnouncementDTO](t, createRec)

		updateRec := do(t, mux, http.MethodPut, "/api/announcements/"+itoa(created.ID), `{"content":"только контент"}`)
		if updateRec.Code != http.StatusOK {
			t.Fatalf("статус обновления = %d (body=%q)", updateRec.Code, updateRec.Body.String())
		}
		updated := decode[dto.AnnouncementDTO](t, updateRec)
		if updated.Title != "Заголовок" || updated.Description != "Описание" || updated.MarkdownFileID == created.MarkdownFileID {
			t.Fatalf("updated = %+v", updated)
		}
		mdRec := do(t, mux, http.MethodGet, "/api/markdownfiles/"+itoa(updated.MarkdownFileID), "")
		md := decode[dto.MarkdownFileDTO](t, mdRec)
		if md.Content != "только контент" {
			t.Fatalf("markdown = %+v", md)
		}
	})
}

func TestAnnouncementsUpdateContentErrors(t *testing.T) {
	t.Run("content и markdown_file_id одновременно", func(t *testing.T) {
		mux, db, dir := newTestMuxWithDir(t)
		createRec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"Заголовок","content":"старый"}`)
		created := decode[dto.AnnouncementDTO](t, createRec)
		body := `{"content":"новый","markdown_file_id":` + itoa(created.MarkdownFileID) + `}`
		rec := do(t, mux, http.MethodPut, "/api/announcements/"+itoa(created.ID), body)
		assertAnnouncementError(t, rec, http.StatusBadRequest, "укажите что-то одно: content или markdown_file_id")
		if countRows(t, db, "markdown_files") != 1 {
			t.Fatalf("markdown_files = %d, ожидается 1", countRows(t, db, "markdown_files"))
		}
		if _, err := os.Stat(filepath.Join(dir, sha256Hex("новый")+".md")); !os.IsNotExist(err) {
			t.Fatalf("файл создан при невалидной комбинации: %v", err)
		}
	})

	t.Run("oversized content", func(t *testing.T) {
		mux, db, dir := newTestMuxWithDir(t)
		createRec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"Заголовок","content":"старый"}`)
		created := decode[dto.AnnouncementDTO](t, createRec)
		content := strings.Repeat("a", markmodel.MaxContentBytes+1)
		rec := do(t, mux, http.MethodPut, "/api/announcements/"+itoa(created.ID), `{"content":"`+content+`"}`)
		assertAnnouncementError(t, rec, http.StatusBadRequest, "некорректные данные")
		if countRows(t, db, "markdown_files") != 1 {
			t.Fatalf("markdown_files = %d, ожидается 1", countRows(t, db, "markdown_files"))
		}
		if _, err := os.Stat(filepath.Join(dir, sha256Hex(content)+".md")); !os.IsNotExist(err) {
			t.Fatalf("файл создан при превышении размера: %v", err)
		}
	})

	t.Run("битый json и неверный тип content", func(t *testing.T) {
		mux, _, _ := newTestMuxWithDir(t)
		createRec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"Заголовок","content":"старый"}`)
		created := decode[dto.AnnouncementDTO](t, createRec)
		for _, body := range []string{`{`, `{"content":123}`} {
			rec := do(t, mux, http.MethodPut, "/api/announcements/"+itoa(created.ID), body)
			assertAnnouncementError(t, rec, http.StatusBadRequest, "некорректный запрос")
		}
	})

	t.Run("пустой title с content", func(t *testing.T) {
		mux, _, _ := newTestMuxWithDir(t)
		createRec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"Заголовок","content":"старый"}`)
		created := decode[dto.AnnouncementDTO](t, createRec)
		rec := do(t, mux, http.MethodPut, "/api/announcements/"+itoa(created.ID), `{"title":"   ","content":"новый"}`)
		assertAnnouncementError(t, rec, http.StatusBadRequest, "некорректные данные")
	})

	t.Run("отсутствующее объявление", func(t *testing.T) {
		mux, db, dir := newTestMuxWithDir(t)
		rec := do(t, mux, http.MethodPut, "/api/announcements/999", `{"content":"новый"}`)
		assertAnnouncementError(t, rec, http.StatusNotFound, "объявление не найдено")
		if countRows(t, db, "markdown_files") != 0 {
			t.Fatalf("markdown_files = %d, ожидается 0", countRows(t, db, "markdown_files"))
		}
		if names := dirNames(t, dir); len(names) != 0 {
			t.Fatalf("остались файлы: %v", names)
		}
	})

	t.Run("неизвестный markdown_file_id", func(t *testing.T) {
		mux, _, _ := newTestMuxWithDir(t)
		createRec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"Заголовок","content":"старый"}`)
		created := decode[dto.AnnouncementDTO](t, createRec)
		rec := do(t, mux, http.MethodPut, "/api/announcements/"+itoa(created.ID), `{"markdown_file_id":999}`)
		assertAnnouncementError(t, rec, http.StatusBadRequest, "некорректные данные")
	})

	t.Run("пустое тело", func(t *testing.T) {
		mux, _, _ := newTestMuxWithDir(t)
		createRec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"Заголовок","content":"старый"}`)
		created := decode[dto.AnnouncementDTO](t, createRec)
		rec := do(t, mux, http.MethodPut, "/api/announcements/"+itoa(created.ID), `{}`)
		assertAnnouncementError(t, rec, http.StatusBadRequest, "некорректные данные")
	})
}

func TestAnnouncementsUpdateContentSharedReference(t *testing.T) {
	mux, db, dir := newTestMuxWithDir(t)
	mdRec := do(t, mux, http.MethodPost, "/api/markdownfiles", `{"content":"общий"}`)
	if mdRec.Code != http.StatusCreated {
		t.Fatalf("статус markdown = %d", mdRec.Code)
	}
	md := decode[dto.MarkdownFileDTO](t, mdRec)
	firstRec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"Первое","markdown_file_id":`+itoa(md.ID)+`}`)
	secondRec := do(t, mux, http.MethodPost, "/api/announcements", `{"title":"Второе","markdown_file_id":`+itoa(md.ID)+`}`)
	if firstRec.Code != http.StatusCreated || secondRec.Code != http.StatusCreated {
		t.Fatalf("статусы создания: %d %d", firstRec.Code, secondRec.Code)
	}
	first := decode[dto.AnnouncementDTO](t, firstRec)
	second := decode[dto.AnnouncementDTO](t, secondRec)

	updateRec := do(t, mux, http.MethodPut, "/api/announcements/"+itoa(first.ID), `{"content":"новый"}`)
	if updateRec.Code != http.StatusOK {
		t.Fatalf("статус обновления = %d (body=%q)", updateRec.Code, updateRec.Body.String())
	}
	updated := decode[dto.AnnouncementDTO](t, updateRec)
	if updated.MarkdownFileID == md.ID {
		t.Fatalf("ожидался новый markdown id")
	}
	listRec := do(t, mux, http.MethodGet, "/api/announcements", "")
	items := decode[[]dto.AnnouncementDTO](t, listRec)
	byID := make(map[int64]dto.AnnouncementDTO, len(items))
	for _, item := range items {
		byID[item.ID] = item
	}
	if got := byID[second.ID]; got.MarkdownFileID != md.ID || got.Content == nil || *got.Content != "общий" {
		t.Fatalf("второе объявление изменилось: %+v", got)
	}
	if got := byID[first.ID]; got.Content == nil || *got.Content != "новый" {
		t.Fatalf("первое объявление = %+v", got)
	}
	oldMDRec := do(t, mux, http.MethodGet, "/api/markdownfiles/"+itoa(md.ID), "")
	oldMD := decode[dto.MarkdownFileDTO](t, oldMDRec)
	if oldMD.Content != "общий" {
		t.Fatalf("общий markdown изменён: %+v", oldMD)
	}
	if countRows(t, db, "markdown_files") != 2 {
		t.Fatalf("markdown_files = %d, ожидается 2", countRows(t, db, "markdown_files"))
	}
	if _, err := os.Stat(filepath.Join(dir, sha256Hex("общий")+".md")); err != nil {
		t.Fatalf("общий файл удалён: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, sha256Hex("новый")+".md")); err != nil {
		t.Fatalf("новый файл отсутствует: %v", err)
	}
}
