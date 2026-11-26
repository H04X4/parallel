-- Basket Service: корзины и их позиции.
-- Изолированная база parallel_basket.

CREATE TABLE baskets (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     uuid NOT NULL,
    title       text NOT NULL DEFAULT 'Корзина',
    store_id    uuid,
    -- Режим, который применялся к последней оптимизации этой корзины.
    last_mode   text,
    status      text NOT NULL DEFAULT 'active'
                CHECK (status IN ('active', 'ordered', 'archived')),
    -- Откуда собрана корзина: catalog | barcode | receipt | text | saved.
    origin      text NOT NULL DEFAULT 'catalog'
                CHECK (origin IN ('catalog', 'barcode', 'receipt', 'text', 'saved')),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX baskets_user_idx ON baskets (user_id, updated_at DESC);

CREATE TABLE basket_items (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    basket_id   uuid NOT NULL REFERENCES baskets(id) ON DELETE CASCADE,
    -- Товар каталога; NULL, если позиция добавлена текстом и не сопоставлена.
    product_id  uuid,
    -- Для несопоставленных позиций храним описание вручную.
    name        text NOT NULL,
    brand       text NOT NULL DEFAULT '',
    qty         numeric(10,3) NOT NULL DEFAULT 1 CHECK (qty > 0),
    unit_price_kopecks int CHECK (unit_price_kopecks IS NULL OR unit_price_kopecks >= 0),
    weight_g    int,
    -- Защита позиции от замены при оптимизации.
    locked      boolean NOT NULL DEFAULT false,
    sort_order  int NOT NULL DEFAULT 0,
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (basket_id, product_id, name)
);

CREATE INDEX basket_items_basket_idx ON basket_items (basket_id, sort_order);

CREATE OR REPLACE FUNCTION set_updated_at() RETURNS trigger AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER baskets_updated_at
    BEFORE UPDATE ON baskets
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
