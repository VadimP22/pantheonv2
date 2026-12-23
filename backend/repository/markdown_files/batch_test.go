package markdown_files

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetContentsByIDs(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)

	t.Run("несколько id и общий hash", func(t *testing.T) {
		firstContent := "# первый"
		firstHash := hashHex(firstContent)
		firstID, err := r.Create(firstHash, firstContent)
		if err != nil {
			t.Fatalf("Create первый: %v", err)
		}
		secondContent := "# второй"
		secondHash := hashHex(secondContent)
		secondID, err := r.Create(secondHash, secondContent)
		if err != nil {
			t.Fatalf("Create второй: %v", err)
		}
		sharedID, err := r.Create(firstHash, firstContent)
		if err != nil {
			t.Fatalf("Create общий: %v", err)
		}

		got, err := r.GetContentsByIDs([]int64{firstID, secondID, sharedID, firstID, 999})
		if err != nil {
			t.Fatalf("GetContentsByIDs: %v", err)
		}
		if len(got) != 3 {
			t.Fatalf("len = %d, ожидается 3 (%v)", len(got), got)
		}
		if got[firstID] != firstContent || got[secondID] != secondContent || got[sharedID] != firstContent {
			t.Fatalf("got = %v", got)
		}
		if _, ok := got[999]; ok {
			t.Fatal("отсутствующий id попал в результат")
		}
	})

	t.Run("пустой список", func(t *testing.T) {
		got, err := r.GetContentsByIDs(nil)
		if err != nil {
			t.Fatalf("GetContentsByIDs: %v", err)
		}
		if got == nil || len(got) != 0 {
			t.Fatalf("got = %#v, ожидается пустая не-nil map", got)
		}
	})

	t.Run("отсутствующий файл опускается", func(t *testing.T) {
		hash := hashHex("нет файла")
		res, err := db.Exec("INSERT INTO markdown_files (file_hash) VALUES (?)", hash)
		if err != nil {
			t.Fatalf("вставить строку: %v", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			t.Fatalf("id строки: %v", err)
		}
		got, err := r.GetContentsByIDs([]int64{id})
		if err != nil {
			t.Fatalf("GetContentsByIDs: %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("got = %v, ожидается пустая map", got)
		}
	})

	t.Run("legacy repair", func(t *testing.T) {
		originalContent := "старое содержимое"
		actualContent := "новое содержимое"
		originalHash := hashHex(originalContent)
		id, err := r.Create(originalHash, originalContent)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if err := os.WriteFile(filepath.Join(dir, originalHash+".md"), []byte(actualContent), 0o644); err != nil {
			t.Fatalf("перезаписать файл: %v", err)
		}

		got, err := r.GetContentsByIDs([]int64{id})
		if err != nil {
			t.Fatalf("GetContentsByIDs: %v", err)
		}
		if got[id] != actualContent {
			t.Fatalf("content = %q, ожидается %q", got[id], actualContent)
		}
		repaired, err := r.GetByID(id)
		if err != nil {
			t.Fatalf("GetByID после repair: %v", err)
		}
		if repaired.FileHash != hashHex(actualContent) || repaired.Content != actualContent {
			t.Fatalf("repaired = %+v", repaired)
		}
	})
}
