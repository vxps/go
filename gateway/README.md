# Gateway

HTTP API. Проверяет JWT и валидирует запросы, затем вызывает ledger и auth по gRPC. К базе не подключается.

## Пакеты

- `internal/api` — роутер, хендлеры, middleware (логи, таймаут, JWT), Swagger.
- `internal/models` — структуры запросов и ответов, валидация.
- `internal/ledgerclient`, `internal/authclient` — gRPC-клиенты.
- `internal/jwtauth` — проверка токена.
- `internal/readiness` — проверка ledger и auth для `/ready`.

## Запуск без Docker

```bash
export JWT_SECRET=dev-secret-change-me-0123456789abcdef
go run .
```

Ledger и auth должны быть запущены на `localhost:50051` и `localhost:50052`.
