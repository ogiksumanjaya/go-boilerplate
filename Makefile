# ============================================================
# Golang REST API Boilerplate — Makefile
# ============================================================

APP_NAME    := my-api
MAIN_PATH   := ./cmd/api/.
BUILD_DIR   := ./bin
MIGRATE_CLI := migrate

# Load .env jika ada
ifneq (,$(wildcard .env))
    include .env
    export
endif

# DB_URL harus pakai = (deferred) supaya dievaluasi setelah .env diload
DB_URL = postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)

.PHONY: all build run dev clean \
        migrate-up migrate-down migrate-down-all migrate-create migrate-force migrate-version migrate-drop \
        generate-superuser init-admin \
        test test-cover test-pkg \
        lint fmt tidy vuln \
        swag \
        docker-up docker-down docker-down-clean docker-logs docker-logs-app docker-exec docker-build \
        check-tools help

## ─── Build & Run ────────────────────────────────────────────

all: build

## Build binary ke ./bin/
build:
	@echo "==> Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	go build -ldflags="-s -w" -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)
	@echo "==> Binary: $(BUILD_DIR)/$(APP_NAME)"

## Run binary yang sudah di-build
run: build
	@echo "==> Running $(APP_NAME)..."
	$(BUILD_DIR)/$(APP_NAME)

## Hot reload dengan Air (install: go install github.com/air-verse/air@latest)
dev:
	@echo "==> Starting hot reload with Air..."
	air

## Hapus build artifacts
clean:
	@echo "==> Cleaning..."
	rm -rf $(BUILD_DIR) ./tmp

## ─── Superadmin ─────────────────────────────────────────────

## Buat superadmin baru (interaktif, akan tanya nama/email/password)
generate-superuser: build
	@echo "==> Generating superuser (interactive)..."
	$(BUILD_DIR)/$(APP_NAME) generate-superuser

## Alias backward-compat
init-admin: generate-superuser

## ─── Migration ──────────────────────────────────────────────

## Jalankan semua migration yang belum diapply
migrate-up:
	@echo "==> Running migrations UP..."
	$(MIGRATE_CLI) -path ./migrations -database "$(DB_URL)" up

## Rollback 1 step migration
migrate-down:
	@echo "==> Running migrations DOWN (1 step)..."
	$(MIGRATE_CLI) -path ./migrations -database "$(DB_URL)" down 1

## Rollback semua migration
migrate-down-all:
	@echo "==> Running migrations DOWN ALL..."
	$(MIGRATE_CLI) -path ./migrations -database "$(DB_URL)" down -all

## Buat migration baru: make migrate-create NAME=add_posts_table
migrate-create:
	@echo "==> Creating migration: $(NAME)"
	$(MIGRATE_CLI) create -ext sql -dir ./migrations -seq $(NAME)

## Tampilkan versi migration saat ini
migrate-version:
	@echo "==> Current migration version:"
	$(MIGRATE_CLI) -path ./migrations -database "$(DB_URL)" version

## Force set versi migration (gunakan saat dirty state): make migrate-force VERSION=1
migrate-force:
	@echo "==> Force setting migration version to $(VERSION)..."
	$(MIGRATE_CLI) -path ./migrations -database "$(DB_URL)" force $(VERSION)

## Drop semua tabel (HATI-HATI: menghapus semua data!)
migrate-drop:
	@echo "==> Dropping all tables (DANGEROUS)..."
	$(MIGRATE_CLI) -path ./migrations -database "$(DB_URL)" drop -f

## ─── Testing ────────────────────────────────────────────────

## Jalankan semua tests
test:
	@echo "==> Running tests..."
	go test ./... -race -timeout 60s

## Test dengan coverage report
test-cover:
	@echo "==> Running tests with coverage..."
	go test ./... -race -coverprofile=coverage.out -covermode=atomic
	go tool cover -html=coverage.out -o coverage.html
	@echo "==> Coverage report: coverage.html"

## Test hanya satu package: make test-pkg PKG=./internal/usecase/...
test-pkg:
	go test $(PKG) -v -race

## ─── Code Quality ───────────────────────────────────────────

## Jalankan golangci-lint
lint:
	@echo "==> Running linter..."
	golangci-lint run ./...

## Format semua Go files + goimports
fmt:
	@echo "==> Formatting code..."
	gofmt -s -w .
	golangci-lint fmt ./...

## Tidy go.mod dan go.sum
tidy:
	@echo "==> Tidying modules..."
	go mod tidy

## Cek vulnerabilities (install: go install golang.org/x/vuln/cmd/govulncheck@latest)
vuln:
	@echo "==> Checking vulnerabilities..."
	@which govulncheck > /dev/null 2>&1 || (echo "MISSING: govulncheck — run: go install golang.org/x/vuln/cmd/govulncheck@latest" && exit 1)
	govulncheck ./...

## ─── Swagger ────────────────────────────────────────────────

## Generate Swagger docs (install: go install github.com/swaggo/swag/cmd/swag@latest)
swag:
	@echo "==> Generating Swagger docs..."
	@which swag > /dev/null 2>&1 || (echo "MISSING: swag — run: go install github.com/swaggo/swag/cmd/swag@latest" && exit 1)
	swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal
	@echo "==> Swagger docs generated in ./docs"

## ─── Docker ─────────────────────────────────────────────────

## Jalankan semua service (app + postgres + redis)
docker-up:
	@echo "==> Starting Docker services..."
	docker compose up -d --build

## Hentikan semua service
docker-down:
	@echo "==> Stopping Docker services..."
	docker compose down

## Hentikan dan hapus semua volumes (data hilang!)
docker-down-clean:
	@echo "==> Stopping Docker services and removing volumes..."
	docker compose down -v

## Lihat logs semua service
docker-logs:
	docker compose logs -f

## Lihat logs hanya service app
docker-logs-app:
	docker compose logs -f app

## Masuk ke container app
docker-exec:
	docker compose exec app sh

## Build Docker image saja
docker-build:
	docker build -t $(APP_NAME):latest .

## ─── Utility ────────────────────────────────────────────────

## Cek semua tools yang dibutuhkan sudah ter-install
check-tools:
	@echo "==> Checking required tools..."
	@which air           > /dev/null 2>&1 && echo "  OK  air"           || echo "  MISSING  air           (go install github.com/air-verse/air@latest)"
	@which migrate       > /dev/null 2>&1 && echo "  OK  migrate"       || echo "  MISSING  migrate       (go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest)"
	@which swag          > /dev/null 2>&1 && echo "  OK  swag"          || echo "  MISSING  swag          (go install github.com/swaggo/swag/cmd/swag@latest)"
	@which golangci-lint > /dev/null 2>&1 && echo "  OK  golangci-lint" || echo "  MISSING  golangci-lint (go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest)"
	@which govulncheck   > /dev/null 2>&1 && echo "  OK  govulncheck"   || echo "  MISSING  govulncheck   (go install golang.org/x/vuln/cmd/govulncheck@latest)"
	@echo "==> Done."

## Print semua Makefile commands
help:
	@echo ""
	@echo "$(APP_NAME) — Available commands:"
	@echo ""
	@grep -E '^## ' Makefile | sed 's/## /  /'
	@echo ""
