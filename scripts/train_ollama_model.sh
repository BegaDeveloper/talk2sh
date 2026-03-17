#!/usr/bin/env sh
set -eu

MODEL_NAME="${1:-talk2sh-nl}"
BASE_MODEL="${BASE_MODEL:-llama3.1}"
MODEFILE_PATH="${MODEFILE_PATH:-./dist/Modelfile.talk2sh}"
TRAINING_FILE="${TRAINING_FILE:-data/training/intent_training_data.jsonl}"

echo "Generating Modelfile from training data..."
TALK2SH_OLLAMA_MODEL="${BASE_MODEL}" TALK2SH_TRAINING_FILE="${TRAINING_FILE}" go run ./cmd/talk2sh --generate-modelfile "${MODEFILE_PATH}"

echo "Building Ollama model '${MODEL_NAME}' from ${MODEFILE_PATH}"
ollama create "${MODEL_NAME}" -f "${MODEFILE_PATH}"

echo "Done. Use:"
echo "  TALK2SH_OLLAMA_MODEL=${MODEL_NAME} talk2sh"
