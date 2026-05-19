BINARY_NAME=bin/app.exe

.PHONY: all build run test cover fuzz bench clean

all: build test

build:
	@echo "==> Building binary..."
	go build -o $(BINARY_NAME) ./cmd/app/main.go

run:
	@echo "==> Running microservice..."
	go run ./cmd/app/main.go

test:
	@echo "==> Running unit tests..."
	go test -v ./internal/ai/...

cover:
	@echo "==> Generating test coverage profile..."
	go test -v -coverprofile=coverage.out ./internal/ai/...
	go tool cover -func=coverage.out

fuzz:
	@echo "==> Running fuzzing tests..."
	go test -fuzz=FuzzAnalyzeCode -fuzztime=10s ./internal/ai/...

bench:
	@echo "==> Running benchmarks..."
	go test -bench=BenchmarkWorkerPool -benchmem ./internal/ai/...

clean:
	@echo "==> Cleaning build artifacts..."
	@if exist bin del /q /f bin\*
	@if exist coverage.out del /q /f coverage.out
	@echo "==> Clean done."