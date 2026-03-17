package parser

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/BegaDeveloper/talk2sh/internal/domain"
	"github.com/BegaDeveloper/talk2sh/internal/safety"
)

type OllamaParser struct {
	baseURL          string
	model            string
	httpClient       *http.Client
	trainingStore    *TrainingStore
	commandCatalog   *TrainingStore
	maxPromptExample int
	maxCatalogItems  int
}

func NewOllamaParser(baseURL string, model string, timeoutSeconds int, trainingStore *TrainingStore, commandCatalog *TrainingStore, maxPromptExample int, maxCatalogItems int) *OllamaParser {
	return &OllamaParser{
		baseURL:          strings.TrimSuffix(baseURL, "/"),
		model:            model,
		httpClient:       &http.Client{Timeout: time.Duration(timeoutSeconds) * time.Second},
		trainingStore:    trainingStore,
		commandCatalog:   commandCatalog,
		maxPromptExample: maxPromptExample,
		maxCatalogItems:  maxCatalogItems,
	}
}

func (ollamaParser *OllamaParser) Parse(ctx context.Context, input string, _ string) (domain.Intent, error) {
	prompt := ollamaParser.buildPrompt(input)
	requestBody := map[string]any{
		"model":  ollamaParser.model,
		"stream": false,
		"prompt": prompt,
		"format": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"command": map[string]any{
					"type": "string",
				},
				"reason": map[string]any{
					"type": "string",
				},
				"confidence": map[string]any{
					"type": "number",
				},
				"risky": map[string]any{
					"type": "boolean",
				},
			},
			"required": []string{"command", "reason", "confidence", "risky"},
		},
	}

	bodyBytes, err := json.Marshal(requestBody)
	if err != nil {
		return domain.Intent{}, fmt.Errorf("marshal ollama request: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, ollamaParser.baseURL+"/api/generate", bytes.NewReader(bodyBytes))
	if err != nil {
		return domain.Intent{}, fmt.Errorf("create ollama request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")

	response, err := ollamaParser.httpClient.Do(request)
	if err != nil {
		return domain.Intent{}, fmt.Errorf("call ollama: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode >= 300 {
		payload, _ := io.ReadAll(response.Body)
		return domain.Intent{}, fmt.Errorf("ollama returned status %d: %s", response.StatusCode, string(payload))
	}

	var responseBody struct {
		Response string `json:"response"`
	}
	if err := json.NewDecoder(response.Body).Decode(&responseBody); err != nil {
		return domain.Intent{}, fmt.Errorf("decode ollama response wrapper: %w", err)
	}

	var modelOutput struct {
		Command    string  `json:"command"`
		Reason     string  `json:"reason"`
		Confidence float64 `json:"confidence"`
		Risky      bool    `json:"risky"`
	}

	if err := json.Unmarshal([]byte(strings.TrimSpace(responseBody.Response)), &modelOutput); err != nil {
		return domain.Intent{}, fmt.Errorf("decode model json response: %w", err)
	}

	intent := domain.Intent{
		OriginalInput: input,
		ShellCommand:  strings.TrimSpace(modelOutput.Command),
		Reason:        strings.TrimSpace(modelOutput.Reason),
		Confidence:    modelOutput.Confidence,
		Risky:         modelOutput.Risky,
		Source:        domain.ParseSourceOllama,
	}
	if safety.IsRiskyCommand(intent.ShellCommand) {
		intent.Risky = true
	}
	return intent, nil
}

func (ollamaParser *OllamaParser) buildPrompt(input string) string {
	matches := ollamaParser.trainingStore.TopMatches(input, ollamaParser.maxPromptExample)
	exampleBlock := ""
	if len(matches) > 0 {
		builder := strings.Builder{}
		builder.WriteString("Examples:\n")
		for _, match := range matches {
			builder.WriteString(fmt.Sprintf("- input: %s\n  command: %s\n  risky: %t\n", match.Input, match.Command, match.Risky))
		}
		exampleBlock = builder.String()
	}

	catalogBlock := ""
	if ollamaParser.commandCatalog != nil {
		catalogMatches := ollamaParser.commandCatalog.TopMatches(input, ollamaParser.maxCatalogItems)
		if len(catalogMatches) > 0 {
			builder := strings.Builder{}
			builder.WriteString("Reference command catalog (prefer these when relevant):\n")
			for _, match := range catalogMatches {
				builder.WriteString(fmt.Sprintf("- command: %s (tags: %s)\n", match.Command, strings.Join(match.Tags, ",")))
			}
			catalogBlock = builder.String()
		}
	}

	return fmt.Sprintf(`You are a strict natural language to shell command translator.
Rules:
1) Return only a JSON object with fields command, reason, confidence, risky.
2) Generate exactly one shell command for zsh.
3) If input asks for "run this project", infer command from files in current directory assumptions; prefer npm run start for Node.
4) If unsure, return command as empty string and reason explain uncertainty.
5) Mark risky true if command deletes files/directories or can damage system.
6) Never include markdown or extra text.
7) Prefer creating files/folders before git add operations when user asks to create/add files.
8) Treat minor typos, word-order changes, and slang as equivalent intent (example: "teh node modules", "delete modules node", "pls run app").

%s
%s
User input: %s`, exampleBlock, catalogBlock, input)
}
