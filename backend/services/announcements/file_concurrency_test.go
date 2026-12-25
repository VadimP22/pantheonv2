package announcements

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	_ "modernc.org/sqlite"

	model "backend/model/announcements"
	markmodel "backend/model/markdown_files"
	annrepo "backend/repository/announcements"
	markrepo "backend/repository/markdown_files"
)

func openFileBackedEnv(t *testing.T) (*sql.DB, *markrepo.MarkdownFileRepository, *AnnouncementService, string) {
	t.Helper()
	baseDir := t.TempDir()
	dbPath := filepath.Join(baseDir, "concurrency.db")
	dataDir := filepath.Join(baseDir, "data")

	db, err := sql.Open("sqlite", dbPath+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_txlock=immediate")
	if err != nil {
		t.Fatalf("открыть файловую БД: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

	statements := []string{
		"CREATE TABLE markdown_files (id INTEGER PRIMARY KEY AUTOINCREMENT, file_hash TEXT NOT NULL DEFAULT '', deleted INTEGER NOT NULL DEFAULT 0 CHECK (deleted IN (0, 1)))",
		"CREATE TABLE announcements (id INTEGER PRIMARY KEY AUTOINCREMENT, markdown_file_id INTEGER NOT NULL REFERENCES markdown_files(id), title TEXT NOT NULL, description TEXT NOT NULL DEFAULT '', deleted INTEGER NOT NULL DEFAULT 0 CHECK (deleted IN (0, 1)))",
		"CREATE TABLE sessions (token_hash TEXT PRIMARY KEY, user_id INTEGER NOT NULL)",
		"INSERT INTO sessions (token_hash, user_id) VALUES ('token', 1)",
		"CREATE TABLE unrelated (id INTEGER PRIMARY KEY AUTOINCREMENT, value TEXT NOT NULL)",
		"INSERT INTO unrelated (value) VALUES ('initial')",
	}
	for _, stmt := range statements {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("подготовить схему: %v", err)
		}
	}

	mrepo := markrepo.New(db, dataDir)
	arepo := annrepo.New(db)
	svc := New(arepo, mrepo)
	return db, mrepo, svc, dataDir
}

func TestFileBackedConcurrentReadWrite(t *testing.T) {
	db, mrepo, svc, dataDir := openFileBackedEnv(t)

	var journalMode string
	if err := db.QueryRow("PRAGMA journal_mode").Scan(&journalMode); err != nil {
		t.Fatalf("прочитать journal_mode: %v", err)
	}
	if strings.ToLower(journalMode) != "wal" {
		t.Fatalf("journal_mode = %q, ожидается wal", journalMode)
	}
	var busyTimeout int
	if err := db.QueryRow("PRAGMA busy_timeout").Scan(&busyTimeout); err != nil {
		t.Fatalf("прочитать busy_timeout: %v", err)
	}
	if busyTimeout < 5000 {
		t.Fatalf("busy_timeout = %d, ожидается >= 5000", busyTimeout)
	}

	initialContent := strings.Repeat("seed-", 2048) + "initial"
	seedAnnouncement, err := svc.CreateWithMarkdownContent("seed", "description", initialContent)
	if err != nil {
		t.Fatalf("создать исходное объявление: %v", err)
	}
	mainMarkdownID := seedAnnouncement.MarkdownFileID

	versionA := strings.Repeat("A", 48*1024) + "-A"
	versionB := strings.Repeat("B", 48*1024) + "-B"
	versions := []string{initialContent, versionA, versionB}
	validVersions := make(map[string]struct{}, len(versions))
	for _, content := range versions {
		validVersions[content] = struct{}{}
	}

	const (
		updateCount     = 12
		createCount     = 10
		atomicCount     = 10
		readerWorkers   = 3
		readerLoops     = 40
		authReads       = 80
		announcementOps = 20
	)

	createdIDs := make([]int64, createCount)
	createdContents := make([]string, createCount)
	atomicResults := make([]model.Announcement, atomicCount)
	atomicContents := make([]string, atomicCount)

	errCh := make(chan error, 256)
	start := make(chan struct{})
	var wg sync.WaitGroup

	for reader := 0; reader < readerWorkers; reader++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			<-start
			for i := 0; i < readerLoops; i++ {
				got, err := mrepo.GetByID(mainMarkdownID)
				if err != nil {
					errCh <- fmt.Errorf("reader %d GetByID: %w", index, err)
					return
				}
				if _, ok := validVersions[got.Content]; !ok {
					errCh <- fmt.Errorf("reader %d получил частичное или неожиданное содержимое длиной %d", index, len(got.Content))
					return
				}
				if sha256Hex(got.Content) != got.FileHash {
					errCh <- fmt.Errorf("reader %d: sha256(Content) != FileHash", index)
					return
				}
			}
		}(reader)
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < authReads; i++ {
			var userID int64
			if err := db.QueryRow("SELECT user_id FROM sessions WHERE token_hash = ?", "token").Scan(&userID); err != nil {
				errCh <- fmt.Errorf("auth SELECT: %w", err)
				return
			}
			if userID != 1 {
				errCh <- fmt.Errorf("auth SELECT: user_id = %d", userID)
				return
			}
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < updateCount; i++ {
			content := versionA
			if i%2 == 1 {
				content = versionB
			}
			ok, err := mrepo.Update(mainMarkdownID, content)
			if err != nil {
				errCh <- fmt.Errorf("markdown Update: %w", err)
				return
			}
			if !ok {
				errCh <- fmt.Errorf("markdown Update вернул false")
				return
			}
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < createCount; i++ {
			content := fmt.Sprintf("create-%d-%s", i, strings.Repeat("x", 4096))
			id, err := mrepo.Create(sha256Hex(content), content)
			if err != nil {
				errCh <- fmt.Errorf("markdown Create %d: %w", i, err)
				return
			}
			createdIDs[i] = id
			createdContents[i] = content
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < atomicCount; i++ {
			content := fmt.Sprintf("atomic-%d-%s", i, strings.Repeat("y", 4096))
			announcement, err := svc.CreateWithMarkdownContent(fmt.Sprintf("atomic-%d", i), "description", content)
			if err != nil {
				errCh <- fmt.Errorf("CreateWithMarkdownContent %d: %w", i, err)
				return
			}
			atomicResults[i] = announcement
			atomicContents[i] = content
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < announcementOps; i++ {
			title := fmt.Sprintf("seed-updated-%d", i)
			updated, err := svc.Update(seedAnnouncement.ID, model.UpdateAnnouncementInput{Title: &title})
			if err != nil {
				errCh <- fmt.Errorf("announcement Update: %w", err)
				return
			}
			if updated.Title != title {
				errCh <- fmt.Errorf("announcement Update title = %q, ожидается %q", updated.Title, title)
				return
			}
			got, err := svc.GetByID(seedAnnouncement.ID)
			if err != nil {
				errCh <- fmt.Errorf("announcement GetByID: %w", err)
				return
			}
			if got != updated {
				errCh <- fmt.Errorf("announcement GetByID = %+v, ожидается %+v", got, updated)
				return
			}
			list, err := svc.List()
			if err != nil {
				errCh <- fmt.Errorf("announcement List: %w", err)
				return
			}
			if len(list) == 0 {
				errCh <- fmt.Errorf("announcement List пуст")
				return
			}
		}
	}()

	close(start)
	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Fatalf("%v", err)
	}

	finalMain, err := mrepo.GetByID(mainMarkdownID)
	if err != nil {
		t.Fatalf("GetByID основной строки: %v", err)
	}
	if _, ok := validVersions[finalMain.Content]; !ok || sha256Hex(finalMain.Content) != finalMain.FileHash {
		t.Fatalf("финальное состояние основной строки несогласовано: FileHash=%q len(Content)=%d", finalMain.FileHash, len(finalMain.Content))
	}

	for i := 0; i < createCount; i++ {
		got, err := mrepo.GetByID(createdIDs[i])
		if err != nil {
			t.Fatalf("GetByID create-%d: %v", i, err)
		}
		if got.Content != createdContents[i] || got.FileHash != sha256Hex(createdContents[i]) {
			t.Fatalf("create-%d несогласован: %+v", i, *got)
		}
	}
	for i := 0; i < atomicCount; i++ {
		got, err := mrepo.GetByID(atomicResults[i].MarkdownFileID)
		if err != nil {
			t.Fatalf("GetByID atomic-%d: %v", i, err)
		}
		if got.Content != atomicContents[i] || got.FileHash != sha256Hex(atomicContents[i]) {
			t.Fatalf("atomic-%d markdown несогласован: %+v", i, *got)
		}
		announcement, err := svc.GetByID(atomicResults[i].ID)
		if err != nil {
			t.Fatalf("GetByID atomic announcement-%d: %v", i, err)
		}
		if announcement != atomicResults[i] {
			t.Fatalf("atomic announcement-%d = %+v, ожидается %+v", i, announcement, atomicResults[i])
		}
	}

	var markdownCount, announcementCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&markdownCount); err != nil {
		t.Fatalf("посчитать markdown_files: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM announcements").Scan(&announcementCount); err != nil {
		t.Fatalf("посчитать announcements: %v", err)
	}
	expectedMarkdown := 1 + createCount + atomicCount
	expectedAnnouncements := 1 + atomicCount
	if markdownCount != expectedMarkdown || announcementCount != expectedAnnouncements {
		t.Fatalf("markdown_files=%d announcements=%d, ожидается %d и %d", markdownCount, announcementCount, expectedMarkdown, expectedAnnouncements)
	}

	var orphanAnnouncements int
	if err := db.QueryRow("SELECT COUNT(*) FROM announcements a LEFT JOIN markdown_files m ON m.id = a.markdown_file_id WHERE m.id IS NULL").Scan(&orphanAnnouncements); err != nil {
		t.Fatalf("проверить orphan-объявления: %v", err)
	}
	if orphanAnnouncements != 0 {
		t.Fatalf("найдены объявления без markdown: %d", orphanAnnouncements)
	}

	rows, err := db.Query("SELECT id, file_hash FROM markdown_files ORDER BY id")
	if err != nil {
		t.Fatalf("прочитать markdown_files: %v", err)
	}
	for rows.Next() {
		var (
			id       int64
			fileHash string
		)
		if err := rows.Scan(&id, &fileHash); err != nil {
			_ = rows.Close()
			t.Fatalf("scan markdown_files: %v", err)
		}
		data, err := os.ReadFile(filepath.Join(dataDir, fileHash+".md"))
		if err != nil {
			_ = rows.Close()
			t.Fatalf("прочитать файл строки %d (%s): %v", id, fileHash, err)
		}
		if sha256Hex(string(data)) != fileHash {
			_ = rows.Close()
			t.Fatalf("файл строки %d не соответствует file_hash %q", id, fileHash)
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		t.Fatalf("итерация markdown_files: %v", err)
	}
	if err := rows.Close(); err != nil {
		t.Fatalf("закрыть rows: %v", err)
	}

	expectedFiles := make(map[string]struct{})
	hashRows, err := db.Query("SELECT DISTINCT file_hash FROM markdown_files")
	if err != nil {
		t.Fatalf("прочитать хэши markdown_files: %v", err)
	}
	for hashRows.Next() {
		var fileHash string
		if err := hashRows.Scan(&fileHash); err != nil {
			_ = hashRows.Close()
			t.Fatalf("scan file_hash: %v", err)
		}
		expectedFiles[fileHash+".md"] = struct{}{}
	}
	if err := hashRows.Err(); err != nil {
		_ = hashRows.Close()
		t.Fatalf("итерация file_hash: %v", err)
	}
	if err := hashRows.Close(); err != nil {
		t.Fatalf("закрыть file_hash rows: %v", err)
	}

	entries, err := os.ReadDir(dataDir)
	if err != nil {
		t.Fatalf("прочитать dataDir: %v", err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".tmp-") {
			t.Fatalf("остался temp-файл %q", entry.Name())
		}
		if _, ok := expectedFiles[entry.Name()]; !ok {
			t.Fatalf("неожиданный файл в dataDir: %q", entry.Name())
		}
	}
	for name := range expectedFiles {
		if _, err := os.Stat(filepath.Join(dataDir, name)); err != nil {
			t.Fatalf("ожидаемый файл %q отсутствует: %v", name, err)
		}
	}
}

func TestFileBackedConcurrentUnrelatedWriter(t *testing.T) {
	db, mrepo, svc, dataDir := openFileBackedEnv(t)

	initialContent := strings.Repeat("seed-", 1024) + "initial"
	seedAnnouncement, err := svc.CreateWithMarkdownContent("seed", "description", initialContent)
	if err != nil {
		t.Fatalf("создать исходное объявление: %v", err)
	}
	mainMarkdownID := seedAnnouncement.MarkdownFileID
	versionA := strings.Repeat("A", 32*1024) + "-A"
	versionB := strings.Repeat("B", 32*1024) + "-B"
	versions := []string{initialContent, versionA, versionB}
	validVersions := make(map[string]struct{}, len(versions))
	for _, content := range versions {
		validVersions[content] = struct{}{}
	}

	const (
		unrelatedWrites = 80
		updateCount     = 20
		createCount     = 10
		atomicCount     = 10
		referenceCount  = 10
		readerWorkers   = 2
		readerLoops     = 40
		announcementOps = 15
	)

	createdIDs := make([]int64, createCount)
	createdContents := make([]string, createCount)
	atomicResults := make([]model.Announcement, atomicCount)
	atomicContents := make([]string, atomicCount)
	referenceResults := make([]model.Announcement, referenceCount)

	errCh := make(chan error, 256)
	start := make(chan struct{})
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < unrelatedWrites; i++ {
			tx, err := db.Begin()
			if err != nil {
				errCh <- fmt.Errorf("unrelated begin %d: %w", i, err)
				return
			}
			if _, err := tx.Exec("UPDATE unrelated SET value = ? WHERE id = 1", fmt.Sprintf("value-%d", i)); err != nil {
				_ = tx.Rollback()
				errCh <- fmt.Errorf("unrelated update %d: %w", i, err)
				return
			}
			if err := tx.Commit(); err != nil {
				errCh <- fmt.Errorf("unrelated commit %d: %w", i, err)
				return
			}
		}
	}()

	for reader := 0; reader < readerWorkers; reader++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			<-start
			for i := 0; i < readerLoops; i++ {
				got, err := mrepo.GetByID(mainMarkdownID)
				if err != nil {
					errCh <- fmt.Errorf("reader %d GetByID: %w", index, err)
					return
				}
				if _, ok := validVersions[got.Content]; !ok {
					errCh <- fmt.Errorf("reader %d получил частичное или неожиданное содержимое длиной %d", index, len(got.Content))
					return
				}
				if sha256Hex(got.Content) != got.FileHash {
					errCh <- fmt.Errorf("reader %d: sha256(Content) != FileHash", index)
					return
				}
			}
		}(reader)
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < updateCount; i++ {
			content := versionA
			if i%2 == 1 {
				content = versionB
			}
			ok, err := mrepo.Update(mainMarkdownID, content)
			if err != nil {
				errCh <- fmt.Errorf("markdown Update %d: %w", i, err)
				return
			}
			if !ok {
				errCh <- fmt.Errorf("markdown Update %d вернул false", i)
				return
			}
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < createCount; i++ {
			content := fmt.Sprintf("create-%d-%s", i, strings.Repeat("x", 2048))
			id, err := mrepo.Create(sha256Hex(content), content)
			if err != nil {
				errCh <- fmt.Errorf("markdown Create %d: %w", i, err)
				return
			}
			createdIDs[i] = id
			createdContents[i] = content
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < atomicCount; i++ {
			content := fmt.Sprintf("atomic-%d-%s", i, strings.Repeat("y", 2048))
			announcement, err := svc.CreateWithMarkdownContent(fmt.Sprintf("atomic-%d", i), "description", content)
			if err != nil {
				errCh <- fmt.Errorf("CreateWithMarkdownContent %d: %w", i, err)
				return
			}
			atomicResults[i] = announcement
			atomicContents[i] = content
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < referenceCount; i++ {
			announcement, err := svc.Create(model.CreateAnnouncementInput{
				Title:          fmt.Sprintf("ref-%d", i),
				Description:    "description",
				MarkdownFileID: mainMarkdownID,
			})
			if err != nil {
				errCh <- fmt.Errorf("announcement Create %d: %w", i, err)
				return
			}
			referenceResults[i] = announcement
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < announcementOps; i++ {
			title := fmt.Sprintf("seed-updated-%d", i)
			updated, err := svc.Update(seedAnnouncement.ID, model.UpdateAnnouncementInput{Title: &title})
			if err != nil {
				errCh <- fmt.Errorf("announcement Update %d: %w", i, err)
				return
			}
			got, err := svc.GetByID(seedAnnouncement.ID)
			if err != nil {
				errCh <- fmt.Errorf("announcement GetByID %d: %w", i, err)
				return
			}
			if got != updated {
				errCh <- fmt.Errorf("announcement GetByID %d = %+v, ожидается %+v", i, got, updated)
				return
			}
		}
	}()

	close(start)
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("%v", err)
	}

	finalMain, err := mrepo.GetByID(mainMarkdownID)
	if err != nil {
		t.Fatalf("GetByID основной строки: %v", err)
	}
	if _, ok := validVersions[finalMain.Content]; !ok || sha256Hex(finalMain.Content) != finalMain.FileHash {
		t.Fatalf("финальное состояние основной строки несогласовано")
	}
	for i := 0; i < createCount; i++ {
		got, err := mrepo.GetByID(createdIDs[i])
		if err != nil {
			t.Fatalf("GetByID create-%d: %v", i, err)
		}
		if got.Content != createdContents[i] || got.FileHash != sha256Hex(createdContents[i]) {
			t.Fatalf("create-%d несогласован", i)
		}
	}
	for i := 0; i < atomicCount; i++ {
		got, err := mrepo.GetByID(atomicResults[i].MarkdownFileID)
		if err != nil {
			t.Fatalf("GetByID atomic-%d: %v", i, err)
		}
		if got.Content != atomicContents[i] || got.FileHash != sha256Hex(atomicContents[i]) {
			t.Fatalf("atomic-%d markdown несогласован", i)
		}
		announcement, err := svc.GetByID(atomicResults[i].ID)
		if err != nil {
			t.Fatalf("GetByID atomic announcement-%d: %v", i, err)
		}
		if announcement != atomicResults[i] {
			t.Fatalf("atomic announcement-%d = %+v, ожидается %+v", i, announcement, atomicResults[i])
		}
	}
	for i := 0; i < referenceCount; i++ {
		announcement, err := svc.GetByID(referenceResults[i].ID)
		if err != nil {
			t.Fatalf("GetByID ref-%d: %v", i, err)
		}
		if announcement != referenceResults[i] || announcement.MarkdownFileID != mainMarkdownID {
			t.Fatalf("ref-%d = %+v, ожидается %+v", i, announcement, referenceResults[i])
		}
	}

	var markdownCount, announcementCount, orphanAnnouncements int
	if err := db.QueryRow("SELECT COUNT(*) FROM markdown_files").Scan(&markdownCount); err != nil {
		t.Fatalf("посчитать markdown_files: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM announcements").Scan(&announcementCount); err != nil {
		t.Fatalf("посчитать announcements: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM announcements a LEFT JOIN markdown_files m ON m.id = a.markdown_file_id WHERE m.id IS NULL").Scan(&orphanAnnouncements); err != nil {
		t.Fatalf("проверить orphan-объявления: %v", err)
	}
	expectedMarkdown := 1 + createCount + atomicCount
	expectedAnnouncements := 1 + referenceCount + atomicCount
	if markdownCount != expectedMarkdown || announcementCount != expectedAnnouncements || orphanAnnouncements != 0 {
		t.Fatalf("markdown=%d announcements=%d orphan=%d, ожидается %d, %d, 0", markdownCount, announcementCount, orphanAnnouncements, expectedMarkdown, expectedAnnouncements)
	}

	rows, err := db.Query("SELECT id, file_hash FROM markdown_files ORDER BY id")
	if err != nil {
		t.Fatalf("прочитать markdown_files: %v", err)
	}
	for rows.Next() {
		var (
			id       int64
			fileHash string
		)
		if err := rows.Scan(&id, &fileHash); err != nil {
			_ = rows.Close()
			t.Fatalf("scan markdown_files: %v", err)
		}
		data, err := os.ReadFile(filepath.Join(dataDir, fileHash+".md"))
		if err != nil {
			_ = rows.Close()
			t.Fatalf("прочитать файл строки %d (%s): %v", id, fileHash, err)
		}
		if sha256Hex(string(data)) != fileHash {
			_ = rows.Close()
			t.Fatalf("файл строки %d не соответствует file_hash %q", id, fileHash)
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		t.Fatalf("итерация markdown_files: %v", err)
	}
	if err := rows.Close(); err != nil {
		t.Fatalf("закрыть rows: %v", err)
	}

	expectedFiles := make(map[string]struct{})
	hashRows, err := db.Query("SELECT DISTINCT file_hash FROM markdown_files")
	if err != nil {
		t.Fatalf("прочитать хэши markdown_files: %v", err)
	}
	for hashRows.Next() {
		var fileHash string
		if err := hashRows.Scan(&fileHash); err != nil {
			_ = hashRows.Close()
			t.Fatalf("scan file_hash: %v", err)
		}
		expectedFiles[fileHash+".md"] = struct{}{}
	}
	if err := hashRows.Err(); err != nil {
		_ = hashRows.Close()
		t.Fatalf("итерация file_hash: %v", err)
	}
	if err := hashRows.Close(); err != nil {
		t.Fatalf("закрыть file_hash rows: %v", err)
	}
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		t.Fatalf("прочитать dataDir: %v", err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".tmp-") {
			t.Fatalf("остался temp-файл %q", entry.Name())
		}
		if _, ok := expectedFiles[entry.Name()]; !ok {
			t.Fatalf("неожиданный файл в dataDir: %q", entry.Name())
		}
	}
	for name := range expectedFiles {
		if _, err := os.Stat(filepath.Join(dataDir, name)); err != nil {
			t.Fatalf("ожидаемый файл %q отсутствует: %v", name, err)
		}
	}
}

func TestFileBackedLegacyRepairWithUnrelatedWriter(t *testing.T) {
	db, mrepo, _, dataDir := openFileBackedEnv(t)

	originalContent := "исходное"
	actualContent := "новое полное содержимое"
	originalHash := sha256Hex(originalContent)
	actualHash := sha256Hex(actualContent)
	id, err := mrepo.Create(originalHash, originalContent)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, originalHash+".md"), []byte(actualContent), 0o644); err != nil {
		t.Fatalf("смоделировать legacy-порчу: %v", err)
	}

	type readResult struct {
		item *markmodel.MarkdownFile
		err  error
	}
	results := make(chan readResult, 2)
	errCh := make(chan error, 16)
	start := make(chan struct{})
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 50; i++ {
			tx, err := db.Begin()
			if err != nil {
				errCh <- fmt.Errorf("unrelated begin %d: %w", i, err)
				return
			}
			if _, err := tx.Exec("UPDATE unrelated SET value = ? WHERE id = 1", fmt.Sprintf("repair-value-%d", i)); err != nil {
				_ = tx.Rollback()
				errCh <- fmt.Errorf("unrelated update %d: %w", i, err)
				return
			}
			if err := tx.Commit(); err != nil {
				errCh <- fmt.Errorf("unrelated commit %d: %w", i, err)
				return
			}
		}
	}()

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			item, err := mrepo.GetByID(id)
			results <- readResult{item: item, err: err}
		}()
	}

	close(start)
	wg.Wait()
	close(results)
	close(errCh)

	for err := range errCh {
		t.Fatalf("%v", err)
	}
	for result := range results {
		if result.err != nil {
			t.Fatalf("GetByID: %v", result.err)
		}
		if result.item.FileHash != actualHash || result.item.Content != actualContent {
			t.Fatalf("GetByID = %+v, ожидается FileHash=%q Content=%q", *result.item, actualHash, actualContent)
		}
	}

	var fileHash string
	if err := db.QueryRow("SELECT file_hash FROM markdown_files WHERE id = ?", id).Scan(&fileHash); err != nil {
		t.Fatalf("прочитать file_hash: %v", err)
	}
	if fileHash != actualHash {
		t.Fatalf("file_hash = %q, ожидается %q", fileHash, actualHash)
	}
	actualData, err := os.ReadFile(filepath.Join(dataDir, actualHash+".md"))
	if err != nil {
		t.Fatalf("прочитать восстановленный файл: %v", err)
	}
	if string(actualData) != actualContent {
		t.Fatalf("содержимое восстановленного файла = %q", string(actualData))
	}
	again, err := mrepo.GetByID(id)
	if err != nil {
		t.Fatalf("повторный GetByID: %v", err)
	}
	if again.FileHash != actualHash || again.Content != actualContent {
		t.Fatalf("повторный GetByID = %+v", *again)
	}
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		t.Fatalf("прочитать dataDir: %v", err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".tmp-") {
			t.Fatalf("остался temp-файл %q", entry.Name())
		}
	}
}
