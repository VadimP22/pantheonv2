package markdown_files

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateBeginFailure(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)
	if err := db.Close(); err != nil {
		t.Fatalf("закрыть БД: %v", err)
	}
	content := "содержимое при закрытой БД"

	id, err := r.Create(hashHex(content), content)
	if err == nil {
		t.Fatal("Create не вернул ошибку при закрытой БД")
	}
	if id != 0 {
		t.Fatalf("id = %d, ожидается 0", id)
	}
	if !strings.Contains(err.Error(), "begin create markdown file") {
		t.Fatalf("неожиданная ошибка Create: %v", err)
	}
	entries, readErr := os.ReadDir(dir)
	if readErr != nil {
		t.Fatalf("прочитать каталог: %v", readErr)
	}
	if len(entries) != 0 {
		t.Fatalf("созданы файлы при ошибке Begin: %v", entries)
	}
	if names := tempFileNames(t, dir); len(names) != 0 {
		t.Fatalf("остались временные файлы: %v", names)
	}
}

func TestUpdateBeginFailure(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)
	if err := db.Close(); err != nil {
		t.Fatalf("закрыть БД: %v", err)
	}

	updated, err := r.Update(1, "новое содержимое")
	if err == nil {
		t.Fatal("Update не вернул ошибку при закрытой БД")
	}
	if updated {
		t.Fatal("Update вернул true при ошибке Begin")
	}
	if !strings.Contains(err.Error(), "begin update markdown file 1") {
		t.Fatalf("неожиданная ошибка Update: %v", err)
	}
	entries, readErr := os.ReadDir(dir)
	if readErr != nil {
		t.Fatalf("прочитать каталог: %v", readErr)
	}
	if len(entries) != 0 {
		t.Fatalf("созданы файлы при ошибке Begin: %v", entries)
	}
	if names := tempFileNames(t, dir); len(names) != 0 {
		t.Fatalf("остались временные файлы: %v", names)
	}
}

func TestUpdateRollsBackWhenEnsureFileFails(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)
	oldContent := "старое содержимое"
	newContent := "новое содержимое"
	oldHash := hashHex(oldContent)
	newHash := hashHex(newContent)

	id, err := r.Create(oldHash, oldContent)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	blockedPath := filepath.Join(dir, newHash+".md")
	if err := os.Mkdir(blockedPath, 0o755); err != nil {
		t.Fatalf("создать каталог-блокировщик: %v", err)
	}
	keepPath := filepath.Join(blockedPath, "keep")
	if err := os.WriteFile(keepPath, []byte("keep"), 0o644); err != nil {
		t.Fatalf("создать файл внутри каталога-блокировщика: %v", err)
	}

	updated, err := r.Update(id, newContent)
	if err == nil {
		t.Fatal("Update не вернул ошибку ensureFile")
	}
	if updated {
		t.Fatal("Update вернул true при ошибке ensureFile")
	}
	if !strings.Contains(err.Error(), fmt.Sprintf("update markdown file %d", id)) {
		t.Fatalf("неожиданная ошибка Update: %v", err)
	}
	if !strings.Contains(err.Error(), fmt.Sprintf(`read markdown file "%s"`, newHash)) {
		t.Fatalf("неожиданная ошибка Update: %v", err)
	}

	var storedHash string
	if err := db.QueryRow("SELECT file_hash FROM markdown_files WHERE id = ?", id).Scan(&storedHash); err != nil {
		t.Fatalf("прочитать file_hash: %v", err)
	}
	if storedHash != oldHash {
		t.Fatalf("file_hash = %q, ожидается %q", storedHash, oldHash)
	}
	oldData, err := os.ReadFile(filepath.Join(dir, oldHash+".md"))
	if err != nil {
		t.Fatalf("прочитать старый файл: %v", err)
	}
	if string(oldData) != oldContent {
		t.Fatalf("старый файл = %q, ожидается %q", string(oldData), oldContent)
	}
	got, err := r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.FileHash != oldHash || got.Content != oldContent {
		t.Fatalf("GetByID = %+v, ожидается FileHash=%q Content=%q", *got, oldHash, oldContent)
	}
	if _, statErr := os.Stat(keepPath); statErr != nil {
		t.Fatalf("каталог-блокировщик изменён: %v", statErr)
	}
	if names := tempFileNames(t, dir); len(names) != 0 {
		t.Fatalf("остались временные файлы: %v", names)
	}
}

func TestCreateInsertFailureCleanupErrorJoined(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)
	content := "содержимое для insert join"
	hash := hashHex(content)
	path := r.filePath(hash)
	resetRepairDirProbe()
	body := fmt.Sprintf(
		"SELECT test_markdown_repair_replace_with_dir('%s'); SELECT RAISE(ABORT, 'create insert failed');",
		quoteSQL(path),
	)
	createTrigger(t, db, "create_insert_repair_join", "BEFORE INSERT ON markdown_files", body)

	id, err := r.Create(hash, content)
	if err == nil {
		t.Fatal("Create не вернул объединённую ошибку INSERT")
	}
	if id != 0 {
		t.Fatalf("id = %d, ожидается 0", id)
	}
	for _, part := range []string{
		"create markdown file:",
		"insert markdown file:",
		"create insert failed",
		fmt.Sprintf(`remove markdown file "%s"`, hash),
	} {
		if !strings.Contains(err.Error(), part) {
			t.Fatalf("ошибка %q не содержит %q", err.Error(), part)
		}
	}
	calls := snapshotRepairDirProbe()
	if len(calls) == 0 || calls[0].path != path || !calls[0].exists {
		t.Fatalf("UDF-проба не подтвердила создание файла до INSERT: %+v", calls)
	}
	if info, statErr := os.Stat(path); statErr != nil || !info.IsDir() {
		t.Fatalf("ожидался каталог-остаток после ошибки очистки: info=%v err=%v", info, statErr)
	}
	if _, statErr := os.Stat(filepath.Join(path, "keep")); statErr != nil {
		t.Fatalf("содержимое каталога-остатка не должно удаляться: %v", statErr)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&count); err != nil {
		t.Fatalf("посчитать строки markdown_files: %v", err)
	}
	if count != 0 {
		t.Fatalf("строк в markdown_files = %d, ожидается 0", count)
	}
	if names := tempFileNames(t, dir); len(names) != 0 {
		t.Fatalf("остались временные файлы: %v", names)
	}
}

func TestCreateCommitFailureCleanupErrorJoined(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)
	content := "содержимое для commit join"
	hash := hashHex(content)
	path := r.filePath(hash)
	setupDeferredCreateFailure(t, db)
	resetRepairDirProbe()
	body := fmt.Sprintf("SELECT test_markdown_repair_replace_with_dir('%s');", quoteSQL(path))
	createTrigger(t, db, "create_commit_repair_replace", "AFTER INSERT ON markdown_files", body)

	id, err := r.Create(hash, content)
	if err == nil {
		t.Fatal("Create не вернул объединённую ошибку Commit")
	}
	if id != 0 {
		t.Fatalf("id = %d, ожидается 0", id)
	}
	for _, part := range []string{
		"commit create markdown file:",
		fmt.Sprintf(`remove markdown file "%s"`, hash),
	} {
		if !strings.Contains(err.Error(), part) {
			t.Fatalf("ошибка %q не содержит %q", err.Error(), part)
		}
	}
	calls := snapshotRepairDirProbe()
	if len(calls) == 0 || calls[0].path != path || !calls[0].exists {
		t.Fatalf("UDF-проба не подтвердила создание файла до Commit: %+v", calls)
	}
	if info, statErr := os.Stat(path); statErr != nil || !info.IsDir() {
		t.Fatalf("ожидался каталог-остаток после ошибки очистки: info=%v err=%v", info, statErr)
	}
	if _, statErr := os.Stat(filepath.Join(path, "keep")); statErr != nil {
		t.Fatalf("содержимое каталога-остатка не должно удаляться: %v", statErr)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&count); err != nil {
		t.Fatalf("посчитать строки markdown_files: %v", err)
	}
	if count != 0 {
		t.Fatalf("строк в markdown_files = %d, ожидается 0", count)
	}
	if names := tempFileNames(t, dir); len(names) != 0 {
		t.Fatalf("остались временные файлы: %v", names)
	}
}
