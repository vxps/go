# Cashapp — система аналитики личных трат

Итоговый проект по курсу «Язык Go»: система учёта личных трат. Данные вносятся в Google Таблицу, скрипт отправляет их в API, отчёт возвращается обратно в таблицу.

## Для проверки

**Язык Go**
- Демонстрация: [видео](https://drive.google.com/file/d/1JX1Ik4_dOkCNu9FcMPYVM4X2-wLbnA7c/view?usp=sharing) — пользователь вносит бюджеты и траты в Google Таблицу и получает отчёт.
- Google Таблица: [открыть](https://docs.google.com/spreadsheets/d/1qIzAqVzsQQOnmOXnsPKBqyPjPnKo3tSOprxKp_gfU3M/edit?usp=sharing)
- API: [openapi.yaml](gateway/internal/api/openapi.yaml), Swagger UI — `/docs` при запущенном стенде.
- Развёртывание: разделы [Запуск](#запуск) и [Переменные окружения](#переменные-окружения).

**Нереляционные базы данных**
- Redis как кеш отчётов и списков бюджетов: раздел [Redis](#redis) — скриншоты в `demo_redis/`.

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
| `REDIS_ADDR`, `REDIS_DB`, `REDIS_PASSWORD` | `localhost:6379`, `0`, — | кеш ledger, см. [Redis](#redis) |
| `LEDGER_ADDR`, `AUTH_ADDR` | `localhost:50051`, `localhost:50052` | адреса gRPC-сервисов для gateway |
| `HTTP_PORT` | `8080` | порт gateway |
| `GRPC_PORT` | `50051` / `50052` | порт ledger / auth |
| `REQUEST_TIMEOUT` | `2s` | таймаут запроса в gateway |
| `SHUTDOWN_TIMEOUT` | `10s` | время на остановку сервиса |

## API

Swagger: http://localhost:8080/docs при запущенном стенде, спецификация — [openapi.yaml](gateway/internal/api/openapi.yaml).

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

**Отчёт.** Сумма по каждой категории считается в отдельной горутине, ожидание через `sync.WaitGroup`. Пока идёт расчёт, `time.Ticker` пишет в лог heartbeat. Готовый отчёт кешируется в Redis, см. [Redis](#redis).

**Пакетный импорт.** Транзакции отправляются в канал `jobs`, их разбирают N воркеров (по умолчанию 4). Результаты идут в канал `results`, отдельная горутина собирает сводку `{"accepted", "rejected", "errors"}`. Счётчики — `atomic.Int64`. Если один элемент не прошёл проверку, ответ всё равно 200, а ошибка попадает в `errors` с индексом элемента.

**CSV.** Колонки `date`, `category`, `amount`, `description`, разделитель запятая или точка с запятой. Дата `YYYY-MM-DD` или `DD.MM.YYYY`, сумма — целое число. В ошибках указывается номер строки файла. Примеры лежат в `examples/`.

```bash
curl -X POST $API/api/transactions/import -H "$AUTH" -H 'Content-Type: text/csv' \
  --data-binary @examples/transactions.csv
curl -H "$AUTH" -o transactions.csv $API/api/transactions/export.csv
```

## Redis

Redis используется в ledger как кеш «ключ — значение» с TTL для отчётов и списков бюджетов. Gateway не менялся: кеш работает внутри ledger и для клиента незаметен.

### Критерии

| Критерий | Баллы | Где сделано |
|---|---|---|
| Redis запущен, параметры читаются из `REDIS_*` | 1 | сервис `redis` в `docker-compose.yml`; `REDIS_ADDR` (по умолчанию `localhost:6379`), `REDIS_DB` (по умолчанию `0`), `REDIS_PASSWORD` читаются в `ledger/internal/config/config.go` |
| В ledger инициализирован клиент Redis, кешируется отчёт по периоду с TTL | 4 | клиент `github.com/redis/go-redis/v9` — `ledger/internal/cache/redis.go` (`NewRedis` с проверкой `Ping`); подключение и лог `connected to Redis at ...` — `ledger/internal/app/app.go`; кеш отчёта — `GetReportSummary` в `ledger/internal/service/report.go` |
| Демонстрируется cache hit/miss | 4 | ledger пишет в лог `cache MISS <ключ>` при первом запросе и `cache HIT <ключ>` при повторном; проверка — ниже, скриншоты — `demo_redis/` |
| Кеш списков бюджетов `ListBudgets()` | 1 | `ListBudgets` и `SetBudget` в `ledger/internal/service/service.go` |

### Как работает

| Данные | Ключ | TTL | Сброс |
|---|---|---|---|
| отчёт `GetReportSummary(from, to)` | `report:summary:<user>:<from>:<to>` | 30 с | по TTL |
| список бюджетов `ListBudgets()` | `budgets:<user>` | 30 с | `DEL` после `SetBudget` |

- Отчёт: ledger ищет ключ в Redis. Если ключ найден, JSON разбирается и возвращается (cache hit). Если нет, отчёт считается по PostgreSQL, записывается в Redis с TTL 30 секунд и возвращается (cache miss → set).
- Значения хранятся как JSON.
- В ключ добавлен id пользователя: данные у каждого пользователя свои, и без него один пользователь получил бы отчёт другого.
- Если Redis недоступен, ledger пишет об этом в лог и работает без кеша, напрямую с базой.

Логику кеша покрывают тесты `TestGetReportSummaryUsesCache` и `TestListBudgetsCache` в `ledger/internal/service`.

### Проверка

```bash
make compose-up
docker compose logs ledger | grep "connected to Redis"

# токен — см. раздел «Пример»
curl -H "$AUTH" "$API/api/reports/summary?from=2026-12-01&to=2026-12-31"
curl -H "$AUTH" "$API/api/reports/summary?from=2026-12-01&to=2026-12-31"

docker compose logs ledger | grep cache
# cache MISS report:summary:1:2026-12-01:2026-12-31
# cache HIT report:summary:1:2026-12-01:2026-12-31

curl -H "$AUTH" $API/api/budgets
docker compose exec redis redis-cli keys '*'
docker compose exec redis redis-cli ttl report:summary:1:2026-12-01:2026-12-31
docker compose exec redis redis-cli get budgets:1
```

Id пользователя в ключе может отличаться от 1, точный ключ виден в строке `cache MISS`.

Скриншоты: [cache_miss_hit.png](demo_redis/cache_miss_hit.png) — подключение, MISS и HIT в логах; [redis_keys_ttl.png](demo_redis/redis_keys_ttl.png) — ключи, TTL и значение в Redis.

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

Скрипт — `google-sheets/Code.gs`. Пример таблицы: [открыть](https://docs.google.com/spreadsheets/d/1qIzAqVzsQQOnmOXnsPKBqyPjPnKo3tSOprxKp_gfU3M/edit?usp=sharing).

1. Запустить стенд и получить публичный адрес: `make tunnel`. Google не может обратиться к localhost, поэтому нужен туннель. Если Cloudflare недоступен, подойдёт `ssh -R 80:localhost:8080 nokey@localhost.run`, адрес `https://….lhr.life` из его вывода используется так же.
2. Создать таблицу, открыть «Расширения → Apps Script», вставить `Code.gs`, сохранить и обновить таблицу.
3. В меню «Cashapp» выбрать «Подготовить листы», затем «Адрес API» и вставить адрес из шага 1.
4. «Регистрация» или «Вход».
5. Заполнить лист «Бюджеты» и нажать «Отправить бюджеты».
6. Заполнить лист «Транзакции» и нажать «Отправить транзакции». В колонке «Статус» появится `OK #id` или ошибка.
7. «Получить отчёт» заполнит лист «Отчёт»: траты, лимит, процент бюджета, итог.

Пункт «Включить автоотправку транзакций» отправляет новую строку сразу после ввода.

## Структура

```
proto/            gRPC-контракты
gateway/          HTTP API
ledger/           учёт трат
auth/             пользователи и токены
google-sheets/    Apps Script
examples/         CSV для импорта
deploy/migrate/   образ для миграций
demo_redis/       скриншоты работы Redis
```

Ledger и auth разделены на слои: `domain` (сущности и интерфейсы), `repository/pg` (SQL), `service` (логика), `grpcserver` (транспорт).

Развёртывание на сервере — `gateway/README_DEPLOY.md`.