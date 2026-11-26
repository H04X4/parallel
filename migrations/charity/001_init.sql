-- Charity Service: потребности фонда, бюджеты, планы помощи, история.
-- Изолированная база parallel_charity.
--
-- source фиксирует достоверность данных:
--   'verified' — подтверждённые данные фонда (в MVP отсутствует интеграция),
--   'demo'     — демонстрационные данные для показа механики.

CREATE TABLE charity_needs (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    title           text NOT NULL,
    category        text NOT NULL,
    region          text NOT NULL DEFAULT '',
    organization    text NOT NULL DEFAULT '',
    recipients      int NOT NULL DEFAULT 1 CHECK (recipients > 0),
    -- Минимальный набор продуктов для закрытия потребности.
    min_basket_kopecks int NOT NULL DEFAULT 0 CHECK (min_basket_kopecks >= 0),
    required_categories jsonb NOT NULL DEFAULT '[]'::jsonb,
    priority        int NOT NULL DEFAULT 5 CHECK (priority BETWEEN 1 AND 10),
    source          text NOT NULL DEFAULT 'demo' CHECK (source IN ('verified', 'demo')),
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX charity_needs_region_idx ON charity_needs (lower(region));
CREATE INDEX charity_needs_priority_idx ON charity_needs (priority DESC, created_at DESC);

CREATE TABLE charity_budgets (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         uuid,
    name            text NOT NULL,
    amount_kopecks  int NOT NULL CHECK (amount_kopecks > 0),
    recipients      int NOT NULL DEFAULT 1 CHECK (recipients > 0),
    required_categories jsonb NOT NULL DEFAULT '[]'::jsonb,
    restrictions    jsonb NOT NULL DEFAULT '{}'::jsonb,
    source          text NOT NULL DEFAULT 'demo' CHECK (source IN ('verified', 'demo')),
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE charity_plans (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    budget_id       uuid NOT NULL REFERENCES charity_budgets(id) ON DELETE CASCADE,
    -- Результат расчёта: состав корзин, покрытие потребностей, остаток.
    plan            jsonb NOT NULL,
    covered_needs   int NOT NULL DEFAULT 0,
    remaining_kopecks int NOT NULL DEFAULT 0,
    efficiency_pct  numeric(6,2) NOT NULL DEFAULT 0,
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX charity_plans_budget_idx ON charity_plans (budget_id, created_at DESC);

-- История подтверждённой помощи (демо-режим без интеграции с фондом).
CREATE TABLE aid_history (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    description     text NOT NULL,
    region          text NOT NULL DEFAULT '',
    amount_kopecks  int NOT NULL CHECK (amount_kopecks >= 0),
    recipients      int NOT NULL DEFAULT 0,
    confirmed_at    timestamptz NOT NULL DEFAULT now(),
    source          text NOT NULL DEFAULT 'demo' CHECK (source IN ('verified', 'demo')),
    report_url      text
);

CREATE INDEX aid_history_region_idx ON aid_history (lower(region), confirmed_at DESC);
