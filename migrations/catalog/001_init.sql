-- Catalog Service: магазины, категории, товары.
-- Изолированная база parallel_catalog.
--
-- Поле source фиксирует происхождение данных:
--   'live' — получено из внешнего API Пятёрочки,
--   'demo' — явно помеченный демонстрационный каталог (не выдаётся за реальный).
-- Поле price_updated_at показывает, насколько актуальны цены.

CREATE TABLE stores (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    sap_code     text NOT NULL UNIQUE,
    name         text NOT NULL,
    address      text NOT NULL DEFAULT '',
    city         text NOT NULL DEFAULT '',
    longitude    double precision,
    latitude     double precision,
    source       text NOT NULL DEFAULT 'demo' CHECK (source IN ('live', 'demo')),
    fetched_at   timestamptz NOT NULL DEFAULT now(),
    created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX stores_city_idx ON stores (lower(city));
CREATE INDEX stores_geo_idx ON stores (latitude, longitude);

CREATE TABLE categories (
    id          text NOT NULL,
    store_id    uuid NOT NULL REFERENCES stores(id) ON DELETE CASCADE,
    parent_id   text,
    name        text NOT NULL,
    sort_order  int NOT NULL DEFAULT 0,
    image_url   text,
    source      text NOT NULL DEFAULT 'demo' CHECK (source IN ('live', 'demo')),
    fetched_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (store_id, id)
);

CREATE INDEX categories_parent_idx ON categories (store_id, parent_id);

CREATE TABLE products (
    id                   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    store_id             uuid NOT NULL REFERENCES stores(id) ON DELETE CASCADE,
    plu                  text NOT NULL,
    name                 text NOT NULL,
    category_id          text NOT NULL,
    brand                text NOT NULL DEFAULT '',
    -- Цены хранятся в копейках, чтобы избежать ошибок округления.
    price_kopecks        int NOT NULL CHECK (price_kopecks >= 0),
    old_price_kopecks    int CHECK (old_price_kopecks IS NULL OR old_price_kopecks >= 0),
    weight_g             int CHECK (weight_g IS NULL OR weight_g >= 0),
    volume_ml            int CHECK (volume_ml IS NULL OR volume_ml >= 0),
    image_url            text,
    description          text NOT NULL DEFAULT '',
    -- Назначение продукта (для сопоставимости при замене): milk, bread, meat...
    purpose              text NOT NULL DEFAULT 'other',
    attributes           jsonb NOT NULL DEFAULT '{}'::jsonb,
    source               text NOT NULL DEFAULT 'demo' CHECK (source IN ('live', 'demo')),
    price_updated_at     timestamptz NOT NULL DEFAULT now(),
    created_at           timestamptz NOT NULL DEFAULT now(),
    UNIQUE (store_id, plu)
);

CREATE INDEX products_store_category_idx ON products (store_id, category_id);
CREATE INDEX products_store_purpose_idx ON products (store_id, purpose);
CREATE INDEX products_store_brand_idx ON products (store_id, lower(brand));
-- Поиск по названию (триграммный индекс — работает и для русского языка).
CREATE EXTENSION IF NOT EXISTS "pg_trgm";
CREATE INDEX products_name_trgm_idx ON products USING gin (name gin_trgm_ops);

-- Последний успешно полученный каталог внешнего API (защита от потери данных
-- при недоступности источника).
CREATE TABLE catalog_snapshots (
    id           bigserial PRIMARY KEY,
    store_id     uuid REFERENCES stores(id) ON DELETE CASCADE,
    kind         text NOT NULL CHECK (kind IN ('categories', 'products')),
    payload      jsonb NOT NULL,
    source       text NOT NULL CHECK (source IN ('live', 'demo')),
    fetched_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX catalog_snapshots_lookup_idx ON catalog_snapshots (store_id, kind, fetched_at DESC);
