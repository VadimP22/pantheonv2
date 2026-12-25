package markdown_files

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSoftDeleteMarkdownFileRepository(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)
	content := "удаляемый markdown"
	sum := sha256.Sum256([]byte(content))
	hash := hex.EncodeToString(sum[:])
	id, err := r.Create(hash, content)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := db.Exec("UPDATE markdown_files SET deleted = 1 WHERE id = ?", id); err != nil {
		t.Fatalf("мягко удалить markdown: %v", err)
	}
	if _, err := r.GetByID(id); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("GetByID удалённого: %v, ожидается sql.ErrNoRows", err)
	}
	exists, err := r.Exists(id)
	if err != nil || exists {
		t.Fatalf("Exists удалённого = %v (err=%v), ожидается false", exists, err)
	}
	if ok, err := r.Update(id, "новый"); err != nil || ok {
		t.Fatalf("Update удалённого = %v (err=%v), ожидается false", ok, err)
	}
	contents, err := r.GetContentsByIDs([]int64{id})
	if err != nil {
		t.Fatalf("GetContentsByIDs: %v", err)
	}
	if _, found := contents[id]; found {
		t.Fatalf("GetContentsByIDs вернул удалённый markdown: %+v", contents)
	}
	if _, err := os.Stat(filepath.Join(dir, hash+".md")); err != nil {
		t.Fatalf("файл удалён: %v", err)
	}
}
