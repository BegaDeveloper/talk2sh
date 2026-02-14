package config

import (
	"os"
	"strconv"
)

type Config struct {
	OllamaEnabled      bool
	OllamaURL          string
	OllamaModel        string
	TrainingDataFile   string
	HistoryFile        string
	AutoYes            bool
	DryRun             bool
	MaxPromptExamples  int
	CommandTimeoutSecs int
}

func Load() Config {
	return Config{
		OllamaEnabled:      readBoolEnv("TALK2SH_USE_OLLAMA", true),
		OllamaURL:          readStringEnv("TALK2SH_OLLAMA_URL", "http://localhost:11434"),
		OllamaModel:        readStringEnv("TALK2SH_OLLAMA_MODEL", "llama3.2"),
		TrainingDataFile:   readStringEnv("TALK2SH_TRAINING_FILE", "data/training/intent_training_data.jsonl"),
		HistoryFile:        readStringEnv("TALK2SH_HISTORY_FILE", ".talk2sh_history"),
		MaxPromptExamples:  readIntEnv("TALK2SH_MAX_PROMPT_EXAMPLES", 8),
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
