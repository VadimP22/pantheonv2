package markdown_files

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"modernc.org/sqlite"

	model "backend/model/markdown_files"
)

type repairDirProbeCall struct {
	path   string
	exists bool
}

var (
	repairDirProbeMu    sync.Mutex
	repairDirProbeCalls []repairDirProbeCall
	repairIgnoreMu      sync.Mutex
	repairIgnoreCount   int
)

func init() {
	sqlite.MustRegisterScalarFunction("test_markdown_repair_replace_with_dir", 1, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		path, _ := args[0].(string)
		_, statErr := os.Stat(path)
		exists := statErr == nil
		repairDirProbeMu.Lock()
		repairDirProbeCalls = append(repairDirProbeCalls, repairDirProbeCall{path: path, exists: exists})
		repairDirProbeMu.Unlock()
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		if err := os.Mkdir(path, 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(path, "keep"), []byte("keep"), 0o644); err != nil {
			return nil, err
		}
		return int64(1), nil
	})
	sqlite.MustRegisterScalarFunction("test_markdown_repair_count_ignore", 1, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		repairIgnoreMu.Lock()
		repairIgnoreCount++
		repairIgnoreMu.Unlock()
		return int64(1), nil
	})
}

func resetRepairDirProbe() {
	repairDirProbeMu.Lock()
	repairDirProbeCalls = nil
	repairDirProbeMu.Unlock()
}

func snapshotRepairDirProbe() []repairDirProbeCall {
	repairDirProbeMu.Lock()
	defer repairDirProbeMu.Unlock()
	out := make([]repairDirProbeCall, len(repairDirProbeCalls))
	copy(out, repairDirProbeCalls)
	return out
}

func resetRepairIgnoreCount() {
	repairIgnoreMu.Lock()
	repairIgnoreCount = 0
	repairIgnoreMu.Unlock()
}

func repairIgnoreAttempts() int {
	repairIgnoreMu.Lock()
	defer repairIgnoreMu.Unlock()
	return repairIgnoreCount
}

func quoteSQL(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

func createTrigger(t *testing.T, db *sql.DB, name, event, body string) {
	t.Helper()

	query := fmt.Sprintf("CREATE TRIGGER %s %s BEGIN %s END", name, event, body)
	if _, err := db.Exec(query); err != nil {
		t.Fatalf("создать триггер %s: %v", name, err)
	}
}

func insertMarkdownHash(t *testing.T, db *sql.DB, fileHash string) int64 {
	t.Helper()

	res, err := db.Exec("INSERT INTO markdown_files (file_hash) VALUES (?)", fileHash)
	if err != nil {
		t.Fatalf("вставить строку markdown_files: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("получить id markdown_files: %v", err)
	}
	return id
}

func prepareLegacyMismatch(t *testing.T, r *MarkdownFileRepository, originalContent, actualContent string) (int64, string, string) {
	t.Helper()

	originalHash := hashHex(originalContent)
	id, err := r.Create(originalHash, originalContent)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	originalPath := filepath.Join(r.dir, originalHash+".md")
	actualPath := filepath.Join(r.dir, hashHex(actualContent)+".md")
	if err := os.WriteFile(originalPath, []byte(actualContent), 0o644); err != nil {
		t.Fatalf("смоделировать legacy-порчу: %v", err)
	}
	return id, originalPath, actualPath
}

func TestUpdateFileHashIfCurrent(t *testing.T) {
	t.Run("обновляет совпадающий hash", func(t *testing.T) {
		r, db := newRepo(t, t.TempDir())
		oldHash := hashHex("старое")
		newHash := hashHex("новое")
		id := insertMarkdownHash(t, db, oldHash)

		updated, err := r.updateFileHashIfCurrent(id, oldHash, newHash)
		if err != nil {
			t.Fatalf("updateFileHashIfCurrent: %v", err)
		}
		if !updated {
			t.Fatal("updateFileHashIfCurrent вернул false")
		}
		var storedHash string
		if err := db.QueryRow("SELECT file_hash FROM markdown_files WHERE id = ?", id).Scan(&storedHash); err != nil {
			t.Fatalf("прочитать file_hash: %v", err)
		}
		if storedHash != newHash {
			t.Fatalf("file_hash = %q, ожидается %q", storedHash, newHash)
		}
	})

	t.Run("несовпадающий старый hash", func(t *testing.T) {
		r, db := newRepo(t, t.TempDir())
		currentHash := hashHex("текущее")
		oldHash := hashHex("другой старый")
		newHash := hashHex("новое")
		id := insertMarkdownHash(t, db, currentHash)

		updated, err := r.updateFileHashIfCurrent(id, oldHash, newHash)
		if err != nil {
			t.Fatalf("updateFileHashIfCurrent: %v", err)
		}
		if updated {
			t.Fatal("updateFileHashIfCurrent вернул true при другом hash")
		}
		var storedHash string
		if err := db.QueryRow("SELECT file_hash FROM markdown_files WHERE id = ?", id).Scan(&storedHash); err != nil {
			t.Fatalf("прочитать file_hash: %v", err)
		}
		if storedHash != currentHash {
			t.Fatalf("file_hash = %q, ожидается %q", storedHash, currentHash)
		}
	})

	t.Run("ошибка Begin", func(t *testing.T) {
		r, db := newRepo(t, t.TempDir())
		if err := db.Close(); err != nil {
			t.Fatalf("закрыть БД: %v", err)
		}

		updated, err := r.updateFileHashIfCurrent(1, hashHex("старое"), hashHex("новое"))
		if err == nil {
			t.Fatal("updateFileHashIfCurrent не вернул ошибку Begin")
		}
		if updated {
			t.Fatal("updateFileHashIfCurrent вернул true при ошибке Begin")
		}
		if !strings.Contains(err.Error(), "begin repair markdown file 1") {
			t.Fatalf("неожиданная ошибка updateFileHashIfCurrent: %v", err)
		}
	})

	t.Run("ошибка Exec", func(t *testing.T) {
		r, db := newRepo(t, t.TempDir())
		oldHash := hashHex("старое")
		newHash := hashHex("новое")
		id := insertMarkdownHash(t, db, oldHash)
		createTrigger(t, db, "repair_cas_exec_fail", "BEFORE UPDATE ON markdown_files", "SELECT RAISE(ABORT, 'repair update failed');")

		updated, err := r.updateFileHashIfCurrent(id, oldHash, newHash)
		if err == nil {
			t.Fatal("updateFileHashIfCurrent не вернул ошибку Exec")
		}
		if updated {
			t.Fatal("updateFileHashIfCurrent вернул true при ошибке Exec")
		}
		if !strings.Contains(err.Error(), fmt.Sprintf("update markdown file %d", id)) || !strings.Contains(err.Error(), "repair update failed") {
			t.Fatalf("неожиданная ошибка updateFileHashIfCurrent: %v", err)
		}
		var storedHash string
		if err := db.QueryRow("SELECT file_hash FROM markdown_files WHERE id = ?", id).Scan(&storedHash); err != nil {
			t.Fatalf("прочитать file_hash: %v", err)
		}
		if storedHash != oldHash {
			t.Fatalf("file_hash = %q, ожидается %q", storedHash, oldHash)
		}
	})

	t.Run("ошибка Commit", func(t *testing.T) {
		r, db := newRepo(t, t.TempDir())
		oldHash := hashHex("старое")
		newHash := hashHex("новое")
		id := insertMarkdownHash(t, db, oldHash)
		setupDeferredUpdateFailure(t, db)

		updated, err := r.updateFileHashIfCurrent(id, oldHash, newHash)
		if err == nil {
			t.Fatal("updateFileHashIfCurrent не вернул ошибку Commit")
		}
		if updated {
			t.Fatal("updateFileHashIfCurrent вернул true при ошибке Commit")
		}
		if !strings.Contains(err.Error(), fmt.Sprintf("commit update markdown file %d", id)) {
			t.Fatalf("неожиданная ошибка updateFileHashIfCurrent: %v", err)
		}
		var storedHash string
		if err := db.QueryRow("SELECT file_hash FROM markdown_files WHERE id = ?", id).Scan(&storedHash); err != nil {
			t.Fatalf("прочитать file_hash: %v", err)
		}
		if storedHash != oldHash {
			t.Fatalf("file_hash = %q, ожидается %q", storedHash, oldHash)
		}
	})
}

func TestGetByIDRepairFailurePaths(t *testing.T) {
	t.Run("ошибка UPDATE очищает новый файл", func(t *testing.T) {
		dir := t.TempDir()
		r, db := newRepo(t, dir)
		originalContent := "исходное"
		actualContent := "новое полное содержимое"
		id, originalPath, actualPath := prepareLegacyMismatch(t, r, originalContent, actualContent)
		originalHash := hashHex(originalContent)
		createTrigger(t, db, "repair_update_abort", "BEFORE UPDATE ON markdown_files", "SELECT RAISE(ABORT, 'repair update failed');")

		_, err := r.GetByID(id)
		if err == nil {
			t.Fatal("GetByID не вернул ошибку UPDATE")
		}
		if !strings.Contains(err.Error(), fmt.Sprintf("update markdown file %d", id)) || !strings.Contains(err.Error(), "repair update failed") {
			t.Fatalf("неожиданная ошибка GetByID: %v", err)
		}
		var storedHash string
		if err := db.QueryRow("SELECT file_hash FROM markdown_files WHERE id = ?", id).Scan(&storedHash); err != nil {
			t.Fatalf("прочитать file_hash: %v", err)
		}
		if storedHash != originalHash {
			t.Fatalf("file_hash = %q, ожидается %q", storedHash, originalHash)
		}
		data, err := os.ReadFile(originalPath)
		if err != nil {
			t.Fatalf("прочитать старый файл: %v", err)
		}
		if string(data) != actualContent {
			t.Fatalf("старый файл = %q, ожидается %q", string(data), actualContent)
		}
		if _, statErr := os.Stat(actualPath); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("новый файл не удалён после ошибки UPDATE: %v", statErr)
		}
		if names := tempFileNames(t, dir); len(names) != 0 {
			t.Fatalf("остались временные файлы: %v", names)
		}
	})

	t.Run("ошибка commit очищает новый файл", func(t *testing.T) {
		dir := t.TempDir()
		r, db := newRepo(t, dir)
		originalContent := "исходное для commit"
		actualContent := "новое для commit"
		id, originalPath, actualPath := prepareLegacyMismatch(t, r, originalContent, actualContent)
		originalHash := hashHex(originalContent)
		setupDeferredUpdateFailure(t, db)

		_, err := r.GetByID(id)
		if err == nil {
			t.Fatal("GetByID не вернул ошибку Commit")
		}
		if !strings.Contains(err.Error(), fmt.Sprintf("commit update markdown file %d", id)) {
			t.Fatalf("неожиданная ошибка GetByID: %v", err)
		}
		var storedHash string
		if err := db.QueryRow("SELECT file_hash FROM markdown_files WHERE id = ?", id).Scan(&storedHash); err != nil {
			t.Fatalf("прочитать file_hash: %v", err)
		}
		if storedHash != originalHash {
			t.Fatalf("file_hash = %q, ожидается %q", storedHash, originalHash)
		}
		data, err := os.ReadFile(originalPath)
		if err != nil {
			t.Fatalf("прочитать старый файл: %v", err)
		}
		if string(data) != actualContent {
			t.Fatalf("старый файл = %q, ожидается %q", string(data), actualContent)
		}
		if _, statErr := os.Stat(actualPath); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("новый файл не удалён после ошибки Commit: %v", statErr)
		}
		if names := tempFileNames(t, dir); len(names) != 0 {
			t.Fatalf("остались временные файлы: %v", names)
		}
	})

	t.Run("ошибка очистки объединяется с ошибкой UPDATE", func(t *testing.T) {
		dir := t.TempDir()
		r, db := newRepo(t, dir)
		originalContent := "исходное для join"
		actualContent := "новое для join"
		id, originalPath, actualPath := prepareLegacyMismatch(t, r, originalContent, actualContent)
		originalHash := hashHex(originalContent)
		actualHash := hashHex(actualContent)
		resetRepairDirProbe()
		body := fmt.Sprintf(
			"SELECT test_markdown_repair_replace_with_dir('%s'); SELECT RAISE(ABORT, 'repair update failed');",
			quoteSQL(actualPath),
		)
		createTrigger(t, db, "repair_update_join", "BEFORE UPDATE ON markdown_files", body)

		_, err := r.GetByID(id)
		if err == nil {
			t.Fatal("GetByID не вернул объединённую ошибку")
		}
		for _, part := range []string{
			fmt.Sprintf("repair markdown file %d:", id),
			fmt.Sprintf("update markdown file %d", id),
			"repair update failed",
			fmt.Sprintf(`remove markdown file "%s"`, actualHash),
		} {
			if !strings.Contains(err.Error(), part) {
				t.Fatalf("ошибка %q не содержит %q", err.Error(), part)
			}
		}
		calls := snapshotRepairDirProbe()
		if len(calls) == 0 || calls[0].path != actualPath || !calls[0].exists {
			t.Fatalf("UDF-проба не подтвердила существование файла: %+v", calls)
		}
		info, statErr := os.Stat(actualPath)
		if statErr != nil || !info.IsDir() {
			t.Fatalf("ожидался каталог-остаток после ошибки очистки: info=%v err=%v", info, statErr)
		}
		var storedHash string
		if err := db.QueryRow("SELECT file_hash FROM markdown_files WHERE id = ?", id).Scan(&storedHash); err != nil {
			t.Fatalf("прочитать file_hash: %v", err)
		}
		if storedHash != originalHash {
			t.Fatalf("file_hash = %q, ожидается %q", storedHash, originalHash)
		}
		data, err := os.ReadFile(originalPath)
		if err != nil {
			t.Fatalf("прочитать старый файл: %v", err)
		}
		if string(data) != actualContent {
			t.Fatalf("старый файл = %q, ожидается %q", string(data), actualContent)
		}
		if names := tempFileNames(t, dir); len(names) != 0 {
			t.Fatalf("остались временные файлы: %v", names)
		}
	})

	t.Run("ошибка очистки при updated=false", func(t *testing.T) {
		dir := t.TempDir()
		r, db := newRepo(t, dir)
		originalContent := "исходное для cleanup"
		actualContent := "новое для cleanup"
		id, originalPath, actualPath := prepareLegacyMismatch(t, r, originalContent, actualContent)
		originalHash := hashHex(originalContent)
		actualHash := hashHex(actualContent)
		resetRepairDirProbe()
		body := fmt.Sprintf(
			"SELECT test_markdown_repair_replace_with_dir('%s'); SELECT RAISE(IGNORE);",
			quoteSQL(actualPath),
		)
		createTrigger(t, db, "repair_update_ignore_cleanup", "BEFORE UPDATE ON markdown_files", body)

		_, err := r.GetByID(id)
		if err == nil {
			t.Fatal("GetByID не вернул ошибку очистки")
		}
		for _, part := range []string{
			fmt.Sprintf("repair markdown file %d cleanup:", id),
			fmt.Sprintf(`remove markdown file "%s"`, actualHash),
		} {
			if !strings.Contains(err.Error(), part) {
				t.Fatalf("ошибка %q не содержит %q", err.Error(), part)
			}
		}
		calls := snapshotRepairDirProbe()
		if len(calls) == 0 || calls[0].path != actualPath || !calls[0].exists {
			t.Fatalf("UDF-проба не подтвердила существование файла: %+v", calls)
		}
		info, statErr := os.Stat(actualPath)
		if statErr != nil || !info.IsDir() {
			t.Fatalf("ожидался каталог-остаток после ошибки очистки: info=%v err=%v", info, statErr)
		}
		var storedHash string
		if err := db.QueryRow("SELECT file_hash FROM markdown_files WHERE id = ?", id).Scan(&storedHash); err != nil {
			t.Fatalf("прочитать file_hash: %v", err)
		}
		if storedHash != originalHash {
			t.Fatalf("file_hash = %q, ожидается %q", storedHash, originalHash)
		}
		data, err := os.ReadFile(originalPath)
		if err != nil {
			t.Fatalf("прочитать старый файл: %v", err)
		}
		if string(data) != actualContent {
			t.Fatalf("старый файл = %q, ожидается %q", string(data), actualContent)
		}
		if names := tempFileNames(t, dir); len(names) != 0 {
			t.Fatalf("остались временные файлы: %v", names)
		}
	})

	t.Run("исчерпание попыток конкурентного изменения", func(t *testing.T) {
		dir := t.TempDir()
		r, db := newRepo(t, dir)
		originalContent := "исходное для цикла"
		actualContent := "новое для цикла"
		id, originalPath, actualPath := prepareLegacyMismatch(t, r, originalContent, actualContent)
		originalHash := hashHex(originalContent)
		resetRepairIgnoreCount()
		body := "SELECT test_markdown_repair_count_ignore('attempt'); SELECT RAISE(IGNORE);"
		createTrigger(t, db, "repair_update_ignore_loop", "BEFORE UPDATE ON markdown_files", body)

		_, err := r.GetByID(id)
		if err == nil {
			t.Fatal("GetByID не вернул ошибку исчерпания попыток")
		}
		if !strings.Contains(err.Error(), fmt.Sprintf("repair markdown file %d: concurrent modification", id)) {
			t.Fatalf("неожиданная ошибка GetByID: %v", err)
		}
		if attempts := repairIgnoreAttempts(); attempts != 3 {
			t.Fatalf("попыток обновления = %d, ожидается 3", attempts)
		}
		if _, statErr := os.Stat(actualPath); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("новый файл не удалён после исчерпания попыток: %v", statErr)
		}
		var storedHash string
		if err := db.QueryRow("SELECT file_hash FROM markdown_files WHERE id = ?", id).Scan(&storedHash); err != nil {
			t.Fatalf("прочитать file_hash: %v", err)
		}
		if storedHash != originalHash {
			t.Fatalf("file_hash = %q, ожидается %q", storedHash, originalHash)
		}
		data, err := os.ReadFile(originalPath)
		if err != nil {
			t.Fatalf("прочитать старый файл: %v", err)
		}
		if string(data) != actualContent {
			t.Fatalf("старый файл = %q, ожидается %q", string(data), actualContent)
		}
		if names := tempFileNames(t, dir); len(names) != 0 {
			t.Fatalf("остались временные файлы: %v", names)
		}
	})

	t.Run("ошибка ensureFile при repair", func(t *testing.T) {
		dir := t.TempDir()
		r, db := newRepo(t, dir)
		originalContent := "исходное для ensureFile"
		actualContent := "новое для ensureFile"
		id, originalPath, actualPath := prepareLegacyMismatch(t, r, originalContent, actualContent)
		originalHash := hashHex(originalContent)
		actualHash := hashHex(actualContent)
		if err := os.Mkdir(actualPath, 0o755); err != nil {
			t.Fatalf("создать каталог на месте нового файла: %v", err)
		}
		keepPath := filepath.Join(actualPath, "keep")
		if err := os.WriteFile(keepPath, []byte("keep"), 0o644); err != nil {
			t.Fatalf("создать файл внутри каталога: %v", err)
		}

		_, err := r.GetByID(id)
		if err == nil {
			t.Fatal("GetByID не вернул ошибку ensureFile")
		}
		if !strings.Contains(err.Error(), fmt.Sprintf("repair markdown file %d:", id)) {
			t.Fatalf("неожиданная ошибка GetByID: %v", err)
		}
		if !strings.Contains(err.Error(), fmt.Sprintf(`read markdown file "%s"`, actualHash)) {
			t.Fatalf("неожиданная ошибка GetByID: %v", err)
		}
		var storedHash string
		if err := db.QueryRow("SELECT file_hash FROM markdown_files WHERE id = ?", id).Scan(&storedHash); err != nil {
			t.Fatalf("прочитать file_hash: %v", err)
		}
		if storedHash != originalHash {
			t.Fatalf("file_hash = %q, ожидается %q", storedHash, originalHash)
		}
		data, err := os.ReadFile(originalPath)
		if err != nil {
			t.Fatalf("прочитать старый файл: %v", err)
		}
		if string(data) != actualContent {
			t.Fatalf("старый файл = %q, ожидается %q", string(data), actualContent)
		}
		if info, statErr := os.Stat(actualPath); statErr != nil || !info.IsDir() {
			t.Fatalf("каталог на месте нового файла изменён: info=%v err=%v", info, statErr)
		}
		if _, statErr := os.Stat(keepPath); statErr != nil {
			t.Fatalf("содержимое каталога не должно удаляться: %v", statErr)
		}
		if names := tempFileNames(t, dir); len(names) != 0 {
			t.Fatalf("остались временные файлы: %v", names)
		}
	})

	t.Run("ошибка readState в цикле repair", func(t *testing.T) {
		dir := t.TempDir()
		r, db := newRepo(t, dir)
		originalContent := "исходное для readState"
		actualContent := "новое для readState"
		id, originalPath, actualPath := prepareLegacyMismatch(t, r, originalContent, actualContent)
		originalHash := hashHex(originalContent)
		resetRepairDirProbe()
		body := fmt.Sprintf(
			"SELECT test_markdown_repair_replace_with_dir('%s'); SELECT RAISE(IGNORE);",
			quoteSQL(originalPath),
		)
		createTrigger(t, db, "repair_loop_read_error", "BEFORE UPDATE ON markdown_files", body)

		_, err := r.GetByID(id)
		if err == nil {
			t.Fatal("GetByID не вернул ошибку readState")
		}
		if !strings.Contains(err.Error(), fmt.Sprintf(`read markdown file "%s"`, originalHash)) {
			t.Fatalf("неожиданная ошибка GetByID: %v", err)
		}
		calls := snapshotRepairDirProbe()
		if len(calls) == 0 || calls[0].path != originalPath || !calls[0].exists {
			t.Fatalf("UDF-проба не подтвердила существование старого файла: %+v", calls)
		}
		var storedHash string
		if err := db.QueryRow("SELECT file_hash FROM markdown_files WHERE id = ?", id).Scan(&storedHash); err != nil {
			t.Fatalf("прочитать file_hash: %v", err)
		}
		if storedHash != originalHash {
			t.Fatalf("file_hash = %q, ожидается %q", storedHash, originalHash)
		}
		if _, statErr := os.Stat(actualPath); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("новый файл не удалён после ignored-попытки: %v", statErr)
		}
		if info, statErr := os.Stat(originalPath); statErr != nil || !info.IsDir() {
			t.Fatalf("ожидался каталог-остаток на месте старого файла: info=%v err=%v", info, statErr)
		}
		if names := tempFileNames(t, dir); len(names) != 0 {
			t.Fatalf("остались временные файлы: %v", names)
		}
	})
}

func TestRepairLegacyLockedAlreadyConsistent(t *testing.T) {
	dir := t.TempDir()
	r, _ := newRepo(t, dir)
	content := "согласованное содержимое"
	fileHash := hashHex(content)
	id, err := r.Create(fileHash, content)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	var result model.MarkdownFile
	created := true
	cleanupHash := "unchanged"
	err = r.WithWriteLock(func(l *LockedMarkdownFileRepository) error {
		return r.repairLegacyLocked(l, id, &result, &created, &cleanupHash)
	})
	if err != nil {
		t.Fatalf("repairLegacyLocked: %v", err)
	}
	if result.ID != id || result.FileHash != fileHash || result.Content != content {
		t.Fatalf("result = %+v, ожидается ID=%d FileHash=%q Content=%q", result, id, fileHash, content)
	}
	if created {
		t.Fatal("created остался true для согласованного состояния")
	}
	if cleanupHash != "unchanged" {
		t.Fatalf("cleanupHash = %q, ожидается unchanged", cleanupHash)
	}
	if names := tempFileNames(t, dir); len(names) != 0 {
		t.Fatalf("остались временные файлы: %v", names)
	}
}
