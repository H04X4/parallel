-- Receipt Service: распознанные чеки.
-- Изолированная база parallel_receipt.
--
-- Конфиденциальность: фотографии чеков НЕ хранятся. Изображение
-- обрабатывается во временном файле и удаляется сразу после OCR,
-- в базе остаются только извлечённые позиции.

CREATE TABLE receipts (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         uuid NOT NULL,
    store_name      text NOT NULL DEFAULT '',
    purchased_at    timestamptz,
    total_kopecks   int CHECK (total_kopecks IS NULL OR total_kopecks >= 0),
    status          text NOT NULL DEFAULT 'processing'
                    CHECK (status IN ('processing', 'needs_review', 'parsed', 'failed')),
    -- Метод распознавания: ocr | manual.
    method          text NOT NULL DEFAULT 'ocr' CHECK (method IN ('ocr', 'manual')),
    error_message   text,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX receipts_user_idx ON receipts (user_id, created_at DESC);

CREATE TABLE receipt_items (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    receipt_id        uuid NOT NULL REFERENCES receipts(id) ON DELETE CASCADE,
    position          int NOT NULL,
    raw_name          text NOT NULL,
    qty               numeric(10,3) NOT NULL DEFAULT 1,
    price_kopecks     int CHECK (price_kopecks IS NULL OR price_kopecks >= 0),
    -- Сопоставление с каталогом: NULL, если не найдено (требует ручной правки).
    matched_product_id uuid,
    match_confidence  numeric(4,3) CHECK (match_confidence IS NULL OR match_confidence BETWEEN 0 AND 1),
    corrected         boolean NOT NULL DEFAULT false,
    UNIQUE (receipt_id, position)
);

CREATE OR REPLACE FUNCTION set_updated_at() RETURNS trigger AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER receipts_updated_at
    BEFORE UPDATE ON receipts
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
