package parser

import (
	"context"
	"os"
	"path/filepath"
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
	intent, err := ruleParser.Parse(context.Background(), "commit these changes with message \"initial commit\"", t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if intent.ShellCommand == "" {
		t.Fatalf("expected commit command, got empty")
	}
}

func TestRuleParserCommitWithoutMessageReturnsClarification(t *testing.T) {
	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), "commit these changes", t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if intent.ShellCommand != "" {
		t.Fatalf("expected empty command when commit message is missing, got %q", intent.ShellCommand)
	}
	if intent.Reason == "" {
		t.Fatalf("expected clarification reason for missing commit message")
	}
}

func TestRuleParserCommitWithMessagePhraseWithoutQuotes(t *testing.T) {
	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), "commit these changes with message fix parser", t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `git add -A && git commit -m "fix parser"`
	if intent.ShellCommand != expected {
		t.Fatalf("expected %q, got %q", expected, intent.ShellCommand)
	}
}

func TestRuleParserDoesNotCommitOnHistoryPhrase(t *testing.T) {
	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), "show me the commit history", t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if intent.ShellCommand == "git add -A && git commit -m \"update changes\"" {
		t.Fatalf("unexpected commit command for history phrase")
	}
	expected := "git log --oneline --decorate --graph --all"
	if intent.ShellCommand != expected {
		t.Fatalf("expected %q, got %q", expected, intent.ShellCommand)
	}
}

func TestRuleParserParsesBuildProjectForGoWorkspace(t *testing.T) {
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

	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), "build this project", temporaryDirectory)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "go build ./cmd/demo"
	if intent.ShellCommand != expected {
		t.Fatalf("expected %q, got %q", expected, intent.ShellCommand)
	}
}

func TestRuleParserParsesNamedFileCreatePhrase(t *testing.T) {
	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), "add a .md file named testcom", t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "touch testcom.md"
	if intent.ShellCommand != expected {
		t.Fatalf("expected %q, got %q", expected, intent.ShellCommand)
	}
}

func TestRuleParserParsesTodoSearchIntent(t *testing.T) {
	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), "find TODO comments", t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `rg "TODO" .`
	if intent.ShellCommand != expected {
		t.Fatalf("expected %q, got %q", expected, intent.ShellCommand)
	}
}

func TestRuleParserParsesOpenPortsIntent(t *testing.T) {
	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), "show open ports", t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "lsof -i -P | grep LISTEN"
	if intent.ShellCommand != expected {
		t.Fatalf("expected %q, got %q", expected, intent.ShellCommand)
	}
}

func TestRuleParserParsesDeleteLogFilesIntent(t *testing.T) {
	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), "delete all log files", t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "rm *.log"
	if intent.ShellCommand != expected {
		t.Fatalf("expected %q, got %q", expected, intent.ShellCommand)
	}
}

func TestRuleParserParsesClearDownloadsIntent(t *testing.T) {
	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), "clear out the downloads folder", t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "rm -rf ~/Downloads/*"
	if intent.ShellCommand != expected {
		t.Fatalf("expected %q, got %q", expected, intent.ShellCommand)
	}
}

func TestRuleParserParsesCommitThisWithMessage(t *testing.T) {
	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), "hey commit this with message release prep", t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := `git add -A && git commit -m "release prep"`
	if intent.ShellCommand != expected {
		t.Fatalf("expected %q, got %q", expected, intent.ShellCommand)
	}
}

func TestRuleParserParsesSwitchNewBranchIntent(t *testing.T) {
	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), "switch to a new branch called feature-login", t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "git checkout -b feature-login"
	if intent.ShellCommand != expected {
		t.Fatalf("expected %q, got %q", expected, intent.ShellCommand)
	}
}

func TestRuleParserParsesPushCurrentBranchIntent(t *testing.T) {
	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), "push current branch to origin main", t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "git push origin main"
	if intent.ShellCommand != expected {
		t.Fatalf("expected %q, got %q", expected, intent.ShellCommand)
	}
}

func TestRuleParserParsesDiscardLocalChangesIntent(t *testing.T) {
	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), "discard all local changes permanently", t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "git reset --hard HEAD"
	if intent.ShellCommand != expected {
		t.Fatalf("expected %q, got %q", expected, intent.ShellCommand)
	}
}

func TestRuleParserParsesBuildDotnetSolutionIntent(t *testing.T) {
	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), "build the dotnet solution", t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "dotnet build"
	if intent.ShellCommand != expected {
		t.Fatalf("expected %q, got %q", expected, intent.ShellCommand)
	}
}

func TestRuleParserParsesRunDotnetProjectIntent(t *testing.T) {
	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), "run the dotnet project", t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "dotnet run"
	if intent.ShellCommand != expected {
		t.Fatalf("expected %q, got %q", expected, intent.ShellCommand)
	}
}

func TestRuleParserParsesExecuteUnitTestsIntent(t *testing.T) {
	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), "execute all unit tests", t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "dotnet test"
	if intent.ShellCommand != expected {
		t.Fatalf("expected %q, got %q", expected, intent.ShellCommand)
	}
}

func TestRuleParserParsesClearNpmCacheIntent(t *testing.T) {
	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), "clear the npm cache", t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "npm cache clean --force"
	if intent.ShellCommand != expected {
		t.Fatalf("expected %q, got %q", expected, intent.ShellCommand)
	}
}

func TestRuleParserParsesDeleteNodeModulesIntent(t *testing.T) {
	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), "delete node modules", t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "rm -rf node_modules"
	if intent.ShellCommand != expected {
		t.Fatalf("expected %q, got %q", expected, intent.ShellCommand)
	}
}

func TestRuleParserParsesQuotedNamedFileCreateIntent(t *testing.T) {
	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), `add a file named "test_talk2sh"`, t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "touch test_talk2sh"
	if intent.ShellCommand != expected {
		t.Fatalf("expected %q, got %q", expected, intent.ShellCommand)
	}
}

func TestRuleParserParsesTreeStructureIntent(t *testing.T) {
	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), "give me the tree structure of this app", t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "find . -maxdepth 3 -print"
	if intent.ShellCommand != expected {
		t.Fatalf("expected %q, got %q", expected, intent.ShellCommand)
	}
}

func TestRuleParserParsesGitInitIntent(t *testing.T) {
	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), "initialize a new git repository", t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "git init"
	if intent.ShellCommand != expected {
		t.Fatalf("expected %q, got %q", expected, intent.ShellCommand)
	}
}

func TestRuleParserParsesClearAllStashesIntent(t *testing.T) {
	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), "clear all stashes", t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "git stash clear"
	if intent.ShellCommand != expected {
		t.Fatalf("expected %q, got %q", expected, intent.ShellCommand)
	}
}

func TestRuleParserParsesCreateReactAppIntent(t *testing.T) {
	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), "create a new react app", t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "npx create-react-app my-app"
	if intent.ShellCommand != expected {
		t.Fatalf("expected %q, got %q", expected, intent.ShellCommand)
	}
}

func TestRuleParserParsesDotnetXunitCreationIntent(t *testing.T) {
	temporaryDirectory := t.TempDir()
	if err := os.WriteFile(filepath.Join(temporaryDirectory, "go.mod"), []byte("module example"), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	ruleParser := NewRuleParser()
	intent, err := ruleParser.Parse(context.Background(), "dotnet create xunit test project", temporaryDirectory)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "dotnet new xunit -n MyTests"
	if intent.ShellCommand != expected {
		t.Fatalf("expected %q, got %q", expected, intent.ShellCommand)
	}
}
