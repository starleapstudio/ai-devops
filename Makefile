.PHONY: tidy build api agent test cover cover-report web-install web-build web-dev compose-up compose-down migrate-check at at-up at-down

tidy:
	go mod tidy

build: api agent

api:
	go build -o bin/api ./cmd/api

agent:
	go build -o bin/agent ./cmd/agent

# Unit tests (hexagonal core + adapters with UT)
test:
	go test ./internal/api/... ./internal/agent/... ./pkg/...

# Coverage gate: each core package ≥80%
cover:
	bash scripts/check-coverage.sh

cover-report:
	go test ./internal/api/... ./internal/agent/... ./pkg/... \
		-coverprofile=coverage.out -covermode=atomic
	go tool cover -func=coverage.out | tail -20

web-install:
	cd web && npm install

web-build:
	cd web && npm run build

web-dev:
	cd web && npm run dev

compose-up:
	cd deploy/compose && docker compose up -d --build

compose-down:
	cd deploy/compose && docker compose down

# 需要本机可达的 MariaDB（或 compose 已起 db）
migrate-check: api
	DB_DSN='ai:ai@tcp(127.0.0.1:3306)/ai_devops?parseTime=true&loc=Local&multiStatements=true' \
	MIGRATIONS_DIR=schemas/sql ./bin/api &
	sleep 2; curl -sf http://127.0.0.1:8080/healthz; kill %1 || true

# PyTest 验收测试（API + 系统旅程；不含 UI）
at-up:
	bash scripts/at-up.sh

at-down:
	bash scripts/at-down.sh

at: agent
	bash scripts/run-at.sh
