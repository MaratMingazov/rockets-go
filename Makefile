.DEFAULT_GOAL := build

.PHONY: fmt vet test build run clean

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
