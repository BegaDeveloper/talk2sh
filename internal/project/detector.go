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

func fileExists(path string) bool {
	stat, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !stat.IsDir()
}
