package parser

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewTrainingStoreJSONL(t *testing.T) {
	temporaryDirectory := t.TempDir()
	filePath := filepath.Join(temporaryDirectory, "data.jsonl")
	content := `{"input":"list files","command":"ls -la","risky":false,"tags":["filesystem"]}
{"input":"delete file temp.txt","command":"rm -f temp.txt","risky":true,"tags":["filesystem","delete"]}`
	if err := os.WriteFile(filePath, []byte(content), 0o644); err != nil {
		t.Fatalf("write jsonl: %v", err)
	}

	store, err := NewTrainingStore(filePath)
	if err != nil {
		t.Fatalf("load training store: %v", err)
	}
	if store.Count() != 2 {
		t.Fatalf("expected 2 items, got %d", store.Count())
	}
}

func TestNewTrainingStoreJSONArray(t *testing.T) {
	temporaryDirectory := t.TempDir()
	filePath := filepath.Join(temporaryDirectory, "data.json")
	content := `[{"input":"git status","command":"git status","risky":false,"tags":["git"]}]`
	if err := os.WriteFile(filePath, []byte(content), 0o644); err != nil {
		t.Fatalf("write json: %v", err)
	}

	store, err := NewTrainingStore(filePath)
	if err != nil {
		t.Fatalf("load training store: %v", err)
	}
	if store.Count() != 1 {
		t.Fatalf("expected 1 item, got %d", store.Count())
	}
}
