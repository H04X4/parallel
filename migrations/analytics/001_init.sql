-- Analytics Service: события и агрегаты.
-- Изолированная база parallel_analytics.
--
-- Аналитика анонимизирована: события хранятся без персональных данных,
-- идентификаторы пользователей обезличиваются хешем с солью.

CREATE TABLE events (
    id           bigserial PRIMARY KEY,
    user_hash    text NOT NULL,
    type         text NOT NULL,
    -- Агрегированные метрики события (без PII).
    payload      jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX events_type_time_idx ON events (type, created_at DESC);
CREATE INDEX events_user_hash_idx ON events (user_hash, created_at DESC);

-- Агрегаты для быстрого ответа дашборда (пересчитываются периодически).
CREATE TABLE daily_metrics (
    day          date NOT NULL,
    metric       text NOT NULL,
    value        double precision NOT NULL DEFAULT 0,
    sample_size  int NOT NULL DEFAULT 0,
    PRIMARY KEY (day, metric)
);

CREATE TABLE replacement_stats (
    day            date NOT NULL,
    purpose        text NOT NULL,
    replacements   int NOT NULL DEFAULT 0,
    avg_savings_pct numeric(6,2) NOT NULL DEFAULT 0,
    PRIMARY KEY (day, purpose)
);
