package project

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type TaskType string

const (
	TaskTypeRun     TaskType = "run"
	TaskTypeBuild   TaskType = "build"
	TaskTypeTest    TaskType = "test"
	TaskTypeInstall TaskType = "install"
)

type TaskDecision struct {
	Command       string
	Matched       bool
	Clarification string
}

var projectTaskMatchers = []struct {
	taskType TaskType
	patterns []*regexp.Regexp
}{
	{
		taskType: TaskTypeRun,
		patterns: []*regexp.Regexp{
			regexp.MustCompile(`\b(run|start)\s+(this\s+)?project\b`),
			regexp.MustCompile(`\b(run|start)\s+the\s+project\b`),
		},
	},
	{
		taskType: TaskTypeBuild,
		patterns: []*regexp.Regexp{
			regexp.MustCompile(`\b(build|compile)\s+(this\s+)?project\b`),
			regexp.MustCompile(`\b(build|compile)\s+the\s+project\b`),
		},
	},
	{
		taskType: TaskTypeTest,
		patterns: []*regexp.Regexp{
			regexp.MustCompile(`\btest\s+(this\s+)?project\b`),
			regexp.MustCompile(`\brun\s+tests?\s+for\s+(this\s+)?project\b`),
		},
	},
	{
		taskType: TaskTypeInstall,
		patterns: []*regexp.Regexp{
			regexp.MustCompile(`\binstall\s+(dependencies|deps)\b`),
			regexp.MustCompile(`\binstall\s+packages?\s+for\s+(this\s+)?project\b`),
			regexp.MustCompile(`\binstall\s+dependencies\s+for\s+(this\s+)?project\b`),
		},
	},
}

func DetectRunCommand(workingDirectory string) string {
	if command, detected, _ := detectNodeTaskCommand(workingDirectory, TaskTypeRun); detected {
		return command
	}
	if command, detected := detectDotnetTaskCommand(workingDirectory, TaskTypeRun); detected {
		return command
	}
	if fileExists(filepath.Join(workingDirectory, "pnpm-lock.yaml")) {
		return "pnpm start"
	}
	if fileExists(filepath.Join(workingDirectory, "yarn.lock")) {
		return "yarn start"
	}
	if fileExists(filepath.Join(workingDirectory, "package.json")) {
		return "npm run start"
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

func DetectBuildCommand(workingDirectory string) string {
	if command, detected, _ := detectNodeTaskCommand(workingDirectory, TaskTypeBuild); detected {
		return command
	}
	if command, detected := detectDotnetTaskCommand(workingDirectory, TaskTypeBuild); detected {
		return command
	}
	if fileExists(filepath.Join(workingDirectory, "pnpm-lock.yaml")) {
		return "pnpm build"
	}
	if fileExists(filepath.Join(workingDirectory, "yarn.lock")) {
		return "yarn build"
	}
	if fileExists(filepath.Join(workingDirectory, "package.json")) {
		return "npm run build"
	}
	if fileExists(filepath.Join(workingDirectory, "go.mod")) {
		if command := detectGoCommandEntrypointBuild(workingDirectory); command != "" {
			return command
		}
		return "go build ./..."
	}
	if fileExists(filepath.Join(workingDirectory, "Cargo.toml")) {
		return "cargo build"
	}
	if fileExists(filepath.Join(workingDirectory, "pyproject.toml")) {
		return "python -m compileall ."
	}
	return ""
}

func DetectTestCommand(workingDirectory string) string {
	if command, detected, _ := detectNodeTaskCommand(workingDirectory, TaskTypeTest); detected {
		return command
	}
	if command, detected := detectDotnetTaskCommand(workingDirectory, TaskTypeTest); detected {
		return command
	}
	if fileExists(filepath.Join(workingDirectory, "pnpm-lock.yaml")) {
		return "pnpm test"
	}
	if fileExists(filepath.Join(workingDirectory, "yarn.lock")) {
		return "yarn test"
	}
	if fileExists(filepath.Join(workingDirectory, "package.json")) {
		return "npm test"
	}
	if fileExists(filepath.Join(workingDirectory, "go.mod")) {
		return "go test ./..."
	}
	if fileExists(filepath.Join(workingDirectory, "Cargo.toml")) {
		return "cargo test"
	}
	if fileExists(filepath.Join(workingDirectory, "pyproject.toml")) {
		return "python -m pytest"
	}
	return ""
}

func DetectInstallCommand(workingDirectory string) string {
	if command, detected, _ := detectNodeTaskCommand(workingDirectory, TaskTypeInstall); detected {
		return command
	}
	if command, detected := detectDotnetTaskCommand(workingDirectory, TaskTypeInstall); detected {
		return command
	}
	if fileExists(filepath.Join(workingDirectory, "pnpm-lock.yaml")) {
		return "pnpm install"
	}
	if fileExists(filepath.Join(workingDirectory, "yarn.lock")) {
		return "yarn install"
	}
	if fileExists(filepath.Join(workingDirectory, "package.json")) {
		return "npm install"
	}
	if fileExists(filepath.Join(workingDirectory, "go.mod")) {
		return "go mod download"
	}
	if fileExists(filepath.Join(workingDirectory, "Cargo.toml")) {
		return "cargo fetch"
	}
	if fileExists(filepath.Join(workingDirectory, "requirements.txt")) {
		return "pip install -r requirements.txt"
	}
	if fileExists(filepath.Join(workingDirectory, "pyproject.toml")) {
		return "pip install -e ."
	}
	return ""
}

func DetectCommandFromInput(input string, workingDirectory string) (string, bool) {
	decision := DetectTaskFromInput(input, workingDirectory)
	return decision.Command, decision.Matched
}

func DetectTaskFromInput(input string, workingDirectory string) TaskDecision {
	normalizedInput := strings.ToLower(strings.TrimSpace(input))
	if normalizedInput == "" {
		return TaskDecision{}
	}

	for _, matcher := range projectTaskMatchers {
		for _, pattern := range matcher.patterns {
			if !pattern.MatchString(normalizedInput) {
				continue
			}
			return detectTaskCommand(matcher.taskType, workingDirectory)
		}
	}
	return TaskDecision{}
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

func detectGoCommandEntrypointBuild(workingDirectory string) string {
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
			return "go build ./cmd/" + entry.Name()
		}
	}
	return ""
}

func detectTaskCommand(taskType TaskType, workingDirectory string) TaskDecision {
	if command, detected, clarification := detectNodeTaskCommand(workingDirectory, taskType); detected {
		return TaskDecision{
			Command:       command,
			Matched:       true,
			Clarification: clarification,
		}
	}
	if command, detected := detectDotnetTaskCommand(workingDirectory, taskType); detected {
		return TaskDecision{
			Command: command,
			Matched: true,
		}
	}

	var command string
	switch taskType {
	case TaskTypeRun:
		command = DetectRunCommand(workingDirectory)
	case TaskTypeBuild:
		command = DetectBuildCommand(workingDirectory)
	case TaskTypeTest:
		command = DetectTestCommand(workingDirectory)
	case TaskTypeInstall:
		command = DetectInstallCommand(workingDirectory)
	}
	return TaskDecision{
		Command:       command,
		Matched:       true,
		Clarification: "I detected a project task, but could not find a supported project setup in this directory.",
	}
}

func detectNodeTaskCommand(workingDirectory string, taskType TaskType) (string, bool, string) {
	packageJSONPath := filepath.Join(workingDirectory, "package.json")
	if !fileExists(packageJSONPath) {
		return "", false, ""
	}

	packageManager := detectNodePackageManager(workingDirectory)
	scripts, err := readNodeScripts(packageJSONPath)
	if err != nil {
		return "", true, "I found package.json but could not parse scripts. Please fix package.json or run the command manually."
	}

	switch taskType {
	case TaskTypeRun:
		if hasScript(scripts, "start") {
			return nodeScriptCommand(packageManager, "start"), true, ""
		}
		if hasScript(scripts, "dev") {
			return nodeScriptCommand(packageManager, "dev"), true, ""
		}
		return "", true, "I found a Node project, but it has no \"start\" or \"dev\" script. Add one to package.json scripts."
	case TaskTypeBuild:
		if hasScript(scripts, "build") {
			return nodeScriptCommand(packageManager, "build"), true, ""
		}
		return "", true, "I found a Node project, but it has no \"build\" script. Add one to package.json scripts."
	case TaskTypeTest:
		if hasScript(scripts, "test") {
			return nodeScriptCommand(packageManager, "test"), true, ""
		}
		return "", true, "I found a Node project, but it has no \"test\" script. Add one to package.json scripts."
	case TaskTypeInstall:
		return packageManager + " install", true, ""
	default:
		return "", true, ""
	}
}

func detectDotnetTaskCommand(workingDirectory string, taskType TaskType) (string, bool) {
	solutionMatches, _ := filepath.Glob(filepath.Join(workingDirectory, "*.sln"))
	projectMatches, _ := filepath.Glob(filepath.Join(workingDirectory, "*.csproj"))
	if len(solutionMatches) == 0 && len(projectMatches) == 0 {
		return "", false
	}
	switch taskType {
	case TaskTypeRun:
		if len(projectMatches) > 0 {
			return "dotnet run --project " + filepath.Base(projectMatches[0]), true
		}
		return "dotnet run", true
	case TaskTypeBuild:
		return "dotnet build", true
	case TaskTypeTest:
		return "dotnet test", true
	case TaskTypeInstall:
		return "dotnet restore", true
	default:
		return "", true
	}
}

func detectNodePackageManager(workingDirectory string) string {
	if fileExists(filepath.Join(workingDirectory, "pnpm-lock.yaml")) {
		return "pnpm"
	}
	if fileExists(filepath.Join(workingDirectory, "yarn.lock")) {
		return "yarn"
	}
	return "npm"
}

func nodeScriptCommand(packageManager string, script string) string {
	switch packageManager {
	case "pnpm", "yarn":
		return packageManager + " " + script
	default:
		return "npm run " + script
	}
}

func readNodeScripts(packageJSONPath string) (map[string]json.RawMessage, error) {
	type packageJSON struct {
		Scripts map[string]json.RawMessage `json:"scripts"`
	}
	content, err := os.ReadFile(packageJSONPath)
	if err != nil {
		return nil, err
	}
	var parsed packageJSON
	if err := json.Unmarshal(content, &parsed); err != nil {
		return nil, err
	}
	if parsed.Scripts == nil {
		return map[string]json.RawMessage{}, nil
	}
	return parsed.Scripts, nil
}

func hasScript(scripts map[string]json.RawMessage, name string) bool {
	_, ok := scripts[name]
	return ok
}

func fileExists(path string) bool {
	stat, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !stat.IsDir()
}
