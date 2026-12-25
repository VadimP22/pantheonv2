package langseed

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"sort"
	"strings"
)

//go:embed data/ru.json
var ruJSON []byte

var itemKeyRe = regexp.MustCompile(`^(?:item|block)\.minecraft\.([a-z0-9_/]+)$`)

type rowQuerier interface {
	QueryRow(query string, args ...any) *sql.Row
}

type seedEntry struct {
	itemID string
	name   string
}

func Run(db *sql.DB) error {
	seeded, err := isSeeded(db, "ru")
	if err != nil {
		return err
	}
	if seeded {
		log.Printf("seed ru: already seeded, skip")
		return nil
	}
	return seedRU(db)
}

func seedRU(db *sql.DB) error {
	entries, err := prepareEntries()
	if err != nil {
		return err
	}
	total := len(entries)

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin seed tx: %w", err)
	}
	defer tx.Rollback()

	seeded, err := isSeeded(tx, "ru")
	if err != nil {
		return err
	}
	if seeded {
		log.Printf("seed ru: already seeded, skip")
		return nil
	}

	stmt, err := tx.Prepare(
		"INSERT OR IGNORE INTO item_localizations (lang, item_id, item_name) VALUES (?, ?, ?)")
	if err != nil {
		return fmt.Errorf("prepare seed insert: %w", err)
	}
	defer stmt.Close()

	inserted := 0
	for _, entry := range entries {
		res, err := stmt.Exec("ru", entry.itemID, entry.name)
		if err != nil {
			return fmt.Errorf("seed insert lang=ru item=%q: %w", entry.itemID, err)
		}
		if n, _ := res.RowsAffected(); n > 0 {
			inserted++
		}
	}

	if _, err := tx.Exec(
		"INSERT OR IGNORE INTO seeded_languages (lang) VALUES ('ru')"); err != nil {
		return fmt.Errorf("mark seeded lang ru: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit seed tx: %w", err)
	}

	log.Printf("seed ru: %d записей, вставлено новых %d", total, inserted)
	return nil
}

func prepareEntries() ([]seedEntry, error) {
	var kv map[string]string
	if err := json.Unmarshal(ruJSON, &kv); err != nil {
		return nil, fmt.Errorf("parse embedded ru.json: %w", err)
	}

	entries := make([]seedEntry, 0, len(kv))
	for _, prefix := range []string{"item.", "block."} {
		keys := make([]string, 0, len(kv))
		for key := range kv {
			if strings.HasPrefix(key, prefix) {
				keys = append(keys, key)
			}
		}
		sort.Strings(keys)
		for _, key := range keys {
			name := kv[key]
			m := itemKeyRe.FindStringSubmatch(key)
			if m == nil || name == "" {
				continue
			}
			entries = append(entries, seedEntry{
				itemID: "minecraft:" + m[1],
				name:   name,
			})
		}
	}
	return entries, nil
}

func isSeeded(q rowQuerier, lang string) (bool, error) {
	var one int
	err := q.QueryRow(
		"SELECT 1 FROM seeded_languages WHERE lang = ?", lang).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("check seeded lang %q: %w", lang, err)
	}
	return true, nil
}
