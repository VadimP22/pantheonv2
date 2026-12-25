CREATE TABLE stockpile_resources_new (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    stockpile_id INTEGER NOT NULL REFERENCES stockpiles(id) ON DELETE CASCADE,
    item_id      TEXT    NOT NULL,
    item_count   INTEGER NOT NULL DEFAULT 0
);

INSERT INTO stockpile_resources_new (id, stockpile_id, item_id, item_count)
SELECT id, stockpile_id, item_id, item_count
FROM stockpile_resources;

DROP TABLE stockpile_resources;

ALTER TABLE stockpile_resources_new RENAME TO stockpile_resources;

CREATE UNIQUE INDEX ux_stockpile_resources_stockpile_item
    ON stockpile_resources (stockpile_id, item_id);
