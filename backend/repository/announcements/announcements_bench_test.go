package announcements

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"testing"

	"backend/internal/benchdb"
	model "backend/model/announcements"
)

var (
	benchAnnouncementsListSink    []model.Announcement
	benchAnnouncementsItemSink    *model.Announcement
	benchAnnouncementsIDSink      int64
	benchAnnouncementsUpdatedSink bool
	benchAnnouncementsDeletedSink bool
	benchAnnouncementsCleanupSink string
)

type benchAnnouncementsSeed struct {
	announcementIDs []int64
	markdownIDs     []int64
}

type benchAnnouncementsCleanupSeed struct {
	announcementIDs  []int64
	targetMarkdownID int64
}

func benchAnnouncementsHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func benchNewAnnouncementsRepo(b *testing.B) (*AnnouncementRepository, *sql.DB) {
	b.Helper()

	db := benchdb.New(b)
	return New(db), db
}

func benchAnnouncementsInsertBase(b *testing.B, tx *sql.Tx, seed *benchAnnouncementsSeed) {
	b.Helper()

	seed.markdownIDs = make([]int64, 0, 200)
	for i := 0; i < 200; i++ {
		contentIndex := i
		if contentIndex >= 150 {
			contentIndex -= 150
		}
		content := fmt.Sprintf("# Новость клана %d\n\nТекст объявления %d.\n", contentIndex+1, contentIndex+1)
		res, err := tx.Exec("INSERT INTO markdown_files (file_hash) VALUES (?)", benchAnnouncementsHash(content))
		if err != nil {
			b.Fatalf("вставить markdown-файл %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id markdown-файла %d: %v", i, err)
		}
		seed.markdownIDs = append(seed.markdownIDs, id)
	}

	seed.announcementIDs = make([]int64, 0, 300)
	for i := 0; i < 300; i++ {
		res, err := tx.Exec(
			"INSERT INTO announcements (markdown_file_id, title, description) VALUES (?, ?, ?)",
			seed.markdownIDs[i%150],
			fmt.Sprintf("Объявление %d", i+1),
			fmt.Sprintf("Описание объявления %d", i+1),
		)
		if err != nil {
			b.Fatalf("вставить объявление %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id объявления %d: %v", i, err)
		}
		seed.announcementIDs = append(seed.announcementIDs, id)
	}
}

func benchSeedAnnouncements(b *testing.B, db *sql.DB) benchAnnouncementsSeed {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида объявлений: %v", err)
	}
	defer tx.Rollback()

	var seed benchAnnouncementsSeed
	benchAnnouncementsInsertBase(b, tx, &seed)

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид объявлений: %v", err)
	}
	return seed
}

func benchSeedAnnouncementsCleanup(b *testing.B, db *sql.DB, count int) benchAnnouncementsCleanupSeed {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида очистки объявлений: %v", err)
	}
	defer tx.Rollback()

	var base benchAnnouncementsSeed
	benchAnnouncementsInsertBase(b, tx, &base)

	targetContent := "# Целевой markdown объявления\n\nОбщий текст для обновления.\n"
	res, err := tx.Exec("INSERT INTO markdown_files (file_hash) VALUES (?)", benchAnnouncementsHash(targetContent))
	if err != nil {
		b.Fatalf("вставить целевой markdown-файл: %v", err)
	}
	targetMarkdownID, err := res.LastInsertId()
	if err != nil {
		b.Fatalf("id целевого markdown-файла: %v", err)
	}

	ids := make([]int64, 0, count)
	for i := 0; i < count; i++ {
		oldContent := fmt.Sprintf("# Старый markdown %d\n\nТекст старого объявления %d.\n", i+1, i+1)
		res, err := tx.Exec("INSERT INTO markdown_files (file_hash) VALUES (?)", benchAnnouncementsHash(oldContent))
		if err != nil {
			b.Fatalf("вставить старый markdown-файл %d: %v", i, err)
		}
		oldMarkdownID, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id старого markdown-файла %d: %v", i, err)
		}
		res, err = tx.Exec(
			"INSERT INTO announcements (markdown_file_id, title, description) VALUES (?, ?, ?)",
			oldMarkdownID,
			fmt.Sprintf("Объявление очистки %d", i+1),
			fmt.Sprintf("Описание очистки %d", i+1),
		)
		if err != nil {
			b.Fatalf("вставить объявление очистки %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id объявления очистки %d: %v", i, err)
		}
		ids = append(ids, id)
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид очистки объявлений: %v", err)
	}
	return benchAnnouncementsCleanupSeed{announcementIDs: ids, targetMarkdownID: targetMarkdownID}
}

func benchSeedAnnouncementsSharedDelete(b *testing.B, db *sql.DB, count int) []int64 {
	b.Helper()

	tx, err := db.Begin()
	if err != nil {
		b.Fatalf("начать транзакцию сида общего удаления объявлений: %v", err)
	}
	defer tx.Rollback()

	var base benchAnnouncementsSeed
	benchAnnouncementsInsertBase(b, tx, &base)

	ids := make([]int64, 0, count)
	for i := 0; i < count; i++ {
		res, err := tx.Exec(
			"INSERT INTO announcements (markdown_file_id, title, description) VALUES (?, ?, ?)",
			base.markdownIDs[i%150],
			fmt.Sprintf("Удаляемое объявление %d", i+1),
			fmt.Sprintf("Описание удаляемого объявления %d", i+1),
		)
		if err != nil {
			b.Fatalf("вставить удаляемое объявление %d: %v", i, err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			b.Fatalf("id удаляемого объявления %d: %v", i, err)
		}
		ids = append(ids, id)
	}

	if err := tx.Commit(); err != nil {
		b.Fatalf("зафиксировать сид общего удаления объявлений: %v", err)
	}
	return ids
}

func BenchmarkAnnouncementsList(b *testing.B) {
	repo, db := benchNewAnnouncementsRepo(b)
	benchSeedAnnouncements(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		items, err := repo.List()
		if err != nil {
			b.Fatalf("List: %v", err)
		}
		benchAnnouncementsListSink = items
	}
}

func BenchmarkAnnouncementsGetByID(b *testing.B) {
	repo, db := benchNewAnnouncementsRepo(b)
	seed := benchSeedAnnouncements(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		item, err := repo.GetByID(seed.announcementIDs[i%len(seed.announcementIDs)])
		if err != nil {
			b.Fatalf("GetByID: %v", err)
		}
		benchAnnouncementsItemSink = item
	}
}

func BenchmarkAnnouncementsCreate(b *testing.B) {
	repo, db := benchNewAnnouncementsRepo(b)
	seed := benchSeedAnnouncements(b, db)
	in := model.CreateAnnouncementInput{
		Title:          "Новое объявление",
		Description:    "Описание нового объявления",
		MarkdownFileID: seed.markdownIDs[0],
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		id, err := repo.Create(in)
		if err != nil {
			b.Fatalf("Create: %v", err)
		}
		if id <= 0 {
			b.Fatalf("Create: id = %d, ожидается > 0", id)
		}
		benchAnnouncementsIDSink = id
	}
}

func BenchmarkAnnouncementsUpdate(b *testing.B) {
	b.Run("только поля", func(b *testing.B) {
		repo, db := benchNewAnnouncementsRepo(b)
		seed := benchSeedAnnouncements(b, db)
		targetID := seed.announcementIDs[0]
		firstTitle := "Обновлённый заголовок 1"
		firstDescription := "Обновлённое описание 1"
		secondTitle := "Обновлённый заголовок 2"
		secondDescription := "Обновлённое описание 2"
		firstIn := model.UpdateAnnouncementInput{Title: &firstTitle, Description: &firstDescription}
		secondIn := model.UpdateAnnouncementInput{Title: &secondTitle, Description: &secondDescription}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			in := firstIn
			if i%2 == 1 {
				in = secondIn
			}
			updated, err := repo.Update(targetID, in)
			if err != nil {
				b.Fatalf("Update: %v", err)
			}
			if !updated {
				b.Fatalf("Update: updated=false")
			}
			benchAnnouncementsUpdatedSink = updated
		}
	})

	b.Run("смена markdown с общей ссылкой", func(b *testing.B) {
		repo, db := benchNewAnnouncementsRepo(b)
		seed := benchSeedAnnouncements(b, db)
		targetID := seed.announcementIDs[0]
		firstMarkdownID := seed.markdownIDs[0]
		secondMarkdownID := seed.markdownIDs[1]
		toFirst := model.UpdateAnnouncementInput{MarkdownFileID: &firstMarkdownID}
		toSecond := model.UpdateAnnouncementInput{MarkdownFileID: &secondMarkdownID}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			in := toSecond
			if i%2 == 1 {
				in = toFirst
			}
			updated, err := repo.Update(targetID, in)
			if err != nil {
				b.Fatalf("Update: %v", err)
			}
			if !updated {
				b.Fatalf("Update: updated=false")
			}
			benchAnnouncementsUpdatedSink = updated
		}
	})

	b.Run("смена markdown с очисткой", func(b *testing.B) {
		repo, db := benchNewAnnouncementsRepo(b)
		seed := benchSeedAnnouncementsCleanup(b, db, b.N)
		targetMarkdownID := seed.targetMarkdownID
		in := model.UpdateAnnouncementInput{MarkdownFileID: &targetMarkdownID}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			updated, err := repo.Update(seed.announcementIDs[i], in)
			if err != nil {
				b.Fatalf("Update: %v", err)
			}
			if !updated {
				b.Fatalf("Update: updated=false")
			}
			benchAnnouncementsUpdatedSink = updated
		}
	})
}

func BenchmarkAnnouncementsDelete(b *testing.B) {
	b.Run("общая ссылка", func(b *testing.B) {
		repo, db := benchNewAnnouncementsRepo(b)
		ids := benchSeedAnnouncementsSharedDelete(b, db, b.N)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			deleted, err := repo.Delete(ids[i])
			if err != nil {
				b.Fatalf("Delete: %v", err)
			}
			if !deleted {
				b.Fatalf("Delete: deleted=false")
			}
			benchAnnouncementsDeletedSink = deleted
		}
	})

	b.Run("очистка markdown", func(b *testing.B) {
		repo, db := benchNewAnnouncementsRepo(b)
		seed := benchSeedAnnouncementsCleanup(b, db, b.N)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			deleted, err := repo.Delete(seed.announcementIDs[i])
			if err != nil {
				b.Fatalf("Delete: %v", err)
			}
			if !deleted {
				b.Fatalf("Delete: deleted=false")
			}
			benchAnnouncementsDeletedSink = deleted
		}
	})
}

func BenchmarkAnnouncementsCreateTx(b *testing.B) {
	repo, db := benchNewAnnouncementsRepo(b)
	seed := benchSeedAnnouncements(b, db)
	in := model.CreateAnnouncementInput{
		Title:          "Новое объявление через Tx",
		Description:    "Описание нового объявления через Tx",
		MarkdownFileID: seed.markdownIDs[0],
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tx, err := db.Begin()
		if err != nil {
			b.Fatalf("начать транзакцию CreateTx: %v", err)
		}
		id, err := repo.CreateTx(tx, in)
		if err != nil {
			_ = tx.Rollback()
			b.Fatalf("CreateTx: %v", err)
		}
		if err := tx.Commit(); err != nil {
			_ = tx.Rollback()
			b.Fatalf("зафиксировать CreateTx: %v", err)
		}
		if id <= 0 {
			b.Fatalf("CreateTx: id = %d, ожидается > 0", id)
		}
		benchAnnouncementsIDSink = id
	}
}

func BenchmarkAnnouncementsGetByIDTx(b *testing.B) {
	repo, db := benchNewAnnouncementsRepo(b)
	seed := benchSeedAnnouncements(b, db)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tx, err := db.Begin()
		if err != nil {
			b.Fatalf("начать транзакцию GetByIDTx: %v", err)
		}
		item, err := repo.GetByIDTx(tx, seed.announcementIDs[i%len(seed.announcementIDs)])
		if err != nil {
			_ = tx.Rollback()
			b.Fatalf("GetByIDTx: %v", err)
		}
		if err := tx.Commit(); err != nil {
			_ = tx.Rollback()
			b.Fatalf("зафиксировать GetByIDTx: %v", err)
		}
		benchAnnouncementsItemSink = item
	}
}

func BenchmarkAnnouncementsUpdateTx(b *testing.B) {
	repo, db := benchNewAnnouncementsRepo(b)
	seed := benchSeedAnnouncementsCleanup(b, db, b.N)
	targetMarkdownID := seed.targetMarkdownID
	in := model.UpdateAnnouncementInput{MarkdownFileID: &targetMarkdownID}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tx, err := db.Begin()
		if err != nil {
			b.Fatalf("начать транзакцию UpdateTx: %v", err)
		}
		updated, cleanupHash, err := repo.UpdateTx(tx, seed.announcementIDs[i], in)
		if err != nil {
			_ = tx.Rollback()
			b.Fatalf("UpdateTx: %v", err)
		}
		if err := tx.Commit(); err != nil {
			_ = tx.Rollback()
			b.Fatalf("зафиксировать UpdateTx: %v", err)
		}
		if !updated {
			b.Fatalf("UpdateTx: updated=false")
		}
		if cleanupHash == "" {
			b.Fatalf("UpdateTx: cleanupHash пуст")
		}
		benchAnnouncementsUpdatedSink = updated
		benchAnnouncementsCleanupSink = cleanupHash
	}
}

func BenchmarkAnnouncementsDeleteTx(b *testing.B) {
	repo, db := benchNewAnnouncementsRepo(b)
	seed := benchSeedAnnouncementsCleanup(b, db, b.N)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tx, err := db.Begin()
		if err != nil {
			b.Fatalf("начать транзакцию DeleteTx: %v", err)
		}
		deleted, cleanupHash, err := repo.DeleteTx(tx, seed.announcementIDs[i])
		if err != nil {
			_ = tx.Rollback()
			b.Fatalf("DeleteTx: %v", err)
		}
		if err := tx.Commit(); err != nil {
			_ = tx.Rollback()
			b.Fatalf("зафиксировать DeleteTx: %v", err)
		}
		if !deleted {
			b.Fatalf("DeleteTx: deleted=false")
		}
		if cleanupHash == "" {
			b.Fatalf("DeleteTx: cleanupHash пуст")
		}
		benchAnnouncementsDeletedSink = deleted
		benchAnnouncementsCleanupSink = cleanupHash
	}
}

func BenchmarkAnnouncementsWithTx(b *testing.B) {
	repo, db := benchNewAnnouncementsRepo(b)
	seed := benchSeedAnnouncements(b, db)
	targetID := seed.announcementIDs[0]
	firstTitle := "Заголовок через WithTx 1"
	firstDescription := "Описание через WithTx 1"
	secondTitle := "Заголовок через WithTx 2"
	secondDescription := "Описание через WithTx 2"
	firstIn := model.UpdateAnnouncementInput{Title: &firstTitle, Description: &firstDescription}
	secondIn := model.UpdateAnnouncementInput{Title: &secondTitle, Description: &secondDescription}
	var updated bool

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		in := firstIn
		if i%2 == 1 {
			in = secondIn
		}
		err := repo.WithTx(func(tx *sql.Tx) error {
			ok, _, err := repo.UpdateTx(tx, targetID, in)
			if err != nil {
				return err
			}
			updated = ok
			return nil
		})
		if err != nil {
			b.Fatalf("WithTx: %v", err)
		}
		if !updated {
			b.Fatalf("WithTx: updated=false")
		}
		benchAnnouncementsUpdatedSink = updated
	}
}
