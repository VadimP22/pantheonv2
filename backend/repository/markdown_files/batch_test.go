package markdown_files

import (
	"os"
	"path/filepath"
	"strings"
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

	t.Run("ошибка repair пробрасывается", func(t *testing.T) {
		dir := t.TempDir()
		r, db := newRepo(t, dir)
		originalContent := "исходное"
		actualContent := "новое полное содержимое"
		originalHash := hashHex(originalContent)
		id, err := r.Create(originalHash, originalContent)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if err := os.WriteFile(filepath.Join(dir, originalHash+".md"), []byte(actualContent), 0o644); err != nil {
			t.Fatalf("перезаписать файл: %v", err)
		}
		if _, err := db.Exec("CREATE TRIGGER fail_repair BEFORE UPDATE ON markdown_files BEGIN SELECT RAISE(ABORT, 'repair failed'); END"); err != nil {
			t.Fatalf("создать триггер: %v", err)
		}
		got, err := r.GetContentsByIDs([]int64{id})
		if err == nil {
			t.Fatalf("GetContentsByIDs не вернул ошибку repair, got=%v", got)
		}
		if !strings.Contains(err.Error(), "repair failed") {
			t.Fatalf("неожиданная ошибка repair: %v", err)
		}
	})

	t.Run("ошибка чтения не NotExist пробрасывается", func(t *testing.T) {
		dir := t.TempDir()
		r, _ := newRepo(t, dir)
		content := "каталог вместо файла"
		hash := hashHex(content)
		id, err := r.Create(hash, content)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		path := filepath.Join(dir, hash+".md")
		if err := os.Remove(path); err != nil {
			t.Fatalf("удалить файл: %v", err)
		}
		if err := os.Mkdir(path, 0o755); err != nil {
			t.Fatalf("создать каталог на месте файла: %v", err)
		}
		if _, err := r.GetContentsByIDs([]int64{id}); err == nil {
			t.Fatal("GetContentsByIDs не вернул ошибку чтения")
		}
	})
}

func TestGetContentsByIDsChunking(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)

	contents := []string{"# один", "# два", "# три"}
	hashes := make([]string, len(contents))
	expected := make(map[int64]string)
	ids := make([]int64, 0, 1205)
	for i, content := range contents {
		hashes[i] = hashHex(content)
		id, err := r.Create(hashes[i], content)
		if err != nil {
			t.Fatalf("Create %d: %v", i, err)
		}
		expected[id] = content
		ids = append(ids, id)
	}

	const total = 1205
	for i := len(ids); i < total; i++ {
		content := contents[i%len(contents)]
		res, err := db.Exec("INSERT INTO markdown_files (file_hash) VALUES (?)", hashes[i%len(hashes)])
		if err != nil {
			t.Fatalf("вставить строку %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			t.Fatalf("id строки %d: %v", i, err)
		}
		expected[id] = content
		ids = append(ids, id)
	}

	input := make([]int64, 0, len(ids)+10)
	input = append(input, ids...)
	input = append(input, ids[0], ids[600], ids[len(ids)-1], 999999, 0, -1)

	got, err := r.GetContentsByIDs(input)
	if err != nil {
		t.Fatalf("GetContentsByIDs: %v", err)
	}
	if len(got) != total {
		t.Fatalf("len(got) = %d, ожидается %d", len(got), total)
	}
	for id, content := range expected {
		if got[id] != content {
			t.Fatalf("id %d: content = %q, ожидается %q", id, got[id], content)
		}
	}
	if _, ok := got[999999]; ok {
		t.Fatal("отсутствующий id попал в результат")
	}
}
