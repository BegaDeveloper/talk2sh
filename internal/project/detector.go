package project

import (
	"os"
	"path/filepath"
)

func DetectRunCommand(workingDirectory string) string {
	if fileExists(filepath.Join(workingDirectory, "package.json")) {
		return "npm run start"
	}
	if fileExists(filepath.Join(workingDirectory, "pnpm-lock.yaml")) {
		return "pnpm start"
	}
	if fileExists(filepath.Join(workingDirectory, "yarn.lock")) {
		return "yarn start"
	}
	if fileExists(filepath.Join(workingDirectory, "go.mod")) {
		if command := detectGoCommandEntrypoint(workingDirectory); command != "" {
			return command
		}
		return "go run ."
	}
	if fileExists(filepath.Join(workingDirectory, "Cargo.toml")) {
		return "cargo run"
	}
	if fileExists(filepath.Join(workingDirectory, "pyproject.toml")) {
		return "python -m ."
	}
	if fileExists(filepath.Join(workingDirectory, "requirements.txt")) {
		return "python main.py"
	}
	return ""
}

func detectGoCommandEntrypoint(workingDirectory string) string {
	commandsDirectory := filepath.Join(workingDirectory, "cmd")
	entries, err := os.ReadDir(commandsDirectory)
	if err != nil {
		return ""
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		mainPath := filepath.Join(commandsDirectory, entry.Name(), "main.go")
		if fileExists(mainPath) {
			return "go run ./cmd/" + entry.Name()
		}
	}
	return ""
}

func fileExists(path string) bool {
	stat, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !stat.IsDir()
}
