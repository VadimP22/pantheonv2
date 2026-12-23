package markdown_files

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestWriteFileAtomic(t *testing.T) {
	t.Run("каталог отсутствует", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "missing")
		r, _ := newRepo(t, dir)
		content := "содержимое"
		hash := hashHex(content)

		err := r.writeFileAtomic(hash, content)
		if err == nil {
			t.Fatal("writeFileAtomic не вернул ошибку при отсутствующем каталоге")
		}
		if !strings.Contains(err.Error(), `create temp markdown file "`+hash+`"`) {
			t.Fatalf("неожиданная ошибка writeFileAtomic: %v", err)
		}
		if _, statErr := os.Stat(dir); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("каталог не должен создаваться: %v", statErr)
		}
		if names := tempFileNames(t, dir); len(names) != 0 {
			t.Fatalf("остались временные файлы: %v", names)
		}
	})

	t.Run("цель является каталогом", func(t *testing.T) {
		dir := t.TempDir()
		r, _ := newRepo(t, dir)
		content := "содержимое"
		hash := hashHex(content)
		target := r.filePath(hash)
		if err := os.Mkdir(target, 0o755); err != nil {
			t.Fatalf("создать целевой каталог: %v", err)
		}

		err := r.writeFileAtomic(hash, content)
		if err == nil {
			t.Fatal("writeFileAtomic не вернул ошибку при цели-каталоге")
		}
		if !strings.Contains(err.Error(), `write markdown file "`+hash+`"`) {
			t.Fatalf("неожиданная ошибка writeFileAtomic: %v", err)
		}
		if info, statErr := os.Stat(target); statErr != nil || !info.IsDir() {
			t.Fatalf("целевой каталог изменён: info=%v err=%v", info, statErr)
		}
		if names := tempFileNames(t, dir); len(names) != 0 {
			t.Fatalf("остались временные файлы: %v", names)
		}
	})

	t.Run("успешная запись", func(t *testing.T) {
		dir := t.TempDir()
		r, _ := newRepo(t, dir)
		content := "успешное содержимое"
		hash := hashHex(content)

		if err := r.writeFileAtomic(hash, content); err != nil {
			t.Fatalf("writeFileAtomic: %v", err)
		}

		target := r.filePath(hash)
		data, err := os.ReadFile(target)
		if err != nil {
			t.Fatalf("прочитать записанный файл: %v", err)
		}
		if string(data) != content {
			t.Fatalf("содержимое файла = %q, ожидается %q", string(data), content)
		}
		info, err := os.Stat(target)
		if err != nil {
			t.Fatalf("получить информацию о файле: %v", err)
		}
		wantPerm := os.FileMode(0o644)
		if runtime.GOOS == "windows" {
			wantPerm = 0o666
		}
		if got := info.Mode().Perm(); got != wantPerm {
			t.Fatalf("права файла = %o, ожидается %o", got, wantPerm)
		}
		if names := tempFileNames(t, dir); len(names) != 0 {
			t.Fatalf("остались временные файлы: %v", names)
		}
	})
}

func TestCleanupNewFile(t *testing.T) {
	t.Run("файл уже отсутствует", func(t *testing.T) {
		dir := t.TempDir()
		r, _ := newRepo(t, dir)
		l := &LockedMarkdownFileRepository{repo: r}
		hash := hashHex("отсутствует")

		if err := l.CleanupNewFile(hash); err != nil {
			t.Fatalf("CleanupNewFile отсутствующего файла: %v", err)
		}
		if err := l.CleanupNewFile(hash); err != nil {
			t.Fatalf("повторный CleanupNewFile отсутствующего файла: %v", err)
		}
	})

	t.Run("ссылка в БД сохраняет файл", func(t *testing.T) {
		dir := t.TempDir()
		r, db := newRepo(t, dir)
		l := &LockedMarkdownFileRepository{repo: r}
		content := "общий файл"
		hash := hashHex(content)
		if _, err := db.Exec("INSERT INTO markdown_files (file_hash) VALUES (?)", hash); err != nil {
			t.Fatalf("вставить строку markdown_files: %v", err)
		}
		path := r.filePath(hash)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("создать файл: %v", err)
		}

		if err := l.CleanupNewFile(hash); err != nil {
			t.Fatalf("CleanupNewFile: %v", err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("файл должен сохраниться: %v", err)
		}
		if string(data) != content {
			t.Fatalf("содержимое файла = %q, ожидается %q", string(data), content)
		}
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files WHERE file_hash = ?", hash).Scan(&count); err != nil {
			t.Fatalf("посчитать строки markdown_files: %v", err)
		}
		if count != 1 {
			t.Fatalf("строк с hash = %d, ожидается 1", count)
		}
	})

	t.Run("ошибка проверки ссылок", func(t *testing.T) {
		dir := t.TempDir()
		r, db := newRepo(t, dir)
		l := &LockedMarkdownFileRepository{repo: r}
		hash := hashHex("оставить при закрытой БД")
		path := r.filePath(hash)
		if err := os.WriteFile(path, []byte("содержимое"), 0o644); err != nil {
			t.Fatalf("создать файл: %v", err)
		}
		if err := db.Close(); err != nil {
			t.Fatalf("закрыть БД: %v", err)
		}

		err := l.CleanupNewFile(hash)
		if err == nil {
			t.Fatal("CleanupNewFile не вернул ошибку проверки ссылок")
		}
		if !strings.Contains(err.Error(), `check markdown file references "`+hash+`"`) {
			t.Fatalf("неожиданная ошибка CleanupNewFile: %v", err)
		}
		if _, statErr := os.Stat(path); statErr != nil {
			t.Fatalf("файл должен сохраниться при ошибке проверки ссылок: %v", statErr)
		}
	})

	t.Run("ошибка удаления непустого каталога", func(t *testing.T) {
		dir := t.TempDir()
		r, _ := newRepo(t, dir)
		l := &LockedMarkdownFileRepository{repo: r}
		hash := hashHex("непустой каталог")
		path := r.filePath(hash)
		if err := os.Mkdir(path, 0o755); err != nil {
			t.Fatalf("создать каталог на месте файла: %v", err)
		}
		keepPath := filepath.Join(path, "keep")
		if err := os.WriteFile(keepPath, []byte("keep"), 0o644); err != nil {
			t.Fatalf("создать файл внутри каталога: %v", err)
		}

		err := l.CleanupNewFile(hash)
		if err == nil {
			t.Fatal("CleanupNewFile не вернул ошибку удаления")
		}
		if !strings.Contains(err.Error(), `remove markdown file "`+hash+`"`) {
			t.Fatalf("неожиданная ошибка CleanupNewFile: %v", err)
		}
		if _, statErr := os.Stat(keepPath); statErr != nil {
			t.Fatalf("содержимое каталога не должно удаляться: %v", statErr)
		}
	})
}

func TestEnsureFile(t *testing.T) {
	t.Run("ошибка создания каталога", func(t *testing.T) {
		root := t.TempDir()
		dir := filepath.Join(root, "blocked")
		if err := os.WriteFile(dir, []byte("blocker"), 0o644); err != nil {
			t.Fatalf("создать файл-блокировщик: %v", err)
		}
		r, _ := newRepo(t, dir)
		l := &LockedMarkdownFileRepository{repo: r}
		content := "содержимое"
		hash := hashHex(content)

		created, err := l.ensureFile(hash, content)
		if err == nil {
			t.Fatal("ensureFile не вернул ошибку создания каталога")
		}
		if created {
			t.Fatal("ensureFile вернул created=true при ошибке")
		}
		if !strings.Contains(err.Error(), "create data dir") {
			t.Fatalf("неожиданная ошибка ensureFile: %v", err)
		}
		entries, readErr := os.ReadDir(root)
		if readErr != nil {
			t.Fatalf("прочитать каталог: %v", readErr)
		}
		if len(entries) != 1 || entries[0].Name() != "blocked" {
			t.Fatalf("созданы лишние файлы: %v", entries)
		}
		if names := tempFileNames(t, root); len(names) != 0 {
			t.Fatalf("остались временные файлы: %v", names)
		}
	})

	t.Run("ошибка чтения, отличная от ErrNotExist", func(t *testing.T) {
		dir := t.TempDir()
		r, _ := newRepo(t, dir)
		l := &LockedMarkdownFileRepository{repo: r}
		content := "содержимое в каталоге"
		hash := hashHex(content)
		path := r.filePath(hash)
		if err := os.Mkdir(path, 0o755); err != nil {
			t.Fatalf("создать каталог на месте файла: %v", err)
		}

		created, err := l.ensureFile(hash, content)
		if err == nil {
			t.Fatal("ensureFile не вернул ошибку чтения")
		}
		if created {
			t.Fatal("ensureFile вернул created=true при ошибке")
		}
		if errors.Is(err, os.ErrNotExist) {
			t.Fatalf("ошибка не должна быть ErrNotExist: %v", err)
		}
		if !strings.Contains(err.Error(), `read markdown file "`+hash+`"`) {
			t.Fatalf("неожиданная ошибка ensureFile: %v", err)
		}
		if info, statErr := os.Stat(path); statErr != nil || !info.IsDir() {
			t.Fatalf("каталог на месте файла изменён: info=%v err=%v", info, statErr)
		}
		if names := tempFileNames(t, dir); len(names) != 0 {
			t.Fatalf("остались временные файлы: %v", names)
		}
	})
}
