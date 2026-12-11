#!/bin/sh
set -e

goose -dir /migrations/ledger postgres "$DATABASE_URL" up
goose -dir /migrations/auth -table auth_goose_db_version postgres "$DATABASE_URL" up
