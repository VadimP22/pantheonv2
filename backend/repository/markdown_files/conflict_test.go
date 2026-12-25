package markdown_files

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"backend/internal/testdb"
)

func openConflictDB(t *testing.T, path, query string) *sql.DB {
	t.Helper()
	dsn := path
	if query != "" {
		dsn += "?" + query
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("открыть БД %q: %v", dsn, err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})
	return db
}

func beginExclusiveLock(t *testing.T, path, statement string) (*sql.Conn, func()) {
	t.Helper()
	lockDB := openConflictDB(t, path, "_pragma=busy_timeout(5000)")
	lockDB.SetMaxOpenConns(1)
	conn, err := lockDB.Conn(context.Background())
	if err != nil {
		t.Fatalf("соединение блокировки: %v", err)
	}
	if _, err := conn.ExecContext(context.Background(), statement); err != nil {
		_ = conn.Close()
		t.Fatalf("взять блокировку %s: %v", statement, err)
	}
	released := false
	release := func() {
		if released {
			return
		}
		released = true
		if _, err := conn.ExecContext(context.Background(), "ROLLBACK"); err != nil {
			_ = conn.Close()
			t.Fatalf("снять блокировку: %v", err)
		}
		_ = conn.Close()
	}
	t.Cleanup(release)
	return conn, release
}

func TestMarkdownBusyExhaustionReturnsConflict(t *testing.T) {
	cases := []struct {
		name   string
		txlock string
	}{
		{"immediate", "&_txlock=immediate"},
		{"deferred", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "conflict.db")
			admin := openConflictDB(t, path, "_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
			admin.SetMaxOpenConns(1)
			if _, err := admin.Exec(
				"CREATE TABLE markdown_files (id INTEGER PRIMARY KEY AUTOINCREMENT, file_hash TEXT NOT NULL DEFAULT '', deleted INTEGER NOT NULL DEFAULT 0 CHECK (deleted IN (0, 1)))",
			); err != nil {
				t.Fatalf("создать схему: %v", err)
			}
			svcDB := openConflictDB(t, path, "_pragma=journal_mode(WAL)&_pragma=busy_timeout(50)"+tc.txlock)
			svcDB.SetMaxOpenConns(4)
			repo := New(svcDB, dir)

			oldContent := "старое"
			oldHash := hashHex(oldContent)
			oldID, err := repo.Create(oldHash, oldContent)
			if err != nil {
				t.Fatalf("начальный Create: %v", err)
			}

			_, release := beginExclusiveLock(t, path, "BEGIN IMMEDIATE")

			newContent := "новое под блокировкой"
			newHash := hashHex(newContent)
			if _, err := repo.Create(newHash, newContent); !errors.Is(err, ErrConflict) {
				t.Fatalf("Create под блокировкой: err = %v, ожидается ErrConflict", err)
			}
			if _, err := os.Stat(filepath.Join(dir, newHash+".md")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("файл остался после ErrConflict Create: %v", err)
			}
			var count int
			if err := admin.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE file_hash = ?", newHash).Scan(&count); err != nil {
				t.Fatalf("посчитать строки нового хэша: %v", err)
			}
			if count != 0 {
				t.Fatalf("строк нового хэша = %d, ожидается 0", count)
			}

			updatedContent := "обновление под блокировкой"
			updatedHash := hashHex(updatedContent)
			ok, err := repo.Update(oldID, updatedContent)
			if !errors.Is(err, ErrConflict) {
				t.Fatalf("Update под блокировкой: err = %v, ожидается ErrConflict", err)
			}
			if ok {
				t.Fatal("Update вернул true при ErrConflict")
			}
			var currentHash string
			if err := admin.QueryRow("SELECT file_hash FROM markdown_files WHERE id = ?", oldID).Scan(&currentHash); err != nil {
				t.Fatalf("прочитать file_hash: %v", err)
			}
			if currentHash != oldHash {
				t.Fatalf("file_hash = %q, ожидается %q", currentHash, oldHash)
			}
			if _, err := os.Stat(filepath.Join(dir, oldHash+".md")); err != nil {
				t.Fatalf("старый файл пропал после ErrConflict Update: %v", err)
			}
			if _, err := os.Stat(filepath.Join(dir, updatedHash+".md")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("новый файл остался после ErrConflict Update: %v", err)
			}

			release()

			if _, err := repo.Create(newHash, newContent); err != nil {
				t.Fatalf("Create после снятия блокировки: %v", err)
			}
			ok, err = repo.Update(oldID, updatedContent)
			if err != nil {
				t.Fatalf("Update после снятия блокировки: %v", err)
			}
			if !ok {
				t.Fatal("Update после снятия блокировки вернул false")
			}
			if _, err := os.Stat(filepath.Join(dir, oldHash+".md")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("старый файл не удалён после успешного Update: %v", err)
			}
		})
	}
}

func TestMarkdownReadBusyExhaustionReturnsConflict(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "read_conflict.db")
	repoDB := openConflictDB(t, path, "_pragma=busy_timeout(30)")
	repoDB.SetMaxOpenConns(2)
	if _, err := repoDB.Exec(
		"CREATE TABLE markdown_files (id INTEGER PRIMARY KEY AUTOINCREMENT, file_hash TEXT NOT NULL DEFAULT '', deleted INTEGER NOT NULL DEFAULT 0 CHECK (deleted IN (0, 1)))",
	); err != nil {
		t.Fatalf("создать схему: %v", err)
	}
	repo := New(repoDB, dir)
	content := "контент"
	id, err := repo.Create(hashHex(content), content)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	_, release := beginExclusiveLock(t, path, "BEGIN EXCLUSIVE")

	if _, err := repo.GetByID(id); !errors.Is(err, ErrConflict) {
		t.Fatalf("GetByID под блокировкой: err = %v, ожидается ErrConflict", err)
	}
	if _, err := repo.Exists(id); !errors.Is(err, ErrConflict) {
		t.Fatalf("Exists под блокировкой: err = %v, ожидается ErrConflict", err)
	}
	if _, err := repo.GetContentsByIDs([]int64{id}); !errors.Is(err, ErrConflict) {
		t.Fatalf("GetContentsByIDs под блокировкой: err = %v, ожидается ErrConflict", err)
	}

	release()

	got, err := repo.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID после снятия блокировки: %v", err)
	}
	if got.Content != content {
		t.Fatalf("Content = %q, ожидается %q", got.Content, content)
	}
	contents, err := repo.GetContentsByIDs([]int64{id})
	if err != nil {
		t.Fatalf("GetContentsByIDs после снятия блокировки: %v", err)
	}
	if contents[id] != content {
		t.Fatalf("contents = %v, ожидается content %q", contents, content)
	}
}

func TestWithWriteTxUniqueErrorReturnsConflict(t *testing.T) {
	db := testdb.New(t)
	if _, err := db.Exec("CREATE TABLE unique_probe (id INTEGER PRIMARY KEY, value TEXT UNIQUE)"); err != nil {
		t.Fatalf("создать таблицу: %v", err)
	}
	if _, err := db.Exec("INSERT INTO unique_probe (value) VALUES ('a')"); err != nil {
		t.Fatalf("вставить значение: %v", err)
	}
	calls := 0
	_, err := withWriteTx(db, "begin probe", "commit probe", "probe", func(tx *sql.Tx) (int, error) {
		calls++
		_, err := tx.Exec("INSERT INTO unique_probe (value) VALUES ('a')")
		return 0, err
	})
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v, ожидается ErrConflict", err)
	}
	if calls != 1 {
		t.Fatalf("calls = %d, ожидается 1", calls)
	}
}
