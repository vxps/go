# Ledger

gRPC-сервис учёта трат: бюджеты, транзакции, отчёты, импорт и экспорт CSV.

## Пакеты

- `internal/domain` — сущности, ошибки, интерфейсы репозиториев и кеша.
- `internal/repository/pg` — запросы к PostgreSQL.
- `internal/service` — проверка бюджета, отчёт, пакетный импорт, CSV.
- `internal/cache` — Redis.
- `internal/app` — собирает сервис: подключается к базе и Redis, создаёт репозитории.
- `internal/grpcserver` — gRPC-методы и перевод ошибок в gRPC-коды.

## Запуск без Docker

```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/cashapp?sslmode=disable"
goose -dir migrations postgres "$DATABASE_URL" up
REDIS_ADDR=localhost:6379 go run ./cmd/ledger
```

Если Redis недоступен, сервис работает без кеша.

## Проверка через grpcurl

```bash
grpcurl -plaintext -H 'x-user-id: 1' -d '{"category":"food","limit":5000}' \
  localhost:50051 ledger.v1.LedgerService/SetBudget
```

## Миграции

- `00001_create_tables.sql` — таблицы budgets и expenses.
- `00002_add_user_id.sql` — колонка user_id, бюджет уникален в пределах пользователя.
