VERSION ?= $(shell git describe --tags --always 2>/dev/null || echo "dev")
BUILD_DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")

SERVER_LDFLAGS := -X main.buildVersion=$(VERSION) -X main.buildDate=$(BUILD_DATE) -X main.buildCommit=$(COMMIT)
CLIENT_LDFLAGS := -X main.buildVersion=$(VERSION) -X main.buildDate=$(BUILD_DATE)

.PHONY: build
build: build-server build-client

.PHONY: build-server
build-server:
	@echo "build server"
	@go build -ldflags "$(SERVER_LDFLAGS)" -o bin/server ./cmd/server

.PHONY: build-client
build-client:
	@echo "build client"
	@go build -ldflags "$(CLIENT_LDFLAGS)" -o bin/gophkeeper ./cmd/client

# Кроссплатформенная сборка клиента для Windows, Linux и macOS.
.PHONY: build-client-all
build-client-all:
	@echo "cross-build client"
	@GOOS=linux   GOARCH=amd64 go build -ldflags "$(CLIENT_LDFLAGS)" -o bin/gophkeeper-linux-amd64   ./cmd/client
	@GOOS=darwin  GOARCH=amd64 go build -ldflags "$(CLIENT_LDFLAGS)" -o bin/gophkeeper-darwin-amd64  ./cmd/client
	@GOOS=darwin  GOARCH=arm64 go build -ldflags "$(CLIENT_LDFLAGS)" -o bin/gophkeeper-darwin-arm64  ./cmd/client
	@GOOS=windows GOARCH=amd64 go build -ldflags "$(CLIENT_LDFLAGS)" -o bin/gophkeeper-windows-amd64.exe ./cmd/client

TEST_DATABASE_DSN ?= postgres://gophkeeper:gophkeeper@localhost:5432/gophkeeper?sslmode=disable

.PHONY: test
test:
	@echo "test"
	@go test ./... -count=1

# Сквозные тесты требуют PostgreSQL: make infra-up
.PHONY: test-e2e
test-e2e:
	@echo "e2e test"
	@TEST_DATABASE_DSN="$(TEST_DATABASE_DSN)" go test ./internal/client/commands/... -count=1

.PHONY: cover
cover:
	@echo "coverage"
	@TEST_DATABASE_DSN="$(TEST_DATABASE_DSN)" go test -count=1 -coverprofile=coverage.out \
		-coverpkg=$(shell go list ./... | grep -v -e /mocks -e /internal/proto -e /migrations | paste -sd,) \
		$(shell go list ./... | grep -v -e /mocks -e /internal/proto -e /migrations)
	@go tool cover -func=coverage.out | grep "^total:"

.PHONY: generate
generate:
	@echo "generate protobuf"
	@protoc \
		--go_out=. --go_opt=module=github.com/vrnvgasu/gophKeeper \
		--go-grpc_out=. --go-grpc_opt=module=github.com/vrnvgasu/gophKeeper \
		proto/gophkeeper.proto
	@echo "generate mocks"
	@go generate ./...

.PHONY: cert
cert:
	@echo "generating self-signed TLS certificate in certs/"
	@mkdir -p certs
	@openssl req -x509 -newkey rsa:2048 -nodes -keyout certs/server.key -out certs/server.crt \
		-days 365 -subj "/CN=localhost" -addext "subjectAltName=DNS:localhost,IP:127.0.0.1"

.PHONY: infra-up
infra-up:
	@docker compose -f deployments/docker-compose.yaml up -d

.PHONY: infra-down
infra-down:
	@docker compose -f deployments/docker-compose.yaml down

.PHONY: lint
lint:
	@go vet ./...
