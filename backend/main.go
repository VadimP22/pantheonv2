package main

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/golang-migrate/migrate/v4"
	sqlitemigrate "github.com/golang-migrate/migrate/v4/database/sqlite"
	_ "modernc.org/sqlite"

	ctrlannouncements "backend/controller/announcements"
	ctrlauth "backend/controller/auth"
	ctrlglobalsearch "backend/controller/global_search"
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
	"backend/lib/migrations"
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
	svcglobalsearch "backend/services/global_search"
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

//go:embed migrations
var migrationsFS embed.FS

const (
	sqliteBusyTimeoutMS = 5000
	sqliteMaxOpenConns  = 10
	sqliteMaxIdleConns  = 10
)

func sqliteDSN(dbPath string) (string, error) {
	base, rawQuery, _ := strings.Cut(dbPath, "?")
	values, err := url.ParseQuery(rawQuery)
	if err != nil {
		return "", fmt.Errorf("parse sqlite dsn query: %w", err)
	}

	values.Add("_pragma", fmt.Sprintf("busy_timeout(%d)", sqliteBusyTimeoutMS))
	values.Add("_pragma", "foreign_keys(ON)")
	values.Add("_pragma", "journal_mode(WAL)")
	values.Set("_txlock", "immediate")
	return base + "?" + values.Encode(), nil
}

func openDatabase(dbPath string) (*sql.DB, error) {
	dsn, err := sqliteDSN(dbPath)
	if err != nil {
		return nil, fmt.Errorf("build sqlite dsn: %w", err)
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(sqliteMaxOpenConns)
	db.SetMaxIdleConns(sqliteMaxIdleConns)
	db.SetConnMaxLifetime(0)
	db.SetConnMaxIdleTime(0)
	return db, nil
}

func migrateDatabase(db *sql.DB) (uint, bool, error) {
	driver, err := sqlitemigrate.WithInstance(db, &sqlitemigrate.Config{})
	if err != nil {
		return 0, false, fmt.Errorf("migrate database driver: %w", err)
	}

	src, err := migrations.NewSource(migrationsFS)
	if err != nil {
		return 0, false, fmt.Errorf("init embedded migrations source: %w", err)
	}
	m, err := migrate.NewWithInstance(migrations.SourceName, src, "sqlite", driver)
	if err != nil {
		return 0, false, fmt.Errorf("init migrations: %w", err)
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return 0, false, fmt.Errorf("apply migrations: %w", err)
	}

	ver, dirty, err := m.Version()
	if err != nil && !errors.Is(err, migrate.ErrNilVersion) {
		return 0, false, fmt.Errorf("get migrations version: %w", err)
	}
	if errors.Is(err, migrate.ErrNilVersion) {
		return 0, false, nil
	}
	return ver, dirty, nil
}

func run() error {
	dbPath := "backend.db"
	if p := os.Getenv("DATABASE_PATH"); p != "" {
		dbPath = p
	}

	db, err := openDatabase(dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		return fmt.Errorf("ping sqlite: %w", err)
	}

	ver, dirty, err := migrateDatabase(db)
	if err != nil {
		return err
	}
	log.Printf("migrations up to date (version=%d dirty=%v)", ver, dirty)

	if err := langseed.Run(db); err != nil {
		return fmt.Errorf("seed data: %w", err)
	}

	if err := adminseed.Run(db); err != nil {
		return fmt.Errorf("seed admin: %w", err)
	}

	dataDir := os.Getenv("DATA_DIR")
	if dataDir == "" {
		dataDir = ".data"
	}

	handler := buildHandler(db, dataDir)
	handler = wrapHandler(handler)

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("http server listening on %s", addr)
	return server.ListenAndServe()
}

func buildHandler(db *sql.DB, dataDir string) http.Handler {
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

	repoMarkdown := repomarkdown.New(db, dataDir)
	svcMarkdown := svcmarkdown.New(repoMarkdown)
	ctrlMarkdown := ctrlmarkdown.New(svcMarkdown)

	repoAnnouncements := repoannouncements.New(db)
	svcAnnouncements := svcannouncements.New(repoAnnouncements, repoMarkdown)
	ctrlAnnouncements := ctrlannouncements.New(svcAnnouncements)

	svcGlobalSearch := svcglobalsearch.New(svcProjects, svcTasks, svc)
	ctrlGlobalSearch := ctrlglobalsearch.New(svcGlobalSearch)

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
	ctrlGlobalSearch.Register(mux)

	return authguard.New(svcAuth)(mux)
}
