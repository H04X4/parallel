-- Catalog Service: запросы к базе (sqlc).

-- name: ListStores :many
SELECT id, sap_code, name, address, city, longitude, latitude, source, fetched_at
FROM stores
WHERE ($1 = '' OR translate(lower(city), 'АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ', 'абвгдеёжзийклмнопрстуфхцчшщъыьэюя') = translate(lower($1), 'АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ', 'абвгдеёжзийклмнопрстуфхцчшщъыьэюя'))
  AND ($2 = '' OR position(translate(lower($2), 'АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ', 'абвгдеёжзийклмнопрстуфхцчшщъыьэюя') in translate(lower(name), 'АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ', 'абвгдеёжзийклмнопрстуфхцчшщъыьэюя')) > 0 OR position(translate(lower($2), 'АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ', 'абвгдеёжзийклмнопрстуфхцчшщъыьэюя') in translate(lower(address), 'АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ', 'абвгдеёжзийклмнопрстуфхцчшщъыьэюя')) > 0)
ORDER BY city, name
LIMIT $3;

-- name: FindStoreByID :one
SELECT id, sap_code, name, address, city, longitude, latitude, source, fetched_at
FROM stores WHERE id = $1;

-- name: CountStores :one
SELECT count(*) FROM stores;

-- name: ListCategories :many
SELECT id, store_id, parent_id, name, sort_order, image_url, source
FROM categories
WHERE store_id = $1
ORDER BY sort_order, name;

-- name: CountCategoriesByStore :one
SELECT count(*) FROM categories WHERE store_id = $1;

-- name: ListProducts :many
SELECT id, store_id, plu, name, category_id, brand, price_kopecks, old_price_kopecks,
       weight_g, volume_ml, image_url, description, purpose, attributes, source, price_updated_at
FROM products
WHERE store_id = $1
  AND ($2 = '' OR category_id = $2)
  AND ($3 = '' OR position(translate(lower($3), 'АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ', 'абвгдеёжзийклмнопрстуфхцчшщъыьэюя') in translate(lower(name), 'АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ', 'абвгдеёжзийклмнопрстуфхцчшщъыьэюя')) > 0
                OR position(translate(lower($3), 'АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ', 'абвгдеёжзийклмнопрстуфхцчшщъыьэюя') in translate(lower(brand), 'АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ', 'абвгдеёжзийклмнопрстуфхцчшщъыьэюя')) > 0)
ORDER BY
  CASE WHEN $4 = 'price_asc' THEN price_kopecks END ASC,
  CASE WHEN $4 = 'price_desc' THEN price_kopecks END DESC,
  name ASC
LIMIT $5 OFFSET $6;

-- name: CountProducts :one
SELECT count(*) FROM products
WHERE store_id = $1
  AND ($2 = '' OR category_id = $2)
  AND ($3 = '' OR position(translate(lower($3), 'АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ', 'абвгдеёжзийклмнопрстуфхцчшщъыьэюя') in translate(lower(name), 'АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ', 'абвгдеёжзийклмнопрстуфхцчшщъыьэюя')) > 0
                OR position(translate(lower($3), 'АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ', 'абвгдеёжзийклмнопрстуфхцчшщъыьэюя') in translate(lower(brand), 'АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ', 'абвгдеёжзийклмнопрстуфхцчшщъыьэюя')) > 0);

-- name: FindProduct :one
SELECT id, store_id, plu, name, category_id, brand, price_kopecks, old_price_kopecks,
       weight_g, volume_ml, image_url, description, purpose, attributes, source, price_updated_at
FROM products WHERE id = $1 AND store_id = $2;

-- name: SearchProducts :many
SELECT id, store_id, plu, name, category_id, brand, price_kopecks, old_price_kopecks,
       weight_g, volume_ml, image_url, description, purpose, attributes, source, price_updated_at,
       similarity(name, $2) AS score
FROM products
WHERE store_id = $1 AND (name % $2 OR position(translate(lower($2), 'АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ', 'абвгдеёжзийклмнопрстуфхцчшщъыьэюя') in translate(lower(name), 'АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ', 'абвгдеёжзийклмнопрстуфхцчшщъыьэюя')) > 0
                          OR position(translate(lower($2), 'АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ', 'абвгдеёжзийклмнопрстуфхцчшщъыьэюя') in translate(lower(brand), 'АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ', 'абвгдеёжзийклмнопрстуфхцчшщъыьэюя')) > 0)
ORDER BY score DESC, price_kopecks ASC
LIMIT $3;

-- name: Substitutes :many
SELECT id, store_id, plu, name, category_id, brand, price_kopecks, old_price_kopecks,
       weight_g, volume_ml, image_url, description, purpose, attributes, source, price_updated_at
FROM products
WHERE store_id = $1
  AND purpose = $2
  AND id <> $3
  AND price_kopecks > 0
ORDER BY
  CASE WHEN category_id = $4 THEN 0 ELSE 1 END,
  abs(price_kopecks - $5) ASC,
  name ASC
LIMIT $6;

-- name: FindProductByBarcode :one
SELECT id, store_id, plu, name, category_id, brand, price_kopecks, old_price_kopecks,
       weight_g, volume_ml, image_url, description, purpose, attributes, source, price_updated_at
FROM products
WHERE store_id = $1 AND attributes->>'barcode' = $2::text;

-- name: CountProductsByPurpose :one
SELECT count(*) FROM products WHERE store_id = $1 AND purpose = $2;

-- name: SaveSnapshot :exec
INSERT INTO catalog_snapshots (store_id, kind, payload, source)
VALUES ($1, $2, $3, $4);

-- name: LatestSnapshot :one
SELECT id, store_id, kind, payload, source, fetched_at
FROM catalog_snapshots
WHERE ($1::uuid IS NULL OR store_id = $1) AND kind = $2::text
ORDER BY fetched_at DESC
LIMIT 1;

-- name: LastSyncAt :one
SELECT max(fetched_at)::timestamptz FROM catalog_snapshots;

-- name: InsertStore :exec
INSERT INTO stores (id, sap_code, name, address, city, longitude, latitude, source)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (sap_code) DO NOTHING;

-- name: InsertCategory :exec
INSERT INTO categories (id, store_id, parent_id, name, sort_order, image_url, source)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (store_id, id) DO NOTHING;

-- name: InsertProduct :exec
INSERT INTO products (id, store_id, plu, name, category_id, brand, price_kopecks,
                      old_price_kopecks, weight_g, volume_ml, image_url, description,
                      purpose, attributes, source)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
ON CONFLICT (store_id, plu) DO NOTHING;

-- name: CountProductsByStore :one
SELECT count(*) FROM products WHERE store_id = $1;

-- name: UpsertStoreLive :exec
INSERT INTO stores (id, sap_code, name, address, city, longitude, latitude, source)
VALUES ($1, $2, $3, $4, $5, $6, $7, 'live')
ON CONFLICT (sap_code) DO UPDATE SET name = EXCLUDED.name, source = 'live', fetched_at = now();

-- name: DeleteProductsByStore :exec
DELETE FROM products WHERE store_id = $1;

-- name: DeleteCategoriesByStore :exec
DELETE FROM categories WHERE store_id = $1;

-- name: CountLiveProducts :one
SELECT count(*) FROM products WHERE source = 'live';

-- name: FindStoreBySap :one
SELECT id, sap_code, name, address, city, longitude, latitude, source, fetched_at
FROM stores WHERE sap_code = $1;

-- name: CountAllProducts :one
SELECT count(*) FROM products;
