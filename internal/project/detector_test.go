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
	if err := os.WriteFile(packageFilePath, []byte(`{"scripts":{"start":"node server.js"}}`), 0o644); err != nil {
		t.Fatalf("write package.json: %v", err)
	}

	command := DetectRunCommand(temporaryDirectory)
	if command != "npm run start" {
		t.Fatalf("expected npm run start, got %q", command)
	}
}

func TestDetectTaskFromInputNodeMissingScriptReturnsClarification(t *testing.T) {
	temporaryDirectory := t.TempDir()
	if err := os.WriteFile(filepath.Join(temporaryDirectory, "package.json"), []byte(`{"name":"demo"}`), 0o644); err != nil {
		t.Fatalf("write package.json: %v", err)
	}

	decision := DetectTaskFromInput("run this project", temporaryDirectory)
	if !decision.Matched {
		t.Fatalf("expected matched decision")
	}
	if decision.Command != "" {
		t.Fatalf("expected empty command when script is missing, got %q", decision.Command)
	}
	if decision.Clarification == "" {
		t.Fatalf("expected clarification when script is missing")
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

func TestDetectBuildCommandForGoCmdStructure(t *testing.T) {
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

	command := DetectBuildCommand(temporaryDirectory)
	if command != "go build ./cmd/demo" {
		t.Fatalf("expected go build ./cmd/demo, got %q", command)
	}
}

func TestDetectCommandFromInput(t *testing.T) {
	temporaryDirectory := t.TempDir()
	if err := os.WriteFile(filepath.Join(temporaryDirectory, "go.mod"), []byte("module example"), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(temporaryDirectory, "cmd", "demo"), 0o755); err != nil {
		t.Fatalf("mkdir cmd/demo: %v", err)
	}
	if err := os.WriteFile(filepath.Join(temporaryDirectory, "cmd", "demo", "main.go"), []byte("package main"), 0o644); err != nil {
		t.Fatalf("write main.go: %v", err)
	}

	command, matched := DetectCommandFromInput("run this project", temporaryDirectory)
	if !matched || command != "go run ./cmd/demo" {
		t.Fatalf("expected go run ./cmd/demo, got matched=%v command=%q", matched, command)
	}

	command, matched = DetectCommandFromInput("build this project", temporaryDirectory)
	if !matched || command != "go build ./cmd/demo" {
		t.Fatalf("expected go build ./cmd/demo, got matched=%v command=%q", matched, command)
	}

	command, matched = DetectCommandFromInput("test this project", temporaryDirectory)
	if !matched || command != "go test ./..." {
		t.Fatalf("expected go test ./..., got matched=%v command=%q", matched, command)
	}

	command, matched = DetectCommandFromInput("install dependencies for this project", temporaryDirectory)
	if !matched || command != "go mod download" {
		t.Fatalf("expected go mod download, got matched=%v command=%q", matched, command)
	}
}
