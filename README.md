# talk2sh

[![Go Version](https://img.shields.io/badge/go-1.22+-00ADD8?logo=go)](https://go.dev/)
[![Release](https://img.shields.io/github/v/release/your-org/talk2sh)](https://github.com/your-org/talk2sh/releases)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
[![CI](https://img.shields.io/github/actions/workflow/status/your-org/talk2sh/release.yml?label=release)](https://github.com/your-org/talk2sh/actions/workflows/release.yml)

Natural-English terminal assistant written in Go.

Type what you want in English, and `talk2sh` translates it to a shell command and runs it locally in your terminal.

Examples:

- `run this project` -> detects project type -> `npm run start` (or Go/Rust/Python equivalent)
- `commit these changes and write a message` -> `git add -A && git commit -m "initial commit"`
- `delete file "temp.log"` -> `rm -f "temp.log"` with a safety confirmation prompt

## Features

- Natural language to shell command translation
- Rule-based parser for deterministic commands + Ollama fallback parser
- Risk-aware execution (`rm`, `rmdir`, `dd`, etc.) with interactive confirmation
- Local execution in user shell (`/bin/zsh`)
- JSONL training dataset for examples and prompt grounding
- Release-ready packaging for GitHub Releases via GoReleaser

## Install

### Option 1: Download from GitHub Releases

Grab the archive for your platform from:

`https://github.com/your-org/talk2sh/releases`

### Option 2: Install script

```bash
curl -fsSL https://raw.githubusercontent.com/your-org/talk2sh/main/scripts/install.sh | sh
```

### Option 3: Build from source

```bash
git clone https://github.com/your-org/talk2sh.git
cd talk2sh
make build
./bin/talk2sh
```

## Quick Start

Interactive REPL:

```bash
talk2sh
```

One-shot mode (no flags needed):

```bash
talk2sh run this project
talk2sh commit these changes and write a message
```

Dry run:

```bash
talk2sh --dry-run --command "delete file temp.txt"
```

## Ollama Integration + Training Data

`talk2sh` supports Ollama as a fallback parser when rule-based parsing does not match.

### 1) Install Ollama

See: `https://ollama.com/download`

### 2) Use defaults

- Model: `llama3.2`
- URL: `http://localhost:11434`

Run:

```bash
talk2sh
```

### 3) Train/customize model from dataset

This project includes `data/training/intent_training_data.jsonl`.

Regenerate a stronger training dataset:

```bash
python3 scripts/generate_training_data.py
```

Generate additional dataset rows with ChatGPT/Gemini:

- Prompt template: `docs/llm_training_prompt.md`
- Convert generated JSON array to JSONL:

```bash
jq -c '.[]' training.json > data/training/intent_training_data.jsonl
```

Generate a Modelfile and create a custom Ollama model:

```bash
chmod +x scripts/train_ollama_model.sh
scripts/train_ollama_model.sh talk2sh-nl
```

Use your custom model:

```bash
TALK2SH_OLLAMA_MODEL=talk2sh-nl talk2sh
```

### 4) Validate training data quality

```bash
python3 scripts/validate_training_data.py --input data/training/intent_training_data.jsonl
```

Strict mode (fails on warnings too):

```bash
python3 scripts/validate_training_data.py --input data/training/intent_training_data.jsonl --strict
```

### 5) Evaluate Ollama accuracy automatically

Starter eval set is included in `data/eval/ollama_eval_cases.jsonl`.

```bash
python3 scripts/evaluate_model.py --model talk2sh-nl --eval-file data/eval/ollama_eval_cases.jsonl
```

Fail CI if overall match is below 80%:

```bash
python3 scripts/evaluate_model.py --model talk2sh-nl --eval-file data/eval/ollama_eval_cases.jsonl --fail-under-overall 0.80
```

## Configuration

Environment variables:

- `TALK2SH_USE_OLLAMA=true|false`
- `TALK2SH_OLLAMA_URL=http://localhost:11434`
- `TALK2SH_OLLAMA_MODEL=llama3.2`
- `TALK2SH_TRAINING_FILE=data/training/intent_training_data.jsonl`
- `TALK2SH_MAX_PROMPT_EXAMPLES=8`
- `TALK2SH_COMMAND_TIMEOUT_SECS=120`

Flags:

- `--command "<english instruction>"`
- `--yes` skip safety prompts
- `--dry-run` print command without executing
- `--print-training-summary`
- `--generate-modelfile ./dist/Modelfile.talk2sh`

## Safety

Commands considered risky (for example deletion commands) require explicit confirmation:

`Are you sure, you are going to delete this file or resource ? (y/n):`

Use `--yes` only when you intentionally want non-interactive execution.

## Development

```bash
make fmt
make test
make build
make validate-training
make evaluate-model
```

Create a local snapshot release:

```bash
make release-snapshot
```

## Release

Push a tag:

```bash
git tag v0.1.0
git push origin v0.1.0
```

GitHub Actions will run GoReleaser and publish binaries to GitHub Releases.

## Project Structure

```text
cmd/talk2sh/               # CLI entrypoint
internal/app/              # App orchestration and REPL
internal/parser/           # Rule parser, Ollama parser, training store
internal/execution/        # Shell command executor
internal/safety/           # Risk detection
internal/project/          # Project run-command detection
data/training/             # training examples (JSONL)
data/eval/                 # model evaluation datasets
scripts/                   # install and model-training scripts
```

## License

MIT - see `LICENSE`.
