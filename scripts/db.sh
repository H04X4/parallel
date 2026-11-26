#!/usr/bin/env bash
# Создание изолированных баз данных для каждого микросервиса.
# Один общий экземпляр PostgreSQL, но у каждого сервиса — своя база:
# сервисы не обращаются к таблицам друг друга.
set -euo pipefail

DB_USER="${PGUSER:-$(id -un)}"
DB_HOST="${PGHOST:-localhost}"
DB_PORT="${PGPORT:-5432}"

prefix="${PARALLEL_DB_PREFIX:-parallel_}"
if [[ ! "$prefix" =~ ^[a-z][a-z0-9_]{0,40}$ ]]; then
  echo "Некорректный префикс имени базы" >&2
  exit 1
fi

for service in auth user catalog basket optimization receipt charity analytics; do
  db="$prefix$service"
  exists=$(psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d postgres -tAc \
    "SELECT 1 FROM pg_database WHERE datname = '$db'")
  if [ "$exists" != "1" ]; then
    psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d postgres -c "CREATE DATABASE $db" >/dev/null
    echo "created: $db"
  else
    echo "exists:  $db"
  fi
done

echo "done"
