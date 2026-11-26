# Разработка PARALLEL — соглашения

Этот документ обязателен при работе в репозитории. Эталон реализации
сервиса — **auth**: `services/auth/`.

## Структура сервиса

```
services/<name>/
  cmd/server/main.go                    # точка входа: config → db → migrate → server
  internal/
    domain/                             # сущности, ошибки, интерфейсы репозиториев
    application/                        # сценарии (use-cases), бизнес-логика
    infrastructure/postgres/            # репозиторий поверх sqlc
      queries.sql                       # SQL-запросы (имя + :one/:many/:exec)
      sqlc/                             # сгенерированный код (не редактировать)
    transport/httpapi/                  # HTTP-обработчики
```

Правила:
- слои зависят только внутрь: `transport → application → domain`;
- `infrastructure` реализует интерфейсы `domain`;
- бизнес-логика не в обработчиках и не в SQL;
- каждый сервис использует **только свою базу** — никаких обращений к чужим
  таблицам; межсервисное взаимодействие только через HTTP по `docs/API.md`.

## SQL и sqlc

1. Миграции: `migrations/<service>/NNN_name.sql` (идемпотентные, с `IF NOT EXISTS`).
2. Запросы: `services/<service>/internal/infrastructure/postgres/queries.sql`,
   аннотации `-- name: Foo :one|:many|:exec`.
3. Добавь блок в корневой `sqlc.yaml` (копируй существующий, смени `queries`,
   `schema`, `out`).
4. `sqlc generate` (PATH должен содержать `$(go env GOPATH)/bin`).
5. Репозиторий оборачивает сгенерированные запросы и возвращает доменные
   типы.

## Конфигурация и порты

Всё через env (пример — `services/auth/cmd/server/main.go`):
`<SERVICE>_PORT`, `<SERVICE>_DATABASE_URL`, `<SERVICE>_LOG_LEVEL`,
`<SERVICE>_MIGRATIONS_DIR`. Общий секрет: `JWT_SECRET` (≥32 символов).

Порты: gateway 8080, auth 8081, user 8082, catalog 8083, basket 8084,
optimization 8085, receipt 8086, charity 8087, analytics 8088, web 3000.

DSN: `postgres://localhost:5432/parallel_<service>?sslmode=disable`.
Базы создаёт `scripts/db.sh` (уже выполнено).

## Ответы и ошибки

- Только `httpx.WriteJSON` / `httpx.WriteError` — единый формат `data|error`.
- Ошибки домена: `domain.ErrNotFound` и т.п., транслятся в HTTP в одном
  месте (см. `writeDomainError` в auth).
- Валидация входа — в `application`, с понятными русскими сообщениями.

## Честность данных (правила конкурса — не нарушать)

- Каждый ответ каталога/фонда содержит `source: "live" | "demo" |
  "verified"`. Demo нельзя выдавать за live.
- Запрещено выдумывать метрики прибыли/эффективности. Всё, что является
  симуляцией, помечать явно (`"simulation": true` в analytics/scenarios).
- Никаких имитаций платежей и пожертвований.
- Никаких TODO/заглушек в рабочих сценариях; нерабочее — не показывать
  в UI.

## Тесты

- `go build ./...`, `go vet ./...` — чисто, без ошибок.
- Юнит-тесты рядом с кодом: `*_test.go`, стандартный `testing`.
- Для каждой логики с ветвлениями — тест; для алгоритма оптимизации —
  тесты корректности + `Benchmark`.
- Никогда не заявлять «тесты прошли», если они не запускались.

## Запуск

```bash
scripts/dev.sh        # запуск всех сервисов + миграции
scripts/db.sh         # создание баз
make test             # go vet + go test ./...
```

Веб (Expo): `cd apps/mobile && pnpm install && pnpm web`.

## Дизайн-система (фронтенд)

- Токены: `packages/ui/src/tokens` (светлая/тёмная темы, акцентный зелёный,
  монохромная основа).
- Иконки — только из набора иконок (никаких эмодзи).
- Каждый экран: состояния `loading | empty | error | offline | success`.
