package stockpiles

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	resourcemodel "backend/model/stockpile_resources"
)

func TestListPagedWithTotal(t *testing.T) {
	r, db := newRepo(t)

	first := seedStockpile(t, db, "первый")
	second := seedStockpile(t, db, "второй")
	third := seedStockpile(t, db, "третий")

	items, total, err := r.ListPagedWithTotal(2, 0)
	if err != nil {
		t.Fatalf("ListPagedWithTotal первая страница: %v", err)
	}
	if total != 3 {
		t.Fatalf("total = %d, ожидается 3", total)
	}
	if len(items) != 2 || items[0].ID != first || items[1].ID != second {
		t.Fatalf("первая страница = %+v", items)
	}

	items, total, err = r.ListPagedWithTotal(2, 2)
	if err != nil {
		t.Fatalf("ListPagedWithTotal вторая страница: %v", err)
	}
	if total != 3 {
		t.Fatalf("total = %d, ожидается 3", total)
	}
	if len(items) != 1 || items[0].ID != third {
		t.Fatalf("вторая страница = %+v", items)
	}

	items, total, err = r.ListPagedWithTotal(2, 10)
	if err != nil {
		t.Fatalf("ListPagedWithTotal за пределами: %v", err)
	}
	if total != 3 {
		t.Fatalf("total = %d, ожидается 3", total)
	}
	if items == nil {
		t.Fatal("items = nil, ожидается пустой не-nil слайс")
	}
	if len(items) != 0 {
		t.Fatalf("items = %+v, ожидается пустой", items)
	}
}

func TestGetByIDClampsCorruptAggregate(t *testing.T) {
	r, db := newRepo(t)
	sp := seedStockpile(t, db, "склад")
	seedResource(t, db, sp, "minecraft:stone", resourcemodel.MaxResourceCount)
	seedResource(t, db, sp, "minecraft:stick", resourcemodel.MaxResourceCount)
	seedResource(t, db, sp, "minecraft:dirt", 5)

	got, err := r.GetByID(sp)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	wantCount := resourcemodel.MaxResourceCount*2 + 5
	if got.ItemCount != wantCount {
		t.Fatalf("ItemCount = %d, ожидается %d", got.ItemCount, wantCount)
	}
	if got.ItemTypeCount != 3 {
		t.Fatalf("ItemTypeCount = %d, ожидается 3", got.ItemTypeCount)
	}

	var stored int64
	var kind string
	if err := db.QueryRow(
		"SELECT item_count, typeof(item_count) FROM stockpile_resources WHERE stockpile_id = ? AND item_id = ?",
		sp, "minecraft:stone",
	).Scan(&stored, &kind); err != nil {
		t.Fatalf("прочитать поврежденную строку: %v", err)
	}
	if stored != resourcemodel.MaxResourceCount || kind != "integer" {
		t.Fatalf("исходная строка изменена: stored=%d kind=%q, ожидается %d integer", stored, kind, resourcemodel.MaxResourceCount)
	}

	items, err := r.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(items) != 1 || items[0].ItemCount != wantCount {
		t.Fatalf("List = %+v, ожидается ItemCount=%d", items, wantCount)
	}
}

func TestWithReadTxSnapshotStable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "snapshot.db")
	dsn := path + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"
	admin, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("открыть admin БД: %v", err)
	}
	t.Cleanup(func() { _ = admin.Close() })
	if _, err := admin.Exec("CREATE TABLE t (v INTEGER)"); err != nil {
		t.Fatalf("создать таблицу: %v", err)
	}
	if _, err := admin.Exec("INSERT INTO t (v) VALUES (1)"); err != nil {
		t.Fatalf("вставить начальное значение: %v", err)
	}

	reader, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("открыть reader БД: %v", err)
	}
	t.Cleanup(func() { _ = reader.Close() })

	var firstCount, secondCount int
	err = withReadTx(reader, func(conn *sql.Conn) error {
		if err := conn.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM t").Scan(&firstCount); err != nil {
			return err
		}
		if _, err := admin.Exec("INSERT INTO t (v) VALUES (2)"); err != nil {
			return err
		}
		return conn.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM t").Scan(&secondCount)
	})
	if err != nil {
		t.Fatalf("withReadTx: %v", err)
	}
	if firstCount != 1 || secondCount != 1 {
		t.Fatalf("снимок внутри транзакции = (%d, %d), ожидается (1, 1)", firstCount, secondCount)
	}

	var afterCount int
	if err := reader.QueryRow("SELECT COUNT(*) FROM t").Scan(&afterCount); err != nil {
		t.Fatalf("прочитать после транзакции: %v", err)
	}
	if afterCount != 2 {
		t.Fatalf("после транзакции count = %d, ожидается 2", afterCount)
	}
}
