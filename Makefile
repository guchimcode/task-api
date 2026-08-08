# ── Config ────────────────────────────────────────────
BINARY      = server
BUILD_DIR   = bin
CMD_PATH    = ./cmd/server
DOCKER_TAG  = task-api:latest

# Go build flags:
#   -w strips DWARF debug info
#   -s strips symbol table
#   both reduce binary size significantly
LDFLAGS = -ldflags="-w -s"

.PHONY: all build run test lint fmt vet clean docker-build docker-run help

# ── Default ───────────────────────────────────────────
all: fmt vet lint test build

# ── Build ─────────────────────────────────────────────
build:
	@echo "→ building..."
	@mkdir -p $(BUILD_DIR)
	go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY) $(CMD_PATH)
	@echo "✓ bin/$(BINARY)"

# ── Run ───────────────────────────────────────────────
run:
	go run $(CMD_PATH)

# ── Test ──────────────────────────────────────────────
test:
	go test ./... -race -count=1

test-cover:
	go test ./... -race -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "✓ coverage.html"

# ── Code quality ──────────────────────────────────────
lint:
	golangci-lint run ./...

fmt:
	go fmt ./...

vet:
	go vet ./...

# ── Clean ─────────────────────────────────────────────
clean:
	@rm -rf $(BUILD_DIR) coverage.out coverage.html
	@echo "✓ cleaned"

# ── Docker ────────────────────────────────────────────
docker-build:
	docker build -t $(DOCKER_TAG) .

docker-run:
	docker run --rm -p 8080:8080 --env-file .env $(DOCKER_TAG)

# ── Database ──────────────────────────────────────────
migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down 1

# ── Help ──────────────────────────────────────────────
help:
	@echo ""
	@echo "  make build        compile the binary"
	@echo "  make run          go run (no build step)"
	@echo "  make test         run tests with race detector"
	@echo "  make test-cover   tests + HTML coverage report"
	@echo "  make lint         golangci-lint"
	@echo "  make fmt          gofmt all files"
	@echo "  make vet          go vet all packages"
	@echo "  make docker-build build Docker image"
	@echo "  make migrate-up   run pending migrations"
	@echo ""