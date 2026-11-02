# Gateway


## API

| Метод | Endpoint | Описание |
|---|---|---|
| GET | `/api/budgets` | Получить бюджеты |
| POST | `/api/budgets` | Создать или обновить бюджет |
| GET | `/api/transactions` | Получить транзакции |
| POST | `/api/transactions` | Добавить транзакцию |
| GET | `/api/reports/summary` | Получить отчёт за период |


## Запуск

Перед запуском необходимо:

1. Запустить PostgreSQL и Redis.
2. Применить SQL-миграции из папки `ledger/migrations`.
3. Настроить переменные окружения.


В PowerShell:

```powershell
$env:DATABASE_URL = "postgres://postgres:postgres@127.0.0.1:5432/golab?sslmode=disable"
$env:REDIS_ADDR = "localhost:6379"
```

Из директории `gateway`:

```powershell
go mod tidy
go run .
```

Сервер запускается по адресу:

`http://localhost:8080`


## Примеры HTTP-запросов

### Создание бюджета

```powershell
$body = @{
    category = "food"
    limit = 5000
    period = "month"
} | ConvertTo-Json

Invoke-RestMethod -Uri "http://localhost:8080/api/budgets" -Method Post -ContentType "application/json" -Body $body
```

### Создание транзакции

```powershell
$body = @{
    amount = 3000
    category = "food"
    description = "Groceries"
    date = "2026-11-02"
} | ConvertTo-Json

Invoke-RestMethod -Uri "http://localhost:8080/api/transactions" -Method Post -ContentType "application/json" -Body $body
```


### Получение данных

```powershell
Invoke-RestMethod "http://localhost:8080/api/budgets"
Invoke-RestMethod "http://localhost:8080/api/transactions"
```

### Получение отчёта

```powershell
Invoke-RestMethod "http://localhost:8080/api/reports/summary?from=2026-11-01&to=2026-11-30"
```

При первом запросе отчёт формируется на основе PostgreSQL и сохраняется в Redis. Повторный запрос в течение 30 секунд использует кэш.

## Проверка сохранения данных

1. Создать бюджет и транзакцию через POST.
2. Проверить получение данных через GET.
3. Перезапустить Gateway.
4. Повторить GET-запросы.

Данные должны сохраниться, поскольку они находятся в PostgreSQL, а не в оперативной памяти приложения.
