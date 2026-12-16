.DEFAULT_GOAL := build

export DATABASE_URL ?= postgres://rockets@localhost:5432/rockets

.PHONY: fmt vet test build run clean db-up db-down

fmt:
	go fmt ./...

vet: fmt
	go vet ./...

test: vet
	go test ./...

build: vet
	go build -o rockets ./cmd/rockets

run:
	go run ./cmd/rockets

clean:
	rm -f rockets

db-up:
	docker compose up -d --wait

db-down:
	docker compose down
