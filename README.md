# Cashapp

Итоговый проект по курсу «Язык Go»: система учёта личных трат. Данные вносятся в Google Таблицу, скрипт отправляет их в API, отчёт возвращается обратно в таблицу.

## Сервисы

- **gateway** — HTTP API на порту 8080. Проверяет JWT и вызывает ledger и auth по gRPC.
- **ledger** — бюджеты, транзакции, отчёты, импорт и экспорт CSV. Хранит данные в PostgreSQL, кеширует отчёты в Redis.
- **auth** — регистрация и вход, выдаёт JWT.

```
Google Таблица -> gateway -> ledger -> PostgreSQL, Redis
                          -> auth   -> PostgreSQL
```

**Демонстрация:** [видео](https://drive.google.com/file/d/1JX1Ik4_dOkCNu9FcMPYVM4X2-wLbnA7c/view?usp=sharing) — пользователь вносит бюджеты и траты в Google Таблицу и получает отчёт.

**Google Таблица:** [открыть](https://docs.google.com/spreadsheets/d/1qIzAqVzsQQOnmOXnsPKBqyPjPnKo3tSOprxKp_gfU3M/edit?usp=sharing)

**API:** [openapi.yaml](gateway/internal/api/openapi.yaml), Swagger UI — `/docs` при запущенном стенде.

## Запуск

Нужны Docker и make.

```bash
cp .env.example .env
sed -i '' "s/^JWT_SECRET=.*/JWT_SECRET=$(openssl rand -hex 32)/" .env
make compose-up
curl http://localhost:8080/ping
```

Compose поднимает db, redis, migrate, ledger, auth и gateway. Сервис migrate применяет миграции goose и завершается, после него стартуют ledger и auth.

Миграции можно применить и с хоста (нужен goose): `make migrate-up`, откат — `make migrate-down`.

| Команда | Что делает |
|---|---|
| `make compose-up` / `make compose-down` | поднять / остановить стенд |
| `make ps` | статус контейнеров |
| `make logs` | логи сервисов |
| `make test` | тесты с `-race` |
| `make cover` | покрытие, пишет `cover.out` в каждом сервисе |
| `make build` | бинарники в `bin/` |
| `make proto` | генерация gRPC-кода (нужен protoc и `make proto-tools`) |
| `make tunnel` | публичный HTTPS-адрес для Google Таблиц |

## Переменные окружения

| Переменная | По умолчанию | Для чего |
|---|---|---|
| `JWT_SECRET` | — | подпись и проверка токенов, обязательна |
| `JWT_TTL` | `24h` | срок жизни токена |
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | `postgres`, `postgres`, `cashapp` | база в compose |
| `DATABASE_URL` | — | подключение к базе для ledger, auth и goose |
| `REDIS_ADDR`, `REDIS_DB`, `REDIS_PASSWORD` | `localhost:6379`, `0`, — | кеш ledger |
| `LEDGER_ADDR`, `AUTH_ADDR` | `localhost:50051`, `localhost:50052` | адреса gRPC-сервисов для gateway |
| `HTTP_PORT` | `8080` | порт gateway |
| `GRPC_PORT` | `50051` / `50052` | порт ledger / auth |
| `REQUEST_TIMEOUT` | `2s` | таймаут запроса в gateway |
| `SHUTDOWN_TIMEOUT` | `10s` | время на остановку сервиса |

## API

Swagger: http://localhost:8080/docs, спецификация — `gateway/internal/api/openapi.yaml`.

Без токена доступны `/ping`, `/ready`, `/docs`, `/api/auth/register`, `/api/auth/login`. Остальные `/api/*` требуют заголовок `Authorization: Bearer <token>`.

| Запрос | Описание |
|---|---|
| `POST /api/auth/register` | регистрация |
| `POST /api/auth/login` | получить токен |
| `POST /api/budgets` | создать или обновить бюджет категории |
| `GET /api/budgets` | список бюджетов |
| `POST /api/transactions` | добавить трату |
| `GET /api/transactions` | список трат |
| `GET /api/reports/summary?from=&to=` | отчёт за период |
| `POST /api/transactions/bulk?workers=N` | пакетный импорт JSON |
| `POST /api/transactions/import?workers=N` | импорт CSV |
| `GET /api/transactions/export.csv` | экспорт CSV |

Ошибки возвращаются как `{"error": "..."}`. Коды: 400 — неверные данные, 401 — нет токена, 409 — превышен бюджет или логин занят, 504 — таймаут, 500 — внутренняя ошибка.

### Пример

```bash
API=http://localhost:8080

curl -X POST $API/api/auth/register -H 'Content-Type: application/json' \
  -d '{"login":"alice","password":"secret123"}'

TOKEN=$(curl -s -X POST $API/api/auth/login -H 'Content-Type: application/json' \
  -d '{"login":"alice","password":"secret123"}' | sed -E 's/.*"access_token":"([^"]+)".*/\1/')
AUTH="Authorization: Bearer $TOKEN"

curl -X POST $API/api/budgets -H "$AUTH" -H 'Content-Type: application/json' \
  -d '{"category":"food","limit":5000,"period":"month"}'

curl -X POST $API/api/transactions -H "$AUTH" -H 'Content-Type: application/json' \
  -d '{"amount":3000,"category":"food","description":"lunch","date":"2026-12-11"}'

curl -X POST $API/api/transactions -H "$AUTH" -H 'Content-Type: application/json' \
  -d '{"amount":3000,"category":"food","description":"dinner","date":"2026-12-11"}'
# 409 {"error":"budget exceeded"}

curl -H "$AUTH" "$API/api/reports/summary?from=2026-12-01&to=2026-12-31"
```

Ответ отчёта:

```json
{"from":"2026-12-01","to":"2026-12-31","total":3000,
 "totals":{"food":3000},
 "categories":[{"category":"food","spent":3000,"limit":5000,"percent":60}]}
```

## Как устроено

**Бюджет.** Перед записью траты ledger суммирует траты категории. Если с новой тратой сумма больше лимита, возвращается 409 и запись не создаётся.

**Отчёт.** Сумма по каждой категории считается в отдельной горутине, ожидание через `sync.WaitGroup`. Пока идёт расчёт, `time.Ticker` пишет в лог heartbeat. Результат хранится в Redis 30 секунд под ключом `report:summary:<user>:<from>:<to>`. Повторный запрос в логах ledger виден как `cache HIT`.

**Пакетный импорт.** Транзакции отправляются в канал `jobs`, их разбирают N воркеров (по умолчанию 4). Результаты идут в канал `results`, отдельная горутина собирает сводку `{"accepted", "rejected", "errors"}`. Счётчики — `atomic.Int64`. Если один элемент не прошёл проверку, ответ всё равно 200, а ошибка попадает в `errors` с индексом элемента.

**CSV.** Колонки `date`, `category`, `amount`, `description`, разделитель запятая или точка с запятой. Дата `YYYY-MM-DD` или `DD.MM.YYYY`, сумма — целое число. В ошибках указывается номер строки файла. Примеры лежат в `examples/`.

```bash
curl -X POST $API/api/transactions/import -H "$AUTH" -H 'Content-Type: text/csv' \
  --data-binary @examples/transactions.csv
curl -H "$AUTH" -o transactions.csv $API/api/transactions/export.csv
```

## Таймауты запросов

Gateway создаёт для каждого запроса контекст с таймаутом `REQUEST_TIMEOUT` (по умолчанию 2 секунды). Контекст доходит до запросов в базу. При превышении таймаута ответ — `504 {"error":"request timeout"}`, расчёт отчёта и импорт останавливаются.

Проверить: `REQUEST_TIMEOUT=1ms docker compose up -d gateway` и повторить любой запрос к `/api/*`.

## gRPC

Контракты: `proto/ledger/v1/ledger.proto`, `proto/auth/v1/auth.proto`. Код генерируется командой `make proto` в `ledger/ledger/v1`, `auth/auth/v1`, `gateway/ledger/v1`, `gateway/auth/v1`.

Gateway передаёт id пользователя в ledger через metadata `x-user-id`. Ошибки переводятся так: `InvalidArgument` → 400, `FailedPrecondition` → 409, `AlreadyExists` → 409, `Unauthenticated` → 401, `DeadlineExceeded` → 504, остальное → 500.

## Тесты

```bash
make test
make cover
```

Тесты домена и сервисов написаны в табличном виде, хендлеры gateway проверяются через `httptest`. Внешние зависимости в тестах заменены на реализации в памяти.

## Google Таблицы

Скрипт — `google-sheets/Code.gs`.

1. Запустить стенд и получить публичный адрес: `make tunnel`. Google не может обратиться к localhost, поэтому нужен туннель.
2. Создать таблицу, открыть «Расширения → Apps Script», вставить `Code.gs`, сохранить и обновить таблицу.
3. В меню «Cashapp» выбрать «Подготовить листы», затем «Адрес API» и вставить адрес из шага 1.
4. «Регистрация» или «Вход».
5. Заполнить лист «Бюджеты» и нажать «Отправить бюджеты».
6. Заполнить лист «Транзакции» и нажать «Отправить транзакции». В колонке «Статус» появится `OK #id` или ошибка.
7. «Получить отчёт» заполнит лист «Отчёт»: траты, лимит, процент бюджета, итог.

Пункт «Включить автоотправку транзакций» отправляет новую строку сразу после ввода.

Пример таблицы: [https://docs.google.com/spreadsheets/d/1qIzAqVzsQQOnmOXnsPKBqyPjPnKo3tSOprxKp_gfU3M/edit?usp=sharing]

## Структура

```
proto/            gRPC-контракты
gateway/          HTTP API
ledger/           учёт трат
auth/             пользователи и токены
google-sheets/    Apps Script
examples/         CSV для импорта
deploy/migrate/   образ для миграций
```

Ledger и auth разделены на слои: `domain` (сущности и интерфейсы), `repository/pg` (SQL), `service` (логика), `grpcserver` (транспорт).

Развёртывание на сервере — `gateway/README_DEPLOY.md`.
