#!/usr/bin/env sh
set -eu

MODEL_NAME="${1:-talk2sh-nl}"
BASE_MODEL="${BASE_MODEL:-llama3.2}"
MODEFILE_PATH="${MODEFILE_PATH:-./dist/Modelfile.talk2sh}"

echo "Generating Modelfile from training data..."
go run ./cmd/talk2sh --generate-modelfile "${MODEFILE_PATH}"

echo "Building Ollama model '${MODEL_NAME}' from ${MODEFILE_PATH}"
ollama create "${MODEL_NAME}" -f "${MODEFILE_PATH}"

echo "Done. Use:"
echo "  TALK2SH_OLLAMA_MODEL=${MODEL_NAME} talk2sh"
