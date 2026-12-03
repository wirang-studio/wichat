-- +goose Up
ALTER TABLE users
    ADD COLUMN IF NOT EXISTS email_hmac text,
    ADD COLUMN IF NOT EXISTS birth_date_enc text;

CREATE UNIQUE INDEX IF NOT EXISTS users_email_hmac_unique
    ON users (email_hmac)
    WHERE email_hmac IS NOT NULL AND email_hmac <> '';

ALTER TABLE user_connections
    ADD COLUMN IF NOT EXISTS subject_hmac text;

CREATE UNIQUE INDEX IF NOT EXISTS user_connections_login_hmac_unique
    ON user_connections (kind, provider, subject_hmac)
    WHERE subject_hmac IS NOT NULL AND subject_hmac <> '';

-- +goose Down
DROP INDEX IF EXISTS user_connections_login_hmac_unique;
ALTER TABLE user_connections DROP COLUMN IF EXISTS subject_hmac;
DROP INDEX IF EXISTS users_email_hmac_unique;
ALTER TABLE users DROP COLUMN IF EXISTS birth_date_enc, DROP COLUMN IF EXISTS email_hmac;
