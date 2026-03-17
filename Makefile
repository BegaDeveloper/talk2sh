APP_NAME := talk2sh
VERSION  ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT   ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
DATE     ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS  := -s -w \
	-X github.com/BegaDeveloper/talk2sh/internal/version.Version=$(VERSION) \
	-X github.com/BegaDeveloper/talk2sh/internal/version.Commit=$(COMMIT) \
	-X github.com/BegaDeveloper/talk2sh/internal/version.Date=$(DATE)

.PHONY: build test fmt lint run clean release-snapshot install-local install-global \
	validate-training evaluate-model evaluate-app evaluate-terminal-output evaluate-terminal-output-40 \
	clean-training

## ---- Build & Run ----

build:
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o bin/$(APP_NAME) ./cmd/talk2sh

run:
	go run -ldflags "$(LDFLAGS)" ./cmd/talk2sh

clean:
	rm -rf bin/ dist/

## ---- Quality ----

test:
	go test ./...

fmt:
	gofmt -w ./cmd ./internal

lint: fmt test

vet:
	go vet ./...

## ---- Install ----

install-local:
	go install -ldflags "$(LDFLAGS)" ./cmd/talk2sh

install-global:
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o /usr/local/bin/$(APP_NAME) ./cmd/talk2sh

## ---- Release ----

release-snapshot:
	goreleaser release --snapshot --clean

release-tag:
	@if [ -z "$(TAG)" ]; then echo "Usage: make release-tag TAG=v1.0.0"; exit 1; fi
	git tag -a $(TAG) -m "Release $(TAG)"
	git push origin $(TAG)
	@echo "Tag $(TAG) pushed. GitHub Actions will create the release."

## ---- Training & Evaluation ----

validate-training:
	python3 scripts/validate_training_data.py --input data/training/intent_training_data.jsonl

evaluate-model:
	python3 scripts/evaluate_model.py --eval-file data/eval/ollama_eval_cases.jsonl

evaluate-app:
	python3 scripts/evaluate_app.py --binary ./bin/talk2sh --eval-file data/eval/ollama_eval_cases.jsonl --strict-mode

evaluate-terminal-output:
	python3 scripts/evaluate_terminal_output.py --binary ./bin/talk2sh --eval-file data/eval/terminal_eval_cases_mixed_30.jsonl --strict-mode --fail-under 0.80

evaluate-terminal-output-40:
	python3 scripts/evaluate_terminal_output.py --binary ./bin/talk2sh --eval-file data/eval/terminal_eval_cases_mixed_40.jsonl --strict-mode --fail-under 0.80

clean-training:
	python3 scripts/clean_training_data.py --input tranining-new.json --output tranining-new.cleaned.json --dedupe
