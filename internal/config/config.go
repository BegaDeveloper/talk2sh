package config

import (
	"os"
	"strconv"
)

type Config struct {
	StrictMode         bool
	OllamaURL          string
	OllamaModel        string
	TrainingDataFile   string
	CommandCatalogFile string
	HistoryFile        string
	AutoYes            bool
	DryRun             bool
	MaxPromptExamples  int
	MaxCatalogExamples int
	CommandTimeoutSecs int
}

func Load() Config {
	return Config{
		StrictMode:         readBoolEnv("TALK2SH_STRICT_MODE", true),
		OllamaURL:          readStringEnv("TALK2SH_OLLAMA_URL", "http://localhost:11434"),
		OllamaModel:        readStringEnv("TALK2SH_OLLAMA_MODEL", "llama3.1"),
		TrainingDataFile:   readStringEnv("TALK2SH_TRAINING_FILE", "data/training/intent_training_data.jsonl"),
		CommandCatalogFile: readStringEnv("TALK2SH_COMMAND_CATALOG_FILE", "data/catalog/command_catalog_node_dotnet_git.jsonl"),
		HistoryFile:        readStringEnv("TALK2SH_HISTORY_FILE", ".talk2sh_history"),
		MaxPromptExamples:  readIntEnv("TALK2SH_MAX_PROMPT_EXAMPLES", 8),
		MaxCatalogExamples: readIntEnv("TALK2SH_MAX_CATALOG_EXAMPLES", 12),
		CommandTimeoutSecs: readIntEnv("TALK2SH_COMMAND_TIMEOUT_SECS", 120),
	}
}

func readStringEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func readBoolEnv(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func readIntEnv(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
