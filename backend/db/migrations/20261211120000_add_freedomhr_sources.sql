-- +goose Up
-- Freedom.hr's scrapers are registered under sources 12 (Hrvatska) and 13 (Svijet).
INSERT INTO sources (id, name, is_scrapable, topic_id) VALUES
    (12, 'Freedom.hr', true, 2),
    (13, 'Freedom.hr', true, 3)
ON CONFLICT (id) DO NOTHING;
SELECT setval(pg_get_serial_sequence('sources', 'id'), (SELECT max(id) FROM sources));

-- +goose Down
DELETE FROM sources WHERE id IN (12, 13);
SELECT setval(pg_get_serial_sequence('sources', 'id'), (SELECT max(id) FROM sources));
