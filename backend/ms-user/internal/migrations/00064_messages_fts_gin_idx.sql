-- +goose Up
CREATE INDEX IF NOT EXISTS messages_body_fts_idx
    ON messages USING GIN (to_tsvector('simple', body))
    WHERE deleted_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS messages_body_fts_idx;
