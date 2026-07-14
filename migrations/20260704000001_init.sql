-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS users
(
    id            BIGINT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    login         VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS users_login_unique ON users (login);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE SEQUENCE IF NOT EXISTS secrets_version_seq;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS secrets
(
    id         BIGINT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    user_id    BIGINT       NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    type       VARCHAR(32)  NOT NULL,
    name       VARCHAR(255) NOT NULL,
    meta       TEXT         NOT NULL DEFAULT '',
    data       BYTEA        NOT NULL,
    version    BIGINT       NOT NULL DEFAULT nextval('secrets_version_seq'),
    deleted    BOOLEAN      NOT NULL DEFAULT false,
    updated_at BIGINT       NOT NULL DEFAULT 0
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS secrets_user_name_unique
    ON secrets (user_id, name) WHERE deleted = false;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS secrets_user_version_idx ON secrets (user_id, version);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS secrets;
-- +goose StatementEnd

-- +goose StatementBegin
DROP SEQUENCE IF EXISTS secrets_version_seq;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS users;
-- +goose StatementEnd
