-- Auth Service: пользователи и refresh-сессии.
-- Изолированная база parallel_auth.

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE users (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email           text,
    phone           text,
    password_hash   text,
    display_name    text NOT NULL DEFAULT '',
    is_guest        boolean NOT NULL DEFAULT false,
    status          text NOT NULL DEFAULT 'active'
                    CHECK (status IN ('active', 'blocked', 'deleted')),
    email_verified  boolean NOT NULL DEFAULT false,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);

-- Гостевые аккаунты могут существовать без email; обычные — только с уникальным email.
CREATE UNIQUE INDEX users_email_active_idx
    ON users (lower(email))
    WHERE email IS NOT NULL AND status <> 'deleted';

CREATE UNIQUE INDEX users_phone_active_idx
    ON users (phone)
    WHERE phone IS NOT NULL AND status <> 'deleted';

CREATE INDEX users_created_at_idx ON users (created_at DESC);

-- Refresh-сессии: хранится только хеш токена, сам токен не сохраняется.
CREATE TABLE refresh_sessions (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash   text NOT NULL UNIQUE,
    user_agent   text NOT NULL DEFAULT '',
    ip           text NOT NULL DEFAULT '',
    expires_at   timestamptz NOT NULL,
    revoked_at   timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX refresh_sessions_user_idx ON refresh_sessions (user_id, created_at DESC);
CREATE INDEX refresh_sessions_expires_idx ON refresh_sessions (expires_at);

-- Триггер обновления updated_at.
CREATE OR REPLACE FUNCTION set_updated_at() RETURNS trigger AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
