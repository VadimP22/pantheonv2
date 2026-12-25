package stockpile_resources

import (
	"net/http"
	"testing"
)

func TestSoftDeleteStockpileResourcesController(t *testing.T) {
	mux, db := newTestMux(t)
	sp := insertStockpile(t, db)
	insertItem(t, db, "minecraft:stick", "Палка")
	if _, err := db.Exec("INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, 'minecraft:stick', 5)", sp); err != nil {
		t.Fatalf("вставить ресурс: %v", err)
	}
	if _, err := db.Exec("UPDATE stockpiles SET deleted = 1 WHERE id = ?", sp); err != nil {
		t.Fatalf("мягко удалить склад: %v", err)
	}

	if rec := do(t, mux, http.MethodGet, "/api/stockpiles/"+itoa(sp)+"/resources", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("GET ресурсов удалённого склада = %d, ожидается 404", rec.Code)
	}
	if rec := do(t, mux, http.MethodPost, "/api/stockpiles/"+itoa(sp)+"/resources/deposit", `{"item_id":"minecraft:stick","count":1}`); rec.Code != http.StatusNotFound {
		t.Fatalf("Deposit в удалённый склад = %d, ожидается 404", rec.Code)
	}
	if rec := do(t, mux, http.MethodPost, "/api/stockpiles/"+itoa(sp)+"/resources/withdraw", `{"item_id":"minecraft:stick","count":1}`); rec.Code != http.StatusNotFound {
		t.Fatalf("Withdraw из удалённого склада = %d, ожидается 404", rec.Code)
	}
}
