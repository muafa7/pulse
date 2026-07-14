.PHONY: run build test fmt vet lint check clean

APP_NAME := api

run:
	go run ./cmd/api

build:
	mkdir -p bin
	go build -o bin/$(APP_NAME) ./cmd/api

test:
	go test ./...

fmt:
	gofmt -w .

vet:
	go vet ./...

lint:
	golangci-lint run

check: fmt vet test lint

clean:
	rm -rf bin