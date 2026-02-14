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
