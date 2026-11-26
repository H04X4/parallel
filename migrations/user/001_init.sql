-- User Service: профили, предпочтения, ограничения.
-- Изолированная база parallel_user. Связь с auth — только по user_id (uuid),
-- без внешних ключей на чужие базы.

CREATE TABLE profiles (
    user_id               uuid PRIMARY KEY,
    first_name            text NOT NULL DEFAULT '',
    last_name             text NOT NULL DEFAULT '',
    city                  text NOT NULL DEFAULT '',
    avatar_url            text,
    -- Покупательские предпочтения: любимые бренды, запрещённые категории и т.п.
    favorite_brands       jsonb NOT NULL DEFAULT '[]'::jsonb,
    restrictions          jsonb NOT NULL DEFAULT '{}'::jsonb,
    optimization_settings jsonb NOT NULL DEFAULT '{}'::jsonb,
    onboarding_completed  boolean NOT NULL DEFAULT false,
    created_at            timestamptz NOT NULL DEFAULT now(),
    updated_at            timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX profiles_city_idx ON profiles (city);

CREATE OR REPLACE FUNCTION set_updated_at() RETURNS trigger AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER profiles_updated_at
    BEFORE UPDATE ON profiles
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
