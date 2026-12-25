package migrations

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	sqlitemigrate "github.com/golang-migrate/migrate/v4/database/sqlite"
	_ "modernc.org/sqlite"
)

func sdOpenMigrationDB(t *testing.T, foreignKeys bool) (*sql.DB, *migrate.Migrate) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "soft-delete.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("открыть БД: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(1)
	pragma := "PRAGMA foreign_keys = OFF"
	if foreignKeys {
		pragma = "PRAGMA foreign_keys = ON"
	}
	if _, err := db.Exec(pragma); err != nil {
		t.Fatalf("установить foreign_keys: %v", err)
	}
	driver, err := sqlitemigrate.WithInstance(db, &sqlitemigrate.Config{})
	if err != nil {
		t.Fatalf("драйвер миграций: %v", err)
	}
	src, err := NewSource(os.DirFS(filepath.Join("..", "..")))
	if err != nil {
		t.Fatalf("источник миграций: %v", err)
	}
	m, err := migrate.NewWithInstance(SourceName, src, "sqlite", driver)
	if err != nil {
		t.Fatalf("мигратор: %v", err)
	}
	return db, m
}

func sdExecID(t *testing.T, db *sql.DB, query string, args ...any) int64 {
	t.Helper()
	res, err := db.Exec(query, args...)
	if err != nil {
		t.Fatalf("выполнить запрос: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("получить id: %v", err)
	}
	return id
}

func sdCount(t *testing.T, db *sql.DB, query string, args ...any) int {
	t.Helper()
	var n int
	if err := db.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatalf("выполнить подсчёт: %v", err)
	}
	return n
}

func TestSoftDeleteMigration16UpDownUp(t *testing.T) {
	for _, foreignKeys := range []bool{false, true} {
		name := "внешние ключи выключены"
		if foreignKeys {
			name = "внешние ключи включены"
		}
		t.Run(name, func(t *testing.T) {
			db, m := sdOpenMigrationDB(t, foreignKeys)
			if err := m.Steps(15); err != nil {
				t.Fatalf("миграции до 15: %v", err)
			}

			projectID := sdExecID(t, db, "INSERT INTO projects (name, description, icon_id, priority, updated_at) VALUES ('p1', '', '', 1, '')")
			taskID := sdExecID(t, db, "INSERT INTO tasks (name, icon_item_name) VALUES ('t1', 'minecraft:stick')")
			userID := sdExecID(t, db, "INSERT INTO users (nickname, password_hash, created_at) VALUES ('u1', 'x', '2026-01-01T00:00:00Z')")
			stockpileID := sdExecID(t, db, "INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at) VALUES ('s1', 'overworld', 'minecraft:chest', 0, 0, 0, '')")
			resourceID := sdExecID(t, db, "INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, 'minecraft:stick', 5)", stockpileID)
			markdownID := sdExecID(t, db, "INSERT INTO markdown_files (file_hash) VALUES ('hash-1')")
			announcementID := sdExecID(t, db, "INSERT INTO announcements (markdown_file_id, title) VALUES (?, 'a1')", markdownID)
			projectTaskID := sdExecID(t, db, "INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)", projectID, taskID)
			participantID := sdExecID(t, db, "INSERT INTO task_participants (task_id, user_id) VALUES (?, ?)", taskID, userID)

			if err := m.Steps(1); err != nil {
				t.Fatalf("миграция 16 вверх: %v", err)
			}

			checks := []struct {
				table string
				id    int64
			}{
				{"projects", projectID},
				{"stockpiles", stockpileID},
				{"stockpile_resources", resourceID},
				{"announcements", announcementID},
				{"markdown_files", markdownID},
				{"project_tasks", projectTaskID},
				{"task_participants", participantID},
				{"tasks", taskID},
			}
			for _, c := range checks {
				if n := sdCount(t, db, "SELECT deleted FROM "+c.table+" WHERE id = ?", c.id); n != 0 {
					t.Fatalf("%s.deleted = %d, ожидается 0", c.table, n)
				}
			}
			if _, err := db.Exec("UPDATE projects SET deleted = 2 WHERE id = ?", projectID); err == nil {
				t.Fatal("CHECK на deleted не сработал")
			}

			if _, err := db.Exec("UPDATE project_tasks SET deleted = 1 WHERE id = ?", projectTaskID); err != nil {
				t.Fatalf("мягко удалить project_tasks: %v", err)
			}
			activeProjectTask := sdExecID(t, db, "INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)", projectID, taskID)
			if _, err := db.Exec("INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)", projectID, taskID); err == nil {
				t.Fatal("дубликат активной связи project_tasks вставлен")
			}

			if _, err := db.Exec("UPDATE task_participants SET deleted = 1 WHERE id = ?", participantID); err != nil {
				t.Fatalf("мягко удалить task_participants: %v", err)
			}
			activeParticipant := sdExecID(t, db, "INSERT INTO task_participants (task_id, user_id) VALUES (?, ?)", taskID, userID)
			if _, err := db.Exec("INSERT INTO task_participants (task_id, user_id) VALUES (?, ?)", taskID, userID); err == nil {
				t.Fatal("дубликат активного участия вставлен")
			}

			if _, err := db.Exec("UPDATE stockpile_resources SET deleted = 1 WHERE id = ?", resourceID); err != nil {
				t.Fatalf("мягко удалить stockpile_resources: %v", err)
			}
			activeResource := sdExecID(t, db, "INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, 'minecraft:stick', 4)", stockpileID)
			if _, err := db.Exec("INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, 'minecraft:stick', 3)", stockpileID); err == nil {
				t.Fatal("дубликат активного ресурса вставлен")
			}

			deletedProject := sdExecID(t, db, "INSERT INTO projects (name, description, icon_id, priority, updated_at) VALUES ('p2', '', '', 1, '')")
			if _, err := db.Exec("UPDATE projects SET deleted = 1 WHERE id = ?", deletedProject); err != nil {
				t.Fatalf("мягко удалить проект: %v", err)
			}
			deletedStockpile := sdExecID(t, db, "INSERT INTO stockpiles (name, dimension, icon_name, x, y, z, updated_at) VALUES ('s2', 'overworld', 'minecraft:chest', 0, 0, 0, '')")
			if _, err := db.Exec("UPDATE stockpiles SET deleted = 1 WHERE id = ?", deletedStockpile); err != nil {
				t.Fatalf("мягко удалить склад: %v", err)
			}
			deletedMarkdown := sdExecID(t, db, "INSERT INTO markdown_files (file_hash) VALUES ('hash-2')")
			if _, err := db.Exec("UPDATE markdown_files SET deleted = 1 WHERE id = ?", deletedMarkdown); err != nil {
				t.Fatalf("мягко удалить markdown: %v", err)
			}
			deletedAnnouncement := sdExecID(t, db, "INSERT INTO announcements (markdown_file_id, title) VALUES (?, 'a2')", deletedMarkdown)
			if _, err := db.Exec("UPDATE announcements SET deleted = 1 WHERE id = ?", deletedAnnouncement); err != nil {
				t.Fatalf("мягко удалить объявление: %v", err)
			}
			if _, err := db.Exec("UPDATE tasks SET deleted = 1 WHERE id = ?", taskID); err != nil {
				t.Fatalf("мягко удалить задачу: %v", err)
			}

			if err := m.Steps(-1); err != nil {
				t.Fatalf("миграция 16 вниз: %v", err)
			}

			if n := sdCount(t, db, "SELECT COUNT(*) FROM projects WHERE id IN (?, ?)", projectID, deletedProject); n != 1 {
				t.Fatalf("projects после down = %d, ожидается 1", n)
			}
			if n := sdCount(t, db, "SELECT COUNT(*) FROM stockpiles WHERE id IN (?, ?)", stockpileID, deletedStockpile); n != 1 {
				t.Fatalf("stockpiles после down = %d, ожидается 1", n)
			}
			if n := sdCount(t, db, "SELECT COUNT(*) FROM stockpile_resources WHERE id IN (?, ?)", resourceID, activeResource); n != 1 {
				t.Fatalf("stockpile_resources после down = %d, ожидается 1", n)
			}
			if n := sdCount(t, db, "SELECT COUNT(*) FROM announcements WHERE id IN (?, ?)", announcementID, deletedAnnouncement); n != 1 {
				t.Fatalf("announcements после down = %d, ожидается 1", n)
			}
			if n := sdCount(t, db, "SELECT COUNT(*) FROM markdown_files WHERE id IN (?, ?)", markdownID, deletedMarkdown); n != 1 {
				t.Fatalf("markdown_files после down = %d, ожидается 1", n)
			}
			if n := sdCount(t, db, "SELECT COUNT(*) FROM project_tasks WHERE id IN (?, ?)", projectTaskID, activeProjectTask); n != 1 {
				t.Fatalf("project_tasks после down = %d, ожидается 1", n)
			}
			if n := sdCount(t, db, "SELECT COUNT(*) FROM task_participants WHERE id IN (?, ?)", participantID, activeParticipant); n != 1 {
				t.Fatalf("task_participants после down = %d, ожидается 1", n)
			}
			if n := sdCount(t, db, "SELECT deleted FROM tasks WHERE id = ?", taskID); n != 1 {
				t.Fatalf("tasks.deleted после down = %d, ожидается 1", n)
			}
			for _, table := range []string{"projects", "stockpiles", "stockpile_resources", "announcements", "markdown_files"} {
				if n := sdCount(t, db, "SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = 'deleted'", table); n != 0 {
					t.Fatalf("колонка deleted осталась в %s", table)
				}
			}
			if _, err := db.Exec("INSERT INTO project_tasks (project_id, task_id) VALUES (?, ?)", projectID, taskID); err == nil {
				t.Fatal("уникальность project_tasks не восстановлена")
			}
			if _, err := db.Exec("INSERT INTO task_participants (task_id, user_id) VALUES (?, ?)", taskID, userID); err == nil {
				t.Fatal("уникальность task_participants не восстановлена")
			}
			if _, err := db.Exec("INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, 'minecraft:stick', 2)", stockpileID); err == nil {
				t.Fatal("уникальность stockpile_resources не восстановлена")
			}
			if _, err := db.Exec("INSERT INTO stockpile_resources (stockpile_id, item_id, item_count) VALUES (?, 'minecraft:invalid', -1)", stockpileID); err == nil {
				t.Fatal("CHECK item_count потерян после down 16")
			}

			if err := m.Steps(1); err != nil {
				t.Fatalf("повторный up 16: %v", err)
			}
			if n := sdCount(t, db, "SELECT deleted FROM projects WHERE id = ?", projectID); n != 0 {
				t.Fatalf("projects.deleted после повторного up = %d, ожидается 0", n)
			}
			if n := sdCount(t, db, "SELECT deleted FROM tasks WHERE id = ?", taskID); n != 1 {
				t.Fatalf("tasks.deleted после повторного up = %d, ожидается 1", n)
			}
			if n := sdCount(t, db, "SELECT COUNT(*) FROM pragma_table_info('project_tasks') WHERE name = 'deleted'"); n != 1 {
				t.Fatal("project_tasks.deleted отсутствует после повторного up")
			}
		})
	}
}
