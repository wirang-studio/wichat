-- +goose Up
DROP INDEX IF EXISTS messages_channel_created_at;

ALTER TABLE channels
    ADD COLUMN IF NOT EXISTS dm_pair_key text;

UPDATE channels AS c
SET dm_pair_key = pairs.pair_key
FROM (
    SELECT
        channel_id,
        string_agg(user_id::text, ':' ORDER BY user_id::text) AS pair_key
    FROM dm_participants
    GROUP BY channel_id
) AS pairs
WHERE c.id = pairs.channel_id
  AND c.type = 'dm'
  AND c.dm_pair_key IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS channels_group_dm_pair_key_idx
    ON channels (group_id, dm_pair_key)
    WHERE type = 'dm' AND dm_pair_key IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS channels_group_dm_pair_key_idx;

ALTER TABLE channels
    DROP COLUMN IF EXISTS dm_pair_key;

CREATE INDEX IF NOT EXISTS messages_channel_created_at
    ON messages (channel_id, created_at DESC);
