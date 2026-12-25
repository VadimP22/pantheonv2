package stockpiles

import (
	"database/sql"
	"net/http"
	"testing"

	"backend/dto"
)

func TestStockpilesDeleteControllerSoftDeletes(t *testing.T) {
	mux, db := newTestMux(t)
	id := insertStockpile(t, db, "Склад")
	res, err := db.Exec("INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, 'minecraft:stick', 5)", id)
	if err != nil {
		t.Fatalf("вставить ресурс: %v", err)
	}
	resourceID, _ := res.LastInsertId()
	taskRes, err := db.Exec("INSERT INTO tasks (name, icon_item_name, is_checkbox, stockpile_id) VALUES ('Задача', 'minecraft:stick', 1, ?)", id)
	if err != nil {
		t.Fatalf("вставить задачу: %v", err)
	}
	taskID, _ := taskRes.LastInsertId()

	if rec := do(t, mux, http.MethodDelete, "/api/stockpiles/"+itoa(id), ""); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE = %d, ожидается 204", rec.Code)
	}
	if rec := do(t, mux, http.MethodDelete, "/api/stockpiles/"+itoa(id), ""); rec.Code != http.StatusNoContent {
		t.Fatalf("повторный DELETE = %d, ожидается 204", rec.Code)
	}
	if rec := do(t, mux, http.MethodDelete, "/api/stockpiles/999", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE отсутствующего = %d, ожидается 204", rec.Code)
	}
	if rec := do(t, mux, http.MethodGet, "/api/stockpiles/"+itoa(id), ""); rec.Code != http.StatusNotFound {
		t.Fatalf("GET удалённого склада = %d, ожидается 404", rec.Code)
	}
	listRec := do(t, mux, http.MethodGet, "/api/stockpiles", "")
	if listRec.Code != http.StatusOK {
		t.Fatalf("GET списка = %d", listRec.Code)
	}
	page := decode[dto.StockpilePageDTO](t, listRec)
	if page.Total != 0 || len(page.Items) != 0 {
		t.Fatalf("список содержит удалённый склад: %+v", page)
	}

	var spDeleted, resDeleted int
	var taskStockpile sql.NullInt64
	if err := db.QueryRow("SELECT deleted FROM stockpiles WHERE id = ?", id).Scan(&spDeleted); err != nil {
		t.Fatalf("прочитать склад: %v", err)
	}
	if err := db.QueryRow("SELECT deleted FROM stockpile_resources WHERE id = ?", resourceID).Scan(&resDeleted); err != nil {
		t.Fatalf("прочитать ресурс: %v", err)
	}
	if err := db.QueryRow("SELECT stockpile_id FROM tasks WHERE id = ?", taskID).Scan(&taskStockpile); err != nil {
		t.Fatalf("прочитать задачу: %v", err)
	}
	if spDeleted != 1 || resDeleted != 1 || taskStockpile.Valid {
		t.Fatalf("spDeleted=%d resDeleted=%d taskStockpile=%v", spDeleted, resDeleted, taskStockpile)
	}
}
