CREATE TABLE IF NOT EXISTS announcements (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    markdown_file_id INTEGER NOT NULL REFERENCES markdown_files(id),
    title            TEXT NOT NULL,
    description      TEXT NOT NULL DEFAULT ''
);
