-- 001_init.sql (Postgres) — initial schema. Postgres projects copy this file as migrations/001_init.sql.
-- Conventions: UTF8 database, PK on every table, TEXT + CHECK instead of ENUM, TIMESTAMPTZ,
-- index FKs and lookup columns yourself (Postgres does not index FKs automatically).
-- Generic `users` table as a starting point; replace with your first real entity.

BEGIN;

CREATE TABLE IF NOT EXISTS users (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    username   TEXT        NOT NULL CHECK (char_length(username) <= 50),
    email      TEXT        NOT NULL CHECK (char_length(email) <= 255),
    full_name  TEXT        NOT NULL CHECK (char_length(full_name) <= 100),
    status     TEXT        NOT NULL DEFAULT 'active',
    avatar     TEXT        NULL,
    created_by BIGINT      NULL REFERENCES users (id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(), -- set by the repository on every UPDATE
    deleted_at TIMESTAMPTZ NULL,
    CONSTRAINT ck_users_status CHECK (status IN ('active', 'inactive'))
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_users_email ON users (lower(email)) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_users_username ON users (username) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_users_status ON users (status);
CREATE INDEX IF NOT EXISTS idx_users_created_by ON users (created_by);

COMMIT;
