.DEFAULT_GOAL := build

export DATABASE_URL ?= postgres://rockets@localhost:5432/rockets
VERSION ?= $(shell git describe --tags --always --dirty)

.PHONY: fmt vet test build run clean db-up db-down up down lint test-race wasm

fmt:
	go fmt ./...

vet: fmt
	go vet ./...

lint:
	golangci-lint run ./...

test: vet
	go test ./...

build: vet
	go build -ldflags="-X main.version=$(VERSION)" -o rockets ./cmd/rockets

run:
	go run ./cmd/rockets

clean:
	rm -f rockets

db-up:
	docker compose up -d --wait postgres prometheus grafana

db-down:
	docker compose down

up:
	docker compose up -d --build --wait

down:
	docker compose down

test-race:
	go test -race -count=1 ./...

wasm:
	mkdir -p dist
	GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o dist/rockets.wasm ./cmd/wasm
	cp "$(shell go env GOROOT)/lib/wasm/wasm_exec.js" dist/
	sed 's/data-backend="http"/data-backend="wasm"/' internal/web/index.html > dist/index.html
