# talk2sh

[![Go Version](https://img.shields.io/badge/go-1.22+-00ADD8?logo=go)](https://go.dev/)
[![Release](https://img.shields.io/github/v/release/BegaDeveloper/talk2sh)](https://github.com/BegaDeveloper/talk2sh/releases)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
[![CI](https://img.shields.io/github/actions/workflow/status/BegaDeveloper/talk2sh/release.yml?label=release)](https://github.com/BegaDeveloper/talk2sh/actions/workflows/release.yml)

Natural-English terminal assistant written in Go.

Type what you want in English, and `talk2sh` translates it to a shell command and runs it locally in your terminal.

```
$ talk2sh commit these changes with message "add auth module"
Generated command: git add -A && git commit -m "add auth module"
Source: rules | confidence: 0.95
```

## Features

- Natural language to shell command translation
- Rule-based parser for deterministic commands + Ollama AI fallback
- Risk-aware execution (`rm`, `rmdir`, `dd`, etc.) with interactive confirmation
- Cross-platform: macOS (zsh), Linux (sh), Windows (cmd)
- Project-aware: auto-detects Node.js, Go, Rust, Python, .NET projects
- JSONL training dataset for examples and prompt grounding
- `--version`, `--dry-run`, `--yes` flags for scripting and CI

## Install

### Option 1: Download from GitHub Releases (recommended)

Go to **[Releases](https://github.com/BegaDeveloper/talk2sh/releases)** and download the archive for your platform.

| Platform       | Archive                              |
|----------------|--------------------------------------|
| macOS (Apple)  | `talk2sh_*_darwin_arm64.tar.gz`      |
| macOS (Intel)  | `talk2sh_*_darwin_amd64.tar.gz`      |
| Linux (x86_64) | `talk2sh_*_linux_amd64.tar.gz`       |
| Linux (ARM64)  | `talk2sh_*_linux_arm64.tar.gz`       |
| Windows        | `talk2sh_*_windows_amd64.zip`        |

Extract and move to your PATH:

```bash
tar -xzf talk2sh_*.tar.gz
sudo mv talk2sh /usr/local/bin/
```

### Option 2: Install script (macOS / Linux)

```bash
curl -fsSL https://raw.githubusercontent.com/BegaDeveloper/talk2sh/main/scripts/install.sh | sh
```

### Option 3: Go install

```bash
go install github.com/BegaDeveloper/talk2sh/cmd/talk2sh@latest
```

### Option 4: Build from source

```bash
git clone https://github.com/BegaDeveloper/talk2sh.git
cd talk2sh
make build
sudo cp bin/talk2sh /usr/local/bin/
```

### Verify installation

```bash
talk2sh --version
```

## Quick Start

Interactive REPL:

```bash
talk2sh
```

One-shot mode (no flags needed):

```bash
talk2sh run this project
talk2sh commit these changes with message "initial commit"
talk2sh delete file "temp.log"
talk2sh show git log
```

Dry run (preview without executing):

```bash
talk2sh --dry-run delete all log files
```

## Ollama Integration

`talk2sh` uses rule-based parsing first and falls back to Ollama for complex or ambiguous inputs.

### 1) Install Ollama

Download from [ollama.com](https://ollama.com/download), then pull the default model:

```bash
ollama pull llama3.1
```

### 2) Use defaults

- Model: `llama3.1` (8B -- good balance of speed and accuracy)
- URL: `http://localhost:11434`

Simply run `talk2sh` and it works out of the box.

### 3) Train a custom model from dataset

```bash
chmod +x scripts/train_ollama_model.sh
scripts/train_ollama_model.sh talk2sh-nl
```

Use your custom model:

```bash
TALK2SH_OLLAMA_MODEL=talk2sh-nl talk2sh
```

### 4) Evaluate accuracy

```bash
make build
make evaluate-app
```

## Configuration

Environment variables:

| Variable                        | Default                                                | Description                         |
|---------------------------------|--------------------------------------------------------|-------------------------------------|
| `TALK2SH_STRICT_MODE`          | `true`                                                 | Prioritize rules for known domains  |
| `TALK2SH_OLLAMA_URL`           | `http://localhost:11434`                               | Ollama API endpoint                 |
| `TALK2SH_OLLAMA_MODEL`         | `llama3.1`                                             | Ollama model name                   |
| `TALK2SH_TRAINING_FILE`        | `data/training/intent_training_data.jsonl`             | Training examples file              |
| `TALK2SH_COMMAND_CATALOG_FILE` | `data/catalog/command_catalog_node_dotnet_git.jsonl`   | Command catalog file                |
| `TALK2SH_MAX_PROMPT_EXAMPLES`  | `8`                                                    | Max few-shot examples in prompt     |
| `TALK2SH_MAX_CATALOG_EXAMPLES` | `12`                                                   | Max catalog entries in prompt       |
| `TALK2SH_COMMAND_TIMEOUT_SECS` | `120`                                                  | Command execution timeout           |

Flags:

```
--command "..."             Run a single command and exit
--yes                       Skip safety confirmation prompts
--dry-run                   Print command without executing
--version                   Print version and exit
--print-training-summary    Show training dataset info
--generate-modelfile PATH   Generate an Ollama Modelfile
```

## Safety

Commands considered risky (deletion, disk formatting, etc.) require explicit confirmation:

```
Are you sure, you are going to delete this file or resource ? (y/n):
```

Use `--yes` only when you intentionally want non-interactive execution.

## Development

```bash
make fmt          # Format code
make test         # Run all tests
make vet          # Run go vet
make build        # Build binary with version info
make run          # Run from source
make lint         # Format + test
```

## Release

Create a new release:

```bash
# Tag and push -- GitHub Actions will build and publish automatically
make release-tag TAG=v1.0.0

# Or manually:
git tag -a v1.0.0 -m "Release v1.0.0"
git push origin v1.0.0
```

Test a release locally:

```bash
make release-snapshot
```

## Project Structure

```
cmd/talk2sh/               CLI entrypoint
internal/
  app/                     App orchestration and REPL
  config/                  Environment-based configuration
  domain/                  Domain models (Intent, TrainingExample)
  execution/               Cross-platform shell executor
  parser/                  Rule parser, Ollama parser, training store
  project/                 Project type detection (Node/Go/Rust/Python/.NET)
  safety/                  Risky command detection
  version/                 Build version info (injected via ldflags)
data/
  training/                Training examples (JSONL)
  eval/                    Model evaluation datasets
scripts/                   Install, training, and evaluation scripts
```

## License

MIT - see [LICENSE](LICENSE).
