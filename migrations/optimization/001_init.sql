-- Optimization Service: результаты запусков алгоритма (история экономии).
-- Изолированная база parallel_optimization.

CREATE TABLE optimization_runs (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           uuid NOT NULL,
    basket_id         uuid NOT NULL,
    mode              text NOT NULL,
    -- Входной запрос алгоритма (для воспроизводимости и проверки).
    request           jsonb NOT NULL,
    -- Полный результат: корзины-двойники, объяснения замен, компромиссы.
    result            jsonb NOT NULL,
    -- Экономия в копейках (может быть 0 для веерных режимов).
    savings_kopecks   int NOT NULL DEFAULT 0,
    savings_pct       numeric(6,2) NOT NULL DEFAULT 0,
    status            text NOT NULL DEFAULT 'ok'
                      CHECK (status IN ('ok', 'partial', 'infeasible')),
    created_at        timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX optimization_runs_user_idx ON optimization_runs (user_id, created_at DESC);
CREATE INDEX optimization_runs_basket_idx ON optimization_runs (basket_id, created_at DESC);

-- Сохранённые пользователем альтернативные корзины.
CREATE TABLE saved_alternatives (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id      uuid NOT NULL REFERENCES optimization_runs(id) ON DELETE CASCADE,
    user_id     uuid NOT NULL,
    basket_id   uuid NOT NULL,
    label       text NOT NULL,
    variant     jsonb NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX saved_alternatives_user_idx ON saved_alternatives (user_id, created_at DESC);
