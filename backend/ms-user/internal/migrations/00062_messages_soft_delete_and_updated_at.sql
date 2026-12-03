-- +goose Up
ALTER TABLE messages
    ADD COLUMN IF NOT EXISTS updated_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN IF NOT EXISTS deleted_at timestamptz,
    ADD COLUMN IF NOT EXISTS deleted_by uuid REFERENCES users (id) ON DELETE SET NULL;

UPDATE messages
SET updated_at = COALESCE(edited_at, pinned_at, created_at);

CREATE INDEX IF NOT EXISTS messages_channel_updated_at_idx
    ON messages (channel_id, updated_at ASC);

ALTER TABLE messages
    ALTER COLUMN author_id DROP NOT NULL,
    DROP CONSTRAINT IF EXISTS messages_author_id_fkey,
    ADD CONSTRAINT messages_author_id_fkey
        FOREIGN KEY (author_id) REFERENCES users (id) ON DELETE SET NULL;

ALTER TABLE channels
    ALTER COLUMN created_by DROP NOT NULL,
    DROP CONSTRAINT IF EXISTS channels_created_by_fkey,
    ADD CONSTRAINT channels_created_by_fkey
        FOREIGN KEY (created_by) REFERENCES users (id) ON DELETE SET NULL;

-- +goose Down
ALTER TABLE channels
    DROP CONSTRAINT IF EXISTS channels_created_by_fkey,
    ADD CONSTRAINT channels_created_by_fkey
        FOREIGN KEY (created_by) REFERENCES users (id);

ALTER TABLE messages
    DROP CONSTRAINT IF EXISTS messages_author_id_fkey,
    ADD CONSTRAINT messages_author_id_fkey
        FOREIGN KEY (author_id) REFERENCES users (id);

DROP INDEX IF EXISTS messages_channel_updated_at_idx;

ALTER TABLE messages
    DROP COLUMN IF EXISTS deleted_by,
    DROP COLUMN IF EXISTS deleted_at,
    DROP COLUMN IF EXISTS updated_at;
