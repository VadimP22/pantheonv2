package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/golang-migrate/migrate/v4"
	sqlitemigrate "github.com/golang-migrate/migrate/v4/database/sqlite"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "modernc.org/sqlite"

	ctrlannouncements "backend/controller/announcements"
	ctrlauth "backend/controller/auth"
	ctrlcompletions "backend/controller/item_completions"
	ctrlreg "backend/controller/item_registry"
	ctrlmarkdown "backend/controller/markdown_files"
	ctrlprojects "backend/controller/projects"
	ctrlresources "backend/controller/stockpile_resources"
	ctrlstockpiles "backend/controller/stockpiles"
	ctrltaskparticipants "backend/controller/task_participants"
	ctrltasks "backend/controller/tasks"
	ctrlusers "backend/controller/users"
	"backend/lib/adminseed"
	"backend/lib/langseed"
	"backend/middleware/authguard"
	repoannouncements "backend/repository/announcements"
	repoauth "backend/repository/auth"
	reporeg "backend/repository/item_registry"
	repomarkdown "backend/repository/markdown_files"
	repoprojects "backend/repository/projects"
	reporesources "backend/repository/stockpile_resources"
	repostockpiles "backend/repository/stockpiles"
	repotaskparticipants "backend/repository/task_participants"
	repostasks "backend/repository/tasks"
	svcannouncements "backend/services/announcements"
	svcauth "backend/services/auth"
	svccompletions "backend/services/item_completions"
	svcreg "backend/services/item_registry"
	svcmarkdown "backend/services/markdown_files"
	svcprojects "backend/services/projects"
	svcresources "backend/services/stockpile_resources"
	svcstockpiles "backend/services/stockpiles"
	svctaskparticipants "backend/services/task_participants"
	svctasks "backend/services/tasks"
	svcusers "backend/services/users"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("fatal: %v", err)
	}
}

func run() error {
	// Путь к файлу базы данных SQLite.
	dbPath := "backend.db"
	if p := os.Getenv("DATABASE_PATH"); p != "" {
		dbPath = p
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return fmt.Errorf("open sqlite: %w", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		return fmt.Errorf("ping sqlite: %w", err)
	}

	driver, err := sqlitemigrate.WithInstance(db, &sqlitemigrate.Config{})
	if err != nil {
		return fmt.Errorf("migrate database driver: %w", err)
	}

	// Абсолютный путь к каталогу миграций (file:// схема требует путь или file-url).
	migrationsDir := filepath.Join(".", "migrations")
	if p := os.Getenv("MIGRATIONS_DIR"); p != "" {
		migrationsDir = p
	}
	abs, err := filepath.Abs(migrationsDir)
	if err != nil {
		return fmt.Errorf("abs migrations dir: %w", err)
	}

	sourceURL := "file://" + filepath.ToSlash(abs)
	m, err := migrate.NewWithDatabaseInstance(sourceURL, "sqlite", driver)
	if err != nil {
		return fmt.Errorf("init migrations: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("apply migrations: %w", err)
	}

	ver, dirty, err := m.Version()
	if err != nil && !errors.Is(err, migrate.ErrNilVersion) {
		return fmt.Errorf("get migrations version: %w", err)
	}
	log.Printf("migrations up to date (version=%d dirty=%v)", ver, dirty)

	// Заполнение справочных таблиц из данных, встроенных в бинарник.
	if err := langseed.Run(db); err != nil {
		return fmt.Errorf("seed data: %w", err)
	}

	// Сидирование администратора при первом старте.
	if err := adminseed.Run(db); err != nil {
		return fmt.Errorf("seed admin: %w", err)
	}

	// Каталог markdown-файлов; содержимое хранится в файлах каталога DATA_DIR.
	dataDir := os.Getenv("DATA_DIR")
	if dataDir == "" {
		dataDir = ".data"
	}

	// HTTP-сервер: маршруты собираются в buildHandler (который покрыт тестами).
	handler := buildHandler(db, dataDir)

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("http server listening on %s", addr)
	return server.ListenAndServe()
}

// buildHandler собирает HTTP-обработчик приложения: репозиторий -> сервис ->
// контроллер, регистрирует все маршруты и оборачивает их authguard. Соединение
// db должно быть готовым (миграции и сидирование выполняет вызывающий);
// dataDir — каталог хранения markdown-файлов.
func buildHandler(db *sql.DB, dataDir string) http.Handler {
	// Репозиторий -> сервис -> контроллер.
	repo := repostockpiles.New(db)
	svc := svcstockpiles.New(repo)
	ctrl := ctrlstockpiles.New(svc)

	repoReg := reporeg.New(db)
	svcReg := svcreg.New(repoReg)
	ctrlReg := ctrlreg.New(svcReg)

	svcCompletions := svccompletions.New(repoReg)
	ctrlCompletions := ctrlcompletions.New(svcCompletions)

	repoResources := reporesources.New(db)
	svcResources := svcresources.New(repoResources, repo, repoReg)
	ctrlResources := ctrlresources.New(svcResources)

	repoTasks := repostasks.New(db)
	repoProjects := repoprojects.New(db)
	svcProjects := svcprojects.New(repoProjects)
	ctrlProjects := ctrlprojects.New(svcProjects)
	svcTasks := svctasks.New(repoTasks, svcResources, repoReg, svcProjects)
	ctrlTasks := ctrltasks.New(svcTasks)

	repoParticipants := repotaskparticipants.New(db)
	svcParticipants := svctaskparticipants.New(repoParticipants, svcTasks)
	ctrlParticipants := ctrltaskparticipants.New(svcParticipants)

	repoAuth := repoauth.New(db)
	svcAuth := svcauth.New(repoAuth)
	ctrlAuth := ctrlauth.New(svcAuth)

	svcUsers := svcusers.New(repoAuth)
	ctrlUsers := ctrlusers.New(svcUsers)

	// Markdown-файлы: содержимое хранится в файлах каталога dataDir.
	repoMarkdown := repomarkdown.New(db, dataDir)
	svcMarkdown := svcmarkdown.New(repoMarkdown)
	ctrlMarkdown := ctrlmarkdown.New(svcMarkdown)

	repoAnnouncements := repoannouncements.New(db)
	svcAnnouncements := svcannouncements.New(repoAnnouncements, repoMarkdown)
	ctrlAnnouncements := ctrlannouncements.New(svcAnnouncements)

	mux := http.NewServeMux()
	ctrlProjects.Register(mux)
	ctrl.Register(mux)
	ctrlResources.Register(mux)
	ctrlReg.Register(mux)
	ctrlCompletions.Register(mux)
	ctrlTasks.Register(mux)
	ctrlParticipants.Register(mux)
	ctrlAuth.Register(mux)
	ctrlUsers.Register(mux)
	ctrlMarkdown.Register(mux)
	ctrlAnnouncements.Register(mux)

	return authguard.New(svcAuth)(mux)
}
