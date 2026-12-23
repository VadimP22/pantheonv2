package markdown_files

import (
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"modernc.org/sqlite"

	"backend/internal/testdb"
	model "backend/model/markdown_files"
)

func newRepo(t *testing.T, dir string) (*MarkdownFileRepository, *sql.DB) {
	t.Helper()

	db := testdb.New(t)
	return New(db, dir), db
}

func hashHex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

type fileProbeCall struct {
	path   string
	exists bool
}

var (
	fileProbeMu    sync.Mutex
	fileProbeCalls []fileProbeCall
)

type panicProbeCall struct {
	path   string
	exists bool
}

var (
	panicProbeMu    sync.Mutex
	panicProbeCalls []panicProbeCall
)

func init() {
	sqlite.MustRegisterScalarFunction("test_markdown_file_probe", 1, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		path, _ := args[0].(string)
		_, err := os.Stat(path)
		exists := err == nil
		fileProbeMu.Lock()
		fileProbeCalls = append(fileProbeCalls, fileProbeCall{path: path, exists: exists})
		fileProbeMu.Unlock()
		if exists {
			return int64(1), nil
		}
		return int64(0), nil
	})
	sqlite.MustRegisterScalarFunction("test_markdown_panic_on_file", 1, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		path, _ := args[0].(string)
		_, err := os.Stat(path)
		exists := err == nil
		panicProbeMu.Lock()
		panicProbeCalls = append(panicProbeCalls, panicProbeCall{path: path, exists: exists})
		panicProbeMu.Unlock()
		panic("markdown test panic")
	})
}

func resetPanicProbes() {
	panicProbeMu.Lock()
	panicProbeCalls = nil
	panicProbeMu.Unlock()
}

func snapshotPanicProbes() []panicProbeCall {
	panicProbeMu.Lock()
	defer panicProbeMu.Unlock()
	out := make([]panicProbeCall, len(panicProbeCalls))
	copy(out, panicProbeCalls)
	return out
}

func installPanicTrigger(t *testing.T, db *sql.DB, triggerName, event, probePath string) {
	t.Helper()
	escapedPath := strings.ReplaceAll(probePath, "'", "''")
	query := fmt.Sprintf(
		"CREATE TRIGGER %s %s BEGIN SELECT test_markdown_panic_on_file('%s'); END",
		triggerName, event, escapedPath,
	)
	if _, err := db.Exec(query); err != nil {
		t.Fatalf("создать panic-триггер: %v", err)
	}
}

func resetFileProbes() {
	fileProbeMu.Lock()
	fileProbeCalls = nil
	fileProbeMu.Unlock()
}

func snapshotFileProbes() []fileProbeCall {
	fileProbeMu.Lock()
	defer fileProbeMu.Unlock()
	out := make([]fileProbeCall, len(fileProbeCalls))
	copy(out, fileProbeCalls)
	return out
}

func installProbeAbortInsertTrigger(t *testing.T, db *sql.DB, probePath, message string) {
	t.Helper()
	escapedPath := strings.ReplaceAll(probePath, "'", "''")
	escapedMessage := strings.ReplaceAll(message, "'", "''")
	query := fmt.Sprintf(
		"CREATE TRIGGER fail_markdown_insert BEFORE INSERT ON markdown_files BEGIN SELECT test_markdown_file_probe('%s'); SELECT RAISE(ABORT, '%s'); END",
		escapedPath, escapedMessage,
	)
	if _, err := db.Exec(query); err != nil {
		t.Fatalf("создать триггер: %v", err)
	}
}

func tempFileNames(t *testing.T, dir string) []string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		t.Fatalf("прочитать каталог %q: %v", dir, err)
	}
	var names []string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".tmp-") {
			names = append(names, entry.Name())
		}
	}
	return names
}

func TestCreateWritesFileAndRow(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)
	content := "# Заголовок"
	hash := hashHex(content)

	id, err := r.Create(hash, content)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if id <= 0 {
		t.Fatalf("id = %d, ожидается > 0", id)
	}

	data, err := os.ReadFile(filepath.Join(dir, hash+".md"))
	if err != nil {
		t.Fatalf("прочитать файл с диска: %v", err)
	}
	if string(data) != content {
		t.Fatalf("содержимое файла = %q", string(data))
	}

	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE id = ?", id).Scan(&count); err != nil {
		t.Fatalf("посчитать строки markdown_files: %v", err)
	}
	if count != 1 {
		t.Fatalf("строк в БД = %d, ожидается 1", count)
	}
}

func TestCreateCreatesMissingDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "data")
	r, _ := newRepo(t, dir)
	content := "содержимое"
	hash := hashHex(content)

	if _, err := r.Create(hash, content); err != nil {
		t.Fatalf("Create: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, hash+".md")); err != nil {
		t.Fatalf("файл не создан: %v", err)
	}
}

func TestGetByID(t *testing.T) {
	dir := t.TempDir()
	r, _ := newRepo(t, dir)

	t.Run("читает содержимое с диска", func(t *testing.T) {
		content := "текст"
		hash := hashHex(content)
		id, err := r.Create(hash, content)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		got, err := r.GetByID(id)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.ID != id || got.FileHash != hash || got.Content != content {
			t.Fatalf("получено %+v", *got)
		}
	})

	t.Run("отсутствующий id", func(t *testing.T) {
		if _, err := r.GetByID(999); !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("err = %v, ожидается sql.ErrNoRows", err)
		}
	})

	t.Run("файл отсутствует на диске", func(t *testing.T) {
		content := "исчезнувший"
		hash := hashHex(content)
		id, err := r.Create(hash, content)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if err := os.Remove(filepath.Join(dir, hash+".md")); err != nil {
			t.Fatalf("удалить файл с диска: %v", err)
		}

		if _, err := r.GetByID(id); err == nil {
			t.Fatal("GetByID не вернул ошибку при отсутствующем файле")
		}
	})
}

func TestUpdate(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)

	t.Run("создаёт новый файл и обновляет file_hash", func(t *testing.T) {
		oldContent := "старое"
		oldHash := hashHex(oldContent)
		id, err := r.Create(oldHash, oldContent)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		newHash := hashHex("новое")

		ok, err := r.Update(id, "новое")
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if !ok {
			t.Fatal("Update вернул false")
		}

		if _, err := os.Stat(filepath.Join(dir, oldHash+".md")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("старый файл не удалён после Update: %v", err)
		}

		data, err := os.ReadFile(filepath.Join(dir, newHash+".md"))
		if err != nil {
			t.Fatalf("прочитать новый файл: %v", err)
		}
		if string(data) != "новое" {
			t.Fatalf("содержимое нового файла = %q, ожидается %q", string(data), "новое")
		}

		var fileHash string
		if err := db.QueryRow("SELECT file_hash FROM markdown_files WHERE id = ?", id).Scan(&fileHash); err != nil {
			t.Fatalf("прочитать file_hash: %v", err)
		}
		if fileHash != newHash {
			t.Fatalf("file_hash = %q, ожидается %q", fileHash, newHash)
		}

		got, err := r.GetByID(id)
		if err != nil {
			t.Fatalf("GetByID: %v", err)
		}
		if got.FileHash != newHash || got.Content != "новое" {
			t.Fatalf("GetByID = %+v, ожидается FileHash=%q Content=новое", *got, newHash)
		}
		if names := tempFileNames(t, dir); len(names) != 0 {
			t.Fatalf("остались временные файлы: %v", names)
		}
	})

	t.Run("общий хэш сохраняет старый файл", func(t *testing.T) {
		shared := "общий старый"
		sharedHash := hashHex(shared)
		firstID, err := r.Create(sharedHash, shared)
		if err != nil {
			t.Fatalf("создать первую строку: %v", err)
		}
		secondID, err := r.Create(sharedHash, shared)
		if err != nil {
			t.Fatalf("создать вторую строку: %v", err)
		}

		ok, err := r.Update(firstID, "новый у первой")
		if err != nil {
			t.Fatalf("Update первой: %v", err)
		}
		if !ok {
			t.Fatal("Update первой вернул false")
		}
		data, err := os.ReadFile(filepath.Join(dir, sharedHash+".md"))
		if err != nil {
			t.Fatalf("прочитать общий старый файл: %v", err)
		}
		if string(data) != shared {
			t.Fatalf("общий старый файл = %q, ожидается %q", string(data), shared)
		}

		newSecondContent := "новый у второй"
		ok, err = r.Update(secondID, newSecondContent)
		if err != nil {
			t.Fatalf("Update второй: %v", err)
		}
		if !ok {
			t.Fatal("Update второй вернул false")
		}
		if _, err := os.Stat(filepath.Join(dir, sharedHash+".md")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("общий старый файл не удалён после последней ссылки: %v", err)
		}
		data, err = os.ReadFile(filepath.Join(dir, hashHex(newSecondContent)+".md"))
		if err != nil {
			t.Fatalf("прочитать новый файл второй строки: %v", err)
		}
		if string(data) != newSecondContent {
			t.Fatalf("новый файл второй строки = %q", string(data))
		}
	})

	t.Run("обновление на тот же контент сохраняет файл", func(t *testing.T) {
		content := "без изменений"
		hash := hashHex(content)
		id, err := r.Create(hash, content)
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		ok, err := r.Update(id, content)
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if !ok {
			t.Fatal("Update вернул false")
		}
		data, err := os.ReadFile(filepath.Join(dir, hash+".md"))
		if err != nil {
			t.Fatalf("файл удалён при обновлении на тот же контент: %v", err)
		}
		if string(data) != content {
			t.Fatalf("содержимое файла = %q, ожидается %q", string(data), content)
		}
	})

	t.Run("отсутствующий id", func(t *testing.T) {
		var before int
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&before); err != nil {
			t.Fatalf("посчитать строки до Update: %v", err)
		}
		missingContent := "содержимое для отсутствующего id"
		missingHash := hashHex(missingContent)
		ok, err := r.Update(999, missingContent)
		if err != nil {
			t.Fatalf("Update: %v", err)
		}
		if ok {
			t.Fatal("Update вернул true для отсутствующего id")
		}
		if _, err := os.Stat(filepath.Join(dir, missingHash+".md")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("файл для отсутствующего id не должен создаваться: %v", err)
		}
		if names := tempFileNames(t, dir); len(names) != 0 {
			t.Fatalf("остались временные файлы: %v", names)
		}
		var after int
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&after); err != nil {
			t.Fatalf("посчитать строки после Update: %v", err)
		}
		if after != before {
			t.Fatalf("строк в БД = %d, было %d", after, before)
		}
	})
}

func TestExists(t *testing.T) {
	dir := t.TempDir()
	r, _ := newRepo(t, dir)
	content := "текст"

	id, err := r.Create(hashHex(content), content)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	exists, err := r.Exists(id)
	if err != nil {
		t.Fatalf("Exists: %v", err)
	}
	if !exists {
		t.Fatal("Exists вернул false для существующей строки")
	}

	exists, err = r.Exists(999)
	if err != nil {
		t.Fatalf("Exists отсутствующего id: %v", err)
	}
	if exists {
		t.Fatal("Exists вернул true для отсутствующей строки")
	}
}

func TestCreateRejectsHashMismatch(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)

	if _, err := r.Create(hashHex("другое"), "содержимое"); err == nil {
		t.Fatal("Create не вернул ошибку при несовпадении fileHash и SHA-256 содержимого")
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&count); err != nil {
		t.Fatalf("посчитать строки: %v", err)
	}
	if count != 0 {
		t.Fatalf("строк в БД = %d, ожидается 0", count)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("прочитать каталог: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("созданы файлы: %v", entries)
	}
}

func TestCreateSelfHealsMismatchedExistingFile(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)
	content := "правильное содержимое"
	hash := hashHex(content)
	finalPath := filepath.Join(dir, hash+".md")
	if err := os.WriteFile(finalPath, []byte("устаревшее повреждённое содержимое"), 0o644); err != nil {
		t.Fatalf("подготовить файл: %v", err)
	}

	id, err := r.Create(hash, content)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	data, err := os.ReadFile(finalPath)
	if err != nil {
		t.Fatalf("прочитать восстановленный файл: %v", err)
	}
	if string(data) != content {
		t.Fatalf("содержимое файла = %q, ожидается %q", string(data), content)
	}
	got, err := r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.FileHash != hash || got.Content != content {
		t.Fatalf("GetByID = %+v", *got)
	}
	if names := tempFileNames(t, dir); len(names) != 0 {
		t.Fatalf("остались временные файлы: %v", names)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&count); err != nil {
		t.Fatalf("посчитать строки: %v", err)
	}
	if count != 1 {
		t.Fatalf("строк в БД = %d, ожидается 1", count)
	}
}

func TestGetByIDRepairsLegacyHashMismatch(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)
	originalContent := "исходное"
	actualContent := "новое полное содержимое"
	originalHash := hashHex(originalContent)
	actualHash := hashHex(actualContent)
	id, err := r.Create(originalHash, originalContent)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, originalHash+".md"), []byte(actualContent), 0o644); err != nil {
		t.Fatalf("смоделировать legacy-порчу: %v", err)
	}

	got, err := r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.FileHash != actualHash || got.Content != actualContent {
		t.Fatalf("GetByID = %+v, ожидается FileHash=%q Content=%q", *got, actualHash, actualContent)
	}

	var fileHash string
	if err := db.QueryRow("SELECT file_hash FROM markdown_files WHERE id = ?", id).Scan(&fileHash); err != nil {
		t.Fatalf("прочитать file_hash: %v", err)
	}
	if fileHash != actualHash {
		t.Fatalf("file_hash = %q, ожидается %q", fileHash, actualHash)
	}
	actualData, err := os.ReadFile(filepath.Join(dir, actualHash+".md"))
	if err != nil {
		t.Fatalf("прочитать файл actualHash: %v", err)
	}
	if string(actualData) != actualContent {
		t.Fatalf("содержимое файла actualHash = %q, ожидается %q", string(actualData), actualContent)
	}
	if _, err := os.Stat(filepath.Join(dir, originalHash+".md")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("старый повреждённый файл не удалён после repair: %v", err)
	}
	again, err := r.GetByID(id)
	if err != nil {
		t.Fatalf("повторный GetByID: %v", err)
	}
	if again.FileHash != actualHash || again.Content != actualContent {
		t.Fatalf("повторный GetByID = %+v", *again)
	}

	nextContent := "следующее"
	ok, err := r.Update(id, nextContent)
	if err != nil {
		t.Fatalf("Update после восстановления: %v", err)
	}
	if !ok {
		t.Fatal("Update вернул false")
	}
	updated, err := r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID после Update: %v", err)
	}
	if updated.FileHash != hashHex(nextContent) || updated.Content != nextContent {
		t.Fatalf("после Update = %+v", *updated)
	}
	if names := tempFileNames(t, dir); len(names) != 0 {
		t.Fatalf("остались временные файлы: %v", names)
	}
}

func TestGetByIDConcurrentLegacyRepair(t *testing.T) {
	dir := t.TempDir()
	r, _ := newRepo(t, dir)
	originalContent := "исходное"
	actualContent := "новое полное содержимое"
	originalHash := hashHex(originalContent)
	actualHash := hashHex(actualContent)
	id, err := r.Create(originalHash, originalContent)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, originalHash+".md"), []byte(actualContent), 0o644); err != nil {
		t.Fatalf("смоделировать legacy-порчу: %v", err)
	}

	type readResult struct {
		item *model.MarkdownFile
		err  error
	}
	results := make(chan readResult, 2)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			item, err := r.GetByID(id)
			results <- readResult{item: item, err: err}
		}()
	}
	close(start)
	wg.Wait()
	close(results)

	for result := range results {
		if result.err != nil {
			t.Fatalf("GetByID: %v", result.err)
		}
		if result.item.FileHash != actualHash || result.item.Content != actualContent {
			t.Fatalf("GetByID = %+v, ожидается FileHash=%q Content=%q", *result.item, actualHash, actualContent)
		}
	}
	if names := tempFileNames(t, dir); len(names) != 0 {
		t.Fatalf("остались временные файлы: %v", names)
	}
	if _, err := os.Stat(filepath.Join(dir, actualHash+".md")); err != nil {
		t.Fatalf("файл actualHash отсутствует: %v", err)
	}
}

func TestUpdateSelfHealsCorruptContentAddressedFile(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)
	content := "исходное содержимое"
	hash := hashHex(content)
	id, err := r.Create(hash, content)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	path := filepath.Join(dir, hash+".md")
	if err := os.WriteFile(path, []byte("повреждённое legacy-содержимое"), 0o644); err != nil {
		t.Fatalf("смоделировать порчу: %v", err)
	}

	ok, err := r.Update(id, content)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if !ok {
		t.Fatal("Update вернул false")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("прочитать восстановленный файл: %v", err)
	}
	if string(data) != content {
		t.Fatalf("содержимое файла = %q, ожидается %q", string(data), content)
	}
	var fileHash string
	if err := db.QueryRow("SELECT file_hash FROM markdown_files WHERE id = ?", id).Scan(&fileHash); err != nil {
		t.Fatalf("прочитать file_hash: %v", err)
	}
	if fileHash != hash {
		t.Fatalf("file_hash = %q, ожидается %q", fileHash, hash)
	}
	got, err := r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.FileHash != hash || got.Content != content {
		t.Fatalf("GetByID = %+v", *got)
	}
	if names := tempFileNames(t, dir); len(names) != 0 {
		t.Fatalf("остались временные файлы: %v", names)
	}
}

func TestGetByIDConcurrentWithUpdate(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)

	initial := strings.Repeat("A", 32768) + "0"
	id, err := r.Create(hashHex(initial), initial)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	versions := []string{
		initial,
		strings.Repeat("B", 32768) + "1",
		strings.Repeat("C", 32768) + "2",
	}
	valid := make(map[string]struct{}, len(versions))
	for _, version := range versions {
		valid[version] = struct{}{}
	}

	errCh := make(chan error, 16)
	var wg sync.WaitGroup

	for reader := 0; reader < 4; reader++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 60; i++ {
				got, err := r.GetByID(id)
				if err != nil {
					errCh <- fmt.Errorf("GetByID: %w", err)
					return
				}
				if _, ok := valid[got.Content]; !ok {
					errCh <- fmt.Errorf("получено частичное или неожиданное содержимое длиной %d", len(got.Content))
					return
				}
				if hashHex(got.Content) != got.FileHash {
					errCh <- fmt.Errorf("хеш содержимого %q не совпадает с FileHash %q", hashHex(got.Content), got.FileHash)
					return
				}
			}
		}()
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 30; i++ {
			content := versions[1+i%2]
			if _, err := r.Update(id, content); err != nil {
				errCh <- fmt.Errorf("Update: %w", err)
				return
			}
		}
	}()

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Fatalf("%v", err)
	}

	if names := tempFileNames(t, dir); len(names) != 0 {
		t.Fatalf("остались временные файлы: %v", names)
	}
	rows, err := db.Query("SELECT DISTINCT file_hash FROM markdown_files")
	if err != nil {
		t.Fatalf("прочитать хэши: %v", err)
	}
	expected := make(map[string]struct{})
	for rows.Next() {
		var h string
		if err := rows.Scan(&h); err != nil {
			_ = rows.Close()
			t.Fatalf("scan file_hash: %v", err)
		}
		expected[h+".md"] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		t.Fatalf("итерация file_hash: %v", err)
	}
	if err := rows.Close(); err != nil {
		t.Fatalf("закрыть rows: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("прочитать каталог: %v", err)
	}
	for _, entry := range entries {
		if _, ok := expected[entry.Name()]; !ok {
			t.Fatalf("лишний файл после конкурентного Update: %q", entry.Name())
		}
	}
	for name := range expected {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatalf("ожидаемый файл %q отсутствует: %v", name, err)
		}
	}
}

func TestDuplicateHashSharesFile(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)
	content := "# общий"
	hash := hashHex(content)
	newContent := "# новый"
	newHash := hashHex(newContent)

	firstID, err := r.Create(hash, content)
	if err != nil {
		t.Fatalf("создать первый: %v", err)
	}
	secondID, err := r.Create(hash, content)
	if err != nil {
		t.Fatalf("создать второй: %v", err)
	}
	if firstID == secondID {
		t.Fatalf("id совпали: %d", firstID)
	}

	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE file_hash = ?", hash).Scan(&count); err != nil {
		t.Fatalf("посчитать дубликаты: %v", err)
	}
	if count != 2 {
		t.Fatalf("строк с общим хешем = %d, ожидается 2", count)
	}

	ok, err := r.Update(firstID, newContent)
	if err != nil {
		t.Fatalf("Update первого: %v", err)
	}
	if !ok {
		t.Fatal("Update первого вернул false")
	}

	first, err := r.GetByID(firstID)
	if err != nil {
		t.Fatalf("GetByID первого: %v", err)
	}
	if first.FileHash != newHash || first.Content != newContent {
		t.Fatalf("первый = %+v, ожидается FileHash=%q Content=%q", *first, newHash, newContent)
	}
	second, err := r.GetByID(secondID)
	if err != nil {
		t.Fatalf("GetByID второго: %v", err)
	}
	if second.FileHash != hash || second.Content != content {
		t.Fatalf("второй = %+v, ожидается FileHash=%q Content=%q", *second, hash, content)
	}
	sharedData, err := os.ReadFile(filepath.Join(dir, hash+".md"))
	if err != nil {
		t.Fatalf("прочитать общий файл: %v", err)
	}
	if string(sharedData) != content {
		t.Fatalf("общий файл = %q, ожидается %q", string(sharedData), content)
	}

	newShared := "# обновлённый общий"
	newSharedHash := hashHex(newShared)
	ok, err = r.Update(secondID, newShared)
	if err != nil {
		t.Fatalf("Update второго: %v", err)
	}
	if !ok {
		t.Fatal("Update второго вернул false")
	}
	if _, err := os.Stat(filepath.Join(dir, hash+".md")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("старый общий файл не удалён после обновления последней строки: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, newSharedHash+".md")); err != nil {
		t.Fatalf("новый файл второго отсутствует: %v", err)
	}
}

func TestCreateConcurrentDuplicateContent(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)
	content := strings.Repeat("общий ", 1024)
	hash := hashHex(content)

	const workers = 8
	ids := make(chan int64, workers)
	errCh := make(chan error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id, err := r.Create(hash, content)
			if err != nil {
				errCh <- err
				return
			}
			ids <- id
		}()
	}
	wg.Wait()
	close(ids)
	close(errCh)

	for err := range errCh {
		t.Fatalf("Create: %v", err)
	}
	var got []int64
	for id := range ids {
		got = append(got, id)
	}
	if len(got) != workers {
		t.Fatalf("создано id = %d, ожидается %d", len(got), workers)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE file_hash = ?", hash).Scan(&count); err != nil {
		t.Fatalf("посчитать строки: %v", err)
	}
	if count != workers {
		t.Fatalf("строк с общим хешем = %d, ожидается %d", count, workers)
	}
	data, err := os.ReadFile(filepath.Join(dir, hash+".md"))
	if err != nil {
		t.Fatalf("прочитать файл: %v", err)
	}
	if string(data) != content {
		t.Fatalf("содержимое файла повреждено, длина %d", len(data))
	}
	if names := tempFileNames(t, dir); len(names) != 0 {
		t.Fatalf("остались временные файлы: %v", names)
	}
}

func TestCreateFailedInsertCleansNewFile(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)
	content := "новое содержимое"
	hash := hashHex(content)
	path := filepath.Join(dir, hash+".md")
	resetFileProbes()
	installProbeAbortInsertTrigger(t, db, path, "cleanup trigger insert")

	_, err := r.Create(hash, content)
	if err == nil {
		t.Fatal("Create не вернул ошибку")
	}
	if !strings.Contains(err.Error(), "insert markdown file") || !strings.Contains(err.Error(), "cleanup trigger insert") {
		t.Fatalf("неожиданная ошибка Create: %v", err)
	}
	probes := snapshotFileProbes()
	if len(probes) == 0 || probes[0].path != path || !probes[0].exists {
		t.Fatalf("пробник не подтвердил создание файла до INSERT: %+v", probes)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("файл не удалён после ошибки INSERT: %v", err)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&count); err != nil {
		t.Fatalf("посчитать строки: %v", err)
	}
	if count != 0 {
		t.Fatalf("строк в БД = %d, ожидается 0", count)
	}
	if names := tempFileNames(t, dir); len(names) != 0 {
		t.Fatalf("остались временные файлы: %v", names)
	}
}

func TestCreateFailedInsertKeepsSharedFile(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)
	content := "общий файл"
	hash := hashHex(content)
	path := filepath.Join(dir, hash+".md")
	id, err := r.Create(hash, content)
	if err != nil {
		t.Fatalf("создать исходный файл: %v", err)
	}
	resetFileProbes()
	installProbeAbortInsertTrigger(t, db, path, "cleanup trigger insert")

	_, err = r.Create(hash, content)
	if err == nil {
		t.Fatal("Create не вернул ошибку")
	}
	if !strings.Contains(err.Error(), "insert markdown file") || !strings.Contains(err.Error(), "cleanup trigger insert") {
		t.Fatalf("неожиданная ошибка Create: %v", err)
	}
	probes := snapshotFileProbes()
	if len(probes) == 0 || probes[0].path != path || !probes[0].exists {
		t.Fatalf("пробник не подтвердил наличие общего файла до INSERT: %+v", probes)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("общий файл удалён: %v", err)
	}
	if string(data) != content {
		t.Fatalf("общий файл изменён: %q", string(data))
	}
	got, err := r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID исходной строки: %v", err)
	}
	if got.Content != content {
		t.Fatalf("Content = %q, ожидается %q", got.Content, content)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&count); err != nil {
		t.Fatalf("посчитать строки: %v", err)
	}
	if count != 1 {
		t.Fatalf("строк в БД = %d, ожидается 1", count)
	}
}

func TestUpdateRejectedBeforeFileCreation(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)
	oldContent := "старое"
	oldHash := hashHex(oldContent)
	id, err := r.Create(oldHash, oldContent)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	newContent := "новое"
	newHash := hashHex(newContent)
	if _, err := db.Exec("CREATE TRIGGER fail_markdown_update BEFORE UPDATE ON markdown_files BEGIN SELECT RAISE(ABORT, 'fail update'); END"); err != nil {
		t.Fatalf("создать триггер: %v", err)
	}

	ok, err := r.Update(id, newContent)
	if err == nil {
		t.Fatal("Update не вернул ошибку")
	}
	if ok {
		t.Fatal("Update вернул true при ошибке")
	}
	if !strings.Contains(err.Error(), "update markdown file") || !strings.Contains(err.Error(), "fail update") {
		t.Fatalf("неожиданная ошибка Update: %v", err)
	}

	var fileHash string
	if err := db.QueryRow("SELECT file_hash FROM markdown_files WHERE id = ?", id).Scan(&fileHash); err != nil {
		t.Fatalf("прочитать file_hash: %v", err)
	}
	if fileHash != oldHash {
		t.Fatalf("file_hash = %q, ожидается %q", fileHash, oldHash)
	}
	if _, err := os.Stat(filepath.Join(dir, newHash+".md")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("новый файл не должен создаваться до успешного UPDATE: %v", err)
	}
	got, err := r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.FileHash != oldHash || got.Content != oldContent {
		t.Fatalf("GetByID = %+v, ожидается FileHash=%q Content=%q", *got, oldHash, oldContent)
	}
	if names := tempFileNames(t, dir); len(names) != 0 {
		t.Fatalf("остались временные файлы: %v", names)
	}
}

func setupDeferredUpdateFailure(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		t.Fatalf("включить foreign_keys: %v", err)
	}
	statements := []string{
		"CREATE TABLE cleanup_parent (id INTEGER PRIMARY KEY)",
		"CREATE TABLE cleanup_child (id INTEGER PRIMARY KEY, parent_id INTEGER NOT NULL REFERENCES cleanup_parent(id) DEFERRABLE INITIALLY DEFERRED)",
		"CREATE TRIGGER fail_commit_after_update AFTER UPDATE ON markdown_files BEGIN INSERT INTO cleanup_child (parent_id) VALUES (999); END",
	}
	for _, stmt := range statements {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("подготовить commit-ошибку: %v", err)
		}
	}
}

func TestUpdateCommitFailureCleansNewFile(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)
	oldContent := "старое"
	oldHash := hashHex(oldContent)
	id, err := r.Create(oldHash, oldContent)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	newContent := "новое"
	newHash := hashHex(newContent)
	setupDeferredUpdateFailure(t, db)

	ok, err := r.Update(id, newContent)
	if err == nil {
		t.Fatal("Update не вернул ошибку commit")
	}
	if ok {
		t.Fatal("Update вернул true при ошибке commit")
	}
	if !strings.Contains(err.Error(), "commit update markdown file") {
		t.Fatalf("неожиданная ошибка Update: %v", err)
	}

	var fileHash string
	if err := db.QueryRow("SELECT file_hash FROM markdown_files WHERE id = ?", id).Scan(&fileHash); err != nil {
		t.Fatalf("прочитать file_hash: %v", err)
	}
	if fileHash != oldHash {
		t.Fatalf("file_hash = %q, ожидается %q", fileHash, oldHash)
	}
	if _, err := os.Stat(filepath.Join(dir, newHash+".md")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("новый файл не удалён после ошибки commit: %v", err)
	}
	got, err := r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.FileHash != oldHash || got.Content != oldContent {
		t.Fatalf("GetByID = %+v, ожидается FileHash=%q Content=%q", *got, oldHash, oldContent)
	}
	if names := tempFileNames(t, dir); len(names) != 0 {
		t.Fatalf("остались временные файлы: %v", names)
	}
}

func TestUpdateCommitFailureKeepsSharedNewFile(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)
	oldContent := "старое"
	sharedContent := "общее новое"
	oldHash := hashHex(oldContent)
	sharedHash := hashHex(sharedContent)

	firstID, err := r.Create(oldHash, oldContent)
	if err != nil {
		t.Fatalf("создать первую строку: %v", err)
	}
	secondID, err := r.Create(sharedHash, sharedContent)
	if err != nil {
		t.Fatalf("создать вторую строку: %v", err)
	}
	setupDeferredUpdateFailure(t, db)

	ok, err := r.Update(firstID, sharedContent)
	if err == nil {
		t.Fatal("Update не вернул ошибку commit")
	}
	if ok {
		t.Fatal("Update вернул true при ошибке commit")
	}
	if !strings.Contains(err.Error(), "commit update markdown file") {
		t.Fatalf("неожиданная ошибка Update: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dir, sharedHash+".md"))
	if err != nil {
		t.Fatalf("общий новый файл удалён: %v", err)
	}
	if string(data) != sharedContent {
		t.Fatalf("общий новый файл повреждён: %q", string(data))
	}
	got, err := r.GetByID(secondID)
	if err != nil {
		t.Fatalf("GetByID второй строки: %v", err)
	}
	if got.FileHash != sharedHash || got.Content != sharedContent {
		t.Fatalf("вторая строка повреждена: %+v", *got)
	}
	first, err := r.GetByID(firstID)
	if err != nil {
		t.Fatalf("GetByID первой строки: %v", err)
	}
	if first.FileHash != oldHash || first.Content != oldContent {
		t.Fatalf("первая строка не откатилась: %+v", *first)
	}
	if names := tempFileNames(t, dir); len(names) != 0 {
		t.Fatalf("остались временные файлы: %v", names)
	}
}

func TestCreatePanicAfterFileCreationCleansNewFile(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)
	content := "содержимое для panic"
	hash := hashHex(content)
	path := filepath.Join(dir, hash+".md")
	resetPanicProbes()
	installPanicTrigger(t, db, "panic_markdown_insert", "BEFORE INSERT ON markdown_files", path)

	var (
		recovered any
		opErr     error
	)
	func() {
		defer func() {
			recovered = recover()
		}()
		_, opErr = r.Create(hash, content)
	}()
	if recovered != "markdown test panic" {
		t.Fatalf("recovered = %v, opErr = %v, ожидается panic", recovered, opErr)
	}
	calls := snapshotPanicProbes()
	if len(calls) == 0 || calls[0].path != path || !calls[0].exists {
		t.Fatalf("пробник не подтвердил существование файла в момент panic: %+v", calls)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("файл не удалён после panic: %v", err)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&count); err != nil {
		t.Fatalf("посчитать строки: %v", err)
	}
	if count != 0 {
		t.Fatalf("строк в БД = %d, ожидается 0", count)
	}
	if names := tempFileNames(t, dir); len(names) != 0 {
		t.Fatalf("остались временные файлы: %v", names)
	}
	if _, err := db.Exec("DROP TRIGGER panic_markdown_insert"); err != nil {
		t.Fatalf("удалить trigger: %v", err)
	}
	nextContent := "после panic"
	if _, err := r.Create(hashHex(nextContent), nextContent); err != nil {
		t.Fatalf("Create после panic: %v", err)
	}
}

func TestCreatePanicKeepsSharedFile(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)
	content := "общий файл при panic"
	hash := hashHex(content)
	path := filepath.Join(dir, hash+".md")
	id, err := r.Create(hash, content)
	if err != nil {
		t.Fatalf("создать исходный файл: %v", err)
	}
	resetPanicProbes()
	installPanicTrigger(t, db, "panic_markdown_insert", "BEFORE INSERT ON markdown_files", path)

	var recovered any
	func() {
		defer func() {
			recovered = recover()
		}()
		_, _ = r.Create(hash, content)
	}()
	if recovered != "markdown test panic" {
		t.Fatalf("recovered = %v, ожидается panic", recovered)
	}
	calls := snapshotPanicProbes()
	if len(calls) == 0 || calls[0].path != path || !calls[0].exists {
		t.Fatalf("пробник не подтвердил наличие общего файла в момент panic: %+v", calls)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("общий файл удалён после panic: %v", err)
	}
	if string(data) != content {
		t.Fatalf("общий файл изменён: %q", string(data))
	}
	got, err := r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID исходной строки: %v", err)
	}
	if got.Content != content {
		t.Fatalf("Content = %q, ожидается %q", got.Content, content)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&count); err != nil {
		t.Fatalf("посчитать строки: %v", err)
	}
	if count != 1 {
		t.Fatalf("строк в БД = %d, ожидается 1", count)
	}
	if names := tempFileNames(t, dir); len(names) != 0 {
		t.Fatalf("остались временные файлы: %v", names)
	}
}

func TestGetByIDRepairPanicCleansNewFile(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)
	originalContent := "исходное"
	actualContent := "новое полное содержимое"
	originalHash := hashHex(originalContent)
	actualHash := hashHex(actualContent)
	originalPath := filepath.Join(dir, originalHash+".md")
	actualPath := filepath.Join(dir, actualHash+".md")
	id, err := r.Create(originalHash, originalContent)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := os.WriteFile(originalPath, []byte(actualContent), 0o644); err != nil {
		t.Fatalf("смоделировать legacy-порчу: %v", err)
	}
	resetPanicProbes()
	installPanicTrigger(t, db, "panic_markdown_update", "BEFORE UPDATE ON markdown_files", actualPath)

	var recovered any
	func() {
		defer func() {
			recovered = recover()
		}()
		_, _ = r.GetByID(id)
	}()
	if recovered != "markdown test panic" {
		t.Fatalf("recovered = %v, ожидается panic", recovered)
	}
	calls := snapshotPanicProbes()
	if len(calls) == 0 || calls[0].path != actualPath || !calls[0].exists {
		t.Fatalf("пробник не подтвердил существование repair-файла в момент panic: %+v", calls)
	}
	if _, err := os.Stat(actualPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("repair-файл не удалён после panic: %v", err)
	}
	var fileHash string
	if err := db.QueryRow("SELECT file_hash FROM markdown_files WHERE id = ?", id).Scan(&fileHash); err != nil {
		t.Fatalf("прочитать file_hash: %v", err)
	}
	if fileHash != originalHash {
		t.Fatalf("file_hash = %q, ожидается %q", fileHash, originalHash)
	}
	data, err := os.ReadFile(originalPath)
	if err != nil {
		t.Fatalf("прочитать исходный файл: %v", err)
	}
	if string(data) != actualContent {
		t.Fatalf("исходный файл изменён: %q", string(data))
	}
	if names := tempFileNames(t, dir); len(names) != 0 {
		t.Fatalf("остались временные файлы: %v", names)
	}
	if _, err := db.Exec("DROP TRIGGER panic_markdown_update"); err != nil {
		t.Fatalf("удалить trigger: %v", err)
	}
	repaired, err := r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID после снятия panic: %v", err)
	}
	if repaired.FileHash != actualHash || repaired.Content != actualContent {
		t.Fatalf("GetByID = %+v, ожидается FileHash=%q Content=%q", *repaired, actualHash, actualContent)
	}
}

func setupDeferredCreateFailure(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		t.Fatalf("включить foreign_keys: %v", err)
	}
	statements := []string{
		"CREATE TABLE cleanup_parent (id INTEGER PRIMARY KEY)",
		"CREATE TABLE cleanup_child (id INTEGER PRIMARY KEY, parent_id INTEGER NOT NULL REFERENCES cleanup_parent(id) DEFERRABLE INITIALLY DEFERRED)",
		"CREATE TRIGGER fail_commit_after_insert AFTER INSERT ON markdown_files BEGIN INSERT INTO cleanup_child (parent_id) VALUES (999); END",
	}
	for _, stmt := range statements {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("подготовить commit-ошибку Create: %v", err)
		}
	}
}

func TestCreateCommitFailureCleansNewFile(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)
	content := "содержимое для commit-failure"
	hash := hashHex(content)
	setupDeferredCreateFailure(t, db)

	id, err := r.Create(hash, content)
	if err == nil {
		t.Fatal("Create не вернул ошибку commit")
	}
	if id != 0 {
		t.Fatalf("id = %d, ожидается 0", id)
	}
	if !strings.Contains(err.Error(), "commit create markdown file") {
		t.Fatalf("неожиданная ошибка Create: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, hash+".md")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("файл не удалён после ошибки commit: %v", err)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&count); err != nil {
		t.Fatalf("посчитать строки: %v", err)
	}
	if count != 0 {
		t.Fatalf("строк в БД = %d, ожидается 0", count)
	}
	if names := tempFileNames(t, dir); len(names) != 0 {
		t.Fatalf("остались временные файлы: %v", names)
	}
}

func TestCreateCommitFailureKeepsSharedFile(t *testing.T) {
	dir := t.TempDir()
	r, db := newRepo(t, dir)
	content := "общий файл при commit-failure"
	hash := hashHex(content)
	id, err := r.Create(hash, content)
	if err != nil {
		t.Fatalf("создать исходный файл: %v", err)
	}
	setupDeferredCreateFailure(t, db)

	createdID, err := r.Create(hash, content)
	if err == nil {
		t.Fatal("Create не вернул ошибку commit")
	}
	if createdID != 0 {
		t.Fatalf("id = %d, ожидается 0", createdID)
	}
	if !strings.Contains(err.Error(), "commit create markdown file") {
		t.Fatalf("неожиданная ошибка Create: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dir, hash+".md"))
	if err != nil {
		t.Fatalf("общий файл удалён: %v", err)
	}
	if string(data) != content {
		t.Fatalf("общий файл изменён: %q", string(data))
	}
	got, err := r.GetByID(id)
	if err != nil {
		t.Fatalf("GetByID исходной строки: %v", err)
	}
	if got.FileHash != hash || got.Content != content {
		t.Fatalf("исходная строка повреждена: %+v", *got)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&count); err != nil {
		t.Fatalf("посчитать строки: %v", err)
	}
	if count != 1 {
		t.Fatalf("строк в БД = %d, ожидается 1", count)
	}
	if names := tempFileNames(t, dir); len(names) != 0 {
		t.Fatalf("остались временные файлы: %v", names)
	}
}
