.PHONY: test vet build db migrate-sqlc web

# Проверка качества Go-кода.
vet:
	go vet ./...

test: vet
	go test ./...

build:
	go build ./...

# Создание изолированных баз данных (один Postgres, база на сервис).
db:
	./scripts/db.sh

# Генерация sqlc-кода (после создания queries.sql нужного сервиса).
migrate-sqlc:
	PATH="$$PATH:$$(go env GOPATH)/bin" sqlc generate

# Веб-клиент (Expo / React Native Web).
web:
	cd apps/mobile && pnpm install && pnpm web
