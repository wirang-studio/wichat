-- +goose Up
CREATE TABLE channel_read_states (
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    channel_id uuid NOT NULL REFERENCES channels (id) ON DELETE CASCADE,
    last_read_seq bigint NOT NULL DEFAULT 0,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, channel_id)
);

CREATE INDEX channel_read_states_channel_id_idx
    ON channel_read_states (channel_id);

-- +goose Down
DROP INDEX IF EXISTS channel_read_states_channel_id_idx;
DROP TABLE IF EXISTS channel_read_states;
