# PARALLEL — REST API (контракт)

Все ответы обёрнуты в единый формат:

```json
{ "data": { ... } }
{ "error": { "code": "machine_code", "message": "человекочитаемое сообщение" } }
```

Авторизация: `Authorization: Bearer <access_token>` (JWT, выдаёт auth-сервис).
Шлюз пробрасывает внутрь `X-User-ID`, `X-Request-ID`. Внутренние сервисы
никогда не доверяют клиентским заголовкам с идентификатором пользователя —
только шлюз.

Цены и суммы — **в копейках** (`*_kopecks`), вес — в граммах (`weight_g`),
объём — в мл (`volume_ml`).

Порты: gateway 8080, auth 8081, user 8082, catalog 8083, basket 8084,
optimization 8085, receipt 8086, charity 8087, analytics 8088, web 3000.

Публичные маршруты (без токена): `/api/v1/auth/{register,login,guest,refresh,logout}`,
`/api/v1/catalog/**`, `/api/v1/charity/{needs*,history,status}`.

---

## Auth — `auth` (8081)

| Метод | Путь | Описание |
|---|---|---|
| POST | `/v1/auth/register` | `{email, password, display_name}` → `{user, tokens}` |
| POST | `/v1/auth/login` | `{email, password}` → `{user, tokens}` |
| POST | `/v1/auth/guest` | → `{user, tokens}` (гостевой аккаунт) |
| POST | `/v1/auth/refresh` | `{refresh_token}` → `{tokens}` (ротация) |
| POST | `/v1/auth/logout` | `{refresh_token}` → `{status}` |
| GET | 🔒 `/v1/auth/me` | → `{user}` |
| DELETE | 🔒 `/v1/auth/me` | обезличивание аккаунта → `{status}` |

`tokens` = `{access_token, refresh_token, expires_at, token_type}`.

---

## User — `user` (8082)

| Метод | Путь | Описание |
|---|---|---|
| GET | 🔒 `/v1/users/me` | → `{profile}` |
| PUT | 🔒 `/v1/users/me` | обновление профиля → `{profile}` |
| PATCH | 🔒 `/v1/users/me/onboarding` | `{completed: bool}` → `{profile}` |
| DELETE | 🔒 `/v1/users/me` | удаление персональных данных → `{status}` |

`profile`:
```json
{
  "user_id": "uuid",
  "first_name": "", "last_name": "", "city": "",
  "favorite_brands": ["..."],
  "restrictions": { "exclude_categories": ["..."], "max_budget_kopecks": 0 },
  "optimization_settings": { "default_mode": "economy", "max_substitution_pct": 30 },
  "onboarding_completed": false
}
```

---

## Catalog — `catalog` (8083) — публичный

| Метод | Путь | Описание |
|---|---|---|
| GET | `/v1/catalog/status` | `{source: "live"\|"demo", last_sync_at, note}` — честный статус источника данных |
| GET | `/v1/catalog/stores` | `?city=&q=&lat=&lon=&limit=` → `{items: [store], source}` |
| GET | `/v1/catalog/stores/:id` | → `{store}` |
| GET | `/v1/catalog/stores/:storeId/categories` | → `{items: [category], source}` |
| GET | `/v1/catalog/stores/:storeId/products` | `?category_id=&q=&limit=&offset=&sort=` → `{items, total, source, price_updated_at}` |
| GET | `/v1/catalog/stores/:storeId/products/:id` | → `{product}` |
| GET | `/v1/catalog/stores/:storeId/search` | `?q=&limit=` → `{items, source}` |
| GET | `/v1/catalog/stores/:storeId/products/:id/substitutes` | кандидаты на замену → `{items, source}` |
| GET | `/v1/catalog/stores/:storeId/barcode/:barcode` | поиск по штрихкоду → `{product}` \| 404 |

`store`: `{id, sap_code, name, address, city, longitude, latitude, source}`

`category`: `{id, parent_id, name, image_url, sort_order}`

`product`:
```json
{
  "id": "uuid", "plu": "12345", "name": "Молоко 3.2%, 930 мл",
  "category_id": "milk", "brand": "Домик в деревне",
  "price_kopecks": 8990, "old_price_kopecks": null,
  "weight_g": 950, "volume_ml": 930, "image_url": "...",
  "description": "", "purpose": "milk",
  "attributes": { "fat_pct": 3.2 },
  "source": "demo", "price_updated_at": "ISO8601"
}
```

`purpose` — роль в корзине для сопоставимости замен:
`milk, bread, meat, fish, cheese, yogurt, vegetable, fruit, grain, pasta,
sauce, beverage, coffee, tea, snack, frozen, household, hygiene, other`.

**Честность данных.** Каждый ответ содержит `source`. `live` — данные
получены из внешнего API Пятёрочки, `demo` — явно помеченный демонстрационный
каталог. Никогда не выдавать demo за live.

---

## Basket — `basket` (8084) — 🔒

| Метод | Путь | Описание |
|---|---|---|
| GET | `/v1/baskets` | → `{items: [basket]}` (список корзин) |
| POST | `/v1/baskets` | `{title?, store_id?, origin?}` → `{basket}` |
| GET | `/v1/baskets/:id` | → `{basket}` (с items и totals) |
| PATCH | `/v1/baskets/:id` | `{title?, store_id?, last_mode?}` → `{basket}` |
| DELETE | `/v1/baskets/:id` | → `{status}` |
| POST | `/v1/baskets/:id/items` | добавление позиции → `{item}` |
| PATCH | `/v1/baskets/:id/items/:itemId` | `{qty?, locked?}` → `{item}` |
| DELETE | `/v1/baskets/:id/items/:itemId` | → `{status}` |
| POST | `/v1/baskets/:id/items/text` | `{text}` — парсинг списка покупок → `{items}` |
| POST | `/v1/baskets/:id/clone` | клонирование → `{basket}` |
| GET | `/v1/baskets/:id/totals` | → `{total_kopecks, weight_g, items_count, positions_count}` |

`basket`: `{id, user_id, title, store_id, origin, status, last_mode, items: [...], totals: {...}, created_at, updated_at}`

`item`: `{id, basket_id, product_id, name, brand, qty, unit_price_kopecks, weight_g, locked, sort_order}`

Правила: позиция с `locked=true` никогда не заменяется алгоритмом.

---

## Optimization — `optimization` (8085) — 🔒

| Метод | Путь | Описание |
|---|---|---|
| POST | `/v1/optimize` | запуск алгоритма → `{run}` |
| POST | `/v1/optimize/recompute` | `{run_id, locked_product_ids}` — пересчёт с учётом блокировок → `{run}` |
| GET | `/v1/runs` | `?limit=&basket_id=` → `{items}` — история |
| GET | `/v1/runs/:id` | → `{run}` |
| POST | `/v1/runs/:id/save` | `{label, variant_key}` → `{saved}` |
| GET | `/v1/runs/:id/saved` | → `{items}` |

Запрос `/v1/optimize`:
```json
{
  "basket_id": "uuid",
  "mode": "economy|balance|light|zero_waste|favorite_brands|social|custom",
  "goal": "сделай дешевле на 20%, но не меняй кофе",
  "constraints": {
    "max_budget_kopecks": 150000,
    "max_weight_g": 5000,
    "keep_brands": ["..."],
    "exclude_purposes": ["..."],
    "max_substitution_pct": 30,
    "min_qty_preserved": true
  },
  "candidate_limit": 12
}
```

`run`:
```json
{
  "id": "uuid", "basket_id": "uuid", "mode": "economy", "status": "ok|partial|infeasible",
  "original": { "total_kopecks": 45000, "weight_g": 12000, "positions_count": 12, "items_count": 15 },
  "variants": [
    {
      "key": "original", "title": "Исходная корзина",
      "total_kopecks": 45000, "savings_kopecks": 0, "savings_pct": 0,
      "weight_g": 12000, "items_count": 15, "replacements_count": 0,
      "items": [ { "product_id": "...", "name": "...", "qty": 1, "unit_price_kopecks": 8990,
                   "replaced_from": null, "reason": null, "locked": false } ],
      "constraints_ok": true, "notes": []
    },
    {
      "key": "variant_1", "title": "Экономия",
      "total_kopecks": 39000, "savings_kopecks": 6000, "savings_pct": 13.3,
      "replacements_count": 3,
      "replacements": [
        { "item_id": "uuid", "from_product_id": "...", "to_product_id": "...",
          "from_name": "...", "to_name": "...",
          "savings_kopecks": 2000, "reason": "тот же класс, дешевле на 18%, вес±5%" }
      ],
      "constraints_ok": true, "notes": []
    }
  ],
  "tradeoffs": [ { "axis": "weight", "delta": -800, "note": "легче на 800 г" } ],
  "unfulfilled": ["не удалось уложиться в 1500 ₽: ближайший вариант — 1620 ₽"],
  "created_at": "ISO8601"
}
```

Обязательные свойства алгоритма:
- детерминированный (одинаковый вход → одинаковый выход), оптимизация на Go, не через LLM;
- нельзя дешевить корзину удалением необходимых позиций или уменьшением
  количества без согласия пользователя;
- каждая замена имеет текстовое объяснение `reason`;
- при невозможности выполнить ограничения — `status: "infeasible"` или
  `"partial"` + честный `unfulfilled`;
- `variant key = "original"` всегда первый.

---

## Receipt — `receipt` (8086) — 🔒

| Метод | Путь | Описание |
|---|---|---|
| POST | `/v1/receipts` | `multipart/form-data` поле `file` (jpg/png/heic, ≤5 МБ) → `{receipt}` |
| GET | `/v1/receipts` | → `{items}` |
| GET | `/v1/receipts/:id` | → `{receipt}` (с items) |
| PATCH | `/v1/receipts/:id/items/:itemId` | ручная правка распознавания → `{item}` |
| POST | `/v1/receipts/:id/confirm` | создать корзину из чека → `{basket_id}` (вызов basket-сервиса) |
| DELETE | `/v1/receipts/:id` | → `{status}` |

`receipt`: `{id, store_name, purchased_at, total_kopecks, status: "processing|needs_review|parsed|failed", method, items: [...], created_at}`

`item`: `{id, position, raw_name, qty, price_kopecks, matched_product_id, match_confidence, corrected}`

Фотографии не хранятся: обрабатываются во временном файле и удаляются
сразу после OCR (tesseract).

---

## Charity — `charity` (8087)

| Метод | Путь | Описание |
|---|---|---|
| GET | `/v1/charity/status` | `{demo_mode: true, note}` — честный статус интеграции с фондом |
| GET | `/v1/charity/needs` | `?region=&category=&limit=` → `{items, source}` |
| GET | `/v1/charity/needs/:id` | → `{need}` |
| GET | `/v1/charity/history` | `?region=&limit=` → `{items, source}` |
| POST | 🔒 `/v1/charity/budgets` | `{name, amount_kopecks, recipients, required_categories, restrictions}` → `{budget, plan}` |
| GET | 🔒 `/v1/charity/budgets` | → `{items}` |
| GET | 🔒 `/v1/charity/budgets/:id` | → `{budget, plan}` |
| GET | 🔒 `/v1/charity/efficiency` | `?budget_id=` → `{metrics}` |

`need`: `{id, title, category, region, organization, recipients, min_basket_kopecks, required_categories, priority, source}`

`plan`: `{covered_needs, covered_recipients, remaining_kopecks, efficiency_pct,
variants: [...], unfulfilled: [...]}` — формируется тем же алгоритмом
оптимизации (вызов optimization-сервиса).

**Никаких имитаций платежей и пожертвований.** Ссылки на официальные
каналы фонда — только как навигация.

---

## Analytics — `analytics` (8088) — 🔒

| Метод | Путь | Описание |
|---|---|---|
| POST | `/v1/analytics/events` | `{events: [{type, payload, created_at}]}` → `{accepted}` |
| GET | `/v1/analytics/savings` | → `{days: [{day, saved_kopecks, runs_count}], total_saved_kopecks}` |
| GET | `/v1/analytics/replacements` | → `{items: [{purpose, replacements, avg_savings_pct}]}` |
| GET | `/v1/analytics/scenarios` | `?mode=` → `{items, note}` — демонстрационное сравнение сценариев для ритейла, **помечено как simulation** |

Типы событий: `basket_created`, `optimization_run`, `basket_saved`,
`receipt_parsed`, `charity_plan_built`, `substitution_blocked`.

Пользователь в аналитике обезличивается: хеш `user_id` с солью, PII не
хранятся.
