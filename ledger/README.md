# Ledger

## Запуск инфраструктуры

Для первого запуска PostgreSQL:

```powershell
docker run --name go-postgres -e POSTGRES_USER=postgres -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=golab -p 5432:5432 -v golab-pgdata:/var/lib/postgresql/data -d postgres:16
```

Для первого запуска Redis:

```powershell
docker run --name go-redis -p 6379:6379 -d redis:7-alpine
```

При последующих запусках:

```powershell
docker start go-postgres go-redis
```

## Переменные окружения

Основная строка подключения:

```powershell
$env:DATABASE_URL = "postgres://postgres:postgres@127.0.0.1:5432/golab?sslmode=disable"
```

Настройки Redis:

```powershell
$env:REDIS_ADDR = "localhost:6379"
$env:REDIS_DB = "0"
```


## Миграции базы данных

Миграции расположены в `migrations/`.

Для их выполнения используется Goose.

Применить миграции из директории `ledger`:

```powershell
goose -dir ./migrations postgres $env:DATABASE_URL up
```

Откатить последнюю миграцию:

```powershell
goose -dir ./migrations postgres $env:DATABASE_URL down
```

Проверить состояние миграций:

```powershell
goose -dir ./migrations postgres $env:DATABASE_URL status
```

Основные таблицы:

- `budgets` — бюджеты по категориям.
- `expenses` — транзакции расходов.


## Redis

Метод `GetReportSummary` формирует отчёт по расходам за период.

Результат кэшируется в Redis на 30 секунд.

- Cache miss — данные читаются из PostgreSQL и сохраняются в Redis.
- Cache hit — результат возвращается из Redis.

Формат ключа: `report:summary:<from>:<to>`.

## Сборка

Из директории `ledger`:

```powershell
go mod tidy
go build ./...
```
