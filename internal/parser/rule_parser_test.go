package parser

import (
	"context"
	"testing"
)

func TestRuleParserParsesGitHistoryRequest(t *testing.T) {
	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), "show me all commits from this repo", t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := "git log --oneline --decorate --graph --all"
	if intent.ShellCommand != expected {
		t.Fatalf("expected %q, got %q", expected, intent.ShellCommand)
	}
}

func TestRuleParserParsesCommitAction(t *testing.T) {
	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), "commit these changes and write a message", t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if intent.ShellCommand == "" {
		t.Fatalf("expected commit command, got empty")
	}
}
