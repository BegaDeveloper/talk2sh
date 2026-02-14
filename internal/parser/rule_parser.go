package parser

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/your-org/talk2sh/internal/domain"
	"github.com/your-org/talk2sh/internal/project"
	"github.com/your-org/talk2sh/internal/safety"
)

var quotedValuePattern = regexp.MustCompile(`["']([^"']+)["']`)

type RuleParser struct{}

func NewRuleParser() *RuleParser {
	return &RuleParser{}
}

func (ruleParser *RuleParser) Parse(_ context.Context, input string, workingDirectory string) (domain.Intent, error) {
	normalizedInput := strings.ToLower(strings.TrimSpace(input))
	if normalizedInput == "" {
		return domain.Intent{}, nil
	}

	intent := domain.Intent{
		OriginalInput: input,
		Source:        domain.ParseSourceRules,
		Confidence:    0.95,
	}

	if command := parseRunProject(normalizedInput, workingDirectory); command != "" {
		intent.ShellCommand = command
		intent.Reason = "Detected project run request and matched project type in current directory."
		intent.Risky = safety.IsRiskyCommand(command)
		return intent, nil
	}

	if command, reason, matched := parseGitHistory(normalizedInput); matched {
		intent.ShellCommand = command
		intent.Reason = reason
		intent.Risky = false
		return intent, nil
	}

	if command, reason, matched := parseGitCommit(normalizedInput, input); matched {
		intent.ShellCommand = command
		intent.Reason = reason
		intent.Risky = safety.IsRiskyCommand(command)
		return intent, nil
	}

	if command, reason, matched := parseDeleteCommand(normalizedInput, input); matched {
		intent.ShellCommand = command
		intent.Reason = reason
		intent.Risky = true
		return intent, nil
	}

	if command, reason, matched := parseSimpleFilesystemCommand(normalizedInput, input); matched {
		intent.ShellCommand = command
		intent.Reason = reason
		intent.Risky = safety.IsRiskyCommand(command)
		return intent, nil
	}

	if command, reason, matched := parseNavigationCommand(normalizedInput); matched {
		intent.ShellCommand = command
		intent.Reason = reason
		intent.Risky = false
		return intent, nil
	}

	return domain.Intent{}, nil
}

func parseRunProject(normalizedInput string, workingDirectory string) string {
	if strings.Contains(normalizedInput, "run this project") ||
		strings.Contains(normalizedInput, "start this project") ||
		strings.Contains(normalizedInput, "run the project") ||
		strings.Contains(normalizedInput, "start project") {
		return project.DetectRunCommand(workingDirectory)
	}
	return ""
}

func parseGitCommit(normalizedInput string, originalInput string) (string, string, bool) {
	if !strings.Contains(normalizedInput, "commit") {
		return "", "", false
	}
	// Avoid false positives where user asks to view commit history.
	if strings.Contains(normalizedInput, "show") ||
		strings.Contains(normalizedInput, "list") ||
		strings.Contains(normalizedInput, "all commits") ||
		strings.Contains(normalizedInput, "commits from") ||
		strings.Contains(normalizedInput, "commit history") {
		return "", "", false
	}

	message := extractQuoted(originalInput)
	if strings.TrimSpace(message) == "" {
		switch {
		case strings.Contains(normalizedInput, "initial"):
			message = "initial commit"
		case strings.Contains(normalizedInput, "write a message"):
			message = "initial commit"
		default:
			message = "update changes"
		}
	}

	command := fmt.Sprintf(`git add -A && git commit -m %q`, message)
	return command, "Detected git commit intent and generated add+commit command.", true
}

func parseGitHistory(normalizedInput string) (string, string, bool) {
	if strings.Contains(normalizedInput, "show me all commits") ||
		strings.Contains(normalizedInput, "show all commits") ||
		strings.Contains(normalizedInput, "list commits") ||
		strings.Contains(normalizedInput, "show commits") ||
		strings.Contains(normalizedInput, "commit history") {
		return "git log --oneline --decorate --graph --all", "Detected git history intent.", true
	}
	return "", "", false
}

func parseDeleteCommand(normalizedInput string, originalInput string) (string, string, bool) {
	if strings.Contains(normalizedInput, "delete file") || strings.Contains(normalizedInput, "remove file") {
		target := extractQuoted(originalInput)
		if strings.TrimSpace(target) == "" {
			target = extractLastWord(originalInput)
		}
		if strings.TrimSpace(target) == "" {
			return "", "", false
		}
		return fmt.Sprintf("rm -f %q", target), "Detected file deletion intent.", true
	}
	if strings.Contains(normalizedInput, "delete folder") || strings.Contains(normalizedInput, "delete directory") ||
		strings.Contains(normalizedInput, "remove folder") || strings.Contains(normalizedInput, "remove directory") {
		target := extractQuoted(originalInput)
		if strings.TrimSpace(target) == "" {
			target = extractLastWord(originalInput)
		}
		if strings.TrimSpace(target) == "" {
			return "", "", false
		}
		return fmt.Sprintf("rm -rf %q", target), "Detected directory deletion intent.", true
	}
	return "", "", false
}

func parseSimpleFilesystemCommand(normalizedInput string, originalInput string) (string, string, bool) {
	if strings.Contains(normalizedInput, "create folder") || strings.Contains(normalizedInput, "make folder") || strings.Contains(normalizedInput, "create directory") {
		target := extractQuoted(originalInput)
		if strings.TrimSpace(target) == "" {
			target = extractLastWord(originalInput)
		}
		if strings.TrimSpace(target) == "" {
			return "", "", false
		}
		return fmt.Sprintf("mkdir -p %q", target), "Detected create directory intent.", true
	}
	if strings.Contains(normalizedInput, "create file") {
		target := extractQuoted(originalInput)
		if strings.TrimSpace(target) == "" {
			target = extractLastWord(originalInput)
		}
		if strings.TrimSpace(target) == "" {
			return "", "", false
		}
		return fmt.Sprintf("touch %q", target), "Detected create file intent.", true
	}
	return "", "", false
}

func parseNavigationCommand(normalizedInput string) (string, string, bool) {
	switch {
	case strings.Contains(normalizedInput, "list files"), strings.Contains(normalizedInput, "show files"):
		return "ls -la", "Detected list files intent.", true
	case strings.Contains(normalizedInput, "current directory"), strings.Contains(normalizedInput, "where am i"):
		return "pwd", "Detected print working directory intent.", true
	case strings.Contains(normalizedInput, "git status"):
		return "git status", "Detected git status intent.", true
	case strings.Contains(normalizedInput, "show branches"), strings.Contains(normalizedInput, "list branches"):
		return "git branch -a", "Detected git branch listing intent.", true
	default:
		return "", "", false
	}
}

func extractQuoted(value string) string {
	matches := quotedValuePattern.FindStringSubmatch(value)
	if len(matches) >= 2 {
		return strings.TrimSpace(matches[1])
	}
	return ""
}

func extractLastWord(value string) string {
	parts := strings.Fields(strings.TrimSpace(value))
	if len(parts) == 0 {
		return ""
	}
	return strings.Trim(parts[len(parts)-1], `"'`)
}
