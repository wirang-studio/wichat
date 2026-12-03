-- +goose Up
CREATE TABLE message_attachments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    channel_id uuid NOT NULL REFERENCES channels (id) ON DELETE CASCADE,
    message_id uuid REFERENCES messages (id) ON DELETE SET NULL,
    uploader_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    object_key text NOT NULL,
    filename text NOT NULL,
    content_type text NOT NULL,
    size_bytes bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX message_attachments_channel_id_idx ON message_attachments (channel_id, created_at DESC);
CREATE INDEX message_attachments_message_id_idx ON message_attachments (message_id) WHERE message_id IS NOT NULL;
CREATE UNIQUE INDEX message_attachments_object_key_idx ON message_attachments (object_key);

-- +goose Down
DROP INDEX IF EXISTS message_attachments_object_key_idx;
DROP INDEX IF EXISTS message_attachments_message_id_idx;
DROP INDEX IF EXISTS message_attachments_channel_id_idx;
DROP TABLE IF EXISTS message_attachments;
