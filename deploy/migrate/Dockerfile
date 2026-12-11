FROM golang:1.27-alpine AS builder

RUN CGO_ENABLED=0 go install \
    -tags='no_clickhouse no_libsql no_mssql no_mysql no_sqlite3 no_vertica no_ydb' \
    github.com/pressly/goose/v3/cmd/goose@v3.30.2

FROM alpine:3.22

COPY --from=builder /go/bin/goose /usr/local/bin/goose
COPY ledger/migrations /migrations/ledger
COPY auth/migrations /migrations/auth
COPY deploy/migrate/migrate.sh /usr/local/bin/migrate.sh

ENTRYPOINT ["/bin/sh", "/usr/local/bin/migrate.sh"]
