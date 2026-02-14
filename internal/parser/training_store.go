package parser

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/your-org/talk2sh/internal/domain"
)

type TrainingStore struct {
	examples []domain.TrainingExample
}

func NewTrainingStore(filePath string) (*TrainingStore, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("open training file: %w", err)
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("read training file: %w", err)
	}
	content = bytes.TrimSpace(content)
	if len(content) == 0 {
		return &TrainingStore{examples: nil}, nil
	}

	var examples []domain.TrainingExample
	if content[0] == '[' {
		if err := json.Unmarshal(content, &examples); err != nil {
			return nil, fmt.Errorf("decode JSON training file: %w", err)
		}
	} else {
		examples, err = decodeJSONLExamples(content)
		if err != nil {
			return nil, err
		}
	}

	return &TrainingStore{examples: examples}, nil
}

func decodeJSONLExamples(content []byte) ([]domain.TrainingExample, error) {
	examples := make([]domain.TrainingExample, 0, 512)
	scanner := bufio.NewScanner(bytes.NewReader(content))
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var example domain.TrainingExample
		if err := decodeJSONLine(line, &example); err != nil {
			return nil, fmt.Errorf("decode training example at line %d: %w", lineNumber, err)
		}
		examples = append(examples, example)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan training file: %w", err)
	}
	return examples, nil
}

func (store *TrainingStore) Count() int {
	return len(store.examples)
}

func (store *TrainingStore) TopMatches(input string, maxResults int) []domain.TrainingExample {
	if maxResults <= 0 || len(store.examples) == 0 {
		return nil
	}

	type scored struct {
		example domain.TrainingExample
		score   int
	}

	normalizedInput := tokenize(input)
	scoredExamples := make([]scored, 0, len(store.examples))
	for _, example := range store.examples {
		score := overlapScore(normalizedInput, tokenize(example.Input))
		if score == 0 {
			continue
		}
		scoredExamples = append(scoredExamples, scored{example: example, score: score})
	}

	sort.Slice(scoredExamples, func(leftIndex int, rightIndex int) bool {
		return scoredExamples[leftIndex].score > scoredExamples[rightIndex].score
	})

	limit := maxResults
	if limit > len(scoredExamples) {
		limit = len(scoredExamples)
	}

	results := make([]domain.TrainingExample, 0, limit)
	for index := 0; index < limit; index++ {
		results = append(results, scoredExamples[index].example)
	}
	return results
}

func tokenize(value string) map[string]struct{} {
	normalized := strings.ToLower(value)
	replacer := strings.NewReplacer(",", " ", ".", " ", "?", " ", "!", " ", "\"", " ", "'", " ", "(", " ", ")", " ", "-", " ", "_", " ", "/", " ")
	normalized = replacer.Replace(normalized)
	parts := strings.Fields(normalized)
	result := make(map[string]struct{}, len(parts))
	for _, part := range parts {
		if len(part) <= 1 {
			continue
		}
		result[part] = struct{}{}
	}
	return result
}

func overlapScore(left map[string]struct{}, right map[string]struct{}) int {
	score := 0
	for key := range left {
		if _, exists := right[key]; exists {
			score++
		}
	}
	return score
}
