# Auth

gRPC-сервис регистрации и входа. Пароли хранятся в виде bcrypt-хеша, при входе выдаётся JWT с id пользователя.

## Запуск без Docker

```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/cashapp?sslmode=disable"
export JWT_SECRET=dev-secret-change-me-0123456789abcdef
goose -dir migrations -table auth_goose_db_version postgres "$DATABASE_URL" up
go run ./cmd/auth
```

У миграций auth отдельная таблица версий, чтобы они не пересекались с миграциями ledger в той же базе.
