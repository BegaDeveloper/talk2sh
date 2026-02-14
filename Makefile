APP_NAME := talk2sh

.PHONY: build test fmt lint run release-snapshot install-local validate-training evaluate-model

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

validate-training:
	python3 scripts/validate_training_data.py --input data/training/intent_training_data.jsonl

evaluate-model:
	python3 scripts/evaluate_model.py --eval-file data/eval/ollama_eval_cases.jsonl
