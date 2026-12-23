package item_completions

import (
	"net/http"
	"testing"

	"backend/dto"
)

func TestItemCompletionsNamesResponse(t *testing.T) {
	mux, db := newTestMux(t)
	insertItem(t, db, "ru", "minecraft:oak_log", "Дубовое брёвно")
	insertItem(t, db, "en", "minecraft:oak_log", "Oak Log")
	insertItem(t, db, "en", "minecraft:oak_planks", "Oak Planks")

	rec := do(t, mux, http.MethodPost, "/api/itemcompletions", `{"query":"oak","limit":10}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("статус = %d, ожидается 200", rec.Code)
	}
	got := decode[dto.ItemCompletionDTO](t, rec)
	if got.Count != 2 || len(got.Items) != 2 {
		t.Fatalf("ответ = %+v", got)
	}
	if got.Items[0] != "minecraft:oak_log" || got.Items[1] != "minecraft:oak_planks" {
		t.Fatalf("items = %v", got.Items)
	}
	if len(got.ItemNames) != 1 || got.ItemNames["minecraft:oak_log"] != "Дубовое брёвно" {
		t.Fatalf("item_names = %v, ожидается только ru-имя oak_log", got.ItemNames)
	}
	if _, ok := got.ItemNames["minecraft:oak_planks"]; ok {
		t.Fatalf("item_names содержит имя без ru: %v", got.ItemNames)
	}
}

func TestItemCompletionsEmptyResponse(t *testing.T) {
	mux, _ := newTestMux(t)
	rec := do(t, mux, http.MethodPost, "/api/itemcompletions", `{"query":"zzzz","limit":10}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("статус = %d, ожидается 200", rec.Code)
	}
	got := decode[dto.ItemCompletionDTO](t, rec)
	if got.Items == nil || len(got.Items) != 0 || got.Count != 0 || len(got.ItemNames) != 0 {
		t.Fatalf("ответ = %+v", got)
	}
}
