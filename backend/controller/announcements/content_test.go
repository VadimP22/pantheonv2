package announcements

import (
	"net/http"
	"testing"

	"backend/dto"
)

func TestAnnouncementsListContent(t *testing.T) {
	mux, _, _ := newTestMuxWithDir(t)

	createRec := do(t, mux, http.MethodPost, "/api/announcements",
		`{"title":"С контентом","description":"Описание","content":"# Текст"}`)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("статус создания = %d", createRec.Code)
	}
	created := decode[dto.AnnouncementDTO](t, createRec)
	if created.Content != nil {
		t.Fatalf("POST вернул content = %q", *created.Content)
	}

	listRec := do(t, mux, http.MethodGet, "/api/announcements", "")
	if listRec.Code != http.StatusOK {
		t.Fatalf("статус списка = %d", listRec.Code)
	}
	items := decode[[]dto.AnnouncementDTO](t, listRec)
	if len(items) != 1 || items[0].Content == nil || *items[0].Content != "# Текст" {
		t.Fatalf("items = %+v, ожидается content=# Текст", items)
	}

	getRec := do(t, mux, http.MethodGet, "/api/announcements/"+itoa(items[0].ID), "")
	if getRec.Code != http.StatusOK {
		t.Fatalf("статус GET = %d", getRec.Code)
	}
	got := decode[dto.AnnouncementDTO](t, getRec)
	if got.Content != nil {
		t.Fatalf("GET вернул content = %q", *got.Content)
	}

	updateRec := do(t, mux, http.MethodPut, "/api/announcements/"+itoa(items[0].ID), `{"title":"Новое"}`)
	if updateRec.Code != http.StatusOK {
		t.Fatalf("статус PUT = %d", updateRec.Code)
	}
	updated := decode[dto.AnnouncementDTO](t, updateRec)
	if updated.Content != nil {
		t.Fatalf("PUT вернул content = %q", *updated.Content)
	}
}

func TestAnnouncementsListEmpty(t *testing.T) {
	mux, _ := newTestMux(t)
	rec := do(t, mux, http.MethodGet, "/api/announcements", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("статус = %d", rec.Code)
	}
	if body := rec.Body.String(); body != "[]\n" && body != "[]" {
		t.Fatalf("body = %q, ожидается []", body)
	}
}
