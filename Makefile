ifneq (,$(wildcard .env))
include .env
export
endif

SERVICES := ledger auth gateway
PROTOC := protoc -I ./proto --go_opt=paths=source_relative --go-grpc_opt=paths=source_relative

.PHONY: build test cover proto proto-tools migrate-up migrate-down compose-up compose-down logs ps tunnel

build:
	@mkdir -p bin
	cd ledger && CGO_ENABLED=0 go build -o ../bin/ledger ./cmd/ledger
	cd auth && CGO_ENABLED=0 go build -o ../bin/auth ./cmd/auth
	cd gateway && CGO_ENABLED=0 go build -o ../bin/gateway .

test:
	@for s in $(SERVICES); do (cd $$s && go test -race ./...) || exit 1; done

cover:
	@for s in $(SERVICES); do \
		(cd $$s && go test -coverprofile=cover.out $$(go list ./... | grep -v -E '/v1$$') >/dev/null && echo "$$s: $$(go tool cover -func=cover.out | tail -1)") || exit 1; \
	done

proto-tools:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

proto:
	$(PROTOC) --go_out=./ledger --go-grpc_out=./ledger proto/ledger/v1/ledger.proto
	$(PROTOC) --go_out=./gateway --go-grpc_out=./gateway proto/ledger/v1/ledger.proto
	$(PROTOC) --go_out=./auth --go-grpc_out=./auth proto/auth/v1/auth.proto
	$(PROTOC) --go_out=./gateway --go-grpc_out=./gateway proto/auth/v1/auth.proto

migrate-up:
	docker compose up -d --wait db
	goose -dir ledger/migrations postgres "$(DATABASE_URL)" up
	goose -dir auth/migrations -table auth_goose_db_version postgres "$(DATABASE_URL)" up

migrate-down:
	goose -dir auth/migrations -table auth_goose_db_version postgres "$(DATABASE_URL)" down
	goose -dir ledger/migrations postgres "$(DATABASE_URL)" down

compose-up:
	docker compose up -d --build

compose-down:
	docker compose down

logs:
	docker compose logs -f gateway ledger auth db

ps:
	docker compose ps

tunnel:
	docker compose --profile public up -d tunnel
	@sleep 8
	@docker compose logs tunnel 2>&1 | grep -o 'https://[a-z0-9-]*\.trycloudflare\.com' | tail -1
