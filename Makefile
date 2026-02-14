APP_NAME := talk2sh

.PHONY: build test fmt lint run release-snapshot install-local

build:
	go build -o bin/$(APP_NAME) ./cmd/talk2sh

test:
	go test ./...

fmt:
	gofmt -w ./cmd ./internal

lint:
	go test ./...

run:
	go run ./cmd/talk2sh

release-snapshot:
	goreleaser release --snapshot --clean

install-local:
	go install ./cmd/talk2sh
