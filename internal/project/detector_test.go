package project

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectRunCommand(t *testing.T) {
	temporaryDirectory := t.TempDir()

	if command := DetectRunCommand(temporaryDirectory); command != "" {
		t.Fatalf("expected no command for empty directory, got %q", command)
	}

	packageFilePath := filepath.Join(temporaryDirectory, "package.json")
	if err := os.WriteFile(packageFilePath, []byte("{}"), 0o644); err != nil {
		t.Fatalf("write package.json: %v", err)
	}

	command := DetectRunCommand(temporaryDirectory)
	if command != "npm run start" {
		t.Fatalf("expected npm run start, got %q", command)
	}
}

func TestDetectRunCommandForGoCmdStructure(t *testing.T) {
	temporaryDirectory := t.TempDir()
	goModFilePath := filepath.Join(temporaryDirectory, "go.mod")
	if err := os.WriteFile(goModFilePath, []byte("module example"), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}

	commandDirectory := filepath.Join(temporaryDirectory, "cmd", "demo")
	if err := os.MkdirAll(commandDirectory, 0o755); err != nil {
		t.Fatalf("create cmd directory: %v", err)
	}
	mainFilePath := filepath.Join(commandDirectory, "main.go")
	if err := os.WriteFile(mainFilePath, []byte("package main"), 0o644); err != nil {
		t.Fatalf("write main.go: %v", err)
	}

	command := DetectRunCommand(temporaryDirectory)
	if command != "go run ./cmd/demo" {
		t.Fatalf("expected go run ./cmd/demo, got %q", command)
	}
}
