ALTER TABLE stockpiles ADD COLUMN updated_at TEXT NOT NULL DEFAULT '';

UPDATE stockpiles SET updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now') WHERE updated_at = '';
