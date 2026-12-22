UPDATE stockpile_resources
SET item_count = (
    SELECT SUM(src.item_count)
    FROM stockpile_resources src
    WHERE src.stockpile_id = stockpile_resources.stockpile_id
      AND src.item_id = stockpile_resources.item_id
)
WHERE id IN (
    SELECT MIN(id)
    FROM stockpile_resources
    GROUP BY stockpile_id, item_id
    HAVING COUNT(*) > 1
);

DELETE FROM stockpile_resources
WHERE id NOT IN (
    SELECT MIN(id)
    FROM stockpile_resources
    GROUP BY stockpile_id, item_id
);

CREATE UNIQUE INDEX IF NOT EXISTS ux_stockpile_resources_stockpile_item
    ON stockpile_resources (stockpile_id, item_id);
